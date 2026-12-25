// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

func boolSlotLabel(v string) string {
	switch v {
	case es.BoolMust:
		return "must（必须满足）"
	case es.BoolMustNot:
		return "must_not（必须排除）"
	case es.BoolShould:
		return "should（满足其一）"
	default:
		return v
	}
}

func opLabel(v string) string {
	switch v {
	case es.OpMatchAll:
		return "match_all"
	case es.OpQueryString:
		return "query_string"
	case es.OpTerm:
		return "term"
	case es.OpMatch:
		return "match"
	case es.OpMatchPhrase:
		return "match_phrase"
	case es.OpWildcard:
		return "wildcard"
	case es.OpPrefix:
		return "prefix"
	case es.OpFuzzy:
		return "fuzzy"
	case es.OpRange:
		return "range"
	case es.OpExists:
		return "exists"
	case es.OpMissing:
		return "missing"
	default:
		return v
	}
}

func outputLabel(v string) string {
	if v == "json" {
		return "JSON"
	}
	return tr("表格")
}

func queryIndexLabel(v string) string {
	if v == "_all" {
		return tr("_all（全部索引）")
	}
	return v
}

// queryIndexOptions lists "_all" plus the cluster's open indices for the
// structured query index selector; the current value is kept even when it is
// not in the list (for example a wildcard chosen earlier).
func queryIndexOptions(st *state.AppState, d *state.QueryData) []string {
	out := []string{"_all"}
	if ov := st.Runtime(d.ProfileID).Overview.Get(); ov != nil {
		for _, idx := range ov.Indices {
			if idx.IsClosed() || idx.Name == "" || idx.Name == "_all" {
				continue
			}
			out = append(out, idx.Name)
		}
	}
	if cur := strings.TrimSpace(d.Index.Get()); cur != "" && !slices.Contains(out, cur) {
		out = append(out, cur)
	}
	return out
}

func rangeOpLabel(v string) string {
	switch v {
	case "gt":
		return "> gt"
	case "gte":
		return "≥ gte"
	case "lt":
		return "< lt"
	case "lte":
		return "≤ lte"
	default:
		return v
	}
}

func fieldTypeOf(fields []es.FieldInfo, name string) string {
	for _, f := range fields {
		if f.Name == name {
			return f.Type
		}
	}
	return ""
}

// opsForField returns the operator list applicable to a builder field.
func opsForField(fields []es.FieldInfo, field string) []string {
	switch field {
	case "match_all":
		return []string{es.OpMatchAll}
	case "", "_all":
		return es.AllFieldOps
	}
	return es.OpsForFieldType(fieldTypeOf(fields, field))
}

