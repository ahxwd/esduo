// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

func seedLargeClusterOverview() es.Overview {
	const nodes, indices, shardsPerIndex, replicas = 30, 60, 4, 1
	ov := es.Overview{
		Health: es.Health{
			ClusterName: "perf-cluster", Status: "yellow",
			NumberOfNodes: nodes, NumberOfDataNodes: nodes,
			ActiveShards: indices * shardsPerIndex * (replicas + 1),
		},
		FetchedAt: time.Now(),
	}
	for n := 0; n < nodes; n++ {
		ov.Nodes = append(ov.Nodes, es.NodeInfo{
			ID: fmt.Sprintf("n%d", n), Name: fmt.Sprintf("node-%02d", n),
			Roles: []string{"master", "data"}, Master: n == 0,
			CPUPercent: 40, HasCPU: true, CPUCores: 8, UptimeMs: 3600_000,
			Disks: []es.DiskInfo{
				{Path: "/var/lib/es/data", Mount: "/mnt/data", Type: "ext4", TotalBytes: 2 << 40, UsedBytes: 1 << 40, AvailBytes: 1 << 40},
				{Path: "/var/lib/es/warm", Mount: "/mnt/warm", Type: "xfs", TotalBytes: 4 << 40, UsedBytes: 3 << 40, AvailBytes: 1 << 40},
			},
		})
		for i := 0; i < indices; i++ {
			name := fmt.Sprintf("logs-2026-%03d", i)
			ov.Indices = append(ov.Indices, es.IndexSummary{
				Name: name, Health: "green", Status: "open",
				Pri: shardsPerIndex, Rep: replicas, DocsCount: 1_000_000, StoreSizeBytes: 1 << 30,
				Aliases: []string{"logs"},
			})
			for s := 0; s < shardsPerIndex; s++ {
				for r := 0; r <= replicas; r++ {
					ni := (i*shardsPerIndex*(replicas+1) + s*(replicas+1) + r) % nodes
					ov.Shards = append(ov.Shards, es.ShardInfo{
						Index: name, Shard: s, Primary: r == 0, State: "STARTED",
						Node: fmt.Sprintf("node-%02d", ni), NodeID: fmt.Sprintf("n%d", ni),
						Docs: 250_000, StoreBytes: 256 << 20,
					})
				}
			}
		}
	}
	// One unassigned shard exercises the special last row.
	ov.Shards = append(ov.Shards, es.ShardInfo{
		Index: ov.Indices[0].Name, Shard: 0, Primary: false, State: "UNASSIGNED",
		UnassignedReason: "ALLOCATION_FAILED",
	})
	return ov
}

func newLargeClusterState(tb testing.TB) *state.AppState {
	tb.Helper()
	st := newTestState(tb)
	p := sampleProfile()
	installProfile(tb, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := seedLargeClusterOverview()
	rt.Overview.Set(&ov)
	rt.OverviewLoaded.Set(true)
	// Open the overview tab so every benchmark/test frame actually lays out
	// and paints the large overview instead of the empty workspace.
	st.OpenOverviewTab(nil)
	return st
}

// TestOverviewLargeClusterRenderPerformance guards the UI drawing path against
// pathological cluster sizes: 30 nodes, 60 indices, 481 shards and 60 disks
// must build and draw comfortably under the interactive frame budget.
func TestOverviewLargeClusterRenderPerformance(t *testing.T) {
	st := newLargeClusterState(t)
	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")

	// Warm up the first layout, then measure steady-state refresh frames: each
	// iteration installs a fresh overview snapshot (same large data, new
	// pointer) forcing a full relayout and paint of every overview card just
	// like a manual Refresh does.
	rt := st.Runtime(st.ActiveProfileID.Peek())
	baseOv := seedLargeClusterOverview()
	refresh := func() {
		ov := baseOv
		ov.FetchedAt = time.Now()
		rt.Overview.Set(&ov)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	refresh()
	const frames = 6
	start := time.Now()
	for i := 0; i < frames; i++ {
		refresh()
	}
	avg := time.Since(start) / frames
	t.Logf("large overview refresh frame avg = %s (30 nodes / 60 indices / 481 shards / 60 disks, %d bindings, %d nodes painted)",
		avg, tt.Stats().Bindings, tt.Stats().Painted)
	if avg > 250*time.Millisecond {
		t.Fatalf("overview refresh frame too slow: %s > 250ms", avg)
	}
	if !tt.HasText("分片分布（节点 × 索引）") || !tt.HasText("磁盘（Disks）") {
		t.Fatalf("large overview cards missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)

	// Benchmark-friendly measurement for regression tracking.
	res := testing.Benchmark(func(b *testing.B) {
		st := newLargeClusterState(b)
		bt := ui.NewTester(func() { Root(st) }, 1440, 900)
		defer bt.Close()
		bt.Frame()
		rt := st.Runtime(st.ActiveProfileID.Peek())
		base := seedLargeClusterOverview()
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ov := base
			ov.FetchedAt = time.Now()
			rt.Overview.Set(&ov)
			bt.Advance(16 * time.Millisecond)
			bt.Frame()
		}
	})
	t.Logf("BenchmarkOverviewLargeCluster: %s", res.String())
	if res.NsPerOp() > int64(250*time.Millisecond) {
		t.Fatalf("benchmark frame too slow: %s", res.String())
	}
}

// BenchmarkOverviewLargeClusterFrame reports the per-frame relayout/draw cost
// of a refreshed large cluster overview for `go test -bench`.
func BenchmarkOverviewLargeClusterFrame(b *testing.B) {
	st := newLargeClusterState(b)
	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	defer tt.Close()
	tt.Frame()
	rt := st.Runtime(st.ActiveProfileID.Peek())
	base := seedLargeClusterOverview()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ov := base
		ov.FetchedAt = time.Now()
		rt.Overview.Set(&ov)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}
