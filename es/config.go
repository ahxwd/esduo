// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

// Package es holds EsDuo's Elasticsearch protocol and domain layer. It has
// no dependency on the UI toolkit or on local storage so every request
// builder and response parser can be tested against httptest servers.
package es

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"
)

// DefaultTimeout is used when a profile does not set its own timeout.
const DefaultTimeout = 10 * time.Second

// MaxTimeout caps a profile's request timeout.
const MaxTimeout = 120 * time.Second

// Auth modes shown in the connection dialog.
const (
	AuthNone   = "none"
	AuthBasic  = "basic"
	AuthAPIKey = "apikey"
)

// Profile is one saved Elasticsearch connection. Passwords and API keys are
// kept out of connections.json and stored in credentials.json (0600).
type Profile struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	URLs               string `json:"urls"`
	AuthMode           string `json:"auth_mode,omitempty"` // none | basic | apikey
	Username           string `json:"username,omitempty"`
	Password           string `json:"password,omitempty"`
	APIKey             string `json:"api_key,omitempty"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty"`
	TimeoutMs          int    `json:"timeout_ms,omitempty"`
	// Folder is the user-created sidebar folder this connection belongs to.
	Folder string `json:"folder,omitempty"`
}

// NewID returns a random 16-character hex identifier.
func NewID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("p%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}

// NewProfile returns a profile prefilled with the conventional local node.
func NewProfile() Profile {
	return Profile{
		Name:      "",
		URLs:      "http://localhost:9200",
		AuthMode:  AuthNone,
		TimeoutMs: int(DefaultTimeout / time.Millisecond),
	}
}

// Clone returns a deep copy of the profile.
func (p Profile) Clone() Profile { return p }

// EffectiveAuthMode normalises the auth mode, inferring it from filled
// credentials when an older profile did not store one.
func (p Profile) EffectiveAuthMode() string {
	switch strings.ToLower(strings.TrimSpace(p.AuthMode)) {
	case AuthBasic:
		return AuthBasic
	case AuthAPIKey:
		return AuthAPIKey
	case AuthNone:
		return AuthNone
	}
	if strings.TrimSpace(p.APIKey) != "" {
		return AuthAPIKey
	}
	if strings.TrimSpace(p.Username) != "" {
		return AuthBasic
	}
	return AuthNone
}

// EffectiveTimeout returns the request timeout clamped to a sane range.
func (p Profile) EffectiveTimeout() time.Duration {
	ms := p.TimeoutMs
	if ms <= 0 {
		return DefaultTimeout
	}
	d := time.Duration(ms) * time.Millisecond
	if d > MaxTimeout {
		return MaxTimeout
	}
	return d
}

// Normalize trims fields, fills defaults and canonicalises every address.
func (p *Profile) Normalize() {
	p.ID = strings.TrimSpace(p.ID)
	if p.ID == "" {
		p.ID = NewID()
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Username = strings.TrimSpace(p.Username)
	p.APIKey = strings.TrimSpace(p.APIKey)
	p.AuthMode = p.EffectiveAuthMode()
	p.Folder = strings.TrimSpace(p.Folder)
	if p.TimeoutMs <= 0 {
		p.TimeoutMs = int(DefaultTimeout / time.Millisecond)
	}
	if max := int(MaxTimeout / time.Millisecond); p.TimeoutMs > max {
		p.TimeoutMs = max
	}
	addrs := splitAddresses(p.URLs)
	cleaned := make([]string, 0, len(addrs))
	seen := map[string]bool{}
	for _, raw := range addrs {
		u, err := NormalizeURL(raw)
		if err != nil {
			continue
		}
		if seen[u] {
			continue
		}
		seen[u] = true
		cleaned = append(cleaned, u)
	}
	p.URLs = strings.Join(cleaned, ", ")
	if p.Name == "" {
		if len(cleaned) > 0 {
			host := cleaned[0]
			if u, err := url.Parse(cleaned[0]); err == nil && u.Host != "" {
				host = u.Host
			}
			p.Name = host
		} else {
			p.Name = "Elasticsearch"
		}
	}
}

func splitAddresses(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';' || r == ' ' || r == '\t' || r == '\r'
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f != "" {
			out = append(out, f)
		}
	}
	return out
}

// NormalizeURL adds a default http scheme and removes any trailing slash.
func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("地址为空")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("地址 %q 无效：%w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("地址 %q 仅支持 http 或 https", raw)
	}
	if u.Host == "" {
		return "", fmt.Errorf("地址 %q 缺少主机名", raw)
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

// Addresses returns the normalised node addresses of the profile.
func (p Profile) Addresses() []string {
	parts := splitAddresses(p.URLs)
	out := make([]string, 0, len(parts))
	for _, raw := range parts {
		if u, err := NormalizeURL(raw); err == nil {
			out = append(out, u)
		}
	}
	return out
}

// Validate returns human-readable configuration problems; empty means valid.
func (p Profile) Validate() []string {
	var problems []string
	if strings.TrimSpace(p.Name) == "" {
		problems = append(problems, "请填写连接名称")
	}
	addrs := splitAddresses(p.URLs)
	if len(addrs) == 0 {
		problems = append(problems, "至少填写一个节点地址，例如 http://localhost:9200")
	}
	for _, raw := range addrs {
		if _, err := NormalizeURL(raw); err != nil {
			problems = append(problems, err.Error())
		}
	}
	mode := p.EffectiveAuthMode()
	if mode == AuthBasic && strings.TrimSpace(p.Username) == "" {
		problems = append(problems, "Basic 认证需要填写用户名")
	}
	if mode == AuthAPIKey && strings.TrimSpace(p.APIKey) == "" {
		problems = append(problems, "API Key 认证需要填写 API Key")
	}
	return problems
}

// DisplayURLs renders the profile's addresses for compact labels.
func (p Profile) DisplayURLs() string {
	addrs := p.Addresses()
	if len(addrs) == 0 {
		return strings.TrimSpace(p.URLs)
	}
	if len(addrs) == 1 {
		return addrs[0]
	}
	return fmt.Sprintf("%s +%d", addrs[0], len(addrs)-1)
}

// AuthLabel returns a short authentication badge.
func (p Profile) AuthLabel() string {
	switch p.EffectiveAuthMode() {
	case AuthBasic:
		return "Basic"
	case AuthAPIKey:
		return "API Key"
	default:
		return "无认证"
	}
}

// SortStrings returns a sorted copy of in.
func SortStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
