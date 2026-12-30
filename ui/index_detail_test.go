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
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

func TestOverviewDisksAndShardDistributionSquares(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := es.Overview{
		Health: es.Health{ClusterName: "esduo-test", Status: "yellow", NumberOfNodes: 2, NumberOfDataNodes: 2},
		Nodes: []es.NodeInfo{
			{
				ID: "n1", Name: "node-1", Roles: []string{"master", "data"}, Master: true,
				CPUPercent: 50, HasCPU: true, CPUCores: 8,
				Disks: []es.DiskInfo{
					{Path: "/var/lib/es/data1", Mount: "/mnt/es1", Type: "ext4", TotalBytes: 2000, UsedBytes: 1500, AvailBytes: 400},
					{Path: "/var/lib/es/data2", Mount: "/mnt/es2", Type: "xfs", TotalBytes: 1000, UsedBytes: 300, AvailBytes: 600},
				},
			},
			{
				ID: "n2", Name: "node-2", Roles: []string{"data"},
				Disks: []es.DiskInfo{
					{Path: "/data", Mount: "/", Type: "overlay", TotalBytes: 1000, UsedBytes: 800, AvailBytes: 100},
				},
			},
		},
		Indices: []es.IndexSummary{
			{Name: "logs-2026", Health: "yellow", Status: "open", Pri: 2, Rep: 1, DocsCount: 10, StoreSizeBytes: 3 << 20, PriStoreSizeBytes: 1 << 20},
		},
		Shards: []es.ShardInfo{
			{Index: "logs-2026", Shard: 0, Primary: true, State: "STARTED", Node: "node-1", NodeID: "n1"},
			{Index: "logs-2026", Shard: 0, Primary: false, State: "STARTED", Node: "node-2", NodeID: "n2"},
			{Index: "logs-2026", Shard: 1, Primary: true, State: "INITIALIZING", Node: "node-1", NodeID: "n1"},
			{Index: "logs-2026", Shard: 1, Primary: false, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED"},
		},
	}
	rt.Overview.Set(&ov)
	rt.OverviewLoaded.Set(true)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1200)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "集群概览")

	for _, want := range []string{
		"磁盘（Disks）", "3 块磁盘 · 2 个节点", "/var/lib/es/data1", "/mnt/es1", "ext4", "/var/lib/es/data2",
		"分片分布（节点 × 索引）", "2 个节点 · 1 个索引 · 4 个分片",
		"已就绪（STARTED）", "初始化 / 恢复中", "迁移中", "未分配（UNASSIGNED）",
		"实心方块 = 主分片，浅色方块 = 副本；方块数字为分片号",
		"<未分配>",
	} {
		if !tt.HasText(want) {
			t.Errorf("overview missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Open node detail and verify the per-disk fs.data breakdown.
	if err := tt.Click("50.0% · 8 核"); err != nil {
		t.Fatalf("open node detail: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"节点详情", "磁盘（fs.data）", "/var/lib/es/data1", "/mnt/es1", "ext4", "75%"} {
		if !tt.HasText(want) {
			t.Errorf("node detail missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "关闭")

	// Clicking a shard square opens the same shard detail dialog.
	tt.Scroll(ui.Point{X: 700, Y: 600}, 0, 500)
	tt.Frame()
	if err := tt.Click("查看分片 logs-2026:0:p"); err != nil {
		t.Fatalf("click shard square: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"分片详情", "分片参数", "logs-2026", "同步 ID"} {
		if !tt.HasText(want) {
			t.Errorf("shard detail from square missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "关闭")
	checkTesterClean(t, tt)
}

func TestIndexDetailDialogShowsSettingsAndDiskLocations(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/logs-2026/_settings" && r.Method == http.MethodGet {
			gotQuery = r.URL.RawQuery
			io.WriteString(w, `{"logs-2026":{"settings":{
				"index.number_of_shards":"2",
				"index.number_of_replicas":"1",
				"index.refresh_interval":"30s",
				"index.creation_date":"1766563200000",
				"index.uuid":"uuid-123",
				"index.provided_name":"logs-2026",
				"index.version":{"created":"8120099"},
				"index.store.type":"fs",
				"index.codec":"best_compression",
				"index.routing.allocation.require.box_type":"hot"
			}}}`)
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()

	st := newTestState(t)
	p := sampleProfile()
	p.ID = "conn-detail"
	p.Name = "索引详情测试"
	p.URLs = srv.URL
	installProfile(t, st, p)
	markConnected(st, p.ID)
	rt := st.Runtime(p.ID)
	ov := *rt.Overview.Peek()
	ov.Nodes = []es.NodeInfo{{
		ID: "n1", Name: "node-1", Roles: []string{"master", "data"}, Master: true,
		Disks: []es.DiskInfo{{Path: "/var/lib/es/data", Mount: "/mnt/es", Type: "ext4", TotalBytes: 1000, UsedBytes: 200, AvailBytes: 800}},
	}}
	ov.Shards = []es.ShardInfo{
		{Index: "logs-2026", Shard: 0, Primary: true, State: "STARTED", Node: "node-1", NodeID: "n1", Docs: 10, StoreBytes: 1024},
		{Index: "logs-2026", Shard: 0, Primary: false, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED"},
	}
	rt.Overview.Set(&ov)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "索引管理")

	if !tt.HasText("索引详情") {
		t.Fatalf("index detail button/hint missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("索引详情 logs-2026"); err != nil {
		t.Fatalf("open index detail from row button: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !waitForText(t, tt, "30s") {
		t.Fatalf("index detail settings did not load; texts=%q", tt.Texts())
	}
	if !strings.Contains(gotQuery, "flat_settings=true") {
		t.Errorf("settings query = %q", gotQuery)
	}
	created := time.UnixMilli(1766563200000).Format("2006-01-02 15:04:05")
	for _, want := range []string{
		"索引基本信息", "索引属性（_settings）", "刷新间隔（refresh_interval）", "30s",
		"创建时间", created, "uuid-123", "logs-2026", "8120099", "fs", "best_compression",
		"index.routing.allocation.require.box_type", "hot", "全部索引设置",
		"总存储", "主分片存储", "副本存储",
	} {
		if !tt.HasText(want) {
			t.Errorf("index detail missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Scroll the dialog down to the shard disk locations and settings actions,
	// then verify the virtualized shard table and toggle raw JSON.
	tt.Scroll(ui.Point{X: 720, Y: 500}, 0, 320)
	tt.Frame()
	for _, want := range []string{"分片磁盘位置", "/mnt/es (/var/lib/es/data)", "<未分配>"} {
		if !tt.HasText(want) {
			t.Errorf("index detail disk locations missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("查看原始设置 JSON"); err != nil {
		t.Fatalf("show raw settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("收起原始设置 JSON") || !tt.HasText("\"index.refresh_interval\": \"30s\"") {
		t.Errorf("raw settings not shown; texts=%q", tt.Texts())
	}
	clickText(t, tt, "复制设置 JSON")
	if !strings.Contains(tt.Clipboard(), "index.refresh_interval") {
		t.Errorf("clipboard = %q", tt.Clipboard())
	}
	clickText(t, tt, "关闭")
	checkTesterClean(t, tt)
}
