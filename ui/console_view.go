// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"os"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
	"mygo-esduo/storage"
)

var httpMethods = []string{"GET", "POST", "PUT", "DELETE", "HEAD", "PATCH"}

func httpMethodLabel(v string) string { return v }

func statusTone(code int) string {
	switch {
	case code >= 200 && code < 300:
		return "success"
	case code >= 300 && code < 400:
		return "accent"
	case code >= 500:
		return "danger"
	case code >= 400:
		return "warning"
	default:
		return ""
	}
}

// ConsoleView renders the Any Request page: request history, method / path /
// body editor with presets, and the formatted response.
func ConsoleView(st *state.AppState, tab state.WorkspaceTab) {
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(tr("连接配置已被删除")).Style(hintStyle)
		})
		return
	}
	rt := st.Runtime(p.ID)
	d := rt.Console
	c := ui.Current()
	historyWidth := ui.NewSignal[float32](230)

	bodyHint := ui.NewMemoFunc(func() string {
		raw := strings.TrimSpace(d.Body.Get())
		if raw == "" {
			return tr("无请求体（GET / HEAD 等可不填）")
		}
		if err := es.ValidateJSONBody(raw); err != nil {
			return tr("JSON 格式无效：") + strings.TrimPrefix(err.Error(), "JSON 格式无效：")
		}
		return tr("JSON 格式有效")
	}, nil)
	bodyOK := ui.NewMemoFunc(func() bool {
		raw := strings.TrimSpace(d.Body.Get())
		if raw == "" {
			return true
		}
		return es.ValidateJSONBody(raw) == nil
	}, nil)

	send := func() { st.SendConsole(c, p.ID) }

	ui.Column().Style(fillCol).Children(func() {
		// Header: the API address field below carries the active cluster node,
		// so the top bar stays concise.
		ui.Row().Style(topBar).Children(func() {
			ui.Text(tr("任意请求")).Style(pageTitle)
			ui.Text(p.Name).Style(small, muted)
			ui.Spacer()
			ui.Show(d.Loading, func() { ui.Spinner().Style(s.Width(14), s.Height(14)) })
			ui.Button(tr("格式化 JSON")).Style(smallBtn).OnClick(func() {
				pretty, err := es.CompactJSONBody(d.Body.Peek())
				if err != nil {
					d.Err.Set(err.Error())
					return
				}
				if pretty == "" {
					c.Toast(tr("请求体为空"))
					return
				}
				if formatted, ok := es.PrettyJSON([]byte(pretty)); ok {
					d.Body.Set(formatted)
					d.Err.Set("")
					c.Toast(tr("已格式化请求体 JSON"))
				}
			})
			ui.PrimaryButton(tr("发送请求")).Style(smallBtn).Disabled(d.Loading).OnClick(send)
		})

		// Body: history on the left, request + response on the right.
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Split(historyWidth, func() {
				consoleHistory(d)
			}, func() {
				consoleRequest(st, p.ID, d, bodyHint.Get, bodyOK.Get, send)
			}).Reset(230).Limits(ui.SplitLimits{FirstMin: 160, FirstMax: 360, SecondMin: 420}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	})
}

// consoleHistory lists the most recent console requests; clicking an entry
// fills the method / path / body editor.
func consoleHistory(d *state.ConsoleData) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Padding(space2, space3), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Text(tr("请求历史")).Style(sectionTitle)
			ui.Text(func() string { return trf("(%d)", len(d.History.Get())) }).Style(tiny, muted)
			ui.Spacer()
			ui.Text(tr("最多保留 100 条")).Style(tiny, muted)
		})
		ui.ScrollView().Style(s.Grow(1), s.Padding(space1, space1), s.Gap(space0)).Children(func() {
			ui.Show(func() bool { return len(d.History.Get()) == 0 }, func() {
				ui.Box().Style(s.Padding(space2, space2)).Children(func() {
					ui.Text(tr("发送请求后会自动记录最近 100 条历史，按方法与路径去重。点击历史可回填到请求编辑器。")).Style(hintStyle, s.LineHeight(1.5))
				})
			})
			ui.For(d.History, func(e storage.RequestHistoryEntry) string {
				return e.Method + "\x00" + e.Path
			}, func(e storage.RequestHistoryEntry) {
				ui.Column().Style(
					s.Gap(space0), s.Padding(4, 6), s.Radius(radiusSm), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				).Label(e.Method + " " + e.Path).Tooltip(e.Method + " " + e.Path).OnClick(func() {
					d.ApplyHistory(e)
				}).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
						pill(e.Method, "accent")
						if e.Status > 0 {
							pill(itoa(e.Status), statusTone(e.Status))
						}
						ui.Spacer()
					})
					ui.Text(e.Path).Style(tiny, s.SingleLine(true), s.Width(s.Fill))
				})
			})
		})
	})
}