// QueryView renders the structured query builder and its results.
func QueryView(st *state.AppState, tab state.WorkspaceTab) {
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("连接配置已被删除")).Style(hintStyle)
		})
		return
	}
	d := st.QueryDataFor(tab.ID)
	if d == nil {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("查询标签的数据已失效，请重新打开“结构化查询”。")).Style(hintStyle)
		})
		return
	}
	c := ui.Current()
	selected := ui.NewSignal(-1)
	detailHeight := ui.NewSignal[float32](240)
	builderHeight := ui.NewSignal[float32](330)
	showDSL := ui.NewSignal(false)
	// filter is the in-results search keyword: rows not matching it are
	// hidden and matches are highlighted.
	filter := ui.NewSignal("")
	run := func() { st.RunQuery(c, tab.ID) }

	ui.Column().Style(fillCol).Children(func() {
		// Header.
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tr("结构化查询")).Style(pageTitle)
			ui.Text(p.Name).Style(small, muted)
			ui.Text(func() string {
				if res := d.Result.Get(); res != nil {
					return res.Summary()
				}
				return ""
			}).Style(hintStyle, s.SingleLine(true))
			ui.Spacer()
			ui.Show(d.Loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Button(tr("刷新字段")).Style(smallBtn).Disabled(d.FieldsLoading).OnClick(func() {
				st.LoadQueryFields(c, tab.ID)
			})
			ui.PrimaryButton(tr("搜索")).Style(smallBtn).Disabled(d.Loading).OnClick(run)
		})

		// Builder above, results below.
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Padding(space2, space4, space3, space4)).Children(func() {
			ui.SplitVertical(builderHeight, func() {
				queryBuilder(st, tab.ID, d, run, showDSL)
			}, func() {
				queryResults(st, d, selected, detailHeight, run, filter)
			}).Reset(330).Limits(ui.SplitLimits{FirstMin: 170, SecondMin: 150}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

// queryBuilder renders the index selector, options and filter clause rows.
func queryBuilder(st *state.AppState, tabID string, d *state.QueryData, run func(), showDSL *ui.Signal[bool]) {
	c := ui.Current()
	ui.Watch(d.Index.Get, func(v, prev string) {
		if v == prev {
			return
		}
		st.LoadQueryFields(c, tabID)
	})
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 0, space2, 0), s.Gap(space2)).Children(func() {
		ui.Column().Style(cardCol, s.Gap(space2)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Gap(space3), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(220), s.Gap(space1)).Children(func() {
					ui.Text(tr("索引")).Style(fieldLabelStyle)
					ui.Dynamic(func() {
						ui.SelectNamed(d.Index, queryIndexOptions(st, d), queryIndexLabel).Label(tr("索引")).Style(s.Width(s.Fill))
					})
				})
				ui.Column().Style(s.Width(96), s.Gap(space1)).Children(func() {
					ui.Text(tr("每页条数")).Style(fieldLabelStyle)
					ui.TextInput(d.Size).Placeholder("50").OnSubmit(run).Label(tr("每页条数")).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Width(120), s.Gap(space1)).Children(func() {
					ui.Text(tr("输出")).Style(fieldLabelStyle)
					ui.SelectNamed(d.Output, []string{"table", "json"}, outputLabel).Label(tr("输出格式")).Style(s.Width(s.Fill))
				})
				ui.Button(tr("加载字段")).Style(smallBtn).Disabled(d.FieldsLoading).OnClick(func() {
					st.LoadQueryFields(c, tabID)
				})
				ui.Checkbox(showDSL, tr("显示查询 DSL"))
			})
			ui.Show(d.FieldsLoading, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
					ui.Spinner().Style(s.Width(12), s.Height(12))
					ui.Text(tr("正在加载字段映射…")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return d.FieldsErr.Get() != "" }, func() {
				ui.Text(func() string {
					return tr("字段映射加载失败（仍可使用 _all 与 match_all）：") + d.FieldsErr.Get()
				}).Style(tiny, s.TextColor(s.Palette.Warning))
			})
			ui.Show(func() bool { return showDSL.Get() && d.SourceJSON.Get() != "" }, func() {
				ui.Box().Style(insetBox).Children(func() {
					ui.Text(func() string { return d.SourceJSON.Get() }).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true))
				})
			})
		})

		// Clause rows.
		ui.Column().Style(s.Gap(space1)).Children(func() {
			ui.For(d.Clauses, func(r *state.ClauseRow) int { return r.ID }, func(r *state.ClauseRow) {
				queryClauseRow(st, tabID, d, r, run)
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Button(tr("＋ 添加条件")).Style(smallBtn).OnClick(func() { st.AddQueryClause(tabID) })
			ui.Text(tr("条件按 must / must_not / should 组合为 bool 查询；match_all 行表示匹配全部文档。")).Style(tiny, muted)
		})
	})
}

