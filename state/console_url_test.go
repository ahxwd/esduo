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

func TestConsolePrefillsClusterAddressAndAcceptsFullURL(t *testing.T) {
	var hits atomic.Int64
	paths := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		paths <- r.URL.RequestURI()
		io.WriteString(w, `{"cluster_name":"demo"}`)
	}))
	defer srv.Close()

	st := newLockTestState(t)
	p := es.NewProfile()
	p.ID, p.Name, p.URLs = "p1", "本地集群", srv.URL
	p.AuthMode = es.AuthNone
	p.Normalize()
	st.Profiles.Set([]es.Profile{p})
	st.setConnState(p.ID, ConnState{Status: StatusConnected, Message: "已连接"})
	d := st.Runtime(p.ID).Console

	wantInitial := srv.URL + "/_search"
	if got := d.Path.Peek(); got != wantInitial {
		t.Fatalf("initial console address = %q, want %q", got, wantInitial)
	}

	// Presets and history rewrite relative paths against the cluster address.
	d.ApplyPreset(es.Presets()[1]) // GET /_cluster/health
	if got, want := d.Path.Peek(), srv.URL+"/_cluster/health"; got != want {
		t.Fatalf("preset address = %q, want %q", got, want)
	}
	d.ApplyHistory(storage.RequestHistoryEntry{Method: "GET", Path: "/_cat/indices?v"})
	if got, want := d.Path.Peek(), srv.URL+"/_cat/indices?v"; got != want {
		t.Fatalf("history address = %q, want %q", got, want)
	}

	// Sending the prefilled full URL hits the configured node with the path.
	d.Method.Set("GET")
	d.Path.Set(srv.URL + "/_cluster/health?pretty=true")
	st.SendConsole(nil, p.ID)
	select {
	case got := <-paths:
		if got != "/_cluster/health?pretty=true" {
			t.Fatalf("request path = %q, want /_cluster/health?pretty=true", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("request with full URL did not reach cluster")
	}
	if d.Err.Peek() != "" {
		t.Fatalf("unexpected error: %q", d.Err.Peek())
	}

	// A different host is rejected before any network call so credentials
	// never leave the configured cluster.
	before := hits.Load()
	d.Result.Set(nil)
	d.Path.Set("http://other.example:9200/_search")
	st.SendConsole(nil, p.ID)
	if got := d.Err.Peek(); !strings.Contains(got, "当前连接") {
		t.Fatalf("foreign address error = %q, want current-cluster hint", got)
	}
	if hits.Load() != before {
		t.Fatal("foreign address request reached the configured cluster")
	}
}

func TestConsoleSyncBaseURLKeepsAddressCurrent(t *testing.T) {
	d := newConsoleData("p1", "http://127.0.0.1:9200", nil)
	if got := d.Path.Peek(); got != "http://127.0.0.1:9200/_search" {
		t.Fatalf("initial = %q", got)
	}
	d.Path.Set("http://127.0.0.1:9200/logs/_search")
	d.SyncBaseURL("http://127.0.0.1:9201")
	if got := d.Path.Peek(); got != "http://127.0.0.1:9201/logs/_search" {
		t.Fatalf("after base change = %q", got)
	}
	// Relative input gets prefixed with the new base.
	d.Path.Set("/_cat/indices")
	d.SyncBaseURL("http://127.0.0.1:9202")
	if got := d.Path.Peek(); got != "http://127.0.0.1:9202/_cat/indices" {
		t.Fatalf("relative after base change = %q", got)
	}
	// A user-edited address on another host is preserved.
	d.Path.Set("http://custom.example:9200/_search")
	d.SyncBaseURL("http://127.0.0.1:9203")
	if got := d.Path.Peek(); got != "http://custom.example:9200/_search" {
		t.Fatalf("custom address overwritten: %q", got)
	}
}

func TestConsoleReadOnlyGuardAcceptsFullURLMutationPath(t *testing.T) {
	st := newLockTestState(t)
	p := es.NewProfile()
	p.ID, p.Name, p.URLs = "ro", "只读集群", "http://127.0.0.1:9200"
	p.ReadOnly = true
	p.AuthMode = es.AuthNone
	p.Normalize()
	st.Profiles.Set([]es.Profile{p})
	st.setConnState(p.ID, ConnState{Status: StatusConnected, Message: "已连接"})
	d := st.Runtime(p.ID).Console
	d.Method.Set("POST")
	d.Path.Set("http://127.0.0.1:9200/logs-2026/_delete_by_query")
	d.Body.Set(`{"query":{"match_all":{}}}`)
	st.SendConsole(nil, p.ID)
	if got := d.Err.Peek(); !strings.Contains(got, "只读") {
		t.Fatalf("read-only full URL mutation error = %q, want read-only block", got)
	}
}
