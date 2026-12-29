// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"runtime"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// Window chrome metrics. The guard border sits at the very top of the
// workspace (y = 0) and the merged chrome / tab row sits directly below the
// window's top edge.
const (
	guardBorderHeight      float32 = 4
	chromeRowHeight        float32 = 38
	windowMinChromeWidth   float32 = 1040
	macTrafficLightReserve float32 = 72
	winCaptionReserve      float32 = 138
)

// chromeGOOS is the platform the chrome layout follows. Tests override it to
// exercise the macOS and Windows/Linux layouts on any host.
var chromeGOOS = func() string { return runtime.GOOS }

// windowTitleBarHeight is the fallback title-bar height when the host reports
// no custom title-bar metrics (headless tests or full screen).
const windowTitleBarHeight float32 = 38

// chromeLayoutSlots are the reserved window-control slots of the merged top
// row. Leading is the traffic-light safe width on macOS (left); Trailing is
// the native caption-button safe width on Windows/Linux (right).
type chromeLayoutSlots struct {
	Platform string
	Height   float32
	Leading  float32
	Trailing float32
	Fallback bool
}

func chromeLayoutSlotsFor(platform string, bar ui.TitleBar) chromeLayoutSlots {
	h := bar.Height
	if h < chromeRowHeight {
		h = chromeRowHeight
	}
	slots := chromeLayoutSlots{Platform: platform, Height: h}
	if platform == "darwin" {
		leading := bar.Left
		if leading < 64 || leading > 110 {
			leading = macTrafficLightReserve
			slots.Fallback = true
		}
		trailing := bar.Right
		if trailing < 0 {
			trailing = 0
		}
		slots.Leading = leading
		slots.Trailing = trailing
		return slots
	}
	// Windows and Linux reserve the native caption buttons at the top right.
	trailing := bar.Right
	if trailing < 112 {
		trailing = winCaptionReserve
		slots.Fallback = true
	}
	if trailing > 220 {
		trailing = 220
	}
	slots.Leading = 0
	slots.Trailing = trailing
	return slots
}

// topChromeRow is the single merged window-control / sidebar-action / tab row
// at the top of the window (y = 0). It spans the full window width and leaves
// the window-control slots clear on every platform.
func topChromeRow(st *state.AppState, sidebarCollapsed *ui.Signal[bool]) {
	c := ui.Current()
	bar := c.TitleBar()
	shell := shellFor(st)
	ui.Row().DragWindow().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(0),
		s.Width(s.Fill), s.Height(chromeRowHeight), s.MinHeight(chromeRowHeight), s.NoShrink(true),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Dynamic(func() s.Attr {
			slots := chromeLayoutSlotsFor(chromeGOOS(), bar.Get())
			return s.Of(
				s.Height(slots.Height), s.MinHeight(slots.Height),
				s.Padding(0, slots.Trailing, 0, 0),
			)
		}),
	).Children(func() {
		if chromeGOOS() == "darwin" {
			ui.Box().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
				s.Padding(0, 0, 0, space2), s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					slots := chromeLayoutSlotsFor(chromeGOOS(), bar.Get())
					return s.Of(s.Width(slots.Leading), s.MinWidth(slots.Leading), s.Height(slots.Height))
				}),
			).Children(func() {
				macWindowControls()
			})
		}
		chromeSidebarActions(st, sidebarCollapsed, shell)
		ui.Box().Style(
			s.Width(1), s.Height(18), s.Background(s.Palette.Border), s.NoShrink(true),
		)
		ui.Box().Style(
			s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip),
		).Children(func() {
			chromeTabStrip(st)
		})
	})
}

