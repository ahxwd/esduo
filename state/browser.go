// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/storage"
)

// BrowserData is the per-tab state of a document browser: the query form,
// loaded mapping fields, latest search result and selected row.
type BrowserData struct {
	TabID     string
	ProfileID string
	Index     string

	Query     *ui.Signal[string]
	Size      *ui.Signal[string]
	SortField *ui.Signal[string]
	SortDesc  *ui.Signal[bool]
	From      *ui.Signal[int]
	Fields    *ui.Signal[[]es.FieldInfo]
	FieldsErr *ui.Signal[string]
	Result    *ui.Signal[*es.SearchResult]
	Loading   *ui.Signal[bool]
	Loaded    *ui.Signal[bool]
	Err       *ui.Signal[string]
	Selected  *ui.Signal[int]
	seq       int
	fieldsSeq int
}

func newBrowserData(profileID, tabID, index string, defaultSize int) *BrowserData {
	if defaultSize < 1 {
		defaultSize = storage.DefaultPageSize
	}
	return &BrowserData{
		TabID:     tabID,
		ProfileID: profileID,
		Index:     index,
		Query:     ui.NewSignal(""),
		Size:      ui.NewSignal(strconv.Itoa(defaultSize)),
		SortField: ui.NewSignal(""),
		SortDesc:  ui.NewSignal(false),
		From:      ui.NewSignal(0),
		Fields:    ui.NewSignalFunc([]es.FieldInfo{}, slices.Equal),
		FieldsErr: ui.NewSignal(""),
		Result:    ui.NewSignal[*es.SearchResult](nil),
		Loading:   ui.NewSignal(false),
		Loaded:    ui.NewSignal(false),
		Err:       ui.NewSignal(""),
		Selected:  ui.NewSignal(-1),
	}
}

// BrowserDataFor returns the state of a browser tab, or nil.
func (s *AppState) BrowserDataFor(tabID string) *BrowserData {
	return s.browserData[tabID]
}

// BrowserSearchBody builds the _search body for the browser's query string,
// paging and optional sort field.
func BrowserSearchBody(query string, from, size int, sortField string, sortDesc bool) map[string]any {
	if from < 0 {
		from = 0
	}
	if size < 1 {
		size = storage.DefaultPageSize
	}
	q := strings.TrimSpace(query)
	var queryObj any
	if q == "" {
		queryObj = map[string]any{"match_all": map[string]any{}}
	} else {
		queryObj = map[string]any{"query_string": map[string]any{"query": q}}
	}
	body := map[string]any{"query": queryObj, "from": from, "size": size}
	if sf := strings.TrimSpace(sortField); sf != "" {
		order := "asc"
		if sortDesc {
			order = "desc"
		}
		body["sort"] = []any{map[string]any{sf: map[string]any{"order": order}}}
	}
	return body
}

// parsePageSize validates the "每页条数" input.
func parsePageSize(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 || n > storage.MaxPageSize {
		return 0, errors.New(tr("每页条数需为 1–10000 的整数"))
	}
	return n, nil
}

// LoadBrowserFields loads the index mapping for the sort-field suggestions.
func (s *AppState) LoadBrowserFields(c *ui.Context, tabID string) {
	b := s.browserData[tabID]
	if b == nil {
		return
	}
	p, ok := s.Profile(b.ProfileID)
	if !ok {
		return
	}
	index := b.Index
	b.fieldsSeq++
	seq := b.fieldsSeq
	b.FieldsErr.Set("")
	RunAsync(c, 20*time.Second, func(ctx context.Context) ([]es.FieldInfo, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.GetFields(ctx, client, index)
	}, func(fields []es.FieldInfo, err error) {
		if b.fieldsSeq != seq {
			return
		}
		if err != nil {
			// The index may be a wildcard or alias expression without a
			// single mapping; sorting by meta fields still works.
			b.FieldsErr.Set(es.FriendlyError(err))
			return
		}
		b.Fields.Set(fields)
	})
}

// SearchBrowser runs the current browser form and updates the tab's result.
func (s *AppState) SearchBrowser(c *ui.Context, tabID string) {
	b := s.browserData[tabID]
	if b == nil {
		return
	}
	p, ok := s.Profile(b.ProfileID)
	if !ok {
		b.Err.Set(tr("连接配置不存在"))
		return
	}
	size, err := parsePageSize(b.Size.Peek())
	if err != nil {
		b.Err.Set(err.Error())
		return
	}
	from := b.From.Peek()
	if from < 0 {
		from = 0
		b.From.Set(0)
	}
	query := b.Query.Peek()
	sortField := b.SortField.Peek()
	sortDesc := b.SortDesc.Peek()
	index := b.Index
	body := BrowserSearchBody(query, from, size, sortField, sortDesc)

	b.seq++
	seq := b.seq
	b.Loading.Set(true)
	b.Err.Set("")
	s.Debugf("browser", tr("搜索 %s：query=%q from=%d size=%d sort=%s"), index, query, from, size, sortField)

	RunAsync(c, 30*time.Second, func(ctx context.Context) (*es.SearchResult, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.Search(ctx, client, index, body)
	}, func(res *es.SearchResult, err error) {
		if b.seq != seq {
			return
		}
		b.Loading.Set(false)
		if err != nil {
			b.Err.Set(es.FriendlyError(err))
			b.Result.Set(nil)
			b.Selected.Set(-1)
			s.Debugf("browser", tr("搜索失败 %s：%s"), index, es.FriendlyError(err))
			return
		}
		b.Result.Set(res)
		b.Loaded.Set(true)
		b.Selected.Set(-1)
		s.Debugf("browser", tr("搜索成功 %s：%s"), index, res.Summary())
	})
}

// BrowserPage moves the browser one page forward (delta=1) or back (-1).
func (s *AppState) BrowserPage(c *ui.Context, tabID string, delta int) {
	b := s.browserData[tabID]
	if b == nil {
		return
	}
	size, err := parsePageSize(b.Size.Peek())
	if err != nil {
		b.Err.Set(err.Error())
		return
	}
	from := b.From.Peek() + delta*size
	if from < 0 {
		from = 0
	}
	b.From.Set(from)
	s.SearchBrowser(c, tabID)
}

// BrowserFirstPage resets paging to the first page and searches.
func (s *AppState) BrowserFirstPage(c *ui.Context, tabID string) {
	b := s.browserData[tabID]
	if b == nil {
		return
	}
	b.From.Set(0)
	s.SearchBrowser(c, tabID)
}
