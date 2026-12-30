// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// IndicesView renders the index management page: a filterable index table
// with a per-row action menu (browse, aliases, refresh, flush, optimize,
// open/close, analyze, delete) and the create-index dialog.
func IndicesView(st *state.AppState, tab state.WorkspaceTab) {
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("连接配置已被删除")).Style(hintStyle)
		})
		return
	}
	rt := st.Runtime(p.ID)
	c := ui.Current()

	selected := ui.NewSignal("")
	indexQuery := ui.NewSignal("")
	healthFilter := ui.NewSignal("")
	tableQuery := newTableQueryState()
	indexAccessors := indexSummaryAccessors()
	createOpen := ui.NewSignal(false)
	deleteTarget := ui.NewSignal("")
	forceTarget := ui.NewSignal("")
	aliasTarget := ui.NewSignal("")
	analyzeTarget := ui.NewSignal("")
	detailTarget := ui.NewSignal("")
	detailLoading := ui.NewSignal(false)
	detailErr := ui.NewSignal("")
	detailResult := ui.NewSignal[*es.IndexDetail](nil)
	detailRawOpen := ui.NewSignal(false)
	detailSeq := 0
	openDetail := func(name string) {
		if strings.TrimSpace(name) == "" {
			return
		}
		detailSeq++
		seq := detailSeq
		detailErr.Set("")
		detailResult.Set(nil)
		detailRawOpen.Set(false)
		detailLoading.Set(true)
		detailTarget.Set(name)
		st.FetchIndexDetail(c, p.ID, name, func(detail *es.IndexDetail, err error) {
			if seq != detailSeq || detailTarget.Peek() != name {
				return
			}
			detailLoading.Set(false)
			if err != nil {
				detailErr.Set(err.Error())
				return
			}
			detailResult.Set(detail)
		})
	}

	filterActive := func() bool {
		return strings.TrimSpace(indexQuery.Get()) != "" || healthFilter.Get() != "" || tableQuery.hasActiveQuery()
	}
	baseRows := ui.NewMemoFunc(func() []es.IndexSummary {
		ov := rt.Overview.Get()
		if ov == nil {
			return nil
		}
		q := strings.TrimSpace(indexQuery.Get())
		health := healthFilter.Get()
		if q == "" && health == "" {
			return ov.Indices
		}
		out := make([]es.IndexSummary, 0, len(ov.Indices))
		for _, idx := range ov.Indices {
			if !indexMatchesQuery(idx, q) {
				continue
			}
			if !indexMatchesHealthFilter(idx, health) {
				continue
			}
			out = append(out, idx)
		}
		return out
	}, nil)
	rows := ui.NewMemoFunc(func() []es.IndexSummary {
		return applyTableQuery(baseRows.Get(), indexAccessors, tableQuery)
	}, nil)

	summary := ui.NewMemoFunc(func() string {
		ov := rt.Overview.Get()
		if ov == nil {
			return ""
		}
		var docs, store, priStore, replicaStore int64
		open, closed := 0, 0
		for _, idx := range ov.Indices {
			docs += idx.DocsCount
			store += idx.StoreSizeBytes
			priStore += idx.NonReplicaStoreSizeBytes()
			replicaStore += idx.ReplicaStoreSizeBytes()
			if idx.IsClosed() {
				closed++
			} else {
				open++
			}
		}
		return trf("共 %d 个索引（%d 打开 / %d 关闭）· %s 文档 · 总存储 %s · 主分片存储 %s · 副本存储 %s",
			len(ov.Indices), open, closed, formatExact(docs), formatBytes(store), formatBytes(priStore), formatBytes(replicaStore))
	}, nil)

	ui.Column().Style(fillCol).Children(func() {
		// Header.
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tr("索引管理")).Style(pageTitle).
				Tooltip(tr("双击行浏览文档；点击“索引详情”或右键行查看设置、刷新间隔、磁盘位置与分片分布，右键还可执行别名、刷新、Flush、Optimize、分词、打开 / 关闭与删除等操作。查询与排序文档请使用“结构化查询”或“任意请求”。"))
			ui.Text(p.Name).Style(small, muted)
			ui.Text(summary.Get).Style(hintStyle, s.SingleLine(true))
			ui.Spacer()
			ui.Show(rt.OverviewLoading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Button(tr("刷新")).Style(smallBtn).Disabled(rt.OverviewLoading).OnClick(func() {
				st.RefreshOverview(c, p.ID)
			})
			ui.PrimaryButton(tr("新建索引")).Style(smallBtn).OnClick(func() { createOpen.Set(true) })
		})

		// Filter toolbar + hint + error.
		ui.Column().Style(s.Padding(space2, space4, 0, space4), s.Gap(space2)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.SearchField(indexQuery).Placeholder(tr("按索引名或别名过滤…")).Label(tr("过滤索引")).
					Style(s.Width(280), s.MinHeight(rowHeight))
				ui.Dynamic(func() {
					ov := rt.Overview.Get()
					if ov == nil {
						return
					}
					_, _, _, hasAnomaly := indexFilterCounts(ov.Indices)
					selectedHealth := healthFilter.Get()
					if hasAnomaly || selectedHealth != "" {
						indexHealthFilterChips(healthFilter, ov.Indices)
					}
				})
				ui.Show(func() bool {
					return strings.TrimSpace(indexQuery.Get()) != "" || healthFilter.Get() != ""
				}, func() {
					ui.Button(tr("清除索引筛选")).Label(tr("清除索引筛选")).Style(ghostBtn).OnClick(func() {
						indexQuery.Set("")
						healthFilter.Set("")
					})
				})
				ui.Spacer()
				ui.Text(func() string {
					if !filterActive() {
						return ""
					}
					ov := rt.Overview.Get()
					if ov == nil {
						return ""
					}
					return trf("显示 %d / %d 个索引", len(rows.Get()), len(ov.Indices))
				}).Style(hintStyle, s.NoWrap(true))
				ui.Show(func() bool { return tableQuery.hasActiveQuery() }, func() {
					ui.Button(tr("清除筛选排序")).Style(ghostBtn).Label(tr("清除筛选排序")).OnClick(func() {
						tableQuery.clearAll()
					})
				})
				tableQueryControlsInline(tr("索引列表"), tableQuery, tableToolColumns(indexAccessors))
			})
			errorBanner(func() string { return rt.OverviewError.Get() })
		})

		// Table area: the index table fills the remaining workspace height
		// and scrolls internally, so its bottom always stays visible and it
		// reaches the bottom of the detail pane on tall windows.
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(space2, space4, space3, space4)).Children(func() {
			ui.Show(func() bool {
				return rt.Overview.Get() == nil && !rt.OverviewLoading.Get() && rt.OverviewError.Get() == ""
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(180), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("暂无索引数据，点击右上角“刷新”重新加载。")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return rt.Overview.Get() == nil && rt.OverviewLoading.Get() }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(180), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Row().Style(s.Gap(space2), s.Align(s.Center)).Children(func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
						ui.Text(tr("正在加载索引列表…")).Style(hintStyle)
					})
				})
			})
			ui.Show(func() bool { return rt.Overview.Get() != nil }, func() {
				ui.Show(func() bool { return len(rows.Get()) == 0 }, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(180), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(func() string {
							if filterActive() {
								return tr("没有匹配的索引")
							}
							return tr("集群中还没有索引，点击右上角“新建索引”创建第一个索引。")
						}).Style(hintStyle)
					})
				})
				ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
					ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Box().Style(tableBox, s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
							cols := []ui.TableColumn{
								{ID: "name", Title: tr("索引名称"), Width: 0, MinWidth: 160, Sortable: true},
								{ID: "health", Title: tr("健康"), Width: 70, Sortable: true},
								{ID: "status", Title: tr("状态"), Width: 64, Sortable: true},
								{ID: "pri", Title: tr("主分片"), Width: 62, Align: s.End, Sortable: true},
								{ID: "rep", Title: tr("副本"), Width: 56, Align: s.End, Sortable: true},
								{ID: "docs", Title: tr("文档数"), Width: 96, Align: s.End, Sortable: true},
								{ID: "deleted", Title: tr("已删除文档"), Width: 92, Align: s.End, Sortable: true},
								{ID: "pri_store", Title: tr("主分片存储"), Width: 100, Align: s.End, Sortable: true},
								{ID: "replica_store", Title: tr("副本存储"), Width: 100, Align: s.End, Sortable: true},
								{ID: "aliases", Title: tr("别名"), Width: 140, Sortable: true},
								{Title: tr("详情"), Width: 96},
							}
							tbl := ui.Table(rows, func(idx es.IndexSummary) string { return idx.Name }, cols, func(idx es.IndexSummary, col int) {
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
								case "deleted":
									ui.Text(formatExact(idx.DocsDeleted)).Style(small, muted, s.NoWrap(true))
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
								default:
									ui.Button(tr("索引详情")).Style(ghostBtn).Label(tr("索引详情") + " " + idx.Name).OnClick(func() {
										openDetail(idx.Name)
									})
								}
							}).RowHeight(30).Select(selected).SortBy(tableQuery.orders).Label(tr("索引列表")).
								OnActivate(func(idx es.IndexSummary) {
									st.OpenBrowserTab(c, idx.Name)
								}).
								CellMenu(func(m *ui.Menu, idx es.IndexSummary, col int) {
									indexRowMenu(m, st, p.ID, idx, c, aliasTarget, analyzeTarget, forceTarget, deleteTarget, openDetail)
								}).
								Style(s.Width(s.Fill), s.Height(s.Fill))
							tbl.Rows.Selectable()
						})
					})
				})
			})
		})
	})

	createIndexDialog(st, p.ID, createOpen)
	deleteIndexDialog(st, p.ID, deleteTarget)
	forceMergeDialog(st, p.ID, forceTarget)
	aliasDialog(st, p.ID, aliasTarget, rt)
	analyzeDialog(st, p.ID, analyzeTarget)
	indexDetailDialog(st, rt, detailTarget, detailLoading, detailErr, detailResult, detailRawOpen, openDetail)
}

