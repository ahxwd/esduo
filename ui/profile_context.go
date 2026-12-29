// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"strings"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// profileFirstAddress returns the first configured node address for compact
// labels.
func profileFirstAddress(p es.Profile) string {
	first := strings.TrimSpace(p.PrimaryAddress())
	if first == "" {
		first = strings.TrimSpace(strings.Split(p.URLs, ",")[0])
	}
	if first == "" {
		return ""
	}
	if rs := []rune(first); len(rs) > 28 {
		first = string(rs[:27]) + "…"
	}
	return first
}

// profileAddressFull renders the complete configured address list for
// tooltips.
func profileAddressFull(p es.Profile) string {
	addrs := p.Addresses()
	if len(addrs) == 0 {
		if raw := strings.TrimSpace(p.URLs); raw != "" {
			return raw
		}
		return "—"
	}
	return strings.Join(addrs, ", ")
}

// profileTooltipText is the full hover tooltip for a connection shown in the
// top tab groups and status bar: name, environment, complete address list,
// authentication mode and folder.
func profileTooltipText(p es.Profile) string {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = tr("未命名连接")
	}
	lines := []string{
		fmt.Sprintf("%s（%s）", name, envLabel(p.Env)),
		tr("地址：") + profileAddressFull(p),
		tr("认证：") + p.AuthLabel(),
	}
	if folder := strings.TrimSpace(p.Folder); folder != "" {
		lines = append(lines, tr("文件夹：")+folder)
	}
	if p.ReadOnly {
		lines = append(lines, tr("权限：")+tr("只读"))
	}
	return strings.Join(lines, "\n")
}

// profileDisambiguationSuffix returns a compact suffix that tells apart
// connections sharing the same display name: first the distinct address, or a
// short tail of the id when even the address collides.
func profileDisambiguationSuffix(st *state.AppState, p es.Profile) string {
	name := strings.TrimSpace(p.Name)
	var peers []es.Profile
	for _, q := range st.Profiles.Peek() {
		if strings.EqualFold(strings.TrimSpace(q.Name), name) {
			peers = append(peers, q)
		}
	}
	if len(peers) <= 1 {
		return ""
	}
	if addr := profileFirstAddress(p); addr != "" {
		unique := true
		for _, q := range peers {
			if q.ID != p.ID && profileFirstAddress(q) == addr {
				unique = false
				break
			}
		}
		if unique {
			return addr
		}
	}
	id := strings.TrimSpace(p.ID)
	if len(id) > 6 {
		id = id[len(id)-6:]
	}
	if id != "" {
		return "#" + id
	}
	return ""
}

// profileTopTitle is the disambiguated display name used in the workspace top
// tab groups and status bar: connection name plus the suffix only when another
// connection uses the same name.
func profileTopTitle(st *state.AppState, p es.Profile) string {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = tr("未命名连接")
	}
	if suffix := profileDisambiguationSuffix(st, p); suffix != "" {
		return name + " · " + suffix
	}
	return name
}

// connStatusLabel renders a compact connection status label for status bar
// text and tooltips.
func connStatusLabel(status string) string {
	switch status {
	case state.StatusConnected:
		return tr("已连接")
	case state.StatusConnecting:
		return tr("连接中…")
	case state.StatusError:
		return tr("连接失败")
	default:
		return tr("未连接")
	}
}

// workspaceTabTooltip is the hover description of a top tab chip: the tab
// type / title plus the cluster and connection it belongs to. It always
// resolves the tab's own ProfileID so same-named tabs of different clusters
// stay distinguishable.
func workspaceTabTooltip(st *state.AppState, tab state.WorkspaceTab) string {
	lines := []string{
		tr("标签类型：") + tabKindLabel(tab.Kind),
		tr("标签标题：") + tabDisplayTitle(tab),
	}
	p, ok := st.Profile(tab.ProfileID)
	if !ok {
		return strings.Join(lines, "\n")
	}
	cs := st.ConnStates.Peek()[p.ID]
	if cs.Status == "" {
		cs.Status = state.StatusIdle
	}
	lines = append(lines,
		tr("所属连接：")+profileTopTitle(st, p),
		profileTooltipText(p),
		tr("连接状态：")+connStatusLabel(cs.Status),
		tr("连接 ID：")+p.ID,
	)
	return strings.Join(lines, "\n")
}
