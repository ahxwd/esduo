// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// deleteIndexMock records DELETE requests while answering other ES calls
// enough for an already-seeded overview to remain usable.
func deleteIndexMock(t *testing.T) (*httptest.Server, chan string, *atomic.Int64) {
	t.Helper()
	deletes := make(chan string, 16)
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method == http.MethodDelete {
			deletes <- r.URL.Path + "|" + r.Header.Get("Authorization")
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"acknowledged":true}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/_cat/indices":
			io.WriteString(w, `[]`)
		default:
			io.WriteString(w, `{}`)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, deletes, &hits
}

func pumpUI(tt *ui.Tester, dur time.Duration) {
	deadline := time.Now().Add(dur)
	for time.Now().Before(deadline) {
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
}

func waitDeleteRequest(t *testing.T, ch chan string, timeout time.Duration) string {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(timeout):
		t.Fatal("timed out waiting for DELETE request")
		return ""
	}
}

func assertNoDeleteRequest(t *testing.T, ch chan string, wait time.Duration) {
	t.Helper()
	select {
	case got := <-ch:
		t.Fatalf("unexpected DELETE request: %q", got)
	case <-time.After(wait):
	}
}

// TestDeleteConfirmFieldCopiesResourceName checks the reusable typed
// confirmation block: it shows the target, copies the exact resource name and
// exposes the confirmation field.
func TestDeleteConfirmFieldCopiesResourceName(t *testing.T) {
	input := ui.NewSignal("")
	tt := ui.NewTester(func() {
		deleteConfirmField(input, "索引", "orders-2026")
	}, 900, 500)
	t.Cleanup(tt.Close)
	tt.SetClipboard("")

	if !tt.HasText("索引：orders-2026") {
		t.Fatalf("resource line missing; texts=%q", tt.Texts())
	}
	if !tt.HasText("删除操作不可恢复：请输入“确认”以继续。") {
		t.Fatalf("confirmation hint missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("复制资源名"); err != nil {
		t.Fatalf("click copy resource: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if got := tt.Clipboard(); got != "orders-2026" {
		t.Errorf("clipboard = %q, want orders-2026", got)
	}
	if !tt.HasText("已复制到剪贴板，可在下方粘贴（" + pasteShortcutLabel() + "）") {
		t.Errorf("copy feedback missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestDeleteIndexTypedConfirmationFullFlow is the black-box UI flow for a
// writable connection: the delete menu opens a modal, empty or wrong input
// keeps the confirm button inert, cancellation clears stale input, and only
// the exact word 确认 sends DELETE for the chosen index.
func TestDeleteIndexTypedConfirmationFullFlow(t *testing.T) {
	srv, deletes, _ := deleteIndexMock(t)
	st := newTestState(t)
	p := sampleProfile()
	p.ID, p.Name, p.URLs = "conn-write", "可写集群", srv.URL
	p.ReadOnly = false
	p.AuthMode = es.AuthNone
	p.Normalize()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "索引管理")
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()

	openDeleteDialog := func() {
		t.Helper()
		if err := tt.RightClick("logs-2026"); err != nil {
			t.Fatalf("right-click index row: %v (texts=%q)", err, tt.Texts())
		}
		tt.Frame()
		if err := chooseTestMenu(t, tt, "删除索引…"); err != nil {
			t.Fatalf("choose delete index: %v (menu=%q)", err, testMenu(tt))
		}
		tt.Frame()
	}

	openDeleteDialog()
	for _, want := range []string{
		"确定删除索引 “logs-2026” 吗？该操作不可恢复，索引中的全部文档与配置都会被删除。",
		"索引：logs-2026",
		"删除操作不可恢复：请输入“确认”以继续。",
		"输入确认以删除",
	} {
		if !tt.HasText(want) {
			t.Fatalf("delete dialog missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Empty input cannot delete.
	clickText(t, tt, "确认删除")
	if !tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("dialog closed without typed confirmation")
	}
	assertNoDeleteRequest(t, deletes, 80*time.Millisecond)

	// Wrong/partial input cannot delete either.
	clickTextField(t, tt, "输入确认以删除")
	tt.Type("确")
	tt.Frame()
	clickText(t, tt, "确认删除")
	if !tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("dialog closed with wrong confirmation word")
	}
	assertNoDeleteRequest(t, deletes, 80*time.Millisecond)

	// Cancel closes the dialog without sending anything and discards input.
	clickText(t, tt, "取消")
	if tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("cancel did not close the delete dialog")
	}
	assertNoDeleteRequest(t, deletes, 80*time.Millisecond)

	// Reopening starts with empty confirmation; old input cannot be reused.
	openDeleteDialog()
	clickText(t, tt, "确认删除")
	if !tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("stale confirmation survived dialog reopen")
	}
	clickTextField(t, tt, "输入确认以删除")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyDelete)
	tt.Type("确认")
	tt.Frame()
	clickText(t, tt, "确认删除")
	if tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("dialog did not close after typing 确认")
	}
	got := waitDeleteRequest(t, deletes, 2*time.Second)
	if got != "/logs-2026|" {
		t.Errorf("DELETE request = %q, want /logs-2026 without auth", got)
	}
	pumpUI(tt, 120*time.Millisecond)
	checkTesterClean(t, tt)
}

// TestReadOnlyDeleteIndexBlockedInUI verifies read-only connections cannot
// open the typed delete flow from the menu and a directly opened dialog keeps
// the confirm button disabled with no network request.
func TestReadOnlyDeleteIndexBlockedInUI(t *testing.T) {
	srv, deletes, hits := deleteIndexMock(t)
	st := newTestState(t)
	p := sampleProfile()
	p.ID, p.Name, p.URLs = "conn-ro", "只读集群", srv.URL
	p.ReadOnly = true
	p.AuthMode = es.AuthNone
	p.Normalize()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "索引管理")
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.Frame()
	if err := tt.RightClick("logs-2026"); err != nil {
		t.Fatalf("right-click index row: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	item, ok := findTestMenuItem(tt, "删除索引…")
	if !ok {
		t.Fatalf("delete menu item missing; menu=%q", testMenu(tt))
	}
	if !item.Disabled {
		t.Errorf("delete menu item should be disabled in read-only mode")
	}
	closeTestMenu(tt)
	tt.Frame()
	if hits.Load() != 0 {
		t.Fatalf("read-only UI made network requests: %d", hits.Load())
	}

	// Direct dialog test (white-box): even if the dialog is somehow opened,
	// it shows the read-only warning and the delete action stays inert.
	target := ui.NewSignal("logs-2026")
	dt := ui.NewTester(func() { deleteIndexDialog(st, p.ID, target) }, 900, 600)
	t.Cleanup(dt.Close)
	dt.Frame()
	if !dt.HasText("只读模式已开启，禁止删除索引") {
		t.Fatalf("read-only warning missing; texts=%q", dt.Texts())
	}
	if dt.HasText("输入确认以删除") {
		t.Errorf("read-only delete dialog should not ask for typed confirmation")
	}
	clickText(t, dt, "确认删除")
	if !dt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatal("read-only dialog closed despite blocked action")
	}
	assertNoDeleteRequest(t, deletes, 80*time.Millisecond)
	if hits.Load() != 0 {
		t.Fatalf("read-only dialog reached the cluster: %d requests", hits.Load())
	}
	checkTesterClean(t, dt)
}

// TestDeleteIndexConfirmationFixesTargetProfile verifies the confirmation
// dialog stays bound to the source cluster: switching the active profile while
// the dialog is open still deletes only from the original cluster.
func TestDeleteIndexConfirmationFixesTargetProfile(t *testing.T) {
	srvA, deletesA, _ := deleteIndexMock(t)
	srvB, deletesB, _ := deleteIndexMock(t)
	st := newTestState(t)
	pA := sampleProfile()
	pA.ID, pA.Name, pA.URLs = "pA", "集群A", srvA.URL
	pA.ReadOnly = false
	pA.AuthMode = es.AuthNone
	pA.Normalize()
	pB := sampleProfile()
	pB.ID, pB.Name, pB.URLs = "pB", "集群B", srvB.URL
	pB.ReadOnly = false
	pB.AuthMode = es.AuthNone
	pB.Normalize()
	if err := st.Store.SaveProfiles([]es.Profile{pA, pB}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{pA, pB})
	st.ActiveProfileID.Set(pA.ID)
	prefs := st.Prefs.Peek()
	prefs.ActiveProfileID = pA.ID
	st.Prefs.Set(prefs)
	markConnected(st, pA.ID)
	markConnected(st, pB.ID)
	st.ConnStates.Set(map[string]state.ConnState{
		pA.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "A", Nodes: 1, Indices: 1},
		pB.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "B", Nodes: 1, Indices: 1},
	})
	st.SetActiveProfile(nil, pA.ID)
	st.OpenIndicesTab(nil)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar: %v", err)
	}
	tt.Frame()
	if err := tt.RightClick("logs-2026"); err != nil {
		t.Fatalf("right-click index row: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := chooseTestMenu(t, tt, "删除索引…"); err != nil {
		t.Fatalf("choose delete index: %v", err)
	}
	tt.Frame()
	// Switch active profile to B while the dialog is still open.
	st.SetActiveProfile(nil, pB.ID)
	tt.Frame()
	if !tt.HasText("确定删除索引 “logs-2026” 吗？") {
		t.Fatalf("delete dialog lost after profile switch; texts=%q", tt.Texts())
	}
	clickTextField(t, tt, "输入确认以删除")
	tt.Type("确认")
	tt.Frame()
	clickText(t, tt, "确认删除")
	got := waitDeleteRequest(t, deletesA, 2*time.Second)
	if got != "/logs-2026|" {
		t.Errorf("cluster A DELETE = %q", got)
	}
	select {
	case got := <-deletesB:
		t.Fatalf("cluster B received DELETE %q from cluster A dialog", got)
	case <-time.After(120 * time.Millisecond):
	}
	pumpUI(tt, 120*time.Millisecond)
	checkTesterClean(t, tt)
}