// indexRowMenu fills the right-click / context menu of one index table row.
func indexRowMenu(m *ui.Menu, st *state.AppState, profileID string, idx es.IndexSummary, c *ui.Context,
	aliasTarget, analyzeTarget, forceTarget, deleteTarget *ui.Signal[string], detailOpen func(string)) {
	m.Item(tr("浏览文档")).OnClick(func() { st.OpenBrowserTab(c, idx.Name) })
	m.Item(tr("索引详情")).OnClick(func() { detailOpen(idx.Name) })
	m.Separator()
	m.Item(tr("管理别名…")).OnClick(func() { aliasTarget.Set(idx.Name) })
	m.Item(tr("测试分词…")).OnClick(func() { analyzeTarget.Set(idx.Name) })
	m.Separator()
	if idx.IsClosed() {
		m.Item(tr("打开索引")).OnClick(func() {
			st.RunIndexAction(c, profileID, idx.Name, "open")
		})
	} else {
		m.Item(tr("刷新（Refresh）")).OnClick(func() {
			st.RunIndexAction(c, profileID, idx.Name, "refresh")
		})
		m.Item(tr("Flush")).OnClick(func() {
			st.RunIndexAction(c, profileID, idx.Name, "flush")
		})
		m.Item(tr("Optimize（Force Merge）…")).OnClick(func() { forceTarget.Set(idx.Name) })
		m.Item(tr("关闭索引")).OnClick(func() {
			st.RunIndexAction(c, profileID, idx.Name, "close")
		})
	}
	m.Separator()
	p, hasProfile := st.Profile(profileID)
	readOnly := !hasProfile || p.ReadOnly
	del := m.Item(tr("删除索引…")).Danger()
	if readOnly {
		del.Disabled(true).Tooltip(tr("只读模式已开启，禁止删除索引"))
	} else {
		del.OnClick(func() { deleteTarget.Set(idx.Name) })
	}
}

