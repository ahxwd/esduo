// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"maps"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// OverviewView renders the cluster overview: cluster health, cluster info,
// unready shards, nodes with resource stats, per-disk usage, shard
// distribution across nodes, the full shard list, an index preview and
// aliases. Clicking a shard opens its parameters plus the allocation explain
// diagnosis; clicking a node opens all its parameters.
func OverviewView(st *state.AppState, tab state.WorkspaceTab) {
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("连接配置已被删除")).Style(hintStyle)
		})
		return
	}
	rt := st.Runtime(p.ID)
	c := ui.Current()

	filter := ui.NewSignal("")
	onlyUnready := ui.NewSignal(false)
	indexFilter := ui.NewSignal("")
	unreadyShardQuery := newTableQueryState()
	nodesQuery := newTableQueryState()
	disksQuery := newTableQueryState()
	shardDistQuery := newTableQueryState()
	allShardsQuery := newTableQueryState()
	indicesPreviewQuery := newTableQueryState()
	collapsedCards := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	selectedShard := ui.NewSignal("")
	explainTarget := ui.NewSignal[*shardTarget](nil)
	explainLoading := ui.NewSignal(false)
	explainErr := ui.NewSignal("")
	explainResult := ui.NewSignal[*es.AllocationExplanation](nil)
	explainRawOpen := ui.NewSignal(false)
	explainSeq := 0

	startExplain := func(t *shardTarget) {
		if t == nil {
			return
		}
		explainSeq++
		seq := explainSeq
		explainErr.Set("")
		explainResult.Set(nil)
		explainRawOpen.Set(false)
		explainLoading.Set(true)
		st.ExplainShardAllocation(c, p.ID, es.ShardRef{Index: t.Shard.Index, Shard: t.Shard.Shard, Primary: t.Shard.Primary},
			func(exp *es.AllocationExplanation, err error) {
				if seq != explainSeq || explainTarget.Peek() == nil {
					return
				}
				explainLoading.Set(false)
				if err != nil {
					explainErr.Set(err.Error())
					return
				}
				explainResult.Set(exp)
			})
	}
	openShard := func(sh es.ShardInfo) {
		if cur := explainTarget.Peek(); cur != nil && cur.Shard.Key() == sh.Key() {
			selectedShard.Set(sh.Key())
			return
		}
		t := buildShardTarget(rt.Overview.Peek(), sh)
		explainTarget.Set(t)
		selectedShard.Set(sh.Key())
		startExplain(t)
	}
	ui.Watch(selectedShard.Get, func(key, _ string) {
		if key == "" {
			return
		}
		ov := rt.Overview.Peek()
		if ov == nil {
			return
		}
		for _, sh := range ov.Shards {
			if sh.Key() == key {
				openShard(sh)
				return
			}
		}
	})
	ui.Watch(explainTarget.Get, func(v, prev *shardTarget) {
		if v == nil && prev != nil {
			explainSeq++
			explainLoading.Set(false)
			selectedShard.Set("")
		}
	})

	nodeTarget := ui.NewSignal[*es.NodeInfo](nil)
	selectedNode := ui.NewSignal("")
	openNode := func(n es.NodeInfo) {
		selectedNode.Set(n.ID)
		if cur := nodeTarget.Peek(); cur == nil || cur.ID != n.ID {
			cp := n
			nodeTarget.Set(&cp)
		}
	}
	ui.Watch(selectedNode.Get, func(id, _ string) {
		if id == "" {
			return
		}
		ov := rt.Overview.Peek()
		if ov == nil {
			return
		}
		for i := range ov.Nodes {
			if ov.Nodes[i].ID == id {
				openNode(ov.Nodes[i])
				return
			}
		}
	})
	ui.Watch(nodeTarget.Get, func(v, prev *es.NodeInfo) {
		if v == nil && prev != nil {
			selectedNode.Set("")
		}
	})

	allShards := ui.NewMemoFunc(func() []es.ShardInfo {
		ov := rt.Overview.Get()
		if ov == nil {
			return nil
		}
		q := strings.ToLower(strings.TrimSpace(filter.Get()))
		only := onlyUnready.Get()
		out := make([]es.ShardInfo, 0, len(ov.Shards))
		for _, sh := range ov.Shards {
			if only && sh.IsStarted() {
				continue
			}
			if q != "" && !shardMatches(sh, q) {
				continue
			}
			out = append(out, sh)
		}
		return out
	}, nil)

	unreadyShards := ui.NewMemoFunc(func() []es.ShardInfo {
		ov := rt.Overview.Get()
		if ov == nil {
			return nil
		}
		var out []es.ShardInfo
		for _, sh := range ov.Shards {
			if !sh.IsStarted() {
				out = append(out, sh)
			}
		}
		return out
	}, nil)

	shardStats := ui.NewMemoFunc(func() string {
		ov := rt.Overview.Get()
		if ov == nil {
			return ""
		}
		ready := 0
		for _, sh := range ov.Shards {
			if sh.IsStarted() {
				ready++
			}
		}
		return trf("共 %d 个分片 · 已就绪 %d · 未就绪 %d", len(ov.Shards), ready, len(ov.Shards)-ready)
	}, nil)

	pageSize := func() int { return st.Prefs.Get().EffectiveDefaultSize() }
	ui.Column().Style(fillCol).Children(func() {
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tr("集群概览")).Style(pageTitle)
			ui.Text(p.Name).Style(small, muted)
			ui.Dynamic(func() {
				h := rt.Health.Get()
				if h == nil {
					return
				}
				pill(healthLabel(h.Status), healthTone(h.Status))
				ui.Text(trf("%s · %d 节点 / %d 数据节点", h.ClusterName, h.NumberOfNodes, h.NumberOfDataNodes)).Style(hintStyle)
			})
			ui.Spacer()
			ui.Show(rt.OverviewLoading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Dynamic(func() {
				ov := rt.Overview.Get()
				if ov == nil || ov.FetchedAt.IsZero() {
					return
				}
				ui.Text(tr("最近采集 ") + ov.FetchedAt.Format("15:04:05")).Style(hintStyle)
			})
			ui.Button(tr("刷新")).Style(smallBtn).Disabled(rt.OverviewLoading).PopoverMenuButton(func(m *ui.Menu) {
				m.Item(tr("刷新集群概览")).OnClick(func() { st.RefreshOverview(ui.Current(), p.ID) })
				m.Item(tr("仅刷新集群健康")).OnClick(func() { st.RefreshHealth(ui.Current(), p.ID) })
			})
			ui.Button(tr("索引管理")).Style(smallBtn).OnClick(func() {
				st.SetActiveProfile(ui.Current(), p.ID)
				st.OpenIndicesTab(ui.Current())
			})
		})

		ui.Box().Style(s.Padding(space2, space4, 0, space4)).Children(func() {
			errorBanner(func() string { return rt.OverviewError.Get() })
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(space3, space4), s.Gap(space3)).Children(func() {
			ui.Show(func() bool { return rt.Overview.Get() == nil && rt.OverviewLoading.Get() }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(space4, 0)).Children(func() {
					ui.Spinner().Style(s.Width(16), s.Height(16))
					ui.Text(tr("正在加载集群信息…")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return rt.Overview.Get() == nil && !rt.OverviewLoading.Get() }, func() {
				ui.Text(tr("暂无集群数据，点击右上角“刷新”重新加载。")).Style(hintStyle)
			})
			ui.Show(func() bool { return rt.Overview.Get() != nil }, func() {
				ui.Dynamic(func() {
					ov := rt.Overview.Get()
					if ov == nil {
						return
					}
					healthCard(st, ov, filter, onlyUnready, collapsedCards)
					// connAddr is the user-configured address of this
					// connection; UI shows it wherever ES would otherwise
					// leak pod-internal addresses (node host/IP, shard IP).
					connAddr := p.DisplayURLs()
					clusterInfoCard(ov, rt.Info.Get(), connAddr)
					unassignedShardsCard(unreadyShards, selectedShard, openShard, connAddr, unreadyShardQuery, pageSize)
					nodesCard(ov.Nodes, selectedNode, openNode, connAddr, collapsedCards, nodesQuery, pageSize)
					disksCard(ov.Nodes, collapsedCards, disksQuery, pageSize)
					shardDistributionCard(ov, openShard, collapsedCards, shardDistQuery, pageSize)
					allShardsCard(allShards, shardStats, filter, onlyUnready, selectedShard, openShard, connAddr, collapsedCards, allShardsQuery, pageSize)
					indicesPreviewCard(st, ov, p.ID, indexFilter, collapsedCards, indicesPreviewQuery)
					aliasesCard(ov.Aliases, collapsedCards, pageSize)
				})
			})
		})
	})

	nodeDetailDialog(st, nodeTarget)
	shardDetailDialog(st, explainTarget, explainLoading, explainErr, explainResult, explainRawOpen, startExplain)
}

