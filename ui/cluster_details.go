// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// diskPathText renders one fs.data entry's path or mount point.
func diskPathText(d es.DiskInfo) string {
	switch {
	case strings.TrimSpace(d.Path) != "":
		return d.Path
	case strings.TrimSpace(d.Mount) != "":
		return d.Mount
	default:
		return "-"
	}
}

// diskMountText renders the mount point of one fs.data entry.
func diskMountText(d es.DiskInfo) string {
	if strings.TrimSpace(d.Mount) != "" {
		return d.Mount
	}
	if strings.TrimSpace(d.Path) != "" {
		return d.Path
	}
	return "-"
}

// diskLocationText describes where a disk is mounted for a compact line.
func diskLocationText(d es.DiskInfo) string {
	path := strings.TrimSpace(d.Path)
	mount := strings.TrimSpace(d.Mount)
	switch {
	case path != "" && mount != "" && path != mount:
		return mount + " (" + path + ")"
	case path != "":
		return path
	case mount != "":
		return mount
	default:
		return "-"
	}
}

func diskUsageTone(used, total int64) string {
	if total <= 0 {
		return ""
	}
	pct := float64(used) * 100 / float64(total)
	switch {
	case pct >= 90:
		return "danger"
	case pct >= 75:
		return "warning"
	default:
		return "success"
	}
}

func diskUsageCellStyle(used, total int64) s.Attr {
	if tone := diskUsageTone(used, total); tone != "" {
		return s.Of(small, s.NoWrap(true), s.TextColor(toneColor(tone)))
	}
	return s.Of(small, s.NoWrap(true))
}

// nodeDisksCard renders the per-disk breakdown (fs.data[]) of one node in the
// node detail dialog.
func nodeDisksCard(n *es.NodeInfo, pageSize func() int) {
	if n == nil || len(n.Disks) == 0 {
		return
	}
	query := newTableQueryState()
	accessors := nodeDiskAccessors()
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("磁盘（fs.data）")).Style(cardTitle)
			ui.Spacer()
			tableQueryControlsInline(tr("节点磁盘列表"), query, tableToolColumns(accessors))
		})
		ui.Dynamic(func() {
			shown := applyTableQuery(n.Disks, accessors, query)
			if len(shown) == 0 {
				ui.Text(tr("没有符合筛选条件的磁盘")).Style(hintStyle)
				return
			}
			pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
			height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
			ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
				cols := []ui.TableColumn{
					{ID: "path", Title: tr("路径"), Width: 0, MinWidth: 130, Sortable: true},
					{ID: "mount", Title: tr("挂载点"), Width: 100, Sortable: true},
					{ID: "type", Title: tr("类型"), Width: 58, Sortable: true},
					{ID: "total", Title: tr("总容量"), Width: 86, Align: s.End, Sortable: true},
					{ID: "used", Title: tr("已用"), Width: 86, Align: s.End, Sortable: true},
					{ID: "avail", Title: tr("可用"), Width: 86, Align: s.End, Sortable: true},
					{ID: "usage", Title: tr("使用率"), Width: 68, Align: s.End, Sortable: true},
				}
				tbl := ui.Table(pageRows, func(d es.DiskInfo) string {
					return d.Path + "|" + d.Mount + "|" + strconv.FormatInt(d.TotalBytes, 10)
				}, cols, func(d es.DiskInfo, col int) {
					switch col {
					case 0:
						text := diskPathText(d)
						ui.Text(text).Style(small, s.SingleLine(true)).Tooltip(text)
					case 1:
						mount := diskMountText(d)
						ui.Text(mount).Style(small, s.SingleLine(true)).Tooltip(mount)
					case 2:
						ui.Text(dash(d.Type)).Style(small, muted, s.NoWrap(true))
					case 3:
						ui.Text(formatBytes(d.TotalBytes)).Style(small, s.NoWrap(true))
					case 4:
						ui.Text(formatBytes(d.UsedBytes)).Style(small, s.NoWrap(true))
					case 5:
						ui.Text(formatBytes(d.AvailBytes)).Style(small, s.NoWrap(true))
					case 6:
						ui.Text(percent(d.UsedBytes, d.TotalBytes)).Style(diskUsageCellStyle(d.UsedBytes, d.TotalBytes))
					}
				}).RowHeight(30).SortBy(query.orders).Label(tr("节点磁盘列表")).Style(s.Grow(1), s.MinHeight(0))
				tbl.Rows.Selectable()
			})
			renderTablePager(pager.page, current, pages, start, end, len(shown))
		})
		ui.Text(tr("每块磁盘来自 GET _nodes/stats/fs 的 fs.data[]；已用 = 总容量 - 空闲，可用为 Elasticsearch 可实际分配的字节数。")).Style(tiny, muted)
	})
}

