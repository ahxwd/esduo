// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

func folderTestProfile(id, name string) es.Profile {
	p := es.NewProfile()
	p.ID, p.Name, p.URLs = id, name, "http://127.0.0.1:9200"
	p.AuthMode = es.AuthNone
	p.Normalize()
	return p
}

// TestSidebarIndexNamesIndentedWithDotAligned verifies index names are moved
// to the right of the 索引管理 label while the health dot sits centered under
// the 索 character of that label, and letter-strip anchors share the index
// name column.
func TestSidebarIndexNamesIndentedWithDotAligned(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	indices := append([]es.IndexSummary{
		{Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: 100},
		{Name: "orders", Health: "green", Status: "open", Pri: 1, Rep: 0, DocsCount: 100},
	}, anchorIndices("alpha", 30)...)
	ov := demoOverview(indices, nil)
	seedOverview(t, st, p.ID, ov)
	tt := ui.NewTester(func() { Root(st) }, 1280, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	head, ok := tt.Find("索引管理")
	if !ok {
		t.Fatalf("missing 索引管理; texts=%q", tt.Texts())
	}
	var indexX float32
	for _, name := range []string{"logs-2026", "orders", "alpha-000"} {
		row, ok := tt.Find(name)
		if !ok {
			t.Fatalf("missing index %q; texts=%q", name, tt.Texts())
		}
		if row.X <= head.X {
			t.Errorf("index %q starts at X=%.1f, want right of 索引管理 at X=%.1f", name, row.X, head.X)
		}
		indexX = row.X
	}
	dot, ok := tt.Find("索引健康状态")
	if !ok {
		t.Fatalf("missing index health dot; texts=%q", tt.Texts())
	}
	if math.Abs(float64(dot.X-head.X)) > 0.5 {
		t.Errorf("health dot starts at X=%.1f, want aligned with 索引管理 at X=%.1f", dot.X, head.X)
	}
	anchor, ok := tt.Find("a")
	if !ok {
		t.Fatalf("missing letter-strip anchor a; texts=%q", tt.Texts())
	}
	if math.Abs(float64(anchor.X-indexX)) > 0.5 {
		t.Errorf("letter-strip anchor starts at X=%.1f, want aligned with index names at X=%.1f", anchor.X, indexX)
	}
	checkTesterClean(t, tt)
}

func TestSidebarMultiSelectCtrlDragIntoAndOutOfFolder(t *testing.T) {
	st := newTestState(t)
	p1 := folderTestProfile("p1", "甲连接")
	p2 := folderTestProfile("p2", "乙连接")
	p3 := folderTestProfile("p3", "丙连接")
	if err := st.Store.SaveProfiles([]es.Profile{p1, p2, p3}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{p1, p2, p3})
	st.ActiveProfileID.Set(p1.ID)
	prefs := st.Prefs.Peek()
	prefs.ActiveProfileID = p1.ID
	st.Prefs.Set(prefs)
	if err := st.CreateFolder(nil, "目标"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { Root(st) }, 1280, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	row1, ok := tt.Find("展开或收起 甲连接")
	if !ok {
		t.Fatalf("missing p1 row; texts=%q", tt.Texts())
	}
	row2, ok := tt.Find("展开或收起 乙连接")
	if !ok {
		t.Fatalf("missing p2 row; texts=%q", tt.Texts())
	}
	target, ok := tt.Find("展开或收起文件夹 目标")
	if !ok {
		t.Fatalf("missing target folder; texts=%q", tt.Texts())
	}
	tt.HoldModifiers(ui.Ctrl)
	tt.ClickAt(row1.Center())
	tt.Frame()
	tt.ClickAt(row2.Center())
	tt.Frame()
	tt.HoldModifiers(0)
	tt.Frame()

	// Dragging one selected connection carries the whole Ctrl selection.
	tt.Drag(row1.Center(), target.Center())
	tt.Frame()
	for _, id := range []string{"p1", "p2"} {
		if p, _ := st.Profile(id); p.Folder != "目标" {
			t.Errorf("%s.Folder = %q, want 目标 after multi-drag", id, p.Folder)
		}
	}
	if p, _ := st.Profile("p3"); p.Folder != "" {
		t.Errorf("unselected p3 moved to %q", p.Folder)
	}

	// Select both now-filed connections again and drag them onto the blank
	// area below the rows to move them back to the top level.
	row1, _ = tt.Find("展开或收起 甲连接")
	row2, _ = tt.Find("展开或收起 乙连接")
	tt.HoldModifiers(ui.Ctrl)
	tt.ClickAt(row1.Center())
	tt.Frame()
	tt.ClickAt(row2.Center())
	tt.Frame()
	tt.HoldModifiers(0)
	tt.Frame()
	tt.Drag(row1.Center(), ui.Point{X: 120, Y: 620})
	tt.Frame()
	for _, id := range []string{"p1", "p2"} {
		if p, _ := st.Profile(id); p.Folder != "" {
			t.Errorf("%s.Folder = %q, want top level after dragging out", id, p.Folder)
		}
	}
	checkTesterClean(t, tt)
}

func TestSidebarShiftRangeDragAndNestedFolderMove(t *testing.T) {
	st := newTestState(t)
	p1 := folderTestProfile("p1", "甲连接")
	p2 := folderTestProfile("p2", "乙连接")
	p3 := folderTestProfile("p3", "丙连接")
	if err := st.Store.SaveProfiles([]es.Profile{p1, p2, p3}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{p1, p2, p3})
	st.ActiveProfileID.Set(p1.ID)
	if err := st.CreateFolder(nil, "父/子"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateFolder(nil, "目标"); err != nil {
		t.Fatal(err)
	}
	st.MoveProfileToFolder(nil, p1.ID, "父/子")
	tt := ui.NewTester(func() { Root(st) }, 1280, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if _, ok := tt.Find("展开或收起文件夹 父"); !ok {
		t.Fatalf("missing parent folder; texts=%q", tt.Texts())
	}
	child, ok := tt.Find("展开或收起文件夹 父/子")
	if !ok {
		t.Fatalf("missing nested child folder; texts=%q", tt.Texts())
	}
	target, ok := tt.Find("展开或收起文件夹 目标")
	if !ok {
		t.Fatalf("missing target folder; texts=%q", tt.Texts())
	}
	// Drag a folder row onto another folder to re-nest it.
	tt.Drag(child.Center(), target.Center())
	tt.Frame()
	if p, _ := st.Profile(p1.ID); p.Folder != "目标/子" {
		t.Fatalf("p1.Folder = %q, want 目标/子 after moving folder", p.Folder)
	}
	if p, _ := st.Profile(p2.ID); p.Folder != "" {
		t.Fatalf("p2.Folder = %q", p.Folder)
	}

	// Shift-click selects a visible range of rows and dragging moves them.
	row2, ok := tt.Find("展开或收起 乙连接")
	if !ok {
		t.Fatalf("missing p2 row; texts=%q", tt.Texts())
	}
	tt.ClickAt(row2.Center())
	tt.Frame()
	// Clicking p2 expands its tree, shifting the rows below it: re-find the
	// target row and folder row before Shift-clicking and dragging.
	row3, ok := tt.Find("展开或收起 丙连接")
	if !ok {
		t.Fatalf("missing p3 row; texts=%q", tt.Texts())
	}
	row2, _ = tt.Find("展开或收起 乙连接")
	target, _ = tt.Find("展开或收起文件夹 目标")
	tt.HoldModifiers(ui.Shift)
	tt.ClickAt(row3.Center())
	tt.Frame()
	tt.HoldModifiers(0)
	tt.Frame()
	tt.Drag(row2.Center(), target.Center())
	tt.Frame()
	for _, id := range []string{p2.ID, p3.ID} {
		if p, _ := st.Profile(id); p.Folder != "目标" {
			t.Errorf("%s.Folder = %q, want 目标 after Shift-range drag", id, p.Folder)
		}
	}
	checkTesterClean(t, tt)
}

func TestSidebarFolderContextMenuCreatesNestedSubfolder(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	if err := st.CreateFolder(nil, "父"); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() { Root(st) }, 1280, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.RightClick("展开或收起文件夹 父"); err != nil {
		t.Fatalf("right-click folder: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := chooseTestMenu(t, tt, "新建子文件夹"); err != nil {
		t.Fatalf("choose 新建子文件夹: %v (menu=%q)", err, testMenu(tt))
	}
	tt.Frame()
	if !tt.HasText("父文件夹：父（当前第 2 层，最多 3 层）") {
		t.Errorf("missing parent depth hint; texts=%q", tt.Texts())
	}
	if err := tt.Click("文件夹名称"); err != nil {
		t.Fatalf("focus folder name: %v", err)
	}
	tt.Type("子")
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save subfolder: %v", err)
	}
	tt.Frame()
	found := false
	for _, f := range st.FolderList() {
		if f == "父/子" {
			found = true
		}
	}
	if !found {
		t.Fatalf("FolderList = %v, want 父/子", st.FolderList())
	}
	if _, ok := tt.Find("展开或收起文件夹 父/子"); !ok {
		t.Errorf("nested folder missing from sidebar; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestFolderContextMenuBatchConnectAndDisconnect verifies the folder row
// context menu exposes one-click batch connect/disconnect and disconnect tears
// down the folder's connections while keeping the folder and profiles.
func TestFolderContextMenuBatchConnectAndDisconnect(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	p.Folder = "批量"
	installProfile(t, st, p)
	markConnected(st, p.ID)
	tt := ui.NewTester(func() { Root(st) }, 1280, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.RightClick("展开或收起文件夹 批量"); err != nil {
		t.Fatalf("right-click folder: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	menu := strings.Join(testMenu(tt), "|")
	for _, want := range []string{"一键连接当前文件夹下所有连接", "一键断开当前文件夹下所有连接"} {
		if !strings.Contains(menu, want) {
			t.Fatalf("folder context menu missing %q: %q", want, menu)
		}
	}
	if err := chooseTestMenu(t, tt, "一键断开当前文件夹下所有连接"); err != nil {
		t.Fatalf("choose disconnect: %v (menu=%q)", err, testMenu(tt))
	}
	tt.Frame()
	if cs := st.ConnStateOf(p.ID); cs.Status != state.StatusIdle {
		t.Errorf("profile status after folder disconnect = %s, want idle", cs.Status)
	}
	if len(st.FolderProfiles("批量")) != 1 {
		t.Errorf("folder membership changed after disconnect: %+v", st.FolderList())
	}
	checkTesterClean(t, tt)
}
