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

// waitForText pumps the tester's frame loop until want shows or the deadline
// passes, letting async HTTP work in tests post its result back.
func waitForText(t *testing.T, tt *ui.Tester, want string) bool {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if tt.HasText(want) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		time.Sleep(10 * time.Millisecond)
	}
}

func TestOverviewShardExplainAndNodeDetails(t *testing.T) {
	var gotExplain string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_cluster/allocation/explain" && r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			gotExplain = string(b)
			io.WriteString(w, `{
				"index": "logs-2026",
				"shard": 0,
				"primary": false,
				"current_state": "unassigned",
				"unassigned_info": {"reason": "ALLOCATION_FAILED", "at": "2026-12-17T07:20:11.123Z", "last_allocation_status": "no_attempt"},
				"can_allocate": "no",
				"allocate_explanation": "cannot allocate because allocation is not permitted to any of the nodes",
				"node_allocation_decisions": [{
					"node_id": "n1", "node_name": "node-1", "node_decision": "no", "weight_ranking": 1,
					"deciders": [{"decider": "disk_threshold", "decision": "NO", "explanation": "the node is above the high watermark cluster setting"}]
				}]
			}`)
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()

	st := newTestState(t)
	p := sampleProfile()
	p.ID = "conn-overview"
	p.Name = "本地概览"
	p.URLs = srv.URL
	installProfile(t, st, p)
	markConnected(st, p.ID)

	rt := st.Runtime(p.ID)
	ov := *rt.Overview.Peek()
	rt.Info.Set(&es.Info{Version: "8.12.0", ClusterUUID: "uuid-abc", LuceneVersion: "9.9.0"})
	rt.Overview.Set(&es.Overview{
		Health: ov.Health,
		Nodes: []es.NodeInfo{{
			ID: "n1", Name: "node-1", Host: "10.0.0.1", IP: "10.0.0.1",
			TransportAddress: "10.0.0.1:9300", Version: "8.12.0",
			Roles: []string{"master", "data_hot"}, Master: true,
			Attributes:    map[string]string{"rack": "r1"},
			HeapUsedBytes: 300 << 20, HeapMaxBytes: 1024 << 20,
			MemUsedBytes: 6 << 30, MemTotalBytes: 16 << 30,
			CPUPercent: 37.5, HasCPU: true, CPUCores: 8,
			Load1m: 1.25, Load5m: 0.75, Load15m: 0.5, HasLoad: true,
			DiskTotalBytes: 100 << 30, DiskAvailBytes: 40 << 30, DiskUsedBytes: 60 << 30,
			UptimeMs: (2*24 + 3) * 3600 * 1000,
		}},
		Indices: ov.Indices,
		Shards: []es.ShardInfo{
			{Index: "logs-2026", Shard: 0, Primary: true, State: "STARTED", Docs: 1200, StoreBytes: 1 << 20, Node: "node-1", NodeID: "n1", IP: "10.0.0.1", SyncID: "sync-1"},
			{Index: "logs-2026", Shard: 0, Primary: false, State: "UNASSIGNED", UnassignedReason: "ALLOCATION_FAILED", UnassignedDetails: "failed to create shard", UnassignedFor: "12.5m", UnassignedAt: "2026-12-17T07:20:11.123Z"},
		},
		Aliases: ov.Aliases,
	})

	tt := ui.NewTester(func() { Root(st) }, 1400, 1200)
	t.Cleanup(tt.Close)

	clickText(t, tt, "集群概览")
	for _, want := range []string{
		"集群信息", "uuid-abc", "8.12.0", "Lucene 9.9.0", "node-1",
		"未就绪分片", "分配失败（达到重试上限）", "共 2 个分片 · 已就绪 1 · 未就绪 1",
		"分片（Shards）", "37.5% · 8 核", "1.25 / 0.75 / 0.50", "2 天 3 小时",
	} {
		if !tt.HasText(want) {
			t.Errorf("overview missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Clicking an unready shard's "View reason" opens its parameters and
	// loads the allocation explain diagnosis from the cluster.
	clickText(t, tt, "查看原因")
	for _, want := range []string{"分片详情", "分片参数", "未就绪信息", "failed to create shard", "分配诊断（_cluster/allocation/explain）"} {
		if !tt.HasText(want) {
			t.Errorf("shard dialog missing %q; texts=%q", want, tt.Texts())
		}
	}
	if !waitForText(t, tt, "the node is above the high watermark") {
		t.Fatalf("allocation explain result missing; texts=%q", tt.Texts())
	}
	if !strings.Contains(gotExplain, `"index":"logs-2026"`) || !strings.Contains(gotExplain, `"primary":false`) {
		t.Errorf("explain request body = %q", gotExplain)
	}
	for _, want := range []string{"cannot allocate because allocation", "disk_threshold", "node-1", "不可分配", "否（no）"} {
		if !tt.HasText(want) {
			t.Errorf("explain view missing %q; texts=%q", want, tt.Texts())
		}
	}
	// Scroll the dialog down and toggle the raw JSON panel.
	tt.Scroll(ui.Point{X: 700, Y: 700}, 0, 400)
	tt.Frame()
	if err := tt.Click("查看原始响应 JSON"); err != nil {
		t.Fatalf("show raw json: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("收起原始响应 JSON") {
		t.Errorf("raw json toggle did not switch; texts=%q", tt.Texts())
	}
	tt.Scroll(ui.Point{X: 700, Y: 700}, 0, -600)
	tt.Frame()
	clickText(t, tt, "关闭")

	// Node "Details" opens all collected node parameters. Click a visible
	// cell of the node row to activate it (the rightmost "详情" column is
	// off-screen at this width and requires horizontal scrolling).
	if err := tt.Click("37.5% · 8 核"); err != nil {
		t.Fatalf("open node detail: %v", err)
	}
	for _, want := range []string{"节点详情", "节点参数", "10.0.0.1:9300", "rack", "r1", "节点属性（attributes）"} {
		if !tt.HasText(want) {
			t.Errorf("node dialog missing %q; texts=%q", want, tt.Texts())
		}
	}
	clickText(t, tt, "关闭")

	// Index management carries a name filter box; long usage hints live in
	// the title tooltip so the page stays compact.
	clickText(t, tt, "索引管理")
	if _, ok := tt.Find("过滤索引"); !ok {
		t.Errorf("index filter missing; texts=%q", tt.Texts())
	}
	if tt.HasText("查询与排序文档请使用“结构化查询”或“任意请求”。") {
		t.Errorf("long index management hint should be folded into a tooltip; texts=%q", tt.Texts())
	}
}

func TestBrowserDetailTableSearchAndQueryIndexSelect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/logs-2026/_mapping":
			io.WriteString(w, `{"logs-2026":{"mappings":{"properties":{"message":{"type":"text"},"level":{"type":"keyword"}}}}}`)
		case strings.HasSuffix(r.URL.Path, "/_search") && r.Method == http.MethodPost:
			io.WriteString(w, `{"took":3,"timed_out":false,"_shards":{"total":1,"successful":1,"failed":0},"hits":{"total":{"value":1,"relation":"eq"},"max_score":1.0,"hits":[{"_index":"logs-2026","_id":"doc-1","_score":1.0,"_source":{"message":"hello world error","level":"info","nested":{"path":"/var/log/app.log"}}}]}}`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	st := newTestState(t)
	p := sampleProfile()
	p.ID = "conn-browser"
	p.URLs = srv.URL
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1400, 900)
	t.Cleanup(tt.Close)

	// Open the browser tab from the sidebar and wait for the hit to arrive.
	if err := tt.Click("logs-2026"); err != nil {
		t.Fatalf("open browser: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !waitForText(t, tt, "hello world error") {
		t.Fatalf("search hit missing; texts=%q", tt.Texts())
	}

	// Clicking the hit selects it and expands the detail pane in table mode.
	if err := tt.Click("hello world error"); err != nil {
		t.Fatalf("select hit: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"文档详情", "搜索文档内容", "表格", "JSON", "复制 _source"} {
		if !tt.HasText(want) {
			t.Errorf("hit detail missing %q; texts=%q", want, tt.Texts())
		}
	}
	if !tt.HasText("/var/log/app.log") {
		t.Errorf("flattened nested field missing in table view; texts=%q", tt.Texts())
	}

	// Search a keyword: the match count shows and highlights are applied.
	if err := tt.Click("搜索文档内容"); err != nil {
		t.Fatalf("focus detail search: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("error")
	tt.Frame()
	if !waitForText(t, tt, "匹配 1 处") {
		t.Errorf("highlight match count missing; texts=%q", tt.Texts())
	}

	// Switch to raw JSON view.
	clickText(t, tt, "JSON")
	if !tt.HasText("\"level\": \"info\"") {
		t.Errorf("json view missing quoted source; texts=%q", tt.Texts())
	}
	clickText(t, tt, "表格")

	// Structured query index selector lists cluster indices instead of a
	// free-text index input.
	clickText(t, tt, "结构化查询")
	if tt.HasText("_all 或索引名 / 通配符，如 logs-*") {
		t.Errorf("query index should no longer be a free-text input; texts=%q", tt.Texts())
	}
	for _, want := range []string{"加载字段", "索引", "每页条数"} {
		if !tt.HasText(want) {
			t.Errorf("query view missing %q; texts=%q", want, tt.Texts())
		}
	}
	if !tt.HasText("_all（全部索引）") && !tt.HasText("logs-2026") {
		t.Errorf("query index select missing options; texts=%q", tt.Texts())
	}
}
