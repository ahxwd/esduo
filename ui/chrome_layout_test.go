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
	"mygo-esduo/state"
	"mygo-esduo/update"
)

func TestChromeLayoutSlots(t *testing.T) {
	mac := chromeLayoutSlotsFor("darwin", ui.TitleBar{})
	if mac.Leading < 64 || mac.Trailing != 0 || !mac.Fallback {
		t.Errorf("macOS fallback slots = %+v", mac)
	}
	win := chromeLayoutSlotsFor("windows", ui.TitleBar{})
	if win.Leading != 0 || win.Trailing != winCaptionReserve || !win.Fallback {
		t.Errorf("Windows fallback slots = %+v", win)
	}
	if h := chromeLayoutSlotsFor("darwin", ui.TitleBar{Height: 30}).Height; h != chromeRowHeight {
		t.Errorf("chrome height = %v, want at least %v", h, chromeRowHeight)
	}
}

// openShellTabs installs a connected test profile and opens three tabs that
// need no network: overview, indices and the Any Request console.
func openShellTabs(t *testing.T) (*state.AppState, *ui.Tester, string) {
	t.Helper()
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	tt := ui.NewTester(func() { Root(st) }, 1360, 860)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	clickText(t, tt, "索引管理")
	clickText(t, tt, "任意请求")
	if got := len(st.Tabs.Peek()); got != 3 {
		t.Fatalf("open tabs = %d, want 3 (texts=%q)", got, tt.Texts())
	}
	return st, tt, p.ID
}

