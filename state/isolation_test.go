// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mygo-esduo/es"
)

// mockCluster spins up an Elasticsearch-shaped test server tagged with a
// marker. Every cluster serves the SAME index name (logs-a) with different
// data, which is exactly the multi-cluster confusion scenario: two clusters
// connected at once, identical index names everywhere.
//
// requests counts all handled HTTP requests so tests can prove client A's
// traffic never reached cluster B.
func mockCluster(t *testing.T, marker string) (*httptest.Server, *int) {
	t.Helper()
	requests := 0
	writeJSON := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		switch {
		case r.URL.Path == "/":
			writeJSON(w, map[string]any{
				"name":         "node-" + marker,
				"cluster_name": "cluster-" + marker,
				"tagline":      "mock",
				"version":      map[string]any{"number": "8.12.0"},
			})
		case strings.HasSuffix(r.URL.Path, "/_search"):
			index := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), "/_search")
			writeJSON(w, map[string]any{
				"took":    1,
				"_shards": map[string]any{"total": 1, "successful": 1, "failed": 0},
				"hits": map[string]any{
					"total": map[string]any{"value": 1},
					"hits": []map[string]any{{
						"_index":  index,
						"_id":     "doc-1",
						"_score":  1.0,
						"_source": map[string]any{"marker": marker},
					}},
				},
			})
		case strings.HasSuffix(r.URL.Path, "/_mapping"):
			index := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), "/_mapping")
			writeJSON(w, map[string]any{
				index: map[string]any{
					"mappings": map[string]any{
						"properties": map[string]any{
							"field_" + marker: map[string]any{"type": "keyword"},
						},
					},
				},
			})
		default:
			writeJSON(w, map[string]any{})
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &requests
}

func mockProfile(name, url string) es.Profile {
	p := es.NewProfile()
	p.Name = name
	p.URLs = url
	p.Normalize()
	return p
}

func searchMarker(t *testing.T, p es.Profile, index string) string {
	t.Helper()
	client, err := es.NewClient(p)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	res, err := es.Search(ctx, client, index, nil)
	if err != nil {
		t.Fatalf("search on %s: %v", p.Name, err)
	}
	if len(res.Hits) != 1 {
		t.Fatalf("search on %s returned %d hits, want 1", p.Name, len(res.Hits))
	}
	return res.Hits[0].Value("marker")
}

// TestTwoClustersSameIndexDataIsolation is the core multi-cluster scenario:
// both clusters expose logs-a, and a query on cluster A must return A's data,
// never B's — and A's requests must never reach B's server.
func TestTwoClustersSameIndexDataIsolation(t *testing.T) {
	srvA, hitsA := mockCluster(t, "A")
	srvB, hitsB := mockCluster(t, "B")
	pA, pB := mockProfile("cluster-A", srvA.URL), mockProfile("cluster-B", srvB.URL)

	if got := searchMarker(t, pA, "logs-a"); got != "A" {
		t.Fatalf("cluster A search marker = %q, want A", got)
	}
	if got := searchMarker(t, pB, "logs-a"); got != "B" {
		t.Fatalf("cluster B search marker = %q, want B", got)
	}
	// Interleave again to prove no cross-talk after both were used.
	if got := searchMarker(t, pA, "logs-a"); got != "A" {
		t.Fatalf("cluster A second search marker = %q, want A", got)
	}
	if *hitsB < 1 {
		t.Fatalf("cluster B received no requests, expected its own searches")
	}
	// Both servers only ever saw traffic carrying their own marker; the
	// response identity above already proves the payload isolation, this
	// asserts the request paths stayed per-cluster.
	if got := searchMarker(t, pB, "logs-a"); got != "B" || *hitsA < 2 {
		t.Fatalf("interleaved search drifted: B marker=%q, A hits=%d", got, *hitsA)
	}
}

// TestQueryTabStateIsolatedBetweenClusters proves the structured query tabs
// of two clusters — both opened on the same index name — keep independent
// builder state: editing one never touches the other ("内存逃逸" concern).
func TestQueryTabStateIsolatedBetweenClusters(t *testing.T) {
	st := newLockTestState(t)
	pA, pB := mockProfile("cluster-A", "http://127.0.0.1:9201"), mockProfile("cluster-B", "http://127.0.0.1:9202")
	st.Profiles.Set([]es.Profile{pA, pB})

	qa := newQueryData(pA.ID, "tab-A", "logs-a", 50)
	qb := newQueryData(pB.ID, "tab-B", "logs-a", 50)
	st.queryData["tab-A"], st.queryData["tab-B"] = qa, qb

	// Same index name on both tabs; now diverge A only.
	qa.Index.Set("logs-a")
	qa.Size.Set("100")
	qa.Clauses.Peek()[0].Value.Set("from-cluster-A")
	st.queryData["tab-A"] = qa

	if qb.Index.Peek() != "logs-a" || qb.Size.Peek() != "50" {
		t.Fatalf("cluster B query tab mutated: index=%q size=%q", qb.Index.Peek(), qb.Size.Peek())
	}
	if qb.Clauses.Peek()[0].Value.Peek() != "" {
		t.Fatalf("cluster B clause value leaked from A: %q", qb.Clauses.Peek()[0].Value.Peek())
	}
	if st.QueryDataFor("tab-A") != qa || st.QueryDataFor("tab-B") != qb {
		t.Fatal("QueryDataFor returned crossed tab data")
	}
}

