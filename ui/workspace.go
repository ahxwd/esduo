// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/i18n"
	"mygo-esduo/state"
)

// Root builds the whole window: a resizable split between the sidebar and the
// workspace. It restores the saved sidebar width and kicks off optional
// auto-connect and update checks.
func Root(st *state.AppState) {
	c := ui.Current()

	// Install the saved palette before building the view: built-in modes
	// follow the system appearance, the editor-inspired ones pin their own
	// theme on the window.
	prefs := st.Prefs.Peek()
	applyWindowTheme(c, prefs.Theme)

	width := prefs.SidebarWidth
	if width < 220 {
		width = 290
	}
	sidebarWidth := ui.NewSignal[float32](width)
	ui.Watch(sidebarWidth.Get, func(v, prev float32) {
		if v == prev {
			return
		}
		prefs := st.Prefs.Peek()
		prefs.SidebarWidth = v
		st.Prefs.Set(prefs)
		st.SavePrefs(c)
	})

	if st.AutoCheckEnabled() {
		c.After(1500*time.Millisecond, func() { st.AutoCheckUpdates(c) })
	}

	if st.Prefs.Peek().AutoConnect {
		if id := st.Prefs.Peek().ActiveProfileID; id != "" {
			if _, ok := st.Profile(id); ok && st.ConnStateOf(id).Status == state.StatusIdle {
				c.After(150*time.Millisecond, func() {
					if st.ConnStateOf(id).Status == state.StatusIdle {
						st.ConnectProfile(c, id)
					}
				})
			}
		}
	}

	// Rebuild the whole view when the UI language changes so every static
	// label across all modules switches language together.
	ui.DynamicOn(func() string { return st.Prefs.Get().EffectiveLanguage() }, func(lang string) {
		i18n.Set(lang)
		ui.Column().Style(fillCol).Children(func() {
			ui.Show(func() bool { return st.LoadErr.Get() != "" }, func() {
				ui.Box().Style(s.Width(s.Fill), s.Padding(space2, space4), s.Background(s.Palette.Danger.Alpha(0.12))).Children(func() {
					ui.Text(func() string { return tr("读取本地配置失败：") + st.LoadErr.Get() }).Style(s.FontSize(12), s.TextColor(s.Palette.Danger))
				})
			})
			ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Split(sidebarWidth, func() {
					Sidebar(st)
				}, func() {
					Workspace(st)
				}).Reset(290).Limits(ui.SplitLimits{FirstMin: 240, FirstMax: 480, SecondMin: 760}).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	})
}

func tabDisplayTitle(t state.WorkspaceTab) string {
	switch t.Kind {
	case state.TabOverview:
		return tr("集群概览")
	case state.TabIndices:
		return tr("索引管理")
	case state.TabBrowser:
		return t.Index
	case state.TabQuery:
		return tr("结构化查询")
	case state.TabConsole:
		return tr("任意请求")
	default:
		return t.Title
	}
}

// Workspace is the right-hand side: the connection context bar, tab strip,
// active tab content and the status bar.
func Workspace(st *state.AppState) {
	ui.Column().Style(mainBox).Children(func() {
		ui.Dynamic(func() {
			p, ok := st.ActiveProfile()
			if !ok {
				ui.Row().Style(topBar).Children(func() {
					ui.Text("EsDuo").Style(s.FontSize(14), s.FontWeight(s.Bold))
					ui.Text(tr("在左侧新建或选择一个连接，点击“连接”开始使用")).Style(hintStyle)
				})
				return
			}
			cs := st.ConnStateOf(p.ID)
			rt := st.Runtime(p.ID)
			ui.Row().Style(topBar).Children(func() {
				ui.Text(p.Name).Style(s.FontSize(14), s.FontWeight(s.Bold), s.SingleLine(true))
				statusDot(func() string { return cs.Status })
				ui.Text(func() string {
					switch cs.Status {
					case state.StatusConnected:
						return tr("已连接")
					case state.StatusConnecting:
						return tr("连接中…")
					case state.StatusError:
						return tr("连接失败")
					default:
						return tr("未连接")
					}
				}).Style(hintStyle)
				ui.Show(func() bool { return cs.Status == state.StatusConnected }, func() {
					ui.Dynamic(func() {
						h := rt.Health.Get()
						if h == nil {
							return
						}
						pill(healthLabel(h.Status), healthTone(h.Status))
					})
					ui.Text(func() string {
						if h := rt.Health.Get(); h != nil {
							return trf("%s · %d 节点", h.ClusterName, h.NumberOfNodes)
						}
						return ""
					}).Style(hintStyle, s.SingleLine(true))
					ui.Show(func() bool {
						info := rt.Info.Get()
						return info != nil && info.Version != ""
					}, func() {
						ui.Text(func() string {
							info := rt.Info.Get()
							if info == nil {
								return ""
							}
							v := "v" + info.Version
							if info.Distribution != "" {
								v += " · " + info.Distribution
							}
							return v
						}).Style(tiny, muted)
					})
				})
				ui.Spacer()
				ui.Show(func() bool { return st.Update.Release.Get() != nil }, func() {
					ui.Button(func() string {
						if rel := st.Update.Release.Get(); rel != nil {
							return tr("发现新版本 v") + rel.Version
						}
						return tr("发现新版本")
					}).Style(smallBtn).Tooltip(tr("打开设置查看更新")).OnClick(func() { st.SettingsOpen.Set(true) })
				})
				ui.Button(tr("刷新")).Style(smallBtn).Tooltip(tr("刷新集群健康、节点与索引列表")).Disabled(func() bool {
					return cs.Status != state.StatusConnected || rt.OverviewLoading.Get()
				}).OnClick(func() {
					st.RefreshOverview(ui.Current(), p.ID)
				})
			})
		})

		// Tab strip.
		ui.Show(func() bool { return len(st.Tabs.Get()) > 0 }, func() {
			ui.Row().Style(tabBar).Children(func() {
				ui.For(st.Tabs, func(t state.WorkspaceTab) string { return t.ID }, func(t state.WorkspaceTab) {
					ui.Row().Style(
						tabChip,
						s.When(func() bool { return st.ActiveTabID.Get() == t.ID }, tabChipActive),
					).OnClick(func() { st.SelectTab(ui.Current(), t.ID) }).Children(func() {
						ui.Text(tabDisplayTitle(t)).Style(s.FontSize(12), s.SingleLine(true), s.MaxWidth(220))
						ui.Button("×").Label(tr("关闭 ")+tabDisplayTitle(t)).Tooltip(tr("关闭标签")).Style(
							s.Padding(0, 5), s.FontSize(12), s.MinWidth(0), s.Radius(radiusSm),
							s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
							s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
						).OnClick(func() { st.CloseTab(t.ID) })
					})
				})
			})
		})

		// Active tab content.
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.DynamicOn(st.ActiveTabID.Get, func(id string) {
				tab, ok := st.TabByIDPeek(id)
				if !ok {
					emptyWorkspace(st)
					return
				}
				if _, ok := st.Profile(tab.ProfileID); !ok {
					emptyWorkspace(st)
					return
				}
				switch tab.Kind {
				case state.TabOverview:
					OverviewView(st, tab)
				case state.TabIndices:
					IndicesView(st, tab)
				case state.TabBrowser:
					BrowserView(st, tab)
				case state.TabQuery:
					QueryView(st, tab)
				case state.TabConsole:
					ConsoleView(st, tab)
				default:
					emptyWorkspace(st)
				}
			})
		})

		// Status bar.
		ui.Row().Style(statusBar).Children(func() {
			ui.Text(func() string {
				p, ok := st.ActiveProfile()
				if !ok {
					return tr("未选择连接")
				}
				cs := st.ConnStateOf(p.ID)
				if cs.Status == state.StatusConnected {
					parts := []string{p.Name}
					if cs.ClusterName != "" {
						parts = append(parts, cs.ClusterName)
					}
					if cs.Message != "" {
						parts = append(parts, cs.Message)
					}
					return strings.Join(parts, " · ")
				}
				if cs.Message != "" {
					return p.Name + " · " + cs.Message
				}
				return p.Name + tr(" · 未连接")
			}).Style(hintStyle, s.SingleLine(true))
			ui.Show(func() bool {
				p, ok := st.ActiveProfile()
				return ok && st.Runtime(p.ID).OverviewLoading.Get()
			}, func() {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Spinner().Style(s.Width(12), s.Height(12))
					ui.Text(tr("正在刷新集群信息…")).Style(hintStyle)
				})
			})
			ui.Spacer()
			ui.Show(func() bool { return st.Debug != nil && st.Debug.Enabled.Get() }, func() {
				pill(tr("调试日志"), "warning")
			})
			ui.Text(func() string {
				p, ok := st.ActiveProfile()
				if !ok || st.ConnStateOf(p.ID).Status != state.StatusConnected {
					return ""
				}
				cs := st.ConnStateOf(p.ID)
				return trf("%d 索引", cs.Indices)
			}).Style(hintStyle)
			ui.Text(tr("写操作（删除索引、关闭索引等）会真实作用到集群")).Style(hintStyle)
		})
	})
}

