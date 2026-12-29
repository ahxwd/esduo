// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchOverviewEnrichesNodesAndShards(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_cluster/health":
			io.WriteString(w, `{"cluster_name":"prod","status":"yellow","number_of_nodes":1,"number_of_data_nodes":1,"active_shards":1,"unassigned_shards":1,"active_shards_percent_as_number":50}`)
		case "/_nodes":
			io.WriteString(w, `{"nodes":{"n1":{"name":"node-a","host":"10.0.0.1","ip":"10.0.0.1","transport_address":"10.0.0.1:9300","version":"8.12.0","roles":["master","data_hot"],"attributes":{"rack":"r1","zone":"z1"},"jvm":{"mem":{"heap_used_in_bytes":100,"heap_max_in_bytes":1000}}}}}`)
		case "/_nodes/stats/jvm,os,fs":
			io.WriteString(w, `{"nodes":{"n1":{"name":"node-a","jvm":{"uptime_in_millis":90061000,"mem":{"heap_used_in_bytes":400,"heap_max_in_bytes":1000}},"os":{"available_processors":8,"cpu":{"percent":37.5,"load_average":{"1m":1.25,"5m":0.75,"15m":0.5}},"mem":{"used_in_bytes":300,"total_in_bytes":1000}},"fs":{"total":{"total_in_bytes":1000,"free_in_bytes":400,"available_in_bytes":300}}}}}`)
		case "/_cat/master":
			io.WriteString(w, `[{"node":"node-a"}]`)
		case "/_cat/indices":
			io.WriteString(w, `[{"index":"logs-a","health":"yellow","status":"open","pri":"1","rep":"1","docs.count":"10","docs.deleted":"1","store.size":"100","pri.store.size":"50"}]`)
		case "/_cat/aliases":
			io.WriteString(w, `[]`)
		case "/_cat/shards":
			if r.URL.Query().Get("h") != "" {
				// Rich request: verify the column list includes unassigned details.
				if !strings.Contains(r.URL.Query().Get("h"), "unassigned.reason") {
					t.Errorf("rich shards query missing unassigned.reason: %q", r.URL.RawQuery)
				}
			}
			io.WriteString(w, `[{"index":"logs-a","shard":"0","prirep":"r","state":"UNASSIGNED","docs":null,"store":null,"ip":null,"id":null,"node":null,"sync_id":null,"unassigned.reason":"ALLOCATION_FAILED","unassigned.at":"2026-12-17T07:20:11.123Z","unassigned.for":"12.5m","unassigned.details":"failed shard on node [n1]: failed to create shard"},{"index":"logs-a","shard":"0","prirep":"p","state":"STARTED","docs":"10","store":"2kb","ip":"10.0.0.1","id":"n1","node":"node-a","sync_id":"abc","unassigned.reason":null,"unassigned.at":null,"unassigned.for":null,"unassigned.details":null}]`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)
	ov, err := FetchOverview(context.Background(), c)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if len(ov.Nodes) != 1 {
		t.Fatalf("nodes = %+v", ov.Nodes)
	}
	n := ov.Nodes[0]
	if n.TransportAddress != "10.0.0.1:9300" || n.Attributes["rack"] != "r1" || n.Attributes["zone"] != "z1" {
		t.Errorf("node info extras = %+v", n)
	}
	if !n.HasCPU || n.CPUPercent != 37.5 || n.CPUCores != 8 {
		t.Errorf("cpu = %+v", n)
	}
	if !n.HasLoad || n.Load1m != 1.25 || n.Load5m != 0.75 || n.Load15m != 0.5 {
		t.Errorf("load = %+v", n)
	}
	if n.HeapUsedBytes != 400 || n.HeapMaxBytes != 1000 {
		t.Errorf("heap = %d/%d", n.HeapUsedBytes, n.HeapMaxBytes)
	}
	if n.MemUsedBytes != 300 || n.MemTotalBytes != 1000 {
		t.Errorf("mem = %d/%d", n.MemUsedBytes, n.MemTotalBytes)
	}
	if n.DiskTotalBytes != 1000 || n.DiskAvailBytes != 300 || n.DiskUsedBytes != 600 {
		t.Errorf("disk = %+v", n)
	}
	if n.UptimeMs != 90061000 || !n.IsData() {
		t.Errorf("uptime/data = %+v", n)
	}

	if len(ov.Shards) != 2 {
		t.Fatalf("shards = %+v", ov.Shards)
	}
	// Primary sorts before replica for the same shard number.
	primary, replica := ov.Shards[0], ov.Shards[1]
	if !primary.Primary || primary.State != "STARTED" || primary.NodeID != "n1" || primary.SyncID != "abc" {
		t.Errorf("primary shard = %+v", primary)
	}
	if replica.Primary || !replica.IsUnassigned() || replica.IsStarted() {
		t.Errorf("replica shard state = %+v", replica)
	}
	if replica.UnassignedReason != "ALLOCATION_FAILED" || replica.UnassignedFor != "12.5m" ||
		replica.UnassignedDetails != "failed shard on node [n1]: failed to create shard" ||
		replica.UnassignedAt != "2026-12-17T07:20:11.123Z" {
		t.Errorf("replica unassigned fields = %+v", replica)
	}
	if replica.Key() == primary.Key() || !strings.HasSuffix(primary.Key(), ":p") || !strings.HasSuffix(replica.Key(), ":r") {
		t.Errorf("shard keys = %q / %q", primary.Key(), replica.Key())
	}
}