// consoleRequest renders the request editor and the response viewer.
func consoleRequest(st *state.AppState, profileID string, d *state.ConsoleData,
	bodyHint func() string, bodyOK func() bool, send func()) {
	ui.Column().Style(fillCol, s.Padding(space3, space4), s.Gap(space3)).Children(func() {
		// Request bar: method, path, presets, send.
		ui.Column().Style(cardCol, s.Gap(space2)).Children(func() {
			ui.Row().Style(s.Align(s.End), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Width(108), s.Gap(space1)).Children(func() {
					ui.Text(tr("方法")).Style(fieldLabelStyle)
					ui.SelectNamed(d.Method, httpMethods, httpMethodLabel).Label(tr("请求方法")).Style(s.Width(s.Fill))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(220), s.Gap(space1)).Children(func() {
					labelledText(tr("接口地址"), tr("自动带入当前连接节点地址；可直接修改路径或节点地址，回车发送。"), fieldLabelStyle)
					ui.TextInput(d.Path).Placeholder("http://localhost:9200/_cluster/health").OnSubmit(send).Label(tr("接口地址")).Style(s.Width(s.Fill))
				})
				ui.Button(tr("预置请求")).Style(smallBtn).PopoverMenuButton(func(m *ui.Menu) {
					for _, preset := range es.Presets() {
						preset := preset
						m.Item(preset.Label).OnClick(func() { d.ApplyPreset(preset) })
					}
				})
				ui.PrimaryButton(tr("发送")).Style(smallBtn).Disabled(d.Loading).OnClick(send)
			})
			// Presets fill the API address field in place; the helper text
			// lives in the field tooltip to keep the editor compact.
		})

		// Body editor.
		ui.Column().Style(cardCol, s.Gap(space2)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
				ui.Text(tr("请求体（JSON）")).Style(fieldLabelStyle)
				ui.Text(bodyHint).Style(tiny, s.Dynamic(func() s.Attr {
					if bodyOK() {
						return s.TextColor(s.Palette.Success)
					}
					return s.TextColor(s.Palette.Danger)
				}))
				ui.Spacer()
				ui.Switch(d.Pretty, tr("发送前格式化请求体"))
				ui.Button(tr("清空")).Style(ghostBtn).OnClick(func() { d.Body.Set("") })
			})
			ui.TextArea(d.Body).Placeholder("{\n  \"query\": {\n    \"match_all\": {}\n  }\n}").Lines(4, 10).
				Label(tr("请求体 JSON")).Style(s.Width(s.Fill), s.MinHeight(110), s.Height(130))
		})

		errorBanner(func() string { return d.Err.Get() })

		// Response.
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Radius(radiusLg), s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Children(func() {
			// In-results search: highlights matches in the response (JSON or
			// table view), reports the count and steps previous / next;
			// Ctrl+F focuses the field without a browser find bar.
			filter := ui.NewSignal("")
			find := newFindState(filter)
			tableQuery := newTableQueryState()
			rawTable := ui.NewMemoFunc(func() *es.TableData {
				res := d.Result.Get()
				if res == nil || !res.IsJSON {
					return nil
				}
				tbl, ok := es.RawTable(res.Body)
				if !ok {
					return nil
				}
				return tbl
			}, nil)
			keywordRows := ui.NewMemoFunc(func() []rawTableRow {
				tbl := rawTable.Get()
				if tbl == nil {
					return nil
				}
				kw := strings.TrimSpace(filter.Get())
				out := make([]rawTableRow, 0, len(tbl.Rows))
				for i, cells := range tbl.Rows {
					if kw != "" && !rawRowMatches(cells, kw) {
						continue
					}
					out = append(out, rawTableRow{Index: i, Cells: cells})
				}
				return out
			}, nil)
			ui.Row().Style(
				s.Align(s.Center), s.Gap(space2), s.Padding(4, space3, 0, space3), s.Wrap(true),
			).Children(func() {
				searchInput := ui.TextInput(filter).Placeholder(tr("在响应中搜索并高亮…")).Label(tr("搜索结果")).Style(s.Width(220))
				ui.Shortcut(ui.Cmd, ui.KeyF, func() { searchInput.Focus() })
				ui.Show(func() bool { return d.ViewMode.Get() == "json" }, func() {
					renderFindStatus(find, func() int {
						res := d.Result.Get()
						if res == nil {
							return 0
						}
						return keywordCount(rawResponseText(res), filter.Get())
					}, func() bool { return true })
				})
				ui.Show(func() bool { return d.ViewMode.Get() == "table" }, func() {
					ui.Text(func() string {
						tbl := rawTable.Get()
						if tbl == nil || strings.TrimSpace(filter.Get()) == "" {
							return ""
						}
						return trf("%d / %d 条命中", len(keywordRows.Get()), len(tbl.Rows))
					}).Style(hintStyle, s.SingleLine(true))
				})
			})
			ui.Row().Style(
				s.Align(s.Center), s.Gap(space2), s.Padding(6, space3), s.Wrap(true),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Text(tr("响应")).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Semibold), muted)
				ui.Dynamic(func() {
					res := d.Result.Get()
					if res == nil {
						ui.Text(tr("尚未发送请求")).Style(hintStyle)
						return
					}
					pill(itoa(res.Status)+" "+httpStatusText(res), statusTone(res.Status))
					ui.Text(res.Method+" "+res.Path).Style(tiny, muted, s.SingleLine(true)).Tooltip(res.Method + " " + res.Path)
					if res.Address != "" {
						ui.Text(res.Address).Style(tiny, muted, s.NoWrap(true)).Tooltip(res.Address)
					}
					ui.Text(trf("%d ms · %d 字节", res.DurationMs, res.Bytes)).Style(tiny, muted, s.NoWrap(true))
					ui.Spacer()
					modeButton(tr("表格"), "table", d.ViewMode)
					modeButton("JSON", "json", d.ViewMode)
					ui.Button(tr("复制响应")).Style(ghostBtn).OnClick(func() {
						ui.Current().WriteClipboard(rawResponseText(res))
						ui.Current().Toast(tr("已复制响应内容"))
					})
					ui.Button(tr("导出响应")).Style(ghostBtn).OnClick(func() {
						exportRawResult(ui.Current(), res)
					})
				})
			})
			ui.Dynamic(func() {
				res := d.Result.Get()
				if res == nil {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
						ui.Text(tr("选择方法并填写接口地址后点击“发送”，响应会显示在这里。")).Style(hintStyle)
					})
					return
				}
				if d.ViewMode.Get() == "table" {
					tbl := rawTable.Get()
					if tbl == nil {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
							ui.Text(tr("响应不是 JSON，无法以表格展示")).Style(hintStyle)
						})
						return
					}
					if len(tbl.Columns) == 0 || len(tbl.Rows) == 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
							ui.Text(tr("响应中没有可展示的表格数据")).Style(hintStyle)
						})
						return
					}
					consoleRawTable(tbl, keywordRows, filter, tableQuery)
					return
				}
				text := rawResponseText(res)
				if strings.TrimSpace(text) == "" {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
						ui.Text(tr("（响应体为空）")).Style(hintStyle)
					})
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(space3, space4)).Children(func() {
					findableText(text, find, monoStyle, s.Width(s.Fill), s.BreakAll(true))
				})
			})
		})
	})
}