// shardMatches reports whether a shard matches the lowercase filter text.
// It matches index, node, node ID, IP, state, type and unassigned reason.
func shardMatches(sh es.ShardInfo, q string) bool {
	fields := []string{
		sh.Index, sh.Node, sh.NodeID, sh.IP, sh.State, sh.UnassignedReason,
		sh.UnassignedDetails, sh.UnassignedFor, sh.UnassignedAt,
		shardStateLabel(sh.State), shardReasonLabel(sh.UnassignedReason),
	}
	if sh.Primary {
		fields = append(fields, "p", "primary", tr("主分片"))
	} else {
		fields = append(fields, "r", "replica", tr("副本"))
	}
	for _, f := range fields {
		if f != "" && strings.Contains(strings.ToLower(f), q) {
			return true
		}
	}
	return false
}

func kvGrid(rows [][2]string) {
	half := (len(rows) + 1) / 2
	col := func(part [][2]string) {
		ui.Column().Style(s.Grow(1), s.MinWidth(300), s.Gap(space1)).Children(func() {
			for _, r := range part {
				kvRow(r[0], r[1])
			}
		})
	}
	ui.Row().Style(s.Gap(space4), s.Wrap(true)).Children(func() {
		col(rows[:half])
		col(rows[half:])
	})
}

