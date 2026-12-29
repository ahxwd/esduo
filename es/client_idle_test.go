// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// TestClientCloseReleasesIdleConnection verifies a finished operation tears
// down its keep-alive connection instead of leaving an idle socket around
// that the transport or TCP keepalive would keep probing while the app idles.
func TestClientCloseReleasesIdleConnection(t *testing.T) {
	closed := make(chan struct{})
	var once sync.Once
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"cluster_name":"test","status":"green"}`)
	}))
	srv.Config.ConnState = func(_ net.Conn, st http.ConnState) {
		if st == http.StateClosed {
			once.Do(func() { close(closed) })
		}
	}
	srv.Start()
	defer srv.Close()

	p := NewProfile()
	p.ID, p.Name, p.URLs = "idle", "idle", srv.URL
	p.AuthMode = AuthNone
	p.Normalize()
	client, err := NewClient(p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FetchHealth(context.Background(), client); err != nil {
		t.Fatalf("fetch health: %v", err)
	}
	client.Close()

	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("idle HTTP connection stayed open after the operation finished")
	}
}