func TestCatShardsFallsBackToDefaultColumns(t *testing.T) {
	richFailed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_cat/shards" && r.URL.Query().Get("h") != "" {
			richFailed = true
			w.WriteHeader(400)
			io.WriteString(w, `{"error":{"type":"illegal_argument_exception","reason":"request does not support [unassigned.details]"},"status":400}`)
			return
		}
		if r.URL.Path == "/_cat/shards" {
			io.WriteString(w, `[{"index":"logs-a","shard":"0","prirep":"p","state":"started","docs":"1","store":"1kb","node":"n1","ip":"127.0.0.1"}]`)
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)
	shards := fetchShards(context.Background(), c)
	if !richFailed {
		t.Fatal("expected the rich _cat/shards request to be tried first")
	}
	if len(shards) != 1 || shards[0].State != "STARTED" || !shards[0].Primary {
		t.Fatalf("fallback shards = %+v", shards)
	}
}

func TestExplainAllocationParsesAndPosts(t *testing.T) {
	var gotBody string
	mode := "unassigned"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_cluster/allocation/explain" || r.Method != "POST" {
			w.WriteHeader(404)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		if mode == "error" {
			w.WriteHeader(400)
			io.WriteString(w, `{"error":{"type":"illegal_argument_exception","reason":"unable to find any unassigned shards to explain"},"status":400}`)
			return
		}
		if mode == "started" {
			io.WriteString(w, `{"index":".kibana","shard":0,"primary":true,"current_state":"started","can_remain_on_current_node":"yes","can_move_to_other_node":"no","move_explanation":"moving [.kibana][0] is not allowed"}`)
			return
		}
		io.WriteString(w, `{
			"index": "logs-a",
			"shard": 0,
			"primary": false,
			"current_state": "unassigned",
			"unassigned_info": {
				"reason": "ALLOCATION_FAILED",
				"at": "2026-12-17T07:20:11.123Z",
				"last_allocation_status": "no_attempt",
				"details": "failed shard on node [n1]",
				"allocate_attempts": 5,
				"failed_allocation_attempts": ["node [n1]: disk watermark [95%] exceeded"]
			},
			"can_allocate": "no",
			"allocate_explanation": "cannot allocate because allocation is not permitted to any of the nodes",
			"node_allocation_decisions": [
				{
					"node_id": "n1",
					"node_name": "node-a",
					"transport_address": "10.0.0.1:9300",
					"node_attributes": {"rack": "r1"},
					"node_decision": "no",
					"weight_ranking": 1,
					"deciders": [
						{"decider": "disk_threshold", "decision": "NO", "explanation": "the node is above the high watermark cluster setting [cluster.routing.allocation.disk.watermark.high=90%], using more disk space than the maximum allowed [90%]"}
					]
				},
				{
					"node_id": "n2",
					"node_name": "node-b",
					"node_decision": "yes",
					"deciders": [{"decider": "same_shard", "decision": "YES", "explanation": "the shard does not exist on the same node"}]
				},
				{
					"node_id": "n3",
					"node_name": "node-c",
					"node_decision": "throttled",
					"deciders": [{"decider": "throttled", "decision": "THROTTLE", "explanation": "recovery is throttled"}]
				}
			]
		}`)
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)

	exp, err := ExplainAllocation(context.Background(), c, ShardRef{Index: "logs-a", Shard: 0, Primary: false})
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(gotBody), &sent); err != nil {
		t.Fatalf("request body = %q: %v", gotBody, err)
	}
	if sent["index"] != "logs-a" || sent["shard"].(float64) != 0 || sent["primary"] != false {
		t.Errorf("request body = %v", sent)
	}
	if exp.Index != "logs-a" || exp.Shard != 0 || exp.Primary || exp.CurrentState != "unassigned" {
		t.Errorf("explanation header = %+v", exp)
	}
	if exp.CanAllocate != "no" || !strings.Contains(exp.AllocateExplanation, "not permitted") {
		t.Errorf("can_allocate = %+v", exp)
	}
	if exp.UnassignedInfo == nil || exp.UnassignedInfo.Reason != "ALLOCATION_FAILED" ||
		exp.UnassignedInfo.AllocateAttempts != 5 || !exp.UnassignedInfo.HasAllocateAttempts ||
		len(exp.UnassignedInfo.FailedAllocationAttempts) != 1 || exp.UnassignedInfo.Details == "" {
		t.Errorf("unassigned_info = %+v", exp.UnassignedInfo)
	}
	if len(exp.NodeDecisions) != 3 {
		t.Fatalf("node decisions = %+v", exp.NodeDecisions)
	}
	nd := exp.NodeDecisions[0]
	if nd.NodeName != "node-a" || nd.NodeDecision != "no" || !nd.HasWeight || nd.Weight != 1 ||
		nd.NodeAttributes["rack"] != "r1" || len(nd.Deciders) != 1 || nd.Deciders[0].Decider != "disk_threshold" ||
		nd.Deciders[0].Decision != "NO" || !strings.Contains(nd.Deciders[0].Explanation, "watermark") {
		t.Errorf("first node decision = %+v", nd)
	}
	yes, no, throttled, other := exp.NodeDecisionSummary()
	if yes != 1 || no != 1 || throttled != 1 || other != 0 {
		t.Errorf("summary = %d/%d/%d/%d", yes, no, throttled, other)
	}
	if !strings.Contains(exp.RawJSON, "\n  \"node_allocation_decisions\"") {
		t.Errorf("raw json not pretty printed: %q", exp.RawJSON[:80])
	}

	// Started shard: can_remain / can_move fields survive parsing.
	mode = "started"
	exp, err = ExplainAllocation(context.Background(), c, ShardRef{Index: ".kibana", Shard: 0, Primary: true})
	if err != nil {
		t.Fatalf("explain started: %v", err)
	}
	if exp.CurrentState != "started" || exp.CanRemainOnCurrentNode != "yes" || exp.CanMoveToOtherNode != "no" ||
		!strings.Contains(exp.MoveExplanation, "not allowed") {
		t.Errorf("started explanation = %+v", exp)
	}

	// Cluster rejection surfaces as a friendly API error.
	mode = "error"
	_, err = ExplainAllocation(context.Background(), c, ShardRef{Index: ".kibana", Shard: 0, Primary: true})
	if err == nil || !strings.Contains(err.Error(), "unable to find any unassigned shards") {
		t.Errorf("expected API error, got %v", err)
	}
}