func kvList(rows [][2]string) {
	ui.Column().Style(s.Gap(space1)).Children(func() {
		for _, r := range rows {
			kvRow(r[0], r[1])
		}
	})
}

func dash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}

func statTile(label, value, tone string) {
	ui.Column().Style(
		s.Gap(space0), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Background),
		s.MinWidth(116),
	).Children(func() {
		ui.Text(label).Style(tiny, muted)
		if tone != "" {
			ui.Text(value).Style(pageTitle, s.TextColor(toneColor(tone)))
		} else {
			ui.Text(value).Style(pageTitle)
		}
	})
}

// statTileAction renders a stat tile that is clickable: it shows a trailing
// arrow, keyboard focus and pointer feedback, and runs onClick to filter or
// navigate.
func statTileAction(label, value, tone, accessible string, onClick func()) {
	ui.Column().Style(
		s.Gap(space0), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Background),
		s.MinWidth(116), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Focused(s.Shadow(s.BoxShadow{Blur: 6, Color: s.Palette.Accent.Alpha(0.35)})),
	).Label(accessible).OnClick(onClick).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
			ui.Text(label).Style(tiny, muted)
			ui.Text("›").Style(tiny, muted)
		})
		if tone != "" {
			ui.Text(value).Style(pageTitle, s.TextColor(toneColor(tone)))
		} else {
			ui.Text(value).Style(pageTitle)
		}
	})
}

// cardExpanded reports whether a collapsible overview card is open.
func cardExpanded(collapsed *ui.Signal[map[string]bool], key string) bool {
	return !collapsed.Get()[key]
}

// cardToggleBtn renders the compact 22px chevron shared by collapsible cards.
func cardToggleBtn(collapsed *ui.Signal[map[string]bool], key, label, tooltip string) {
	style := s.Of(
		sidebarIconBtn, s.Width(treeRowHeight), s.Height(treeRowHeight),
		s.MinWidth(treeRowHeight), s.MinHeight(treeRowHeight), s.Padding(0),
	)
	ui.Button("").Label(label).Tooltip(tooltip).Style(style).OnClick(func() {
		collapsed.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[key] = !cp[key]
			return cp
		})
	}).Children(func() {
		ui.Show(func() bool { return cardExpanded(collapsed, key) }, func() {
			ui.Icon(iconChevronDown).Style(s.Width(iconSm), s.Height(iconSm))
		}, func() {
			ui.Icon(iconChevronRight).Style(s.Width(iconSm), s.Height(iconSm))
		})
	})
}

// anomalyChip renders one clickable diagnostic counter in the health card.
func anomalyChip(label, accessibleLabel, tone string, onClick func()) {
	style := s.Of(
		clickRow, s.Padding(space0, space2), s.Gap(space1), s.NoShrink(true),
		s.Background(toneColor(tone).Alpha(0.10)),
	)
	ui.Row().Style(style).Label(accessibleLabel).OnClick(onClick).Children(func() {
		toneDot(tone)
		ui.Text(label).Style(tiny, s.FontWeight(s.Medium), s.NoWrap(true))
	})
}