// chromeSidebarActions are the compact sidebar actions hosted in the merged
// top row: new connection and the sidebar collapse / expand toggle.
func chromeSidebarActions(st *state.AppState, sidebarCollapsed *ui.Signal[bool], shell *shellState) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space0),
		s.Padding(0, space2, 0, space1), s.NoShrink(true),
	).Children(func() {
		ui.Button("").Label(tr("新建连接")).Tooltip(tr("新建连接")).Style(titleBarIconBtn).OnClick(func() {
			p := es.NewProfile()
			shell.editing.Set(&p)
		}).Children(func() {
			ui.Icon(iconPlus).Style(s.Width(iconMd), s.Height(iconMd))
		})
		ui.Button("").Label(tr("打开设置")).Tooltip(tr("设置与在线更新")).Style(titleBarIconBtn).OnClick(func() {
			st.SettingsOpen.Set(true)
		}).Children(func() {
			ui.Icon(iconSettings).Style(s.Width(iconMd), s.Height(iconMd))
		})
		ui.Show(func() bool { return !sidebarCollapsed.Get() }, func() {
			ui.Button("").Label(tr("收起侧边栏")).Tooltip(tr("收起侧边栏，让工作区使用全部宽度")).Style(titleBarIconBtn).
				OnClick(func() { sidebarCollapsed.Set(true) }).Children(func() {
				ui.Icon(iconSidebar).Style(s.Width(iconMd), s.Height(iconMd))
			})
		})
		ui.Show(sidebarCollapsed, func() {
			ui.Button("").Label(tr("展开侧边栏")).Tooltip(tr("展开侧边栏")).Style(titleBarIconBtn).
				OnClick(func() { sidebarCollapsed.Set(false) }).Children(func() {
				ui.Icon(iconSidebar).Style(s.Width(iconMd), s.Height(iconMd))
			})
		})
	})
}

// tabGroup is the workspace tabs opened for one cluster / connection. The
// top tab strip renders one group per cluster so switching tabs also switches
// the active cluster group and sidebar tree.
type tabGroup struct {
	ProfileID  string
	Profile    es.Profile
	HasProfile bool
	Tabs       []state.WorkspaceTab
}

// tabGroupsFor collects open tabs by cluster preserving first-open order.
func tabGroupsFor(st *state.AppState) []tabGroup {
	tabs := st.Tabs.Get()
	profiles := st.Profiles.Get()
	byID := make(map[string]es.Profile, len(profiles))
	for _, p := range profiles {
		byID[p.ID] = p
	}
	indexByProfile := make(map[string]int)
	groups := make([]tabGroup, 0)
	for _, t := range tabs {
		if i, ok := indexByProfile[t.ProfileID]; ok {
			groups[i].Tabs = append(groups[i].Tabs, t)
			continue
		}
		p, has := byID[t.ProfileID]
		indexByProfile[t.ProfileID] = len(groups)
		groups = append(groups, tabGroup{
			ProfileID:  t.ProfileID,
			Profile:    p,
			HasProfile: has,
			Tabs:       []state.WorkspaceTab{t},
		})
	}
	return groups
}

