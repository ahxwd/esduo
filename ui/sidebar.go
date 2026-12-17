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

var themeModes = []string{"system", "light", "dark"}

func themeIndex(v string) int {
	for i, m := range themeModes {
		if m == v {
			return i
		}
	}
	return 0
}

func themeLabel(v string) string {
	switch v {
	case "light":
		return tr("浅色")
	case "dark":
		return tr("深色")
	default:
		return tr("跟随系统")
	}
}

// Sidebar renders the left navigation: connection profiles as a compact tree
// that expands into cluster shortcuts, index search and the index list, plus
// the connection editor, delete confirmation and settings dialogs.
func Sidebar(st *state.AppState) {
	editing := ui.NewSignal[*es.Profile](nil)
	confirmDeleteProfile := ui.NewSignal("")
	indexFilter := ui.NewSignal("")
	collapsedSections := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	initialExpanded := map[string]bool{}
	for _, p := range st.Profiles.Peek() {
		initialExpanded[p.ID] = p.ID == st.ActiveProfileID.Peek()
	}
	expanded := ui.NewSignalFunc(initialExpanded, maps.Equal)

	ui.Watch(st.ActiveProfileID.Get, func(id, prev string) {
		if id == "" || expanded.Peek()[id] {
			return
		}
		expanded.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[id] = true
			return cp
		})
	})
	ui.WatchFunc(st.ConnStates.Get, func(states map[string]state.ConnState, _ map[string]state.ConnState) {
		cur := expanded.Peek()
		var next map[string]bool
		set := func(id string, v bool) {
			if cur[id] == v {
				return
			}
			if next == nil {
				next = maps.Clone(cur)
				if next == nil {
					next = map[string]bool{}
				}
			}
			next[id] = v
		}
		for id, cs := range states {
			switch cs.Status {
			case state.StatusConnecting, state.StatusConnected:
				set(id, true)
			case state.StatusIdle:
				set(id, false)
			}
		}
		if next != nil {
			expanded.Set(next)
		}
	}, maps.Equal)

	ui.Column().Style(sidebarBox).Children(func() {
		// Header.
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2),
			s.Padding(space3, space3, space2, space3),
		).Children(func() {
			ui.Text("EsDuo").Style(s.FontSize(15), s.FontWeight(s.Bold), s.Grow(1))
			ui.Button(tr("新建连接")).Style(s.Of(smallBtn, s.MinHeight(28))).OnClick(func() {
				p := es.NewProfile()
				editing.Set(&p)
			})
		})

		// Connection tree.
		ui.ScrollView().Style(s.Grow(1), s.Padding(0, space2, space2, space2), s.Gap(4)).Children(func() {
			ui.Show(func() bool { return len(st.Profiles.Get()) == 0 }, func() {
				ui.Box().Style(s.Padding(space2, space2)).Children(func() {
					ui.Text(tr("还没有连接。点击右上角“新建连接”添加 Elasticsearch 节点地址；连接配置只保存在本机。")).Style(hintStyle, s.LineHeight(1.5))
				})
			})
			ui.For(st.Profiles, func(p es.Profile) string { return p.ID }, func(p es.Profile) {
				connectionTree(st, p, expanded, collapsedSections, indexFilter, func(p es.Profile) {
					cp := p.Clone()
					editing.Set(&cp)
				}, func(id string) { confirmDeleteProfile.Set(id) })
			})
		})

		// Footer.
		ui.Column().Style(s.Padding(space2, space3), s.Gap(space1), s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
				ui.Text("v"+st.CurrentVersion()).Style(tiny, muted)
				ui.Show(func() bool { return st.Debug != nil && st.Debug.Enabled.Get() }, func() {
					pill(tr("调试中"), "warning")
				})
				ui.Spacer()
				ui.Button(tr("设置")).Tooltip(tr("设置与在线更新")).Style(ghostBtn).OnClick(func() {
					st.SettingsOpen.Set(true)
				})
			})
		})
	})

	connEditor(st, editing)
	confirmDeleteProfileDialog(st, confirmDeleteProfile)
	settingsDialog(st, st.SettingsOpen)
}

