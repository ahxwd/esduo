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

type testFilterSpec struct {
	Column, Op, Value string
}

func testQueryState(filters []testFilterSpec, orders []ui.SortOrder, mode string) *tableQueryState {
	q := newTableQueryState()
	if mode != "" {
		q.matchMode.Set(mode)
	}
	rows := make([]*tableFilterRow, 0, len(filters))
	for i, f := range filters {
		rows = append(rows, &tableFilterRow{
			id:     i,
			Column: ui.NewSignal(f.Column),
			Op:     ui.NewSignal(f.Op),
			Value:  ui.NewSignal(f.Value),
		})
	}
	q.filterRows.Set(rows)
	q.orders.Set(orders)
	return q
}

func TestApplyTableQueryFilterSort(t *testing.T) {
	rows := []es.IndexSummary{
		{Name: "logs-2026", Health: "green", Status: "open", Pri: 1, DocsCount: 120, StoreSizeBytes: 1 << 20},
		{Name: "orders-2026", Health: "yellow", Status: "open", Pri: 2, DocsCount: 240, StoreSizeBytes: 3 << 20},
		{Name: "events-2025", Health: "red", Status: "close", Pri: 1, DocsCount: 360, StoreSizeBytes: 2 << 20},
		{Name: "orders-2025", Health: "green", Status: "close", Pri: 3, DocsCount: 80, StoreSizeBytes: 1 << 20},
	}
	cols := indexSummaryAccessors()

	// Multiple AND conditions.
	q := testQueryState([]testFilterSpec{
		{Column: "name", Op: filterOpContains, Value: "orders"},
		{Column: "docs", Op: filterOpGreater, Value: "100"},
	}, nil, "all")
	got := applyTableQuery(rows, cols, q)
	if len(got) != 1 || got[0].Name != "orders-2026" {
		t.Fatalf("AND filter = %+v", got)
	}

	// OR mode with a second condition.
	q = testQueryState([]testFilterSpec{
		{Column: "name", Op: filterOpContains, Value: "events"},
		{Column: "health", Op: filterOpEquals, Value: "yellow"},
	}, nil, "any")
	got = applyTableQuery(rows, cols, q)
	if len(got) != 2 || got[0].Name != "orders-2026" || got[1].Name != "events-2025" {
		t.Fatalf("OR filter = %+v", got)
	}

	// Numeric greater-than and equals on formatted fields.
	q = testQueryState([]testFilterSpec{
		{Column: "store", Op: filterOpGreaterEq, Value: "2097152"},
		{Column: "pri", Op: filterOpEquals, Value: "2"},
	}, nil, "all")
	got = applyTableQuery(rows, cols, q)
	if len(got) != 1 || got[0].Name != "orders-2026" {
		t.Fatalf("numeric filter = %+v", got)
	}

	// Empty / not-empty and regex.
	q = testQueryState([]testFilterSpec{
		{Column: "name", Op: filterOpRegex, Value: "^orders-202[56]$"},
		{Column: "aliases", Op: filterOpEmpty, Value: ""},
	}, nil, "all")
	got = applyTableQuery(rows, cols, q)
	if len(got) != 2 {
		t.Fatalf("regex/empty filter = %+v", got)
	}

	// Multi-column sort: docs descending, name ascending as tie breaker.
	q = testQueryState(nil, []ui.SortOrder{
		{Column: "health", Descending: false},
		{Column: "docs", Descending: true},
	}, "all")
	got = applyTableQuery(rows, cols, q)
	if len(got) != 4 || got[0].Name != "logs-2026" || got[1].Name != "orders-2025" || got[2].Name != "events-2025" || got[3].Name != "orders-2026" {
		// health asc: green(logs 120, orders-2025 80) -> docs desc => logs then orders-2025;
		// red events-2025; yellow orders-2026.
		t.Fatalf("multi sort = %+v", got)
	}
}

