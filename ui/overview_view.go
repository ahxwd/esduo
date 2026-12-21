package uiapp

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// OverviewView renders the cluster overview: cluster health, cluster info,
// unready shards, nodes with resource stats, the full shard list, an index
// preview and aliases. Clicking a shard opens its parameters plus the
// allocation explain diagnosis; clicking a node opens all its parameters.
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

	ui.Column().Style(fillCol).Children(func() {
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tr("集群概览")).Style(s.FontSize(16), s.FontWeight(s.Bold))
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
			ui.Button(tr("刷新")).Style(smallBtn).Disabled(rt.OverviewLoading).OnClick(func() {
				st.RefreshOverview(ui.Current(), p.ID)
			})
			ui.Button(tr("索引管理")).Style(smallBtn).OnClick(func() {
				st.SetActiveProfile(ui.Current(), p.ID)
				st.OpenIndicesTab(ui.Current())
			})
		})

		ui.Box().Style(s.Padding(space2, space4, 0, space4)).Children(func() {
			errorBanner(func() string { return rt.OverviewError.Get() })
		})

		ui.ScrollView().Style(s.Grow(1), s.Padding(space3, space4), s.Gap(space3)).Children(func() {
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
					healthCard(st, ov)
					// connAddr is the user-configured address of this
					// connection; UI shows it wherever ES would otherwise
					// leak pod-internal addresses (node host/IP, shard IP).
					connAddr := p.DisplayURLs()
					clusterInfoCard(ov, rt.Info.Get(), connAddr)
					unassignedShardsCard(unreadyShards, selectedShard, openShard, connAddr)
					nodesCard(ov.Nodes, selectedNode, openNode, connAddr)
					allShardsCard(allShards, shardStats, filter, onlyUnready, selectedShard, openShard, connAddr)
					indicesPreviewCard(st, ov, p.ID)
					aliasesCard(ov.Aliases)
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
		ui.Column().Style(s.Grow(1), s.MinWidth(300), s.Gap(4)).Children(func() {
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
	ui.Column().Style(s.Gap(4)).Children(func() {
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
		s.Gap(2), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.MinWidth(116),
	).Children(func() {
		ui.Text(label).Style(tiny, muted)
		if tone != "" {
			ui.Text(value).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(toneColor(tone)))
		} else {
			ui.Text(value).Style(s.FontSize(16), s.FontWeight(s.Bold))
		}
	})
}

func healthCard(st *state.AppState, ov *es.Overview) {
	h := ov.Health
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("集群健康")).Style(s.FontSize(13), s.FontWeight(s.Bold))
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
			statTile(tr("活跃分片"), trf("%d", h.ActiveShards), "success")
			statTile(tr("活跃主分片"), trf("%d", h.ActivePrimaryShards), "")
			statTile(tr("未分配分片"), trf("%d", h.UnassignedShards), toneIf(h.UnassignedShards > 0, "warning"))
			statTile(tr("初始化 / 迁移中"), trf("%d / %d", h.InitializingShards, h.RelocatingShards), toneIf(h.InitializingShards+h.RelocatingShards > 0, "warning"))
			statTile(tr("活跃分片百分比"), fmt.Sprintf("%.1f%%", h.ActiveShardsPercentAsNumber), "")
		})
		if h.DelayedUnassignedShards > 0 {
			ui.Text(trf("延迟未分配分片：%d", h.DelayedUnassignedShards)).Style(tiny, muted)
		}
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
	var docs, deleted, store, priStore int64
	for _, idx := range ov.Indices {
		docs += idx.DocsCount
		deleted += idx.DocsDeleted
		store += idx.StoreSizeBytes
		priStore += idx.PriStoreSizeBytes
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
		{tr("存储"), trf("%s 总计 · 主分片 %s", formatBytes(store), formatBytes(priStore))},
		{tr("抓取时间"), ov.FetchedAt.Format("2006-01-02 15:04:05")},
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("集群信息")).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(tr("数据来自 _cluster/health · _nodes/stats · _cat/indices · _cat/shards · _cat/aliases")).Style(hintStyle, s.SingleLine(true))
		})
		kvGrid(rows)
	})
}