// chromeTabStrip renders the open workspace tabs inside the merged top row,
// grouped per cluster / connection. Clicking any tab selects it and switches
// the active profile to that tab's cluster group; the blank rest of the row
// stays part of the drag region.
func chromeTabStrip(st *state.AppState) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
		s.Padding(0, space1, 0, space1), s.Overflow(s.Clip),
	).Children(func() {
		ui.For(func() []tabGroup { return tabGroupsFor(st) },
			func(g tabGroup) string { return g.ProfileID },
			func(g tabGroup) {
				title := tr("未知连接")
				if g.HasProfile {
					title = profileTopTitle(st, g.Profile)
				} else if g.ProfileID == "" {
					title = tr("未分组")
				}
				groupStyle := s.Of(
					s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space0),
					s.Padding(space0, space0), s.Radius(radiusMd),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border.Alpha(0.85)),
					s.Background(s.Palette.Background),
					s.MinWidth(0), s.Shrink(1), s.NoShrink(false),
				)
				ui.Row().Style(
					groupStyle,
					s.When(func() bool { return st.ActiveProfileID.Get() == g.ProfileID },
						s.Of(
							s.BorderColor(s.Palette.Accent.Alpha(0.45)),
							s.Background(s.Palette.Accent.Alpha(0.06)),
						)),
				).Label(tr("标签组 ") + title).Children(func() {
					// Cluster group header: status / environment dot, name, env pill and tab count.
					ui.Row().Style(
						clickRow, s.Padding(space0, space1), s.Gap(space1),
						s.NoShrink(true), s.MaxWidth(190),
					).Label(tr("切换到标签组 ") + title).
						Tooltip(func() string {
							if g.HasProfile {
								return profileTooltipText(g.Profile)
							}
							return title
						}).OnClick(func() {
						if len(g.Tabs) == 0 {
							return
						}
						if tab, ok := st.TabByIDPeek(st.ActiveTabID.Peek()); ok && tab.ProfileID == g.ProfileID {
							return
						}
						st.SelectTab(ui.Current(), g.Tabs[0].ID)
					}).Children(func() {
						if g.HasProfile {
							p := g.Profile
							ui.Dynamic(func() {
								cs := st.ConnStateOf(p.ID)
								color := s.Palette.BorderStrong
								switch cs.Status {
								case state.StatusConnected:
									color = s.Palette.Success
									if hex := p.EffectiveEnvColorHex(); hex != "" {
										color = s.Hex(hex)
									}
								case state.StatusConnecting:
									color = s.Palette.Warning
								case state.StatusError:
									color = s.Palette.Danger
								}
								ui.Box().Style(
									s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(4),
									s.Background(color),
								)
							})
							envBadge(p)
						} else {
							ui.Box().Style(
								s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(4),
								s.Background(s.Palette.BorderStrong),
							)
						}
						ui.Text(title).Style(tiny, s.FontWeight(s.Medium), s.SingleLine(true), s.MaxWidth(110))
						ui.Text(itoa(len(g.Tabs))).Style(tiny, muted, s.NoWrap(true))
					})
					for _, t := range g.Tabs {
						tab := t
						ui.Row().Style(
							tabChip,
							s.MaxWidth(200), s.MinWidth(56), s.NoShrink(false), s.Shrink(1),
							s.When(func() bool { return st.ActiveTabID.Get() == tab.ID }, tabChipActive),
						).Label(tr("标签 ") + tabDisplayTitle(tab)).
							Tooltip(workspaceTabTooltip(st, tab)).
							ContextMenu(func(m *ui.Menu) {
								tabs := g.Tabs
								idx := -1
								for i, it := range tabs {
									if it.ID == tab.ID {
										idx = i
										break
									}
								}
								m.Item(tr("关闭当前")).OnClick(func() { st.CloseTab(tab.ID) })
								m.Item(tr("关闭左侧全部")).Disabled(idx <= 0).OnClick(func() {
									for i := 0; i < idx; i++ {
										st.CloseTab(tabs[i].ID)
									}
								})
								m.Item(tr("关闭右侧全部")).Disabled(idx < 0 || idx >= len(tabs)-1).OnClick(func() {
									for i := len(tabs) - 1; i > idx; i-- {
										st.CloseTab(tabs[i].ID)
									}
								})
							}).OnClick(func() { st.SelectTab(ui.Current(), tab.ID) }).Children(func() {
							ui.Text(tabDisplayTitle(tab)).Style(s.FontSize(fs(fontBody)), s.SingleLine(true), s.Grow(1), s.MinWidth(0), s.MaxWidth(160))
							ui.Button("×").Label(tr("关闭 ")+tabDisplayTitle(tab)).Tooltip(tr("关闭标签")).Style(
								s.Padding(0, space1), s.FontSize(fs(fontBody)), s.MinWidth(0), s.Radius(radiusSm),
								s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
								s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
							).OnClick(func() { st.CloseTab(tab.ID) })
						})
					}
				})
			})
		// Remaining blank segment of the tab strip: stays a window drag region.
		ui.Box().Style(s.Grow(1), s.MinWidth(12), s.Height(s.Fill))
	})
}

// tabKindLabel returns the short localized type label of a workspace tab.
func tabKindLabel(kind string) string {
	switch kind {
	case state.TabOverview:
		return tr("集群概览")
	case state.TabIndices:
		return tr("索引管理")
	case state.TabBrowser:
		return tr("文档浏览")
	case state.TabQuery:
		return tr("结构化查询")
	case state.TabConsole:
		return tr("任意请求")
	default:
		return kind
	}
}