// connectionTree renders one saved profile as a compact two-line row that
// expands into cluster shortcuts, an index filter and the index list.
func connectionTree(st *state.AppState, p es.Profile, expanded *ui.Signal[map[string]bool],
	collapsedSections *ui.Signal[map[string]bool], indexFilter *ui.Signal[string],
	edit func(es.Profile), askDelete func(string)) {
	rt := st.Runtime(p.ID)
	isExpanded := func() bool { return expanded.Get()[p.ID] }
	indicesKey := p.ID + ":indices"
	indicesCollapsed := func() bool { return collapsedSections.Get()[indicesKey] }
	toggleIndices := func() {
		collapsedSections.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[indicesKey] = !cp[indicesKey]
			return cp
		})
	}
	active := func() bool { return st.ActiveProfileID.Get() == p.ID }
	keepTree := func() bool {
		switch st.ConnStateOf(p.ID).Status {
		case state.StatusConnected:
			return true
		case state.StatusConnecting:
			return rt.OverviewLoaded.Get()
		default:
			return false
		}
	}
	toggleExpanded := func() {
		expanded.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[p.ID] = !cp[p.ID]
			return cp
		})
	}
	activate := func() { st.ActivateProfile(ui.Current(), p.ID) }

	filteredIndices := ui.NewMemoFunc(func() []es.IndexSummary {
		ov := rt.Overview.Get()
		if ov == nil {
			return nil
		}
		q := strings.ToLower(strings.TrimSpace(indexFilter.Get()))
		if q == "" {
			return ov.Indices
		}
		out := make([]es.IndexSummary, 0, len(ov.Indices))
		for _, idx := range ov.Indices {
			if strings.Contains(strings.ToLower(idx.Name), q) {
				out = append(out, idx)
			}
		}
		return out
	}, nil)

	moreMenu := func(m *ui.Menu) {
		busy := st.ProfileBusy(p.ID)
		if busy {
			m.Item(tr("请先断开连接后再编辑或删除")).Disabled(true)
			m.Separator()
		}
		m.Item(tr("编辑连接")).Disabled(busy).OnClick(func() { edit(p) })
		m.Item(tr("复制连接")).Disabled(busy).OnClick(func() { st.DuplicateProfile(ui.Current(), p.ID) })
		m.Separator()
		m.Item(tr("删除连接")).Danger().Disabled(busy).OnClick(func() { askDelete(p.ID) })
	}
	contextMenu := func(m *ui.Menu) {
		status := st.ConnStates.Peek()[p.ID].Status
		if status == "" {
			status = state.StatusIdle
		}
		if expanded.Peek()[p.ID] {
			m.Item(tr("收起")).OnClick(toggleExpanded)
		} else {
			m.Item(tr("展开")).OnClick(toggleExpanded)
		}
		m.Separator()
		switch status {
		case state.StatusConnected:
			m.Item(tr("重新连接")).OnClick(func() { st.ReconnectCluster(ui.Current(), p.ID) })
			m.Item(tr("断开连接")).OnClick(func() { st.DisconnectCluster(ui.Current(), p.ID) })
		case state.StatusConnecting:
			m.Item(tr("正在连接…")).Disabled(true)
		default:
			m.Item(tr("连接")).OnClick(func() { st.ConnectProfile(ui.Current(), p.ID) })
		}
		m.Separator()
		busy := st.ProfileBusy(p.ID)
		if busy {
			m.Item(tr("请先断开连接后再编辑或删除")).Disabled(true)
			m.Separator()
		}
		m.Item(tr("编辑连接")).Disabled(busy).OnClick(func() { edit(p) })
		m.Item(tr("复制连接")).Disabled(busy).OnClick(func() { st.DuplicateProfile(ui.Current(), p.ID) })
		m.Separator()
		m.Item(tr("删除连接")).Danger().Disabled(busy).OnClick(func() { askDelete(p.ID) })
	}
	connectBtnStyle := s.Of(smallBtn, s.Padding(2, 8), s.FontSize(11), s.MinHeight(22))

	ui.Column().Style(s.Gap(2)).Children(func() {
		// Two-line header card.
		ui.Column().Style(
			s.Direction(s.Vertical), s.Gap(2), s.Padding(6, space2), s.Radius(radiusLg),
			s.BorderWidth(1), s.BorderColor(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.When(active, rowSelected),
		).ContextMenu(contextMenu).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Row().Style(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Grow(1), s.MinWidth(0), s.MinHeight(28),
					s.Padding(2, 2), s.Radius(radiusMd), s.Cursor(s.CursorPointer),
					s.Hover(s.Background(s.Palette.SurfacePressed)),
				).Label(tr("展开或收起 ") + p.Name).Tooltip(tr("左键展开或收起；右键连接 / 断开 / 重连")).OnClick(toggleExpanded).Children(func() {
					ui.Text(func() string {
						if isExpanded() {
							return "▾"
						}
						return "▸"
					}).Style(s.FontSize(16), s.FontWeight(s.Bold), s.Width(18), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					statusDot(func() string { return st.ConnStateOf(p.ID).Status })
					ui.Text(p.Name).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1), s.SingleLine(true)).
						Tooltip(fmt.Sprintf("%s\n%s · %s\n左键展开或收起，右键连接 / 断开 / 重连", p.Name, p.DisplayURLs(), p.AuthLabel()))
				})
				ui.Show(func() bool { return st.ConnStateOf(p.ID).Status == state.StatusConnecting }, func() {
					ui.Spinner().Style(s.Width(14), s.Height(14))
				})
				ui.Show(func() bool {
					stt := st.ConnStateOf(p.ID).Status
					return stt == state.StatusIdle || stt == state.StatusError
				}, func() {
					ui.Button(tr("连接")).Label(tr("连接 ") + p.Name).Tooltip(tr("连接到 ") + p.Name).Style(connectBtnStyle).OnClick(func() {
						st.ConnectProfile(ui.Current(), p.ID)
					})
				})
				ui.Button("⋯").Label(tr("更多操作 ") + p.Name).Tooltip(tr("编辑 / 复制 / 删除（需先断开连接）")).Style(sidebarIconBtn).PopoverMenuButton(moreMenu)
			})
			// Second line: state or address/auth summary.
			ui.Row().Style(s.Gap(space1), s.Align(s.Center), s.Padding(0, 0, 0, 22)).Children(func() {
				ui.Text(func() string {
					cs := st.ConnStateOf(p.ID)
					switch cs.Status {
					case state.StatusConnected:
						health := strings.ToUpper(cs.Health)
						if health == "" {
							health = "-"
						}
						return trf("已连接 · %s · %d 节点 / %d 索引", health, cs.Nodes, cs.Indices)
					case state.StatusConnecting:
						return tr("连接中…")
					case state.StatusError:
						return tr("连接失败：") + cs.Message
					default:
						return p.DisplayURLs() + " · " + p.AuthLabel()
					}
				}).Style(tiny, muted, s.Grow(1), s.SingleLine(true))
				ui.Show(keepTree, func() {
					ui.Button(tr("重连")).Label(tr("重新连接 ") + p.Name).Style(ghostBtn).
						Disabled(func() bool { return st.ConnStateOf(p.ID).Status == state.StatusConnecting }).
						OnClick(func() { st.ReconnectCluster(ui.Current(), p.ID) })
					ui.Button(tr("断开")).Label(tr("断开连接 ") + p.Name).Style(ghostBtn).
						Disabled(func() bool { return st.ConnStateOf(p.ID).Status == state.StatusConnecting }).
						OnClick(func() { st.DisconnectCluster(ui.Current(), p.ID) })
				})
			})
		})

		// Expanded children.
		ui.Show(isExpanded, func() {
			ui.Column().Style(
				s.Padding(space1, 0, 2, 18), s.Gap(1),
				s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Show(keepTree, func() {
					ui.Row().Style(clickRow, s.Padding(2, 6)).OnClick(func() {
						activate()
						st.OpenOverviewTab(ui.Current())
					}).Children(func() {
						ui.Text(tr("集群概览")).Style(small)
						ui.Spacer()
						ui.Text(func() string {
							cs := st.ConnStateOf(p.ID)
							h := strings.ToUpper(cs.Health)
							if h == "" {
								h = "-"
							}
							return fmt.Sprintf("%s · %d 节点", h, cs.Nodes)
						}).Style(tiny, muted)
					})
					ui.Row().Style(clickRow, s.Padding(2, 6)).OnClick(func() {
						activate()
						st.OpenIndicesTab(ui.Current())
					}).Children(func() {
						ui.Text(tr("索引管理")).Style(small)
						ui.Spacer()
						ui.Text(func() string {
							return trf("%d 索引", st.ConnStateOf(p.ID).Indices)
						}).Style(tiny, muted)
					})
					ui.Row().Style(clickRow, s.Padding(2, 6)).OnClick(func() {
						activate()
						st.OpenQueryTab(ui.Current())
					}).Children(func() {
						ui.Text(tr("结构化查询")).Style(small)
						ui.Spacer()
						ui.Text("DSL").Style(tiny, muted)
					})
					ui.Row().Style(clickRow, s.Padding(2, 6)).OnClick(func() {
						activate()
						st.OpenConsoleTab(ui.Current())
					}).Children(func() {
						ui.Text(tr("任意请求")).Style(small)
						ui.Spacer()
						ui.Text("REST").Style(tiny, muted)
					})

					// Index list section.
					ui.Row().Style(s.Padding(2, 6), s.Gap(space1), s.Align(s.Center)).Children(func() {
						ui.Button(func() string {
							if indicesCollapsed() {
								return "▸"
							}
							return "▾"
						}).Label(tr("收起或展开索引")).Tooltip(tr("收起或展开索引列表")).Style(sidebarIconBtn).OnClick(toggleIndices)
						ui.Text(tr("索引")).Style(sectionTitle)
						ui.Text(func() string {
							ov := rt.Overview.Get()
							if ov == nil {
								return ""
							}
							return fmt.Sprintf("(%d)", len(ov.Indices))
						}).Style(tiny, muted)
						ui.Spacer()
						ui.Show(rt.OverviewLoading, func() { ui.Spinner().Style(s.Width(12), s.Height(12)) })
						ui.Button("↻").Label(tr("刷新索引与集群概览")).Tooltip(tr("刷新索引与集群概览")).Style(sidebarIconBtn).
							Disabled(func() bool { return rt.OverviewLoading.Get() }).
							OnClick(func() { st.RefreshOverview(ui.Current(), p.ID) })
					})
					ui.Show(func() bool { return !indicesCollapsed() }, func() {
						ui.Box().Style(s.Padding(0, 2, 2, 2)).Children(func() {
							ui.TextInput(indexFilter).Placeholder(tr("搜索索引名称…")).Label(tr("搜索索引")).Style(s.Width(s.Fill), s.FontSize(11), s.Padding(2, 6), s.MinHeight(22))
						})
						errorBanner(func() string { return rt.OverviewError.Get() })
						ui.Show(func() bool {
							ov := rt.Overview.Get()
							return ov != nil && len(ov.Indices) > 0 && len(filteredIndices.Get()) == 0
						}, func() {
							ui.Text(tr("没有匹配的索引")).Style(hintStyle, s.Padding(0, 2))
						})
						ui.Show(func() bool {
							ov := rt.Overview.Get()
							return ov == nil && rt.OverviewLoading.Get()
						}, func() {
							ui.Text(tr("正在加载索引…")).Style(hintStyle, s.Padding(2, 4))
						})
						ui.Show(func() bool {
							ov := rt.Overview.Get()
							return ov != nil && len(ov.Indices) == 0
						}, func() {
							ui.Text(tr("集群中还没有索引，可在“索引管理”中新建。")).Style(hintStyle, s.Padding(2, 4))
						})
						ui.For(filteredIndices, func(idx es.IndexSummary) string { return p.ID + ":" + idx.Name }, func(idx es.IndexSummary) {
							ui.Row().Style(clickRow, s.Padding(2, 6)).OnClick(func() {
								activate()
								st.OpenBrowserTab(ui.Current(), idx.Name)
							}).Children(func() {
								toneDot(indexHealthTone(idx.Health))
								ui.Text(idx.Name).Style(s.Grow(1), small, s.SingleLine(true)).Tooltip(fmt.Sprintf("%s · %s 文档 · %s", idx.Name, formatExact(idx.DocsCount), formatBytes(idx.StoreSizeBytes)))
								ui.Show(func() bool { return idx.IsClosed() }, func() { pill(tr("关闭"), "warning") })
								ui.Text(formatExact(idx.DocsCount)).Style(tiny, muted, s.NoWrap(true))
							})
						})
					})
				}, func() {
					ui.Text(tr("连接后加载索引入口与集群信息")).Style(hintStyle, s.Padding(space1, space2))
				})
			})
		})
	})
}