func nodesCard(nodes []es.NodeInfo, selected *ui.Signal[string], open func(es.NodeInfo), connAddr string) {
	height := float32(38 + 30*len(nodes))
	if height > 320 {
		height = 320
	}
	if len(nodes) == 0 {
		height = 70
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("节点（Nodes）")).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(trf("(%d)", len(nodes))).Style(hintStyle)
			ui.Text(tr("点击行或“详情”查看节点全部参数；资源指标来自 _nodes/stats")).Style(hintStyle, s.SingleLine(true))
		})
		ui.Show(func() bool { return len(nodes) == 0 }, func() {
			ui.Text(tr("暂无节点信息")).Style(hintStyle)
		})
		ui.Show(func() bool { return len(nodes) > 0 }, func() {
			ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
				cols := []ui.TableColumn{
					{Title: tr("主节点"), Width: 76},
					{Title: tr("名称"), Width: 0, MinWidth: 140},
					{Title: tr("连接地址"), Width: 200},
					{Title: tr("角色"), Width: 130},
					{Title: tr("堆内存"), Width: 138},
					{Title: tr("内存"), Width: 138},
					{Title: tr("CPU"), Width: 84},
					{Title: tr("负载"), Width: 128},
					{Title: tr("磁盘"), Width: 160},
					{Title: tr("运行时长"), Width: 96},
					{Title: tr("详情"), Width: 64},
				}
				ui.Table(nodes, func(n es.NodeInfo) string { return n.ID }, cols, func(n es.NodeInfo, col int) {
					switch col {
					case 0:
						if n.Master {
							pill("★ Master", "accent")
						} else {
							ui.Text("-").Style(small, muted)
						}
					case 1:
						ui.Text(n.Name).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(n.Name)
					case 2:
						// Show the configured connection address instead of the
						// pod-internal host/IP reported by _nodes.
						ui.Text(dash(connAddr)).Style(small, s.SingleLine(true))
					case 3:
						ui.Text(n.RoleSummary()).Style(small, s.SingleLine(true)).Tooltip(n.RoleSummary())
					case 4:
						ui.Text(heapUsageText(&n)).Style(small, s.NoWrap(true)).Tooltip(heapUsageText(&n))
					case 5:
						ui.Text(memUsageText(&n)).Style(small, s.NoWrap(true)).Tooltip(memUsageText(&n))
					case 6:
						ui.Text(cpuText(&n)).Style(small, s.NoWrap(true))
					case 7:
						ui.Text(loadText(&n)).Style(small, s.NoWrap(true))
					case 8:
						ui.Text(diskShortText(&n)).Style(small, s.NoWrap(true)).Tooltip(diskText(&n))
					case 9:
						ui.Text(formatUptime(n.UptimeMs)).Style(small, s.NoWrap(true))
					case 10:
						ui.Button(tr("详情")).Style(ghostBtn).Label(tr("查看节点详情") + " " + n.Name).OnClick(func() { open(n) })
					}
				}).RowHeight(30).Select(selected).OnActivate(open).Label(tr("节点列表")).Style(s.Grow(1), s.MinHeight(0))
			})
		})
	})
}

func aliasesCard(aliases []es.AliasInfo) {
	if len(aliases) == 0 {
		return
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
			ui.Text(tr("别名（Aliases）")).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(trf("(%d)", len(aliases))).Style(hintStyle)
		})
		ui.Column().Style(s.Gap(space1)).Children(func() {
			ui.For(aliases, func(a es.AliasInfo) string { return a.Alias }, func(a es.AliasInfo) {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(2, 0)).Children(func() {
					ui.Text(a.Alias).Style(small, s.FontWeight(s.Medium), s.Width(200), s.NoShrink(true), s.SingleLine(true)).Tooltip(a.Alias)
					ui.Text(strings.Join(a.Indices, ", ")).Style(small, muted, s.Grow(1), s.SingleLine(true)).Tooltip(strings.Join(a.Indices, ", "))
					ui.Text(trf("%d 个索引", len(a.Indices))).Style(tiny, muted)
				})
			})
		})
	})
}