// consoleRawTable renders the Any Request table view with persistent keyword
// highlighting and a top-right multi-condition filter/sort toolbar.
func consoleRawTable(tbl *es.TableData, keywordRows *ui.Memo[[]rawTableRow], keyword *ui.Signal[string], query *tableQueryState) {
	accessors := rawResponseAccessors(tbl.Columns)
	rows := ui.NewMemoFunc(func() []rawTableRow {
		return applyTableQuery(keywordRows.Get(), accessors, query)
	}, nil)
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		tableRowToolbar(tr("响应表格"), query, tableToolColumns(accessors),
			func() int { return len(rows.Get()) }, func() int { return len(keywordRows.Get()) })
		ui.Dynamic(func() {
			shown := rows.Get()
			if len(shown) == 0 {
				msg := tr("没有符合筛选条件的表格行")
				if strings.TrimSpace(keyword.Get()) != "" {
					msg = tr("无命中结果，请调整搜索关键字")
				}
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
					ui.Text(msg).Style(hintStyle)
				})
				return
			}
			cols := make([]ui.TableColumn, len(tbl.Columns))
			for i, c := range tbl.Columns {
				cols[i] = ui.TableColumn{ID: c, Title: tr(c), Width: 0, MinWidth: 110, Sortable: true}
			}
			tbl := ui.Table(shown, func(r rawTableRow) int { return r.Index }, cols, func(r rawTableRow, col int) {
				val := ""
				if col < len(r.Cells) {
					val = r.Cells[col]
				}
				if val == "" {
					ui.Text("-").Style(small, muted)
					return
				}
				cellText(val, keyword, small, s.SingleLine(true))
			}).RowHeight(28).SortBy(query.orders).Label(tr("响应表格")).Style(s.Width(s.Fill), s.Height(s.Fill))
			tbl.Rows.Selectable()
		})
	})
}

