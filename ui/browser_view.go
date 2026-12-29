// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// BrowserView renders a document browser tab: a query_string search bar with
// paging and sort controls, the hits table, a detail inspector for the
// selected document and JSON/CSV export.
func BrowserView(st *state.AppState, tab state.WorkspaceTab) {
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("连接配置已被删除")).Style(hintStyle)
		})
		return
	}
	b := st.BrowserDataFor(tab.ID)
	if b == nil {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("浏览标签的数据已失效，请重新从左侧打开索引。")).Style(hintStyle)
		})
		return
	}
	c := ui.Current()
	detailHeight := ui.NewSignal[float32](300)
	resultQuery := newTableQueryState()

	sortOptions := func() []string {
		out := []string{"", "_doc", "_score"}
		seen := map[string]bool{"": true, "_doc": true, "_score": true}
		for _, f := range b.Fields.Get() {
			if strings.TrimSpace(f.Name) != "" && !seen[f.Name] {
				out = append(out, f.Name)
				seen[f.Name] = true
			}
		}
		if cur := b.SortField.Get(); cur != "" && !seen[cur] {
			out = append(out, cur)
		}
		return out
	}
	sortLabel := func(v string) string {
		switch v {
		case "":
			return tr("不排序（按相关度）")
		case "_doc":
			return "_doc（文档顺序）"
		case "_score":
			return "_score（相关度）"
		default:
			return v
		}
	}
	search := func() {
		b.From.Set(0)
		st.SearchBrowser(c, tab.ID)
	}

	ui.Column().Style(fillCol).Children(func() {
		// Header.
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tab.Index).Style(pageTitle, s.SingleLine(true))
			ui.Text(tr("文档浏览")).Style(small, muted)
			ui.Text(func() string {
				if res := b.Result.Get(); res != nil {
					return res.Summary()
				}
				return ""
			}).Style(hintStyle, s.SingleLine(true))
			ui.Spacer()
			ui.Show(b.Loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Button(tr("刷新")).Style(smallBtn).Disabled(b.Loading).OnClick(func() {
				st.SearchBrowser(c, tab.ID)
			})
			ui.Button(tr("结构化查询")).Style(smallBtn).OnClick(func() {
				st.SetActiveProfile(c, p.ID)
				st.OpenQueryTab(c)
			})
			ui.Button(tr("导出 JSON")).Style(ghostBtn).Disabled(func() bool { return b.Result.Get() == nil }).OnClick(func() {
				exportSearchResult(c, b, "json")
			})
			ui.Button(tr("导出 CSV")).Style(ghostBtn).Disabled(func() bool { return b.Result.Get() == nil }).OnClick(func() {
				exportSearchResult(c, b, "csv")
			})
		})

		// Query toolbar.
		ui.Column().Style(s.Padding(space2, space4, 0, space4)).Children(func() {
			ui.Column().Style(cardCol, s.Gap(space2)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
					ui.Text(tr("查询")).Style(fieldLabelStyle)
					ui.TextInput(b.Query).Placeholder(tr("query_string，如 status:200 AND message:error；留空匹配全部")).
						OnSubmit(search).Label(tr("查询条件")).Tooltip(tr("查询使用 Elasticsearch query_string 语法；排序字段来自索引 mapping，可对 _doc / _score 排序。")).
						Style(s.Grow(1), s.MinWidth(260))
					ui.Text(tr("每页")).Style(fieldLabelStyle)
					ui.TextInput(b.Size).Placeholder("50").OnSubmit(search).Label(tr("每页条数")).Style(s.Width(76))
					ui.Text(tr("排序")).Style(fieldLabelStyle)
					ui.SelectNamed(b.SortField, sortOptions, sortLabel).Label(tr("排序字段")).Style(s.Width(210))
					ui.Show(func() bool { return strings.TrimSpace(b.SortField.Get()) != "" }, func() {
						ui.Switch(b.SortDesc, tr("降序"))
					})
					ui.PrimaryButton(tr("搜索")).Style(smallBtn).Disabled(b.Loading).OnClick(search)
				})
				ui.Show(func() bool { return b.FieldsErr.Get() != "" }, func() {
					ui.Text(func() string {
						return tr("字段映射加载失败（仍可使用 _doc / _score 排序）：") + b.FieldsErr.Get()
					}).Style(tiny, muted)
				})
			})
		})

		// Error banner.
		ui.Box().Style(s.Padding(space2, space4, 0, space4)).Children(func() {
			errorBanner(func() string { return b.Err.Get() })
		})

		// Results + detail. The detail pane collapses when no row is selected.
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Padding(space2, space4, space3, space4)).Children(func() {
			ui.SplitVertical(detailHeight, func() {
				resultsArea(st, b, resultQuery)
			}, func() {
				hitDetailFor(b)
			}).Second().Collapsed(func() bool {
				res := b.Result.Get()
				sel := b.Selected.Get()
				return res == nil || sel < 0 || sel >= len(res.Hits)
			}).Reset(300).Limits(ui.SplitLimits{FirstMin: 140, SecondMin: 120}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

// hitDetailFor renders the selected hit's detail pane, following the result
// and selection signals.
func hitDetailFor(b *state.BrowserData) {
	ui.Dynamic(func() {
		res := b.Result.Get()
		sel := b.Selected.Get()
		if res == nil || sel < 0 || sel >= len(res.Hits) {
			return
		}
		hitDetail(res, sel)
	})
}

// resultsArea renders the hits table and the pagination bar.
func resultsArea(st *state.AppState, b *state.BrowserData, query *tableQueryState) {
	ui.Column().Style(fillCol).Children(func() {
		ui.Box().Style(tableBox, s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(func() bool { return b.Result.Get() == nil && b.Loading.Get() }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Row().Style(s.Gap(space2), s.Align(s.Center)).Children(func() {
						ui.Spinner().Style(s.Width(16), s.Height(16))
						ui.Text(tr("正在搜索…")).Style(hintStyle)
					})
				})
			})
			ui.Show(func() bool { return b.Result.Get() == nil && !b.Loading.Get() }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("输入查询条件并点击“搜索”开始浏览文档")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return b.Result.Get() != nil }, func() {
				searchResultTable(b.Result, b.Selected, 30, tr("没有找到匹配的文档"), tr("搜索结果"), nil, query)
			})
		})
		paginationBar(st, b)
	})
}

