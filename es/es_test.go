// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeURLAndProfile(t *testing.T) {
	got, err := NormalizeURL("localhost:9200/")
	if err != nil || got != "http://localhost:9200" {
		t.Fatalf("NormalizeURL = %q, %v", got, err)
	}
	if _, err := NormalizeURL("ftp://host"); err == nil {
		t.Fatal("expected ftp scheme to be rejected")
	}
	p := Profile{URLs: "http://a:9200/, http://b:9200\nhttp://a:9200", Username: "elastic"}
	p.Normalize()
	if p.ID == "" || p.URLs != "http://a:9200, http://b:9200" {
		t.Fatalf("normalized profile = %+v", p)
	}
	if p.Name != "a:9200" {
		t.Fatalf("default name = %q", p.Name)
	}
	if p.EffectiveAuthMode() != AuthBasic {
		t.Fatalf("auth mode = %q", p.EffectiveAuthMode())
	}
	if p.TimeoutMs != 10000 {
		t.Fatalf("timeout = %d", p.TimeoutMs)
	}
	if len(p.Validate()) != 0 {
		t.Fatalf("unexpected validate problems: %v", p.Validate())
	}
}

func TestValidateReportsProblems(t *testing.T) {
	p := Profile{Name: "", URLs: "", AuthMode: AuthAPIKey}
	problems := p.Validate()
	if len(problems) < 3 {
		t.Fatalf("expected name/url/apikey problems, got %v", problems)
	}
	if err := ValidateIndexName("Bad Name"); err == nil {
		t.Fatal("expected uppercase/space index name to fail")
	}
	if err := ValidateIndexName("_hidden"); err == nil {
		t.Fatal("expected leading underscore to fail")
	}
	if err := ValidateIndexName("logs-2026.01"); err != nil {
		t.Fatalf("valid index name rejected: %v", err)
	}
}