func createIndexDialog(st *state.AppState, profileID string, open *ui.Signal[bool]) {
	appDialog(open, st, func(panel ui.Element) {
		panel.Label(tr("新建索引"))
		panel.Style(s.Width(500), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		name := ui.NewSignal("")
		shards := ui.NewSignal("1")
		replicas := ui.NewSignal("1")
		formErr := ui.NewSignal("")

		submit := func() {
			n := strings.TrimSpace(name.Get())
			if err := es.ValidateIndexName(n); err != nil {
				formErr.Set(err.Error())
				return
			}
			sh, err1 := strconv.Atoi(strings.TrimSpace(shards.Get()))
			if err1 != nil || sh < 1 || sh > 1024 {
				formErr.Set(tr("主分片数需为 1–1024 的整数"))
				return
			}
			rep, err2 := strconv.Atoi(strings.TrimSpace(replicas.Get()))
			if err2 != nil || rep < 0 || rep > 1024 {
				formErr.Set(tr("副本数需为 0–1024 的整数"))
				return
			}
			formErr.Set("")
			open.Set(false)
			st.CreateIndex(c, profileID, n, sh, rep)
		}

		ui.Text(tr("新建索引")).Style(pageTitle).Tooltip(tr("索引名称须为小写，且不能包含空格、逗号、引号、* ? \" < > | / \\ 等字符，也不能以 - _ + 开头。"))
		field(tr("索引名称 *"), tr("例如 logs-2026.01"), func() {
			ui.TextInput(name).Placeholder("logs-2026.01").OnSubmit(submit).Label(tr("索引名称")).Style(s.Width(s.Fill))
		})
		ui.Row().Style(s.Gap(space3)).Children(func() {
			ui.Column().Style(s.Gap(space1)).Children(func() {
				ui.Text(tr("主分片数")).Style(fieldLabelStyle)
				ui.TextInput(shards).Placeholder("1").Label(tr("主分片数")).Style(s.Width(130))
			})
			ui.Column().Style(s.Gap(space1)).Children(func() {
				ui.Text(tr("副本数")).Style(fieldLabelStyle)
				ui.TextInput(replicas).Placeholder("1").Label(tr("副本数")).Style(s.Width(130))
			})
		})
		ui.Text(tr("副本数为 0 时集群健康可能显示 yellow；创建时会发送 PUT /{index} 与 settings。")).Style(tiny, muted)
		errorBanner(func() string { return formErr.Get() })
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { open.Set(false) })
			ui.PrimaryButton(tr("创建索引")).Style(smallBtn).OnClick(submit)
		})
	})
}

