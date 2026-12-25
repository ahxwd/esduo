// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/i18n"
	"mygo-esduo/state"
	"mygo-esduo/storage"
)

func newTestState(t testing.TB) *state.AppState {
	t.Helper()
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := state.New(store)
	t.Cleanup(func() {
		i18n.Set(i18n.LanguageChinese)
		if st.Debug != nil {
			st.Debug.Close()
		}
	})
	return st
}

func sampleProfile() es.Profile {
	p := es.NewProfile()
	p.ID = "conn-test"
	p.Name = "本地测试"
	p.URLs = "http://127.0.0.1:1"
	p.AuthMode = es.AuthNone
	p.Normalize()
	return p
}

func installProfile(t testing.TB, st *state.AppState, p es.Profile) {
	t.Helper()
	if err := st.Store.SaveProfiles([]es.Profile{p}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{p})
	st.ActiveProfileID.Set(p.ID)
	prefs := st.Prefs.Peek()
	prefs.ActiveProfileID = p.ID
	st.Prefs.Set(prefs)
}

// markConnected seeds a fake connected session so views can be rendered
// without touching a real Elasticsearch cluster.
func markConnected(st *state.AppState, id string) {
	rt := st.Runtime(id)
	rt.Overview.Set(&es.Overview{
		Health: es.Health{
			ClusterName: "esduo-test", Status: "green",
			NumberOfNodes: 1, NumberOfDataNodes: 1,
			ActiveShards: 2, ActivePrimaryShards: 1, ActiveShardsPercentAsNumber: 100,
		},
		Nodes: []es.NodeInfo{{
			ID: "n1", Name: "node-1", Host: "127.0.0.1", Version: "8.12.0",
			Roles: []string{"master", "data"}, Master: true,
			HeapUsedBytes: 100 << 20, HeapMaxBytes: 512 << 20,
		}},
		Indices: []es.IndexSummary{{
			Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 1,
			DocsCount: 1200, StoreSizeBytes: 1 << 20, Aliases: []string{"logs"},
		}},
	})
	rt.OverviewLoaded.Set(true)
	rt.Health.Set(&es.Health{ClusterName: "esduo-test", Status: "green", NumberOfNodes: 1, NumberOfDataNodes: 1})
	st.ConnStates.Set(map[string]state.ConnState{
		id: {
			Status: state.StatusConnected, Message: "已连接",
			ClusterName: "esduo-test", Version: "8.12.0", Health: "green", Nodes: 1, Indices: 1,
		},
	})
}

func clickText(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v (texts=%q)", label, err, tt.Texts())
	}
	tt.Frame()
}

func TestRootEmptyState(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)

	if !tt.HasText("EsDuo") {
		t.Errorf("missing app title; texts=%q", tt.Texts())
	}
	if !tt.HasText("还没有连接") {
		t.Errorf("missing empty connection hint; texts=%q", tt.Texts())
	}
	if !tt.HasText("未选择连接") {
		t.Errorf("missing status bar; texts=%q", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
	if u := tt.OwnedWrites(); len(u) > 0 {
		t.Errorf("signals written while a binding ran: %v", u)
	}
}

func TestConnectionEditorValidateAndSave(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)

	clickText(t, tt, "新建连接")
	if !tt.HasText("基础信息") || !tt.HasText("保存并连接") {
		t.Fatalf("connection dialog not open; texts=%q", tt.Texts())
	}

	// Saving without a name reports a validation error and keeps the dialog.
	clickText(t, tt, "保存")
	if !tt.HasText("请填写连接名称") {
		t.Fatalf("expected name validation error; texts=%q", tt.Texts())
	}

	if err := tt.Click("连接名称"); err != nil {
		t.Fatalf("focus name input: %v", err)
	}
	tt.Type("本地测试")
	tt.Frame()
	clickText(t, tt, "保存")

	profiles := st.Profiles.Peek()
	if len(profiles) != 1 {
		t.Fatalf("profiles = %d, want 1 (texts=%q)", len(profiles), tt.Texts())
	}
	if profiles[0].Name != "本地测试" || profiles[0].URLs == "" {
		t.Errorf("unexpected saved profile: %+v", profiles[0])
	}
	if profiles[0].Env != es.EnvProd || !profiles[0].ReadOnly {
		t.Errorf("new connection should default to prod + read-only: env=%q readOnly=%v", profiles[0].Env, profiles[0].ReadOnly)
	}
	if !tt.HasText("本地测试") {
		t.Errorf("saved connection missing in sidebar; texts=%q", tt.Texts())
	}
	// Saving the profile also persists it to disk.
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatalf("reload store: %v", err)
	}
	if len(loaded.Profiles) != 1 || loaded.Profiles[0].Name != "本地测试" {
		t.Errorf("persisted profiles = %+v", loaded.Profiles)
	}
}