func TestClientAuthFailoverAndRaw(t *testing.T) {
	var seenAuth string
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer bad.Close()
	var gotPath, gotMethod string
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		gotPath = r.URL.RequestURI()
		gotMethod = r.Method
		if r.URL.Path == "/_cluster/health" {
			io.WriteString(w, `{"cluster_name":"demo","status":"yellow","number_of_nodes":2,"active_shards":3,"unassigned_shards":1}`)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"error":{"type":"index_not_found_exception","reason":"no such index [x]"},"status":404}`)
	}))
	defer good.Close()

	// Pointing at a closed port first exercises address failover.
	p := Profile{Name: "t", URLs: "http://127.0.0.1:1, " + good.URL, AuthMode: AuthBasic, Username: "elastic", Password: "secret", TimeoutMs: 2000}
	p.Normalize()
	c, err := NewClient(p)
	if err != nil {
		t.Fatal(err)
	}
	h, err := FetchHealth(context.Background(), c)
	if err != nil {
		t.Fatalf("fetch health: %v", err)
	}
	if h.Status != "yellow" || h.NumberOfNodes != 2 {
		t.Fatalf("health = %+v", h)
	}
	if seenAuth != "Basic ZWxhc3RpYzpzZWNyZXQ=" {
		t.Fatalf("auth header = %q", seenAuth)
	}
	raw, err := c.Raw(context.Background(), "get", "x/_doc/1", "")
	if err != nil {
		t.Fatalf("raw: %v", err)
	}
	if raw.Status != 404 || !strings.Contains(raw.Pretty, `"index_not_found_exception"`) || gotMethod != "GET" || gotPath != "/x/_doc/1" {
		t.Fatalf("raw = %+v method=%s path=%s", raw, gotMethod, gotPath)
	}
	if _, err := c.JSON(context.Background(), "GET", "/x", nil, nil); err == nil {
		t.Fatal("expected APIError for 404")
	} else if ae, ok := err.(*APIError); !ok || ae.Status != 404 || ae.Type != "index_not_found_exception" {
		t.Fatalf("error = %#v", err)
	}
}

func TestAPIKeyAuthAndTestConnection(t *testing.T) {
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		switch r.URL.Path {
		case "/":
			io.WriteString(w, `{"name":"node-1","cluster_name":"prod","version":{"number":"8.12.0","lucene_version":"9.9.0"},"tagline":"You Know, for Search"}`)
		case "/_cluster/health":
			io.WriteString(w, `{"cluster_name":"prod","status":"green","number_of_nodes":1,"number_of_data_nodes":1,"active_shards":2}`)
		default:
			w.WriteHeader(404)
			io.WriteString(w, `{"error":{"type":"not_found","reason":"missing"}}`)
		}
	}))
	defer srv.Close()

	p := NewProfile()
	p.Name = "prod"
	p.URLs = srv.URL
	p.AuthMode = AuthAPIKey
	p.APIKey = "abc123"
	p.Normalize()
	res := TestConnection(context.Background(), p)
	if !res.OK || res.Error != "" {
		t.Fatalf("test connection failed: %+v", res)
	}
	if len(res.Steps) != 3 || res.Steps[0].Status != "ok" || res.Steps[2].Status != "ok" {
		t.Fatalf("steps = %+v", res.Steps)
	}
	if auth != "ApiKey abc123" {
		t.Fatalf("auth = %q", auth)
	}
	if res.Info.ClusterName != "prod" || res.Health.Status != "green" {
		t.Fatalf("result = %+v", res)
	}
}

func TestFetchOverviewParsesCatAndNodes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_cluster/health":
			io.WriteString(w, `{"cluster_name":"c1","status":"yellow","number_of_nodes":2,"active_shards":4,"unassigned_shards":2,"active_shards_percent_as_number":66.6}`)
		case "/_nodes":
			io.WriteString(w, `{"nodes":{"n1":{"name":"node-a","host":"10.0.0.1","ip":"10.0.0.1","version":"8.12.0","roles":["master","data"],"jvm":{"mem":{"heap_used_in_bytes":100,"heap_max_in_bytes":1000}}},"n2":{"name":"node-b","host":"10.0.0.2","ip":"10.0.0.2","version":"8.12.0","roles":["data"],"jvm":{"mem":{"heap_used_in_bytes":200,"heap_max_in_bytes":1000}}}}}`)
		case "/_cat/master":
			io.WriteString(w, `[{"id":"n1","host":"10.0.0.1","ip":"10.0.0.1","node":"node-a"}]`)
		case "/_cat/indices":
			io.WriteString(w, `[{"index":"logs-a","health":"green","status":"open","pri":"2","rep":"1","docs.count":"120","docs.deleted":"3","store.size":"4096","pri.store.size":"2048"},{"index":"logs-b","health":"yellow","status":"open","pri":"1","rep":"1","docs.count":"7","docs.deleted":null,"store.size":"1.5kb","pri.store.size":"1kb"}]`)
		case "/_cat/aliases":
			io.WriteString(w, `[{"alias":"all-logs","index":"logs-a"},{"alias":"all-logs","index":"logs-b"}]`)
		case "/_cat/shards":
			io.WriteString(w, `[{"index":"logs-a","shard":"0","prirep":"p","state":"STARTED","docs":"60","store":"2kb","node":"node-a","ip":"10.0.0.1"},{"index":"logs-a","shard":"0","prirep":"r","state":"UNASSIGNED","docs":null,"store":null,"node":null,"ip":null}]`)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)
	ov, err := FetchOverview(context.Background(), c)
	if err != nil {
		t.Fatalf("overview: %v", err)
	}
	if len(ov.Nodes) != 2 || !ov.Nodes[0].Master || ov.Nodes[0].Name != "node-a" || ov.Nodes[0].HeapMaxBytes != 1000 {
		t.Fatalf("nodes = %+v", ov.Nodes)
	}
	if len(ov.Indices) != 2 || ov.Indices[0].Name != "logs-a" || ov.Indices[0].DocsCount != 120 || ov.Indices[0].Aliases[0] != "all-logs" {
		t.Fatalf("indices = %+v", ov.Indices)
	}
	if ov.Indices[1].StoreSizeBytes != 1536 || ov.Indices[1].PriStoreSizeBytes != 1024 {
		t.Fatalf("size parsing = %+v", ov.Indices[1])
	}
	if len(ov.Aliases) != 1 || len(ov.Aliases[0].Indices) != 2 {
		t.Fatalf("aliases = %+v", ov.Aliases)
	}
	if len(ov.Shards) != 2 || !ov.Shards[0].Primary || ov.Shards[1].State != "UNASSIGNED" {
		t.Fatalf("shards = %+v", ov.Shards)
	}
	if FormatBytes(1536) != "1.5 KB" || FormatCount(1234567) != "1,234,567" {
		t.Fatalf("format helpers: %s %s", FormatBytes(1536), FormatCount(1234567))
	}
}

func TestMappingParsing(t *testing.T) {
	typeless := `{"my-index":{"mappings":{"properties":{"title":{"type":"text","fields":{"keyword":{"type":"keyword","ignore_above":256}}},"price":{"type":"double"},"user":{"properties":{"name":{"type":"keyword"},"age":{"type":"integer"}}},"tags":{"type":"nested","properties":{"k":{"type":"keyword"}}}}}}}`
	fields := ParseMappingFields([]byte(typeless))
	byName := map[string]string{}
	for _, f := range fields {
		byName[f.Name] = f.Type
	}
	for name, typ := range map[string]string{
		"title": "text", "title.keyword": "keyword", "price": "double", "user.name": "keyword", "user.age": "integer", "tags.k": "keyword",
	} {
		if byName[name] != typ {
			t.Errorf("field %s = %q, want %q (all: %v)", name, byName[name], typ, byName)
		}
	}
	typed := `{"old":{"mappings":{"doc":{"properties":{"msg":{"type":"string"},"count":{"type":"long"}}}}}}`
	fields = ParseMappingFields([]byte(typed))
	if len(fields) != 2 || fields[0].Name != "count" || fields[1].Name != "msg" {
		t.Fatalf("typed mapping fields = %+v", fields)
	}
}

func TestSearchParsingAndQueryBuilding(t *testing.T) {
	raw := `{"took":7,"timed_out":false,"_shards":{"total":2,"successful":2,"failed":0},"hits":{"total":{"value":42,"relation":"gte"},"max_score":1.5,"hits":[{"_index":"logs","_id":"1","_score":1.5,"_source":{"msg":"hello","nested":{"a":1},"tags":["x","y"]}},{"_index":"logs","_id":"2","_source":{"msg":"world"}}]},"aggregations":{"by":"x"}}`
	res, err := ParseSearchResponse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 42 || res.TotalRelation != "gte" || res.TotalLabel() != "≥42" || len(res.Hits) != 2 || res.Aggregations == nil {
		t.Fatalf("parsed = %+v", res)
	}
	if res.Hits[0].Value("msg") != "hello" || res.Hits[0].Value("nested.a") != "1" || res.Hits[1].Value("_score") != "-" {
		t.Fatalf("hit values = %q %q %q", res.Hits[0].Value("msg"), res.Hits[0].Value("nested.a"), res.Hits[1].Value("_score"))
	}
	cols := res.Columns(0)
	if strings.Join(cols, ",") != "msg,nested.a,tags" {
		t.Fatalf("columns = %v", cols)
	}
	csvData, err := ExportSearchCSV(res, cols)
	if err != nil || !strings.Contains(string(csvData), "logs,,\"_id\",") && !strings.Contains(string(csvData), "hello") {
		t.Fatalf("csv = %s, %v", csvData, err)
	}
	// ES6-style numeric total.
	res6, _ := ParseSearchResponse([]byte(`{"hits":{"total":3,"hits":[]}}`))
	if res6.Total != 3 || res6.TotalRelation != "eq" || res6.TotalLabel() != "3" {
		t.Fatalf("numeric total = %+v", res6)
	}

	body := BuildSearchBody([]Clause{
		{Bool: BoolMust, Field: "msg", Op: OpMatch, Value: "hello"},
		{Bool: BoolMustNot, Field: "level", Op: OpTerm, Value: "debug"},
		{Bool: BoolShould, Field: "age", Op: OpRange, LowOp: "gte", Low: "18", HighOp: "lt", High: "60"},
		{Bool: BoolShould, Field: "email", Op: OpMissing},
		{Bool: BoolShould, Field: "_all", Op: OpQueryString, Value: "foo bar"},
	}, 10, 20, "age", true)
	enc, _ := json.Marshal(body)
	for _, want := range []string{`"match":{"msg":"hello"}`, `"must_not":[{"term":{"level":"debug"}},{"exists":{"field":"email"}}]`, `"range":{"age":{"gte":"18","lt":"60"}}`, `"query_string":{"query":"foo bar"}`, `"from":10`, `"size":20`, `"age":{"order":"desc"}`} {
		if !strings.Contains(string(enc), want) {
			t.Errorf("search body missing %s: %s", want, enc)
		}
	}
	empty, _ := json.Marshal(BuildQuery(nil))
	if string(empty) != `{"match_all":{}}` {
		t.Fatalf("empty query = %s", empty)
	}
	if err := ValidateClause(Clause{Field: "age", Op: OpRange}); err == nil {
		t.Fatal("expected empty range to fail validation")
	}
	if len(OpsForFieldType("boolean")) == 0 || len(OpsForFieldType("text")) == 0 {
		t.Fatal("expected ops per field type")
	}
}

func TestAdminAndRawRequests(t *testing.T) {
	type recorded struct {
		method, path, body string
	}
	var calls []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, recorded{r.Method, r.URL.RequestURI(), string(b)})
		switch {
		case r.URL.Path == "/_analyze" || strings.HasSuffix(r.URL.Path, "/_analyze"):
			io.WriteString(w, `{"tokens":[{"token":"hel","start_offset":0,"end_offset":3,"type":"word","position":0}]}`)
		case r.URL.Path == "/_aliases":
			io.WriteString(w, `{"acknowledged":true}`)
		default:
			io.WriteString(w, `{"acknowledged":true}`)
		}
	}))
	defer srv.Close()
	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)
	ctx := context.Background()
	if err := CreateIndex(ctx, c, "logs-1", 3, 1); err != nil {
		t.Fatal(err)
	}
	if err := DeleteIndex(ctx, c, "logs-1"); err != nil {
		t.Fatal(err)
	}
	if err := RefreshIndex(ctx, c, "logs-1"); err != nil {
		t.Fatal(err)
	}
	if err := FlushIndex(ctx, c, "logs-1"); err != nil {
		t.Fatal(err)
	}
	if err := ForceMergeIndex(ctx, c, "logs-1", ForceMergeOptions{MaxSegments: 2, OnlyExpungeDelete: true}); err != nil {
		t.Fatal(err)
	}
	if err := OpenIndex(ctx, c, "logs-1"); err != nil {
		t.Fatal(err)
	}
	if err := CloseIndex(ctx, c, "logs-1"); err != nil {
		t.Fatal(err)
	}
	if err := AddAlias(ctx, c, "logs-1", "live"); err != nil {
		t.Fatal(err)
	}
	if err := RemoveAlias(ctx, c, "logs-1", "live"); err != nil {
		t.Fatal(err)
	}
	tokens, err := AnalyzeText(ctx, c, "logs-1", "standard", "hello")
	if err != nil || len(tokens) != 1 || tokens[0].Token != "hel" {
		t.Fatalf("analyze = %+v, %v", tokens, err)
	}
	if err := DeleteDocument(ctx, c, "logs-1", "", "abc"); err != nil {
		t.Fatal(err)
	}
	if len(calls) < 11 {
		t.Fatalf("calls = %v", calls)
	}
	if calls[0].method != "PUT" || calls[0].path != "/logs-1" || !strings.Contains(calls[0].body, `"number_of_shards":3`) {
		t.Fatalf("create call = %+v", calls[0])
	}
	if calls[4].path != "/logs-1/_forcemerge?max_num_segments=2&only_expunge_deletes=true" {
		t.Fatalf("forcemerge call = %+v", calls[4])
	}
	if calls[7].path != "/_aliases" || !strings.Contains(calls[7].body, `"add"`) || !strings.Contains(calls[8].body, `"remove"`) {
		t.Fatalf("alias calls = %+v / %+v", calls[7], calls[8])
	}
	if calls[len(calls)-1].path != "/logs-1/abc" || calls[len(calls)-1].method != "DELETE" {
		t.Fatalf("delete doc call = %+v", calls[len(calls)-1])
	}
	if err := ValidateJSONBody("{bad"); err == nil {
		t.Fatal("expected invalid json error")
	}
	if compact, err := CompactJSONBody(" { \"a\" : 1 } "); err != nil || compact != `{"a":1}` {
		t.Fatalf("compact = %q, %v", compact, err)
	}
	if len(Presets()) == 0 {
		t.Fatal("expected presets")
	}
}

func TestPrettyJSONAndFriendlyError(t *testing.T) {
	pretty, ok := PrettyJSON([]byte(`{"a":1}`))
	if !ok || !strings.Contains(pretty, "\n  \"a\": 1") {
		t.Fatalf("pretty = %q %v", pretty, ok)
	}
	if s, ok := PrettyJSON([]byte("plain text")); ok || s != "plain text" {
		t.Fatalf("non-json = %q %v", s, ok)
	}
	ae := ParseAPIError(401, []byte(`{"error":{"root_cause":[{"type":"security_exception","reason":"missing authentication credentials"}],"type":"security_exception","reason":"missing authentication credentials for REST request"}}`))
	if !strings.Contains(FriendlyError(ae), "security_exception") {
		t.Fatalf("friendly = %q", FriendlyError(ae))
	}
}

func TestNewProfileDefaultsToProdReadOnly(t *testing.T) {
	p := NewProfile()
	if p.Env != EnvProd || p.EffectiveEnv() != EnvProd {
		t.Errorf("new profile env = %q, want prod", p.EffectiveEnv())
	}
	if !p.ReadOnly {
		t.Errorf("new profile should default to read-only mode")
	}
	if p.EffectiveEnvColor() != "red" {
		t.Errorf("new prod profile warning colour = %q, want red", p.EffectiveEnvColor())
	}
	p.Normalize()
	if p.Env != EnvProd || !p.ReadOnly {
		t.Errorf("Normalize changed safety defaults: env=%q readOnly=%v", p.Env, p.ReadOnly)
	}
}
