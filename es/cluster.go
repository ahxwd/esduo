// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package es

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Health is the subset of GET _cluster/health EsDuo displays.
type Health struct {
	ClusterName                 string  `json:"cluster_name"`
	Status                      string  `json:"status"`
	TimedOut                    bool    `json:"timed_out"`
	NumberOfNodes               int     `json:"number_of_nodes"`
	NumberOfDataNodes           int     `json:"number_of_data_nodes"`
	ActivePrimaryShards         int     `json:"active_primary_shards"`
	ActiveShards                int     `json:"active_shards"`
	RelocatingShards            int     `json:"relocating_shards"`
	InitializingShards          int     `json:"initializing_shards"`
	UnassignedShards            int     `json:"unassigned_shards"`
	DelayedUnassignedShards     int     `json:"delayed_unassigned_shards"`
	ActiveShardsPercentAsNumber float64 `json:"active_shards_percent_as_number"`
}

// StatusTone maps green/yellow/red to the UI's semantic tone names.
func (h Health) StatusTone() string {
	switch strings.ToLower(h.Status) {
	case "green":
		return "success"
	case "yellow":
		return "warning"
	case "red":
		return "danger"
	default:
		return ""
	}
}

// Info is the subset of GET / EsDuo displays.
type Info struct {
	Name          string
	ClusterName   string
	ClusterUUID   string
	Version       string
	LuceneVersion string
	Tagline       string
	Distribution  string
}

// FetchHealth calls GET _cluster/health.
func FetchHealth(ctx context.Context, c *Client) (*Health, error) {
	var h Health
	if _, err := c.JSON(ctx, "GET", "/_cluster/health", nil, &h); err != nil {
		return nil, err
	}
	return &h, nil
}

// FetchInfo calls GET /.
func FetchInfo(ctx context.Context, c *Client) (*Info, error) {
	var raw struct {
		Name        string `json:"name"`
		ClusterName string `json:"cluster_name"`
		ClusterUUID string `json:"cluster_uuid"`
		Tagline     string `json:"tagline"`
		Version     struct {
			Number       string `json:"number"`
			Lucene       string `json:"lucene_version"`
			Distribution string `json:"distribution"`
		} `json:"version"`
	}
	if _, err := c.JSON(ctx, "GET", "/", nil, &raw); err != nil {
		return nil, err
	}
	dist := strings.TrimSpace(raw.Version.Distribution)
	return &Info{
		Name:          raw.Name,
		ClusterName:   raw.ClusterName,
		ClusterUUID:   raw.ClusterUUID,
		Version:       raw.Version.Number,
		LuceneVersion: raw.Version.Lucene,
		Tagline:       raw.Tagline,
		Distribution:  dist,
	}, nil
}

// TestStep is one stage of a connection test.
type TestStep struct {
	Name       string
	Status     string // ok | fail
	Detail     string
	DurationMs int64
}

// TestResult is the outcome of TestConnection.
type TestResult struct {
	OK      bool
	Error   string
	Summary string
	Steps   []TestStep
	Info    *Info
	Health  *Health
}

// TestConnection validates a profile, then runs GET / and GET _cluster/health
// step by step so the dialog can show where a failure happened.
func TestConnection(ctx context.Context, p Profile) *TestResult {
	res := &TestResult{}
	step := func(name string, fn func() (string, error)) bool {
		started := time.Now()
		detail, err := fn()
		ms := time.Since(started).Milliseconds()
		if err != nil {
			res.Steps = append(res.Steps, TestStep{Name: name, Status: "fail", Detail: FriendlyError(err), DurationMs: ms})
			res.Error = FriendlyError(err)
			return false
		}
		res.Steps = append(res.Steps, TestStep{Name: name, Status: "ok", Detail: detail, DurationMs: ms})
		return true
	}

	if !step("配置校验", func() (string, error) {
		p.Normalize()
		if problems := p.Validate(); len(problems) > 0 {
			return "", fmt.Errorf("%s", strings.Join(problems, "；"))
		}
		return strings.Join(p.Addresses(), ", "), nil
	}) {
		return res
	}

	client, err := NewClient(p)
	if err != nil {
		res.Steps = append(res.Steps, TestStep{Name: "创建客户端", Status: "fail", Detail: err.Error()})
		res.Error = err.Error()
		return res
	}
	defer client.Close()

	if !step("节点握手（GET /）", func() (string, error) {
		info, err := FetchInfo(ctx, client)
		if err != nil {
			return "", err
		}
		res.Info = info
		version := info.Version
		if version == "" {
			version = "未知版本"
		}
		if info.Distribution != "" {
			version += " (" + info.Distribution + ")"
		}
		return fmt.Sprintf("%s · 集群 %s · 版本 %s", info.Name, info.ClusterName, version), nil
	}) {
		return res
	}

	if !step("集群健康（_cluster/health）", func() (string, error) {
		health, err := FetchHealth(ctx, client)
		if err != nil {
			return "", err
		}
		res.Health = health
		return fmt.Sprintf("%s · %d 节点 · %d 分片活跃 · 未分配 %d", strings.ToUpper(health.Status), health.NumberOfNodes, health.ActiveShards, health.UnassignedShards), nil
	}) {
		return res
	}

	res.OK = true
	res.Summary = fmt.Sprintf("已连接 %s · %s · %d 节点", res.Info.ClusterName, strings.ToUpper(res.Health.Status), res.Health.NumberOfNodes)
	return res
}

