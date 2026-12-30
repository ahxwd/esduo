// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// TestDeleteIndexRejectsInvalidNamesBeforeRequest protects against empty or
// wildcard deletes being turned into DELETE "/" or DELETE "/*".
func TestDeleteIndexRejectsInvalidNamesBeforeRequest(t *testing.T) {
	var hits atomic.Int64
	paths := make(chan string, 4)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		paths <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"acknowledged":true}`))
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, err := NewClient(p)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	for _, name := range []string{"", "  ", "*", "logs,*", "../logs", "UPPER", "logs/a", "..", "."} {
		if err := DeleteIndex(context.Background(), c, name); err == nil {
			t.Errorf("DeleteIndex(%q) should be rejected", name)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("invalid delete names reached cluster: %d requests", hits.Load())
	}

	if err := DeleteIndex(context.Background(), c, "logs-2026"); err != nil {
		t.Fatalf("valid DeleteIndex failed: %v", err)
	}
	// Legacy ES 5 / 6 index names may contain a colon; deletion must still work.
	if err := DeleteIndex(context.Background(), c, "logs:2026"); err != nil {
		t.Fatalf("legacy colon DeleteIndex failed: %v", err)
	}
	if hits.Load() != 2 {
		t.Fatalf("valid DeleteIndex requests = %d, want 2", hits.Load())
	}
	for _, want := range []string{"/logs-2026", "/logs:2026"} {
		if got := <-paths; got != want {
			t.Errorf("delete path = %q, want %q", got, want)
		}
	}
}
