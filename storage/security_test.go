// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package storage

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mygo-esduo/es"
)

func TestStoreTightensDirectoryAndFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file modes only")
	}
	dir := filepath.Join(t.TempDir(), "esduo-home")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(dir); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("config dir mode = %v, %v; want 0700", info.Mode().Perm(), err)
	}
	p := es.Profile{
		ID: "p1", Name: "prod", URLs: "https://localhost:9200",
		AuthMode: es.AuthBasic, Username: "elastic", Password: "pw",
		APIKey: "should-not-matter",
	}
	if err := s.SaveProfiles([]es.Profile{p}); err != nil {
		t.Fatal(err)
	}
	if err := s.SavePreferences(Preferences{Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveRequestHistoryFor(p.ID, []RequestHistoryEntry{{ProfileID: p.ID, Method: "GET", Path: "/_cat/indices"}}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{connectionsName, credentialsName, prefsName, historyName} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("stat %s: %v", name, err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s permissions too open: %v", name, info.Mode().Perm())
		}
	}
	raw, _ := os.ReadFile(filepath.Join(dir, credentialsName))
	if !strings.Contains(string(raw), `"pw"`) {
		t.Fatalf("credentials file missing stored password: %s", raw)
	}
}

func TestRequestHistoryPerProfileIsolation(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entryA := RequestHistoryEntry{Method: "POST", Path: "/logs-a/_search", Body: `{"query":{"match_all":{}}}`}
	if err := s.SaveRequestHistoryFor("pA", []RequestHistoryEntry{entryA}); err != nil {
		t.Fatal(err)
	}
	entriesB := []RequestHistoryEntry{
		{Method: "GET", Path: "/_cat/indices"},
		{Method: "POST", Path: "/logs-b/_search"},
	}
	if err := s.SaveRequestHistoryFor("pB", entriesB); err != nil {
		t.Fatal(err)
	}
	gotA, err := s.LoadRequestHistoryFor("pA")
	if err != nil || len(gotA) != 1 || gotA[0].Path != "/logs-a/_search" || gotA[0].ProfileID != "pA" {
		t.Fatalf("pA history = %+v, %v", gotA, err)
	}
	gotB, err := s.LoadRequestHistoryFor("pB")
	if err != nil || len(gotB) != 2 || gotB[0].ProfileID != "pB" || gotB[1].Path != "/logs-b/_search" {
		t.Fatalf("pB history = %+v, %v", gotB, err)
	}
	if gotC, err := s.LoadRequestHistoryFor("pC"); err != nil || len(gotC) != 0 {
		t.Fatalf("pC history leaked: %+v, %v", gotC, err)
	}
	// One profile is capped at MaxRequestHistory without evicting the other.
	many := make([]RequestHistoryEntry, MaxRequestHistory+5)
	for i := range many {
		many[i] = RequestHistoryEntry{Method: "GET", Path: "/_cat/shards"}
	}
	if err := s.SaveRequestHistoryFor("pB", many); err != nil {
		t.Fatal(err)
	}
	gotA, _ = s.LoadRequestHistoryFor("pA")
	if len(gotA) != 1 {
		t.Fatalf("pA history evicted by pB: %+v", gotA)
	}
	gotB, _ = s.LoadRequestHistoryFor("pB")
	if len(gotB) != MaxRequestHistory {
		t.Fatalf("pB history length = %d, want %d", len(gotB), MaxRequestHistory)
	}
	// Legacy entries without profile_id never leak into any profile.
	all, _ := s.LoadRequestHistory()
	all = append(all, RequestHistoryEntry{Method: "GET", Path: "/legacy"})
	if err := s.SaveRequestHistory(all); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"pA", "pB", "pC"} {
		got, _ := s.LoadRequestHistoryFor(id)
		for _, e := range got {
			if e.Path == "/legacy" {
				t.Fatalf("legacy entry leaked into %s", id)
			}
		}
	}
}
