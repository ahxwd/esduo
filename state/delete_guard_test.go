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
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"mygo-esduo/es"
)

// deleteGuardServer records DELETE requests with path and auth header.
type deleteGuardServer struct {
	srv     *httptest.Server
	deletes chan string
	hits    atomic.Int64
}

func newDeleteGuardServer(t *testing.T) *deleteGuardServer {
	t.Helper()
	ds := &deleteGuardServer{deletes: make(chan string, 128)}
	ds.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ds.hits.Add(1)
		if r.Method == http.MethodDelete {
			ds.deletes <- r.URL.Path + "|" + r.Header.Get("Authorization")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/_cat/indices":
			io.WriteString(w, `[]`)
		default:
			io.WriteString(w, `{"acknowledged":true}`)
		}
	}))
	t.Cleanup(ds.srv.Close)
	return ds
}

func connectedDeleteProfile(id, name, url string, readOnly bool, authMode string) es.Profile {
	p := es.NewProfile()
	p.ID, p.Name, p.URLs, p.ReadOnly, p.AuthMode = id, name, url, readOnly, authMode
	if authMode == es.AuthBasic {
		p.Username, p.Password = "elastic", "pass-"+id
	}
	if authMode == es.AuthAPIKey {
		p.APIKey = "key-" + id
	}
	p.Normalize()
	return p
}

// TestDeleteIndexReadOnlyBlockedBeforeRequest is a white-box state-layer
// security test: read-only profiles reject deletion before any HTTP call.
func TestDeleteIndexReadOnlyBlockedBeforeRequest(t *testing.T) {
	srv := newDeleteGuardServer(t)
	st := newLockTestState(t)
	p := connectedDeleteProfile("ro", "只读", srv.srv.URL, true, es.AuthNone)
	st.Profiles.Set([]es.Profile{p})
	st.setConnState(p.ID, ConnState{Status: StatusConnected, Message: "已连接"})

	st.DeleteIndex(nil, p.ID, "logs-2026")
	time.Sleep(80 * time.Millisecond)
	if got := srv.hits.Load(); got != 0 {
		t.Fatalf("read-only delete reached cluster: %d requests", got)
	}
}

// TestDeleteIndexClustersIsolatedUnderConcurrency deletes the same index name
// on two writable clusters concurrently: each server must see only its own
// credentials and requests, never the other cluster's traffic.
func TestDeleteIndexClustersIsolatedUnderConcurrency(t *testing.T) {
	dsA, dsB := newDeleteGuardServer(t), newDeleteGuardServer(t)
	st := newLockTestState(t)
	pA := connectedDeleteProfile("A", "集群A", dsA.srv.URL, false, es.AuthBasic)
	pB := connectedDeleteProfile("B", "集群B", dsB.srv.URL, false, es.AuthBasic)
	pB.Username = "elastic"
	pB.Password = "pass-B"
	st.Profiles.Set([]es.Profile{pA, pB})
	st.setConnState(pA.ID, ConnState{Status: StatusConnected, Message: "已连接"})
	st.setConnState(pB.ID, ConnState{Status: StatusConnected, Message: "已连接"})

	const loops = 12
	var wg sync.WaitGroup
	for i := 0; i < loops; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); st.DeleteIndex(nil, pA.ID, "logs-2026") }()
		go func() { defer wg.Done(); st.DeleteIndex(nil, pB.ID, "logs-2026") }()
	}
	wg.Wait()

	check := func(name string, ds *deleteGuardServer, wantAuth string) {
		t.Helper()
		deadline := time.After(3 * time.Second)
		for got := 0; got < loops; got++ {
			select {
			case req := <-ds.deletes:
				if req != "/logs-2026|"+wantAuth {
					t.Errorf("%s DELETE request = %q, want auth %q", name, req, wantAuth)
				}
			case <-deadline:
				t.Fatalf("%s got %d/%d DELETE requests", name, got, loops)
			}
		}
		select {
		case extra := <-ds.deletes:
			t.Errorf("%s got extra DELETE %q", name, extra)
		case <-time.After(60 * time.Millisecond):
		}
	}
	check("A", dsA, "Basic "+basicAuthTokenForDelete("elastic", "pass-A"))
	check("B", dsB, "Basic "+basicAuthTokenForDelete("elastic", "pass-B"))
}

func basicAuthTokenForDelete(user, pass string) string {
	req, _ := http.NewRequest("GET", "http://example", nil)
	req.SetBasicAuth(user, pass)
	token := req.Header.Get("Authorization")
	return token[len("Basic "):]
}
