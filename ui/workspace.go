package uiapp

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/i18n"
	"mygo-esduo/state"
	"mygo-esduo/storage"
)

// applyDisplayPrefs applies the display preferences that live on the engine
// and window: theme palette (with the chosen font family), app icon and
// window opacity.
func applyDisplayPrefs(c *ui.Context, prefs storage.Preferences, dirs ...string) {
	if w := mygo.CurrentWindow(); w != nil {
		w.SetOpacity(prefs.EffectiveWindowOpacity())
	}
	if mygo.App.IsReady() {
		mygo.Theme.SetSource(ThemeSourceFor(prefs.Theme))
	}
	applyWindowTheme(c, prefs.Theme, prefs.EffectiveFontFamily())
	applyAppIcon(prefs.EffectiveAppIcon(), dirs...)
}

// Root builds the whole window: a resizable split between the sidebar and the
// workspace, the custom title bar and the fixed bottom status bar. It
// restores the saved sidebar width/collapsed state and starts the optional
// auto-connect, update check and idle auto-lock timers.
func Root(st *state.AppState) {
	c := ui.Current()

	// Install the saved palette before building the view: built-in modes
	// follow the system appearance, the editor-inspired ones pin their own
	// theme on the window.
	prefs := st.Prefs.Peek()
	applyDisplayPrefs(c, prefs, st.Store.Dir)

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
	sidebarCollapsed := ui.NewSignal(prefs.SidebarCollapsed)
	ui.Watch(sidebarCollapsed.Get, func(v, prev bool) {
		if v == prev {
			return
		}
		prefs := st.Prefs.Peek()
		prefs.SidebarCollapsed = v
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

	// Idle auto-lock: a one-shot timer is armed for the configured idle delay
	// and re-armed whenever the lock settings change or the user moves the
	// pointer or presses a key. The timer callback itself runs on the UI
	// thread, so locking is safe from it.
	var idleCancel func()
	cancelIdle := func() {
		if idleCancel != nil {
			idleCancel()
			idleCancel = nil
		}
	}
	var scheduleIdle func()
	scheduleIdle = func() {
		cancelIdle()
		if st.Locked.Peek() || !st.AppLockSet.Peek() {
			return
		}
		mins := st.Prefs.Peek().EffectiveAutoLockMinutes()
		if mins <= 0 {
			return
		}
		idleCancel = c.After(time.Duration(mins)*time.Minute, func() {
			idleCancel = nil
			if !st.Locked.Peek() && st.AppLockSet.Peek() && st.Prefs.Peek().EffectiveAutoLockMinutes() > 0 {
				st.LockApp(c)
			}
		})
	}
	touchActivity := func() { scheduleIdle() }
	ui.Watch(st.Locked.Get, func(locked, _ bool) {
		if locked {
			cancelIdle()
			return
		}
		scheduleIdle()
	})
	ui.Watch(st.AppLockSet.Get, func(_, _ bool) { scheduleIdle() })
	ui.Watch(func() int { return st.Prefs.Get().EffectiveAutoLockMinutes() }, func(mins, prev int) {
		if mins != prev {
			scheduleIdle()
		}
	})
	scheduleIdle()

	// While locked, only the lock screen is rendered: the sidebar, workspace
	// tabs and dialogs are gone, so no cluster data stays visible. Show
	// switches between the two branches so the lock screen's Enter/Exit
	// transition plays on lock and unlock.
	ui.Show(st.Locked, func() {
		lockScreen(st)
	}, func() {
		// Rebuild the whole view when the UI language changes so every static
		// label switches together.
		ui.DynamicOn(func() string { return st.Prefs.Get().EffectiveLanguage() }, func(lang string) {
			i18n.Set(lang)
			ui.Column().Style(fillCol, ui.Animate(lockScreenMotion), s.Enter(s.Opacity(0))).
				OnPointerMove(func(float32, float32) { touchActivity() }).
				OnKey(func(ui.KeyEvent) bool { touchActivity(); return false }).Children(func() {
				windowTitleBar(st, sidebarCollapsed)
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
					}).Reset(290).
						Limits(ui.SplitLimits{FirstMin: 240, FirstMax: 480, SecondMin: 760}).
						Collapsed(sidebarCollapsed).
						Style(s.Width(s.Fill), s.Height(s.Fill))
				})
				// Fixed bottom status bar: spans the whole window (sidebar
				// included) and stays put across every page and tab.
				statusBarRow(st)
				// Settings and its nested dialogs live at the root so the
				// title-bar settings button keeps working while the sidebar
				// is collapsed.
				settingsDialog(st, st.SettingsOpen)
			})
		})
	})
}

// windowTitleBarHeight is the fallback title-bar height when the host reports
// no custom title-bar metrics (e.g. headless tests or full screen).
const windowTitleBarHeight float32 = 38