// DiskInfo is one data path entry of _nodes/stats/fs (fs.data[]): the
// per-device / per-mount capacity behind the node's aggregate disk usage.
type DiskInfo struct {
	Path       string
	Mount      string
	Type       string
	TotalBytes int64
	FreeBytes  int64
	AvailBytes int64
	UsedBytes  int64
}

// NodeInfo is one entry of GET _nodes plus the best-effort stats from
// GET _nodes/stats/jvm,os,fs: heap, memory, CPU, load, disk and uptime.
type NodeInfo struct {
	ID               string
	Name             string
	Host             string
	IP               string
	TransportAddress string
	Version          string
	Roles            []string
	Master           bool
	Attributes       map[string]string

	HeapUsedBytes int64
	HeapMaxBytes  int64

	MemUsedBytes  int64
	MemTotalBytes int64

	CPUPercent float64
	HasCPU     bool
	CPUCores   int

	Load1m  float64
	Load5m  float64
	Load15m float64
	HasLoad bool

	DiskTotalBytes int64
	DiskAvailBytes int64
	DiskUsedBytes  int64
	Disks          []DiskInfo

	UptimeMs int64
}

// IsMaster reports whether the node can be elected master.
func (n NodeInfo) IsMaster() bool { return n.Master }

// IsData reports whether the node holds data shards.
func (n NodeInfo) IsData() bool {
	for _, role := range n.Roles {
		r := strings.ToLower(strings.TrimSpace(role))
		if r == "data" || strings.HasPrefix(r, "data_") {
			return true
		}
	}
	return false
}

// RoleSummary renders roles compactly, e.g. "master, data, ingest".
func (n NodeInfo) RoleSummary() string {
	if len(n.Roles) == 0 {
		return "-"
	}
	return strings.Join(n.Roles, ", ")
}

// IndexSummary is one index with its cat/indices counters.
type IndexSummary struct {
	Name              string
	Health            string
	Status            string // open | close
	Pri               int
	Rep               int
	DocsCount         int64
	DocsDeleted       int64
	StoreSizeBytes    int64
	PriStoreSizeBytes int64
	Aliases           []string
}

// IsClosed reports whether the index is closed.
func (i IndexSummary) IsClosed() bool { return strings.EqualFold(i.Status, "close") }

// NonReplicaStoreSizeBytes returns the storage used by primary (non-replica)
// shards. Older responses that omit pri.store.size fall back to the total
// store.size so the index never shows zero primary storage.
func (i IndexSummary) NonReplicaStoreSizeBytes() int64 {
	if i.StoreSizeBytes <= 0 {
		return 0
	}
	pri := i.PriStoreSizeBytes
	if pri <= 0 || pri > i.StoreSizeBytes {
		return i.StoreSizeBytes
	}
	return pri
}

// PrimaryStoreSizeBytes is an alias for NonReplicaStoreSizeBytes.
func (i IndexSummary) PrimaryStoreSizeBytes() int64 { return i.NonReplicaStoreSizeBytes() }

// ReplicaStoreSizeBytes returns the storage used by replica shards, derived
// as total store.size minus the primary (non-replica) store size.
func (i IndexSummary) ReplicaStoreSizeBytes() int64 {
	if i.StoreSizeBytes <= 0 {
		return 0
	}
	replica := i.StoreSizeBytes - i.NonReplicaStoreSizeBytes()
	if replica < 0 {
		return 0
	}
	return replica
}