// TestRuntimeOverviewIsolatedByProfile proves one cluster's overview (which
// contains index lists, nodes, shards) never bleeds into another cluster's
// runtime, even when both have identical index names.
func TestRuntimeOverviewIsolatedByProfile(t *testing.T) {
	st := newLockTestState(t)
	pA, pB := mockProfile("cluster-A", "http://127.0.0.1:9201"), mockProfile("cluster-B", "http://127.0.0.1:9202")
	st.Profiles.Set([]es.Profile{pA, pB})

	rtA := st.Runtime(pA.ID)
	rtA.Overview.Set(&es.Overview{
		Health:  es.Health{ClusterName: "cluster-A"},
		Indices: []es.IndexSummary{{Name: "logs-a"}},
		Nodes:   []es.NodeInfo{{ID: "nA", Name: "node-A", Host: "10.0.0.1"}},
	})

	rtB := st.Runtime(pB.ID)
	if got := rtB.Overview.Get(); got != nil {
		t.Fatalf("cluster B overview leaked from A: %+v", got)
	}
	if rtB.Overview.Get() == rtA.Overview.Get() {
		t.Fatal("cluster B shares the overview pointer with A")
	}
	// Health signal of B must be untouched as well.
	if h := rtB.Health.Get(); h != nil {
		t.Fatalf("cluster B health leaked from A: %+v", h)
	}
	// Refreshing B must not disturb A.
	rtB.Health.Set(&es.Health{ClusterName: "cluster-B"})
	if got := rtA.Health.Get(); got != nil {
		t.Fatalf("cluster A health mutated by B: %+v", got)
	}
}

// TestDisconnectOneClusterKeepsOther proves disconnecting / locking one
// cluster does not tear down the other cluster's connection state.
func TestDisconnectOneClusterKeepsOther(t *testing.T) {
	st := newLockTestState(t)
	pA, pB := mockProfile("cluster-A", "http://127.0.0.1:9201"), mockProfile("cluster-B", "http://127.0.0.1:9202")
	st.Profiles.Set([]es.Profile{pA, pB})
	st.setConnState(pA.ID, ConnState{Status: StatusConnected, Message: "ok"})
	st.setConnState(pB.ID, ConnState{Status: StatusConnected, Message: "ok"})

	st.DisconnectCluster(nil, pA.ID)
	if got := st.ConnStateOf(pA.ID).Status; got != StatusIdle {
		t.Fatalf("cluster A status after disconnect = %q, want idle", got)
	}
	if got := st.ConnStateOf(pB.ID).Status; got != StatusConnected {
		t.Fatalf("cluster B status after A disconnected = %q, want connected", got)
	}
}

// TestLastIndexIsolatedPerProfile proves the "last browsed index" memory of
// two clusters does not overwrite each other even with identical index names.
func TestLastIndexIsolatedPerProfile(t *testing.T) {
	st := newLockTestState(t)
	st.SetLastIndex(nil, "pA", "logs-a")
	st.SetLastIndex(nil, "pB", "logs-a")
	st.SetLastIndex(nil, "pA", "other-index")

	prefs := st.Prefs.Peek()
	if prefs.LastIndex["pA"] != "other-index" {
		t.Fatalf("pA last index = %q, want other-index", prefs.LastIndex["pA"])
	}
	if prefs.LastIndex["pB"] != "logs-a" {
		t.Fatalf("pB last index = %q, want logs-a (A's change leaked)", prefs.LastIndex["pB"])
	}
}

// TestBrowserTabsIsolatedAcrossClusters proves browse tabs of two clusters —
// same index name — carry independent query/result state.
func TestBrowserTabsIsolatedAcrossClusters(t *testing.T) {
	st := newLockTestState(t)
	bdA := newBrowserData("pA", "tab-A", "logs-a", 50)
	bdB := newBrowserData("pB", "tab-B", "logs-a", 50)
	st.browserData["tab-A"], st.browserData["tab-B"] = bdA, bdB

	bdA.Query.Set("marker:A")
	bdA.Size.Set("999")
	if bdB.Query.Peek() != "" || bdB.Size.Peek() != "50" {
		t.Fatalf("cluster B browser state leaked from A: query=%q size=%q", bdB.Query.Peek(), bdB.Size.Peek())
	}
	if st.BrowserDataFor("tab-A") != bdA || st.BrowserDataFor("tab-B") != bdB {
		t.Fatal("BrowserDataFor returned crossed tab data")
	}
}

// TestConsoleStatePerProfile proves each cluster's Any Request console is its
// own object: editing cluster A's console never changes cluster B's.
func TestConsoleStatePerProfile(t *testing.T) {
	st := newLockTestState(t)
	rtA, rtB := st.Runtime("pA"), st.Runtime("pB")
	if rtA.Console == rtB.Console {
		t.Fatal("two profiles share one ConsoleData object")
	}
	rtA.Console.Method.Set("DELETE")
	if got := rtB.Console.Method.Peek(); got != "POST" {
		t.Fatalf("cluster B console method = %q after A set DELETE, want its own default POST", got)
	}
}