func deleteIndexDialog(st *state.AppState, profileID string, target *ui.Signal[string]) {
	typed := ui.NewSignal("")
	// A confirmation from an earlier index must never enable a later delete.
	ui.Watch(target.Get, func(name, prev string) {
		if name != "" && name != prev {
			typed.Set("")
		}
	})
	appDialogFor(target, st, func(name string, panel ui.Element) {
		panel.Label(tr("删除索引"))
		panel.Style(s.Width(500), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		p, ok := st.Profile(profileID)
		readOnly := !ok || p.ReadOnly
		confirmed := func() bool {
			return !readOnly && deleteConfirmOK(typed)
		}
		ui.Text(tr("删除索引")).Style(pageTitle)
		ui.Text(fmt.Sprintf(tr("确定删除索引 “%s” 吗？该操作不可恢复，索引中的全部文档与配置都会被删除。"), name)).
			Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Danger), s.LineHeight(1.5)).Selectable()
		if readOnly {
			ui.Text(tr("只读模式已开启，禁止删除索引")).
				Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Warning))
		} else {
			deleteConfirmField(typed, tr("索引"), name)
		}
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() {
				typed.Set("")
				target.Set("")
			})
			ui.Button(tr("确认删除")).Style(primaryDanger).Disabled(func() bool { return !confirmed() }).OnClick(func() {
				if !confirmed() {
					return
				}
				target.Set("")
				typed.Set("")
				st.DeleteIndex(c, profileID, name)
			})
		})
	})
}

func forceMergeDialog(st *state.AppState, profileID string, target *ui.Signal[string]) {
	appDialogFor(target, st, func(name string, panel ui.Element) {
		panel.Label(tr("Optimize（Force Merge）"))
		panel.Style(s.Width(540), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		maxSegments := ui.NewSignal("1")
		onlyExpunge := ui.NewSignal(false)
		flush := ui.NewSignal(false)
		formErr := ui.NewSignal("")

		submit := func() {
			opt := es.ForceMergeOptions{OnlyExpungeDelete: onlyExpunge.Get(), Flush: flush.Get()}
			if raw := strings.TrimSpace(maxSegments.Get()); raw != "" {
				n, err := strconv.Atoi(raw)
				if err != nil || n < 1 {
					formErr.Set(tr("最大段数需为大于 0 的整数，留空则使用集群默认值"))
					return
				}
				opt.MaxSegments = n
			}
			formErr.Set("")
			target.Set("")
			st.ForceMergeIndex(c, profileID, name, opt)
		}

		ui.Text(tr("Optimize（Force Merge）")).Style(pageTitle)
		ui.Text(fmt.Sprintf(tr("对索引 “%s” 执行 _forcemerge，合并段并回收已删除文档的空间。该操作可能耗时较长并占用磁盘 IO，请避免在业务高峰执行。"), name)).
			Style(small, muted, s.LineHeight(1.5)).Selectable()
		field(tr("最大段数（max_num_segments）"), tr("合并后每个分片的目标段数；留空则不指定，使用集群默认行为。"), func() {
			ui.TextInput(maxSegments).Placeholder("1").Label(tr("最大段数")).Style(s.Width(140))
		})
		ui.Switch(onlyExpunge, tr("仅清理已删除文档（only_expunge_deletes）"))
		ui.Switch(flush, tr("合并完成后执行 flush（flush）"))
		errorBanner(func() string { return formErr.Get() })
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { target.Set("") })
			ui.PrimaryButton(tr("执行 Optimize")).Style(smallBtn).OnClick(submit)
		})
	})
}

