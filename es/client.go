// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// RawResponse is the unfiltered outcome of one HTTP exchange with a node.
type RawResponse struct {
	Method     string
	Path       string
	Address    string
	StatusCode int
	Status     string
	Body       []byte
	Duration   time.Duration
}

// DecodeJSON unmarshals the response body into out, keeping numbers as
// json.Number so large counters do not lose precision.
func (r *RawResponse) DecodeJSON(out any) error {
	dec := json.NewDecoder(bytes.NewReader(r.Body))
	dec.UseNumber()
	return dec.Decode(out)
}

type debugLogger struct {
	mu sync.Mutex
	fn func(category, format string, args ...any)
}

var debugSink debugLogger

// SetDebugLogger installs a process-wide hook that receives protocol level
// diagnostics (never credentials). Pass nil to disable it.
func SetDebugLogger(fn func(category, format string, args ...any)) {
	debugSink.mu.Lock()
	debugSink.fn = fn
	debugSink.mu.Unlock()
}

func debugf(category, format string, args ...any) {
	debugSink.mu.Lock()
	fn := debugSink.fn
	debugSink.mu.Unlock()
	if fn != nil {
		fn(category, format, args...)
	}
}

// Client performs HTTP requests against one profile's node list. When a node
// is unreachable it transparently retries the next address and remembers the
// node that answered, so one dead seed does not break the session.
type Client struct {
	profile   Profile
	http      *http.Client
	addrs     []string
	mu        sync.Mutex
	preferred int
}

// NewClient validates the profile and builds a reusable client.
func NewClient(p Profile) (*Client, error) {
	addrs := p.Addresses()
	if len(addrs) == 0 {
		return nil, errors.New("没有可用的节点地址")
	}
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   p.EffectiveTimeout(),
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: p.InsecureSkipVerify}, //nolint:gosec // user opt-in for self-signed clusters
		TLSHandshakeTimeout:   p.EffectiveTimeout(),
		ResponseHeaderTimeout: p.EffectiveTimeout(),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          16,
		IdleConnTimeout:       60 * time.Second,
	}
	return &Client{
		profile: p,
		http: &http.Client{
			Transport: transport,
			Timeout:   p.EffectiveTimeout(),
		},
		addrs: addrs,
	}, nil
}

// Profile returns the profile this client was built for.
func (c *Client) Profile() Profile { return c.profile }

// Close releases idle HTTP connections held by the client. Every operation
// builds its own client and closes it when done, so keep-alive sockets are
// torn down immediately instead of lingering (and being probed by the
// transport or TCP keepalive) while the app sits idle.
func (c *Client) Close() {
	if c == nil || c.http == nil {
		return
	}
	c.http.CloseIdleConnections()
}

// Addrs returns the configured node addresses.
func (c *Client) Addrs() []string { return append([]string(nil), c.addrs...) }

// Do sends one request. A non-2xx HTTP status is not a Go error: callers
// decide how to interpret it (Any Request shows it verbatim). Network and
// transport failures are returned as errors after every node was tried.
func (c *Client) Do(ctx context.Context, method, path string, body []byte) (*RawResponse, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = http.MethodGet
	}
	path = strings.TrimSpace(path)
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	c.mu.Lock()
	start := c.preferred % len(c.addrs)
	c.mu.Unlock()

	var lastErr error
	for i := 0; i < len(c.addrs); i++ {
		idx := (start + i) % len(c.addrs)
		addr := c.addrs[idx]
		resp, err := c.doOnce(ctx, addr, method, path, body)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			debugf("http", "%s %s%s failed on %s: %v", method, addr, path, addr, err)
			continue
		}
		c.mu.Lock()
		c.preferred = idx
		c.mu.Unlock()
		return resp, nil
	}
	if lastErr == nil {
		lastErr = errors.New("请求已取消")
	}
	return nil, lastErr
}

