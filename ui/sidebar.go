// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"maps"
	"math"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// sidebarEntry is one row of the flattened sidebar list: either a folder
// header (Folder non-empty) or a connection profile.
type sidebarEntry struct {
	Key          string
	Folder       string
	Profile      *es.Profile
	InFolder     bool
	ParentFolder string
}

// folderEdit is the dialog payload for creating (Original empty) or renaming
// an existing sidebar folder.
type folderEdit struct {
	Original string
}

// Sidebar renders the left navigation: a searchable connection list that
// expands into cluster shortcuts, index search and the index list, plus
// user-created folders, the connection editor, delete confirmations and
// folder dialogs. The sidebar collapse/expand toggle and new-connection action
// live in the merged top chrome row; settings live in the status bar anchors.
func Sidebar(st *state.AppState) {
	editing := shellFor(st).editing
	confirmDeleteProfile := ui.NewSignal("")
	indexFilter := ui.NewSignal("")
	connFilter := ui.NewSignal("")
	folderEditor := ui.NewSignal[*folderEdit](nil)
	folderCreating := ui.NewSignal(false)
	folderName := ui.NewSignal("")
	folderErr := ui.NewSignal("")
	confirmDeleteFolder := ui.NewSignal("")
	indexSearchOpen := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	collapsedFolders := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	collapsedSections := ui.NewSignalFunc(map[string]bool{}, maps.Equal)
	dragOverFolder := ui.NewSignal("")
	blankMenu := ui.NewSignal(false)
	blankMenuPos := ui.NewSignal(ui.Point{})
	var treeScrollEl ui.Element
	profileAnchors := newAnchorRegistry()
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
	// Follow connection state: a connection that starts connecting or succeeds
	// expands its tree (so shortcuts and indices are always visible once
	// connected), while disconnecting collapses it and hides the children.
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

	// filteredProfiles narrows the connection list by name, address or auth
	// mode so large connection lists stay navigable.
	filteredProfiles := ui.NewMemoFunc(func() []es.Profile {
		all := st.Profiles.Get()
		q := strings.ToLower(strings.TrimSpace(connFilter.Get()))
		if q == "" {
			return all
		}
		out := make([]es.Profile, 0, len(all))
		for _, p := range all {
			hay := strings.ToLower(strings.Join([]string{p.Name, p.URLs, p.AuthLabel()}, "\n"))
			if strings.Contains(hay, q) {
				out = append(out, p)
			}
		}
		return out
	}, nil)
	// sidebarEntries flattens folders and connections into one list: each
	// user-created folder header is followed by its connections, then the
	// unfiled connections at the top level. Search filters connections and
	// hides folders with no matches.
	sidebarEntries := ui.NewMemoFunc(func() []sidebarEntry {
		filtered := filteredProfiles.Get()
		_ = st.Profiles.Get()
		_ = collapsedFolders.Get()
		q := strings.ToLower(strings.TrimSpace(connFilter.Get()))
		byFolder := map[string][]es.Profile{}
		var unfiled []es.Profile
		for _, p := range filtered {
			if f := strings.TrimSpace(p.Folder); f != "" {
				byFolder[f] = append(byFolder[f], p)
			} else {
				unfiled = append(unfiled, p)
			}
		}
		seen := map[string]bool{}
		var folders []string
		for _, f := range st.Prefs.Get().ConnectionFolders {
			f = strings.TrimSpace(f)
			if f != "" && !seen[f] {
				seen[f] = true
				folders = append(folders, f)
			}
		}
		for _, p := range st.Profiles.Get() {
			f := strings.TrimSpace(p.Folder)
			if f != "" && !seen[f] {
				seen[f] = true
				folders = append(folders, f)
			}
		}
		out := make([]sidebarEntry, 0, len(filtered)+len(folders))
		for _, f := range folders {
			items := byFolder[f]
			if q != "" && len(items) == 0 {
				continue
			}
			out = append(out, sidebarEntry{Key: "folder:" + f, Folder: f})
			// While searching, matched connections are always shown even if
			// the folder is collapsed: the search auto-expands every folder
			// that holds a match instead of silently hiding it.
			if q == "" && collapsedFolders.Get()[f] {
				continue
			}
			for i := range items {
				p := items[i]
				out = append(out, sidebarEntry{Key: "profile:" + p.ID, Profile: &p, InFolder: true, ParentFolder: f})
			}
		}
		for i := range unfiled {
			p := unfiled[i]
			out = append(out, sidebarEntry{Key: "profile:" + p.ID, Profile: &p})
		}
		return out
	}, nil)
	anyExpanded := func() bool {
		exp := expanded.Get()
		for _, p := range st.Profiles.Get() {
			if exp[p.ID] {
				return true
			}
		}
		return false
	}
	onlineCount := func() int {
		n := 0
		for _, cs := range st.ConnStates.Get() {
			if cs.Status == state.StatusConnected || cs.Status == state.StatusConnecting {
				n++
			}
		}
		return n
	}
	toggleAllExpanded := func() {
		next := map[string]bool{}
		if !anyExpanded() {
			for _, p := range st.Profiles.Peek() {
				next[p.ID] = true
			}
		}
		expanded.Set(next)
	}

	submitInlineFolder := func() {
		if err := st.CreateFolder(ui.Current(), strings.TrimSpace(folderName.Peek())); err != nil {
			folderErr.Set(err.Error())
			return
		}
		folderName.Set("")
		folderErr.Set("")
		folderCreating.Set(false)
	}

	sidebarShortcutMenu := func(m *ui.Menu) {
		activeTab, hasTab := st.TabByID(st.ActiveTabID.Peek())
		hasTargetTab := hasTab && activeTab.ProfileID != ""
		p, hasProfile := st.ActiveProfile()
		connected := hasProfile && st.ConnStateOf(p.ID).Status == state.StatusConnected
		hasProfiles := len(st.Profiles.Peek()) > 0
		m.Item(tr("回到顶部")).OnClick(func() { treeScrollEl.ScrollTo(0, 0) })
		m.Item(tr("回到底部")).OnClick(func() { treeScrollEl.ScrollTo(0, math.MaxFloat32) })
		m.Item(tr("定位当前标签")).Disabled(!hasTargetTab).OnClick(func() {
			expanded.Update(func(cur map[string]bool) map[string]bool {
				cp := maps.Clone(cur)
				if cp == nil {
					cp = map[string]bool{}
				}
				cp[activeTab.ProfileID] = true
				return cp
			})
			if el, ok := profileAnchors.element(activeTab.ProfileID); ok {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			}
		})
		m.Separator()
		m.Submenu(tr("当前连接"), func(sm *ui.Menu) {
			sm.Item(tr("集群概览")).OnClick(func() {
				c := ui.Current()
				st.ActivateProfile(c, p.ID)
				st.OpenOverviewTab(c)
			})
			sm.Item(tr("索引管理")).OnClick(func() {
				c := ui.Current()
				st.ActivateProfile(c, p.ID)
				st.OpenIndicesTab(c)
			})
			sm.Item(tr("结构化查询")).OnClick(func() {
				c := ui.Current()
				st.ActivateProfile(c, p.ID)
				st.OpenQueryTab(c)
			})
			sm.Item(tr("任意请求")).OnClick(func() {
				c := ui.Current()
				st.ActivateProfile(c, p.ID)
				st.OpenConsoleTab(c)
			})
		}).Disabled(!connected)
		m.Separator()
		m.Item(tr("全部展开")).Disabled(!hasProfiles).OnClick(func() {
			next := map[string]bool{}
			for _, pr := range st.Profiles.Peek() {
				next[pr.ID] = true
			}
			expanded.Set(next)
		})
		m.Item(tr("全部收起")).Disabled(!hasProfiles).OnClick(func() { expanded.Set(map[string]bool{}) })
		m.Separator()
		m.Item(tr("新建连接")).OnClick(func() {
			pr := es.NewProfile()
			editing.Set(&pr)
		})
		m.Item(tr("新建文件夹")).OnClick(func() {
			folderName.Set("")
			folderErr.Set("")
			folderCreating.Set(true)
		})
	}

	ui.Column().Style(sidebarBox).Children(func() {
		// ---- Header: connection search + sidebar actions ----
		ui.Column().Style(s.Padding(space2, space2, space1, space2), s.Gap(space1)).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1)).Children(func() {
				ui.SearchField(connFilter).Placeholder(tr("搜索连接名称 / 地址 / 认证方式")).Label(tr("搜索连接")).
					Style(s.Grow(1), s.MinWidth(0), s.FontSize(fs(fontBody)), s.Padding(4, 26, 4, 28), s.MinHeight(rowHeight))
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1)).Children(func() {
				ui.Text(func() string {
					total := len(st.Profiles.Get())
					matched := len(filteredProfiles.Get())
					if matched != total {
						return fmt.Sprintf(tr("匹配 %d / %d 个连接"), matched, total)
					}
					return fmt.Sprintf(tr("%d 个连接 · %d 个在线"), total, onlineCount())
				}).Style(tiny, muted, s.Grow(1), s.SingleLine(true))
				ui.Show(func() bool { return st.Debug != nil && st.Debug.Enabled.Get() }, func() {
					pill(tr("调试中"), "warning")
				})
				ui.Show(func() bool { return len(st.Profiles.Get()) > 1 }, func() {
					ui.Button("").Label(tr("全部展开或收起连接")).Tooltip(tr("展开或收起全部连接的集群与索引")).
						Style(s.Of(sidebarIconBtn, s.Width(treeRowHeight), s.Height(treeRowHeight), s.MinWidth(treeRowHeight), s.MinHeight(treeRowHeight))).
						OnClick(toggleAllExpanded).Children(func() {
						ui.Show(anyExpanded, func() {
							ui.Icon(iconChevronDown).Style(s.Width(iconSm), s.Height(iconSm))
						}, func() {
							ui.Icon(iconChevronRight).Style(s.Width(iconSm), s.Height(iconSm))
						})
					})
				})
			})
		})

		// ---- Connections as a tree ----
		// The tree scrolls over a blank-area backdrop: right-clicking the
		// empty space opens a small create menu at the pointer, and dropping a
		// connection there moves it out of any folder back to the top level.
		ui.ZStack().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
				s.Background(s.Transparent),
			).OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress && ev.Button == 1 {
					blankMenuPos.Set(ev.Window)
					blankMenu.Set(true)
				}
			}).OnDrop[string](func(id string, at ui.Point) {
				dragOverFolder.Set("")
				st.MoveProfileToFolder(ui.Current(), id, "")
			})
			treeScroll := ui.ScrollView().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				// Keep rows clear of the right-edge scrollbar shortcut strip.
				s.Padding(0, space4, space2, space2), s.Gap(space1),
			).OnDrop[string](func(id string, at ui.Point) {
				dragOverFolder.Set("")
				st.MoveProfileToFolder(ui.Current(), id, "")
			})
			treeScrollEl = treeScroll
			treeScroll.ScrollbarStyle(sidebarScrollbarStyle()).KeepScrollbars(true).
				// Left-button drags belong to the wide scrollbar; the transparent
				// context-menu strip above only participates in right-click hit
				// testing.
				HitTest(func(x, y float32, r ui.Rect) bool {
					return x >= r.W-sidebarScrollbarTrackWidth
				}).OnHover(func(bool) {})
			treeScroll.Children(func() {
				// The entries column takes the pointer over its own rows so
				// clicks on non-interactive labels do not fall through to the
				// blank-area backdrop; dropping on the top-level list moves a
				// connection out of its folder.
				ui.Column().Style(s.Width(s.Fill)).OnHover(func(bool) {}).
					OnDrop[string](func(id string, at ui.Point) {
					dragOverFolder.Set("")
					st.MoveProfileToFolder(ui.Current(), id, "")
				}).Children(func() {
					ui.Show(func() bool { return len(st.Profiles.Get()) == 0 }, func() {
						ui.Box().Style(s.Padding(space2, space2)).Children(func() {
							ui.Text(tr("还没有连接。点击顶部“新建连接”按钮，填写 Elasticsearch 节点地址；连接配置只保存在本机。")).Style(hintStyle, s.LineHeight(1.5))
						})
					})
					ui.Show(func() bool {
						return len(st.Profiles.Get()) > 0 && len(filteredProfiles.Get()) == 0
					}, func() {
						ui.Box().Style(s.Padding(space2, space2)).Children(func() {
							ui.Text(tr("没有匹配的连接，试试其它关键词或清空搜索框。")).Style(hintStyle, s.LineHeight(1.5))
						})
					})
					ui.For(sidebarEntries, func(e sidebarEntry) string { return e.Key }, func(e sidebarEntry) {
						if e.Folder != "" {
							folderRow(st, e.Folder, collapsedFolders, folderEditor, confirmDeleteFolder, dragOverFolder, func() bool {
								return strings.TrimSpace(connFilter.Get()) != ""
							})
							return
						}
						if e.Profile == nil {
							return
						}
						connectionTree(st, *e.Profile, expanded, collapsedSections, indexFilter, indexSearchOpen,
							func(p es.Profile) {
								cp := p.Clone()
								editing.Set(&cp)
							}, func(id string) { confirmDeleteProfile.Set(id) }, e.InFolder, e.ParentFolder, dragOverFolder, profileAnchors)
					})
				})
			})

			// Right-edge shortcut strip: opens the sidebar quick menu on
			// right-click without intercepting left-button scrollbar drags.
			ui.Box().Style(
				s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0),
				s.Width(sidebarScrollbarTrackWidth), s.Background(s.Transparent),
			).Label(tr("侧边栏快捷菜单")).Tooltip(tr("右键打开侧边栏快捷菜单")).
				ContextMenu(sidebarShortcutMenu)
		})

		// Blank-area create menu drawn above the sidebar at the right-click
		// point.
		ui.Show(blankMenu, func() {
			ui.Overlay(func() {
				ui.Box().Style(
					s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
					s.Background(s.Transparent),
				).OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress {
						blankMenu.Set(false)
					}
				}).OnClick(func() { blankMenu.Set(false) })
				ui.Dynamic(func() {
					pos := blankMenuPos.Get()
					size := ui.Current().Size().Get()
					x, y := pos.X, pos.Y
					if maxX := size.Width - 200; x > maxX {
						x = maxX
					}
					if maxY := size.Height - 110; y > maxY {
						y = maxY
					}
					if x < 8 {
						x = 8
					}
					if y < 8 {
						y = 8
					}
					ui.Column().Style(
						s.Position(s.Absolute), s.Left(x), s.Top(y), s.MinWidth(160),
						s.Padding(4), s.Gap(0), s.Radius(radiusLg), s.Overflow(s.Scroll),
						s.Background(s.Palette.Background),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.16)}),
					).Children(func() {
						blankMenuItem(tr("新建连接"), func() {
							blankMenu.Set(false)
							p := es.NewProfile()
							editing.Set(&p)
						})
						blankMenuItem(tr("新建文件夹"), func() {
							blankMenu.Set(false)
							folderName.Set("")
							folderErr.Set("")
							folderCreating.Set(true)
						})
					})
				})
			})
		})

		// ---- Bottom: inline folder creator ----
		ui.Box().Style(
			s.Width(s.Fill), s.Padding(space2, space2), s.NoShrink(true),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Show(func() bool { return !folderCreating.Get() }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(space1)).Children(func() {
					ui.Row().Style(clickRow, s.Grow(1), s.Padding(space0, space2)).Label(tr("新建文件夹")).OnClick(func() {
						folderName.Set("")
						folderErr.Set("")
						folderCreating.Set(true)
					}).Children(func() {
						ui.Icon(iconPlus).Style(s.Width(iconSm), s.Height(iconSm), s.TextColor(s.Palette.TextMuted))
						ui.Text(tr("新建文件夹")).Style(small, muted)
					})
					ui.Button("⋯").Label(tr("打开侧边栏快捷菜单")).Tooltip(tr("侧边栏快捷操作：回到顶部 / 底部、全部展开 / 收起、新建连接 / 文件夹")).
						Style(sidebarIconBtn).PopoverMenuButton(sidebarShortcutMenu)
				})
			})
			ui.Show(folderCreating, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(space1)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(space1)).Children(func() {
						ui.TextInput(folderName).Placeholder(tr("文件夹名称")).OnSubmit(submitInlineFolder).Label(tr("文件夹名称")).
							Style(s.Grow(1), s.MinWidth(0), s.MinHeight(rowHeight))
						ui.Button(tr("保存")).Style(smallBtn).OnClick(submitInlineFolder)
						ui.Button(tr("取消")).Style(ghostBtn).OnClick(func() {
							folderCreating.Set(false)
							folderErr.Set("")
						})
					})
					errorBanner(func() string { return folderErr.Get() })
				})
			})
		})
	})

	// ---- Dialogs ----
	connEditor(st, editing)
	confirmDeleteProfileDialog(st, confirmDeleteProfile)
	folderEditorDialog(st, folderEditor)
	confirmDeleteFolderDialog(st, confirmDeleteFolder)
}

