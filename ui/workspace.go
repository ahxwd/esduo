// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"strconv"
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
	setFontScale(prefs.EffectiveFontScale())
	c.SetZoom(float32(prefs.EffectiveZoom()))
	if w := mygo.CurrentWindow(); w != nil {
		w.SetOpacity(prefs.EffectiveWindowOpacity())
	}
	if mygo.App.IsReady() {
		mygo.Theme.SetSource(ThemeSourceFor(prefs.Theme))
	}
	applyWindowTheme(c, prefs.Theme, prefs.EffectiveFontFamily())
	applyBackgroundBackdropTheme(c, prefs, dirs...)
	applyAppIcon(prefs.EffectiveAppIcon(), dirs...)
}

// Root builds the whole window: a resizable split between the sidebar and the
// workspace, the custom title bar and the fixed bottom status bar. It
// restores the saved sidebar width/collapsed state and starts the optional
// auto-connect, update check and idle auto-lock timers.
func Root(st *state.AppState) {
	c := ui.Current()
	// Draw every context and overflow menu in the window with the active
	// theme so the sidebar right-click menu and the row ⋯ menu share one
	// style across all themes.
	c.SetMenuPresentation(ui.PopoverMenus)

	// Install the saved palette before building the view: built-in modes
	// follow the system appearance, the editor-inspired ones pin their own
	// theme on the window.
	prefs := st.Prefs.Peek()
	var dirs []string
	if st.Store != nil {
		dirs = append(dirs, st.Store.Dir)
	}
	applyDisplayPrefs(c, prefs, dirs...)

	width := prefs.SidebarWidth
	if width < 240 {
		width = 312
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
	// Low-frequency process CPU / memory monitor for the status bar.
	st.StartProcessMonitor(c)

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
		// Rebuild the whole view when the UI language or font scale changes so
		// every static label switches together and shared styles pick up the
		// new text scale.
		ui.DynamicOn(func() string {
			p := st.Prefs.Get()
			return p.EffectiveLanguage() + "|" + formatScaleKey(p.EffectiveFontScale()) + "|" + strconv.FormatBool(p.BackgroundImage)
		}, func(key string) {
			p := st.Prefs.Peek()
			lang := p.EffectiveLanguage()
			i18n.Set(lang)
			setFontScale(p.EffectiveFontScale())
			shell := shellFor(st)
			shell.init(st)
			ui.Shortcut(ui.Cmd, ui.KeyK, func() {
				shell.paletteQuery.Set("")
				shell.paletteIndex.Set(0)
				shell.paletteOpen.Set(true)
			})
			buildShell := func() {
				ui.Column().Style(fillCol, ui.Animate(lockScreenMotion), s.Enter(s.Opacity(0))).Selectable().
					OnPointerMove(func(float32, float32) { touchActivity() }).
					OnKey(func(ui.KeyEvent) bool { touchActivity(); return false }).Children(func() {
					// Merged top chrome row: window controls, sidebar actions and
					// workspace tabs share one 38px row so the content area keeps
					// the vertical space.
					topChromeRow(st, sidebarCollapsed)
					ui.Show(func() bool { return st.LoadErr.Get() != "" }, func() {
						ui.Box().Style(s.Width(s.Fill), s.Padding(space2, space4), s.Background(s.Palette.Danger.Alpha(0.12))).Children(func() {
							ui.Text(func() string { return tr("读取本地配置失败：") + st.LoadErr.Get() }).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Danger))
						})
					})
					ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Split(sidebarWidth, func() {
							Sidebar(st)
						}, func() {
							Workspace(st)
						}).Reset(312).
							Limits(ui.SplitLimits{FirstMin: 240, FirstMax: 480, SecondMin: 760}).
							Collapsed(sidebarCollapsed).Gap(0).
							Style(s.Width(s.Fill), s.Height(s.Fill))
					})
					// Fixed bottom status bar: spans the whole window (sidebar
					// included) and stays put across every page and tab.
					statusBarRow(st)
					// Overlays rendered above the workspace and dialogs.
					allTabsOverlay(st)
					notificationCenterOverlay(st)
					commandPaletteOverlay(st, sidebarCollapsed)
				})
			}
			configDir := ""
			if st.Store != nil {
				configDir = st.Store.Dir
			}
			if p.BackgroundImage && hasBackgroundImage(configDir) {
				if bmp := backgroundImageBitmap(configDir); bmp != nil {
					ui.ZStack().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
						ui.Image(bmp).Fit(ui.Cover).Style(
							s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
						)
						ui.Box().Style(
							s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
							s.Background(s.RGBA(0, 0, 0, 0.16)),
						)
						buildShell()
					})
					return
				}
			}
			buildShell()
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

