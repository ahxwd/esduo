// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/storage"
)

// ClauseRow is one editable filter row in the structured query builder. Each
// field is its own signal so typing in one row only re-renders that row.
type ClauseRow struct {
	ID     int
	Bool   *ui.Signal[string]
	Field  *ui.Signal[string]
	Op     *ui.Signal[string]
	Value  *ui.Signal[string]
	LowOp  *ui.Signal[string]
	Low    *ui.Signal[string]
	HighOp *ui.Signal[string]
	High   *ui.Signal[string]
}

// Snapshot reads the row's current values into a protocol clause.
func (r *ClauseRow) Snapshot() es.Clause {
	return es.Clause{
		Bool:   r.Bool.Peek(),
		Field:  r.Field.Peek(),
		Op:     r.Op.Peek(),
		Value:  r.Value.Peek(),
		LowOp:  r.LowOp.Peek(),
		Low:    r.Low.Peek(),
		HighOp: r.HighOp.Peek(),
		High:   r.High.Peek(),
	}
}

// QueryData is the per-tab state of the structured query page.
type QueryData struct {
	ProfileID string
	TabID     string

	Index         *ui.Signal[string]
	Fields        *ui.Signal[[]es.FieldInfo]
	FieldsLoading *ui.Signal[bool]
	FieldsErr     *ui.Signal[string]
	Clauses       *ui.Signal[[]*ClauseRow]
	Size          *ui.Signal[string]
	Output        *ui.Signal[string] // table | json
	ShowSource    *ui.Signal[bool]
	Result        *ui.Signal[*es.SearchResult]
	Loading       *ui.Signal[bool]
	Loaded        *ui.Signal[bool]
	Err           *ui.Signal[string]
	SourceJSON    *ui.Signal[string]

	rowSeq  int
	seq     int
	fieldsQ int
}

func newQueryData(profileID, tabID, index string, defaultSize int) *QueryData {
	if defaultSize < 1 {
		defaultSize = storage.DefaultPageSize
	}
	index = es.NormalizeIndexExpr(index)
	d := &QueryData{
		ProfileID:     profileID,
		TabID:         tabID,
		Index:         ui.NewSignal(index),
		Fields:        ui.NewSignalFunc([]es.FieldInfo{}, slices.Equal),
		FieldsLoading: ui.NewSignal(false),
		FieldsErr:     ui.NewSignal(""),
		Clauses:       ui.NewSignalFunc([]*ClauseRow{}, slices.Equal),
		Size:          ui.NewSignal(strconv.Itoa(defaultSize)),
		Output:        ui.NewSignal("table"),
		ShowSource:    ui.NewSignal(false),
		Result:        ui.NewSignal[*es.SearchResult](nil),
		Loading:       ui.NewSignal(false),
		Loaded:        ui.NewSignal(false),
		Err:           ui.NewSignal(""),
		SourceJSON:    ui.NewSignal(""),
	}
	d.Clauses.Set([]*ClauseRow{d.newRow(es.BoolMust, "match_all", es.OpMatchAll)})
	return d
}

func (d *QueryData) newRow(boolSlot, field, op string) *ClauseRow {
	d.rowSeq++
	return &ClauseRow{
		ID:     d.rowSeq,
		Bool:   ui.NewSignal(boolSlot),
		Field:  ui.NewSignal(field),
		Op:     ui.NewSignal(op),
		Value:  ui.NewSignal(""),
		LowOp:  ui.NewSignal("gte"),
		Low:    ui.NewSignal(""),
		HighOp: ui.NewSignal("lte"),
		High:   ui.NewSignal(""),
	}
}

// QueryDataFor returns the structured query state of a tab, or nil.
func (s *AppState) QueryDataFor(tabID string) *QueryData {
	return s.queryData[tabID]
}

// AddQueryClause appends an empty query_string row on all fields.
func (s *AppState) AddQueryClause(tabID string) {
	d := s.queryData[tabID]
	if d == nil {
		return
	}
	rows := append(append([]*ClauseRow(nil), d.Clauses.Peek()...), d.newRow(es.BoolMust, "_all", es.OpQueryString))
	d.Clauses.Set(rows)
}