// allTabsOverlay is the "全部标签" quick switcher opened from the status-bar
// search anchor: filter every open tab by connection, environment, kind or
// name and switch to it in one click.
func allTabsOverlay(st *state.AppState) {
	shell := shellFor(st)
	ui.Show(shell.allTabsOpen, func() {
		filtered := ui.NewMemoFunc(func() []state.WorkspaceTab {
			tabs := st.Tabs.Get()
			profiles := st.Profiles.Get()
			q := strings.ToLower(strings.TrimSpace(shell.allTabsQuery.Get()))
			if q == "" {
				return tabs
			}
			terms := strings.Fields(q)
			out := make([]state.WorkspaceTab, 0, len(tabs))
			for _, t := range tabs {
				var pName, pEnv, pAddr string
				for _, pr := range profiles {
					if pr.ID == t.ProfileID {
						pName, pEnv, pAddr = pr.Name, envLabel(pr.Env), pr.URLs
						break
					}
				}
				hay := strings.ToLower(strings.Join([]string{
					tabDisplayTitle(t), tabKindLabel(t.Kind), pName, pEnv, pAddr,
				}, "\n"))
				match := true
				for _, term := range terms {
					if !strings.Contains(hay, term) {
						match = false
						break
					}
				}
				if match {
					out = append(out, t)
				}
			}
			return out
		}, nil)
		ui.Overlay(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(statusBarHeight),
				s.Background(s.RGBA(0, 0, 0, 0.28)),
			).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					shell.allTabsOpen.Set(false)
				}
			})
			ui.Column().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(56), s.Align(s.Center),
			).Children(func() {
				ui.Column().Style(
					s.Width(480), s.MaxWidth(480), s.Padding(space3), s.Gap(space2), s.Radius(radiusLg),
					s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.24)}),
				).OnClick(func() {}).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1)).Children(func() {
						ui.Text(tr("全部标签")).Style(cardTitle)
						ui.Text(func() string {
							return fmt.Sprintf(tr("共 %d 个"), len(st.Tabs.Get()))
						}).Style(tiny, muted)
						ui.Spacer()
						ui.Button("×").Label(tr("关闭全部标签")).Tooltip(tr("关闭")).Style(sidebarIconBtn).OnClick(func() {
							shell.allTabsOpen.Set(false)
						})
					})
					ui.SearchField(shell.allTabsQuery).Placeholder(tr("过滤：连接名 / 环境 / 标签类型 / 名称…")).Label(tr("搜索全部标签")).AutoFocus().
						Style(s.Width(s.Fill), s.MinHeight(rowHeight))
					ui.Show(func() bool { return len(filtered.Get()) == 0 }, func() {
						ui.Text(tr("没有匹配的标签")).Style(hintStyle, s.Padding(space1, space0))
					})
					ui.Column().Style(s.MaxHeight(320), s.Gap(space0)).Children(func() {
						ui.For(filtered, func(t state.WorkspaceTab) string { return "alltab:" + t.ID }, func(t state.WorkspaceTab) {
							tab := t
							ui.Row().Style(clickRow, s.Padding(space1, space2), s.Gap(space2), s.Align(s.Center)).
								Label(tr("切换到标签 ") + tabDisplayTitle(tab)).OnClick(func() {
								st.SelectTab(ui.Current(), tab.ID)
								shell.allTabsOpen.Set(false)
							}).Children(func() {
								pill(tabKindLabel(tab.Kind), "")
								ui.Text(tabDisplayTitle(tab)).Style(small, s.FontWeight(s.Medium), s.Grow(1), s.SingleLine(true)).Tooltip(tabDisplayTitle(tab))
								ui.Dynamic(func() {
									p, ok := st.Profile(tab.ProfileID)
									if !ok {
										return
									}
									ui.Text(p.Name).Style(tiny, muted, s.SingleLine(true), s.MaxWidth(140)).Tooltip(p.DisplayURLs())
									envBadge(p)
								})
							})
						})
					})
				})
			})
		})
	})
}