func TestIndicesTableFilterAndSortUI(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{
		{Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: 120},
		{Name: "orders-2026", Health: "yellow", Status: "open", Pri: 1, Rep: 0, DocsCount: 240},
		{Name: "events-2025", Health: "red", Status: "close", Pri: 1, Rep: 0, DocsCount: 360},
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

	// Open the multi-condition filter popover; one blank condition is ready.
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("open filter popover: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"筛选条件", "条件组合", "添加筛选条件", "筛选值"} {
		if !tt.HasText(want) {
			t.Fatalf("filter popover missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("筛选值"); err != nil {
		t.Fatalf("focus filter value: %v", err)
	}
	tt.Type("orders")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("orders-2026 should stay visible; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("logs-2026"); ok {
		t.Errorf("logs-2026 should be filtered out; texts=%q", tt.Texts())
	}

	// Add a second condition (defaults to the next column: health) with no
	// value yet, type a matching value and verify both conditions apply.
	if err := tt.Click("添加筛选条件"); err != nil {
		t.Fatalf("add filter condition: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选值 2"); err != nil {
		t.Fatalf("focus second filter value: %v", err)
	}
	tt.Type("YELLOW")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("both conditions should match orders-2026; texts=%q", tt.Texts())
	}
	// Change second condition to a non-matching value -> no rows.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("GREEN")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); ok {
		t.Errorf("orders-2026 should be filtered out by second condition; texts=%q", tt.Texts())
	}
	if !tt.HasText("没有匹配的索引") {
		t.Errorf("missing filtered empty message; texts=%q", tt.Texts())
	}
	// Close popover and clear filters.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("清除筛选排序"); err != nil {
		t.Fatalf("clear filters: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("logs-2026"); !ok {
		t.Errorf("logs-2026 should return after clearing; texts=%q", tt.Texts())
	}

	// Sort by name descending using the sort popover.
	if err := tt.Click("排序"); err != nil {
		t.Fatalf("open sort popover: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"排序条件", "添加排序条件", "升序", "降序"} {
		if !tt.HasText(want) {
			t.Fatalf("sort popover missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "降序")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	logsRect, logsOK := tt.Find("logs-2026")
	ordersRect, ordersOK := tt.Find("orders-2026")
	eventsRect, eventsOK := tt.Find("events-2025")
	if !logsOK || !ordersOK || !eventsOK {
		t.Fatalf("rows missing after sort: logs=%v orders=%v events=%v", logsOK, ordersOK, eventsOK)
	}
	if !(ordersRect.Y < logsRect.Y && logsRect.Y < eventsRect.Y) {
		t.Errorf("descending name sort order wrong: orders=%.1f logs=%.1f events=%.1f", ordersRect.Y, logsRect.Y, eventsRect.Y)
	}

	// Clear sort, then change the sort column to docs and direction descending.
	if err := tt.Click("清除筛选排序"); err != nil {
		t.Fatalf("clear sort: %v", err)
	}
	tt.Frame()
	if err := tt.Click("排序"); err != nil {
		t.Fatalf("reopen sort popover: %v", err)
	}
	tt.Frame()
	if err := tt.Click("排序列"); err != nil {
		t.Fatalf("open sort column select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("文档数"); err != nil {
		t.Fatalf("choose docs sort column: %v", err)
	}
	tt.Frame()
	clickText(t, tt, "降序")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	logsRect, _ = tt.Find("logs-2026")
	ordersRect, _ = tt.Find("orders-2026")
	eventsRect, _ = tt.Find("events-2025")
	if !(eventsRect.Y < ordersRect.Y && ordersRect.Y < logsRect.Y) {
		t.Errorf("docs descending sort order wrong: events=%.1f orders=%.1f logs=%.1f", eventsRect.Y, ordersRect.Y, logsRect.Y)
	}

	// Filter by numeric > 200 on the docs column via selectable column and op.
	if err := tt.Click("清除筛选排序"); err != nil {
		t.Fatalf("clear docs sort: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("reopen filter popover: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选列"); err != nil {
		t.Fatalf("open filter column select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("文档数"); err != nil {
		t.Fatalf("choose docs filter column: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选运算符"); err != nil {
		t.Fatalf("open filter operator select: %v", err)
	}
	tt.Frame()
	if err := tt.Click("大于"); err != nil {
		t.Fatalf("choose greater-than operator: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选值"); err != nil {
		t.Fatalf("focus filter value: %v", err)
	}
	tt.Type("200")
	tt.Frame()
	if _, ok := tt.Find("logs-2026"); ok {
		t.Errorf("logs-2026 (120 docs) should be hidden by > 200 filter; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("orders-2026 should pass docs > 200; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestConsoleTableFilterAndSortUI(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	seedConsoleResult(t, st, p.ID, `[{"name":"gamma","status":200,"size":30},{"name":"alpha","status":500,"size":10},{"name":"beta","status":200,"size":20}]`)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "任意请求")
	clickText(t, tt, "表格")
	if rect, ok := tt.Find("响应表格"); !ok || rect.H < 100 {
		t.Fatalf("console response table height = %.1f (ok=%v)", rect.H, ok)
	}

	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("open console table filter: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选值"); err != nil {
		t.Fatalf("focus console filter value: %v", err)
	}
	tt.Type("beta")
	tt.Frame()
	if _, ok := tt.Find("beta"); !ok {
		t.Errorf("beta row should remain; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("alpha"); ok {
		t.Errorf("alpha row should be filtered out; texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("清除筛选排序"); err != nil {
		t.Fatalf("clear console filter: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("alpha"); !ok {
		t.Errorf("alpha row should return after clear; texts=%q", tt.Texts())
	}

	if err := tt.Click("排序"); err != nil {
		t.Fatalf("open console sort: %v", err)
	}
	tt.Frame()
	clickText(t, tt, "降序")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	gamma, _ := tt.Find("gamma")
	beta, _ := tt.Find("beta")
	alpha, _ := tt.Find("alpha")
	if !(gamma.Y < beta.Y && beta.Y < alpha.Y) {
		t.Errorf("console name descending order wrong: gamma=%.1f beta=%.1f alpha=%.1f", gamma.Y, beta.Y, alpha.Y)
	}
	checkTesterClean(t, tt)
}

func TestTableHeaderSortSyncsWithPanel(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{
		{Name: "b-index", Health: "green", Status: "open", Pri: 1, DocsCount: 10},
		{Name: "c-index", Health: "yellow", Status: "open", Pri: 1, DocsCount: 30},
		{Name: "a-index", Health: "red", Status: "close", Pri: 1, DocsCount: 20},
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
	// Header click sorts ascending by index name.
	if err := tt.Click("索引名称"); err != nil {
		t.Fatalf("click sortable header: %v", err)
	}
	tt.Frame()
	a, _ := tt.Find("a-index")
	b, _ := tt.Find("b-index")
	c, _ := tt.Find("c-index")
	if !(a.Y < b.Y && b.Y < c.Y) {
		t.Errorf("header sort ascending wrong: a=%.1f b=%.1f c=%.1f", a.Y, b.Y, c.Y)
	}
	// Open sort panel: the header sort is synced into it.
	if err := tt.Click("排序"); err != nil {
		t.Fatalf("open sort panel after header sort: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"排序条件", "排序列", "升序", "索引名称"} {
		if !tt.HasText(want) {
			t.Errorf("sort panel missing header sort state %q; texts=%q", want, tt.Texts())
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	// Second header click reverses direction.
	if err := tt.Click("索引名称"); err != nil {
		t.Fatalf("click header again: %v", err)
	}
	tt.Frame()
	a, _ = tt.Find("a-index")
	b, _ = tt.Find("b-index")
	c, _ = tt.Find("c-index")
	if !(c.Y < b.Y && b.Y < a.Y) {
		t.Errorf("header sort descending wrong: a=%.1f b=%.1f c=%.1f", a.Y, b.Y, c.Y)
	}
	checkTesterClean(t, tt)
}

func TestOverviewCardFilterPopoverStaysOpen(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("open overview filter: %v", err)
	}
	tt.Frame()
	if !tt.HasText("筛选条件") {
		t.Fatalf("filter popover missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("筛选值"); err != nil {
		t.Fatalf("focus overview filter value: %v", err)
	}
	tt.Type("zzz-no-node")
	tt.Frame()
	if !tt.HasText("筛选条件") {
		t.Errorf("filter popover closed while typing; texts=%q", tt.Texts())
	}
	if !tt.HasText("没有符合筛选条件的节点") {
		t.Errorf("filtered empty hint missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestSearchResultTableFilterAndSortUI(t *testing.T) {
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
		t.Fatal("structured query tab not opened")
	}
	res, err := es.ParseSearchResponse([]byte(`{"took":1,"timed_out":false,"_shards":{"total":1,"successful":1,"failed":0},"hits":{"total":{"value":2,"relation":"eq"},"max_score":1.0,"hits":[{"_index":"idx-alpha","_id":"doc-1","_score":1.0,"_source":{"message":"hello"}},{"_index":"idx-beta","_id":"doc-2","_score":2.0,"_source":{"message":"world"}}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	data.Result.Set(res)
	data.Output.Set("table")
	tt.Frame()
	if _, ok := tt.Find("查询结果"); !ok {
		t.Fatalf("query result table missing; texts=%q", tt.Texts())
	}

	if err := tt.Click("筛选"); err != nil {
		t.Fatalf("open query result filter: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选值"); err != nil {
		t.Fatalf("focus query filter value: %v", err)
	}
	tt.Type("idx-beta")
	tt.Frame()
	if _, ok := tt.Find("doc-2"); !ok {
		t.Errorf("doc-2 should remain visible; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("doc-1"); ok {
		t.Errorf("doc-1 should be filtered out; texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click("清除筛选排序"); err != nil {
		t.Fatalf("clear query result filter: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("doc-1"); !ok {
		t.Errorf("doc-1 should return after clear; texts=%q", tt.Texts())
	}

	if err := tt.Click("排序"); err != nil {
		t.Fatalf("open query result sort: %v", err)
	}
	tt.Frame()
	clickText(t, tt, "降序")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	doc1, ok1 := tt.Find("doc-1")
	doc2, ok2 := tt.Find("doc-2")
	if !ok1 || !ok2 {
		t.Fatalf("rows missing after sort: doc1=%v doc2=%v", ok1, ok2)
	}
	if !(doc2.Y < doc1.Y) {
		t.Errorf("query result _index descending sort wrong: doc2=%.1f doc1=%.1f", doc2.Y, doc1.Y)
	}
	checkTesterClean(t, tt)
}
