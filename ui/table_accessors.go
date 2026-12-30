// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	"mygo-esduo/es"
)

func int64Number(v int64) (float64, bool) { return float64(v), true }

func percentNumber(used, total int64) (float64, bool) {
	if total <= 0 {
		return 0, false
	}
	return float64(used) * 100 / float64(total), true
}

func indexSummaryAccessors() []tableColumnAccessor[es.IndexSummary] {
	return []tableColumnAccessor[es.IndexSummary]{
		{
			Key:   "name",
			Label: tr("索引名称"),
			Value: func(idx es.IndexSummary) string { return idx.Name },
		},
		{
			Key:   "health",
			Label: tr("健康"),
			Value: func(idx es.IndexSummary) string { return healthLabel(idx.Health) },
			FilterText: func(idx es.IndexSummary) string {
				return strings.TrimSpace(idx.Health)
			},
		},
		{
			Key:   "status",
			Label: tr("状态"),
			Value: func(idx es.IndexSummary) string {
				if idx.IsClosed() {
					return tr("关闭")
				}
				return tr("打开")
			},
			FilterText: func(idx es.IndexSummary) string { return idx.Status },
		},
		{
			Key:    "pri",
			Label:  tr("主分片"),
			Value:  func(idx es.IndexSummary) string { return strconv.Itoa(idx.Pri) },
			Number: func(idx es.IndexSummary) (float64, bool) { return float64(idx.Pri), true },
		},
		{
			Key:    "rep",
			Label:  tr("副本"),
			Value:  func(idx es.IndexSummary) string { return strconv.Itoa(idx.Rep) },
			Number: func(idx es.IndexSummary) (float64, bool) { return float64(idx.Rep), true },
		},
		{
			Key:    "docs",
			Label:  tr("文档数"),
			Value:  func(idx es.IndexSummary) string { return formatExact(idx.DocsCount) },
			Number: func(idx es.IndexSummary) (float64, bool) { return int64Number(idx.DocsCount) },
		},
		{
			Key:    "deleted",
			Label:  tr("已删除文档"),
			Value:  func(idx es.IndexSummary) string { return formatExact(idx.DocsDeleted) },
			Number: func(idx es.IndexSummary) (float64, bool) { return int64Number(idx.DocsDeleted) },
		},
		{
			Key:    "store",
			Label:  tr("总存储"),
			Value:  func(idx es.IndexSummary) string { return formatBytes(idx.StoreSizeBytes) },
			Number: func(idx es.IndexSummary) (float64, bool) { return int64Number(idx.StoreSizeBytes) },
		},
		{
			Key:    "pri_store",
			Label:  tr("主分片存储"),
			Value:  func(idx es.IndexSummary) string { return formatBytes(idx.NonReplicaStoreSizeBytes()) },
			Number: func(idx es.IndexSummary) (float64, bool) { return int64Number(idx.NonReplicaStoreSizeBytes()) },
		},
		{
			Key:    "replica_store",
			Label:  tr("副本存储"),
			Value:  func(idx es.IndexSummary) string { return formatBytes(idx.ReplicaStoreSizeBytes()) },
			Number: func(idx es.IndexSummary) (float64, bool) { return int64Number(idx.ReplicaStoreSizeBytes()) },
		},
		{
			Key:        "aliases",
			Label:      tr("别名"),
			Value:      func(idx es.IndexSummary) string { return strings.Join(idx.Aliases, ", ") },
			FilterText: func(idx es.IndexSummary) string { return strings.Join(idx.Aliases, " ") },
		},
	}
}

func indexPreviewAccessors() []tableColumnAccessor[es.IndexSummary] {
	return pickTableColumns(indexSummaryAccessors(), "name", "health", "status", "pri", "rep", "docs", "pri_store", "replica_store", "aliases")
}

