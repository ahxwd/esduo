// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/storage"
)

const defaultConsoleBody = "{\n  \"query\": {\n    \"match_all\": {}\n  }\n}"

// ConsoleData is the per-profile state of the Any Request console.
type ConsoleData struct {
	ProfileID string
	// BaseURL is the open cluster's primary node address used to prefill and
	// keep the API address field on the active connection.
	BaseURL  string
	Method   *ui.Signal[string]
	Path     *ui.Signal[string]
	Body     *ui.Signal[string]
	Pretty   *ui.Signal[bool]
	ViewMode *ui.Signal[string] // json | table
	Result   *ui.Signal[*es.RawResult]
	Loading  *ui.Signal[bool]
	Err      *ui.Signal[string]
	History  *ui.Signal[[]storage.RequestHistoryEntry]
	seq      int
}

func newConsoleData(profileID, baseURL string, history []storage.RequestHistoryEntry) *ConsoleData {
	if history == nil {
		history = []storage.RequestHistoryEntry{}
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	initialPath := es.ConsoleRequestURL(baseURL, "_search")
	if initialPath == "" {
		initialPath = "_search"
	}
	return &ConsoleData{
		ProfileID: profileID,
		BaseURL:   baseURL,
		Method:    ui.NewSignal("POST"),
		Path:      ui.NewSignal(initialPath),
		Body:      ui.NewSignal(defaultConsoleBody),
		Pretty:    ui.NewSignal(true),
		ViewMode:  ui.NewSignal("json"),
		Result:    ui.NewSignal[*es.RawResult](nil),
		Loading:   ui.NewSignal(false),
		Err:       ui.NewSignal(""),
		History:   ui.NewSignalFunc(history, slices.Equal),
	}
}

// SyncBaseURL keeps the API address field prefilled with the active
// profile's primary node address. Relative paths and addresses pointing at
// the previous node are rewritten to the new address; a user-edited foreign
// URL is left untouched.
func (d *ConsoleData) SyncBaseURL(base string) {
	if d == nil {
		return
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" || d.BaseURL == base {
		return
	}
	old := d.BaseURL
	d.BaseURL = base
	cur := strings.TrimSpace(d.Path.Peek())
	rest := ""
	matchesOld := old != "" && strings.HasPrefix(cur, old)
	if matchesOld {
		rest = strings.TrimPrefix(cur, old)
		matchesOld = rest == "" || strings.HasPrefix(rest, "/") || strings.HasPrefix(rest, "?")
	}
	switch {
	case cur == "":
		d.Path.Set(es.ConsoleRequestURL(base, "_search"))
	case matchesOld:
		if rest == "" {
			rest = "/_search"
		} else if strings.HasPrefix(rest, "?") {
			rest = "/" + rest
		}
		d.Path.Set(base + rest)
	case !strings.Contains(cur, "://"):
		d.Path.Set(es.ConsoleRequestURL(base, cur))
	}
}

// ApplyHistory fills the console form from a history entry.
func (d *ConsoleData) ApplyHistory(e storage.RequestHistoryEntry) {
	if d == nil {
		return
	}
	if strings.TrimSpace(e.Method) != "" {
		d.Method.Set(strings.ToUpper(strings.TrimSpace(e.Method)))
	}
	d.Path.Set(es.ConsoleRequestURL(d.BaseURL, e.Path))
	d.Body.Set(e.Body)
	d.Result.Set(nil)
	d.Err.Set("")
}

// ApplyPreset fills the console form from a preset request.
func (d *ConsoleData) ApplyPreset(p es.RawPreset) {
	if d == nil {
		return
	}
	d.Method.Set(strings.ToUpper(strings.TrimSpace(p.Method)))
	d.Path.Set(es.ConsoleRequestURL(d.BaseURL, p.Path))
	d.Body.Set(p.Body)
	d.Result.Set(nil)
	d.Err.Set("")
}

// SendConsole validates and sends the console request in the background.
func (s *AppState) SendConsole(c *ui.Context, profileID string) {
	rt := s.Runtime(profileID)
	d := rt.Console
	p, ok := s.Profile(profileID)
	if !ok {
		d.Err.Set(tr("连接配置不存在"))
		return
	}
	method := strings.ToUpper(strings.TrimSpace(d.Method.Peek()))
	if method == "" {
		method = "GET"
	}
	rawPath := strings.TrimSpace(d.Path.Peek())
	if rawPath == "" {
		d.Err.Set(tr("请求地址不能为空，例如 http://localhost:9200/_cluster/health"))
		return
	}
	path, err := es.ResolveConsoleTarget(p, rawPath)
	if err != nil {
		d.Err.Set(err.Error())
		return
	}
	// Read-only profiles keep Any Request usable for reads (GET / HEAD and
	// read-only POST search / lookup / analyze endpoints) while write methods
	// and mutation-capable POST endpoints (delete_by_query, bulk, close, ...)
	// are blocked before any network call.
	if !es.IsReadOnlyConsoleRequest(method, path) {
		if err := p.GuardWrite(es.WriteConsoleReq); err != nil {
			d.Err.Set(es.FriendlyError(err))
			return
		}
	}
	rawBody := d.Body.Peek()
	if err := es.ValidateJSONBody(rawBody); err != nil {
		d.Err.Set(err.Error())
		return
	}
	compact, err := es.CompactJSONBody(rawBody)
	if err != nil {
		d.Err.Set(err.Error())
		return
	}
	if d.Pretty.Peek() && compact != "" {
		if pretty, ok := es.PrettyJSON([]byte(compact)); ok {
			d.Body.Set(pretty)
		}
	}

	d.seq++
	seq := d.seq
	d.Loading.Set(true)
	d.Err.Set("")
	s.Debugf("console", tr("发送请求 %s %s"), method, path)

	RunAsync(c, 60*time.Second, func(ctx context.Context) (*es.RawResult, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return client.Raw(ctx, method, path, compact)
	}, func(res *es.RawResult, err error) {
		if d.seq != seq {
			return
		}
		d.Loading.Set(false)
		if err != nil {
			msg := es.FriendlyError(err)
			d.Err.Set(msg)
			d.Result.Set(nil)
			s.Debugf("console", tr("请求失败 %s %s：%s"), method, path, msg)
			return
		}
		d.Result.Set(res)
		s.Debugf("console", tr("请求完成 %s %s → HTTP %d（%d ms，%d 字节）"), res.Method, res.Path, res.Status, res.DurationMs, res.Bytes)
		entries := storage.PushRequestHistory(d.History.Peek(), storage.RequestHistoryEntry{
			ProfileID: d.ProfileID, Method: res.Method, Path: res.Path, Body: compact, Status: res.Status,
		})
		d.History.Set(entries)
		if s.Store != nil {
			if serr := s.Store.SaveRequestHistoryFor(d.ProfileID, entries); serr != nil {
				s.Debugf("console", tr("保存请求历史失败：%s"), serr.Error())
			}
		}
	})
}
