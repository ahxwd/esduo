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
)

// TestIndexStorageShowsPrimaryAndReplicaSizes separately renders non-replica
// (primary) and replica storage across the overview info card, the index
// management table and the index detail dialog.
func TestIndexStorageShowsPrimaryAndReplicaSizes(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	ov := demoOverview([]es.IndexSummary{{
		Name: "logs-2026", Health: "green", Status: "open", Pri: 1, Rep: 1,
		DocsCount: 1200, StoreSizeBytes: 3 << 20, PriStoreSizeBytes: 1 << 20,
	}}, nil)
	seedOverview(t, st, p.ID, ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()

	// Cluster overview info card breaks the aggregate storage down.
	clickText(t, tt, "集群概览")
	if !tt.HasText("总存储 3.0 MB · 主分片存储 1.0 MB · 副本存储 2.0 MB") {
		t.Errorf("overview storage breakdown missing; texts=%q", tt.Texts())
	}

	// Index management table has separate primary and replica store columns.
	clickText(t, tt, "索引管理")
	for _, want := range []string{"主分片存储", "副本存储", "总存储 3.0 MB", "主分片存储 1.0 MB", "副本存储 2.0 MB"} {
		if !tt.HasText(want) {
			t.Errorf("index management missing storage breakdown %q; texts=%q", want, tt.Texts())
		}
	}

	// Index detail dialog also shows both sides explicitly.
	if err := tt.Click("索引详情 logs-2026"); err != nil {
		t.Fatalf("open index detail: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"总存储", "3.0 MB", "主分片存储", "1.0 MB", "副本存储", "2.0 MB"} {
		if !tt.HasText(want) {
			t.Errorf("index detail missing storage breakdown %q; texts=%q", want, tt.Texts())
		}
	}
	checkTesterClean(t, tt)
}