func aliasDialog(st *state.AppState, profileID string, target *ui.Signal[string], rt *state.ProfileRuntime) {
	appDialogFor(target, st, func(index string, panel ui.Element) {
		panel.Label(tr("管理别名"))
		panel.Style(s.Width(620), s.MaxWidth(620), s.Height(560), s.MaxHeight(640), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		aliasInput := ui.NewSignal("")
		formErr := ui.NewSignal("")

		add := func() {
			alias := strings.TrimSpace(aliasInput.Get())
			if alias == "" {
				formErr.Set(tr("请输入要添加的别名"))
				return
			}
			if alias == index {
				formErr.Set(tr("别名不能与索引同名"))
				return
			}
			formErr.Set("")
			aliasInput.Set("")
			st.AddAlias(c, profileID, index, alias)
		}

		ui.Text(tr("管理别名")).Style(pageTitle)
		ui.Text(trf("索引：%s", index)).Style(small, s.TextColor(s.Palette.Accent)).Selectable()
		ui.Text(tr("为索引添加或移除别名，变更通过 POST _aliases 立即作用到集群。")).Style(hintStyle)
		ui.Column().Style(s.Gap(space1)).Children(func() {
			ui.Text(tr("已有别名")).Style(fieldLabelStyle)
			ui.Dynamic(func() {
				ov := rt.Overview.Get()
				var aliases []string
				if ov != nil {
					for _, idx := range ov.Indices {
						if idx.Name == index {
							aliases = idx.Aliases
							break
						}
					}
				}
				if len(aliases) == 0 {
					ui.Text(tr("该索引当前没有别名")).Style(hintStyle)
					return
				}
				ui.Column().Style(s.Gap(space1)).Children(func() {
					for _, a := range aliases {
						a := a
						ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(3, space2), s.Radius(radiusSm), s.Background(s.Palette.Background)).Children(func() {
							ui.Text(a).Style(small, s.Grow(1), s.SingleLine(true)).Selectable()
							ui.Button(tr("移除")).Style(dangerBtn).Label(tr("移除别名 ") + a).OnClick(func() {
								st.RemoveAlias(c, profileID, index, a)
							})
						})
					}
				})
			})
		})
		ui.Row().Style(s.Align(s.End), s.Gap(space2)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(space1)).Children(func() {
				ui.Text(tr("新别名")).Style(fieldLabelStyle)
				ui.TextInput(aliasInput).Placeholder(tr("输入要添加的别名")).OnSubmit(add).Label(tr("新别名")).Style(s.Width(s.Fill))
			})
			ui.PrimaryButton(tr("添加别名")).Style(smallBtn).OnClick(add)
		})
		errorBanner(func() string { return formErr.Get() })
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Button(tr("关闭")).Style(smallBtn).OnClick(func() { target.Set("") })
		})
	})
}