func (c *Client) doOnce(ctx context.Context, addr, method, path string, body []byte) (*RawResponse, error) {
	target := addr + path
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败：%w", err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	switch c.profile.EffectiveAuthMode() {
	case AuthBasic:
		req.SetBasicAuth(c.profile.Username, c.profile.Password)
	case AuthAPIKey:
		req.Header.Set("Authorization", "ApiKey "+c.profile.APIKey)
	}
	debugf("http", "-> %s %s (body=%d bytes)", method, target, len(body))
	started := time.Now()
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 128<<20))
	if err != nil {
		return nil, fmt.Errorf("读取响应失败：%w", err)
	}
	elapsed := time.Since(started)
	debugf("http", "<- %s %s %d (%d bytes, %s)", method, target, resp.StatusCode, len(raw), elapsed.Round(time.Millisecond))
	return &RawResponse{
		Method:     method,
		Path:       path,
		Address:    addr,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       raw,
		Duration:   elapsed,
	}, nil
}

// APIError is a structured Elasticsearch error response.
type APIError struct {
	Status int
	Type   string
	Reason string
	Body   string
}

func (e *APIError) Error() string {
	msg := strings.TrimSpace(e.Reason)
	if e.Type != "" {
		if msg != "" {
			msg = e.Type + ": " + msg
		} else {
			msg = e.Type
		}
	}
	if msg == "" {
		msg = strings.TrimSpace(e.Body)
	}
	if len(msg) > 400 {
		msg = msg[:400] + "…"
	}
	if msg == "" {
		return fmt.Sprintf("Elasticsearch 返回 HTTP %d", e.Status)
	}
	return fmt.Sprintf("HTTP %d · %s", e.Status, msg)
}

// ParseAPIError extracts type/reason from an Elasticsearch error payload.
func ParseAPIError(status int, body []byte) *APIError {
	ae := &APIError{Status: status, Body: string(body)}
	var payload struct {
		Error json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil && len(payload.Error) > 0 {
		var obj struct {
			Type      string `json:"type"`
			Reason    string `json:"reason"`
			RootCause []struct {
				Type   string `json:"type"`
				Reason string `json:"reason"`
			} `json:"root_cause"`
		}
		if json.Unmarshal(payload.Error, &obj) == nil {
			ae.Type = obj.Type
			ae.Reason = obj.Reason
			if ae.Reason == "" && len(obj.RootCause) > 0 {
				ae.Type = obj.RootCause[0].Type
				ae.Reason = obj.RootCause[0].Reason
			}
		} else {
			var s string
			if json.Unmarshal(payload.Error, &s) == nil {
				ae.Reason = s
			}
		}
	}
	return ae
}

// JSON sends a JSON request and decodes a 2xx response into out (when non-nil).
// Any non-2xx status becomes an *APIError.
func (c *Client) JSON(ctx context.Context, method, path string, body any, out any) (*RawResponse, error) {
	var raw []byte
	if body != nil {
		if b, ok := body.([]byte); ok {
			raw = b
		} else if s, ok := body.(string); ok {
			raw = []byte(s)
		} else {
			var err error
			raw, err = json.Marshal(body)
			if err != nil {
				return nil, fmt.Errorf("编码请求 JSON 失败：%w", err)
			}
		}
		if len(bytes.TrimSpace(raw)) == 0 {
			raw = nil
		}
	}
	resp, err := c.Do(ctx, method, path, raw)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, ParseAPIError(resp.StatusCode, resp.Body)
	}
	if out != nil && len(bytes.TrimSpace(resp.Body)) > 0 {
		if err := resp.DecodeJSON(out); err != nil {
			return resp, fmt.Errorf("解析响应 JSON 失败：%w", err)
		}
	}
	return resp, nil
}

// FriendlyError turns transport errors into short, actionable Chinese text.
func FriendlyError(err error) string {
	if err == nil {
		return ""
	}
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.Error()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "请求超时，请检查节点地址、网络或增大超时时间"
	}
	if errors.Is(err, context.Canceled) {
		return "请求已取消"
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "请求超时，请检查节点地址、网络或增大超时时间"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "DNS 解析失败：" + dnsErr.Name
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		if opErr.Op == "dial" {
			return "无法连接到节点（连接被拒绝或地址不可达）"
		}
	}
	msg := err.Error()
	switch {
	case strings.Contains(msg, "connection refused"):
		return "节点拒绝连接，请确认 Elasticsearch 已启动且端口正确"
	case strings.Contains(msg, "certificate"), strings.Contains(msg, "x509"):
		return "TLS 证书校验失败，可在连接配置中开启“跳过 TLS 证书校验”"
	case strings.Contains(msg, "EOF"):
		return "连接被对端关闭（可能是 HTTPS/HTTP 协议不匹配或代理中断）"
	}
	return msg
}
