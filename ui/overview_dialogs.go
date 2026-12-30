// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// shardTarget is the value a shard dialog is open for: the cat/shards row
// plus the matching index summary from the same overview snapshot.
type shardTarget struct {
	Shard    es.ShardInfo
	Index    es.IndexSummary
	HasIndex bool
}

func buildShardTarget(ov *es.Overview, sh es.ShardInfo) *shardTarget {
	t := &shardTarget{Shard: sh}
	if ov != nil {
		for _, idx := range ov.Indices {
			if idx.Name == sh.Index {
				t.Index = idx
				t.HasIndex = true
				break
			}
		}
	}
	return t
}

// shardStateLabel maps a cat/shards state to a short label.
func shardStateLabel(state string) string {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "STARTED":
		return tr("已就绪")
	case "UNASSIGNED":
		return tr("未分配")
	case "INITIALIZING":
		return tr("初始化中")
	case "RELOCATING":
		return tr("迁移中")
	case "RECOVERING":
		return tr("恢复中")
	case "":
		return "-"
	default:
		return state
	}
}

func shardStateTone(state string) string {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "STARTED":
		return "success"
	case "UNASSIGNED":
		return "danger"
	case "INITIALIZING", "RELOCATING", "RECOVERING":
		return "warning"
	default:
		return ""
	}
}

// shardReasonLabel turns an unassigned_info.reason code into a readable
// phrase; unknown codes are passed through unchanged.
func shardReasonLabel(reason string) string {
	switch strings.ToUpper(strings.TrimSpace(reason)) {
	case "":
		return ""
	case "INDEX_CREATED":
		return tr("索引新建，分片等待分配")
	case "CLUSTER_RECOVERED":
		return tr("集群恢复后等待分配")
	case "INDEX_REOPENED":
		return tr("索引重新打开后等待分配")
	case "DANGLING_INDEX_IMPORTED":
		return tr("导入悬空索引后等待分配")
	case "NEW_INDEX_RESTORED":
		return tr("从快照恢复的新索引")
	case "EXISTING_INDEX_RESTORED":
		return tr("从快照恢复的已有索引")
	case "REPLICA_ADDED":
		return tr("新增副本等待分配")
	case "ALLOCATION_FAILED":
		return tr("分配失败（达到重试上限）")
	case "NODE_LEFT":
		return tr("节点离开集群")
	case "NODE_JOINED":
		return tr("节点加入触发重新分配")
	case "REALLOCATED_REPLICA":
		return tr("副本需要重新分配")
	case "PRIMARY_FAILED":
		return tr("主分片失效")
	case "PRIMARY_RELOADED":
		return tr("主分片重新加载")
	case "REROUTE_CANCELLED":
		return tr("重路由被取消")
	case "REINITIALIZED":
		return tr("分片重新初始化")
	case "FORCED_EMPTY_PRIMARY":
		return tr("强制分配空主分片")
	case "MANUAL_ALLOCATION":
		return tr("手动分配")
	default:
		return reason
	}
}

func shardUnreadySummary(sh es.ShardInfo) string {
	if sh.UnassignedReason != "" {
		return shardReasonLabel(sh.UnassignedReason)
	}
	if sh.UnassignedDetails != "" {
		return sh.UnassignedDetails
	}
	if !sh.IsStarted() {
		return shardStateLabel(sh.State)
	}
	return "-"
}

func shardUnreadyTooltip(sh es.ShardInfo) string {
	var parts []string
	if sh.UnassignedReason != "" {
		parts = append(parts, tr("原因")+"："+shardReasonLabel(sh.UnassignedReason)+"（"+sh.UnassignedReason+"）")
	}
	if sh.UnassignedDetails != "" {
		parts = append(parts, tr("详情")+"："+sh.UnassignedDetails)
	}
	if sh.UnassignedAt != "" {
		parts = append(parts, tr("未分配时间")+"："+sh.UnassignedAt)
	}
	if sh.UnassignedFor != "" {
		parts = append(parts, tr("持续时长")+"："+sh.UnassignedFor)
	}
	if len(parts) == 0 {
		return shardStateLabel(sh.State)
	}
	return strings.Join(parts, "\n")
}