func emptyWorkspace(st *state.AppState) {
	ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
		ui.Column().Style(s.Gap(space3), s.Align(s.Center), s.MaxWidth(620)).Children(func() {
			ui.Text("EsDuo").Style(s.FontSize(22), s.FontWeight(s.Bold))
			ui.Text(tr("原生 GPU 渲染的 Elasticsearch 桌面客户端 · 兼容 Elasticsearch 5/6/7/8 与 OpenSearch")).Style(hintStyle)
			ui.Show(func() bool { return st.ActiveProfileID.Get() == "" }, func() {
				ui.Column().Style(
					s.Gap(space1), s.Padding(space3, space4), s.Radius(radiusLg),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Text(tr("① 在左侧点击“新建连接”创建连接：填写节点地址（如 http://localhost:9200）与认证方式")).Style(small, muted)
					ui.Text(tr("② 点击连接行上的“连接”测试并接入集群，自动加载健康状态、节点与索引列表")).Style(small, muted)
					ui.Text(tr("③ 在左侧打开集群概览、索引管理、浏览文档、结构化查询与任意请求控制台")).Style(small, muted)
				})
			}, func() {
				ui.Show(func() bool {
					p, ok := st.ActiveProfile()
					return ok && st.ConnStateOf(p.ID).Status == state.StatusConnected
				}, func() {
					ui.Row().Style(s.Gap(space2), s.Wrap(true)).Children(func() {
						ui.PrimaryButton(tr("打开集群概览")).Style(smallBtn).OnClick(func() { st.OpenOverviewTab(ui.Current()) })
						ui.Button(tr("索引管理")).Style(smallBtn).OnClick(func() { st.OpenIndicesTab(ui.Current()) })
						ui.Button(tr("结构化查询")).Style(smallBtn).OnClick(func() { st.OpenQueryTab(ui.Current()) })
						ui.Button(tr("任意请求")).Style(smallBtn).OnClick(func() { st.OpenConsoleTab(ui.Current()) })
					})
				}, func() {
					ui.Text(tr("当前连接未连接，点击左侧连接行的“连接”重新连接后再浏览索引与文档。")).Style(small, muted)
				})
			})
		})
	})
}
