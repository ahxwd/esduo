// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

func seedConsoleResult(t *testing.T, st *state.AppState, profileID, body string) {
	t.Helper()
	pretty, ok := es.PrettyJSON([]byte(body))
	if !ok {
		pretty = body
	}
	st.Runtime(profileID).Console.Result.Set(&es.RawResult{
		Method: "GET", Path: "_cat/indices", Address: "http://127.0.0.1:9200",
		Status: 200, StatusText: "200 OK", DurationMs: 4, Bytes: len(body),
		Body: body, Pretty: pretty, IsJSON: true,
	})
}

// TestConsoleJSONTableViewsAndFind checks the Any Request response viewer:
// JSON / table switching, keyword search with Ctrl+F focus, occurrence count
// and previous / next navigation in JSON mode, plus row filtering in table mode.
func TestConsoleJSONTableViewsAndFind(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	seedConsoleResult(t, st, p.ID, `{"message":"foo bar foo","nested":{"value":"foo"}}`)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "任意请求")

	for _, want := range []string{"响应", "表格", "JSON", "foo bar foo"} {
		if !tt.HasText(want) {
			t.Errorf("console response missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Ctrl+F focuses the search field; typing filters/highlights live.
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("foo")
	tt.Frame()
	if !tt.HasText("匹配 3 处") {
		t.Errorf("JSON search count missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("1 / 3") {
		t.Errorf("JSON current match missing; texts=%q", tt.Texts())
	}
	clickText(t, tt, "下一个匹配")
	if !tt.HasText("2 / 3") {
		t.Errorf("next match did not advance; texts=%q", tt.Texts())
	}
	clickText(t, tt, "上一个匹配")
	if !tt.HasText("1 / 3") {
		t.Errorf("previous match did not step back; texts=%q", tt.Texts())
	}

	// Table view shows flattened key / value rows and filters them by keyword.
	clickText(t, tt, "表格")
	for _, want := range []string{"字段", "值", "message", "nested.value", "2 / 2 条命中"} {
		if !tt.HasText(want) {
			t.Errorf("console table missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("搜索结果"); err != nil {
		t.Fatalf("focus console search: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyDelete)
	tt.Type("zzz-no-match")
	tt.Frame()
	if !tt.HasText("无命中结果，请调整搜索关键字") {
		t.Errorf("table search empty state missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestConsoleSearchResponseTable checks that an Elasticsearch _search response
// projects into a hits table with _index / _id / _score and flattened _source.
func TestConsoleSearchResponseTable(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	seedConsoleResult(t, st, p.ID, `{"took":2,"timed_out":false,"_shards":{"total":1,"successful":1,"failed":0},"hits":{"total":{"value":1,"relation":"eq"},"max_score":1.5,"hits":[{"_index":"idx-alpha","_id":"doc-1","_score":1.5,"_source":{"message":"hello world","nested":{"path":"/var/log/app.log"}}}]}}`)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "任意请求")
	clickText(t, tt, "表格")
	for _, want := range []string{"_index", "_id", "_score", "message", "nested.path", "idx-alpha", "doc-1", "hello world", "/var/log/app.log"} {
		if !tt.HasText(want) {
			t.Errorf("search response table missing %q; texts=%q", want, tt.Texts())
		}
	}
	checkTesterClean(t, tt)
}

// TestQueryViewsSearchAndFind covers structured query JSON / table output:
// table search filters hits across index / id / _source and JSON search counts
// occurrences with previous / next navigation.
func TestQueryViewsSearchAndFind(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "结构化查询")

	var data *state.QueryData
	for _, tab := range st.Tabs.Peek() {
		if tab.Kind == state.TabQuery {
			data = st.QueryDataFor(tab.ID)
		}
	}
	if data == nil {
		t.Fatalf("structured query tab not opened; tabs=%+v", st.Tabs.Peek())
	}
	res, err := es.ParseSearchResponse([]byte(`{"took":1,"timed_out":false,"_shards":{"total":1,"successful":1,"failed":0},"hits":{"total":{"value":2,"relation":"eq"},"max_score":1.0,"hits":[{"_index":"idx-alpha","_id":"doc-1","_score":1.0,"_source":{"message":"hello hello world"}},{"_index":"idx-beta","_id":"doc-2","_score":1.0,"_source":{"message":"other"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	data.Result.Set(res)
	data.Output.Set("json")
	tt.Frame()

	// JSON output with keyword occurrence count and match navigation.
	if err := tt.Click("搜索结果"); err != nil {
		t.Fatalf("focus query search: %v", err)
	}
	tt.Type("hello")
	tt.Frame()
	if !tt.HasText("匹配 2 处") || !tt.HasText("1 / 2") {
		t.Errorf("JSON query search count missing; texts=%q", tt.Texts())
	}
	clickText(t, tt, "下一个匹配")
	if !tt.HasText("2 / 2") {
		t.Errorf("JSON query next match did not advance; texts=%q", tt.Texts())
	}

	// Table output filters rows and highlights matches.
	data.Output.Set("table")
	tt.Frame()
	if !tt.HasText("1 / 2 条命中") {
		t.Errorf("table query search count missing; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("doc-1"); !ok {
		t.Errorf("matching hit row missing; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("doc-2"); ok {
		t.Errorf("non-matching hit row should be filtered out; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestIndicesSearchMatchesAliases verifies the index management search box
// matches aliases as well as index names.
func TestIndicesSearchMatchesAliases(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{
		{Name: "logs-2026", Health: "green", Status: "open", Aliases: []string{"logs-live"}},
		{Name: "orders-2026", Health: "yellow", Status: "open", Aliases: []string{"orders-live"}},
	}, nil)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "索引管理")
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.Frame()
	if err := tt.Click("过滤索引"); err != nil {
		t.Fatalf("focus index filter: %v", err)
	}
	tt.Type("orders-live")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("alias match should keep orders-2026 visible; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("logs-2026"); ok {
		t.Errorf("non-matching index should be filtered out; texts=%q", tt.Texts())
	}
	if !tt.HasText("显示 1 / 2 个索引") {
		t.Errorf("filtered index count missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}
