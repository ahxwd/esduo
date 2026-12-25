// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchOverviewParsesPerDiskUsage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_cluster/health":
			io.WriteString(w, `{"cluster_name":"prod","status":"green","number_of_nodes":1,"number_of_data_nodes":1}`)
		case "/_nodes":
			io.WriteString(w, `{"nodes":{"n1":{"name":"node-a","version":"8.12.0","roles":["data"],"attributes":{}}}}`)
		case "/_nodes/stats/jvm,os,fs":
			io.WriteString(w, `{"nodes":{"n1":{"name":"node-a","fs":{"total":{"total_in_bytes":3000,"free_in_bytes":1200,"available_in_bytes":1000},"data":[{"path":"/var/lib/es/data1","mount":"/mnt/es1","type":"ext4","total_in_bytes":2000,"free_in_bytes":500,"available_in_bytes":400},{"path":"/var/lib/es/data2","mount":"/mnt/es2","type":"xfs","total_in_bytes":1000,"free_in_bytes":700,"available_in_bytes":600}]}}}}`)
		case "/_cat/master":
			io.WriteString(w, `[{"node":"node-a"}]`)
		case "/_cat/indices":
			io.WriteString(w, `[]`)
		case "/_cat/aliases":
			io.WriteString(w, `[]`)
		case "/_cat/shards":
			io.WriteString(w, `[]`)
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
	if len(ov.Nodes) != 1 {
		t.Fatalf("nodes = %+v", ov.Nodes)
	}
	n := ov.Nodes[0]
	if len(n.Disks) != 2 {
		t.Fatalf("disks = %+v", n.Disks)
	}
	// Disks are sorted by mount point.
	if n.Disks[0].Path != "/var/lib/es/data1" || n.Disks[0].Mount != "/mnt/es1" || n.Disks[0].Type != "ext4" ||
		n.Disks[0].TotalBytes != 2000 || n.Disks[0].UsedBytes != 1500 || n.Disks[0].AvailBytes != 400 {
		t.Errorf("first disk = %+v", n.Disks[0])
	}
	if n.Disks[1].Path != "/var/lib/es/data2" || n.Disks[1].Mount != "/mnt/es2" ||
		n.Disks[1].UsedBytes != 300 || n.Disks[1].AvailBytes != 600 {
		t.Errorf("second disk = %+v", n.Disks[1])
	}
	if n.DiskTotalBytes != 3000 || n.DiskUsedBytes != 1800 || n.DiskAvailBytes != 1000 {
		t.Errorf("aggregate disk = %+v", n)
	}
}

func TestFetchIndexDetailParsesFlatAndNestedSettings(t *testing.T) {
	var gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		if r.URL.Path != "/logs-2026/_settings" {
			w.WriteHeader(404)
			return
		}
		io.WriteString(w, `{"logs-2026":{"settings":{
			"index.number_of_shards":"2",
			"index.number_of_replicas":"1",
			"index.refresh_interval":"30s",
			"index.creation_date":"1766563200000",
			"index.uuid":"uuid-123",
			"index.provided_name":"logs-2026",
			"index.version":{"created":"8120099"},
			"index.store.type":"fs",
			"index.codec":"best_compression",
			"index.routing.allocation.require.box_type":"hot"
		}}}`)
	}))
	defer srv.Close()

	p := NewProfile()
	p.URLs = srv.URL
	p.Normalize()
	c, _ := NewClient(p)
	detail, err := FetchIndexDetail(context.Background(), c, "logs-2026")
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if gotPath != "/logs-2026/_settings" || !strings.Contains(gotQuery, "flat_settings=true") {
		t.Errorf("request = %s?%s", gotPath, gotQuery)
	}
	if detail.Name != "logs-2026" || detail.NumberOfShards != "2" || detail.NumberOfReplicas != "1" ||
		detail.RefreshInterval != "30s" || detail.CreationDate != "1766563200000" ||
		detail.UUID != "uuid-123" || detail.ProvidedName != "logs-2026" ||
		detail.VersionCreated != "8120099" || detail.StoreType != "fs" || detail.Codec != "best_compression" {
		t.Errorf("detail = %+v", detail)
	}
	if detail.Fields["index.version.created"] != "8120099" ||
		detail.Fields["index.routing.allocation.require.box_type"] != "hot" {
		t.Errorf("flattened fields = %+v", detail.Fields)
	}
	if len(detail.List) != 10 || detail.List[0].Key == "" {
		t.Errorf("setting list = %+v", detail.List)
	}
	if !strings.Contains(detail.RawSettings, "\n  \"logs-2026\"") {
		t.Errorf("raw settings not pretty printed: %q", detail.RawSettings)
	}
}