func confirmDeleteProfileDialog(st *state.AppState, id *ui.Signal[string]) {
	ui.DialogFor(id, func(profileID string, panel ui.Element) {
		panel.Label(tr("删除连接"))
		panel.Style(s.Width(440), s.Padding(18), s.Gap(12))
		c := ui.Current()
		name := profileID
		if p, ok := st.Profile(profileID); ok {
			name = p.Name
		}
		busy := st.ProfileBusy(profileID)
		ui.Text(tr("删除连接")).Style(s.FontSize(16), s.FontWeight(s.Bold))
		if busy {
			ui.Text(fmt.Sprintf(tr("连接 “%s” 当前仍处于连接状态，请先断开连接后再删除。"), name)).
				Style(s.FontSize(13), s.TextColor(s.Palette.Warning))
		} else {
			ui.Text(fmt.Sprintf(tr("确定删除连接 “%s” 吗？保存的配置与隔离存储的密码 / API Key 会一并移除，不影响 Elasticsearch 集群本身。"), name)).
				Style(s.FontSize(13))
		}
		ui.Row().Style(s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { id.Set("") })
			ui.Button(tr("确认删除")).Style(primaryDanger).Disabled(busy).OnClick(func() {
				st.DeleteProfile(c, profileID)
				id.Set("")
			})
		})
	})
}
