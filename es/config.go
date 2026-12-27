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
	"errors"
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
	// Environment tag (dev / test / staging / prod), optional warning colour
	// override and read-only lock. All optional in JSON so older configs,
	// imports and duplicates stay valid; an empty env normalises to dev and
	// read_only defaults to false.
	Env      string `json:"env,omitempty"`
	EnvColor string `json:"env_color,omitempty"`
	ReadOnly bool   `json:"read_only,omitempty"`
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
	// New connections start with the safest defaults: production environment
	// (red warning border) and read-only mode so an accidental click cannot
	// issue a write against a freshly added cluster. Users opt in to writes and
	// to a lower-risk environment explicitly in the connection editor.
	return Profile{
		Name:      "",
		URLs:      "http://localhost:9200",
		AuthMode:  AuthNone,
		TimeoutMs: int(DefaultTimeout / time.Millisecond),
		Env:       EnvProd,
		ReadOnly:  true,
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
	p.Env = NormalizeEnv(p.Env)
	p.EnvColor = NormalizeEnvColor(p.EnvColor)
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
	if u.User != nil {
		return "", errors.New("地址不能包含用户名或密码，请在认证配置中填写凭据")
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

// PrimaryAddress returns the first normalised node address of the profile,
// or an empty string when none is configured. The Any Request console uses it
// to prefill its API address field with the open cluster's node URL.
func (p Profile) PrimaryAddress() string {
	addrs := p.Addresses()
	if len(addrs) == 0 {
		return ""
	}
	return addrs[0]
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

// Environment tags shown in the sidebar, the top bar and the connection
// editor. They are display + risk hints only; the cluster itself is unchanged.
const (
	EnvDev     = "dev"
	EnvTest    = "test"
	EnvStaging = "staging"
	EnvProd    = "prod"
)

var envOptions = []string{EnvDev, EnvTest, EnvStaging, EnvProd}

// EnvOptions returns the selectable environment tags.
func EnvOptions() []string { return append([]string(nil), envOptions...) }

// NormalizeEnv canonicalises an environment tag; empty or unknown values
// become dev so old profiles keep a stable default.
func NormalizeEnv(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	for _, e := range envOptions {
		if v == e {
			return e
		}
	}
	return EnvDev
}

// EffectiveEnv returns the normalised environment tag (dev when unset).
func (p Profile) EffectiveEnv() string { return NormalizeEnv(p.Env) }

// IsProd reports whether the connection targets the production environment.
func (p Profile) IsProd() bool { return p.EffectiveEnv() == EnvProd }

// Warning border colour presets. Each connection can override the default;
// the default follows the environment tag so a production window is
// immediately recognisable (prod red, staging orange, test green, dev none).
var envColorOptions = []string{"", "red", "orange", "yellow", "green", "blue", "purple", "gray"}

var envColorHex = map[string]string{
	"":       "",
	"red":    "#dc2626",
	"orange": "#ea580c",
	"yellow": "#ca8a04",
	"green":  "#16a34a",
	"blue":   "#2563eb",
	"purple": "#7c3aed",
	"gray":   "#64748b",
}

// EnvColorOptions returns the supported border colour presets. The empty
// value means "follow the environment default".
func EnvColorOptions() []string { return append([]string(nil), envColorOptions...) }

// NormalizeEnvColor canonicalises a colour preset; unknown values become ""
// (follow the environment default).
func NormalizeEnvColor(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if _, ok := envColorHex[v]; ok {
		return v
	}
	return ""
}

// EnvColorHex maps a colour preset to its hex value.
func EnvColorHex(name string) string { return envColorHex[NormalizeEnvColor(name)] }

// EffectiveEnvColor returns the colour preset of the connection: the explicit
// override when set, otherwise the environment default.
func (p Profile) EffectiveEnvColor() string {
	if c := NormalizeEnvColor(p.EnvColor); c != "" {
		return c
	}
	switch p.EffectiveEnv() {
	case EnvProd:
		return "red"
	case EnvStaging:
		return "orange"
	case EnvTest:
		return "green"
	default:
		return ""
	}
}

// EffectiveEnvColorHex returns the hex colour of the warning border, or ""
// when the connection has no warning border.
func (p Profile) EffectiveEnvColorHex() string { return EnvColorHex(p.EffectiveEnvColor()) }

// WriteOp identifies one state-changing operation for the read-only guard.
type WriteOp string

const (
	WriteCreateIndex  WriteOp = "create_index"
	WriteDeleteIndex  WriteOp = "delete_index"
	WriteOpenIndex    WriteOp = "open_index"
	WriteCloseIndex   WriteOp = "close_index"
	WriteRefreshIndex WriteOp = "refresh_index"
	WriteFlushIndex   WriteOp = "flush_index"
	WriteForceMerge   WriteOp = "force_merge"
	WriteAddAlias     WriteOp = "add_alias"
	WriteRemoveAlias  WriteOp = "remove_alias"
	WriteConsoleReq   WriteOp = "console_request"
	WriteDocument     WriteOp = "document_write"
)

var writeOpLabels = map[WriteOp]string{
	WriteCreateIndex:  "创建索引",
	WriteDeleteIndex:  "删除索引",
	WriteOpenIndex:    "打开索引",
	WriteCloseIndex:   "关闭索引",
	WriteRefreshIndex: "Refresh 索引",
	WriteFlushIndex:   "Flush 索引",
	WriteForceMerge:   "Force Merge",
	WriteAddAlias:     "添加别名",
	WriteRemoveAlias:  "移除别名",
	WriteConsoleReq:   "任意请求写入",
	WriteDocument:     "文档写入",
}

// WriteOpLabel returns the short Chinese label of a write operation.
func WriteOpLabel(op WriteOp) string {
	if label, ok := writeOpLabels[op]; ok {
		return label
	}
	return string(op)
}

// ErrReadOnly is returned when a write operation is attempted on a read-only
// connection profile.
var ErrReadOnly = errors.New("只读模式已开启，禁止执行写操作")

// GuardWrite returns an error when the profile is locked read-only. It is the
// last line of defence: the state and UI layers check the same rule first so
// users get immediate feedback without a network round-trip.
func (p Profile) GuardWrite(op WriteOp) error {
	if !p.ReadOnly {
		return nil
	}
	return fmt.Errorf("%w：%s", ErrReadOnly, WriteOpLabel(op))
}

// readOnlyPostSuffixes are the POST endpoints that only read cluster state or
// execute a search/analysis request. Everything else (POST _delete_by_query,
// _update, _bulk, _close, _refresh, _aliases, _cluster/settings, _reindex,
// _snapshot, ...) mutates the cluster or its data and is blocked for
// read-only connections just like PUT / DELETE / PATCH.
var readOnlyPostSuffixes = []string{
	"/_search",
	"/_msearch",
	"/_search/template",
	"/_msearch/template",
	"/_search/scroll",
	"/_search_shards",
	"/_count",
	"/_validate/query",
	"/_explain",
	"/_analyze",
	"/_field_caps",
	"/_mget",
	"/_termvectors",
	"/_mtermvectors",
	"/_rank_eval",
	"/_render/template",
	"/_ingest/pipeline/_simulate",
	"/_eql/search",
	"/_sql",
}

// IsReadOnlyConsoleRequest reports whether an Any Request call is safe on a
// read-only profile. GET / HEAD / OPTIONS are always reads; POST is a read
// only for the known search / lookup / analysis endpoints above. Every other
// method, including mutation-capable POST endpoints, is classified as a write.
func IsReadOnlyConsoleRequest(method, path string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case "", "GET", "HEAD", "OPTIONS":
		return true
	case "POST":
		p := strings.TrimSpace(path)
		if i := strings.IndexAny(p, "?#"); i >= 0 {
			p = p[:i]
		}
		if decoded, err := url.PathUnescape(p); err == nil {
			p = decoded
		}
		p = "/" + strings.Trim(strings.ToLower(p), "/")
		if p == "/" || strings.Contains(p, "..") || strings.Contains(p, "//") {
			return false
		}
		for _, suffix := range readOnlyPostSuffixes {
			if p == suffix || strings.HasSuffix(p, suffix) {
				return true
			}
		}
		// Document-level explain POSTs carry the document ID after _explain.
		return strings.Contains(p, "/_explain/")
	default:
		return false
	}
}