// AliasInfo groups the indices an alias points to.
type AliasInfo struct {
	Alias   string
	Indices []string
}

// ShardInfo is one row of GET _cat/shards, including unassigned details when
// the cluster exposes them (unassigned.reason / at / for / details).
type ShardInfo struct {
	Index             string
	Shard             int
	Primary           bool
	State             string
	Docs              int64
	StoreBytes        int64
	Node              string
	NodeID            string
	IP                string
	SyncID            string
	UnassignedReason  string
	UnassignedAt      string
	UnassignedFor     string
	UnassignedDetails string
}

// Key uniquely identifies a shard within a cluster snapshot.
func (s ShardInfo) Key() string {
	kind := "r"
	if s.Primary {
		kind = "p"
	}
	return s.Index + ":" + strconv.Itoa(s.Shard) + ":" + kind
}

// IsStarted reports whether the shard is in the STARTED state.
func (s ShardInfo) IsStarted() bool {
	return strings.EqualFold(strings.TrimSpace(s.State), "STARTED")
}

// IsUnassigned reports whether the shard is currently unassigned.
func (s ShardInfo) IsUnassigned() bool {
	st := strings.ToUpper(strings.TrimSpace(s.State))
	return st == "UNASSIGNED" || st == ""
}

// Overview is the snapshot rendered by the cluster overview and indices views.
type Overview struct {
	Health    Health
	Nodes     []NodeInfo
	Indices   []IndexSummary
	Aliases   []AliasInfo
	Shards    []ShardInfo
	FetchedAt time.Time
}

type catRow map[string]any

func parseCatRows(body []byte) ([]catRow, error) {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return nil, nil
	}
	var rows []catRow
	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func (r catRow) str(keys ...string) string {
	for _, k := range keys {
		v, ok := r[k]
		if !ok || v == nil {
			continue
		}
		switch t := v.(type) {
		case string:
			return t
		case json.Number:
			return t.String()
		case float64:
			return strconv.FormatFloat(t, 'f', -1, 64)
		case bool:
			return strconv.FormatBool(t)
		}
	}
	return ""
}

func (r catRow) num(keys ...string) int64 {
	for _, k := range keys {
		if v, ok := r[k]; ok && v != nil {
			if n, ok := parseLooseSize(v); ok {
				return n
			}
		}
	}
	return 0
}