// Workspace is the right-hand side: the environment guard line and the
// active tab content. The merged chrome / tab row sits above the split and
// the fixed status bar is pinned at the root, so every view owns its header.
func Workspace(st *state.AppState) {
	ui.Column().Style(mainBox).Children(func() {
		// Environment guard border: a thick colored strip at the top of the
		// workspace so production (red by default) is unmistakable at a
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
				s.Width(s.Fill), s.Height(guardBorderHeight), s.MinHeight(guardBorderHeight), s.NoShrink(true),
				s.Background(s.Hex(hex)),
			)
		})

		// Settings page or the active tab content. Settings replaces only the
		// workspace pane, so the sidebar and status bar anchors stay usable.
		ui.Box().Style(s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Show(st.SettingsOpen, func() {
				settingsDialog(st, st.SettingsOpen)
			}, func() {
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
	})
}

// currentThemeDark reports whether the window currently shows the dark
// palette, including when follow-system mode resolved to dark.
func currentThemeDark() bool {
	c := ui.Current()
	if c == nil {
		return false
	}
	if t := c.Theme(); t != nil {
		return t.Dark
	}
	return false
}

// toggleAppTheme flips the window between the explicit Light and Dark themes
// from the status-bar one-click toggle and persists the choice.
func toggleAppTheme(st *state.AppState) {
	c := ui.Current()
	if c == nil || st == nil {
		return
	}
	prefs := st.Prefs.Peek()
	if currentThemeDark() {
		prefs.Theme = themeLight
	} else {
		prefs.Theme = themeDark
	}
	st.UpdatePrefs(c, prefs)
	var dirs []string
	if st.Store != nil {
		dirs = append(dirs, st.Store.Dir)
	}
	applyDisplayPrefs(c, prefs, dirs...)
}