// connectionTree renders one saved profile as a compact single-line row:
// chevron, status dot, name and a trailing ⋯ menu. Double-clicking a
// disconnected connection connects it, right-clicking opens the lifecycle
// actions, and dragging moves the connection into a folder. Expanding shows
// collapsible 集群 / 索引 / 查询与请求 sections with this profile's isolated
// runtime data.
func connectionTree(st *state.AppState, p es.Profile, expanded *ui.Signal[map[string]bool],
	collapsedSections *ui.Signal[map[string]bool], indexFilter *ui.Signal[string],
	indexSearchOpen *ui.Signal[map[string]bool],
	edit func(es.Profile), askDelete func(string), inFolder bool, folder string,
	dragOverFolder *ui.Signal[string], profileAnchors *anchorRegistry) {
	isExpanded := func() bool { return expanded.Get()[p.ID] }
	rt := st.Runtime(p.ID)
	sectionKey := func(kind string) string { return p.ID + ":" + kind }
	// An active index search keeps the index section expanded so matching
	// rows are visible even if the section was collapsed.
	sectionCollapsed := func(kind string) bool {
		if kind == "indices" && strings.TrimSpace(indexFilter.Get()) != "" {
			return false
		}
		return collapsedSections.Get()[sectionKey(kind)]
	}
	toggleSection := func(kind string) {
		key := sectionKey(kind)
		collapsedSections.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[key] = !cp[key]
			return cp
		})
	}
	treeChevronBtn := s.Of(sidebarIconBtn, s.Width(20), s.Height(20), s.MinWidth(20), s.MinHeight(20))
	sectionChevron := func(kind, label, tooltip string) {
		ui.Button("").Label(label).Tooltip(tooltip).Style(treeChevronBtn).OnClick(func() { toggleSection(kind) }).Children(func() {
			ui.Show(func() bool { return sectionCollapsed(kind) }, func() {
				ui.Icon(iconChevronRight).Style(s.Width(12), s.Height(12))
			}, func() {
				ui.Icon(iconChevronDown).Style(s.Width(12), s.Height(12))
			})
		})
	}
	active := func() bool { return st.ActiveProfileID.Get() == p.ID }
	// keepTree stays true while a live connection is reconnecting so the
	// expanded tree does not collapse while the reconnect is in flight.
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
	// multiClick suppresses the expand/collapse toggle of the second click in
	// a double click: the first click still toggles, the second one connects
	// a disconnected profile instead of toggling the tree back.
	multiClick := false
	rowClick := func() {
		if multiClick {
			multiClick = false
			return
		}
		toggleExpanded()
	}
	filteredIndices := ui.NewMemoFunc(func() []es.IndexSummary {
		ov := rt.Overview.Get()
		if ov == nil {
			return nil
		}
		q := strings.TrimSpace(indexFilter.Get())
		if q == "" {
			return ov.Indices
		}
		out := make([]es.IndexSummary, 0, len(ov.Indices))
		for _, idx := range ov.Indices {
			if indexMatchesQuery(idx, q) {
				out = append(out, idx)
			}
		}
		return out
	}, nil)
	indexAnchors := newAnchorRegistry()
	indexRowKey := func(idx es.IndexSummary) string { return p.ID + ":" + idx.Name }
	indexLetters := ui.NewMemoFunc(func() []string {
		names := make([]string, 0, len(filteredIndices.Get()))
		for _, idx := range filteredIndices.Get() {
			names = append(names, idx.Name)
		}
		return anchorLetters(names)
	}, nil)
	folderItems := func(m *ui.Menu) {
		folders := st.FolderList()
		targets := make([]string, 0, len(folders))
		for _, f := range folders {
			if f != p.Folder {
				targets = append(targets, f)
			}
		}
		if len(targets) == 0 && p.Folder == "" {
			return
		}
		m.Separator()
		m.Submenu(tr("移动到文件夹"), func(sm *ui.Menu) {
			if p.Folder != "" {
				sm.Item(tr("移出文件夹")).OnClick(func() { st.MoveProfileToFolder(ui.Current(), p.ID, "") })
				if len(targets) > 0 {
					sm.Separator()
				}
			}
			for _, f := range targets {
				folder := f
				sm.Item(folder).OnClick(func() { st.MoveProfileToFolder(ui.Current(), p.ID, folder) })
			}
		})
	}
	moreMenu := func(m *ui.Menu) {
		// Connection lifecycle lives here (and in the right-click menu) so the
		// row itself only carries the expander, status dot and name.
		cs := st.ConnStates.Peek()[p.ID]
		status := cs.Status
		if status == "" {
			status = state.StatusIdle
		}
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
		folderItems(m)
		m.Separator()
		m.Item(tr("删除连接")).Danger().Disabled(busy).OnClick(func() { askDelete(p.ID) })
	}
	// contextMenu is the right-click menu of a connection row: expand/collapse
	// plus connect, reconnect and disconnect according to its live state.
	contextMenu := func(m *ui.Menu) {
		cs := st.ConnStates.Peek()[p.ID]
		status := cs.Status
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
		m.Item(tr("复制连接名称")).OnClick(func() {
			ui.Current().WriteClipboard(p.Name)
			ui.Current().Toast(tr("已复制连接名称"))
		})
		m.Item(tr("复制连接地址")).OnClick(func() {
			ui.Current().WriteClipboard(p.DisplayURLs())
			ui.Current().Toast(tr("已复制连接地址"))
		})
		folderItems(m)
		m.Separator()
		m.Item(tr("删除连接")).Danger().Disabled(busy).OnClick(func() { askDelete(p.ID) })
	}
	treeStyle := s.Of(s.Gap(space0))
	if inFolder {
		treeStyle = s.Of(treeStyle, s.Padding(0, 0, 0, 10))
	}
	tree := ui.Column().Style(treeStyle)
	if folder != "" {
		// A connection row inside a folder accepts drops for that folder, so
		// dragging onto any part of a folder's tree files the connection there.
		tree = tree.OnDragOver[string](func(id string, over bool) {
			if over {
				dragOverFolder.Set(folder)
			} else if dragOverFolder.Peek() == folder {
				dragOverFolder.Set("")
			}
		}).OnDrop[string](func(id string, at ui.Point) {
			dragOverFolder.Set("")
			st.MoveProfileToFolder(ui.Current(), id, folder)
		})
	}
	tree.Children(func() {
		// Header: one compact line with expander, status dot, name and the
		// ⋯ menu. Connect, reconnect and disconnect live in the right-click
		// menu and the ⋯ menu; double-clicking a disconnected connection
		// connects it. Address and auth stay in the tooltip so each connection
		// takes minimal vertical space.
		headerRow := ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space0), s.Padding(2, 4), s.Radius(radiusMd),
			s.BorderWidth(1), s.BorderColor(s.Transparent),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.When(active, rowSelected),
		).ContextMenu(contextMenu).Children(func() {
			ui.Row().Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1), s.Grow(1), s.MinWidth(0), s.MinHeight(treeRowHeight),
				s.Padding(0, 2), s.Radius(radiusSm), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfacePressed)),
			).Label(tr("展开或收起 ") + p.Name).Tooltip(fmt.Sprintf(tr("%s\n%s · %s\n左键展开或收起，双击连接（断开时），右键或 ⋯ 菜单连接 / 断开 / 重连，拖到文件夹可移动"), p.Name, p.DisplayURLs(), p.AuthLabel())).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerPress && ev.Button == 0 && ev.Clicks >= 2 {
						multiClick = true
						switch st.ConnStateOf(p.ID).Status {
						case state.StatusIdle, state.StatusError:
							st.ConnectProfile(ui.Current(), p.ID)
						}
					}
				}).OnClick(rowClick).Drag(p.ID).Children(func() {
				ui.Box().Style(
					s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(s.Palette.TextMuted),
				).Children(func() {
					ui.Show(isExpanded, func() {
						ui.Icon(iconChevronDown).Style(s.Width(13), s.Height(13))
					}, func() {
						ui.Icon(iconChevronRight).Style(s.Width(13), s.Height(13))
					})
				})
				statusDotEnv(func() string { return st.ConnStateOf(p.ID).Status }, func() string {
					if st.ConnStateOf(p.ID).Status == state.StatusConnected {
						return p.EffectiveEnvColorHex()
					}
					return ""
				})
				ui.Text(p.Name).Style(s.FontSize(fs(fontSection)), s.FontWeight(s.Semibold), s.Grow(1), s.SingleLine(true))
				envBadge(p)
				if p.ReadOnly {
					readOnlyBadge()
				} else {
					writableBadge()
				}
			})
			ui.Show(func() bool { return st.ConnStateOf(p.ID).Status == state.StatusConnecting }, func() {
				ui.Spinner().Style(s.Width(12), s.Height(12))
			})
			ui.Button("⋯").Label(tr("更多操作 ") + p.Name).Tooltip(tr("连接 / 断开 / 重连 / 编辑 / 复制 / 删除（需先断开连接）")).Style(sidebarIconBtn).PopoverMenuButton(moreMenu)
		})
		if profileAnchors != nil {
			entry := profileAnchors.register(p.ID, headerRow)
			ui.OnCleanup(func() { profileAnchors.unregister(p.ID, entry) })
		}

		// Expanded tree children: collapsible 集群 / 索引 / 查询与请求 groups
		// read this profile's isolated runtime data.
		ui.Show(isExpanded, func() {
			ui.Column().Style(
				s.Padding(1, 0, 2, 12), s.Gap(space0),
				s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Show(keepTree, func() {
					activate := func() { st.ActivateProfile(ui.Current(), p.ID) }

					// Cluster overview group.
					ui.Row().Style(clickRow, s.Padding(0, 6), s.MinHeight(treeRowHeight), s.Cursor(s.CursorDefault)).Children(func() {
						sectionChevron("cluster", tr("收起或展开集群"), tr("收起或展开集群概览"))
						ui.Text(tr("集群")).Style(sectionTitle)
						ui.Spacer()
					})
					ui.Show(func() bool { return !sectionCollapsed("cluster") }, func() {
						ui.Row().Style(clickRow, s.Padding(0, 6, 0, 28), s.MinHeight(treeRowHeight)).OnClick(func() {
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
					})

					// Index management + index list group.
					ui.Row().Style(clickRow, s.Padding(0, 6), s.MinHeight(treeRowHeight), s.Cursor(s.CursorDefault)).Children(func() {
						sectionChevron("indices", tr("收起或展开索引"), tr("收起或展开索引列表"))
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
						iconStyle := s.Of(sidebarIconBtn, s.Width(treeRowHeight), s.Height(treeRowHeight), s.MinWidth(treeRowHeight), s.MinHeight(treeRowHeight))
						ui.Button("").Label(tr("开关索引搜索")).Tooltip(tr("搜索索引")).Style(iconStyle).
							OnClick(func() {
								indexSearchOpen.Update(func(m map[string]bool) map[string]bool {
									cp := maps.Clone(m)
									if cp == nil {
										cp = map[string]bool{}
									}
									cp[p.ID] = !cp[p.ID]
									if !cp[p.ID] {
										indexFilter.Set("")
									}
									return cp
								})
							}).Children(func() {
							ui.Icon(iconSearch).Style(s.Width(iconSm), s.Height(iconSm))
						})
						ui.Button("↻").Label(tr("刷新索引与集群概览")).Tooltip(tr("刷新索引与集群概览")).Style(iconStyle).
							Disabled(func() bool { return rt.OverviewLoading.Get() }).
							OnClick(func() { st.RefreshOverview(ui.Current(), p.ID) })
					})
					ui.Show(func() bool { return !sectionCollapsed("indices") }, func() {
						ui.Row().Style(clickRow, s.Padding(0, 6, 0, 28), s.MinHeight(treeRowHeight)).OnClick(func() {
							activate()
							st.OpenIndicesTab(ui.Current())
						}).Children(func() {
							ui.Text(tr("索引管理")).Style(small)
							ui.Spacer()
							ui.Text(func() string {
								return trf("%d 索引", st.ConnStateOf(p.ID).Indices)
							}).Style(tiny, muted)
						})
						ui.Show(func() bool {
							return indexSearchOpen.Get()[p.ID] || strings.TrimSpace(indexFilter.Get()) != ""
						}, func() {
							ui.Box().Style(s.Padding(0, 2, 2, 2)).Children(func() {
								ui.SearchField(indexFilter).Placeholder(tr("搜索索引名称…")).Label(tr("搜索索引")).
									Style(s.Width(s.Fill), s.FontSize(fs(fontCaption)), s.Padding(2, 24, 2, 26), s.MinHeight(treeRowHeight))
							})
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
						ui.Show(func() bool {
							return len(indexLetters.Get()) > 0 && strings.TrimSpace(indexFilter.Get()) == ""
						}, func() {
							letterStrip(indexLetters, func(letter string) (ui.Element, bool) {
								for _, idx := range filteredIndices.Peek() {
									if anchorLetter(idx.Name) == letter {
										return indexAnchors.element(indexRowKey(idx))
									}
								}
								return ui.Element{}, false
							})
						})
						ui.For(filteredIndices, indexRowKey, func(idx es.IndexSummary) {
							row := ui.Row().Style(clickRow, s.Padding(0, 6), s.MinHeight(treeRowHeight)).OnClick(func() {
								activate()
								st.OpenBrowserTab(ui.Current(), idx.Name)
							}).Children(func() {
								toneDot(indexHealthTone(idx.Health))
								ui.Text(idx.Name).Style(s.Grow(1), small, s.SingleLine(true)).Tooltip(fmt.Sprintf("%s · %s 文档 · %s", idx.Name, formatExact(idx.DocsCount), formatBytes(idx.StoreSizeBytes)))
								ui.Show(func() bool { return idx.IsClosed() }, func() { pill(tr("关闭"), "warning") })
								ui.Text(formatExact(idx.DocsCount)).Style(tiny, muted, s.NoWrap(true))
							})
							key := indexRowKey(idx)
							entry := indexAnchors.register(key, row)
							ui.OnCleanup(func() { indexAnchors.unregister(key, entry) })
						})
					})

					// Query & request shortcuts group.
					ui.Row().Style(clickRow, s.Padding(0, 6), s.MinHeight(treeRowHeight), s.Cursor(s.CursorDefault)).Children(func() {
						sectionChevron("query", tr("收起或展开查询与请求"), tr("收起或展开结构化查询与任意请求"))
						ui.Text(tr("查询与请求")).Style(sectionTitle)
						ui.Spacer()
					})
					ui.Show(func() bool { return !sectionCollapsed("query") }, func() {
						ui.Row().Style(clickRow, s.Padding(0, 6, 0, 28), s.MinHeight(treeRowHeight)).OnClick(func() {
							activate()
							st.OpenQueryTab(ui.Current())
						}).Children(func() {
							ui.Text(tr("结构化查询")).Style(small)
							ui.Spacer()
							ui.Text("DSL").Style(tiny, muted)
						})
						ui.Row().Style(clickRow, s.Padding(0, 6, 0, 28), s.MinHeight(treeRowHeight)).OnClick(func() {
							activate()
							st.OpenConsoleTab(ui.Current())
						}).Children(func() {
							ui.Text(tr("任意请求")).Style(small)
							ui.Spacer()
							ui.Text("REST").Style(tiny, muted)
						})
					})
				}, func() {
					ui.Text(tr("连接后加载集群入口与索引信息")).Style(hintStyle, s.Padding(space1, space2))
				})
			})
		})
	})
}