// parseLooseSize parses json.Number, numeric strings, and cat's human sizes
// such as "1.5kb", "2gb", "3.1tb".
func parseLooseSize(v any) (int64, bool) {
	switch t := v.(type) {
	case json.Number:
		if n, err := t.Int64(); err == nil {
			return n, true
		}
		if f, err := t.Float64(); err == nil {
			return int64(f), true
		}
	case float64:
		return int64(t), true
	case int64:
		return t, true
	case int:
		return int64(t), true
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		if s == "" {
			return 0, false
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n, true
		}
		mult := float64(1)
		switch {
		case strings.HasSuffix(s, "pb"):
			mult = 1024 * 1024 * 1024 * 1024 * 1024
			s = strings.TrimSuffix(s, "pb")
		case strings.HasSuffix(s, "tb"):
			mult = 1024 * 1024 * 1024 * 1024
			s = strings.TrimSuffix(s, "tb")
		case strings.HasSuffix(s, "gb"):
			mult = 1024 * 1024 * 1024
			s = strings.TrimSuffix(s, "gb")
		case strings.HasSuffix(s, "mb"):
			mult = 1024 * 1024
			s = strings.TrimSuffix(s, "mb")
		case strings.HasSuffix(s, "kb"):
			mult = 1024
			s = strings.TrimSuffix(s, "kb")
		case strings.HasSuffix(s, "b"):
			s = strings.TrimSuffix(s, "b")
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil {
			return int64(f * mult), true
		}
	}
	return 0, false
}

// FetchOverview collects health, nodes and cat endpoints into one snapshot.
// Health, nodes and indices are required; shards, aliases and the master
// lookup are best effort so older clusters still produce a useful overview.
func FetchOverview(ctx context.Context, c *Client) (*Overview, error) {
	health, err := FetchHealth(ctx, c)
	if err != nil {
		return nil, err
	}
	nodes, err := fetchNodes(ctx, c)
	if err != nil {
		return nil, err
	}

	ov := &Overview{Health: *health, Nodes: nodes, FetchedAt: time.Now()}

	resp, err := c.JSON(ctx, "GET", "/_cat/indices?format=json&bytes=b&h=index,health,status,pri,rep,docs.count,docs.deleted,store.size,pri.store.size", nil, nil)
	if err != nil {
		return nil, err
	}
	rows, err := parseCatRows(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("解析 _cat/indices 失败：%w", err)
	}
	aliasesByIndex := map[string][]string{}
	if resp, err := c.JSON(ctx, "GET", "/_cat/aliases?format=json&bytes=b", nil, nil); err == nil {
		if rows, err := parseCatRows(resp.Body); err == nil {
			byAlias := map[string][]string{}
			for _, r := range rows {
				alias := r.str("alias")
				index := r.str("index")
				if alias == "" || index == "" {
					continue
				}
				aliasesByIndex[index] = append(aliasesByIndex[index], alias)
				byAlias[alias] = append(byAlias[alias], index)
			}
			names := make([]string, 0, len(byAlias))
			for a := range byAlias {
				names = append(names, a)
			}
			sort.Strings(names)
			for _, a := range names {
				idxs := byAlias[a]
				sort.Strings(idxs)
				ov.Aliases = append(ov.Aliases, AliasInfo{Alias: a, Indices: idxs})
			}
		}
	}

	for _, r := range rows {
		name := r.str("index")
		if name == "" {
			continue
		}
		idx := IndexSummary{
			Name:              name,
			Health:            r.str("health"),
			Status:            r.str("status"),
			Pri:               int(r.num("pri")),
			Rep:               int(r.num("rep")),
			DocsCount:         r.num("docs.count"),
			DocsDeleted:       r.num("docs.deleted"),
			StoreSizeBytes:    r.num("store.size"),
			PriStoreSizeBytes: r.num("pri.store.size"),
			Aliases:           SortStrings(aliasesByIndex[name]),
		}
		if idx.Status == "" {
			idx.Status = "open"
		}
		if idx.PriStoreSizeBytes == 0 {
			idx.PriStoreSizeBytes = idx.StoreSizeBytes
		}
		ov.Indices = append(ov.Indices, idx)
	}
	sort.Slice(ov.Indices, func(i, j int) bool { return ov.Indices[i].Name < ov.Indices[j].Name })

	ov.Shards = fetchShards(ctx, c)
	return ov, nil
}

// catShardColumns asks _cat/shards for the unassigned details too; older
// clusters that reject an unknown column fall back to the default columns.
const catShardColumns = "index,shard,prirep,state,docs,store,ip,id,node,sync_id,unassigned.reason,unassigned.at,unassigned.for,unassigned.details"

func fetchShards(ctx context.Context, c *Client) []ShardInfo {
	paths := []string{
		"/_cat/shards?format=json&bytes=b&h=" + catShardColumns,
		"/_cat/shards?format=json&bytes=b",
	}
	for _, path := range paths {
		resp, err := c.JSON(ctx, "GET", path, nil, nil)
		if err != nil {
			continue
		}
		rows, err := parseCatRows(resp.Body)
		if err != nil {
			continue
		}
		return parseShardRows(rows)
	}
	return nil
}

func parseShardRows(rows []catRow) []ShardInfo {
	out := make([]ShardInfo, 0, len(rows))
	for _, r := range rows {
		index := r.str("index")
		if index == "" {
			continue
		}
		shardNum, _ := strconv.Atoi(strings.TrimSpace(r.str("shard")))
		out = append(out, ShardInfo{
			Index:             index,
			Shard:             shardNum,
			Primary:           strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.str("prirep"))), "p"),
			State:             strings.ToUpper(strings.TrimSpace(r.str("state"))),
			Docs:              r.num("docs"),
			StoreBytes:        r.num("store"),
			Node:              r.str("node"),
			NodeID:            r.str("id"),
			IP:                r.str("ip"),
			SyncID:            r.str("sync_id"),
			UnassignedReason:  r.str("unassigned.reason"),
			UnassignedAt:      r.str("unassigned.at"),
			UnassignedFor:     r.str("unassigned.for"),
			UnassignedDetails: r.str("unassigned.details"),
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Index != out[j].Index {
			return out[i].Index < out[j].Index
		}
		if out[i].Shard != out[j].Shard {
			return out[i].Shard < out[j].Shard
		}
		if out[i].Primary != out[j].Primary {
			return out[i].Primary
		}
		return out[i].Node < out[j].Node
	})
	return out
}