type clusterDiskRow struct {
	Key       string
	NodeName  string
	NodeID    string
	Path      string
	Mount     string
	Type      string
	Total     int64
	Used      int64
	Avail     int64
	PathText  string
	MountText string
}

func buildClusterDiskRows(nodes []es.NodeInfo) []clusterDiskRow {
	var rows []clusterDiskRow
	for _, n := range nodes {
		for _, d := range n.Disks {
			rows = append(rows, clusterDiskRow{
				Key:       n.ID + "|" + d.Path + "|" + d.Mount + "|" + strconv.FormatInt(d.TotalBytes, 10),
				NodeName:  n.Name,
				NodeID:    n.ID,
				Path:      diskPathText(d),
				Mount:     diskMountText(d),
				Type:      d.Type,
				Total:     d.TotalBytes,
				Used:      d.UsedBytes,
				Avail:     d.AvailBytes,
				PathText:  diskLocationText(d),
				MountText: diskMountText(d),
			})
		}
	}
	return rows
}

// disksCard lists every disk data path reported by all nodes so the cluster
// overview shows per-disk occupancy instead of only the aggregate per node.
func disksCard(nodes []es.NodeInfo, collapsed *ui.Signal[map[string]bool], query *tableQueryState, pageSize func() int) {
	rows := buildClusterDiskRows(nodes)
	if len(rows) == 0 {
		return
	}
	accessors := clusterDiskAccessors()
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			cardToggleBtn(collapsed, "disks", tr("展开或收起磁盘卡片"), tr("展开或收起磁盘列表"))
			ui.Text(tr("磁盘（Disks）")).Style(cardTitle).
				Tooltip(tr("来自 GET _nodes/stats/fs 的 fs.data[]，逐个数据目录 / 挂载点显示容量占用"))
			ui.Text(trf("%d 块磁盘 · %d 个节点", len(rows), len(nodes))).Style(hintStyle)
			ui.Spacer()
			tableQueryControlsInline(tr("磁盘列表"), query, tableToolColumns(accessors))
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "disks") }, func() {
			ui.Dynamic(func() {
				shown := applyTableQuery(rows, accessors, query)
				if len(shown) == 0 {
					ui.Text(tr("没有符合筛选条件的磁盘")).Style(hintStyle)
					return
				}
				pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
				height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
				ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
					cols := []ui.TableColumn{
						{ID: "node", Title: tr("节点"), Width: 130, Sortable: true},
						{ID: "path", Title: tr("磁盘路径"), Width: 0, MinWidth: 170, Sortable: true},
						{ID: "mount", Title: tr("挂载点"), Width: 120, Sortable: true},
						{ID: "type", Title: tr("类型"), Width: 64, Sortable: true},
						{ID: "total", Title: tr("总容量"), Width: 88, Align: s.End, Sortable: true},
						{ID: "used", Title: tr("已用"), Width: 88, Align: s.End, Sortable: true},
						{ID: "avail", Title: tr("可用"), Width: 88, Align: s.End, Sortable: true},
						{ID: "usage", Title: tr("使用率"), Width: 72, Align: s.End, Sortable: true},
					}
					tbl := ui.Table(pageRows, func(r clusterDiskRow) string { return r.Key }, cols, func(r clusterDiskRow, col int) {
						switch col {
						case 0:
							ui.Text(dash(r.NodeName)).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(r.NodeName)
						case 1:
							ui.Text(r.PathText).Style(small, s.SingleLine(true)).Tooltip(r.PathText)
						case 2:
							ui.Text(r.MountText).Style(small, s.SingleLine(true)).Tooltip(r.MountText)
						case 3:
							ui.Text(dash(r.Type)).Style(small, muted, s.NoWrap(true))
						case 4:
							ui.Text(formatBytes(r.Total)).Style(small, s.NoWrap(true))
						case 5:
							ui.Text(formatBytes(r.Used)).Style(small, s.NoWrap(true))
						case 6:
							ui.Text(formatBytes(r.Avail)).Style(small, s.NoWrap(true))
						case 7:
							ui.Text(percent(r.Used, r.Total)).Style(diskUsageCellStyle(r.Used, r.Total))
						}
					}).RowHeight(30).SortBy(query.orders).Label(tr("磁盘列表")).Style(s.Grow(1), s.MinHeight(0))
					tbl.Rows.Selectable()
				})
				renderTablePager(pager.page, current, pages, start, end, len(shown))
			})
		})
	})
}

