// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestNormalizeURLRejectsUserInfoWithoutLeakingSecret(t *testing.T) {
	_, err := NormalizeURL("https://elastic:super-secret@es.example:9200")
	if err == nil {
		t.Fatal("URL with embedded credentials should be rejected")
	}
	if strings.Contains(err.Error(), "super-secret") || strings.Contains(err.Error(), "elastic:") {
		t.Fatalf("error leaks embedded credentials: %v", err)
	}
	p := Profile{Name: "u", URLs: "https://user:pass@es.example:9200", AuthMode: AuthNone}
	if problems := p.Validate(); len(problems) == 0 {
		t.Fatal("profile validation should reject URL userinfo")
	}
}

func TestReadOnlyConsoleRequestClassification(t *testing.T) {
	allowed := []struct{ method, path string }{
		{"GET", "/_cluster/health"},
		{"HEAD", "/logs/_doc/1"},
		{"OPTIONS", "/"},
		{"POST", "/_search"},
		{"post", "logs-2026/_search?size=5"},
		{"POST", "/_msearch"},
		{"POST", "/logs/_search/template"},
		{"POST", "/_search/scroll"},
		{"POST", "/logs/_count"},
		{"POST", "/logs/_validate/query?explain=true"},
		{"POST", "/logs/_explain/1"},
		{"POST", "/logs/_analyze"},
		{"POST", "/_field_caps?fields=*"},
		{"POST", "/_mget"},
		{"POST", "/_rank_eval"},
		{"POST", "/_ingest/pipeline/_simulate"},
		{"POST", "/_sql"},
	}
	for _, tc := range allowed {
		if !IsReadOnlyConsoleRequest(tc.method, tc.path) {
			t.Errorf("%s %s should be allowed on a read-only profile", tc.method, tc.path)
		}
	}
	blocked := []struct{ method, path string }{
		{"PUT", "/logs-2026"},
		{"DELETE", "/logs-2026"},
		{"PATCH", "/logs-2026/_doc/1"},
		{"POST", "/logs-2026/_delete_by_query"},
		{"POST", "/logs-2026/_update_by_query"},
		{"POST", "/logs-2026/_update/1"},
		{"POST", "/logs-2026/_doc"},
		{"POST", "/_bulk"},
		{"POST", "/_reindex"},
		{"POST", "/logs-2026/_close"},
		{"POST", "/logs-2026/_open"},
		{"POST", "/logs-2026/_refresh"},
		{"POST", "/logs-2026/_flush"},
		{"POST", "/logs-2026/_forcemerge"},
		{"POST", "/_aliases"},
		{"POST", "/logs-2026/_mapping"},
		{"POST", "/logs-2026/_settings"},
		{"POST", "/_cluster/reroute"},
		{"POST", "/_cluster/settings"},
		{"POST", "/_snapshot/repo/snap1"},
		{"POST", "/_ingest/pipeline/p1"},
		{"POST", "/_scripts/my-script"},
		{"POST", "/"},
		{"POST", "?x=1"},
		{"POST", "/_search/..%2f..%2f_delete_by_query"},
		{"POST", "/logs/_search/%2e%2e/_delete_by_query"},
	}
	for _, tc := range blocked {
		if IsReadOnlyConsoleRequest(tc.method, tc.path) {
			t.Errorf("%s %s must be blocked on a read-only profile", tc.method, tc.path)
		}
	}
}

func TestNewClientEnforcesTLS12Minimum(t *testing.T) {
	p := NewProfile()
	p.URLs = "https://localhost:9200"
	p.Normalize()
	c, err := NewClient(p)
	if err != nil {
		t.Fatal(err)
	}
	tr, ok := c.http.Transport.(*http.Transport)
	if !ok || tr.TLSClientConfig == nil {
		t.Fatal("client transport missing TLS config")
	}
	if tr.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("TLS MinVersion = %x, want TLS1.2", tr.TLSClientConfig.MinVersion)
	}
	if tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS verification should be on by default")
	}
}

// TestConcurrentClientsKeepCredentialsAndPayloadsIsolated starts two mock
// clusters that return the same index name with different markers, then
// hammers them concurrently with Basic-auth profile A and API-key profile B.
// Every request must carry only its own credential, and every response must
// carry only its own cluster marker — proving connection-level isolation
// under concurrency and with the race detector enabled.
func TestConcurrentClientsKeepCredentialsAndPayloadsIsolated(t *testing.T) {
	var hitsA, hitsB atomic.Int64
	makeServer := func(marker, wantAuth string, hits *atomic.Int64) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			if got := r.Header.Get("Authorization"); got != wantAuth {
				t.Errorf("cluster %s got Authorization %q, want %q", marker, got, wantAuth)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "match_all") {
				t.Errorf("cluster %s got unexpected body %q", marker, body)
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"took": 1,
				"hits": map[string]any{
					"total": map[string]any{"value": 1},
					"hits": []map[string]any{{
						"_index": "logs-a", "_id": "doc-1", "_score": 1,
						"_source": map[string]any{"marker": marker},
					}},
				},
			})
		}))
	}
	basicAuth := "Basic " + basicAuthToken("elastic", "cluster-a-pass")
	apiKey := "ApiKey cluster-b-key"
	srvA := makeServer("A", basicAuth, &hitsA)
	defer srvA.Close()
	srvB := makeServer("B", apiKey, &hitsB)
	defer srvB.Close()

	pA := NewProfile()
	pA.Name, pA.URLs, pA.AuthMode, pA.Username, pA.Password = "A", srvA.URL, AuthBasic, "elastic", "cluster-a-pass"
	pA.Normalize()
	pB := NewProfile()
	pB.Name, pB.URLs, pB.AuthMode, pB.APIKey = "B", srvB.URL, AuthAPIKey, "cluster-b-key"
	pB.Normalize()
	cA, err := NewClient(pA)
	if err != nil {
		t.Fatal(err)
	}
	cB, err := NewClient(pB)
	if err != nil {
		t.Fatal(err)
	}

	const workers, loops = 8, 10
	var wg sync.WaitGroup
	errs := make(chan error, workers*loops*2)
	run := func(c *Client, want string) {
		defer wg.Done()
		for i := 0; i < loops; i++ {
			res, err := Search(context.Background(), c, "logs-a", nil)
			if err != nil {
				errs <- err
				return
			}
			if len(res.Hits) != 1 || res.Hits[0].Value("marker") != want {
				errs <- fmt.Errorf("got marker %q, want %q", res.Hits[0].Value("marker"), want)
				return
			}
		}
	}
	for w := 0; w < workers; w++ {
		wg.Add(2)
		go run(cA, "A")
		go run(cB, "B")
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if hitsA.Load() != workers*loops || hitsB.Load() != workers*loops {
		t.Errorf("hits A=%d B=%d, want %d each", hitsA.Load(), hitsB.Load(), workers*loops)
	}
}

func basicAuthToken(user, pass string) string {
	req, _ := http.NewRequest("GET", "http://example", nil)
	req.SetBasicAuth(user, pass)
	return strings.TrimPrefix(req.Header.Get("Authorization"), "Basic ")
}