// queryClauseRow renders one editable filter row. Each field is its own
// signal, so typing only re-renders the controls that depend on it.
func queryClauseRow(st *state.AppState, tabID string, d *state.QueryData, r *state.ClauseRow, run func()) {
	lowOps := []string{"gte", "gt"}
	highOps := []string{"lte", "lt"}

	// Changing the field resets an operator that is not valid for its type.
	ui.Watch(r.Field.Get, func(field, prev string) {
		if field == prev {
			return
		}
		ops := opsForField(d.Fields.Peek(), field)
		cur := r.Op.Peek()
		next := cur
		if field == "match_all" {
			next = es.OpMatchAll
		} else if cur == es.OpMatchAll || !slices.Contains(ops, cur) {
			if len(ops) > 0 {
				next = ops[0]
			}
		}
		if next != cur {
			r.Op.Set(next)
		}
	})

	fieldOptions := func() []string {
		seen := map[string]bool{}
		out := make([]string, 0, 8)
		add := func(v string) {
			if v != "" && !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		}
		add("match_all")
		add("_all")
		for _, f := range d.Fields.Get() {
			add(f.Name)
		}
		add(r.Field.Get())
		return out
	}
	fieldLabel := func(v string) string {
		switch v {
		case "match_all":
			return "match_all（全部文档）"
		case "_all":
			return "_all（全部字段）"
		default:
			return v
		}
	}

	ui.Column().Style(
		s.Direction(s.Vertical), s.Gap(space2), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Dynamic(func() {
			op := r.Op.Get()
			if op == es.OpMatchAll {
				ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
					ui.Text(tr("匹配全部文档")).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Medium))
					pill("match_all", "accent")
					ui.Text(tr("该行不添加过滤条件；若要过滤请删除该行后添加具体条件。")).Style(hintStyle)
					ui.Spacer()
					ui.Button(tr("删除")).Style(dangerBtn).Tooltip(tr("删除该条件")).OnClick(func() {
						st.RemoveQueryClause(tabID, r.ID)
					})
				})
				return
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Width(140), s.Gap(space1)).Children(func() {
					ui.Text(tr("逻辑")).Style(fieldLabelStyle)
					ui.SelectNamed(r.Bool, es.BoolSlots, boolSlotLabel).Label(tr("逻辑关系")).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Width(200), s.Gap(space1)).Children(func() {
					ui.Text(tr("字段")).Style(fieldLabelStyle)
					ui.SelectNamed(r.Field, fieldOptions, fieldLabel).Label(tr("字段")).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Width(150), s.Gap(space1)).Children(func() {
					ui.Text(tr("操作符")).Style(fieldLabelStyle)
					ui.Dynamic(func() {
						field := r.Field.Get()
						ops := opsForField(d.Fields.Get(), field)
						if field != "match_all" && field != "" && field != "_all" && len(ops) == 0 {
							ops = []string{es.OpQueryString}
						}
						if cur := r.Op.Get(); cur != "" && !slices.Contains(ops, cur) {
							ops = append(append([]string(nil), ops...), cur)
						}
						ui.SelectNamed(r.Op, ops, opLabel).Label(tr("操作符")).Style(s.Width(s.Fill))
					})
				})
				// Value editor depends on the operator.
				ui.Dynamic(func() {
					switch r.Op.Get() {
					case es.OpExists, es.OpMissing:
						ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(space1)).Children(func() {
							ui.Text(tr("值")).Style(fieldLabelStyle)
							ui.Text(func() string {
								if r.Op.Get() == es.OpExists {
									return tr("文档中存在该字段即匹配（无需填写值）")
								}
								return tr("文档中不存在该字段即匹配（无需填写值）")
							}).Style(hintStyle)
						})
					case es.OpRange:
						ui.Column().Style(s.Grow(1), s.MinWidth(300), s.Gap(space1)).Children(func() {
							ui.Text(tr("范围（至少填写一端）")).Style(fieldLabelStyle)
							ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
								ui.SelectNamed(r.LowOp, lowOps, rangeOpLabel).Label(tr("下限比较")).Style(s.Width(92))
								ui.TextInput(r.Low).Placeholder(tr("下限，可留空")).OnSubmit(run).Label(tr("下限")).Style(s.Width(130))
								ui.SelectNamed(r.HighOp, highOps, rangeOpLabel).Label(tr("上限比较")).Style(s.Width(92))
								ui.TextInput(r.High).Placeholder(tr("上限，可留空")).OnSubmit(run).Label(tr("上限")).Style(s.Width(130))
							})
						})
					default:
						ui.Column().Style(s.Grow(1), s.MinWidth(200), s.Gap(space1)).Children(func() {
							ui.Text(tr("值")).Style(fieldLabelStyle)
							ui.TextInput(r.Value).Placeholder(tr("匹配值（wildcard 可用 * ? 通配）")).OnSubmit(run).Label(tr("值")).Style(s.Width(s.Fill))
						})
					}
				})
				ui.Button(tr("删除")).Style(dangerBtn).Tooltip(tr("删除该条件")).OnClick(func() {
					st.RemoveQueryClause(tabID, r.ID)
				})
			})
		})
	})
}