// folderRow renders one user-created sidebar folder: chevron, folder icon,
// name and the number of connections it contains. It is a drop target for
// dragged connections and offers rename / delete in its context menu.
func folderRow(st *state.AppState, name string, collapsed *ui.Signal[map[string]bool],
	editor *ui.Signal[*folderEdit], askDelete *ui.Signal[string], dragOver *ui.Signal[string], searching func() bool) {
	isCollapsed := func() bool { return !searching() && collapsed.Get()[name] }
	toggle := func() {
		if searching() {
			// The search keeps folders with matches expanded; collapsing would
			// hide the connections the user is looking for.
			return
		}
		collapsed.Update(func(m map[string]bool) map[string]bool {
			cp := maps.Clone(m)
			if cp == nil {
				cp = map[string]bool{}
			}
			cp[name] = !cp[name]
			return cp
		})
	}
	countInFolder := func() int {
		n := 0
		for _, p := range st.Profiles.Get() {
			if strings.TrimSpace(p.Folder) == name {
				n++
			}
		}
		return n
	}
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1), s.Padding(0, space1), s.Radius(radiusMd),
		s.MinHeight(treeRowHeight),
		s.BorderWidth(1), s.BorderColor(s.Transparent),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(func() bool { return dragOver.Get() == name }, s.Of(
			s.Background(s.Palette.Accent.Alpha(0.12)), s.BorderColor(s.Palette.Accent),
		)),
	).Label(tr("展开或收起文件夹 ") + name).ContextMenu(func(m *ui.Menu) {
		m.Item(tr("重命名文件夹")).OnClick(func() { editor.Set(&folderEdit{Original: name}) })
		m.Item(tr("删除文件夹")).Danger().OnClick(func() { askDelete.Set(name) })
	}).OnClick(toggle).OnDragOver[string](func(id string, over bool) {
		if over {
			dragOver.Set(name)
		} else if dragOver.Peek() == name {
			dragOver.Set("")
		}
	}).OnDrop[string](func(id string, at ui.Point) {
		dragOver.Set("")
		st.MoveProfileToFolder(ui.Current(), id, name)
	}).Children(func() {
		ui.Box().Style(
			s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
		).Children(func() {
			ui.Show(isCollapsed, func() {
				ui.Icon(iconChevronRight).Style(s.Width(13), s.Height(13))
			}, func() {
				ui.Icon(iconChevronDown).Style(s.Width(13), s.Height(13))
			})
		})
		ui.Icon(iconFolder).Style(s.Width(13), s.Height(13), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		ui.Text(name).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Semibold), s.Grow(1), s.SingleLine(true)).Tooltip(name)
		ui.Text(func() string { return fmt.Sprintf("(%d)", countInFolder()) }).Style(tiny, muted, s.NoWrap(true), s.Padding(0, 4, 0, 0))
	})
}

