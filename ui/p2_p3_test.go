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

func seedOverview(t *testing.T, st *state.AppState, id string, ov es.Overview) {
	t.Helper()
	rt := st.Runtime(id)
	rt.Overview.Set(&ov)
	rt.OverviewLoaded.Set(true)
	rt.Health.Set(&ov.Health)
}

func demoOverview(indices []es.IndexSummary, shards []es.ShardInfo) es.Overview {
	return es.Overview{
		Health: es.Health{
			ClusterName: "demo-cluster", Status: "yellow",
			NumberOfNodes: 2, NumberOfDataNodes: 2,
			ActiveShards: 4, ActivePrimaryShards: 2,
			UnassignedShards: 1, InitializingShards: 1, RelocatingShards: 0,
			DelayedUnassignedShards: 1, ActiveShardsPercentAsNumber: 75,
		},
		Indices: indices,
		Shards:  shards,
		Nodes: []es.NodeInfo{{
			ID: "n1", Name: "node-1", Host: "127.0.0.1", Master: true,
			Roles: []string{"master", "data"}, HeapUsedBytes: 1 << 30, HeapMaxBytes: 2 << 30,
		}},
	}
}

func TestOverviewHealthDiagnosticsFilterShards(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	p.Name = "诊断集群"
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview(
		[]es.IndexSummary{
			{Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: 10},
		},
		[]es.ShardInfo{
			{Index: "shardlogs-one", Shard: 0, Primary: true, State: "STARTED", Node: "node-1"},
			{Index: "shardlogs-two", Shard: 0, Primary: false, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED"},
			{Index: "shardlogs-three", Shard: 1, Primary: true, State: "INITIALIZING", Node: "node-1"},
		},
	)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1200)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	for _, want := range []string{"未分配 1", "初始化 1", "延迟未分配 1"} {
		if !tt.HasText(want) {
			t.Errorf("health diagnostic missing %q; texts=%q", want, tt.Texts())
		}
	}
	if tt.HasText("无异常") {
		t.Errorf("unhealthy cluster should not show 无异常")
	}
	if _, ok := tt.Find("shardlogs-one"); !ok {
		t.Fatalf("initial shard table missing started shard; texts=%q", tt.Texts())
	}

	// Clicking the unassigned counter filters the shard table.
	if err := tt.Click("筛选未分配分片"); err != nil {
		t.Fatalf("click unassigned counter: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if _, ok := tt.Find("shardlogs-two"); !ok {
		t.Errorf("unassigned shard should stay after filter; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("shardlogs-one"); ok {
		t.Errorf("started shard should be filtered out; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("清除分片筛选"); !ok {
		t.Errorf("clear shard filter action missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("清除分片筛选"); err != nil {
		t.Fatalf("clear shard filter: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("shardlogs-one"); !ok {
		t.Errorf("started shard should return after clearing filter; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestOverviewHealthyClusterShowsNoAnomaly(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{{Name: "logs-2026", Health: "green", Status: "open"}}, nil)
	ov.Health.Status = "green"
	ov.Health.UnassignedShards = 0
	ov.Health.InitializingShards = 0
	ov.Health.DelayedUnassignedShards = 0
	ov.Health.ActiveShardsPercentAsNumber = 100
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1360, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	if !tt.HasText("无异常") {
		t.Errorf("healthy cluster missing 无异常; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("筛选未分配分片"); ok {
		t.Errorf("healthy cluster should hide diagnostic counters; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestOverviewIndexHealthChipsAndCollapse(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{
		{Name: "green-index", Health: "green", Status: "open", DocsCount: 100},
		{Name: "yellow-index", Health: "yellow", Status: "open", DocsCount: 200},
		{Name: "closed-index", Health: "green", Status: "close", DocsCount: 300},
	}, nil)
	ov.Health.UnassignedShards = 0
	ov.Health.InitializingShards = 0
	ov.Health.DelayedUnassignedShards = 0
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1100)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	// Collapse the sidebar so index names only appear in the preview card.
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("yellow-index"); !ok {
		t.Fatalf("index preview missing yellow-index; texts=%q", tt.Texts())
	}
	for _, label := range []string{"筛选 YELLOW 索引", "筛选已关闭索引", "筛选全部索引"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("index health chip %q missing; texts=%q", label, tt.Texts())
		}
	}
	if err := tt.Click("筛选 YELLOW 索引"); err != nil {
		t.Fatalf("filter yellow indices: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("yellow-index"); !ok {
		t.Errorf("yellow-index should be visible under YELLOW filter; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("green-index"); ok {
		t.Errorf("green-index should be hidden under YELLOW filter; texts=%q", tt.Texts())
	}
	if err := tt.Click("筛选全部索引"); err != nil {
		t.Fatalf("show all indices: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("green-index"); !ok {
		t.Errorf("green-index should return after clearing filter; texts=%q", tt.Texts())
	}
	// Collapsing the index preview hides its table but keeps the card header.
	if err := tt.Click("展开或收起索引概览卡片"); err != nil {
		t.Fatalf("collapse index preview: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("green-index"); ok {
		t.Errorf("collapsed index preview should hide rows; texts=%q", tt.Texts())
	}
	if !tt.HasText("索引概览") {
		t.Errorf("collapsed card header should remain; texts=%q", tt.Texts())
	}
	if err := tt.Click("展开或收起索引概览卡片"); err != nil {
		t.Fatalf("expand index preview: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("green-index"); !ok {
		t.Errorf("expanded index preview should show rows; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestIndicesPageFiltersAndDynamicHeight(t *testing.T) {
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
	// Hide the sidebar so only table rows carry index names.
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.Frame()
	for _, label := range []string{"过滤索引", "筛选 RED 索引", "筛选 YELLOW 索引", "筛选已关闭索引"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("indices toolbar missing %q; texts=%q", label, tt.Texts())
		}
	}
	// The index table fills the remaining workspace height so its bottom is
	// always visible and long lists scroll inside the table.
	if rect, ok := tt.Find("索引列表"); !ok || rect.H < 600 {
		t.Errorf("index table should fill the workspace height, got %+v", rect)
	}
	if err := tt.Click("过滤索引"); err != nil {
		t.Fatalf("focus index filter: %v", err)
	}
	tt.Type("orders")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("orders-2026 should match name filter; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("logs-2026"); ok {
		t.Errorf("logs-2026 should be filtered out; texts=%q", tt.Texts())
	}
	if err := tt.Click("清除索引筛选"); err != nil {
		t.Fatalf("clear index filters: %v", err)
	}
	tt.Frame()
	if err := tt.Click("筛选 RED 索引"); err != nil {
		t.Fatalf("filter red indices: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("events-2025"); !ok {
		t.Errorf("closed red index should be visible under RED filter; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("orders-2026"); ok {
		t.Errorf("yellow index should be hidden under RED filter; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestSidebarIndexSearchToggle(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{
		{Name: "logs-2026", Health: "green", Status: "open"},
		{Name: "orders-2026", Health: "yellow", Status: "open"},
	}, nil)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1360, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	if _, ok := tt.Find("搜索索引"); ok {
		t.Fatalf("index search field should stay hidden until toggled; texts=%q", tt.Texts())
	}
	if err := tt.Click("开关索引搜索"); err != nil {
		t.Fatalf("toggle index search: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("搜索索引"); err != nil {
		t.Fatalf("focus index search: %v", err)
	}
	tt.Type("orders")
	tt.Frame()
	if _, ok := tt.Find("orders-2026"); !ok {
		t.Errorf("matching index missing; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("logs-2026"); ok {
		t.Errorf("non-matching index should be hidden; texts=%q", tt.Texts())
	}
	if err := tt.Click("开关索引搜索"); err != nil {
		t.Fatalf("close index search: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("搜索索引"); ok {
		t.Errorf("index search field should hide after toggling off; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("logs-2026"); !ok {
		t.Errorf("closing index search should clear the filter; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestSettingsPageKeepsSidebarAndReturnsToTab(t *testing.T) {
	st, tt, _ := openShellTabs(t)
	// Active tab is Any Request. Open settings and close it via 关闭.
	clickText(t, tt, "打开设置")
	if !st.SettingsOpen.Peek() {
		t.Fatal("SettingsOpen should be true")
	}
	if _, ok := tt.Find("搜索连接"); !ok {
		t.Errorf("sidebar should stay interactive beside the settings page; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("全部标签"); !ok {
		t.Errorf("status bar anchors should stay visible in settings; texts=%q", tt.Texts())
	}
	clickText(t, tt, "关闭")
	if st.SettingsOpen.Peek() {
		t.Fatal("closing settings should return to the active tab")
	}
	if _, ok := tt.Find("发送请求"); !ok {
		t.Errorf("active tab should be restored after closing settings; texts=%q", tt.Texts())
	}

	// Opening a tab from the sidebar leaves settings page.
	clickText(t, tt, "打开设置")
	clickText(t, tt, "集群概览")
	if st.SettingsOpen.Peek() {
		t.Errorf("opening a tab from the sidebar should close settings")
	}
	if _, ok := tt.Find("集群健康"); !ok {
		t.Errorf("overview should show after navigating from settings; texts=%q", tt.Texts())
	}

	// Font size setting is available on the settings page.
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("reopen settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("通用"); err != nil {
		t.Fatalf("open general category: %v", err)
	}
	tt.Frame()
	scrollSettingsTo(t, tt, "字体大小")
	if !tt.HasText("字体大小") {
		t.Errorf("font size setting missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestConnectionEditorSectionsFolderAndInlineErrors(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	p.Name = "已有连接"
	installProfile(t, st, p)
	if err := st.CreateFolder(nil, "核心生产"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { Root(st) }, 1360, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "新建连接")
	for _, want := range []string{"基础信息", "节点地址", "认证与 TLS", "环境与安全", "测试连接", "分组（可选）", "保存并连接"} {
		if !tt.HasText(want) {
			t.Errorf("connection editor missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save empty form: %v", err)
	}
	tt.Frame()
	if !tt.HasText("请填写连接名称") {
		t.Errorf("inline name error missing; texts=%q", tt.Texts())
	}
	// Fill the name and save: the new profile lands in the top level.
	if err := tt.Click("连接名称"); err != nil {
		t.Fatalf("focus name: %v", err)
	}
	tt.Type("新连接")
	clickText(t, tt, "保存")
	profiles := st.Profiles.Peek()
	if len(profiles) != 2 {
		t.Fatalf("profiles = %d, want 2 (texts=%q)", len(profiles), tt.Texts())
	}
	if profiles[1].Folder != "" {
		t.Errorf("new connection should default to the top level, got folder %q", profiles[1].Folder)
	}
	checkTesterClean(t, tt)
}
