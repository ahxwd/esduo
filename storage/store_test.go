// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"mygo-esduo/es"
)

func TestStoreRoundTripKeepsSecretsOutOfConnections(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := es.Profile{
		ID: "p1", Name: "prod", URLs: "http://localhost:9200", AuthMode: es.AuthBasic,
		Username: "elastic", Password: "s3cret", InsecureSkipVerify: true, TimeoutMs: 5000,
	}
	p2 := es.Profile{ID: "p2", Name: "key", URLs: "https://es.example:9200", AuthMode: es.AuthAPIKey, APIKey: "api-key-value"}
	if err := s.SaveProfiles([]es.Profile{p, p2}); err != nil {
		t.Fatal(err)
	}
	connsRaw, _ := os.ReadFile(filepath.Join(dir, "connections.json"))
	if strings.Contains(string(connsRaw), "s3cret") || strings.Contains(string(connsRaw), "api-key-value") {
		t.Fatalf("connections.json leaks secrets: %s", connsRaw)
	}
	if err := s.SaveUpdateToken("tok"); err != nil {
		t.Fatal(err)
	}
	data, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Profiles) != 2 || data.Profiles[0].Password != "s3cret" || data.Profiles[1].APIKey != "api-key-value" {
		t.Fatalf("loaded profiles = %+v", data.Profiles)
	}
	if data.UpdateToken != "tok" {
		t.Fatalf("update token = %q", data.UpdateToken)
	}
	// Saving profiles again must keep the update token.
	if err := s.SaveProfiles([]es.Profile{p}); err != nil {
		t.Fatal(err)
	}
	data2, _ := s.Load()
	if data2.UpdateToken != "tok" || len(data2.Profiles) != 1 {
		t.Fatalf("after resave: %+v", data2)
	}
}

func TestPreferencesDefaultsAndSave(t *testing.T) {
	s, _ := New(t.TempDir())
	data, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	prefs := data.Preferences
	if prefs.EffectiveLanguage() != LanguageChinese || prefs.EffectiveTheme() != "system" ||
		prefs.EffectiveDefaultSize() != DefaultPageSize || prefs.AutoCheckEnabled() || prefs.EffectiveUpdateChannel() != "stable" {
		t.Fatalf("defaults = %+v", prefs)
	}
	prefs.Language = "en-US"
	prefs.Theme = "dark"
	prefs.DefaultSize = 999999
	prefs.ActiveProfileID = "p1"
	prefs.LastIndex = map[string]string{"p1": "logs-*"}
	if err := s.SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	reloaded, _ := s.Load()
	if reloaded.Preferences.EffectiveLanguage() != LanguageEnglish || reloaded.Preferences.EffectiveTheme() != "dark" ||
		reloaded.Preferences.EffectiveDefaultSize() != MaxPageSize || reloaded.Preferences.LastIndex["p1"] != "logs-*" {
		t.Fatalf("reloaded prefs = %+v", reloaded.Preferences)
	}
}

func TestRequestHistoryDedupeTrimAndPersist(t *testing.T) {
	s, _ := New(t.TempDir())
	if entries, err := s.LoadRequestHistory(); err != nil || len(entries) != 0 {
		t.Fatalf("empty history = %v, %v", entries, err)
	}
	var entries []RequestHistoryEntry
	for i := 0; i < MaxRequestHistory+10; i++ {
		entries = PushRequestHistory(entries, RequestHistoryEntry{Method: "GET", Path: "/_cat/indices", Body: strings.Repeat("x", i+1)})
	}
	if len(entries) != MaxRequestHistory {
		t.Fatalf("trimmed len = %d", len(entries))
	}
	entries = PushRequestHistory(entries, RequestHistoryEntry{Method: "POST", Path: "/_search", Body: `{"query":{"match_all":{}}}`})
	entries = PushRequestHistory(entries, entries[len(entries)-1])
	if len(entries) != MaxRequestHistory {
		t.Fatalf("dedupe len = %d", len(entries))
	}
	if last := entries[len(entries)-1]; last.Path != "/_search" {
		t.Fatalf("last = %+v", last)
	}
	if err := s.SaveRequestHistory(entries); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.LoadRequestHistory()
	if err != nil || len(loaded) != MaxRequestHistory || loaded[len(loaded)-1].Path != "/_search" {
		t.Fatalf("loaded = %d, %v", len(loaded), err)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(filepath.Join(s.Dir, historyName))
		if info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("history permissions too open: %v", info.Mode())
		}
	}
}

func TestLoadReportsCorruptFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	if err := os.WriteFile(filepath.Join(dir, "connections.json"), []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(); err == nil || !strings.Contains(err.Error(), "connections.json") {
		t.Fatalf("expected parse error, got %v", err)
	}
}

func TestDefaultStoreEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ESDUO_HOME", dir)
	s, err := DefaultStore()
	if err != nil {
		t.Fatal(err)
	}
	if s.Dir != dir {
		t.Fatalf("dir = %q", s.Dir)
	}
	if _, err := json.Marshal(Preferences{}); err != nil {
		t.Fatal(err)
	}
}
