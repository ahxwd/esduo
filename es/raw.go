// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// RawResult is a formatted response from the Any Request console.
type RawResult struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Address    string `json:"address"`
	Status     int    `json:"status"`
	StatusText string `json:"status_text"`
	DurationMs int64  `json:"duration_ms"`
	Body       string `json:"body"`
	Pretty     string `json:"pretty"`
	IsJSON     bool   `json:"is_json"`
	Bytes      int    `json:"bytes"`
}

// Raw executes an arbitrary REST call. Unlike JSON it succeeds for any HTTP
// status and returns the body text and its pretty-printed JSON form. GET and
// HEAD requests with an empty body send no payload.
func (c *Client) Raw(ctx context.Context, method, path, body string) (*RawResult, error) {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		method = "GET"
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("请求路径不能为空，例如 _cluster/health")
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	var payload []byte
	if strings.TrimSpace(body) != "" {
		payload = []byte(body)
	}
	resp, err := c.Do(ctx, method, path, payload)
	if err != nil {
		return nil, err
	}
	pretty, isJSON := PrettyJSON(resp.Body)
	text := string(resp.Body)
	if text == "" && resp.StatusCode >= 400 {
		text = resp.Status
	}
	return &RawResult{
		Method:     method,
		Path:       path,
		Address:    resp.Address,
		Status:     resp.StatusCode,
		StatusText: resp.Status,
		DurationMs: resp.Duration.Milliseconds(),
		Body:       text,
		Pretty:     pretty,
		IsJSON:     isJSON,
		Bytes:      len(resp.Body),
	}, nil
}

// PrettyJSON indents valid JSON; non-JSON input is returned unchanged with
// isJSON false. It preserves numbers as written by using json.Indent.
func PrettyJSON(raw []byte) (string, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", false
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, trimmed, "", "  "); err != nil {
		return string(raw), false
	}
	return buf.String(), true
}

// ValidateJSONBody reports whether an Any Request body is empty or valid JSON.
func ValidateJSONBody(body string) error {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return nil
	}
	var anyVal any
	if err := json.Unmarshal([]byte(trimmed), &anyVal); err != nil {
		return fmt.Errorf("JSON 格式无效：%w", err)
	}
	return nil
}

// CompactJSONBody removes insignificant whitespace when body is valid JSON;
// an empty body stays empty. Invalid JSON is returned unchanged with an error.
func CompactJSONBody(body string) (string, error) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" {
		return "", nil
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, []byte(trimmed)); err != nil {
		return trimmed, fmt.Errorf("JSON 格式无效：%w", err)
	}
	return buf.String(), nil
}

// ConsoleRequestURL combines a profile's base node address with a request
// path for display in the console's API address field. It returns path
// unchanged when base is empty or path is already an absolute URL.
func ConsoleRequestURL(base, path string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	path = strings.TrimSpace(path)
	if base == "" {
		return path
	}
	if path == "" {
		return base
	}
	if strings.Contains(path, "://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return base + path
}

// ResolveConsoleTarget turns the console API address field into the request
// path sent to the profile's client. A relative path is accepted as before;
// an absolute URL must point at one of the profile's configured nodes (so
// credentials never travel to an arbitrary host) and its path + query are
// extracted after the node's optional base path.
func ResolveConsoleTarget(p Profile, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("请求地址不能为空，例如 http://localhost:9200/_cluster/health")
	}
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") {
		return raw, nil
	}
	// Backwards-compatible relative paths (without a leading slash) are sent
	// to the configured node as before.
	if !strings.Contains(raw, "://") {
		if strings.HasPrefix(raw, "//") {
			return "", errors.New("请求地址无效：请填写节点接口地址或相对路径")
		}
		return "/" + raw, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("请求地址无效：%w", err)
	}
	if u.User != nil {
		return "", errors.New("请求地址不能包含用户名或密码，请在连接配置中填写凭据")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("请求地址仅支持 http / https 协议，收到 %q", u.Scheme)
	}
	for _, base := range p.Addresses() {
		bu, berr := url.Parse(base)
		if berr != nil || !strings.EqualFold(bu.Scheme, u.Scheme) || !strings.EqualFold(bu.Host, u.Host) {
			continue
		}
		basePath := strings.TrimRight(bu.EscapedPath(), "/")
		reqPath := u.EscapedPath()
		if basePath != "" {
			if reqPath != basePath && !strings.HasPrefix(reqPath, basePath+"/") {
				continue
			}
			reqPath = strings.TrimPrefix(reqPath, basePath)
		}
		if reqPath == "" {
			reqPath = "/"
		}
		if !strings.HasPrefix(reqPath, "/") {
			reqPath = "/" + reqPath
		}
		target := reqPath
		if u.RawQuery != "" || u.ForceQuery {
			target += "?" + u.RawQuery
		}
		return target, nil
	}
	return "", fmt.Errorf("请求地址必须指向当前连接的集群节点（%s）", p.DisplayURLs())
}