// RemoveQueryClause removes a filter row; removing the last row leaves one
// match_all row so the builder is never empty.
func (s *AppState) RemoveQueryClause(tabID string, id int) {
	d := s.queryData[tabID]
	if d == nil {
		return
	}
	rows := make([]*ClauseRow, 0, len(d.Clauses.Peek()))
	for _, r := range d.Clauses.Peek() {
		if r.ID != id {
			rows = append(rows, r)
		}
	}
	if len(rows) == 0 {
		rows = append(rows, d.newRow(es.BoolMust, "match_all", es.OpMatchAll))
	}
	d.Clauses.Set(rows)
}

// LoadQueryFields reloads the mapping of the selected query index.
func (s *AppState) LoadQueryFields(c *ui.Context, tabID string) {
	d := s.queryData[tabID]
	if d == nil {
		return
	}
	p, ok := s.Profile(d.ProfileID)
	if !ok {
		return
	}
	index := strings.TrimSpace(d.Index.Peek())
	if index == "" {
		index = "_all"
		d.Index.Set("_all")
	}
	d.fieldsQ++
	seq := d.fieldsQ
	d.FieldsErr.Set("")
	if index == "_all" || strings.ContainsAny(index, "*,") {
		// Wildcards and _all have no single mapping; keep the current list
		// usable by resetting to empty so only match_all/_all remain.
		d.Fields.Set([]es.FieldInfo{})
		d.FieldsLoading.Set(false)
		return
	}
	d.FieldsLoading.Set(true)
	RunAsync(c, 20*time.Second, func(ctx context.Context) ([]es.FieldInfo, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.GetFields(ctx, client, index)
	}, func(fields []es.FieldInfo, err error) {
		if d.fieldsQ != seq {
			return
		}
		d.FieldsLoading.Set(false)
		if err != nil {
			d.FieldsErr.Set(es.FriendlyError(err))
			return
		}
		d.Fields.Set(fields)
	})
}

// RunQuery validates the rows, builds the query DSL and runs the search.
func (s *AppState) RunQuery(c *ui.Context, tabID string) {
	d := s.queryData[tabID]
	if d == nil {
		return
	}
	p, ok := s.Profile(d.ProfileID)
	if !ok {
		d.Err.Set(tr("连接配置不存在"))
		return
	}
	size, err := parsePageSize(d.Size.Peek())
	if err != nil {
		d.Err.Set(err.Error())
		return
	}
	rows := d.Clauses.Peek()
	clauses := make([]es.Clause, 0, len(rows))
	for i, r := range rows {
		cl := r.Snapshot()
		if verr := es.ValidateClause(cl); verr != nil {
			d.Err.Set(fmt.Sprintf(tr("第 %d 条条件：%s"), i+1, verr.Error()))
			return
		}
		clauses = append(clauses, cl)
	}
	body := es.BuildSearchBody(clauses, 0, size, "", false)
	if raw, merr := json.MarshalIndent(body, "", "  "); merr == nil {
		d.SourceJSON.Set(string(raw))
	}
	index := es.NormalizeIndexExpr(d.Index.Peek())
	d.seq++
	seq := d.seq
	d.Loading.Set(true)
	d.Err.Set("")
	s.Debugf("query", tr("结构化查询 %s：%s"), index, compactJSON(body))

	RunAsync(c, 30*time.Second, func(ctx context.Context) (*es.SearchResult, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.Search(ctx, client, index, body)
	}, func(res *es.SearchResult, err error) {
		if d.seq != seq {
			return
		}
		d.Loading.Set(false)
		if err != nil {
			d.Err.Set(es.FriendlyError(err))
			s.Debugf("query", tr("结构化查询失败 %s：%s"), index, es.FriendlyError(err))
			return
		}
		d.Result.Set(res)
		d.Loaded.Set(true)
		s.Debugf("query", tr("结构化查询成功 %s：%s"), index, res.Summary())
	})
}

func compactJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