type shardDistRow struct {
	ID         string
	Name       string
	Master     bool
	Unassigned bool
	Primaries  int
	Replicas   int
	ByIndex    map[string][]es.ShardInfo
}

func buildShardDistribution(ov *es.Overview) ([]shardDistRow, []string) {
	if ov == nil {
		return nil, nil
	}
	indexSet := map[string]bool{}
	var indices []string
	addIndex := func(name string) {
		if name == "" || indexSet[name] {
			return
		}
		indexSet[name] = true
		indices = append(indices, name)
	}
	for _, idx := range ov.Indices {
		addIndex(idx.Name)
	}
	if len(indices) == 0 {
		for _, sh := range ov.Shards {
			addIndex(sh.Index)
		}
	}
	sort.Strings(indices)

	var rows []shardDistRow
	rowByID := map[string]int{}
	nodeIDRow := map[string]int{}
	nodeNameRow := map[string]int{}
	for _, n := range ov.Nodes {
		r := shardDistRow{
			ID:      "node:" + n.ID,
			Name:    n.Name,
			Master:  n.Master,
			ByIndex: map[string][]es.ShardInfo{},
		}
		rows = append(rows, r)
		idx := len(rows) - 1
		rowByID[r.ID] = idx
		if n.ID != "" {
			nodeIDRow[n.ID] = idx
		}
		if n.Name != "" {
			nodeNameRow[n.Name] = idx
		}
	}
	unassignedRow := -1
	ensureUnassigned := func() int {
		if unassignedRow >= 0 {
			return unassignedRow
		}
		rows = append(rows, shardDistRow{
			ID:         "unassigned",
			Name:       "<" + tr("未分配") + ">",
			Unassigned: true,
			ByIndex:    map[string][]es.ShardInfo{},
		})
		unassignedRow = len(rows) - 1
		return unassignedRow
	}
	for _, sh := range ov.Shards {
		rowIdx := -1
		if sh.NodeID != "" {
			if i, ok := nodeIDRow[sh.NodeID]; ok {
				rowIdx = i
			}
		}
		if rowIdx < 0 && sh.Node != "" {
			if i, ok := nodeNameRow[sh.Node]; ok {
				rowIdx = i
			}
		}
		if rowIdx < 0 {
			if sh.IsUnassigned() || (sh.Node == "" && sh.NodeID == "") {
				rowIdx = ensureUnassigned()
			} else {
				name := sh.Node
				if name == "" {
					name = sh.NodeID
				}
				id := "node:" + name
				if i, ok := rowByID[id]; ok {
					rowIdx = i
				} else {
					rows = append(rows, shardDistRow{
						ID:      id,
						Name:    name,
						ByIndex: map[string][]es.ShardInfo{},
					})
					rowIdx = len(rows) - 1
					rowByID[id] = rowIdx
					if sh.Node != "" {
						nodeNameRow[sh.Node] = rowIdx
					}
					if sh.NodeID != "" {
						nodeIDRow[sh.NodeID] = rowIdx
					}
				}
			}
		}
		r := &rows[rowIdx]
		if sh.Primary {
			r.Primaries++
		} else {
			r.Replicas++
		}
		r.ByIndex[sh.Index] = append(r.ByIndex[sh.Index], sh)
	}
	return rows, indices
}