func nodeAccessorsForAddr(connAddr string) []tableColumnAccessor[es.NodeInfo] {
	return []tableColumnAccessor[es.NodeInfo]{
		{
			Key:   "master",
			Label: tr("主节点"),
			Value: func(n es.NodeInfo) string {
				if n.Master {
					return "★ Master"
				}
				return "-"
			},
			FilterText: func(n es.NodeInfo) string {
				if n.Master {
					return "master true"
				}
				return "false"
			},
		},
		{
			Key:   "name",
			Label: tr("名称"),
			Value: func(n es.NodeInfo) string { return n.Name },
		},
		{
			Key:   "addr",
			Label: tr("连接地址"),
			Value: func(es.NodeInfo) string { return dash(connAddr) },
		},
		{
			Key:        "roles",
			Label:      tr("角色"),
			Value:      func(n es.NodeInfo) string { return n.RoleSummary() },
			FilterText: func(n es.NodeInfo) string { return strings.Join(n.Roles, " ") },
		},
		{
			Key:    "heap",
			Label:  tr("堆内存"),
			Value:  func(n es.NodeInfo) string { nn := n; return heapUsageText(&nn) },
			Number: func(n es.NodeInfo) (float64, bool) { return percentNumber(n.HeapUsedBytes, n.HeapMaxBytes) },
		},
		{
			Key:    "mem",
			Label:  tr("内存"),
			Value:  func(n es.NodeInfo) string { nn := n; return memUsageText(&nn) },
			Number: func(n es.NodeInfo) (float64, bool) { return percentNumber(n.MemUsedBytes, n.MemTotalBytes) },
		},
		{
			Key:   "cpu",
			Label: tr("CPU"),
			Value: func(n es.NodeInfo) string { nn := n; return cpuText(&nn) },
			Number: func(n es.NodeInfo) (float64, bool) {
				if !n.HasCPU {
					return 0, false
				}
				return n.CPUPercent, true
			},
		},
		{
			Key:   "load",
			Label: tr("负载"),
			Value: func(n es.NodeInfo) string { nn := n; return loadText(&nn) },
			Number: func(n es.NodeInfo) (float64, bool) {
				if !n.HasLoad {
					return 0, false
				}
				return n.Load1m, true
			},
		},
		{
			Key:    "disk",
			Label:  tr("磁盘"),
			Value:  func(n es.NodeInfo) string { nn := n; return diskShortText(&nn) },
			Number: func(n es.NodeInfo) (float64, bool) { return percentNumber(n.DiskUsedBytes, n.DiskTotalBytes) },
		},
		{
			Key:    "uptime",
			Label:  tr("运行时长"),
			Value:  func(n es.NodeInfo) string { return formatUptime(n.UptimeMs) },
			Number: func(n es.NodeInfo) (float64, bool) { return int64Number(n.UptimeMs) },
		},
	}
}

func diskColumnAccessors[T any](
	get func(T) (path, mount, typ string, total, used, avail int64),
) []tableColumnAccessor[T] {
	return []tableColumnAccessor[T]{
		{
			Key:   "path",
			Label: tr("路径"),
			Value: func(row T) string {
				path, _, _, _, _, _ := get(row)
				if strings.TrimSpace(path) == "" {
					return "-"
				}
				return path
			},
		},
		{
			Key:   "mount",
			Label: tr("挂载点"),
			Value: func(row T) string {
				_, mount, _, _, _, _ := get(row)
				if strings.TrimSpace(mount) == "" {
					return "-"
				}
				return mount
			},
		},
		{
			Key:   "type",
			Label: tr("类型"),
			Value: func(row T) string {
				_, _, typ, _, _, _ := get(row)
				return dash(typ)
			},
		},
		{
			Key:    "total",
			Label:  tr("总容量"),
			Value:  func(row T) string { _, _, _, total, _, _ := get(row); return formatBytes(total) },
			Number: func(row T) (float64, bool) { _, _, _, total, _, _ := get(row); return int64Number(total) },
		},
		{
			Key:    "used",
			Label:  tr("已用"),
			Value:  func(row T) string { _, _, _, _, used, _ := get(row); return formatBytes(used) },
			Number: func(row T) (float64, bool) { _, _, _, _, used, _ := get(row); return int64Number(used) },
		},
		{
			Key:    "avail",
			Label:  tr("可用"),
			Value:  func(row T) string { _, _, _, _, _, avail := get(row); return formatBytes(avail) },
			Number: func(row T) (float64, bool) { _, _, _, _, _, avail := get(row); return int64Number(avail) },
		},
		{
			Key:   "usage",
			Label: tr("使用率"),
			Value: func(row T) string { _, _, _, total, used, _ := get(row); return percent(used, total) },
			Number: func(row T) (float64, bool) {
				_, _, _, total, used, _ := get(row)
				return percentNumber(used, total)
			},
		},
	}
}

func nodeDiskAccessors() []tableColumnAccessor[es.DiskInfo] {
	return diskColumnAccessors(func(d es.DiskInfo) (string, string, string, int64, int64, int64) {
		return diskPathText(d), diskMountText(d), d.Type, d.TotalBytes, d.UsedBytes, d.AvailBytes
	})
}