// queryResults renders the result toolbar and the current result view.
func queryResults(st *state.AppState, d *state.QueryData, selected *ui.Signal[int],
	detailHeight *ui.Signal[float32], run func(), filter *ui.Signal[string]) {
	c := ui.Current()
	find := newFindState(filter)
	ui.Column().Style(fillCol, s.Gap(space2)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(func() string {
				if res := d.Result.Get(); res != nil {
					return res.Summary()
				}
				return tr("尚无查询结果")
			}).Style(hintStyle)
			searchInput := ui.TextInput(filter).Placeholder(tr("在结果中搜索…")).Label(tr("搜索结果")).Style(s.Width(200))
			ui.Shortcut(ui.Cmd, ui.KeyF, func() { searchInput.Focus() })
			ui.Show(func() bool { return d.Output.Get() == "json" }, func() {
				renderFindStatus(find, func() int {
					res := d.Result.Get()
					if res == nil {
						return 0
					}
					return keywordCount(resultJSONText(res), filter.Get())
				}, func() bool { return true })
			})
			ui.Show(func() bool { return d.Output.Get() != "json" }, func() {
				ui.Text(func() string {
					res := d.Result.Get()
					if res == nil {
						return ""
					}
					kw := strings.TrimSpace(filter.Get())
					if kw == "" {
						return trf("共 %d 条", len(res.Hits))
					}
					n := 0
					for _, h := range res.Hits {
						if hitMatches(h, kw) {
							n++
						}
					}
					return trf("%d / %d 条命中", n, len(res.Hits))
				}).Style(hintStyle, s.SingleLine(true))
			})
			ui.Spacer()
			ui.Show(func() bool { return d.Output.Get() == "table" }, func() {
				ui.Switch(d.ShowSource, tr("以 _source JSON 展示"))
			})
			ui.Button(tr("复制结果 JSON")).Style(ghostBtn).Disabled(func() bool { return d.Result.Get() == nil }).OnClick(func() {
				res := d.Result.Peek()
				if res == nil {
					return
				}
				c.WriteClipboard(resultJSONText(res))
				c.Toast(tr("已复制结果 JSON"))
			})
			ui.Button(tr("导出 JSON")).Style(ghostBtn).Disabled(func() bool { return d.Result.Get() == nil }).OnClick(func() {
				exportQueryResult(c, d, "json")
			})
			ui.Button(tr("导出 CSV")).Style(ghostBtn).Disabled(func() bool { return d.Result.Get() == nil }).OnClick(func() {
				exportQueryResult(c, d, "csv")
			})
		})
		errorBanner(func() string { return d.Err.Get() })
		ui.Box().Style(tableBox, s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				res := d.Result.Get()
				mode := d.Output.Get()
				showSource := d.ShowSource.Get()
				kw := strings.TrimSpace(filter.Get())
				if d.Loading.Get() && res == nil {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Row().Style(s.Gap(space2), s.Align(s.Center)).Children(func() {
							ui.Spinner().Style(s.Width(16), s.Height(16))
							ui.Text(tr("正在查询…")).Style(hintStyle)
						})
					})
					return
				}
				if res == nil {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(tr("设置条件后点击“搜索”执行查询")).Style(hintStyle)
					})
					return
				}
				if mode == "json" {
					text := resultJSONText(res)
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(space3)).Children(func() {
						findableText(text, find, monoStyle, s.Width(s.Fill), s.BreakAll(true))
					})
					return
				}
				if showSource {
					ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(space2), s.Gap(space2)).Children(func() {
						if len(res.Hits) == 0 {
							ui.Text(tr("没有找到匹配的文档")).Style(hintStyle)
						}
						for i, h := range res.Hits {
							if !hitMatches(h, kw) {
								continue
							}
							ui.Column().Style(
								s.Gap(space0), s.Padding(space2, space3), s.Radius(radiusMd),
								s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							).Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
									ui.Text(fmt.Sprintf("#%d", i+1)).Style(tiny, muted)
									pill(h.Index, "accent")
									ui.Text(h.ID).Style(tiny, muted, s.SingleLine(true)).Tooltip(h.ID)
									ui.Spacer()
									ui.Button(tr("复制")).Style(ghostBtn).OnClick(func() {
										c.WriteClipboard(h.SourceText())
										c.Toast(tr("已复制 _source JSON"))
									})
								})
								renderHighlightedText(h.SourceText(), filter)
							})
						}
					})
					return
				}
				ui.SplitVertical(detailHeight, func() {
					searchResultTable(d.Result, selected, 24, tr("没有找到匹配的文档"), tr("查询结果"), filter)
				}, func() {
					ui.Dynamic(func() {
						sel := selected.Get()
						if sel < 0 || sel >= len(res.Hits) {
							return
						}
						hitDetail(res, sel)
					})
				}).Second().Collapsed(func() bool {
					sel := selected.Get()
					return sel < 0 || sel >= len(res.Hits)
				}).Reset(240).Limits(ui.SplitLimits{FirstMin: 120, SecondMin: 110}).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
}

// resultJSONText returns the pretty raw JSON of a search result.
func resultJSONText(res *es.SearchResult) string {
	if res == nil {
		return ""
	}
	if res.RawJSON != "" {
		if pretty, ok := es.PrettyJSON([]byte(res.RawJSON)); ok {
			return pretty
		}
		return res.RawJSON
	}
	return string(es.ExportSearchJSON(res))
}

func exportQueryResult(c *ui.Context, d *state.QueryData, format string) {
	res := d.Result.Peek()
	if res == nil {
		c.Toast(tr("当前没有可导出的查询结果"))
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
	index := es.NormalizeIndexExpr(d.Index.Peek())
	go func() {
		path, derr := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出查询结果"),
			DefaultPath: fmt.Sprintf("%s-query.%s", sanitizeFilename(index), format),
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
