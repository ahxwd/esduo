// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
	"mygo-esduo/storage"
)

func TestDetailDialogsUseHalfWindowWidth(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := es.Overview{
		Health: es.Health{ClusterName: "esduo-test", Status: "green", NumberOfNodes: 1, NumberOfDataNodes: 1},
		Nodes: []es.NodeInfo{{
			ID: "n1", Name: "node-1", Host: "10.0.0.1", IP: "10.0.0.1",
			TransportAddress: "10.0.0.1:9300", Version: "8.12.0",
			Roles: []string{"master", "data"}, Master: true,
			CPUPercent: 37.5, HasCPU: true, CPUCores: 8,
		}},
		Indices: []es.IndexSummary{
			{Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: 1200},
		},
		Shards: []es.ShardInfo{
			{Index: "logs-2026", Shard: 0, Primary: true, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED", UnassignedDetails: "failed to create shard", UnassignedFor: "12m"},
		},
	}
	rt.Overview.Set(&ov)
	st.ConnStates.Update(func(m map[string]state.ConnState) map[string]state.ConnState {
		cp := map[string]state.ConnState{}
		for k, v := range m {
			cp[k] = v
		}
		cp[p.ID] = state.ConnState{Status: state.StatusConnected, ClusterName: "esduo-test", Nodes: 1, Indices: 1, Health: "green"}
		return cp
	})

	tt := ui.NewTester(func() { Root(st) }, 2000, 1200)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")

	if err := tt.Click("查看节点详情 node-1"); err != nil {
		t.Fatalf("open node detail: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if r, ok := tt.Find("节点详情"); !ok || r.W < 950 || r.W > 1050 {
		t.Fatalf("node detail width = %.1f (ok=%v), want about half of 2000", r.W, ok)
	}
	clickText(t, tt, "关闭")

	if err := tt.Click("查看原因"); err != nil {
		t.Fatalf("open shard detail: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if r, ok := tt.Find("分片详情 logs-2026:0:p"); !ok || r.W < 950 || r.W > 1050 {
		t.Fatalf("shard detail width = %.1f (ok=%v), want about half of 2000", r.W, ok)
	}
	clickText(t, tt, "关闭")

	clickText(t, tt, "索引管理")
	clickText(t, tt, "索引详情 logs-2026")
	tt.Frame()
	if r, ok := tt.Find("索引详情 logs-2026"); !ok || r.W < 950 || r.W > 1050 {
		t.Fatalf("index detail width = %.1f (ok=%v), want about half of 2000", r.W, ok)
	}
	checkTesterClean(t, tt)
}

func TestIndexManagementUsesFullWorkspaceWidth(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "索引管理")
	r, ok := tt.Find("索引列表")
	if !ok {
		t.Fatalf("index table label missing; texts=%q", tt.Texts())
	}
	if r.W < 900 {
		t.Fatalf("index table width = %.1f, want full workspace width (window 1440, sidebar 312)", r.W)
	}
	checkTesterClean(t, tt)
}

func TestAllPagesTextCopyable(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()

	// Index management page text.
	clickText(t, tt, "索引管理")
	summary := "共 1 个索引（1 打开 / 0 关闭）· 1,200 文档 · 总存储 1.0 MB · 主分片存储 1.0 MB · 副本存储 0 B"
	if got := dragCopySelection(t, tt, summary, 0.5); got == "" || !strings.HasPrefix(summary, got) {
		t.Fatalf("index page text copy = %q, want prefix of %q", got, summary)
	}

	// Settings page text.
	clickText(t, tt, "打开设置")
	if got := dragCopySelection(t, tt, "外观", 0.6); got == "" || !strings.HasPrefix("外观", got) {
		t.Fatalf("settings page text copy = %q", got)
	}
	checkTesterClean(t, tt)
}

func seedSidebarIndices(st *state.AppState, pid string, names []string) {
	indices := make([]es.IndexSummary, 0, len(names))
	for i, n := range names {
		indices = append(indices, es.IndexSummary{
			Name: n, Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: int64(1000 + i),
		})
	}
	rt := st.Runtime(pid)
	ov := demoOverview(indices, nil)
	ov.Health.ClusterName = "esduo-test"
	ov.Health.NumberOfNodes = 1
	ov.Health.NumberOfDataNodes = 1
	rt.Overview.Set(&ov)
	rt.OverviewLoaded.Set(true)
}

func sidebarScrollbarPoint(tt *ui.Tester, y float32) ui.Point {
	field, ok := tt.Find("搜索连接")
	if !ok {
		return ui.Point{X: 304, Y: y}
	}
	return ui.Point{X: field.X + field.W + 4, Y: y}
}

func manyIndices() []string {
	var names []string
	for i := 0; i < 8; i++ {
		names = append(names, fmt.Sprintf("alpha-%02d", i))
	}
	for i := 0; i < 8; i++ {
		names = append(names, fmt.Sprintf("mike-%02d", i))
	}
	for i := 0; i < 12; i++ {
		names = append(names, fmt.Sprintf("zulu-%02d", i))
	}
	return names
}

func TestSidebarLetterStripCentersTargetRow(t *testing.T) {
	p := sampleProfile()
	st := newTestState(t)
	installProfile(t, st, p)
	markConnected(st, p.ID)
	seedSidebarIndices(st, p.ID, manyIndices())

	tt := ui.NewTester(func() { Root(st) }, 1280, 560)
	t.Cleanup(tt.Close)
	tt.Frame()

	if _, ok := tt.Find("mike-00"); !ok {
		t.Fatalf("mike-00 missing before jump; texts=%q", tt.Texts())
	}
	if err := tt.Click("m"); err != nil {
		t.Fatalf("click letter m: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	r, ok := tt.Find("mike-00")
	if !ok {
		t.Fatalf("mike-00 missing after jump; texts=%q", tt.Texts())
	}
	if r.Y < 120 || r.Y > 440 {
		t.Fatalf("mike-00 should be centered in sidebar after jump, y=%.1f (window 560)", r.Y)
	}
	checkTesterClean(t, tt)
}

func TestSidebarScrollbarShortcutStrip(t *testing.T) {
	p := sampleProfile()
	st := newTestState(t)
	installProfile(t, st, p)
	markConnected(st, p.ID)
	seedSidebarIndices(st, p.ID, manyIndices())

	tt := ui.NewTester(func() { Root(st) }, 1280, 620)
	t.Cleanup(tt.Close)
	tt.Frame()
	if _, ok := tt.Find("收起或展开索引"); !ok {
		t.Fatalf("expanded index section missing before collapse; texts=%q", tt.Texts())
	}

	pt := sidebarScrollbarPoint(tt, 300)
	tt.RightClickAt(pt)
	tt.Frame()
	menu := strings.Join(testMenu(tt), "|")
	for _, want := range []string{"回到顶部", "回到底部", "定位当前标签", "当前连接", "全部展开", "全部收起"} {
		if !strings.Contains(menu, want) {
			t.Fatalf("sidebar shortcut menu missing %q: %v", want, testMenu(tt))
		}
	}
	if err := chooseTestMenu(t, tt, "全部收起"); err != nil {
		t.Fatalf("choose collapse all: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("收起或展开索引"); ok {
		t.Fatalf("index section should collapse from shortcut menu; texts=%q", tt.Texts())
	}

	// The left mouse button still drags the scrollbar instead of opening the
	// shortcut menu.
	tt.RightClickAt(sidebarScrollbarPoint(tt, 300))
	tt.Frame()
	if err := chooseTestMenu(t, tt, "全部展开"); err != nil {
		t.Fatalf("reopen shortcut menu: %v", err)
	}
	tt.Frame()
	tt.Scroll(sidebarScrollbarPoint(tt, 300), 0, -200)
	tt.Frame()
	if _, ok := tt.Find("收起或展开索引"); !ok {
		t.Fatalf("expanded tree missing after scrolling back; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

func TestConsoleSingleSendAndFormatPlacementAndPresets(t *testing.T) {
	p := sampleProfile()
	st := newTestState(t)
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1440, 960)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "任意请求")

	sendCount := 0
	for _, text := range tt.Texts() {
		if text == "发送请求" {
			sendCount++
		}
	}
	if sendCount != 1 {
		t.Fatalf("send button count = %d, want 1; texts=%q", sendCount, tt.Texts())
	}
	fmtRect, ok := tt.Find("格式化 JSON")
	if !ok {
		t.Fatalf("format JSON button missing; texts=%q", tt.Texts())
	}
	titleRect, _ := tt.Find("任意请求")
	bodyRect, ok := tt.Find("请求体（JSON）")
	if !ok {
		t.Fatalf("request body title missing; texts=%q", tt.Texts())
	}
	if fmtRect.Y <= titleRect.Y+40 || fmtRect.Y < bodyRect.Y-10 || fmtRect.Y > bodyRect.Y+60 {
		t.Fatalf("format JSON button at y=%.1f should sit in request body card (body title y=%.1f, top title y=%.1f)", fmtRect.Y, bodyRect.Y, titleRect.Y)
	}

	if err := tt.Click("预置请求"); err != nil {
		t.Fatalf("open presets: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	menu := strings.Join(testMenu(tt), "|")
	for _, want := range []string{
		"文档总数（_cat/count）",
		"条件计数（_count）",
		"查询磁盘水位线（_cluster/settings）",
		"节点磁盘与水印（_nodes/stats/fs）",
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("preset menu missing %q: %s", want, menu)
		}
	}
	closeTestMenu(tt)
	checkTesterClean(t, tt)
}

func makeTestBackgroundPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 210, G: 40, B: 160, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func waitForCondition(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func setSettingText(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	scrollSettingsTo(t, tt, label)
	// The visible text label may sit inside the viewport while its editable
	// field is still clipped just below it; nudge the scroll until the field
	// itself is on screen.
	for i := 0; i < 12; i++ {
		visible := false
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleTextField && a.Name == label && a.Bounds.W > 0 && a.Bounds.H > 0 && !a.Offscreen {
				visible = true
				break
			}
		}
		if visible {
			break
		}
		panel, ok := tt.Find("设置")
		if !ok {
			break
		}
		tt.Scroll(ui.Point{X: panel.X + panel.W - 40, Y: panel.Y + panel.H*0.5}, 0, 80)
		tt.Frame()
	}
	clickTextField(t, tt, label)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(value)
	tt.Frame()
}

func TestBackgroundImageStorageAndSettings(t *testing.T) {
	st := newTestState(t)
	if err := saveBackgroundImage(st.Store.Dir, makeTestBackgroundPNG(t)); err != nil {
		t.Fatalf("save background: %v", err)
	}
	if !hasBackgroundImage(st.Store.Dir) {
		t.Fatal("background image not detected after save")
	}
	if bmp := backgroundImageBitmap(st.Store.Dir); bmp == nil {
		t.Fatal("background image bitmap failed to decode")
	}
	info, err := os.Stat(backgroundImagePath(st.Store.Dir))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("background image mode = %o, want 600", info.Mode().Perm())
	}
	if err := saveBackgroundImage(st.Store.Dir, []byte("not an image")); err == nil {
		t.Error("invalid image data should be rejected")
	}

	prefs := st.Prefs.Peek()
	prefs.BackgroundImage = true
	prefs.Theme = themeDark
	st.UpdatePrefs(nil, prefs)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("已启用自定义背景图") {
		t.Errorf("enabled background preview missing; texts=%q", tt.Texts())
	}
	scrollSettingsTo(t, tt, "清除背景图")
	if err := tt.Click("清除背景图"); err != nil {
		t.Fatalf("clear background: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	waitForCondition(t, tt, "background image disabled", func() bool {
		return !st.Prefs.Peek().BackgroundImage
	})
	if hasBackgroundImage(st.Store.Dir) {
		t.Error("background image file should be removed after clear")
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Preferences.BackgroundImage {
		t.Error("cleared background image should be persisted as disabled")
	}
	checkTesterClean(t, tt)
}

func TestSettingsDisplayAndLogRetentionValidation(t *testing.T) {
	st := newTestState(t)
	st.SetDebugEnabled(true)
	st.Debugf("test", "seed line")
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()

	setSettingText(t, tt, "字体大小", "150")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("字体大小需为 80–140 的百分比") {
		t.Errorf("missing font scale range error; texts=%q", tt.Texts())
	}
	if st.Prefs.Peek().FontScale != 0 {
		t.Errorf("out-of-range font scale must not be saved: %+v", st.Prefs.Peek())
	}

	setSettingText(t, tt, "字体大小", "120%")
	setSettingText(t, tt, "界面缩放", "170")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("界面缩放需为 70–160 的百分比") {
		t.Errorf("missing zoom range error; texts=%q", tt.Texts())
	}

	setSettingText(t, tt, "界面缩放", "125")
	setSettingText(t, tt, "窗口透明度", "49")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("窗口透明度需为 50–100 的百分比") {
		t.Errorf("missing opacity range error; texts=%q", tt.Texts())
	}

	setSettingText(t, tt, "窗口透明度", "90")
	scrollSettingsTo(t, tt, "重置字体大小为默认")
	if err := tt.Click("重置字体大小为默认"); err != nil {
		t.Fatalf("reset font scale: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	waitForCondition(t, tt, "display prefs saved", func() bool {
		pref := st.Prefs.Peek()
		return pref.Zoom == 1.25 && pref.WindowOpacity == 0.9 && pref.EffectiveFontScale() == storage.DefaultFontScale
	})

	// Logs category: retention validation, manual archive and persistence.
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("reopen settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("日志"); err != nil {
		t.Fatalf("open logs category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	setSettingText(t, tt, "日志保留周期", "0")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("日志保留周期需为 1–90 天的整数") {
		t.Errorf("missing log retention range error; texts=%q", tt.Texts())
	}
	setSettingText(t, tt, "日志保留周期", "14")
	scrollSettingsTo(t, tt, "立即压缩并清理日志")
	if err := tt.Click("立即压缩并清理日志"); err != nil {
		t.Fatalf("manual maintain: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	archives, err := filepath.Glob(filepath.Join(st.Store.Dir, "debug-*.log.gz"))
	if err != nil || len(archives) == 0 {
		t.Errorf("manual maintain did not create an archive: files=%v err=%v", archives, err)
	}
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save log retention: %v", err)
	}
	waitForCondition(t, tt, "log retention saved", func() bool {
		return st.Prefs.Peek().LogRetentionDays == 14
	})
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Preferences.LogRetentionDays != 14 {
		t.Errorf("log retention not persisted: %+v", loaded.Preferences)
	}
	checkTesterClean(t, tt)
}

func TestOverviewTablesFitWorkspace(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := es.Overview{
		Health: es.Health{ClusterName: "esduo-test", Status: "yellow", NumberOfNodes: 1, NumberOfDataNodes: 1},
		Nodes: []es.NodeInfo{{
			ID: "n1", Name: "node-1", Roles: []string{"master", "data"}, Master: true,
			CPUPercent: 37.5, HasCPU: true, CPUCores: 8,
			Load1m: 1.2, Load5m: 0.8, Load15m: 0.5, HasLoad: true,
			HeapUsedBytes: 100 << 20, HeapMaxBytes: 512 << 20,
			MemUsedBytes: 2 << 30, MemTotalBytes: 16 << 30,
			DiskTotalBytes: 100 << 30, DiskAvailBytes: 40 << 30, DiskUsedBytes: 60 << 30,
			UptimeMs: 3600 * 1000,
		}},
		Indices: []es.IndexSummary{{Name: "logs-2026", Health: "yellow", Status: "open", Pri: 1, Rep: 0, DocsCount: 10}},
		Shards:  []es.ShardInfo{{Index: "logs-2026", Shard: 0, Primary: true, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED", UnassignedFor: "5m"}},
	}
	rt.Overview.Set(&ov)
	tt := ui.NewTester(func() { Root(st) }, 1440, 1200)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	for _, label := range []string{"运行时长", "持续时长"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("table header %q missing; texts=%q", label, tt.Texts())
		}
		if r.X < 0 || r.X+r.W > 1432 {
			t.Errorf("table header %q at x=%.1f..%.1f clipped by 1440 window", label, r.X, r.X+r.W)
		}
	}
	checkTesterClean(t, tt)
}

// TestIndexManagementTableFillsWorkspaceAndScrollsToLastRow guards the index
// table layout: it must extend to the bottom of the detail pane (not stop at
// a fixed row cap) and still scroll internally to the last row on short
// windows without pushing the table bottom under the status bar.
func TestIndexManagementTableFillsWorkspaceAndScrollsToLastRow(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	names := make([]string, 40)
	for i := range names {
		names[i] = fmt.Sprintf("idx-%02d", i)
	}
	seedSidebarIndices(st, p.ID, names)

	for _, h := range []float32{720, 520} {
		tt := ui.NewTester(func() { Root(st) }, 1280, h)
		tt.Frame()
		clickText(t, tt, "索引管理")
		tt.Frame()
		table, ok := tt.Find("索引列表")
		if !ok {
			t.Fatalf("h=%.0f: index table missing; texts=%q", h, tt.Texts())
		}
		bottom := table.Y + table.H
		if bottom < h-statusBarHeight-16 || bottom > h-statusBarHeight {
			t.Errorf("h=%.0f: table bottom = %.1f, want near workspace bottom %.1f", h, bottom, h-statusBarHeight)
		}
		pt := ui.Point{X: table.X + table.W/2, Y: table.Y + table.H/2}
		for i := 0; i < 8; i++ {
			tt.Scroll(pt, 0, 1000)
			tt.Frame()
		}
		found := false
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleText && a.Name == "idx-39" && a.Bounds.X >= table.X && a.Bounds.W > 0 && a.Bounds.H > 0 {
				if a.Bounds.Y+a.Bounds.H > bottom {
					t.Errorf("h=%.0f: last row is clipped below table bottom: %+v bottom=%.1f", h, a.Bounds, bottom)
				}
				found = true
				break
			}
		}
		if !found {
			t.Errorf("h=%.0f: last index row not visible after scrolling to bottom", h)
		}
		tt.Close()
	}
}

// TestOverviewHasNoNestedTableScrolling verifies overview card tables grow to
// their full row count so only the overview page scrolls, instead of trapping
// the wheel in an inner table scroll area.
func TestOverviewHasNoNestedTableScrolling(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	shards := make([]es.ShardInfo, 24)
	for i := range shards {
		shards[i] = es.ShardInfo{
			Index: fmt.Sprintf("idx-%02d", i), Shard: 0, Primary: true, State: "STARTED", Node: "node-1",
		}
	}
	ov := demoOverview([]es.IndexSummary{{Name: "idx-00", Health: "green", Status: "open", Pri: 1, Rep: 0}}, shards)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1280, 620)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	tt.Frame()

	allShards, ok := tt.Find("全部分片")
	if !ok {
		t.Fatalf("missing 全部分片 table; texts=%q", tt.Texts())
	}
	// 24 rows * 30 + header must exceed the old 8-row cap (~275).
	if allShards.H < 600 {
		t.Fatalf("all-shards table height = %.1f, want full 24 rows (no inner scroll cap)", allShards.H)
	}
	// Bring the tall table into the viewport, then scroll with the pointer
	// over the table: the overview page itself must scroll (the table moves
	// up), proving the wheel is not trapped in a nested table scroll.
	pagePt := ui.Point{X: allShards.X + allShards.W/2, Y: 260}
	for i := 0; i < 30 && allShards.Y > 300; i++ {
		tt.Scroll(pagePt, 0, 240)
		tt.Frame()
		allShards, _ = tt.Find("全部分片")
	}
	if allShards.Y > 400 {
		t.Fatalf("could not scroll overview table into view; Y=%.1f", allShards.Y)
	}
	beforeY := allShards.Y
	pt := ui.Point{X: allShards.X + allShards.W/2, Y: min(max(allShards.Y+120, 120), 520)}
	for i := 0; i < 4; i++ {
		tt.Scroll(pt, 0, 300)
		tt.Frame()
	}
	after, ok := tt.Find("全部分片")
	if !ok {
		t.Fatalf("table disappeared after scrolling; texts=%q", tt.Texts())
	}
	if after.Y >= beforeY {
		t.Errorf("overview page did not scroll over table: before Y=%.1f after Y=%.1f", beforeY, after.Y)
	}
	checkTesterClean(t, tt)
}

// TestOverviewPaginationUsesDefaultPageSize verifies that long overview tables
// paginate at the shared default page size instead of rendering every row on
// one giant page.
func TestOverviewPaginationUsesDefaultPageSize(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	prefs := st.Prefs.Peek()
	prefs.DefaultSize = 20
	st.Prefs.Set(prefs)

	shards := make([]es.ShardInfo, 95)
	for i := range shards {
		state := "STARTED"
		shards[i] = es.ShardInfo{
			Index: fmt.Sprintf("shard-%02d", i), Shard: 0, Primary: true, State: state, Node: "node-1",
		}
	}
	ov := demoOverview([]es.IndexSummary{{Name: "main-idx", Health: "green", Status: "open", Pri: 1, Rep: 0}}, shards)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1280, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")
	tt.Frame()

	table, ok := tt.Find("全部分片")
	if !ok {
		t.Fatalf("missing 全部分片 table; texts=%q", tt.Texts())
	}
	// 20 rows * 30 + 33 chrome = 633, not 95 * 30.
	if table.H > 700 || table.H < 600 {
		t.Fatalf("all-shards table height = %.1f, want one 20-row page (~633)", table.H)
	}
	firstPage := "第 1 / 5 页 · 显示 1–20 / 共 95 条"
	var next ui.Rect
	var hasNext bool
	for i := 0; i < 60; i++ {
		if tt.HasText(firstPage) {
			next, hasNext = tt.Find("下一页")
			if hasNext && next.Y >= 90 && next.Y+next.H <= 650 && next.W > 0 && next.H > 0 {
				break
			}
		}
		tt.Scroll(ui.Point{X: 700, Y: 300}, 0, 240)
		tt.Frame()
	}
	if !tt.HasText(firstPage) {
		t.Fatalf("missing first page summary %q", firstPage)
	}
	if !hasNext {
		t.Fatalf("next page button missing; texts=%q", tt.Texts())
	}
	tt.ClickAt(next.Center())
	tt.Frame()
	if !tt.HasText("第 2 / 5 页 · 显示 21–40 / 共 95 条") {
		t.Errorf("missing second page summary; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("shard-20"); !ok {
		t.Errorf("second page should show shard-20; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("shard-00"); ok {
		t.Errorf("first page row shard-00 should no longer show on page 2")
	}
	checkTesterClean(t, tt)
}