func healthCard(st *state.AppState, ov *es.Overview, filter *ui.Signal[string], onlyUnready *ui.Signal[bool], collapsed *ui.Signal[map[string]bool]) {
	h := ov.Health
	applyFilterState := func(f string, unready bool) {
		if filter.Peek() == f && onlyUnready.Peek() == unready {
			filter.Set("")
			onlyUnready.Set(false)
			return
		}
		collapsed.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp["shards"] = false
			return cp
		})
		onlyUnready.Set(unready)
		filter.Set(f)
	}
	applyFilter := func(f string) { applyFilterState(f, true) }
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("集群健康")).Style(cardTitle)
			pill(healthLabel(h.Status), healthTone(h.Status))
			ui.Text(trf("集群 %s", h.ClusterName)).Style(hintStyle)
			if h.TimedOut {
				pill(tr("查询超时"), "warning")
			}
		})
		ui.Row().Style(s.Gap(space2), s.Wrap(true)).Children(func() {
			tone := healthTone(h.Status)
			if tone == "" {
				tone = "accent"
			}
			statTile(tr("健康状态"), healthLabel(h.Status), tone)
			statTile(tr("节点"), trf("%d / %d 数据节点", h.NumberOfNodes, h.NumberOfDataNodes), "")
			statTileAction(tr("活跃分片"), trf("%d", h.ActiveShards), "success", tr("筛选活跃分片"), func() {
				applyFilterState("STARTED", false)
			})
			statTile(tr("活跃主分片"), trf("%d", h.ActivePrimaryShards), "")
			if h.UnassignedShards > 0 {
				statTileAction(tr("未分配分片"), trf("%d", h.UnassignedShards), "warning", tr("筛选未分配分片"), func() {
					applyFilter("UNASSIGNED")
				})
			} else {
				statTile(tr("未分配分片"), trf("%d", h.UnassignedShards), "")
			}
			if h.InitializingShards+h.RelocatingShards > 0 {
				initFilter := "INITIALIZING"
				if h.InitializingShards == 0 && h.RelocatingShards > 0 {
					initFilter = "RELOCATING"
				}
				statTileAction(tr("初始化 / 迁移中"), trf("%d / %d", h.InitializingShards, h.RelocatingShards), "warning", tr("筛选初始化或迁移中分片"), func() {
					applyFilter(initFilter)
				})
			} else {
				statTile(tr("初始化 / 迁移中"), trf("%d / %d", h.InitializingShards, h.RelocatingShards), "")
			}
			statTileAction(tr("活跃分片百分比"), fmt.Sprintf("%.1f%%", h.ActiveShardsPercentAsNumber), "", tr("筛选活跃分片"), func() {
				applyFilterState("STARTED", false)
			})
		})
		if h.UnassignedShards+h.InitializingShards+h.RelocatingShards+h.DelayedUnassignedShards == 0 {
			ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
				toneDot("success")
				ui.Text(tr("无异常")).Style(tiny, muted)
			})
			return
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			if h.UnassignedShards > 0 {
				anomalyChip(trf("未分配 %d", h.UnassignedShards), tr("筛选未分配分片"), "warning", func() {
					applyFilter("UNASSIGNED")
				})
			}
			if h.InitializingShards > 0 {
				anomalyChip(trf("初始化 %d", h.InitializingShards), tr("筛选初始化分片"), "warning", func() {
					applyFilter("INITIALIZING")
				})
			}
			if h.RelocatingShards > 0 {
				anomalyChip(trf("迁移中 %d", h.RelocatingShards), tr("筛选迁移中分片"), "warning", func() {
					applyFilter("RELOCATING")
				})
			}
			if h.DelayedUnassignedShards > 0 {
				anomalyChip(trf("延迟未分配 %d", h.DelayedUnassignedShards), tr("筛选延迟未分配分片"), "warning", func() {
					applyFilter("UNASSIGNED")
				})
			}
			ui.Text(tr("点击计数筛选下方分片表")).Style(tiny, muted)
		})
	})
}

func toneIf(cond bool, tone string) string {
	if cond {
		return tone
	}
	return ""
}

// clusterInfoCard shows the cluster identity and aggregate counters, the
// information es-head keeps in its header and info navigation.
func clusterInfoCard(ov *es.Overview, info *es.Info, connAddr string) {
	h := ov.Health
	openIdx, closedIdx := 0, 0
	var docs, deleted, store, priStore, replicaStore int64
	for _, idx := range ov.Indices {
		docs += idx.DocsCount
		deleted += idx.DocsDeleted
		store += idx.StoreSizeBytes
		priStore += idx.NonReplicaStoreSizeBytes()
		replicaStore += idx.ReplicaStoreSizeBytes()
		if idx.IsClosed() {
			closedIdx++
		} else {
			openIdx++
		}
	}
	var masters []string
	for _, n := range ov.Nodes {
		if n.Master {
			masters = append(masters, n.Name)
		}
	}
	masterText := "-"
	if len(masters) > 0 {
		masterText = strings.Join(masters, ", ")
	}
	version := "-"
	uuid := "-"
	if info != nil {
		if v := strings.TrimSpace(info.Version); v != "" {
			version = v
		}
		if info.Distribution != "" {
			version += " (" + info.Distribution + ")"
		}
		if info.LuceneVersion != "" {
			version += " · Lucene " + info.LuceneVersion
		}
		if info.ClusterUUID != "" {
			uuid = info.ClusterUUID
		}
	}
	primaries, replicas, started := 0, 0, 0
	for _, sh := range ov.Shards {
		if sh.Primary {
			primaries++
		} else {
			replicas++
		}
		if sh.IsStarted() {
			started++
		}
	}
	shardsText := "-"
	if len(ov.Shards) > 0 {
		shardsText = trf("%d 个分片（已就绪 %d · 主分片 %d · 副本 %d）", len(ov.Shards), started, primaries, replicas)
	}

	rows := [][2]string{
		{tr("连接地址"), dash(connAddr)},
		{tr("集群名称"), dash(h.ClusterName)},
		{tr("集群 UUID"), uuid},
		{tr("版本"), version},
		{tr("主节点"), masterText},
		{tr("节点"), trf("%d 个节点 · %d 个数据节点", h.NumberOfNodes, h.NumberOfDataNodes)},
		{tr("索引"), trf("%d 个索引（%d 打开 / %d 关闭）", len(ov.Indices), openIdx, closedIdx)},
		{tr("分片"), shardsText},
		{tr("文档"), trf("%s 条文档 · 已删除 %s", formatExact(docs), formatExact(deleted))},
		{tr("存储"), trf("总存储 %s · 主分片存储 %s · 副本存储 %s", formatBytes(store), formatBytes(priStore), formatBytes(replicaStore))},
		{tr("抓取时间"), ov.FetchedAt.Format("2006-01-02 15:04:05")},
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("集群信息")).Style(cardTitle)
			ui.Text(tr("数据来自 _cluster/health · _nodes/stats · _cat/indices · _cat/shards · _cat/aliases")).Style(hintStyle, s.SingleLine(true))
		})
		kvGrid(rows)
	})
}