func TestPresetsIncludeLowRiskDiagnostics(t *testing.T) {
	want := []string{
		"/_cat/allocation?v",
		"/_cat/count?v",
		"/_cat/thread_pool?v",
		"/_count",
		"/<索引名>/_count",
		"/_cluster/reroute?retry_failed=true",
		"/_cluster/allocation/explain",
		"/_cluster/settings?include_defaults=true&flat_settings=true&filter_path=*.cluster.routing.allocation.disk.watermark.*",
		"/_cluster/settings?include_defaults=true&flat_settings=true",
		"/_nodes/stats/fs",
	}
	got := map[string]RawPreset{}
	for _, p := range Presets() {
		got[p.Path] = p
	}
	for _, path := range want {
		p, ok := got[path]
		if !ok {
			t.Errorf("preset %q missing", path)
			continue
		}
		if p.Label == "" || p.Method == "" {
			t.Errorf("preset %q incomplete: %+v", path, p)
		}
	}
	if p := got["/_cluster/reroute?retry_failed=true"]; p.Method != "POST" || !strings.Contains(p.Body, "{") {
		t.Errorf("retry_failed preset = %+v", p)
	}
	if p := got["/_cat/allocation?v"]; p.Method != "GET" {
		t.Errorf("allocation preset = %+v", p)
	}
	if p := got["/_count"]; p.Method != "POST" || !strings.Contains(p.Body, "match_all") {
		t.Errorf("_count preset = %+v", p)
	}
	if p := got["/_cat/count?v"]; p.Method != "GET" {
		t.Errorf("cat count preset = %+v", p)
	}
	if p := got["/_cluster/settings?include_defaults=true&flat_settings=true&filter_path=*.cluster.routing.allocation.disk.watermark.*"]; p.Method != "GET" {
		t.Errorf("watermark preset = %+v", p)
	}
	for _, p := range Presets() {
		if strings.Contains(p.Path, "shutdown") || strings.Contains(p.Path, "_delete") {
			t.Errorf("preset list should not contain dangerous endpoints: %+v", p)
		}
	}
}