// blankMenuItem renders one row of the sidebar blank-area create menu.
func blankMenuItem(label string, fn func()) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2),
		s.Padding(space1, space2), s.MinHeight(24), s.Radius(radiusSm),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)),
	).Label(label).OnClick(fn).Children(func() {
		ui.Text(label).Style(s.FontSize(fs(fontBody)))
	})
}

// folderEditorDialog creates a new sidebar folder or renames an existing one.
func folderEditorDialog(st *state.AppState, editor *ui.Signal[*folderEdit]) {
	appDialogFor(editor, st, func(ed *folderEdit, panel ui.Element) {
		panel.Label(tr("文件夹"))
		panel.Style(s.Width(420), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		name := ui.NewSignal(ed.Original)
		errSig := ui.NewSignal("")
		renaming := ed.Original != ""
		title := tr("新建文件夹")
		if renaming {
			title = tr("重命名文件夹")
		}
		submit := func() {
			var err error
			if renaming {
				err = st.RenameFolder(c, ed.Original, name.Peek())
			} else {
				err = st.CreateFolder(c, name.Peek())
			}
			if err != nil {
				errSig.Set(err.Error())
				return
			}
			editor.Set(nil)
		}
		ui.Text(title).Style(pageTitle)
		ui.Text(tr("文件夹用于按环境、团队或项目对连接分组；右键文件夹可重命名或删除，右键连接可移动到文件夹。")).Style(hintStyle, s.LineHeight(1.5))
		ui.Text(tr("文件夹名称 *")).Style(fieldLabelStyle)
		ui.TextInput(name).Placeholder(tr("例如 生产环境 / 支付团队")).OnSubmit(submit).Label(tr("文件夹名称")).Style(s.Width(s.Fill))
		errorBanner(func() string { return errSig.Get() })
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { editor.Set(nil) })
			ui.PrimaryButton(tr("保存")).Style(smallBtn).OnClick(submit)
		})
	})
}