func nodesCard(nodes []es.NodeInfo, selected *ui.Signal[string], open func(es.NodeInfo), connAddr string,
	collapsed *ui.Signal[map[string]bool], query *tableQueryState, pageSize func() int) {
	accessors := nodeAccessorsForAddr(connAddr)
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			cardToggleBtn(collapsed, "nodes", tr("展开或收起节点卡片"), tr("展开或收起节点列表"))
			ui.Text(tr("节点（Nodes）")).Style(cardTitle).Tooltip(tr("点击行或“详情”查看节点全部参数；资源指标来自 _nodes/stats"))
			ui.Text(trf("(%d)", len(nodes))).Style(hintStyle)
			ui.Spacer()
			tableQueryControlsInline(tr("节点列表"), query, tableToolColumns(accessors))
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "nodes") }, func() {
			ui.Show(func() bool { return len(nodes) == 0 }, func() {
				ui.Text(tr("暂无节点信息")).Style(hintStyle)
			})
			ui.Show(func() bool { return len(nodes) > 0 }, func() {
				ui.Dynamic(func() {
					shown := applyTableQuery(nodes, accessors, query)
					if len(shown) == 0 {
						ui.Text(tr("没有符合筛选条件的节点")).Style(hintStyle)
						return
					}
					pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
					height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
					ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
						// Column widths keep every header readable inside the
						// common workspace width; long values truncate with tooltips.
						// Column widths fit the full workspace at common window sizes.
						// The connection address is shared by every row and already
						// shown in cluster info, so it lives in the name tooltip; long
						// values stay readable at a glance and keep full tooltips.
						cols := []ui.TableColumn{
							{ID: "master", Title: tr("主节点"), Width: 72, Sortable: true},
							{ID: "name", Title: tr("名称"), Width: 0, MinWidth: 90, Sortable: true},
							{ID: "roles", Title: tr("角色"), Width: 104, Sortable: true},
							{ID: "heap", Title: tr("堆内存"), Width: 122, Sortable: true},
							{ID: "mem", Title: tr("内存"), Width: 122, Sortable: true},
							{ID: "cpu", Title: tr("CPU"), Width: 88, Sortable: true},
							{ID: "load", Title: tr("负载"), Width: 144, Sortable: true},
							{ID: "disk", Title: tr("磁盘"), Width: 124, Sortable: true},
							{ID: "uptime", Title: tr("运行时长"), Width: 82, Sortable: true},
							{ID: "detail", Title: tr("详情"), Width: 54},
						}
						compactUsage := func(used, total int64) string {
							if total <= 0 {
								return "-"
							}
							return formatBytes(used) + "/" + formatBytes(total)
						}
						tbl := ui.Table(pageRows, func(n es.NodeInfo) string { return n.ID }, cols, func(n es.NodeInfo, col int) {
							switch cols[col].ID {
							case "master":
								if n.Master {
									pill("★ Master", "accent")
								} else {
									ui.Text("-").Style(small, muted)
								}
							case "name":
								ui.Text(n.Name).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(n.Name + "\n" + dash(connAddr))
							case "roles":
								ui.Text(n.RoleSummary()).Style(small, s.SingleLine(true)).Tooltip(n.RoleSummary())
							case "heap":
								ui.Text(compactUsage(n.HeapUsedBytes, n.HeapMaxBytes)).Style(small, s.NoWrap(true)).Tooltip(heapUsageText(&n))
							case "mem":
								ui.Text(compactUsage(n.MemUsedBytes, n.MemTotalBytes)).Style(small, s.NoWrap(true)).Tooltip(memUsageText(&n))
							case "cpu":
								ui.Text(cpuText(&n)).Style(small, s.NoWrap(true)).Tooltip(cpuText(&n))
							case "load":
								ui.Text(loadText(&n)).Style(small, s.NoWrap(true)).Tooltip(loadText(&n))
							case "disk":
								ui.Text(compactUsage(n.DiskUsedBytes, n.DiskTotalBytes)).Style(small, s.NoWrap(true)).Tooltip(diskText(&n))
							case "uptime":
								ui.Text(formatUptime(n.UptimeMs)).Style(small, s.NoWrap(true)).Tooltip(formatUptime(n.UptimeMs))
							case "detail":
								ui.Button(tr("详情")).Style(ghostBtn).Label(tr("查看节点详情") + " " + n.Name).OnClick(func() { open(n) })
							}
						}).RowHeight(30).Select(selected).SortBy(query.orders).OnActivate(open).Label(tr("节点列表")).Style(s.Grow(1), s.MinHeight(0))
						tbl.Rows.Selectable()
					})
					renderTablePager(pager.page, current, pages, start, end, len(shown))
				})
			})
		})
	})
}