func unassignedInfoRows(sh es.ShardInfo) [][2]string {
	var rows [][2]string
	if sh.UnassignedReason != "" {
		rows = append(rows, [2]string{tr("原因"), fmt.Sprintf("%s（%s）", shardReasonLabel(sh.UnassignedReason), sh.UnassignedReason)})
	}
	if sh.UnassignedDetails != "" {
		rows = append(rows, [2]string{tr("详情"), sh.UnassignedDetails})
	}
	if sh.UnassignedAt != "" {
		rows = append(rows, [2]string{tr("未分配时间"), sh.UnassignedAt})
	}
	if sh.UnassignedFor != "" {
		rows = append(rows, [2]string{tr("持续时长"), sh.UnassignedFor})
	}
	if len(rows) == 0 && !sh.IsStarted() {
		rows = append(rows, [2]string{tr("状态"), shardStateLabel(sh.State)})
	}
	return rows
}

func canAllocateLabel(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "yes", "true":
		return tr("是（yes）")
	case "no", "false":
		return tr("否（no）")
	case "throttle", "throttled":
		return tr("被限流（throttle）")
	default:
		return v
	}
}

func canAllocateTone(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "yes", "true":
		return "success"
	case "no", "false":
		return "danger"
	case "throttle", "throttled":
		return "warning"
	default:
		return ""
	}
}

func nodeDecisionLabel(d string) string {
	switch strings.ToLower(strings.TrimSpace(d)) {
	case "yes":
		return tr("可以分配")
	case "no":
		return tr("不可分配")
	case "throttle", "throttled":
		return tr("被限流")
	case "worse_balance":
		return tr("权重较低（仅作均衡备选）")
	case "awaiting_info":
		return tr("等待节点信息")
	case "allocation_failed":
		return tr("分配失败")
	case "":
		return "-"
	default:
		return d
	}
}

func nodeDecisionTone(d string) string {
	switch strings.ToLower(strings.TrimSpace(d)) {
	case "yes":
		return "success"
	case "no", "allocation_failed":
		return "danger"
	case "throttle", "throttled", "worse_balance", "awaiting_info":
		return "warning"
	default:
		return ""
	}
}

func deciderTone(decision string) string {
	switch strings.ToUpper(strings.TrimSpace(decision)) {
	case "YES":
		return "success"
	case "NO":
		return "danger"
	case "THROTTLE":
		return "warning"
	default:
		return ""
	}
}

func pillRow(label, text, tone string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
		ui.Text(label).Style(s.Width(120), s.NoShrink(true), hintStyle)
		pill(text, tone)
	})
}

func heapUsageText(n *es.NodeInfo) string {
	if n.HeapMaxBytes <= 0 {
		return "-"
	}
	return trf("%s / %s（%s）", formatBytes(n.HeapUsedBytes), formatBytes(n.HeapMaxBytes), percent(n.HeapUsedBytes, n.HeapMaxBytes))
}

func memUsageText(n *es.NodeInfo) string {
	if n.MemTotalBytes <= 0 {
		return "-"
	}
	return trf("%s / %s（%s）", formatBytes(n.MemUsedBytes), formatBytes(n.MemTotalBytes), percent(n.MemUsedBytes, n.MemTotalBytes))
}

func cpuText(n *es.NodeInfo) string {
	var parts []string
	if n.HasCPU {
		parts = append(parts, fmt.Sprintf("%.1f%%", n.CPUPercent))
	}
	if n.CPUCores > 0 {
		parts = append(parts, trf("%d 核", n.CPUCores))
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, " · ")
}

func loadText(n *es.NodeInfo) string {
	if !n.HasLoad {
		return "-"
	}
	return fmt.Sprintf("%.2f / %.2f / %.2f", n.Load1m, n.Load5m, n.Load15m)
}