func TestAllTabsSwitcherFiltersAndSwitches(t *testing.T) {
	st, tt, _ := openShellTabs(t)

	if err := tt.Click("全部标签"); err != nil {
		t.Fatalf("open all-tabs switcher: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("共 3 个") {
		t.Fatalf("all-tabs overlay missing total; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("切换到标签 集群概览"); !ok {
		t.Fatalf("all-tabs row missing overview; texts=%q", tt.Texts())
	}
	if err := tt.Click("搜索全部标签"); err != nil {
		t.Fatalf("focus all-tabs search: %v", err)
	}
	tt.Type("索引")
	tt.Frame()
	if _, ok := tt.Find("切换到标签 索引管理"); !ok {
		t.Errorf("matching tab hidden; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("切换到标签 任意请求"); ok {
		t.Errorf("non-matching tab should be filtered; texts=%q", tt.Texts())
	}
	if err := tt.Click("全部标签"); err != nil {
		// The search text may still be focused; click the row to switch.
	}
	tt.Frame()
	if err := tt.Click("切换到标签 索引管理"); err != nil {
		t.Fatalf("switch tab from overlay: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	active, _ := st.TabByIDPeek(st.ActiveTabID.Peek())
	if active.Kind != state.TabIndices {
		t.Errorf("active tab = %q, want indices", active.Kind)
	}
	if tt.HasText("没有匹配的标签") {
		t.Errorf("overlay should close after switching; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestTabContextMenuClosesSideTabs(t *testing.T) {
	st, tt, _ := openShellTabs(t)

	if err := tt.RightClick("标签 索引管理"); err != nil {
		t.Fatalf("right-click tab: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	menu := strings.Join(testMenu(tt), "|")
	for _, want := range []string{"关闭当前", "关闭左侧全部", "关闭右侧全部"} {
		if !strings.Contains(menu, want) {
			t.Fatalf("tab context menu missing %q: %v", want, testMenu(tt))
		}
	}
	if err := chooseTestMenu(t, tt, "关闭右侧全部"); err != nil {
		t.Fatalf("close right tabs: %v (menu=%v)", err, testMenu(tt))
	}
	tt.Frame()
	if got := len(st.Tabs.Peek()); got != 2 {
		t.Errorf("tabs after close right = %d, want 2 (texts=%q)", got, tt.Texts())
	}
	for _, tab := range st.Tabs.Peek() {
		if tab.Kind == state.TabConsole {
			t.Errorf("right-side console tab should be closed; tabs=%+v", st.Tabs.Peek())
		}
	}
	// Close left of the remaining indices tab.
	if err := tt.RightClick("标签 索引管理"); err != nil {
		t.Fatalf("right-click tab again: %v", err)
	}
	tt.Frame()
	if err := chooseTestMenu(t, tt, "关闭左侧全部"); err != nil {
		t.Fatalf("close left tabs: %v (menu=%v)", err, testMenu(tt))
	}
	tt.Frame()
	if got := len(st.Tabs.Peek()); got != 1 || st.Tabs.Peek()[0].Kind != state.TabIndices {
		t.Errorf("tabs after close left = %+v, want only indices", st.Tabs.Peek())
	}
	checkTesterClean(t, tt)
}

func TestNotificationCenterRecordsEvents(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1360, 860)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("通知中心"); err != nil {
		t.Fatalf("open notification center: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("暂无通知") {
		t.Fatalf("empty notification center missing placeholder; texts=%q", tt.Texts())
	}
	if err := tt.Click("关闭通知中心"); err != nil {
		t.Fatalf("close notification center: %v", err)
	}
	tt.Frame()

	st.Update.Release.Set(&update.Release{Version: "9.9.9", Notes: "notes for test"})
	tt.Frame()
	st.LoadErr.Set("boom")
	tt.Frame()

	if err := tt.Click("通知中心"); err != nil {
		t.Fatalf("reopen notification center: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"发现新版本 v9.9.9", "notes for test", "读取本地配置失败", "boom"} {
		if !tt.HasText(want) {
			t.Errorf("notification center missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("清空通知"); err != nil {
		t.Fatalf("clear notifications: %v", err)
	}
	tt.Frame()
	if !tt.HasText("暂无通知") {
		t.Errorf("notifications should be cleared; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestTopTabsGroupedByClusterAndSwitchProfile verifies the top tab strip
// groups open tabs per cluster, clicking a tab switches the active profile
// group automatically, and the settings button stays next to the sidebar
// action in the top chrome row.
func TestTopTabsGroupedByClusterAndSwitchProfile(t *testing.T) {
	st := newTestState(t)
	pA := sampleProfile()
	pA.ID, pA.Name = "conn-a", "集群 A"
	pB := sampleProfile()
	pB.ID, pB.Name = "conn-b", "集群 B"
	st.Profiles.Set([]es.Profile{pA, pB})
	st.ActiveProfileID.Set(pA.ID)
	markConnected(st, pA.ID)
	markConnected(st, pB.ID)
	st.ConnStates.Set(map[string]state.ConnState{
		pA.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "cluster-A", Nodes: 1, Indices: 1},
		pB.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "cluster-B", Nodes: 1, Indices: 1},
	})
	st.SetActiveProfile(nil, pA.ID)
	st.OpenOverviewTab(nil)
	st.OpenConsoleTab(nil)
	st.SetActiveProfile(nil, pB.ID)
	st.OpenQueryTab(nil)
	st.OpenIndicesTab(nil)

	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, want := range []string{"切换到标签组 集群 A", "切换到标签组 集群 B", "标签 结构化查询", "标签 索引管理", "标签 任意请求"} {
		if _, ok := tt.Find(want); !ok {
			t.Fatalf("top tab group / tab %q missing; texts=%q", want, tt.Texts())
		}
	}
	// The top chrome hosts a settings button beside the sidebar action.
	if r, ok := tt.Find("打开设置"); !ok || r.Y > 50 {
		t.Errorf("top settings button missing or misplaced: rect=%+v ok=%v", r, ok)
	}
	// Clicking a tab of another cluster switches the active profile group.
	if err := tt.Click("标签 任意请求"); err != nil {
		t.Fatalf("click cluster A console tab: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if st.ActiveProfileID.Peek() != pA.ID {
		t.Fatalf("active profile = %q, want cluster A after clicking its tab", st.ActiveProfileID.Peek())
	}
	tab, ok := st.TabByIDPeek(st.ActiveTabID.Peek())
	if !ok || tab.ProfileID != pA.ID || tab.Kind != state.TabConsole {
		t.Fatalf("active tab = %+v, want cluster A console", tab)
	}
	if err := tt.Click("标签 结构化查询"); err != nil {
		t.Fatalf("click cluster B query tab: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if st.ActiveProfileID.Peek() != pB.ID {
		t.Fatalf("active profile = %q, want cluster B after clicking its tab", st.ActiveProfileID.Peek())
	}
	tab, ok = st.TabByIDPeek(st.ActiveTabID.Peek())
	if !ok || tab.ProfileID != pB.ID || tab.Kind != state.TabQuery {
		t.Fatalf("active tab = %+v, want cluster B query", tab)
	}
	// Clicking a group header switches to that cluster's first tab.
	if err := tt.Click("切换到标签组 集群 A"); err != nil {
		t.Fatalf("click cluster A group header: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if st.ActiveProfileID.Peek() != pA.ID {
		t.Fatalf("active profile = %q, want cluster A after group click", st.ActiveProfileID.Peek())
	}
	checkTesterClean(t, tt)
}