// statusBarRow renders the app's bottom status bar following KafkaDuo's
// implementation: connection status with environment / read-only badges on
// the left, compact contextual info, process RSS / CPU with one-click memory
// release, auto-lock state, and the fixed anchor group [全部标签] [通知中心]
// [设置] [锁定] pinned to the bottom-right corner. It is mounted once at the
// root (full window width) and once inside every modal dialog layer, so the
// anchors stay fixed and clickable on every page and while dialogs are open.
func statusBarRow(st *state.AppState, extra ...s.Attr) {
	attrs := append([]s.Attr{statusBar, s.NoShrink(true)}, extra...)
	shell := shellFor(st)
	ui.Row().Style(attrs...).Children(func() {
		// ---- Left: connection status dot + disambiguated name + badges ----
		ui.Dynamic(func() {
			p, ok := st.ActiveProfile()
			if !ok {
				ui.Text(tr("未选择连接")).Style(hintStyle, s.SingleLine(true), s.MaxWidth(260))
				return
			}
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1), s.MinWidth(0), s.NoShrink(false),
			).Children(func() {
				statusDotEnv(func() string { return st.ConnStateOf(p.ID).Status }, func() string {
					if st.ConnStateOf(p.ID).Status == state.StatusConnected {
						return p.EffectiveEnvColorHex()
					}
					return ""
				})
				ui.Text(profileTopTitle(st, p)).Style(hintStyle, s.SingleLine(true), s.MaxWidth(180)).
					Tooltip(profileTooltipText(p))
				envBadge(p)
				if p.ReadOnly {
					readOnlyBadge()
				}
				ui.Text(connStatusLabel(st.ConnStateOf(p.ID).Status)).
					Style(hintStyle, s.SingleLine(true), s.MaxWidth(120))
			})
		})
		ui.Show(func() bool {
			p, ok := st.ActiveProfile()
			return ok && st.Runtime(p.ID).OverviewLoading.Get()
		}, func() {
			ui.Row().Style(s.Gap(space2), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				ui.Spinner().Style(s.Width(12), s.Height(12))
				ui.Text(tr("正在刷新集群信息…")).Style(hintStyle)
			})
		})
		ui.Spacer()

		// ---- Wide-only secondary context ----
		ui.Dynamic(func() {
			width := ui.Current().Size().Get().Width
			if width < 1180 {
				return
			}
			if tab, ok := st.TabByID(st.ActiveTabID.Get()); ok {
				ui.Text(tr("当前标签：")+tabDisplayTitle(tab)).
					Style(hintStyle, s.SingleLine(true), s.MaxWidth(220))
			}
			if p, ok := st.ActiveProfile(); ok {
				ui.Text(trf("索引 %d", st.ConnStateOf(p.ID).Indices)).Style(hintStyle, s.NoWrap(true))
			}
		})
		ui.Show(func() bool { return st.Debug != nil && st.Debug.Enabled.Get() }, func() {
			pill(tr("调试日志"), "warning")
		})
		ui.Show(func() bool {
			return st.MemoryReleaseNote != nil && st.MemoryReleaseNote.Get() != ""
		}, func() {
			ui.Dynamic(func() {
				width := ui.Current().Size().Get().Width
				if width < 1260 {
					return
				}
				note := st.MemoryReleaseNote.Get()
				ui.Text(note).Style(tiny, muted, s.SingleLine(true), s.MaxWidth(180)).Tooltip(note)
			})
		})

		// ---- Auto-lock interval (visible only while app lock is set) ----
		ui.Show(st.AppLockSet, func() {
			ui.Dynamic(func() {
				mins := st.Prefs.Get().EffectiveAutoLockMinutes()
				if mins <= 0 {
					ui.Text(tr("自动锁定已关闭")).Style(hintStyle, s.NoWrap(true), s.NoShrink(true))
					return
				}
				ui.Text(fmt.Sprintf(tr("自动锁定 %d 分钟"), mins)).Style(hintStyle, s.NoWrap(true), s.NoShrink(true))
			})
		})

		// ---- Resource area: RSS / CPU text + compact release button ----
		ui.Dynamic(func() {
			if st.ProcessCPU == nil || st.ProcessMem == nil {
				return
			}
			cpu, mem := st.ProcessCPU.Get(), st.ProcessMem.Get()
			if mem <= 0 {
				return
			}
			width := ui.Current().Size().Get().Width
			label := fmt.Sprintf("RSS %s · CPU %.0f%%", compactRSS(mem), cpu)
			if width < 1180 {
				label = fmt.Sprintf("%s · %.0f%%", compactRSS(mem), cpu)
			}
			ui.Text(label).Label("status:resource").
				Style(tiny, muted, s.SingleLine(true), s.NoWrap(true), s.NoShrink(true)).
				Tooltip(fmt.Sprintf(tr("进程常驻内存 (RSS) %s · CPU %.1f%%（每 2 秒采样并节流刷新）"), formatBytes(mem), cpu))
		})
		ui.Button(func() string {
			if st.MemoryReleaseBusy != nil && st.MemoryReleaseBusy.Get() {
				return tr("释放中…")
			}
			return tr("释放")
		}).Label(tr("一键释放内存")).Tooltip(tr("调用 debug.FreeOSMemory 归还空闲内存")).
			Style(s.Of(ghostBtn, s.Padding(space0, space2), s.MinHeight(22), s.NoShrink(true))).
			Disabled(func() bool { return st.MemoryReleaseBusy != nil && st.MemoryReleaseBusy.Get() }).
			OnClick(func() { st.ReleaseMemory(ui.Current()) })

		// ---- Fixed rightmost anchor group: [☀/☾] [🔍] [🔔 N] [⚙] [🔒] ----
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space0), s.NoShrink(true)).Children(func() {
			ui.Button("").Label(tr("切换浅色或深色模式")).Tooltip(func() string {
				if currentThemeDark() {
					return tr("切换到浅色模式")
				}
				return tr("切换到深色模式")
			}).Style(statusAnchorBtn).OnClick(func() { toggleAppTheme(st) }).Children(func() {
				ui.Dynamic(func() {
					if currentThemeDark() {
						ui.Icon(iconSun).Style(s.Width(iconMd), s.Height(iconMd))
						return
					}
					ui.Icon(iconMoon).Style(s.Width(iconMd), s.Height(iconMd))
				})
			})
			ui.Button("").Label(tr("全部标签")).Tooltip(tr("按连接 / 环境 / 类型 / 名称搜索并切换到已打开的标签")).
				Style(statusAnchorBtn).OnClick(func() {
				shell.allTabsQuery.Set("")
				shell.allTabsOpen.Set(true)
			}).Children(func() {
				ui.Icon(iconSearch).Style(s.Width(iconMd), s.Height(iconMd))
			})
			ui.Button("").Label(tr("通知中心")).Tooltip(tr("通知中心（未读通知聚合）")).Style(statusAnchorBtn).OnClick(func() {
				if shell.notif.open.Peek() {
					shell.notif.open.Set(false)
					return
				}
				shell.notif.markAllRead()
				shell.notif.open.Set(true)
			}).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(space0)).Children(func() {
					ui.Icon(iconBell).Style(s.Width(iconMd), s.Height(iconMd))
					ui.Dynamic(func() {
						n := shell.notif.unread()
						if n <= 0 {
							return
						}
						label := itoa(n)
						if n > 99 {
							label = "99+"
						}
						ui.Text(label).Style(s.FontSize(fs(fontCaption)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoWrap(true))
					})
				})
			})
			ui.Button("").Label(tr("打开设置")).Tooltip(tr("设置与在线更新")).Style(statusAnchorBtn).OnClick(func() {
				st.SettingsOpen.Set(true)
			}).Children(func() {
				ui.Icon(iconSettings).Style(s.Width(iconMd), s.Height(iconMd))
			})
			ui.Show(st.AppLockSet, func() {
				ui.Button("").Label(tr("锁定")).Tooltip(tr("立即锁定应用并断开所有连接")).Style(statusAnchorBtn).OnClick(func() {
					st.LockApp(ui.Current())
				}).Children(func() {
					ui.Icon(iconLock).Style(s.Width(iconMd), s.Height(iconMd))
				})
			})
		})
	})
}

// compactRSS formats a resident-memory byte count for the narrow status bar
// (for example "88MB" or "1.2GB").
func compactRSS(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1fGB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0fKB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%dB", n)
	}
}

func emptyWorkspace(st *state.AppState) {
	ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(24)).Children(func() {
		ui.Column().Style(s.Gap(space3), s.Align(s.Center), s.MaxWidth(620)).Children(func() {
			ui.Text("EsDuo").Style(s.FontSize(fs(fontHero)), s.FontWeight(s.Bold))
			ui.Text(tr("原生 GPU 渲染的 Elasticsearch 桌面客户端 · 兼容 Elasticsearch 5/6/7/8 与 OpenSearch")).Style(hintStyle)
			ui.Show(func() bool { return st.ActiveProfileID.Get() == "" }, func() {
				ui.Column().Style(
					s.Gap(space1), s.Padding(space3, space4), s.Radius(radiusLg),
					s.Background(s.Palette.Surface),
				).Children(func() {
					ui.Text(tr("① 点击顶部“新建连接”创建连接：填写节点地址（如 http://localhost:9200）与认证方式")).Style(small, muted)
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
