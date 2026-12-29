// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mygo-esduo/es"
	"mygo-esduo/storage"
)

// ---------------------------------------------------------------------------
// Folder boundaries.
// ---------------------------------------------------------------------------

// TestCreateFolderBoundaryScale creates thousands of folders through the
// public API. Every name must be accepted exactly once, duplicates rejected,
// and the whole set must survive a persistence roundtrip. This is the
// "用户能建多少个文件夹" boundary probe: no cap, no panic, O(n) growth.
func TestCreateFolderBoundaryScale(t *testing.T) {
	st := newLockTestState(t)
	const n = 1000
	started := time.Now()
	for i := 0; i < n; i++ {
		if err := st.CreateFolder(nil, fmt.Sprintf("环境-%04d", i)); err != nil {
			t.Fatalf("create folder %d: %v", i, err)
		}
	}
	elapsed := time.Since(started)
	t.Logf("created %d folders in %s (%.1f/s)", n, elapsed, float64(n)/elapsed.Seconds())

	if got := len(st.FolderList()); got != n {
		t.Fatalf("FolderList = %d, want %d", got, n)
	}
	// Duplicates keep being rejected at scale.
	if err := st.CreateFolder(nil, "环境-0001"); err == nil {
		t.Fatal("duplicate folder accepted at scale")
	}
	// Persistence roundtrip keeps every folder.
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(loaded.Preferences.ConnectionFolders); got != n {
		t.Fatalf("persisted folders = %d, want %d", got, n)
	}
}

// TestFolderListHugeScale preloads one hundred thousand folder names into
// preferences and proves FolderList still returns them correctly and fast —
// the sidebar data path must not collapse under pathological input.
func TestFolderListHugeScale(t *testing.T) {
	st := newLockTestState(t)
	const n = 100000
	folders := make([]string, n)
	for i := range folders {
		folders[i] = fmt.Sprintf("目录-%06d", i)
	}
	prefs := st.Prefs.Peek()
	prefs.ConnectionFolders = folders
	st.Prefs.Set(prefs)

	started := time.Now()
	got := st.FolderList()
	elapsed := time.Since(started)
	t.Logf("FolderList over %d names took %s", n, elapsed)

	if len(got) != n {
		t.Fatalf("FolderList = %d, want %d", len(got), n)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("FolderList too slow at %d entries: %s", n, elapsed)
	}
}

// ---------------------------------------------------------------------------
// Connection-count boundaries.
// ---------------------------------------------------------------------------