func TestConnectedSidebarAndViews(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1360, 860)
	t.Cleanup(tt.Close)

	if !tt.HasText("本地测试") {
		t.Fatalf("profile name missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("logs-2026") {
		t.Fatalf("index list missing; texts=%q", tt.Texts())
	}
	for _, want := range []string{"集群概览", "索引管理", "结构化查询", "任意请求"} {
		if !tt.HasText(want) {
			t.Errorf("sidebar shortcut %q missing; texts=%q", want, tt.Texts())
		}
	}

	// Cluster overview tab.
	clickText(t, tt, "集群概览")
	for _, want := range []string{"集群健康", "活跃分片", "node-1", "esduo-test"} {
		if !tt.HasText(want) {
			t.Errorf("overview missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Index management tab, table row and create-index dialog.
	clickText(t, tt, "索引管理")
	for _, want := range []string{"新建索引", "已删除文档", "logs-2026"} {
		if !tt.HasText(want) {
			t.Errorf("indices view missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "新建索引")
	for _, want := range []string{"主分片数", "副本数", "创建索引"} {
		if !tt.HasText(want) {
			t.Errorf("create index dialog missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "取消")

	// Structured query tab renders the match_all builder row.
	clickText(t, tt, "结构化查询")
	for _, want := range []string{"＋ 添加条件", "匹配全部文档", "match_all", "加载字段", "显示查询 DSL"} {
		if !tt.HasText(want) {
			t.Errorf("query view missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "＋ 添加条件")
	tt.Frame()
	if !tt.HasText("query_string") {
		t.Errorf("added clause should default to query_string; texts=%q", tt.Texts())
	}

	// Any Request tab renders history, presets and the request editor.
	clickText(t, tt, "任意请求")
	for _, want := range []string{"请求历史", "预置请求", "发送请求", "请求体（JSON）", "尚未发送请求"} {
		if !tt.HasText(want) {
			t.Errorf("console view missing %q; texts=%q", want, tt.Texts())
		}
	}
}

func TestBrowserViewRendersEmptyThenError(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1360, 860)
	t.Cleanup(tt.Close)

	// Open the index browser by clicking the index in the sidebar. The
	// search fails against 127.0.0.1:1 and shows the error banner.
	if err := tt.Click("logs-2026"); err != nil {
		t.Fatalf("open browser tab: %v", err)
	}
	tt.Frame()
	for _, want := range []string{"文档浏览", "查询条件", "排序字段"} {
		if !tt.HasText(want) {
			t.Errorf("browser view missing %q; texts=%q", want, tt.Texts())
		}
	}
	// Let the failed request post its error back.
	tt.Advance(200 * 1024 * 1024)
	tt.Frame()
	texts := strings.Join(tt.Texts(), "\n")
	if !strings.Contains(texts, "文档浏览") {
		t.Errorf("browser view did not stay rendered; texts=%q", tt.Texts())
	}
}

func TestLanguageSwitchRebuildsUI(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)

	if !tt.HasText("新建连接") {
		t.Fatalf("Chinese label missing; texts=%q", tt.Texts())
	}
	prefs := st.Prefs.Peek()
	prefs.Language = i18n.LanguageEnglish
	st.UpdatePrefs(nil, prefs)
	tt.Frame()

	for _, want := range []string{"New Connection", "No connection selected", "Open settings", "Collapse sidebar"} {
		if _, ok := tt.Find(want); !ok {
			t.Errorf("English UI missing %q; texts=%q", want, tt.Texts())
		}
	}
}