func aliasesCard(aliases []es.AliasInfo, collapsed *ui.Signal[map[string]bool], pageSize func() int) {
	if len(aliases) == 0 {
		return
	}
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
			cardToggleBtn(collapsed, "aliases", tr("展开或收起别名卡片"), tr("展开或收起别名列表"))
			ui.Text(tr("别名（Aliases）")).Style(cardTitle)
			ui.Text(trf("(%d)", len(aliases))).Style(hintStyle)
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "aliases") }, func() {
			ui.Dynamic(func() {
				rows, start, end, current, pages := slicePage(pager, aliases, pageSize())
				ui.Column().Style(s.Gap(space1)).Children(func() {
					for _, a := range rows {
						ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(space0, 0)).Children(func() {
							ui.Text(a.Alias).Style(small, s.FontWeight(s.Medium), s.Width(200), s.NoShrink(true), s.SingleLine(true)).Tooltip(a.Alias)
							ui.Text(strings.Join(a.Indices, ", ")).Style(small, muted, s.Grow(1), s.SingleLine(true)).Tooltip(strings.Join(a.Indices, ", "))
							ui.Text(trf("%d 个索引", len(a.Indices))).Style(tiny, muted)
						})
					}
				})
				renderTablePager(pager.page, current, pages, start, end, len(aliases))
			})
		})
	})
}

func indicesPreviewCard(st *state.AppState, ov *es.Overview, profileID string, activeFilter *ui.Signal[string],
	collapsed *ui.Signal[map[string]bool], query *tableQueryState) {
	accessors := indexPreviewAccessors()
	pager := newTablePager()
	var totalDocs, totalStore, totalPriStore, totalReplicaStore int64
	for _, idx := range ov.Indices {
		totalDocs += idx.DocsCount
		totalStore += idx.StoreSizeBytes
		totalPriStore += idx.NonReplicaStoreSizeBytes()
		totalReplicaStore += idx.ReplicaStoreSizeBytes()
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			cardToggleBtn(collapsed, "indices", tr("展开或收起索引概览卡片"), tr("展开或收起索引概览"))
			ui.Text(tr("索引概览")).Style(cardTitle)
			ui.Text(trf("共 %d 个索引 · %s 文档 · 总存储 %s · 主分片存储 %s · 副本存储 %s",
				len(ov.Indices), formatExact(totalDocs), formatBytes(totalStore), formatBytes(totalPriStore), formatBytes(totalReplicaStore))).Style(hintStyle)
			ui.Spacer()
			ui.Button(tr("查看全部索引")).Style(smallBtn).OnClick(func() {
				st.SetActiveProfile(ui.Current(), profileID)
				st.OpenIndicesTab(ui.Current())
			})
			tableQueryControlsInline(tr("索引概览"), query, tableToolColumns(accessors))
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "indices") }, func() {
			ui.Show(func() bool { return len(ov.Indices) == 0 }, func() {
				ui.Text(tr("集群中还没有索引。")).Style(hintStyle)
			})
			ui.Show(func() bool { return len(ov.Indices) > 0 }, func() {
				ui.Dynamic(func() {
					activeFilter.Get()
					if _, _, _, hasAnomaly := indexFilterCounts(ov.Indices); hasAnomaly {
						indexHealthFilterChips(activeFilter, ov.Indices)
					}
				})
				ui.Dynamic(func() {
					filter := activeFilter.Get()
					filtered := make([]es.IndexSummary, 0, len(ov.Indices))
					for _, idx := range ov.Indices {
						if indexMatchesHealthFilter(idx, filter) {
							filtered = append(filtered, idx)
						}
					}
					filtered = applyTableQuery(filtered, accessors, query)
					if len(filtered) == 0 {
						ui.Text(tr("没有匹配的索引")).Style(hintStyle)
						return
					}
					pageRows, start, end, current, pages := slicePage(pager, filtered, st.Prefs.Get().EffectiveDefaultSize())
					height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
					ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
						cols := []ui.TableColumn{
							{ID: "name", Title: tr("索引名称"), Width: 0, MinWidth: 150, Sortable: true},
							{ID: "health", Title: tr("健康"), Width: 72, Sortable: true},
							{ID: "status", Title: tr("状态"), Width: 64, Sortable: true},
							{ID: "pri", Title: tr("主分片"), Width: 64, Align: s.End, Sortable: true},
							{ID: "rep", Title: tr("副本"), Width: 56, Align: s.End, Sortable: true},
							{ID: "docs", Title: tr("文档数"), Width: 96, Align: s.End, Sortable: true},
							{ID: "pri_store", Title: tr("主分片存储"), Width: 100, Align: s.End, Sortable: true},
							{ID: "replica_store", Title: tr("副本存储"), Width: 100, Align: s.End, Sortable: true},
							{ID: "aliases", Title: tr("别名"), Width: 130, Sortable: true},
						}
						tbl := ui.Table(pageRows, func(idx es.IndexSummary) string { return idx.Name }, cols, func(idx es.IndexSummary, col int) {
							switch cols[col].ID {
							case "name":
								ui.Text(idx.Name).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(idx.Name)
							case "health":
								pill(healthLabel(idx.Health), indexHealthTone(idx.Health))
							case "status":
								if idx.IsClosed() {
									pill(tr("关闭"), "warning")
								} else {
									ui.Text(tr("打开")).Style(small, muted)
								}
							case "pri":
								ui.Textf("%d", idx.Pri).Style(small, s.NoWrap(true))
							case "rep":
								ui.Textf("%d", idx.Rep).Style(small, s.NoWrap(true))
							case "docs":
								ui.Text(formatExact(idx.DocsCount)).Style(small, s.NoWrap(true))
							case "pri_store":
								ui.Text(formatBytes(idx.NonReplicaStoreSizeBytes())).Style(small, s.NoWrap(true)).Tooltip(trf("主分片存储 %s · 总存储 %s", formatBytes(idx.NonReplicaStoreSizeBytes()), formatBytes(idx.StoreSizeBytes)))
							case "replica_store":
								ui.Text(formatBytes(idx.ReplicaStoreSizeBytes())).Style(small, s.NoWrap(true)).Tooltip(trf("副本存储 %s · 总存储 %s", formatBytes(idx.ReplicaStoreSizeBytes()), formatBytes(idx.StoreSizeBytes)))
							case "aliases":
								if len(idx.Aliases) == 0 {
									ui.Text("-").Style(small, muted)
								} else {
									joined := strings.Join(idx.Aliases, ", ")
									ui.Text(joined).Style(small, s.SingleLine(true)).Tooltip(joined)
								}
							}
						}).RowHeight(30).SortBy(query.orders).Label(tr("索引概览")).Style(s.Grow(1), s.MinHeight(0))
						tbl.Rows.Selectable()
					})
					renderTablePager(pager.page, current, pages, start, end, len(filtered))
				})
			})
		})
	})
}

