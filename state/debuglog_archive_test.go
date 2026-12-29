// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mygo-esduo/storage"
)

func newArchiveTestState(t *testing.T) *AppState {
	t.Helper()
	store, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	st := New(store)
	t.Cleanup(func() {
		if st.Debug != nil {
			st.Debug.Close()
		}
	})
	return st
}

func TestDebugLogArchivesAndPrunes(t *testing.T) {
	st := newArchiveTestState(t)
	st.SetDebugEnabled(true)
	st.Debugf("test", "before archive line")

	now := time.Now()
	archived, removed, count, totalBytes, err := st.Debug.Maintain(now)
	if err != nil {
		t.Fatalf("maintain: %v", err)
	}
	if archived != 1 || removed != 0 || count != 1 || totalBytes <= 0 {
		t.Fatalf("maintain = archived %d, removed %d, count %d, bytes %d", archived, removed, count, totalBytes)
	}
	archives, err := filepath.Glob(filepath.Join(st.Store.Dir, "debug-*.log.gz"))
	if err != nil || len(archives) != 1 {
		t.Fatalf("archives = %v, err = %v", archives, err)
	}
	info, err := os.Stat(archives[0])
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("archive mode = %o, want 600", info.Mode().Perm())
	}
	f, err := os.Open(archives[0])
	if err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		t.Fatal(err)
	}
	body, err := io.ReadAll(gz)
	gz.Close()
	f.Close()
	if err != nil {
		t.Fatalf("read archive: %v", err)
	}
	if !strings.Contains(string(body), "before archive line") {
		t.Errorf("archive missing log content: %q", string(body))
	}

	// The active log is reopened for new entries after rotation.
	st.Debugf("test", "after archive line")
	active, err := os.ReadFile(st.Debug.Path())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(active), "before archive line") || !strings.Contains(string(active), "after archive line") {
		t.Errorf("active log after rotation = %q", string(active))
	}

	// Archived logs older than the retention window are deleted when the
	// retention setting is applied.
	oldArchive := filepath.Join(st.Store.Dir, "debug-old.log.gz")
	if err := os.WriteFile(oldArchive, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldTime := now.Add(-10 * 24 * time.Hour)
	if err := os.Chtimes(oldArchive, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	st.Debug.SetRetentionDays(3)
	if _, err := os.Stat(oldArchive); !os.IsNotExist(err) {
		t.Errorf("expired archive should be removed, stat err = %v", err)
	}
	count, _, err = st.Debug.ArchiveStats()
	if err != nil || count != 1 {
		t.Errorf("archive stats after prune = count %d, err %v; want 1", count, err)
	}
}
