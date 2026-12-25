// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package storage

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

const (
	historyName = "request_history.json"
	// MaxRequestHistory is how many Any Request entries are kept.
	MaxRequestHistory = 100
)

// RequestHistoryEntry is one executed Any Request call.
type RequestHistoryEntry struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Body   string `json:"body,omitempty"`
	At     string `json:"at,omitempty"`
	Status int    `json:"status,omitempty"`
}

type historyFile struct {
	Version int                   `json:"version"`
	Entries []RequestHistoryEntry `json:"entries"`
}

// LoadRequestHistory reads the saved Any Request history (oldest first).
func (s *Store) LoadRequestHistory() ([]RequestHistoryEntry, error) {
	raw, err := os.ReadFile(s.path(historyName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var hf historyFile
	if err := json.Unmarshal(raw, &hf); err != nil {
		return nil, err
	}
	return hf.Entries, nil
}

// SaveRequestHistory persists the history atomically (0600), keeping at most
// MaxRequestHistory newest entries.
func (s *Store) SaveRequestHistory(entries []RequestHistoryEntry) error {
	if len(entries) > MaxRequestHistory {
		entries = entries[len(entries)-MaxRequestHistory:]
	}
	hf := historyFile{Version: fileVersion, Entries: entries}
	raw, err := json.MarshalIndent(hf, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(s.path(historyName), raw, 0o600)
}

// PushRequestHistory adds or moves an entry to the newest position and trims
// the list. Identical method+path+body entries are deduplicated.
func PushRequestHistory(entries []RequestHistoryEntry, entry RequestHistoryEntry) []RequestHistoryEntry {
	if entry.At == "" {
		entry.At = time.Now().Format(time.RFC3339)
	}
	trimmedBody := strings.TrimSpace(entry.Body)
	out := make([]RequestHistoryEntry, 0, len(entries)+1)
	for _, e := range entries {
		if e.Method == entry.Method && e.Path == entry.Path && strings.TrimSpace(e.Body) == trimmedBody {
			continue
		}
		out = append(out, e)
	}
	out = append(out, entry)
	if len(out) > MaxRequestHistory {
		out = out[len(out)-MaxRequestHistory:]
	}
	return out
}