// windowTitleBar draws the app's own title bar on a window with a hidden
// native title bar. The controls follow the host system: macOS draws the
// close / minimize / maximize dots at the far left and Windows / Linux keep
// their native caption buttons at the right (reserved through TitleBar()).
// Settings and the sidebar collapse/expand toggle are icon-only buttons at
// the left of the remaining row.
func windowTitleBar(st *state.AppState, sidebarCollapsed *ui.Signal[bool]) {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		h := b.Height
		if h < windowTitleBarHeight {
			h = windowTitleBarHeight
		}
		left := b.Left + space2
		if runtime.GOOS == "darwin" && b.Left == 0 {
			left = 10
		}
		return s.Of(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
			s.Width(s.Fill), s.Height(h), s.MinHeight(h), s.NoShrink(true),
			s.Padding(0, b.Right+space2, 0, left),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		)
	})).Children(func() {
		if runtime.GOOS == "darwin" {
			macWindowControls()
		}
		ui.Button("").Label(tr("打开设置")).Tooltip(tr("设置与在线更新")).Style(titleBarIconBtn).OnClick(func() {
			st.SettingsOpen.Set(true)
		}).Children(func() {
			ui.Icon(iconSettings).Style(s.Width(16), s.Height(16))
		})
		ui.Show(func() bool { return !sidebarCollapsed.Get() }, func() {
			ui.Button("").Label(tr("收起侧边栏")).Tooltip(tr("收起侧边栏，让工作区使用全部宽度")).Style(titleBarIconBtn).
				OnClick(func() { sidebarCollapsed.Set(true) }).Children(func() {
				ui.Icon(iconSidebar).Style(s.Width(16), s.Height(16))
			})
		})
		ui.Show(sidebarCollapsed, func() {
			ui.Button("").Label(tr("展开侧边栏")).Tooltip(tr("展开侧边栏")).Style(titleBarIconBtn).
				OnClick(func() { sidebarCollapsed.Set(false) }).Children(func() {
				ui.Icon(iconSidebar).Style(s.Width(16), s.Height(16))
			})
		})
		ui.Spacer()
	})
}

// macWindowControls draws the three macOS traffic-light buttons at the top
// left of the custom title bar. The native window buttons are hidden on
// macOS (WindowOptions.HideWindowButtons) so these always show above the
// app's own title bar and follow the same red / yellow / green layout.
func macWindowControls() {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(0, space2, 0, 0),
	).Children(func() {
		windowDot(tr("关闭窗口"), "×", s.Hex("#ff5f57"), func(w *mygo.Window) { w.Close() })
		windowDot(tr("最小化窗口"), "−", s.Hex("#febc2e"), func(w *mygo.Window) { w.Minimize() })
		windowDot(tr("最大化窗口"), "+", s.Hex("#28c840"), func(w *mygo.Window) { w.ToggleMaximize() })
	})
}

// windowDot renders one 12 DIP macOS-style circular window button. Like the
// system's traffic lights, the glyph appears on hover so the dots read as
// close / minimize / maximize controls.
func windowDot(label, glyph string, color s.Color, action func(*mygo.Window)) {
	hover := ui.NewSignal(false)
	ui.Button("").Label(label).Tooltip(label).Style(
		s.Width(12), s.Height(12), s.MinWidth(12), s.MinHeight(12), s.Padding(0),
		s.Radius(6), s.BorderWidth(0), s.Background(color), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Shadow(s.BoxShadow{Blur: 6, Spread: 1, Color: color.Alpha(0.55)})),
	).OnHover(func(in bool) { hover.Set(in) }).OnClick(func() {
		if w := mygo.CurrentWindow(); w != nil {
			action(w)
		}
	}).Children(func() {
		ui.Show(hover, func() {
			ui.Text(glyph).Style(
				s.FontSize(10), s.FontWeight(s.Bold), s.LineHeight(1),
				s.TextColor(s.RGBA(0, 0, 0, 0.62)),
			)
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

// Workspace is the right-hand side: the connection context bar, tab strip
// and the active tab content. The bottom status bar is pinned at the root.
func Workspace(st *state.AppState) {
	ui.Column().Style(mainBox).Children(func() {
		// Environment guard border: a thick colored strip at the very top of
		// the workspace so production (red by default) is unmistakable at a
		// glance even when several windows are open side by side.
		ui.Dynamic(func() {
			p, ok := st.ActiveProfile()
			if !ok {
				return
			}
			hex := p.EffectiveEnvColorHex()
			if hex == "" {
				return
			}
			ui.Box().Style(
				s.Width(s.Fill), s.Height(4), s.MinHeight(4), s.NoShrink(true),
				s.Background(s.Hex(hex)),
			)
		})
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
				envBadge(p)
				ui.Show(func() bool { return p.ReadOnly }, func() { readOnlyBadge() })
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
	})
}

// statusBarRow renders the app's bottom status bar: connection state on the
// left, contextual workspace information and the app-lock shortcut on the
// right. It is mounted once at the root (full window width) and once inside
// every modal dialog layer, so the lock action stays fixed at the bottom of
// the window on every page.
func statusBarRow(st *state.AppState, extra ...s.Attr) {
	attrs := append([]s.Attr{statusBar, s.NoShrink(true)}, extra...)
	ui.Row().Style(attrs...).Children(func() {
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
		}).Style(hintStyle, s.SingleLine(true), s.MaxWidth(360))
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
			return trf("%d 索引", st.ConnStateOf(p.ID).Indices)
		}).Style(hintStyle)
		ui.Show(st.AppLockSet, func() {
			ui.Dynamic(func() {
				mins := st.Prefs.Get().EffectiveAutoLockMinutes()
				if mins <= 0 {
					ui.Text(tr("自动锁定已关闭")).Style(hintStyle)
					return
				}
				ui.Text(fmt.Sprintf(tr("自动锁定 %d 分钟"), mins)).Style(hintStyle)
			})
			ui.Button("").Label(tr("锁定")).Tooltip(tr("立即锁定应用并断开所有连接")).Style(
				s.Of(ghostBtn, s.Padding(2, 8), s.MinHeight(22), s.NoShrink(true)),
			).OnClick(func() {
				st.LockApp(ui.Current())
			}).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Icon(iconLock).Style(s.Width(12), s.Height(12))
					ui.Text(tr("锁定")).Style(s.FontSize(11))
				})
			})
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