// RawPreset is a quick request available from the console template menu.
type RawPreset struct {
	Label  string
	Method string
	Path   string
	Body   string
}

// Presets returns the common Elasticsearch endpoints es-head's Any Request
// page and navigation tabs expose.
func Presets() []RawPreset {
	return []RawPreset{
		{Label: "集群信息（/）", Method: "GET", Path: "/"},
		{Label: "集群健康（_cluster/health）", Method: "GET", Path: "/_cluster/health"},
		{Label: "集群状态（_cluster/state）", Method: "GET", Path: "/_cluster/state"},
		{Label: "节点信息（_nodes）", Method: "GET", Path: "/_nodes"},
		{Label: "节点统计（_nodes/stats）", Method: "GET", Path: "/_nodes/stats"},
		{Label: "索引统计（_stats）", Method: "GET", Path: "/_stats"},
		{Label: "全部索引（_cat/indices）", Method: "GET", Path: "/_cat/indices?v"},
		{Label: "文档总数（_cat/count）", Method: "GET", Path: "/_cat/count?v"},
		{Label: "条件计数（_count）", Method: "POST", Path: "/_count", Body: "{\n  \"query\": {\n    \"match_all\": {}\n  }\n}"},
		{Label: "索引条件计数（<索引名>/_count）", Method: "POST", Path: "/<索引名>/_count", Body: "{\n  \"query\": {\n    \"match_all\": {}\n  }\n}"},
		{Label: "查询磁盘水位线（_cluster/settings）", Method: "GET", Path: "/_cluster/settings?include_defaults=true&flat_settings=true&filter_path=*.cluster.routing.allocation.disk.watermark.*"},
		{Label: "集群全部设置（_cluster/settings）", Method: "GET", Path: "/_cluster/settings?include_defaults=true&flat_settings=true"},
		{Label: "节点磁盘与水印（_nodes/stats/fs）", Method: "GET", Path: "/_nodes/stats/fs"},
		{Label: "分片（_cat/shards）", Method: "GET", Path: "/_cat/shards?v"},
		{Label: "节点（_cat/nodes）", Method: "GET", Path: "/_cat/nodes?v"},
		{Label: "别名（_cat/aliases）", Method: "GET", Path: "/_cat/aliases?v"},
		{Label: "插件（_nodes/plugins）", Method: "GET", Path: "/_nodes/plugins"},
		{Label: "模板（_template）", Method: "GET", Path: "/_template"},
		{Label: "索引模板（_index_template）", Method: "GET", Path: "/_index_template"},
		{Label: "搜索全部（_search）", Method: "POST", Path: "/_search", Body: "{\n  \"query\": {\n    \"match_all\": {}\n  }\n}"},
		{Label: "分片分配概览（_cat/allocation）", Method: "GET", Path: "/_cat/allocation?v"},
		{Label: "线程池状态（_cat/thread_pool）", Method: "GET", Path: "/_cat/thread_pool?v"},
		{Label: "线程池统计（_nodes/stats/thread_pool）", Method: "GET", Path: "/_nodes/stats/thread_pool"},
		{Label: "待处理任务（_cluster/pending_tasks）", Method: "GET", Path: "/_cluster/pending_tasks"},
		{Label: "分片恢复进度（_cat/recovery）", Method: "GET", Path: "/_cat/recovery?v"},
		{Label: "分片分配诊断（_cluster/allocation/explain）", Method: "POST", Path: "/_cluster/allocation/explain", Body: "{\n  \"index\": \"<索引名>\",\n  \"shard\": 0,\n  \"primary\": true\n}"},
		{Label: "重试失败的分片分配（_cluster/reroute?retry_failed=true）", Method: "POST", Path: "/_cluster/reroute?retry_failed=true", Body: "{}"},
	}
}