func indicesPreviewCard(st *state.AppState, ov *es.Overview, profileID string) {
	var totalDocs, totalStore int64
	for _, idx := range ov.Indices {
		totalDocs += idx.DocsCount
		totalStore += idx.StoreSizeBytes
	}
	preview := ov.Indices
	const limit = 10
	if len(preview) > limit {
		preview = preview[:limit]
	}
	height := float32(38 + 30*len(preview))
	if height > 340 {
		height = 340
	}
	if len(preview) == 0 {
		height = 70
	}
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("索引概览")).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(trf("共 %d 个索引 · %s 文档 · %s", len(ov.Indices), formatExact(totalDocs), formatBytes(totalStore))).Style(hintStyle)
			ui.Spacer()
			ui.Button(tr("查看全部索引")).Style(smallBtn).OnClick(func() {
				st.SetActiveProfile(ui.Current(), profileID)
				st.OpenIndicesTab(ui.Current())
			})
		})
		ui.Show(func() bool { return len(preview) == 0 }, func() {
			ui.Text(tr("集群中还没有索引。")).Style(hintStyle)
		})
		ui.Show(func() bool { return len(preview) > 0 }, func() {
			ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
				cols := []ui.TableColumn{
					{Title: tr("索引名称"), Width: 0, MinWidth: 180},
					{Title: tr("健康"), Width: 84},
					{Title: tr("状态"), Width: 76},
					{Title: tr("主分片"), Width: 76, Align: s.End},
					{Title: tr("副本"), Width: 64, Align: s.End},
					{Title: tr("文档数"), Width: 110, Align: s.End},
					{Title: tr("存储"), Width: 100, Align: s.End},
					{Title: tr("别名"), Width: 150},
				}
				ui.Table(preview, func(idx es.IndexSummary) string { return idx.Name }, cols, func(idx es.IndexSummary, col int) {
					switch col {
					case 0:
						ui.Text(idx.Name).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(idx.Name)
					case 1:
						pill(healthLabel(idx.Health), indexHealthTone(idx.Health))
					case 2:
						if idx.IsClosed() {
							pill(tr("关闭"), "warning")
						} else {
							ui.Text(tr("打开")).Style(small, muted)
						}
					case 3:
						ui.Textf("%d", idx.Pri).Style(small, s.NoWrap(true))
					case 4:
						ui.Textf("%d", idx.Rep).Style(small, s.NoWrap(true))
					case 5:
						ui.Text(formatExact(idx.DocsCount)).Style(small, s.NoWrap(true))
					case 6:
						ui.Text(formatBytes(idx.StoreSizeBytes)).Style(small, s.NoWrap(true))
					case 7:
						if len(idx.Aliases) == 0 {
							ui.Text("-").Style(small, muted)
						} else {
							joined := strings.Join(idx.Aliases, ", ")
							ui.Text(joined).Style(small, s.SingleLine(true)).Tooltip(joined)
						}
					}
				}).RowHeight(30).Label(tr("索引概览")).Style(s.Grow(1), s.MinHeight(0))
			})
		})
		if len(ov.Indices) > limit {
			ui.Text(trf("仅显示前 %d 个索引，完整列表请前往“索引管理”。", limit)).Style(tiny, muted)
		}
	})
}