func diskText(n *es.NodeInfo) string {
	if n.DiskTotalBytes <= 0 {
		return "-"
	}
	return trf("可用 %s / 总计 %s（已用 %s）", formatBytes(n.DiskAvailBytes), formatBytes(n.DiskTotalBytes), percent(n.DiskUsedBytes, n.DiskTotalBytes))
}

func diskShortText(n *es.NodeInfo) string {
	if n.DiskTotalBytes <= 0 {
		return "-"
	}
	return fmt.Sprintf("%s / %s (%s)", formatBytes(n.DiskAvailBytes), formatBytes(n.DiskTotalBytes), percent(n.DiskUsedBytes, n.DiskTotalBytes))
}

func formatUptime(ms int64) string {
	if ms <= 0 {
		return "-"
	}
	sec := ms / 1000
	days := sec / 86400
	sec %= 86400
	hours := sec / 3600
	sec %= 3600
	mins := sec / 60
	switch {
	case days > 0:
		return trf("%d 天 %d 小时", days, hours)
	case hours > 0:
		return trf("%d 小时 %d 分钟", hours, mins)
	case mins > 0:
		return trf("%d 分钟", mins)
	default:
		return trf("%d 秒", sec)
	}
}

// connAddrFor returns the configured address of the active connection; the
// detail dialogs show it alongside the cluster-reported internal addresses.
func connAddrFor(st *state.AppState) string {
	if id := st.ActiveProfileID.Peek(); id != "" {
		if p, ok := st.Profile(id); ok {
			return p.DisplayURLs()
		}
	}
	if p, ok := st.ActiveProfilePeek(); ok {
		return p.DisplayURLs()
	}
	return ""
}

// nodeDetailDialog shows every collected parameter of one node.
func nodeDetailDialog(st *state.AppState, target *ui.Signal[*es.NodeInfo]) {
	appDialogFor(target, st, func(n *es.NodeInfo, panel ui.Element) {
		panel.Label(tr("节点详情"))
		panel.Style(dialogAboutHalfWindowStyle(640), s.Height(660), s.MaxHeight(760), s.Padding(18), s.Gap(space2))
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("节点详情")).Style(pageTitle)
			ui.Text(n.Name).Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Accent)).Selectable()
			if n.Master {
				pill("★ Master", "accent")
			}
			pill(n.RoleSummary(), "")
		})
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Selectable().Children(func() {
			ui.Column().Style(s.Gap(space3)).Children(func() {
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("节点参数")).Style(cardTitle)
					kvList([][2]string{
						{tr("连接地址"), connAddrFor(st)},
						{tr("节点名称"), dash(n.Name)},
						{tr("节点 ID"), dash(n.ID)},
						{tr("主节点"), yesNo(n.Master)},
						{tr("版本"), dash(n.Version)},
						{tr("角色"), n.RoleSummary()},
						{tr("上报主机（集群内网）"), dash(n.Host)},
						{tr("上报 IP（集群内网）"), dash(n.IP)},
						{tr("传输地址（集群内网）"), dash(n.TransportAddress)},
						{tr("堆内存使用"), heapUsageText(n)},
						{tr("内存使用"), memUsageText(n)},
						{tr("CPU 使用率"), cpuText(n)},
						{tr("系统负载"), loadText(n) + "（1m / 5m / 15m）"},
						{tr("磁盘使用"), diskText(n)},
						{tr("运行时长"), formatUptime(n.UptimeMs)},
					})
					ui.Text(tr("客户端始终通过连接地址访问集群；上报主机 / IP / 传输地址是节点在集群内部网络中的地址（K8s 场景下为 pod 内网），外部不可直连，仅用于诊断。")).Style(tiny, muted)
				})
				nodeDisksCard(n, func() int { return st.Prefs.Get().EffectiveDefaultSize() })
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("节点属性（attributes）")).Style(cardTitle)
					if len(n.Attributes) == 0 {
						ui.Text(tr("无节点属性")).Style(hintStyle)
						return
					}
					keys := slices.Sorted(maps.Keys(n.Attributes))
					ui.Column().Style(s.Gap(space1)).Children(func() {
						for _, k := range keys {
							ui.Row().Style(s.Align(s.Start), s.Gap(space2)).Children(func() {
								ui.Text(k).Style(s.Width(190), s.NoShrink(true), hintStyle)
								ui.Text(n.Attributes[k]).Style(s.Grow(1), small)
							})
						}
					})
				})
				ui.Text(tr("资源指标来自 GET _nodes/stats/jvm,os,fs（磁盘含 fs.data[] 逐盘明细）；节点基础信息来自 GET _nodes。")).Style(tiny, muted)
			})
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Button(tr("关闭")).Style(smallBtn).OnClick(func() { target.Set(nil) })
		})
	})
}