func confirmDeleteFolderDialog(st *state.AppState, folder *ui.Signal[string]) {
	appDialogFor(folder, st, func(name string, panel ui.Element) {
		panel.Label(tr("删除文件夹"))
		panel.Style(s.Width(420), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		ui.Text(tr("删除文件夹")).Style(pageTitle)
		ui.Text(fmt.Sprintf(tr("确定删除文件夹 “%s” 吗？文件夹内的连接不会被删除，只会移回顶层列表。"), name)).
			Style(s.FontSize(fs(fontSection)))
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { folder.Set("") })
			ui.Button(tr("确认删除")).Style(primaryDanger).OnClick(func() {
				st.DeleteFolder(c, name)
				folder.Set("")
			})
		})
	})
}

func confirmDeleteProfileDialog(st *state.AppState, id *ui.Signal[string]) {
	appDialogFor(id, st, func(profileID string, panel ui.Element) {
		panel.Label(tr("删除连接"))
		panel.Style(s.Width(440), s.Padding(18), s.Gap(space3))
		c := ui.Current()
		name := profileID
		if p, ok := st.Profile(profileID); ok {
			name = p.Name
		}
		busy := st.ProfileBusy(profileID)
		ui.Text(tr("删除连接")).Style(pageTitle)
		if busy {
			ui.Text(fmt.Sprintf(tr("连接 “%s” 当前仍处于连接状态，请先断开连接后再删除。"), name)).
				Style(s.FontSize(fs(fontSection)), s.TextColor(s.Palette.Warning))
		} else {
			ui.Text(fmt.Sprintf(tr("确定删除连接 “%s” 吗？保存的配置与隔离存储的密码 / API Key 会一并移除，不影响 Elasticsearch 集群本身。"), name)).
				Style(s.FontSize(fs(fontSection)))
		}
		ui.Row().Style(s.Justify(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { id.Set("") })
			ui.Button(tr("确认删除")).Style(primaryDanger).Disabled(busy).OnClick(func() {
				st.DeleteProfile(c, profileID)
				id.Set("")
			})
		})
	})
}