func analyzeDialog(st *state.AppState, profileID string, target *ui.Signal[string]) {
	appDialogFor(target, st, func(index string, panel ui.Element) {
		panel.Label(tr("测试分词"))
		panel.Style(s.Width(720), s.MaxWidth(720), s.Height(620), s.MaxHeight(700), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		analyzer := ui.NewSignal("")
		text := ui.NewSignal("")
		loading := ui.NewSignal(false)
		errText := ui.NewSignal("")
		tokens := ui.NewSignalFunc([]es.AnalyzeToken{}, slices.Equal)
		tableQuery := newTableQueryState()
		tokenAccessors := analyzeTokenAccessors()

		run := func() {
			if strings.TrimSpace(text.Get()) == "" {
				errText.Set(tr("请填写要分词的文本"))
				return
			}
			errText.Set("")
			loading.Set(true)
			st.AnalyzeText(c, profileID, index, strings.TrimSpace(analyzer.Get()), text.Get(), func(toks []es.AnalyzeToken, err error) {
				loading.Set(false)
				if err != nil {
					errText.Set(err.Error())
					tokens.Set([]es.AnalyzeToken{})
					return
				}
				tokens.Set(toks)
			})
		}

		ui.Text(tr("测试分词（_analyze）")).Style(pageTitle)
		ui.Text(trf("索引：%s · POST /%s/_analyze", index, index)).Style(hintStyle).Selectable()
		ui.Row().Style(s.Align(s.End), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Width(180), s.Gap(space1)).Children(func() {
				ui.Text(tr("分词器（可选）")).Style(fieldLabelStyle)
				ui.TextInput(analyzer).Placeholder("standard").Label(tr("分词器")).Style(s.Width(s.Fill))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(220), s.Gap(space1)).Children(func() {
				ui.Text(tr("待分词文本")).Style(fieldLabelStyle)
				ui.TextInput(text).Placeholder(tr("输入文本查看分词结果")).OnSubmit(run).Label(tr("待分词文本")).Style(s.Width(s.Fill))
			})
			ui.PrimaryButton(tr("分词")).Style(smallBtn).Disabled(loading).OnClick(run)
			ui.Show(loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
		})
		errorBanner(func() string { return errText.Get() })
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return trf("分词结果（%d 个 token）", len(tokens.Get())) }).Style(fieldLabelStyle)
			ui.Spacer()
			ui.Show(func() bool { return len(tokens.Get()) > 0 }, func() {
				tableQueryControlsInline(tr("分词结果"), tableQuery, tableToolColumns(tokenAccessors))
			})
		})
		ui.Show(func() bool { return len(tokens.Get()) == 0 }, func() {
			ui.Box().Style(insetBox).Children(func() {
				ui.Text(tr("输入文本并点击“分词”，结果会显示在这里。")).Style(hintStyle)
			})
		})
		ui.Show(func() bool { return len(tokens.Get()) > 0 }, func() {
			ui.Box().Style(tableBox, s.Width(s.Fill), s.Grow(1), s.MinHeight(140)).Children(func() {
				ui.Dynamic(func() {
					shown := applyTableQuery(tokens.Get(), tokenAccessors, tableQuery)
					if len(shown) == 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
							ui.Text(tr("没有符合筛选条件的分词结果")).Style(hintStyle)
						})
						return
					}
					cols := []ui.TableColumn{
						{ID: "position", Title: tr("位置"), Width: 64, Align: s.End, Sortable: true},
						{ID: "token", Title: tr("Token"), Width: 0, MinWidth: 160, Sortable: true},
						{ID: "type", Title: tr("类型"), Width: 120, Sortable: true},
						{ID: "start", Title: tr("起始偏移"), Width: 90, Align: s.End, Sortable: true},
						{ID: "end", Title: tr("结束偏移"), Width: 90, Align: s.End, Sortable: true},
					}
					tbl := ui.Table(shown, func(t es.AnalyzeToken) string {
						return fmt.Sprintf("%d:%d:%d:%s", t.Position, t.StartOffset, t.EndOffset, t.Token)
					}, cols, func(t es.AnalyzeToken, col int) {
						switch col {
						case 0:
							ui.Textf("%d", t.Position).Style(small, s.NoWrap(true))
						case 1:
							ui.Text(t.Token).Style(small, s.FontWeight(s.Medium), s.SingleLine(true)).Tooltip(t.Token)
						case 2:
							ui.Text(t.Type).Style(small, muted, s.NoWrap(true))
						case 3:
							ui.Textf("%d", t.StartOffset).Style(small, s.NoWrap(true))
						case 4:
							ui.Textf("%d", t.EndOffset).Style(small, s.NoWrap(true))
						}
					}).RowHeight(28).SortBy(tableQuery.orders).Label(tr("分词结果")).Style(s.Grow(1), s.MinHeight(0))
					tbl.Rows.Selectable()
				})
			})
		})
		ui.Row().Style(s.Justify(s.End)).Children(func() {
			ui.Button(tr("关闭")).Style(smallBtn).OnClick(func() { target.Set("") })
		})
	})
}