func yesNo(v bool) string {
	if v {
		return tr("是")
	}
	return tr("否")
}

// shardDetailDialog shows one shard's parameters, its unassigned info and the
// cluster's allocation explanation (why it cannot come online / whether it can
// remain or move).
func shardDetailDialog(st *state.AppState, target *ui.Signal[*shardTarget],
	loading *ui.Signal[bool], errSig *ui.Signal[string], result *ui.Signal[*es.AllocationExplanation],
	rawOpen *ui.Signal[bool], retry func(*shardTarget)) {
	appDialogFor(target, st, func(t *shardTarget, panel ui.Element) {
		sh := t.Shard
		panel.Label(tr("分片详情") + " " + sh.Key())
		panel.Style(dialogAboutHalfWindowStyle(820), s.Height(700), s.MaxHeight(800), s.Padding(18), s.Gap(space2))
		c := ui.Current()

		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("分片详情")).Style(pageTitle)
			ui.Text(trf("%s · 分片 %d", sh.Index, sh.Shard)).Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Accent)).Selectable()
			if sh.Primary {
				pill(tr("主分片"), "accent")
			} else {
				pill(tr("副本"), "")
			}
			pill(shardStateLabel(sh.State), shardStateTone(sh.State))
			if sh.UnassignedReason != "" {
				pill(shardReasonLabel(sh.UnassignedReason), "warning")
			}
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(space3)).Selectable().Children(func() {
			// Basic shard parameters.
			ui.Column().Style(cardCol).Children(func() {
				ui.Text(tr("分片参数")).Style(cardTitle)
				stateText := dash(sh.State)
				if sh.State != "" {
					stateText = fmt.Sprintf("%s（%s）", shardStateLabel(sh.State), sh.State)
				}
				node := sh.Node
				if node == "" {
					node = "<" + tr("未分配") + ">"
				}
				rows := [][2]string{
					{tr("连接地址"), connAddrFor(st)},
					{tr("索引"), sh.Index},
					{tr("分片"), itoa(sh.Shard)},
					{tr("类型"), primaryReplicaLabel(sh.Primary)},
					{tr("状态"), stateText},
					{tr("文档数"), formatExact(sh.Docs)},
					{tr("存储"), formatBytes(sh.StoreBytes)},
					{tr("节点"), node},
					{tr("上报 IP（集群内网）"), dash(sh.IP)},
					{tr("节点 ID"), dash(sh.NodeID)},
					{tr("同步 ID"), dash(sh.SyncID)},
				}
				if t.HasIndex {
					idx := t.Index
					idxStatus := tr("打开")
					if idx.IsClosed() {
						idxStatus = tr("关闭")
					}
					aliases := "-"
					if len(idx.Aliases) > 0 {
						aliases = strings.Join(idx.Aliases, ", ")
					}
					rows = append(rows,
						[2]string{tr("索引健康"), healthLabel(idx.Health)},
						[2]string{tr("索引状态"), idxStatus},
						[2]string{tr("主分片数"), itoa(idx.Pri)},
						[2]string{tr("副本数"), itoa(idx.Rep)},
						[2]string{tr("索引文档数"), trf("%s 条（已删除 %s）", formatExact(idx.DocsCount), formatExact(idx.DocsDeleted))},
						[2]string{tr("别名"), aliases},
					)
				}
				kvGrid(rows)
			})

			// Unassigned info from cat/shards.
			if infoRows := unassignedInfoRows(sh); len(infoRows) > 0 {
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("未就绪信息")).Style(cardTitle, s.TextColor(s.Palette.Warning))
					kvList(infoRows)
					ui.Text(tr("以上来自 _cat/shards 的 unassigned.* 字段；完整原因与各节点判定见下方分配诊断。")).Style(tiny, muted)
				})
			}

			// Allocation explain.
			ui.Column().Style(cardCol).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
					ui.Text(tr("分配诊断（_cluster/allocation/explain）")).Style(cardTitle)
					ui.Text("POST _cluster/allocation/explain").Style(tiny, muted)
					ui.Spacer()
					ui.Show(loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
					ui.Button(tr("重新诊断")).Style(smallBtn).Disabled(loading).OnClick(func() { retry(t) })
					ui.Show(func() bool { return result.Get() != nil }, func() {
						ui.Button(tr("复制诊断 JSON")).Style(ghostBtn).OnClick(func() {
							if exp := result.Peek(); exp != nil {
								c.WriteClipboard(exp.RawJSON)
								c.Toast(tr("已复制分配诊断 JSON"))
							}
						})
					})
				})
				ui.Show(func() bool { return loading.Get() && result.Get() == nil && errSig.Get() == "" }, func() {
					ui.Text(tr("正在获取分配诊断…")).Style(hintStyle)
				})
				errorBanner(func() string {
					msg := errSig.Get()
					if msg != "" && sh.IsStarted() {
						return msg + " · " + tr("该分片当前已就绪（STARTED）；旧版本 Elasticsearch 仅对未分配分片提供诊断。")
					}
					return msg
				})
				ui.Show(func() bool { return result.Get() != nil }, func() {
					ui.Dynamic(func() {
						exp := result.Get()
						if exp == nil {
							return
						}
						explanationView(exp, rawOpen)
					})
				})
				ui.Show(func() bool { return result.Get() == nil && !loading.Get() && errSig.Get() == "" }, func() {
					ui.Text(tr("点击“重新诊断”获取集群的分配诊断。")).Style(hintStyle)
				})
			})
		})

		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("关闭")).Style(smallBtn).OnClick(func() { target.Set(nil) })
		})
	})
}

