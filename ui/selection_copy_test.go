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
)

func dragCopySelection(t *testing.T, tt *ui.Tester, text string, fraction float32) string {
	t.Helper()
	rect, ok := tt.Find(text)
	if !ok {
		t.Fatalf("text %q not found; texts=%q", text, tt.Texts())
	}
	y := rect.Y + 8
	tt.Drag(ui.Point{X: rect.X + 2, Y: y}, ui.Point{X: rect.X + rect.W*fraction, Y: y})
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	tt.Frame()
	return tt.Clipboard()
}

func TestDetailDialogAndTableTextCopyable(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := *rt.Overview.Peek()
	ov.Nodes = []es.NodeInfo{{
		ID: "n1", Name: "node-1", Host: "10.20.1.11", IP: "10.20.1.11",
		TransportAddress: "10.20.1.11:9300", Version: "8.12.0",
		Roles: []string{"master", "data"}, Master: true,
		CPUPercent: 37.5, HasCPU: true, CPUCores: 8,
	}}
	rt.Overview.Set(&ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1100)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")

	// Virtualized table cells can be drag-selected and copied.
	got := dragCopySelection(t, tt, "node-1", 0.5)
	if got == "" || !strings.HasPrefix("node-1", got) {
		t.Fatalf("table cell copy = %q, want prefix of node-1", got)
	}

	// Open the node detail dialog and copy part of a detail value.
	if err := tt.Click("37.5% · 8 核"); err != nil {
		t.Fatalf("open node detail: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("节点详情") {
		t.Fatalf("node detail dialog missing; texts=%q", tt.Texts())
	}
	got = dragCopySelection(t, tt, "10.20.1.11:9300", 0.5)
	if got == "" || !strings.HasPrefix("10.20.1.11:9300", got) {
		t.Fatalf("detail dialog copy = %q, want prefix of transport address", got)
	}
	checkTesterClean(t, tt)
}