// anchorStripMinRows is the smallest list the letter strip is worth showing
// for; below it the strip would only add clutter.
const anchorStripMinRows = 20

// anchorLetter buckets an index or connection name into the anchor letter
// shown on the strip: its leading letter, case-folded, or "" for empty names.
// Non-letter names (digits, CJK and everything else) share "#".
func anchorLetter(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	r := []rune(strings.ToLower(name))[0]
	if r >= 'a' && r <= 'z' {
		return string(r)
	}
	return "#"
}

// anchorLetters returns the unique anchor letters of a list in display order
// (a–z first, "#" last), or nil when the list is too short for the strip.
func anchorLetters(names []string) []string {
	if len(names) < anchorStripMinRows {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, n := range names {
		if l := anchorLetter(n); l != "" && !seen[l] {
			seen[l] = true
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i] == "#" {
			return false
		}
		if out[j] == "#" {
			return true
		}
		return out[i] < out[j]
	})
	return out
}

type anchorEntry struct{ el ui.Element }

type anchorRegistry struct {
	entries map[string]*anchorEntry
}

func newAnchorRegistry() *anchorRegistry {
	return &anchorRegistry{entries: map[string]*anchorEntry{}}
}

func (r *anchorRegistry) register(key string, el ui.Element) *anchorEntry {
	entry := &anchorEntry{el: el}
	r.entries[key] = entry
	return entry
}

func (r *anchorRegistry) unregister(key string, entry *anchorEntry) {
	if r.entries[key] == entry {
		delete(r.entries, key)
	}
}

func (r *anchorRegistry) element(key string) (ui.Element, bool) {
	entry, ok := r.entries[key]
	if !ok {
		return ui.Element{}, false
	}
	return entry.el, true
}

// letterStrip renders clickable anchor letters for a long list; clicking one
// centers that letter's first matching row in the sidebar viewport.
func letterStrip(letters *ui.Memo[[]string], target func(string) (ui.Element, bool)) ui.Element {
	return ui.Row().Style(s.Padding(space0, space2, space0, space2), s.Gap(space0), s.Wrap(true)).Children(func() {
		ui.For(letters, func(l string) string { return "letter:" + l }, func(l string) {
			letter := l
			ui.Button(letter).Tooltip(tr("跳转到 ") + letter).Style(letterStripBtn).OnClick(func() {
				if el, ok := target(letter); ok {
					el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
				}
			})
		})
	})
}
