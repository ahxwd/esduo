// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

func formatCreationDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "-"
	}
	ms, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || ms <= 0 {
		return raw
	}
	return time.UnixMilli(ms).Format("2006-01-02 15:04:05")
}

func refreshIntervalText(raw string) string {
	raw = strings.TrimSpace(raw)
	switch raw {
	case "":
		return tr("1s（默认）")
	case "-1":
		return tr("-1（关闭自动刷新）")
	default:
		return raw
	}
}

func indexSummaryFor(rt *state.ProfileRuntime, name string) (es.IndexSummary, bool) {
	ov := rt.Overview.Get()
	if ov == nil {
		return es.IndexSummary{}, false
	}
	for _, idx := range ov.Indices {
		if idx.Name == name {
			return idx, true
		}
	}
	return es.IndexSummary{}, false
}

// indexDetailDialog shows an index's attributes, refresh interval, flattened
// _settings, and the disk locations of its shards.
func indexDetailDialog(st *state.AppState, rt *state.ProfileRuntime, target *ui.Signal[string],
	loading *ui.Signal[bool], errSig *ui.Signal[string], result *ui.Signal[*es.IndexDetail],
	rawOpen *ui.Signal[bool], retry func(string)) {
	appDialogFor(target, st, func(index string, panel ui.Element) {
		panel.Label(tr("索引详情") + " " + index)
		panel.Style(dialogAboutHalfWindowStyle(920), s.Height(740), s.MaxHeight(820), s.Padding(18), s.Gap(space2))
		c := ui.Current()
		shardQuery := newTableQueryState()
		shardPager := newTablePager()
		shardCols := pickTableColumns(shardAccessors(connAddrFor(st), func(sh es.ShardInfo) string {
			ov := rt.Overview.Peek()
			if ov == nil {
				return "-"
			}
			return shardDiskLocation(ov.Nodes, sh)
		}, false), "shard", "type", "state", "node", "docs", "store", "location")

		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("索引详情")).Style(pageTitle)
			ui.Text(index).Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Accent)).Selectable()
			ui.Dynamic(func() {
				if idx, ok := indexSummaryFor(rt, index); ok {
					pill(healthLabel(idx.Health), indexHealthTone(idx.Health))
					if idx.IsClosed() {
						pill(tr("关闭"), "warning")
					} else {
						pill(tr("打开"), "success")
					}
				}
			})
		})

		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Selectable().Children(func() {
			ui.Column().Style(s.Gap(space3)).Children(func() {
				ui.Column().Style(cardCol).Children(func() {
					ui.Text(tr("索引基本信息")).Style(cardTitle)
					ui.Dynamic(func() {
						rows := [][2]string{
							{tr("连接地址"), connAddrFor(st)},
							{tr("索引名称"), index},
						}
						if idx, ok := indexSummaryFor(rt, index); ok {
							status := tr("打开")
							if idx.IsClosed() {
								status = tr("关闭")
							}
							aliases := "-"
							if len(idx.Aliases) > 0 {
								aliases = strings.Join(idx.Aliases, ", ")
							}
							rows = append(rows,
								[2]string{tr("健康"), healthLabel(idx.Health)},
								[2]string{tr("状态"), status},
								[2]string{tr("主分片数"), itoa(idx.Pri)},
								[2]string{tr("副本数"), itoa(idx.Rep)},
								[2]string{tr("文档数"), formatExact(idx.DocsCount)},
								[2]string{tr("已删除文档"), formatExact(idx.DocsDeleted)},
								[2]string{tr("总存储"), formatBytes(idx.StoreSizeBytes)},
								[2]string{tr("主分片存储"), formatBytes(idx.NonReplicaStoreSizeBytes())},
								[2]string{tr("副本存储"), formatBytes(idx.ReplicaStoreSizeBytes())},
								[2]string{tr("别名"), aliases},
							)
						} else {
							rows = append(rows, [2]string{tr("健康"), "-"})
						}
						kvGrid(rows)
					})
				})

				ui.Column().Style(cardCol).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
						ui.Text(tr("索引属性（_settings）")).Style(cardTitle)
						ui.Text("GET /{index}/_settings?flat_settings=true").Style(tiny, muted)
						ui.Spacer()
						ui.Show(loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
						ui.Button(tr("重新加载")).Style(smallBtn).Disabled(loading).OnClick(func() { retry(index) })
					})
					ui.Show(func() bool { return loading.Get() && result.Get() == nil && errSig.Get() == "" }, func() {
						ui.Text(tr("正在加载索引设置…")).Style(hintStyle)
					})
					errorBanner(func() string { return errSig.Get() })
					ui.Show(func() bool { return result.Get() != nil }, func() {
						ui.Dynamic(func() {
							detail := result.Get()
							if detail == nil {
								return
							}
							rows := [][2]string{
								{tr("刷新间隔（refresh_interval）"), refreshIntervalText(detail.RefreshInterval)},
								{tr("创建时间"), formatCreationDate(detail.CreationDate)},
								{tr("UUID"), dash(detail.UUID)},
								{tr("提供的名称（provided_name）"), dash(detail.ProvidedName)},
								{tr("创建版本（version.created）"), dash(detail.VersionCreated)},
								{tr("存储类型（store.type）"), dash(detail.StoreType)},
								{tr("编解码器（codec）"), dash(detail.Codec)},
								{tr("设置项数量"), itoa(len(detail.List))},
							}
							kvGrid(rows)

							ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
								ui.Text(tr("全部索引设置")).Style(fieldLabelStyle)
								ui.Spacer()
								ui.Button(tr("复制设置 JSON")).Style(ghostBtn).OnClick(func() {
									c.WriteClipboard(detail.RawSettings)
									c.Toast(tr("已复制索引设置 JSON"))
								})
								ui.Show(func() bool { return !rawOpen.Get() }, func() {
									ui.Button(tr("查看原始设置 JSON")).Style(ghostBtn).OnClick(func() { rawOpen.Set(true) })
								})
								ui.Show(rawOpen, func() {
									ui.Button(tr("收起原始设置 JSON")).Style(ghostBtn).OnClick(func() { rawOpen.Set(false) })
								})
							})
							if len(detail.List) == 0 {
								ui.Text(tr("该索引没有返回设置项")).Style(hintStyle)
							} else {
								ui.Box().Style(insetBox, s.Width(s.Fill)).Children(func() {
									ui.Column().Style(s.Gap(space1)).Children(func() {
										for _, item := range detail.List {
											ui.Row().Style(s.Align(s.Start), s.Gap(space2)).Children(func() {
												ui.Text(item.Key).Style(s.Width(260), s.NoShrink(true), hintStyle)
												ui.Text(item.Value).Style(small, s.Grow(1), s.BreakAll(true))
											})
										}
									})
								})
							}
							ui.Show(rawOpen, func() {
								ui.Box().Style(insetBox, s.Height(200), s.Padding(0)).Children(func() {
									ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(space2, space3)).Selectable().Children(func() {
										ui.Text(detail.RawSettings).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true)).Selectable()
									})
								})
							})
						})
					})
				})

				ui.Column().Style(cardCol).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
						ui.Text(tr("分片磁盘位置")).Style(cardTitle)
						ui.Spacer()
						tableQueryControlsInline(tr("索引分片磁盘位置"), shardQuery, tableToolColumns(shardCols))
					})
					ui.Text(tr("根据分片所在节点 GET _nodes/stats/fs 的 fs.data[] 数据目录 / 挂载点推断；Elasticsearch 不通过 API 暴露单个索引的磁盘目录。")).Style(tiny, muted)
					ui.Dynamic(func() {
						ov := rt.Overview.Get()
						var shards []es.ShardInfo
						if ov != nil {
							for _, sh := range ov.Shards {
								if sh.Index == index {
									shards = append(shards, sh)
								}
							}
						}
						if len(shards) == 0 {
							ui.Text(tr("暂无该索引的分片信息（索引可能已关闭，或请先刷新集群概览）")).Style(hintStyle)
							return
						}
						shown := applyTableQuery(shards, shardCols, shardQuery)
						if len(shown) == 0 {
							ui.Text(tr("没有符合筛选条件的分片")).Style(hintStyle)
							return
						}
						pageRows, start, end, current, pages := slicePage(shardPager, shown, st.Prefs.Get().EffectiveDefaultSize())
						height := fitTableHeight(len(pageRows), 30, 1, len(pageRows))
						ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(height)).Children(func() {
							cols := []ui.TableColumn{
								{ID: "shard", Title: tr("分片"), Width: 56, Align: s.End, Sortable: true},
								{ID: "type", Title: tr("类型"), Width: 76, Sortable: true},
								{ID: "state", Title: tr("状态"), Width: 92, Sortable: true},
								{ID: "node", Title: tr("节点"), Width: 130, Sortable: true},
								{ID: "docs", Title: tr("文档数"), Width: 96, Align: s.End, Sortable: true},
								{ID: "store", Title: tr("存储"), Width: 90, Align: s.End, Sortable: true},
								{ID: "location", Title: tr("磁盘位置"), Width: 0, MinWidth: 200, Sortable: true},
							}
							tbl := ui.Table(pageRows, func(sh es.ShardInfo) string { return sh.Key() }, cols, func(sh es.ShardInfo, col int) {
								switch col {
								case 0:
									ui.Textf("%d", sh.Shard).Style(small, s.NoWrap(true))
								case 1:
									if sh.Primary {
										pill(tr("主分片"), "accent")
									} else {
										pill(tr("副本"), "")
									}
								case 2:
									pill(shardStateLabel(sh.State), shardStateTone(sh.State))
								case 3:
									node := sh.Node
									if node == "" {
										node = "<" + tr("未分配") + ">"
									}
									ui.Text(node).Style(small, s.SingleLine(true)).Tooltip(node)
								case 4:
									ui.Text(formatExact(sh.Docs)).Style(small, s.NoWrap(true))
								case 5:
									ui.Text(formatBytes(sh.StoreBytes)).Style(small, s.NoWrap(true))
								case 6:
									loc := shardDiskLocation(ov.Nodes, sh)
									ui.Text(loc).Style(small, s.SingleLine(true)).Tooltip(loc)
								}
							}).RowHeight(30).SortBy(shardQuery.orders).Label(tr("索引分片磁盘位置")).Style(s.Grow(1), s.MinHeight(0))
							tbl.Rows.Selectable()
						})
						renderTablePager(shardPager.page, current, pages, start, end, len(shown))
					})
				})
			})
		})

		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("关闭")).Style(smallBtn).OnClick(func() { target.Set("") })
		})
	})
}