// unassignedShardsCard lists every shard that is not STARTED with its
// unassigned reason and the button / row click that opens the explain dialog.
func unassignedShardsCard(rows *ui.Memo[[]es.ShardInfo], selected *ui.Signal[string], open func(es.ShardInfo), connAddr string) {
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		ui.Column().Style(cardCol).Children(func() {
			ui.Dynamic(func() {
				shown := rows.Get()
				if len(shown) == 0 {
					return
				}
				height := float32(38 + 30*len(shown))
				if height > 360 {
					height = 360
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
					ui.Text(tr("未就绪分片")).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning))
					ui.Text(trf("共 %d 个分片不处于 STARTED 状态 · 点击行或“查看原因”获取 _cluster/allocation/explain 诊断", len(shown))).Style(hintStyle, s.SingleLine(true))
				})
				ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
					shardsTable(shown, selected, open, tr("未就绪分片"), true, connAddr)
				})
			})
		})
	})
}

// allShardsCard lists every shard in the cluster with its parameters and a
// text filter plus an "unready only" switch.
func allShardsCard(rows *ui.Memo[[]es.ShardInfo], stats *ui.Memo[string], filter *ui.Signal[string],
	onlyUnready *ui.Signal[bool], selected *ui.Signal[string], open func(es.ShardInfo), connAddr string) {
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("分片（Shards）")).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text(stats.Get).Style(hintStyle)
			ui.Spacer()
			ui.Switch(onlyUnready, tr("只看未就绪"))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.TextInput(filter).Placeholder(tr("按索引 / 节点 / 状态 / 原因过滤")).Label(tr("过滤分片")).Style(s.Width(320))
			ui.Text(tr("点击行或“详情”查看分片参数与分配诊断（_cluster/allocation/explain）。")).Style(hintStyle)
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
				shown := rows.Get()
				if len(shown) == 0 {
					return
				}
				height := float32(38 + 30*len(shown))
				if height > 400 {
					height = 400
				}
				ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
					shardsTable(shown, selected, open, tr("全部分片"), false, connAddr)
				})
			})
		})
	})
}

// shardsTable renders the shared table used by the unready and all-shard
// cards. focusUnready adds the unassigned-for column and a "查看原因" button
// instead of the generic "详情" action.
func shardsTable(shown []es.ShardInfo, selected *ui.Signal[string], open func(es.ShardInfo), label string, focusUnready bool, connAddr string) {
	cols := []ui.TableColumn{
		{Title: tr("索引"), Width: 0, MinWidth: 170},
		{Title: tr("分片"), Width: 56, Align: s.End},
		{Title: tr("类型"), Width: 76},
		{Title: tr("状态"), Width: 96},
	}
	if !focusUnready {
		cols = append(cols,
			ui.TableColumn{Title: tr("文档数"), Width: 100, Align: s.End},
			ui.TableColumn{Title: tr("存储"), Width: 96, Align: s.End},
		)
	}
	if focusUnready {
		cols = append(cols,
			ui.TableColumn{Title: tr("未就绪原因"), Width: 0, MinWidth: 220},
			ui.TableColumn{Title: tr("持续时长"), Width: 96},
		)
	}
	cols = append(cols,
		ui.TableColumn{Title: tr("节点"), Width: 150},
		ui.TableColumn{Title: tr("连接地址"), Width: 160},
	)
	if !focusUnready {
		cols = append(cols, ui.TableColumn{Title: tr("未就绪原因"), Width: 0, MinWidth: 220})
	}
	cols = append(cols, ui.TableColumn{Title: tr("操作"), Width: 86})

	ui.Table(shown, func(sh es.ShardInfo) string { return sh.Key() }, cols, func(sh es.ShardInfo, col int) {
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
			ui.Text(dash(connAddr)).Style(small, muted, s.NoWrap(true))
		case tr("操作"):
			text := tr("详情")
			if focusUnready {
				text = tr("查看原因")
			}
			ui.Button(text).Style(ghostBtn).Label(text + " " + sh.Key()).OnClick(func() { open(sh) })
		}
	}).RowHeight(30).Select(selected).OnActivate(open).Label(label).Style(s.Grow(1), s.MinHeight(0))
}