// unassignedShardsCard lists every shard that is not STARTED with its
// unassigned reason and the button / row click that opens the explain dialog.
func unassignedShardsCard(rows *ui.Memo[[]es.ShardInfo], selected *ui.Signal[string], open func(es.ShardInfo), connAddr string,
	query *tableQueryState, pageSize func() int) {
	accessors := pickTableColumns(shardAccessors(connAddr, nil, false),
		"index", "shard", "type", "state", "unready", "duration", "node", "addr")
	pager := newTablePager()
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		ui.Column().Style(cardCol).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.Text(tr("未就绪分片")).Style(cardTitle, s.TextColor(s.Palette.Warning)).
					Tooltip(tr("点击行或“查看原因”获取 _cluster/allocation/explain 诊断"))
				ui.Text(func() string {
					return trf("共 %d 个分片不处于 STARTED 状态", len(rows.Get()))
				}).Style(hintStyle, s.SingleLine(true))
				ui.Spacer()
				tableQueryControlsInline(tr("未就绪分片"), query, tableToolColumns(accessors))
			})
			ui.Dynamic(func() {
				shown := applyTableQuery(rows.Get(), accessors, query)
				if len(shown) == 0 {
					ui.Text(tr("没有符合筛选条件的分片")).Style(hintStyle)
					return
				}
				pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
				height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
				ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
					shardsTable(pageRows, selected, open, tr("未就绪分片"), true, connAddr, query.orders)
				})
				renderTablePager(pager.page, current, pages, start, end, len(shown))
			})
		})
	})
}

// allShardsCard lists every shard in the cluster with its parameters and a
// text filter plus an "unready only" switch.
func allShardsCard(rows *ui.Memo[[]es.ShardInfo], stats *ui.Memo[string], filter *ui.Signal[string],
	onlyUnready *ui.Signal[bool], selected *ui.Signal[string], open func(es.ShardInfo), connAddr string,
	collapsed *ui.Signal[map[string]bool], query *tableQueryState, pageSize func() int) {
	accessors := pickTableColumns(shardAccessors(connAddr, nil, false),
		"index", "shard", "type", "state", "docs", "store", "unready", "node", "addr")
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			cardToggleBtn(collapsed, "shards", tr("展开或收起分片卡片"), tr("展开或收起全部分片"))
			ui.Text(tr("分片（Shards）")).Style(cardTitle).
				Tooltip(tr("点击行或“详情”查看分片参数与分配诊断（_cluster/allocation/explain）。"))
			ui.Text(stats.Get).Style(hintStyle)
			ui.Spacer()
			ui.Switch(onlyUnready, tr("只看未就绪"))
			tableQueryControlsInline(tr("全部分片"), query, tableToolColumns(accessors))
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "shards") }, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.TextInput(filter).Placeholder(tr("按索引 / 节点 / 状态 / 原因过滤")).Label(tr("过滤分片")).Style(s.Width(320))
				ui.Show(func() bool {
					return strings.TrimSpace(filter.Get()) != "" || onlyUnready.Get()
				}, func() {
					ui.Button(tr("清除分片筛选")).Label(tr("清除分片筛选")).Style(ghostBtn).OnClick(func() {
						filter.Set("")
						onlyUnready.Set(false)
					})
				})
			})
			ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
				ui.Text(func() string {
					if strings.TrimSpace(filter.Get()) != "" || onlyUnready.Get() {
						return tr("没有匹配的分片")
					}
					return tr("暂无分片信息")
				}).Style(hintStyle)
			})
			ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
				ui.Dynamic(func() {
					base := rows.Get()
					if len(base) == 0 {
						return
					}
					shown := applyTableQuery(base, accessors, query)
					if len(shown) == 0 {
						ui.Text(tr("没有符合筛选条件的分片")).Style(hintStyle)
						return
					}
					pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
					height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
					ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
						shardsTable(pageRows, selected, open, tr("全部分片"), false, connAddr, query.orders)
					})
					renderTablePager(pager.page, current, pages, start, end, len(shown))
				})
			})
		})
	})
}