func clusterDiskAccessors() []tableColumnAccessor[clusterDiskRow] {
	base := diskColumnAccessors(func(r clusterDiskRow) (string, string, string, int64, int64, int64) {
		return r.PathText, r.MountText, r.Type, r.Total, r.Used, r.Avail
	})
	for i := range base {
		if base[i].Key == "path" {
			base[i].Label = tr("磁盘路径")
		}
	}
	nodeCol := tableColumnAccessor[clusterDiskRow]{
		Key:        "node",
		Label:      tr("节点"),
		Value:      func(r clusterDiskRow) string { return dash(r.NodeName) },
		FilterText: func(r clusterDiskRow) string { return r.NodeID },
	}
	return append([]tableColumnAccessor[clusterDiskRow]{nodeCol}, base...)
}

func shardAccessors(connAddr string, location func(es.ShardInfo) string, includeDuration bool) []tableColumnAccessor[es.ShardInfo] {
	cols := []tableColumnAccessor[es.ShardInfo]{
		{
			Key:   "index",
			Label: tr("索引"),
			Value: func(sh es.ShardInfo) string { return sh.Index },
		},
		{
			Key:    "shard",
			Label:  tr("分片"),
			Value:  func(sh es.ShardInfo) string { return strconv.Itoa(sh.Shard) },
			Number: func(sh es.ShardInfo) (float64, bool) { return float64(sh.Shard), true },
		},
		{
			Key:   "type",
			Label: tr("类型"),
			Value: func(sh es.ShardInfo) string {
				if sh.Primary {
					return tr("主分片")
				}
				return tr("副本")
			},
			FilterText: func(sh es.ShardInfo) string {
				if sh.Primary {
					return "primary p 主分片"
				}
				return "replica r 副本"
			},
		},
		{
			Key:   "state",
			Label: tr("状态"),
			Value: func(sh es.ShardInfo) string { return shardStateLabel(sh.State) },
			FilterText: func(sh es.ShardInfo) string {
				return strings.TrimSpace(sh.State)
			},
		},
		{
			Key:    "docs",
			Label:  tr("文档数"),
			Value:  func(sh es.ShardInfo) string { return formatExact(sh.Docs) },
			Number: func(sh es.ShardInfo) (float64, bool) { return int64Number(sh.Docs) },
		},
		{
			Key:    "store",
			Label:  tr("存储"),
			Value:  func(sh es.ShardInfo) string { return formatBytes(sh.StoreBytes) },
			Number: func(sh es.ShardInfo) (float64, bool) { return int64Number(sh.StoreBytes) },
		},
		{
			Key:   "unready",
			Label: tr("未就绪原因"),
			Value: func(sh es.ShardInfo) string { return shardUnreadySummary(sh) },
			FilterText: func(sh es.ShardInfo) string {
				return sh.UnassignedReason + " " + sh.UnassignedDetails
			},
		},
		{
			Key:    "duration",
			Label:  tr("持续时长"),
			Value:  func(sh es.ShardInfo) string { return dash(sh.UnassignedFor) },
			Number: func(sh es.ShardInfo) (float64, bool) { return parseDurationSeconds(sh.UnassignedFor) },
		},
		{
			Key:   "node",
			Label: tr("节点"),
			Value: func(sh es.ShardInfo) string {
				if sh.Node == "" {
					return "<" + tr("未分配") + ">"
				}
				return sh.Node
			},
			FilterText: func(sh es.ShardInfo) string { return sh.NodeID + " " + sh.IP },
		},
		{
			Key:   "addr",
			Label: tr("连接地址"),
			Value: func(es.ShardInfo) string { return dash(connAddr) },
		},
		{
			Key:   "location",
			Label: tr("磁盘位置"),
			Value: func(sh es.ShardInfo) string {
				if location == nil {
					return "-"
				}
				return location(sh)
			},
		},
	}
	if !includeDuration {
		cols = removeAccessorKeys(cols, "duration")
	}
	return cols
}

func removeAccessorKeys[T any](cols []tableColumnAccessor[T], keys ...string) []tableColumnAccessor[T] {
	out := make([]tableColumnAccessor[T], 0, len(cols))
	for _, col := range cols {
		keep := true
		for _, key := range keys {
			if col.Key == key {
				keep = false
				break
			}
		}
		if keep {
			out = append(out, col)
		}
	}
	return out
}