// shardBlockColors picks the square's background, text and border colors:
// green STARTED, yellow initializing / recovering, blue relocating, gray
// unassigned. Primaries are solid while replicas are tinted, so both the
// state and primary / replica role stay readable at a glance.
func shardBlockColors(sh es.ShardInfo) (bg, fg, border s.Color) {
	tone := ""
	state := strings.ToUpper(strings.TrimSpace(sh.State))
	switch {
	case state == "STARTED":
		tone = "success"
	case state == "UNASSIGNED" || state == "":
		tone = "gray"
	case state == "INITIALIZING" || state == "RECOVERING" || state == "POST_RECOVERY":
		tone = "warning"
	case state == "RELOCATING" || state == "CLONING":
		tone = "accent"
	default:
		tone = "gray"
	}
	if tone == "gray" {
		base := s.Palette.TextMuted
		if sh.Primary {
			return base.Alpha(0.55), s.Palette.AccentText, base.Alpha(0.75)
		}
		return base.Alpha(0.14), base, base.Alpha(0.35)
	}
	base := toneColor(tone)
	if sh.Primary {
		return base, s.Palette.AccentText, base
	}
	return base.Alpha(0.18), base, base.Alpha(0.55)
}

func shardBlockTooltip(sh es.ShardInfo) string {
	parts := []string{
		sh.Index,
		fmt.Sprintf(tr("分片 %d"), sh.Shard),
		primaryReplicaLabel(sh.Primary),
		fmt.Sprintf("%s（%s）", shardStateLabel(sh.State), sh.State),
	}
	if sh.Node != "" {
		parts = append(parts, tr("节点")+": "+sh.Node)
	}
	if sh.UnassignedReason != "" {
		parts = append(parts, tr("原因")+": "+shardReasonLabel(sh.UnassignedReason))
	}
	return strings.Join(parts, " · ")
}

func shardSquare(sh es.ShardInfo, open func(es.ShardInfo)) {
	bg, fg, border := shardBlockColors(sh)
	tooltip := shardBlockTooltip(sh) + " · " + tr("点击查看分片详情")
	label := tr("查看分片") + " " + sh.Key()
	el := ui.Box().Style(
		s.Width(20), s.Height(20), s.MinWidth(20), s.MinHeight(20),
		s.Align(s.Center), s.Justify(s.Center),
		s.Radius(radiusSm), s.Background(bg),
		s.BorderWidth(1), s.BorderColor(border),
		s.Cursor(s.CursorPointer),
	).Tooltip(tooltip).Label(label).Children(func() {
		ui.Text(strconv.Itoa(sh.Shard)).Style(s.FontSize(fs(fontCaption)), s.FontWeight(s.Semibold), s.NoWrap(true), s.TextColor(fg))
	})
	if open != nil {
		el.OnClick(func() { open(sh) })
	}
}

func shardLegendItem(label string, bg, fg, border s.Color) {
	ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
		ui.Box().Style(s.Width(12), s.Height(12), s.Radius(radiusSm-1), s.Background(bg), s.BorderWidth(1), s.BorderColor(border))
		ui.Text(label).Style(tiny, muted)
	})
}

func shardDistributionLegend() {
	success := toneColor("success")
	warning := toneColor("warning")
	accent := toneColor("accent")
	gray := s.Palette.TextMuted
	ui.Row().Style(s.Align(s.Center), s.Gap(space3), s.Wrap(true)).Children(func() {
		shardLegendItem(tr("已就绪（STARTED）"), success, s.Palette.AccentText, success)
		shardLegendItem(tr("初始化 / 恢复中"), warning.Alpha(0.18), warning, warning.Alpha(0.55))
		shardLegendItem(tr("迁移中"), accent.Alpha(0.18), accent, accent.Alpha(0.55))
		shardLegendItem(tr("未分配（UNASSIGNED）"), gray.Alpha(0.14), gray, gray.Alpha(0.35))
		ui.Text(tr("实心方块 = 主分片，浅色方块 = 副本；方块数字为分片号")).Style(tiny, muted)
	})
}