// BenchmarkDeleteConfirmFieldRender measures the frame cost of the typed
// confirmation UI with a very long index name.
func BenchmarkDeleteConfirmFieldRender(b *testing.B) {
	input := ui.NewSignal("")
	longName := strings.Repeat("index-", 40) + "tail"
	tt := ui.NewTester(func() { deleteConfirmField(input, "索引", longName) }, 1200, 700)
	defer tt.Close()
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// TestDeleteConfirmFieldRenderPerformance keeps the dialog well inside the
// interactive frame budget even for very long index names.
func TestDeleteConfirmFieldRenderPerformance(t *testing.T) {
	input := ui.NewSignal("")
	longName := strings.Repeat("index-", 40) + "tail"
	tt := ui.NewTester(func() { deleteConfirmField(input, "索引", longName) }, 1200, 700)
	t.Cleanup(tt.Close)
	tt.Frame()
	const frames = 20
	start := time.Now()
	for i := 0; i < frames; i++ {
		tt.Frame()
	}
	avg := time.Since(start) / frames
	t.Logf("delete confirmation dialog frame avg = %s (name=%d bytes)", avg, len(longName))
	if avg > 50*time.Millisecond {
		t.Fatalf("delete dialog render too slow: %s", avg)
	}
	checkTesterClean(t, tt)
}