func paginationBar(st *state.AppState, b *state.BrowserData) {
	c := ui.Current()
	ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(space2, 0, 0, 0), s.Wrap(true)).Children(func() {
		ui.Text(func() string {
			res := b.Result.Get()
			if res == nil {
				return tr("尚无结果")
			}
			if len(res.Hits) == 0 {
				return trf("共 %s 条 · 当前页没有文档", res.TotalLabel())
			}
			from := b.From.Get()
			return trf("共 %s 条 · 第 %d–%d 条 · 耗时 %d ms", res.TotalLabel(), from+1, from+len(res.Hits), res.Took)
		}).Style(hintStyle)
		ui.Spacer()
		ui.Button(tr("首页")).Style(ghostBtn).Disabled(func() bool { return b.Loading.Get() || b.From.Get() <= 0 }).OnClick(func() {
			st.BrowserFirstPage(c, b.TabID)
		})
		ui.Button(tr("上一页")).Style(ghostBtn).Disabled(func() bool { return b.Loading.Get() || b.From.Get() <= 0 }).OnClick(func() {
			st.BrowserPage(c, b.TabID, -1)
		})
		ui.Button(tr("下一页")).Style(ghostBtn).Disabled(func() bool {
			if b.Loading.Get() {
				return true
			}
			cur := b.Result.Get()
			if cur == nil {
				return true
			}
			size := atoiDefault(b.Size.Get(), 50)
			return !hasMoreHits(cur, b.From.Get(), size)
		}).OnClick(func() {
			st.BrowserPage(c, b.TabID, 1)
		})
	})
}

// hasMoreHits reports whether another page may follow the current one.
func hasMoreHits(res *es.SearchResult, from, size int) bool {
	if res == nil || size < 1 {
		return false
	}
	next := from + len(res.Hits)
	if len(res.Hits) == 0 {
		return false
	}
	if res.TotalRelation == "gte" {
		return len(res.Hits) >= size || int64(next) < res.Total
	}
	return int64(next) < res.Total
}