func fetchNodes(ctx context.Context, c *Client) ([]NodeInfo, error) {
	resp, err := c.JSON(ctx, "GET", "/_nodes", nil, nil)
	if err != nil {
		return nil, err
	}
	var payload struct {
		Nodes map[string]struct {
			Name             string          `json:"name"`
			Host             string          `json:"host"`
			IP               string          `json:"ip"`
			TransportAddress string          `json:"transport_address"`
			Version          string          `json:"version"`
			Roles            []string        `json:"roles"`
			Attrs            map[string]any  `json:"attributes"`
			JVM              json.RawMessage `json:"jvm"`
		} `json:"nodes"`
	}
	dec := json.NewDecoder(strings.NewReader(string(resp.Body)))
	dec.UseNumber()
	if err := dec.Decode(&payload); err != nil {
		return nil, fmt.Errorf("解析 _nodes 失败：%w", err)
	}
	masterName := ""
	if mresp, err := c.JSON(ctx, "GET", "/_cat/master?format=json", nil, nil); err == nil {
		if rows, err := parseCatRows(mresp.Body); err == nil && len(rows) > 0 {
			masterName = rows[0].str("node")
		}
	}
	out := make([]NodeInfo, 0, len(payload.Nodes))
	for id, n := range payload.Nodes {
		info := NodeInfo{
			ID:               id,
			Name:             n.Name,
			Host:             n.Host,
			IP:               n.IP,
			TransportAddress: n.TransportAddress,
			Version:          n.Version,
			Roles:            append([]string(nil), n.Roles...),
		}
		if len(n.Attrs) > 0 {
			info.Attributes = make(map[string]string, len(n.Attrs))
			for k, v := range n.Attrs {
				if v == nil {
					continue
				}
				info.Attributes[k] = fmt.Sprint(v)
			}
		}
		if info.Name == "" {
			info.Name = id
		}
		if len(info.Roles) == 0 {
			// Pre-7 clusters expose master/data through attributes.
			isData := attrBool(n.Attrs, "data", true)
			isMaster := attrBool(n.Attrs, "master", true)
			if isMaster {
				info.Roles = append(info.Roles, "master")
			}
			if isData {
				info.Roles = append(info.Roles, "data")
			}
		}
		info.Master = masterName != "" && info.Name == masterName
		// Heap numbers: jvm.mem.heap_used_in_bytes / heap_max_in_bytes.
		if len(n.JVM) > 0 {
			var jvm struct {
				Mem struct {
					HeapUsed int64 `json:"heap_used_in_bytes"`
					HeapMax  int64 `json:"heap_max_in_bytes"`
				} `json:"mem"`
			}
			if json.Unmarshal(n.JVM, &jvm) == nil {
				info.HeapUsedBytes = jvm.Mem.HeapUsed
				info.HeapMaxBytes = jvm.Mem.HeapMax
			}
		}
		out = append(out, info)
	}
	mergeNodeStats(ctx, c, out)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Master != out[j].Master {
			return out[i].Master
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// mergeNodeStats enriches nodes with GET _nodes/stats/jvm,os,fs. It is best
// effort: older or restricted clusters may not allow the call, in which case
// the node info from GET _nodes is still shown.
func mergeNodeStats(ctx context.Context, c *Client, nodes []NodeInfo) {
	if len(nodes) == 0 {
		return
	}
	resp, err := c.JSON(ctx, "GET", "/_nodes/stats/jvm,os,fs", nil, nil)
	if err != nil {
		return
	}
	var payload struct {
		Nodes map[string]struct {
			Name string `json:"name"`
			JVM  struct {
				UptimeInMillis int64 `json:"uptime_in_millis"`
				Mem            struct {
					HeapUsedInBytes int64 `json:"heap_used_in_bytes"`
					HeapMaxInBytes  int64 `json:"heap_max_in_bytes"`
				} `json:"mem"`
			} `json:"jvm"`
			OS struct {
				AvailableProcessors int `json:"available_processors"`
				CPU                 struct {
					Percent     *float64           `json:"percent"`
					LoadAverage map[string]float64 `json:"load_average"`
				} `json:"cpu"`
				Mem struct {
					UsedInBytes  int64 `json:"used_in_bytes"`
					TotalInBytes int64 `json:"total_in_bytes"`
				} `json:"mem"`
			} `json:"os"`
			FS struct {
				Total struct {
					TotalInBytes     int64 `json:"total_in_bytes"`
					FreeInBytes      int64 `json:"free_in_bytes"`
					AvailableInBytes int64 `json:"available_in_bytes"`
				} `json:"total"`
				Data []struct {
					Path             string `json:"path"`
					Mount            string `json:"mount"`
					Type             string `json:"type"`
					TotalInBytes     int64  `json:"total_in_bytes"`
					FreeInBytes      int64  `json:"free_in_bytes"`
					AvailableInBytes int64  `json:"available_in_bytes"`
				} `json:"data"`
			} `json:"fs"`
		} `json:"nodes"`
	}
	if err := json.Unmarshal(resp.Body, &payload); err != nil {
		return
	}
	byID := make(map[string]int, len(nodes))
	byName := make(map[string]int, len(nodes))
	for i := range nodes {
		byID[nodes[i].ID] = i
		byName[nodes[i].Name] = i
	}
	for id, st := range payload.Nodes {
		idx, ok := byID[id]
		if !ok {
			idx, ok = byName[st.Name]
		}
		if !ok {
			continue
		}
		n := &nodes[idx]
		if st.JVM.Mem.HeapMaxInBytes > 0 {
			n.HeapUsedBytes = st.JVM.Mem.HeapUsedInBytes
			n.HeapMaxBytes = st.JVM.Mem.HeapMaxInBytes
		}
		if st.JVM.UptimeInMillis > 0 {
			n.UptimeMs = st.JVM.UptimeInMillis
		}
		if st.OS.Mem.TotalInBytes > 0 {
			n.MemUsedBytes = st.OS.Mem.UsedInBytes
			n.MemTotalBytes = st.OS.Mem.TotalInBytes
		}
		if st.OS.CPU.Percent != nil {
			n.CPUPercent = *st.OS.CPU.Percent
			n.HasCPU = true
		}
		if len(st.OS.CPU.LoadAverage) > 0 {
			n.HasLoad = true
			n.Load1m = st.OS.CPU.LoadAverage["1m"]
			n.Load5m = st.OS.CPU.LoadAverage["5m"]
			n.Load15m = st.OS.CPU.LoadAverage["15m"]
		}
		if st.OS.AvailableProcessors > 0 {
			n.CPUCores = st.OS.AvailableProcessors
		}
		total, free, avail := st.FS.Total.TotalInBytes, st.FS.Total.FreeInBytes, st.FS.Total.AvailableInBytes
		if len(st.FS.Data) > 0 {
			disks := make([]DiskInfo, 0, len(st.FS.Data))
			for _, d := range st.FS.Data {
				if d.Path == "" && d.Mount == "" && d.TotalInBytes <= 0 {
					continue
				}
				used := d.TotalInBytes - d.FreeInBytes
				if used < 0 {
					used = 0
				}
				if used > d.TotalInBytes {
					used = d.TotalInBytes
				}
				disks = append(disks, DiskInfo{
					Path:       d.Path,
					Mount:      d.Mount,
					Type:       d.Type,
					TotalBytes: d.TotalInBytes,
					FreeBytes:  d.FreeInBytes,
					AvailBytes: d.AvailableInBytes,
					UsedBytes:  used,
				})
			}
			sort.Slice(disks, func(i, j int) bool {
				if disks[i].Mount != disks[j].Mount {
					return disks[i].Mount < disks[j].Mount
				}
				return disks[i].Path < disks[j].Path
			})
			n.Disks = disks
		}
		if total == 0 && len(st.FS.Data) > 0 {
			total, free, avail = 0, 0, 0
			for _, d := range st.FS.Data {
				total += d.TotalInBytes
				free += d.FreeInBytes
				avail += d.AvailableInBytes
			}
		}
		if total > 0 {
			n.DiskTotalBytes = total
			n.DiskAvailBytes = avail
			if free < 0 {
				free = 0
			}
			if free > total {
				free = total
			}
			n.DiskUsedBytes = total - free
		}
	}
}

func attrBool(attrs map[string]any, key string, def bool) bool {
	v, ok := attrs[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case string:
		return !strings.EqualFold(strings.TrimSpace(t), "false")
	case bool:
		return t
	default:
		return def
	}
}

// FormatBytes renders a byte counter in binary units for UI labels.
func FormatBytes(n int64) string {
	if n < 0 {
		return "-"
	}
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// FormatCount renders an integer with thousands separators.
func FormatCount(n int64) string {
	if n < 0 {
		return "-"
	}
	digits := strconv.FormatInt(n, 10)
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	first := len(digits) % 3
	if first == 0 {
		first = 3
	}
	b.WriteString(digits[:first])
	for i := first; i < len(digits); i += 3 {
		b.WriteByte(',')
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}