// shardsTable renders the shared table used by the unready and all-shard
// cards. focusUnready adds the unassigned-for column and a "查看原因" button
// instead of the generic "详情" action.
func shardsTable(shown []es.ShardInfo, selected *ui.Signal[string], open func(es.ShardInfo), label string,
	focusUnready bool, connAddr string, orders *ui.Signal[[]ui.SortOrder]) {
	cols := []ui.TableColumn{
		{ID: "index", Title: tr("索引"), Width: 0, MinWidth: 140, Sortable: true},
		{ID: "shard", Title: tr("分片"), Width: 52, Align: s.End, Sortable: true},
		{ID: "type", Title: tr("类型"), Width: 68, Sortable: true},
		{ID: "state", Title: tr("状态"), Width: 88, Sortable: true},
	}
	if !focusUnready {
		cols = append(cols,
			ui.TableColumn{ID: "docs", Title: tr("文档数"), Width: 96, Align: s.End, Sortable: true},
			ui.TableColumn{ID: "store", Title: tr("存储"), Width: 90, Align: s.End, Sortable: true},
		)
	}
	if focusUnready {
		cols = append(cols,
			ui.TableColumn{ID: "unready", Title: tr("未就绪原因"), Width: 0, MinWidth: 180, Sortable: true},
			ui.TableColumn{ID: "duration", Title: tr("持续时长"), Width: 82, Sortable: true},
		)
	}
	cols = append(cols,
		ui.TableColumn{ID: "node", Title: tr("节点"), Width: 110, Sortable: true},
		ui.TableColumn{ID: "addr", Title: tr("连接地址"), Width: 120, Sortable: true},
	)
	if !focusUnready {
		cols = append(cols, ui.TableColumn{ID: "unready", Title: tr("未就绪原因"), Width: 0, MinWidth: 180, Sortable: true})
	}
	cols = append(cols, ui.TableColumn{Title: tr("操作"), Width: 76})

	tbl := ui.Table(shown, func(sh es.ShardInfo) string { return sh.Key() }, cols, func(sh es.ShardInfo, col int) {
		// Column indices shift slightly between the two layouts; compute by
		// matching the column title so both tables share the same cell logic.
		title := cols[col].Title
		switch title {
		case tr("索引"):
			ui.Text(sh.Index).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(sh.Index)
		case tr("分片"):
			ui.Textf("%d", sh.Shard).Style(small, s.NoWrap(true))
		case tr("类型"):
			if sh.Primary {
				pill(tr("主分片"), "accent")
			} else {
				pill(tr("副本"), "")
			}
		case tr("状态"):
			pill(shardStateLabel(sh.State), shardStateTone(sh.State))
		case tr("文档数"):
			ui.Text(formatExact(sh.Docs)).Style(small, s.NoWrap(true))
		case tr("存储"):
			ui.Text(formatBytes(sh.StoreBytes)).Style(small, s.NoWrap(true))
		case tr("未就绪原因"):
			text := shardUnreadySummary(sh)
			ui.Text(text).Style(small, s.SingleLine(true)).Tooltip(shardUnreadyTooltip(sh))
		case tr("持续时长"):
			ui.Text(dash(sh.UnassignedFor)).Style(small, s.NoWrap(true))
		case tr("节点"):
			node := sh.Node
			if node == "" {
				node = "<" + tr("未分配") + ">"
			}
			ui.Text(node).Style(small, s.SingleLine(true)).Tooltip(node)
		case tr("连接地址"):
			// The configured connection address replaces the pod-internal
			// shard IP reported by _cat/shards.
			ui.Text(dash(connAddr)).Style(small, muted, s.NoWrap(true)).Tooltip(dash(connAddr))
		case tr("操作"):
			text := tr("详情")
			if focusUnready {
				text = tr("查看原因")
			}
			ui.Button(text).Style(ghostBtn).Label(text + " " + sh.Key()).OnClick(func() { open(sh) })
		}
	}).RowHeight(30).Select(selected).SortBy(orders).OnActivate(open).Label(label).Style(s.Grow(1), s.MinHeight(0))
	tbl.Rows.Selectable()
}