// TestBulkUpsertProfilesScale upserts two thousand connections through the
// public API. Each call persists connections.json once (that is the app's
// write-through model), so this also quantifies the cost of a hypothetical
// bulk import: work grows quadratically in total bytes written. No cap, no
// panic, no data loss is the contract under test.
func TestBulkUpsertProfilesScale(t *testing.T) {
	st := newLockTestState(t)
	const n = 1000
	started := time.Now()
	for i := 0; i < n; i++ {
		p := mockProfile(fmt.Sprintf("连接-%04d", i), fmt.Sprintf("http://10.0.%d.%d:9200", i/256, i%256))
		if !st.UpsertProfile(nil, p) {
			t.Fatalf("upsert profile %d rejected", i)
		}
	}
	elapsed := time.Since(started)
	t.Logf("upserted %d profiles in %s (%.1f/s)", n, elapsed, float64(n)/elapsed.Seconds())

	if got := len(st.Profiles.Peek()); got != n {
		t.Fatalf("profiles = %d, want %d", got, n)
	}
	ids := map[string]bool{}
	for _, p := range st.Profiles.Peek() {
		if ids[p.ID] {
			t.Fatalf("duplicate profile ID %q", p.ID)
		}
		ids[p.ID] = true
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(loaded.Profiles); got != n {
		t.Fatalf("persisted profiles = %d, want %d", got, n)
	}
}

// TestHugeConnectionsFileLoad writes a connections.json with two hundred
// thousand connections (the storage-layer proxy for "导入几百万个连接": memory
// and time scale linearly, this keeps the CI cost bounded) and proves the
// store loads it without error and state.New boots on top of it.
func TestHugeConnectionsFileLoad(t *testing.T) {
	dir := t.TempDir()
	const n = 200000
	type connFile struct {
		Version     int          `json:"version"`
		UpdatedAt   string       `json:"updated_at"`
		Connections []es.Profile `json:"connections"`
	}
	cf := connFile{Version: 1, UpdatedAt: "test", Connections: make([]es.Profile, n)}
	for i := range cf.Connections {
		cf.Connections[i] = mockProfile(fmt.Sprintf("连接-%06d", i), fmt.Sprintf("http://10.%d.%d.%d:9200", i>>16&255, i>>8&255, i&255))
	}
	raw, err := json.Marshal(cf)
	if err != nil {
		t.Fatal(err)
	}
	if werr := os.WriteFile(filepath.Join(dir, "connections.json"), raw, 0o600); werr != nil {
		t.Fatal(werr)
	}
	t.Logf("connections.json: %d profiles, %.1f MB", n, float64(len(raw))/(1<<20))

	started := time.Now()
	store, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	elapsed := time.Since(started)
	if err != nil {
		t.Fatalf("load huge connections file: %v", err)
	}
	t.Logf("loaded %d profiles in %s", len(loaded.Profiles), elapsed)
	if got := len(loaded.Profiles); got != n {
		t.Fatalf("loaded profiles = %d, want %d", got, n)
	}

	// Booting the full app state on top of the huge config must not panic.
	st := New(store)
	if got := len(st.Profiles.Peek()); got != n {
		t.Fatalf("state profiles = %d, want %d", got, n)
	}
}

// TestBulkUpsertProfilesBatch proves the one-pass import primitive: fifty
// thousand connections (with invalid junk and intra-batch duplicates mixed
// in) import in a single persistence write at thousands of records per
// second — the O(N) answer to "一次性导入几百万个连接" where the per-call
// write-through path manages only ~17/s.
func TestBulkUpsertProfilesBatch(t *testing.T) {
	st := newLockTestState(t)
	const n = 50000
	batch := make([]es.Profile, 0, n+3)
	for i := 0; i < n; i++ {
		batch = append(batch, mockProfile(fmt.Sprintf("批量-%06d", i), fmt.Sprintf("http://10.%d.%d.%d:9200", i>>16&255, i>>8&255, i&255)))
	}
	// Junk the importer must skip, not crash on.
	batch = append(batch, mockProfile("   ", "http://[::1"), mockProfile("无地址", "  "))
	// Intra-batch duplicate: the last one wins.
	dup := mockProfile("批量-000000", "http://127.0.0.1:9200")
	batch = append(batch, dup)

	started := time.Now()
	stored, skipped := st.BulkUpsertProfiles(nil, batch)
	elapsed := time.Since(started)
	t.Logf("bulk-imported %d profiles in %s (%.0f/s)", stored, elapsed, float64(stored)/elapsed.Seconds())

	if stored != n+1 || skipped != 2 {
		t.Fatalf("stored=%d skipped=%d, want %d/%d", stored, skipped, n+1, 2)
	}
	if elapsed > 30*time.Second {
		t.Fatalf("bulk import too slow: %s", elapsed)
	}
	profiles := st.Profiles.Peek()
	if got := len(profiles); got != n+1 {
		t.Fatalf("profiles = %d, want %d", got, n+1)
	}
	// The intra-batch duplicate resolved to the last entry.
	for _, p := range profiles {
		if p.ID == dup.ID {
			if p.URLs != "http://127.0.0.1:9200" {
				t.Fatalf("intra-batch duplicate kept the wrong entry: %s", p.URLs)
			}
			break
		}
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := len(loaded.Profiles); got != n+1 {
		t.Fatalf("persisted profiles = %d, want %d", got, n+1)
	}
}

// ---------------------------------------------------------------------------
// Behavioural boundaries around single records.
// ---------------------------------------------------------------------------

// TestUpsertDuplicateIDUpdatesNotDuplicates proves re-saving a connection
// with the same ID updates it in place — a bulk import replaying entries can
// never inflate the list into duplicates.
func TestUpsertDuplicateIDUpdatesNotDuplicates(t *testing.T) {
	st := newLockTestState(t)
	p := mockProfile("原始名", "http://127.0.0.1:9200")
	if !st.UpsertProfile(nil, p) {
		t.Fatal("first upsert rejected")
	}
	p.Name = "改名后"
	p.URLs = "http://127.0.0.1:9201"
	if !st.UpsertProfile(nil, p) {
		t.Fatal("second upsert rejected")
	}
	profiles := st.Profiles.Peek()
	if len(profiles) != 1 {
		t.Fatalf("profiles = %d, want 1 (ID must dedupe)", len(profiles))
	}
	if profiles[0].Name != "改名后" || profiles[0].URLs != "http://127.0.0.1:9201" {
		t.Fatalf("profile not updated in place: %+v", profiles[0])
	}
}

// TestProfileValidationBoundaries checks the guard rails that stop junk from
// ever reaching the store: broken URLs and empty address lists are rejected,
// while an empty NAME is auto-filled with the first address's host by design
// (Normalize), so it must never store a blank name.
func TestProfileValidationBoundaries(t *testing.T) {
	st := newLockTestState(t)
	broken := []struct {
		name string
		p    es.Profile
	}{
		{"empty urls", mockProfile("无地址", "  ")},
		{"broken url", mockProfile("坏地址", "http://[::1")},
	}
	for _, tc := range broken {
		if st.UpsertProfile(nil, tc.p) {
			t.Errorf("%s: invalid profile accepted", tc.name)
		}
	}
	if got := len(st.Profiles.Peek()); got != 0 {
		t.Fatalf("invalid profiles leaked into the list: %d", got)
	}
	// Empty name falls back to the address host, never blank.
	unnamed := mockProfile("   ", "http://10.1.2.3:9200")
	if !st.UpsertProfile(nil, unnamed) {
		t.Fatal("empty-name profile with valid address should be auto-named, not rejected")
	}
	stored := st.Profiles.Peek()[0]
	if strings.TrimSpace(stored.Name) == "" {
		t.Fatalf("stored a blank connection name: %+v", stored)
	}
	if !strings.Contains(stored.Name, "10.1.2.3") {
		t.Fatalf("auto-derived name %q does not reference the address host", stored.Name)
	}
	// A 500-rune connection name is unusual but legal and must roundtrip.
	long := mockProfile(strings.Repeat("长", 500), "http://127.0.0.1:9200")
	if !st.UpsertProfile(nil, long) {
		t.Fatal("long but valid connection name rejected")
	}
}