func primaryReplicaLabel(primary bool) string {
	if primary {
		return tr("主分片")
	}
	return tr("副本")
}

func explanationView(exp *es.AllocationExplanation, rawOpen *ui.Signal[bool]) {
	ui.Column().Style(s.Gap(space2)).Children(func() {
		if exp.CurrentState != "" {
			pillRow(tr("当前状态"), exp.CurrentState, shardStateTone(strings.ToUpper(exp.CurrentState)))
		}
		if exp.CanAllocate != "" {
			pillRow(tr("是否可分配"), canAllocateLabel(exp.CanAllocate), canAllocateTone(exp.CanAllocate))
		}
		if exp.CanRemainOnCurrentNode != "" {
			pillRow(tr("能否保留在当前节点"), canAllocateLabel(exp.CanRemainOnCurrentNode), canAllocateTone(exp.CanRemainOnCurrentNode))
		}
		if exp.CanMoveToOtherNode != "" {
			pillRow(tr("能否迁移到其他节点"), canAllocateLabel(exp.CanMoveToOtherNode), canAllocateTone(exp.CanMoveToOtherNode))
		}
		if exp.CanRebalanceCluster != "" {
			pillRow(tr("能否通过均衡分配"), canAllocateLabel(exp.CanRebalanceCluster), canAllocateTone(exp.CanRebalanceCluster))
		}
		for _, text := range []string{exp.AllocateExplanation, exp.MoveExplanation, exp.RebalanceExplanation} {
			if strings.TrimSpace(text) != "" {
				ui.Text(text).Style(small, s.LineHeight(1.55))
			}
		}

		if info := exp.UnassignedInfo; info != nil {
			ui.Text(tr("未分配信息（unassigned_info）")).Style(fieldLabelStyle)
			var rows [][2]string
			if info.Reason != "" {
				rows = append(rows, [2]string{tr("原因"), fmt.Sprintf("%s（%s）", shardReasonLabel(info.Reason), info.Reason)})
			}
			if info.LastAllocationStatus != "" {
				rows = append(rows, [2]string{tr("最后分配状态"), info.LastAllocationStatus})
			}
			if info.HasAllocateAttempts {
				rows = append(rows, [2]string{tr("分配尝试次数"), itoa(info.AllocateAttempts)})
			}
			if info.Delayed {
				rows = append(rows, [2]string{tr("延迟分配"), tr("是")})
			}
			if info.At != "" {
				rows = append(rows, [2]string{tr("未分配时间"), info.At})
			}
			if info.Details != "" {
				rows = append(rows, [2]string{tr("详情"), info.Details})
			}
			if len(info.FailedAllocationAttempts) > 0 {
				rows = append(rows, [2]string{tr("失败的分配尝试"), strings.Join(info.FailedAllocationAttempts, "\n")})
			}
			if len(rows) > 0 {
				kvList(rows)
			}
		}

		ui.Text(trf("节点决策（%d 个节点）", len(exp.NodeDecisions))).Style(fieldLabelStyle)
		if len(exp.NodeDecisions) == 0 {
			ui.Text(tr("未返回节点决策信息")).Style(hintStyle)
		} else {
			yes, no, throttled, other := exp.NodeDecisionSummary()
			counts := trf("可分配 %d · 不可分配 %d · 被限流 %d", yes, no, throttled)
			if other > 0 {
				counts += " · " + trf("其他 %d", other)
			}
			ui.Text(counts).Style(hintStyle)
			ui.Column().Style(s.Gap(space2)).Children(func() {
				for _, nd := range exp.NodeDecisions {
					nd := nd
					nodeAllocationDecision(nd)
				}
			})
		}

		ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
			ui.Show(func() bool { return !rawOpen.Get() }, func() {
				ui.Button(tr("查看原始响应 JSON")).Style(ghostBtn).OnClick(func() { rawOpen.Set(true) })
			})
			ui.Show(rawOpen, func() {
				ui.Button(tr("收起原始响应 JSON")).Style(ghostBtn).OnClick(func() { rawOpen.Set(false) })
			})
		})
		ui.Show(rawOpen, func() {
			ui.Box().Style(insetBox, s.Height(220), s.Padding(0)).Children(func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(space2, space3)).Selectable().Children(func() {
					ui.Text(exp.RawJSON).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true)).Selectable()
				})
			})
		})
	})
}

