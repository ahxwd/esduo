// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mygo-esduo/es"
	"mygo-esduo/storage"
)

func TestReadOnlyConsoleBlocksMutationPostButAllowsSearch(t *testing.T) {
	var hits atomic.Int64
	requests := make(chan string, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		requests <- r.Method + " " + r.URL.Path
		io.WriteString(w, `{"hits":{"total":{"value":0},"hits":[]}}`)
	}))
	defer srv.Close()

	st := newLockTestState(t)
	p := es.NewProfile()
	p.ID, p.Name, p.URLs = "ro", "只读集群", srv.URL
	p.ReadOnly = true
	p.AuthMode = es.AuthNone
	p.Normalize()
	st.Profiles.Set([]es.Profile{p})
	st.setConnState(p.ID, ConnState{Status: StatusConnected, Message: "已连接"})
	d := st.Runtime(p.ID).Console

	blocked := []string{
		"/logs-2026/_delete_by_query",
		"/_bulk",
		"/logs-2026/_close",
		"/logs-2026/_refresh",
		"/_cluster/settings",
		"/_reindex",
	}
	for _, path := range blocked {
		d.Method.Set("POST")
		d.Path.Set(path)
		d.Body.Set(`{"query":{"match_all":{}}}`)
		st.SendConsole(nil, p.ID)
		if got := d.Err.Peek(); !strings.Contains(got, "只读") {
			t.Errorf("POST %s error = %q, want read-only block", path, got)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("blocked read-only requests reached the cluster: %d hits", hits.Load())
	}

	// Read-only POST search must still reach the cluster with the same method/path.
	d.Method.Set("POST")
	d.Path.Set("/logs-2026/_search")
	d.Body.Set(`{"query":{"match_all":{}}}`)
	st.SendConsole(nil, p.ID)
	if got := d.Err.Peek(); got != "" {
		t.Fatalf("read-only POST search rejected: %q", got)
	}
	select {
	case got := <-requests:
		if got != "POST /logs-2026/_search" {
			t.Fatalf("search request = %q, want POST /logs-2026/_search", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("search request did not reach the cluster; hits=%d", hits.Load())
	}
	if hits.Load() != 1 {
		t.Fatalf("expected exactly one search request, got %d", hits.Load())
	}
}

func TestConsoleHistoryIsolatedByProfile(t *testing.T) {
	st := newLockTestState(t)
	entryA := []storage.RequestHistoryEntry{{Method: "POST", Path: "/logs-a/_search", Body: `{"query":{"match_all":{}}}`}}
	if err := st.Store.SaveRequestHistoryFor("pA", entryA); err != nil {
		t.Fatal(err)
	}
	// Loading another profile's console starts with its own empty history.
	if got := st.Runtime("pB").Console.History.Peek(); len(got) != 0 {
		t.Fatalf("cluster B inherited cluster A history: %+v", got)
	}
	if got := st.Runtime("pA").Console.History.Peek(); len(got) != 1 || got[0].ProfileID != "pA" {
		t.Fatalf("cluster A history = %+v", got)
	}
	// Saving cluster B's history must keep cluster A's entries intact.
	if err := st.Store.SaveRequestHistoryFor("pB", []storage.RequestHistoryEntry{{Method: "GET", Path: "/_cat/indices"}}); err != nil {
		t.Fatal(err)
	}
	loadedA, err := st.Store.LoadRequestHistoryFor("pA")
	if err != nil || len(loadedA) != 1 || loadedA[0].Path != "/logs-a/_search" {
		t.Fatalf("cluster A history after B save = %+v, %v", loadedA, err)
	}
	loadedB, err := st.Store.LoadRequestHistoryFor("pB")
	if err != nil || len(loadedB) != 1 || loadedB[0].Path != "/_cat/indices" || loadedB[0].ProfileID != "pB" {
		t.Fatalf("cluster B history = %+v, %v", loadedB, err)
	}
}
