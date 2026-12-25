// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"encoding/json"
	"sort"
	"strings"
)

// Safety caps for generic response tables, keeping very large JSON payloads
// from allocating unbounded cell data.
const (
	rawTableMaxRows = 5000
	rawTableMaxCols = 80
)

// TableData is a generic tabular projection of a JSON response used by the
// Any Request console's table view.
type TableData struct {
	Columns   []string
	Rows      [][]string
	Truncated bool
}

// RawTable projects raw JSON text into rows and columns. It understands
// Elasticsearch search responses (hits.hits with _index / _id / _score and
// flattened _source columns), arrays of JSON values (objects become rows
// keyed by their flattened fields) and plain objects (flattened key / value
// rows). ok is false when raw is not valid JSON.
func RawTable(raw string) (*TableData, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, false
	}
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, false
	}
	switch v := root.(type) {
	case map[string]any:
		if hits, ok := v["hits"].(map[string]any); ok {
			if _, ok := hits["hits"].([]any); ok {
				if res, err := ParseSearchResponse([]byte(trimmed)); err == nil {
					return searchResultTableData(res), true
				}
			}
		}
		return objectTableData(v), true
	case []any:
		return arrayTableData(v), true
	default:
		return &TableData{Columns: []string{"值"}, Rows: [][]string{{FormatValue(v)}}}, true
	}
}

func searchResultTableData(res *SearchResult) *TableData {
	fields := res.Columns(0)
	truncated := false
	if max := rawTableMaxCols - 3; len(fields) > max {
		fields = fields[:max]
		truncated = true
	}
	cols := make([]string, 0, 3+len(fields))
	cols = append(cols, "_index", "_id", "_score")
	cols = append(cols, fields...)

	hits := res.Hits
	if len(hits) > rawTableMaxRows {
		hits = hits[:rawTableMaxRows]
		truncated = true
	}
	rows := make([][]string, 0, len(hits))
	for _, h := range hits {
		flat := FlattenDoc(h.Source)
		row := make([]string, len(cols))
		row[0], row[1], row[2] = h.Index, h.ID, h.Value("_score")
		for i, f := range fields {
			row[3+i] = flat[f]
		}
		rows = append(rows, row)
	}
	return &TableData{Columns: cols, Rows: rows, Truncated: truncated}
}

func arrayTableData(items []any) *TableData {
	if len(items) == 0 {
		return &TableData{Columns: []string{"值"}}
	}
	hasObject := false
	for _, item := range items {
		if _, ok := item.(map[string]any); ok {
			hasObject = true
			break
		}
	}
	if !hasObject {
		n := len(items)
		truncated := false
		if n > rawTableMaxRows {
			n = rawTableMaxRows
			truncated = true
		}
		rows := make([][]string, 0, n)
		for _, item := range items[:n] {
			rows = append(rows, []string{FormatValue(item)})
		}
		return &TableData{Columns: []string{"值"}, Rows: rows, Truncated: truncated}
	}

	flats := make([]map[string]string, len(items))
	seen := map[string]bool{}
	for i, item := range items {
		if m, ok := item.(map[string]any); ok {
			flat := FlattenDoc(m)
			flats[i] = flat
			for k := range flat {
				seen[k] = true
			}
			continue
		}
		flat := map[string]string{"值": FormatValue(item)}
		flats[i] = flat
		seen["值"] = true
	}
	cols := make([]string, 0, len(seen))
	for k := range seen {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	truncated := false
	if len(cols) > rawTableMaxCols {
		cols = cols[:rawTableMaxCols]
		truncated = true
	}
	n := len(items)
	if n > rawTableMaxRows {
		n = rawTableMaxRows
		truncated = true
	}
	rows := make([][]string, 0, n)
	for i := 0; i < n; i++ {
		row := make([]string, len(cols))
		for j, col := range cols {
			row[j] = flats[i][col]
		}
		rows = append(rows, row)
	}
	return &TableData{Columns: cols, Rows: rows, Truncated: truncated}
}

func objectTableData(m map[string]any) *TableData {
	flat := FlattenDoc(m)
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	truncated := false
	if len(keys) > rawTableMaxRows {
		keys = keys[:rawTableMaxRows]
		truncated = true
	}
	rows := make([][]string, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, []string{k, flat[k]})
	}
	return &TableData{Columns: []string{"字段", "值"}, Rows: rows, Truncated: truncated}
}
