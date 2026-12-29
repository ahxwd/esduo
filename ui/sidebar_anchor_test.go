// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

func anchorIndices(prefix string, n int) []es.IndexSummary {
	out := make([]es.IndexSummary, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, es.IndexSummary{
			Name:      fmt.Sprintf("%s-%03d", prefix, i),
			Health:    "green",
			Status:    "open",
			Pri:       1,
			Rep:       0,
			DocsCount: int64(i),
		})
	}
	return out
}

// TestAnchorRegistryDropsDisposedRows checks the registry semantics used by
// the sidebar letter strip: a disposed row unregisters only itself and can
// never remove a newer row registered under the same key.
func TestAnchorRegistryDropsDisposedRows(t *testing.T) {
	r := newAnchorRegistry()
	oldEntry := r.register("k", ui.Element{})
	newEntry := r.register("k", ui.Element{})
	r.unregister("k", oldEntry)
	if _, ok := r.element("k"); !ok {
		t.Fatal("stale unregister removed the newer row")
	}
	r.unregister("k", newEntry)
	if _, ok := r.element("k"); ok {
		t.Fatal("row stayed registered after its own unregister")
	}
}

// TestSidebarIndexLetterJumpCentersTarget fills the index list past the strip
// threshold and verifies clicking a letter centers that letter's first index
// in the sidebar viewport instead of parking it at the bottom edge.
func TestSidebarIndexLetterJumpCentersTarget(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	p.Name = "字母测试"
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview(nil, nil)
	indices := append(anchorIndices("alpha", 40), anchorIndices("quebec", 20)...)
	indices = append(indices, anchorIndices("zulu", 10)...)
	ov.Indices = indices
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	target := "quebec-000"
	before, ok := tt.Find(target)
	if !ok {
		t.Fatalf("target index %q not found; texts=%q", target, tt.Texts())
	}
	if err := tt.Click("q"); err != nil {
		t.Fatalf("click letter strip q: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	after, ok := tt.Find(target)
	if !ok {
		t.Fatalf("target index %q missing after jump", target)
	}
	if after.Y < 0 || after.Y >= 900 || after.Y == before.Y {
		t.Fatalf("letter jump did not scroll target into view: before=%+v after=%+v", before, after)
	}
	if after.Y < 900*0.25 || after.Y > 900*0.75 {
		t.Errorf("letter jump should center the target, not place it at an edge: after=%+v", after)
	}

	// Refreshing the overview rebuilds the For rows; the jump must still
	// resolve to the new live row rather than a disposed one.
	changed := make([]es.IndexSummary, len(indices))
	copy(changed, indices)
	for i := range changed {
		changed[i].DocsCount++
	}
	ov.Indices = changed
	seedOverview(t, st, p.ID, ov)
	tt.Frame()
	tt.Scroll(ui.Point{X: 150, Y: 420}, 0, -4000)
	tt.Frame()
	if err := tt.Click("q"); err != nil {
		t.Fatalf("click letter strip q after refresh: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	after2, ok := tt.Find(target)
	if !ok {
		t.Fatalf("target index %q missing after refresh", target)
	}
	if after2.Y < 900*0.25 || after2.Y > 900*0.75 {
		t.Errorf("letter jump after refresh should center the target: %+v", after2)
	}
	checkTesterClean(t, tt)
}