func parseDurationSeconds(v string) (float64, bool) {
	v = strings.TrimSpace(v)
	if v == "" || v == "-" {
		return 0, false
	}
	unit := v[len(v)-1]
	num, err := strconv.ParseFloat(strings.TrimSuffix(v, string(unit)), 64)
	if err != nil {
		return 0, false
	}
	switch unit {
	case 's':
		return num, true
	case 'm':
		return num * 60, true
	case 'h':
		return num * 3600, true
	case 'd':
		return num * 86400, true
	default:
		return num, true
	}
}

func shardDistributionAccessors(indices []string) []tableColumnAccessor[shardDistRow] {
	cols := []tableColumnAccessor[shardDistRow]{
		{
			Key:   "node",
			Label: tr("节点"),
			Value: func(r shardDistRow) string { return r.Name },
		},
		{
			Key:    "primaries",
			Label:  tr("主分片"),
			Value:  func(r shardDistRow) string { return strconv.Itoa(r.Primaries) },
			Number: func(r shardDistRow) (float64, bool) { return float64(r.Primaries), true },
		},
		{
			Key:    "replicas",
			Label:  tr("副本"),
			Value:  func(r shardDistRow) string { return strconv.Itoa(r.Replicas) },
			Number: func(r shardDistRow) (float64, bool) { return float64(r.Replicas), true },
		},
		{
			Key:    "total",
			Label:  tr("合计"),
			Value:  func(r shardDistRow) string { return strconv.Itoa(r.Primaries + r.Replicas) },
			Number: func(r shardDistRow) (float64, bool) { return float64(r.Primaries + r.Replicas), true },
		},
	}
	for _, idx := range indices {
		idx := idx
		cols = append(cols, tableColumnAccessor[shardDistRow]{
			Key:   "idx:" + idx,
			Label: idx,
			Value: func(r shardDistRow) string {
				return shardDistributionCellText(r.ByIndex[idx])
			},
			Number: func(r shardDistRow) (float64, bool) {
				return float64(len(r.ByIndex[idx])), true
			},
		})
	}
	return cols
}

func shardDistributionCellText(shards []es.ShardInfo) string {
	if len(shards) == 0 {
		return "-"
	}
	parts := make([]string, 0, len(shards))
	for _, sh := range shards {
		kind := "r"
		if sh.Primary {
			kind = "p"
		}
		parts = append(parts, fmt.Sprintf("%s%d %s", kind, sh.Shard, sh.State))
	}
	return strings.Join(parts, ", ")
}

func analyzeTokenAccessors() []tableColumnAccessor[es.AnalyzeToken] {
	return []tableColumnAccessor[es.AnalyzeToken]{
		{
			Key:    "position",
			Label:  tr("位置"),
			Value:  func(t es.AnalyzeToken) string { return strconv.Itoa(t.Position) },
			Number: func(t es.AnalyzeToken) (float64, bool) { return float64(t.Position), true },
		},
		{
			Key:   "token",
			Label: tr("Token"),
			Value: func(t es.AnalyzeToken) string { return t.Token },
		},
		{
			Key:   "type",
			Label: tr("类型"),
			Value: func(t es.AnalyzeToken) string { return t.Type },
		},
		{
			Key:    "start",
			Label:  tr("起始偏移"),
			Value:  func(t es.AnalyzeToken) string { return strconv.Itoa(t.StartOffset) },
			Number: func(t es.AnalyzeToken) (float64, bool) { return float64(t.StartOffset), true },
		},
		{
			Key:    "end",
			Label:  tr("结束偏移"),
			Value:  func(t es.AnalyzeToken) string { return strconv.Itoa(t.EndOffset) },
			Number: func(t es.AnalyzeToken) (float64, bool) { return float64(t.EndOffset), true },
		},
	}
}

func rawResponseAccessors(columns []string) []tableColumnAccessor[rawTableRow] {
	out := make([]tableColumnAccessor[rawTableRow], 0, len(columns))
	for i, col := range columns {
		idx := i
		name := col
		out = append(out, tableColumnAccessor[rawTableRow]{
			Key:   name,
			Label: tr(name),
			Value: func(r rawTableRow) string {
				if idx < len(r.Cells) {
					return r.Cells[idx]
				}
				return ""
			},
		})
	}
	return out
}

func detailFieldAccessors() []tableColumnAccessor[detailField] {
	return []tableColumnAccessor[detailField]{
		{
			Key:   "name",
			Label: tr("字段"),
			Value: func(f detailField) string { return f.Name },
		},
		{
			Key:   "value",
			Label: tr("值"),
			Value: func(f detailField) string { return f.Value },
		},
	}
}