type detailField struct {
	Name  string
	Value string
}

// modeButton is a small toggle button used for switching the detail view
// between the field table and raw JSON.
func modeButton(label, mode string, modeSig *ui.Signal[string]) {
	ui.Dynamic(func() {
		st := ghostBtn
		if modeSig.Get() == mode {
			st = s.Of(ghostBtn, s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
		}
		ui.Button(label).Style(st).Label(label).OnClick(func() { modeSig.Set(mode) })
	})
}

// hitDetail renders the selected document: a searchable per-field value table
// or the raw _source JSON, a keyword highlight bar with prev / next match
// navigation, and copy actions for the whole document, its _id and any field.
func hitDetail(res *es.SearchResult, sel int) {
	if res == nil || sel < 0 || sel >= len(res.Hits) {
		return
	}
	c := ui.Current()
	h := res.Hits[sel]
	query := ui.NewSignal("")
	viewMode := ui.NewSignal("table")
	currentMatch := ui.NewSignal(0)
	detailQuery := newTableQueryState()
	detailAccessors := detailFieldAccessors()

	fields := ui.NewMemoFunc(func() []detailField {
		flat := es.FlattenDoc(h.Source)
		keys := slices.Sorted(maps.Keys(flat))
		out := make([]detailField, 0, len(keys))
		for _, k := range keys {
			out = append(out, detailField{Name: k, Value: flat[k]})
		}
		return out
	}, nil)
	shownFields := ui.NewMemoFunc(func() []detailField {
		return applyTableQuery(fields.Get(), detailAccessors, detailQuery)
	}, nil)

	highlight := &ui.TextHighlight{
		Terms: func() []string {
			q := strings.TrimSpace(query.Get())
			if q == "" {
				return nil
			}
			return []string{q}
		},
		Current: func() int { return currentMatch.Get() },
	}
	ui.Watch(query.Get, func(q, prev string) {
		if q != prev {
			currentMatch.Set(0)
		}
	})

	root := ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Radius(radiusLg), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(
			s.Align(s.Center), s.Gap(space2), s.Padding(6, space3), s.Wrap(true),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(tr("文档详情")).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Semibold), muted).
				Tooltip(tr("支持按表格查看各字段值或原始 JSON；搜索关键字会高亮，字段值可逐个复制。"))
			pill(h.Index, "accent")
			ui.Text("_id: "+h.ID).Style(tiny, muted, s.SingleLine(true)).Tooltip(h.ID)
			if h.HasScore {
				ui.Text("_score: "+h.Value("_score")).Style(tiny, muted, s.NoWrap(true))
			}
			ui.Spacer()
			modeButton(tr("表格"), "table", viewMode)
			modeButton("JSON", "json", viewMode)
			ui.Button(tr("复制 _source")).Style(ghostBtn).OnClick(func() {
				c.WriteClipboard(h.SourceText())
				c.Toast(tr("已复制文档 _source JSON"))
			})
			ui.Button(tr("复制 _id")).Style(ghostBtn).OnClick(func() {
				c.WriteClipboard(h.ID)
				c.Toast(tr("已复制文档 _id"))
			})
		})
		ui.Row().Style(
			s.Align(s.Center), s.Gap(space2), s.Padding(4, space3), s.Wrap(true),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			queryInput := ui.TextInput(query).Placeholder(tr("搜索关键字（高亮显示）")).Label(tr("搜索文档内容")).Style(s.Width(220))
			ui.Shortcut(ui.Cmd, ui.KeyF, func() { queryInput.Focus() })
			ui.Show(func() bool { return strings.TrimSpace(query.Get()) != "" }, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
					ui.Text(func() string {
						return trf("匹配 %d 处", highlight.Count())
					}).Style(tiny, muted, s.NoWrap(true))
					ui.Button("◀").Style(ghostBtn).Label(tr("上一个匹配")).OnClick(func() {
						if n := highlight.Count(); n > 0 {
							currentMatch.Set((currentMatch.Peek() - 1 + n) % n)
						}
					})
					ui.Text(func() string {
						n := highlight.Count()
						if n == 0 {
							return "0 / 0"
						}
						return fmt.Sprintf("%d / %d", currentMatch.Get()+1, n)
					}).Style(tiny, muted, s.NoWrap(true))
					ui.Button("▶").Style(ghostBtn).Label(tr("下一个匹配")).OnClick(func() {
						if n := highlight.Count(); n > 0 {
							currentMatch.Set((currentMatch.Peek() + 1) % n)
						}
					})
				})
			})
			ui.Spacer()
			ui.Show(func() bool { return viewMode.Get() == "table" }, func() {
				tableQueryControlsInline(tr("文档详情字段"), detailQuery, tableToolColumns(detailAccessors))
			})
		})
		ui.Show(func() bool { return viewMode.Get() == "table" }, func() {
			ui.Show(func() bool { return len(fields.Get()) == 0 }, func() {
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Text(tr("该文档没有可展示的 _source 字段")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return len(fields.Get()) > 0 }, func() {
				// A plain field list (not a virtualized table) so keyword
				// highlights reach each field name and value.
				ui.Column().Style(s.Grow(1), s.MinHeight(0), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Radius(radiusMd), s.Background(s.Palette.Surface), s.Overflow(s.Clip)).Children(func() {
					ui.Row().Style(
						s.Align(s.Center), s.Gap(space2), s.Padding(4, space3), s.Background(s.Palette.Background),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Text(tr("字段")).Style(s.Width(190), s.NoShrink(true), sectionTitle)
						ui.Text(tr("值")).Style(s.Grow(1), sectionTitle)
						ui.Text(tr("操作")).Style(s.Width(64), s.NoShrink(true), sectionTitle)
					})
					ui.Show(func() bool { return len(shownFields.Get()) == 0 }, func() {
						ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
							ui.Text(tr("没有符合筛选条件的字段")).Style(hintStyle)
						})
					})
					ui.Show(func() bool { return len(shownFields.Get()) > 0 }, func() {
						ui.ScrollView().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
							ui.Column().Children(func() {
								ui.For(shownFields, func(f detailField) string { return f.Name }, func(f detailField) {
									ui.Row().Style(
										s.Align(s.Start), s.Gap(space2), s.Padding(4, space3),
										s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
									).Children(func() {
										ui.Text(f.Name).Style(s.Width(190), s.NoShrink(true), small, s.FontWeight(s.Medium), s.BreakAll(true))
										ui.Text(f.Value).Style(s.Grow(1), small, s.BreakAll(true))
										ui.Box().Style(s.Width(64), s.NoShrink(true)).Children(func() {
											ui.Button(tr("复制")).Style(ghostBtn).Label(tr("复制字段 ") + f.Name).OnClick(func() {
												c.WriteClipboard(f.Value)
												c.Toast(tr("已复制字段值：") + f.Name)
											})
										})
									})
								})
							})
						})
					})
				})
			})
		})
		ui.Show(func() bool { return viewMode.Get() == "json" }, func() {
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(space3, space4)).Selectable().Children(func() {
				ui.Text(h.SourceText()).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true)).Selectable()
			})
		})
	})
	root.HighlightText(highlight)
}

// exportSearchResult exports the current browser result as JSON or CSV via a
// native save dialog.
func exportSearchResult(c *ui.Context, b *state.BrowserData, format string) {
	res := b.Result.Peek()
	if res == nil {
		c.Toast(tr("当前没有可导出的搜索结果"))
		return
	}
	var (
		data []byte
		err  error
	)
	if format == "csv" {
		data, err = es.ExportSearchCSV(res, res.Columns(0))
	} else {
		data = es.ExportSearchJSON(res)
	}
	if err != nil {
		c.AddToast(ui.Toast{Title: tr("导出失败"), Description: err.Error(), Type: "error"})
		return
	}
	index := b.Index
	go func() {
		path, derr := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出搜索结果"),
			DefaultPath: fmt.Sprintf("%s-search.%s", sanitizeFilename(index), format),
		})
		if derr != nil || path == "" {
			return
		}
		werr := os.WriteFile(path, data, 0o644)
		c.Post(func() {
			if werr != nil {
				c.AddToast(ui.Toast{Title: tr("导出失败"), Description: werr.Error(), Type: "error"})
				return
			}
			c.Toast(trf("已导出 %d 条文档到 %s", len(res.Hits), path))
		})
	}()
}