// rawTableRow carries the original row index so filtering keeps stable table
// keys across keyword changes.
type rawTableRow struct {
	Index int
	Cells []string
}

// rawRowMatches reports whether any cell contains keyword case-insensitively.
func rawRowMatches(cells []string, keyword string) bool {
	for _, c := range cells {
		if containsKeyword(c, keyword) {
			return true
		}
	}
	return false
}

// rawResponseText returns the response body to show: pretty-printed JSON when
// available, otherwise the raw body text.
func rawResponseText(res *es.RawResult) string {
	if res == nil {
		return ""
	}
	if res.IsJSON && res.Pretty != "" {
		return res.Pretty
	}
	return res.Body
}

// exportRawResult saves the current Any Request response body via a native
// save dialog (pretty JSON for JSON responses, otherwise raw text).
func exportRawResult(c *ui.Context, res *es.RawResult) {
	if res == nil {
		c.Toast(tr("当前没有可导出的响应"))
		return
	}
	text := rawResponseText(res)
	ext := "txt"
	if res.IsJSON && strings.TrimSpace(res.Pretty) != "" {
		ext = "json"
	}
	pathPart := strings.TrimPrefix(strings.TrimSpace(res.Path), "/")
	if i := strings.IndexAny(pathPart, "?&"); i >= 0 {
		pathPart = pathPart[:i]
	}
	name := strings.ToLower(strings.TrimSpace(res.Method)) + "-" + sanitizeFilename(pathPart) + "." + ext
	if strings.TrimSpace(pathPart) == "" {
		name = "response." + ext
	}
	go func() {
		path, derr := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       tr("导出响应"),
			DefaultPath: name,
		})
		if derr != nil || path == "" {
			return
		}
		werr := os.WriteFile(path, []byte(text), 0o644)
		c.Post(func() {
			if werr != nil {
				c.AddToast(ui.Toast{Title: tr("导出失败"), Description: werr.Error(), Type: "error"})
				return
			}
			c.Toast(trf("已导出响应到 %s", path))
		})
	}()
}

// httpStatusText returns the reason phrase of an HTTP status code for
// display next to the numeric status.
func httpStatusText(res *es.RawResult) string {
	if res == nil {
		return ""
	}
	// net/http stores "200 OK" in StatusText; show only the reason part.
	if idx := strings.IndexByte(res.StatusText, ' '); idx >= 0 {
		return strings.TrimSpace(res.StatusText[idx+1:])
	}
	return res.StatusText
}