func nodeAllocationDecision(nd es.NodeAllocationDecision) {
	ui.Column().Style(insetBox, s.Gap(space1)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			name := nd.NodeName
			if name == "" {
				name = nd.NodeID
			}
			ui.Text(name).Style(small, s.FontWeight(s.Medium))
			pill(nodeDecisionLabel(nd.NodeDecision), nodeDecisionTone(nd.NodeDecision))
			if nd.HasWeight {
				ui.Text(fmt.Sprintf("weight %.2f", nd.Weight)).Style(tiny, muted)
			}
		})
		if nd.Explanation != "" {
			ui.Text(nd.Explanation).Style(small, s.LineHeight(1.5))
		}
		if len(nd.Deciders) == 0 {
			ui.Text(tr("该节点没有返回分配器（deciders）说明")).Style(hintStyle)
			return
		}
		ui.Column().Style(s.Gap(space0)).Children(func() {
			for _, d := range nd.Deciders {
				d := d
				ui.Row().Style(s.Align(s.Start), s.Gap(space2)).Children(func() {
					ui.Box().Style(s.Width(68), s.NoShrink(true)).Children(func() {
						decision := d.Decision
						if decision == "" {
							decision = "-"
						}
						pill(decision, deciderTone(decision))
					})
					ui.Column().Style(s.Grow(1), s.Gap(space0)).Children(func() {
						ui.Text(d.Decider).Style(small, s.FontWeight(s.Medium), s.NoWrap(true))
						if d.Explanation != "" {
							ui.Text(d.Explanation).Style(small, muted, s.LineHeight(1.5))
						}
					})
				})
			}
		})
	})
}