// shardDistributionCard renders a node x index matrix of shard squares, with
// solid squares for primaries and tinted squares for replicas plus a row for
// unassigned shards. Clicking a square opens the shard detail dialog.
func shardDistributionCard(ov *es.Overview, open func(es.ShardInfo), collapsed *ui.Signal[map[string]bool],
	query *tableQueryState, pageSize func() int) {
	if ov == nil || len(ov.Shards) == 0 {
		return
	}
	rows, indices := buildShardDistribution(ov)
	if len(rows) == 0 || len(indices) == 0 {
		return
	}
	accessors := shardDistributionAccessors(indices)
	pager := newTablePager()
	ui.Column().Style(cardCol).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			cardToggleBtn(collapsed, "shard-dist", tr("展开或收起分片分布卡片"), tr("展开或收起分片分布"))
			ui.Text(tr("分片分布（节点 × 索引）")).Style(cardTitle).
				Tooltip(tr("行是节点、列是索引，单元格中的小方块代表分片；颜色表示状态，实心为主分片、浅色为副本；点击方块查看分片详情，横向滚动查看全部索引"))
			ui.Text(trf("%d 个节点 · %d 个索引 · %d 个分片", len(ov.Nodes), len(indices), len(ov.Shards))).Style(hintStyle)
			ui.Spacer()
			tableQueryControlsInline(tr("分片分布"), query, tableToolColumns(accessors))
		})
		ui.Show(func() bool { return cardExpanded(collapsed, "shard-dist") }, func() {
			shardDistributionLegend()
			ui.Dynamic(func() {
				shown := applyTableQuery(rows, accessors, query)
				if len(shown) == 0 {
					ui.Text(tr("没有符合筛选条件的分片")).Style(hintStyle)
					return
				}
				maxBlocks := map[string]int{}
				for _, r := range rows {
					for idx, shards := range r.ByIndex {
						if n := len(shards); n > maxBlocks[idx] {
							maxBlocks[idx] = n
						}
					}
				}
				pageRows, start, end, current, pages := slicePage(pager, shown, pageSize())
				height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
				ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
					cols := []ui.TableColumn{
						{ID: "node", Title: tr("节点"), Width: 160, Frozen: true, Sortable: true},
						{ID: "primaries", Title: tr("主分片"), Width: 64, Align: s.End, Sortable: true},
						{ID: "replicas", Title: tr("副本"), Width: 64, Align: s.End, Sortable: true},
						{ID: "total", Title: tr("合计"), Width: 64, Align: s.End, Sortable: true},
					}
					for _, idx := range indices {
						width := float32(112)
						if n := maxBlocks[idx]; n > 0 {
							if w := float32(n*24 + 20); w > width {
								width = w
							}
						}
						cols = append(cols, ui.TableColumn{ID: "idx:" + idx, Title: idx, Width: width, Sortable: true})
					}
					tbl := ui.Table(pageRows, func(r shardDistRow) string { return r.ID }, cols, func(r shardDistRow, col int) {
						switch col {
						case 0:
							ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
								style := s.Of(small, s.FontWeight(s.Medium), s.SingleLine(true))
								if r.Unassigned {
									style = s.Of(style, s.TextColor(s.Palette.Warning))
								}
								ui.Text(r.Name).Style(style).Tooltip(r.Name)
								if r.Master {
									pill("★", "accent")
								}
							})
						case 1:
							ui.Text(strconv.Itoa(r.Primaries)).Style(small, s.NoWrap(true))
						case 2:
							ui.Text(strconv.Itoa(r.Replicas)).Style(small, s.NoWrap(true))
						case 3:
							ui.Text(strconv.Itoa(r.Primaries+r.Replicas)).Style(small, s.NoWrap(true))
						default:
							idx := indices[col-4]
							shards := r.ByIndex[idx]
							if len(shards) == 0 {
								ui.Text("-").Style(small, muted)
								return
							}
							ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
								for _, sh := range shards {
									shardSquare(sh, open)
								}
							})
						}
					}).RowHeight(30).SortBy(query.orders).Label(tr("分片分布")).Style(s.Grow(1), s.MinHeight(0))
					tbl.Rows.Selectable()
				})
				renderTablePager(pager.page, current, pages, start, end, len(shown))
			})
		})
	})
}

// shardDiskLocation resolves the disk paths of the node holding a shard so
// the index detail dialog can show where that shard's data lives.
func shardDiskLocation(nodes []es.NodeInfo, sh es.ShardInfo) string {
	for _, n := range nodes {
		matched := (sh.NodeID != "" && n.ID == sh.NodeID) || (sh.Node != "" && n.Name == sh.Node)
		if !matched {
			continue
		}
		if len(n.Disks) == 0 {
			return "-"
		}
		var locs []string
		seen := map[string]bool{}
		for _, d := range n.Disks {
			loc := diskLocationText(d)
			if loc == "" || loc == "-" || seen[loc] {
				continue
			}
			seen[loc] = true
			locs = append(locs, loc)
		}
		if len(locs) == 0 {
			return "-"
		}
		return strings.Join(locs, ", ")
	}
	return "-"
}
