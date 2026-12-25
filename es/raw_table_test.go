// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"slices"
	"testing"
)

func TestRawTableSearchResponse(t *testing.T) {
	raw := `{"took":2,"timed_out":false,"_shards":{"total":1,"successful":1,"failed":0},
		"hits":{"total":{"value":2,"relation":"eq"},"max_score":1.5,"hits":[
			{"_index":"logs","_id":"a","_score":1.5,"_source":{"message":"hello","nested":{"path":"/x"}}},
			{"_index":"logs","_id":"b","_source":{"message":"world"}}
		]}}`
	tbl, ok := RawTable(raw)
	if !ok {
		t.Fatal("search response was not tabular")
	}
	wantCols := []string{"_index", "_id", "_score", "message", "nested.path"}
	if !slices.Equal(tbl.Columns, wantCols) {
		t.Fatalf("columns = %v, want %v", tbl.Columns, wantCols)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(tbl.Rows))
	}
	if got := tbl.Rows[0]; !slices.Equal(got, []string{"logs", "a", "1.5", "hello", "/x"}) {
		t.Errorf("row 0 = %v", got)
	}
	if got := tbl.Rows[1]; !slices.Equal(got, []string{"logs", "b", "-", "world", ""}) {
		t.Errorf("row 1 = %v", got)
	}
}

func TestRawTableArrayOfObjects(t *testing.T) {
	raw := `[{"index":"logs","health":"green","docs.count":12},
		{"index":"orders","health":"yellow","aliases":"orders-live","docs.count":3}]`
	tbl, ok := RawTable(raw)
	if !ok {
		t.Fatal("array response was not tabular")
	}
	wantCols := []string{"aliases", "docs.count", "health", "index"}
	if !slices.Equal(tbl.Columns, wantCols) {
		t.Fatalf("columns = %v, want %v", tbl.Columns, wantCols)
	}
	if len(tbl.Rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(tbl.Rows))
	}
	if got := tbl.Rows[0]; !slices.Equal(got, []string{"", "12", "green", "logs"}) {
		t.Errorf("row 0 = %v", got)
	}
	if got := tbl.Rows[1]; !slices.Equal(got, []string{"orders-live", "3", "yellow", "orders"}) {
		t.Errorf("row 1 = %v", got)
	}
}

func TestRawTableObjectAndScalars(t *testing.T) {
	tbl, ok := RawTable(`{"cluster_name":"demo","number_of_nodes":3,"nested":{"up":true}}`)
	if !ok {
		t.Fatal("object response was not tabular")
	}
	if !slices.Equal(tbl.Columns, []string{"字段", "值"}) {
		t.Fatalf("object columns = %v", tbl.Columns)
	}
	want := [][]string{
		{"cluster_name", "demo"},
		{"nested.up", "true"},
		{"number_of_nodes", "3"},
	}
	if len(tbl.Rows) != 3 {
		t.Fatalf("object rows = %v", tbl.Rows)
	}
	for i, wantRow := range want {
		if !slices.Equal(tbl.Rows[i], wantRow) {
			t.Errorf("object row %d = %v, want %v", i, tbl.Rows[i], wantRow)
		}
	}

	tbl, ok = RawTable(`["a", 2, true]`)
	if !ok || !slices.Equal(tbl.Columns, []string{"值"}) || len(tbl.Rows) != 3 {
		t.Errorf("scalar array table = %+v ok=%v", tbl, ok)
	}
	if got := tbl.Rows[1]; !slices.Equal(got, []string{"2"}) {
		t.Errorf("scalar row = %v", got)
	}

	if _, ok := RawTable(`not json`); ok {
		t.Error("non-JSON input should not be tabular")
	}
	if _, ok := RawTable(`   `); ok {
		t.Error("blank input should not be tabular")
	}
}
