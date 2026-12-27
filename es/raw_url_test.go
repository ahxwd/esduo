// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"strings"
	"testing"
)

func TestConsoleRequestURL(t *testing.T) {
	cases := []struct {
		base, path, want string
	}{
		{"http://127.0.0.1:9200", "_search", "http://127.0.0.1:9200/_search"},
		{"http://127.0.0.1:9200/", "/_cluster/health", "http://127.0.0.1:9200/_cluster/health"},
		{"https://es.example/base", "logs/_search?size=5", "https://es.example/base/logs/_search?size=5"},
		{"", "_search", "_search"},
		{"http://127.0.0.1:9200", "https://other.example/x", "https://other.example/x"},
	}
	for _, tc := range cases {
		if got := ConsoleRequestURL(tc.base, tc.path); got != tc.want {
			t.Errorf("ConsoleRequestURL(%q, %q) = %q, want %q", tc.base, tc.path, got, tc.want)
		}
	}
}

func TestResolveConsoleTarget(t *testing.T) {
	p := NewProfile()
	p.URLs = "http://127.0.0.1:9200, https://es.example/base"
	p.Normalize()

	allowed := []struct{ raw, want string }{
		{"_cluster/health", "/_cluster/health"},
		{"/logs/_search?size=5", "/logs/_search?size=5"},
		{"http://127.0.0.1:9200/_search", "/_search"},
		{"HTTP://127.0.0.1:9200/logs/_search?size=5", "/logs/_search?size=5"},
		{"http://127.0.0.1:9200", "/"},
		{"https://es.example/base/_cat/indices?v", "/_cat/indices?v"},
		{"https://es.example/base", "/"},
	}
	for _, tc := range allowed {
		got, err := ResolveConsoleTarget(p, tc.raw)
		if err != nil || got != tc.want {
			t.Errorf("ResolveConsoleTarget(%q) = %q, %v; want %q", tc.raw, got, err, tc.want)
		}
	}

	rejected := []string{
		"",
		"http://other.example:9200/_search",
		"http://127.0.0.1:9201/_search",
		"https://es.example/other/_search",
		"http://user:pass@127.0.0.1:9200/_search",
		"ftp://127.0.0.1:9200/_search",
	}
	for _, raw := range rejected {
		if got, err := ResolveConsoleTarget(p, raw); err == nil {
			t.Errorf("ResolveConsoleTarget(%q) = %q, want error", raw, got)
		}
	}
	for _, raw := range rejected {
		if _, err := ResolveConsoleTarget(p, raw); err != nil && strings.Contains(err.Error(), "pass") {
			t.Errorf("error for %q leaked embedded password: %v", raw, err)
		}
	}
}
