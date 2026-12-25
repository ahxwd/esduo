// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// Index health filter keys shared by the overview preview and the index
// management page. The empty string means "show all".
const (
	indexFilterRed    = "red"
	indexFilterYellow = "yellow"
	indexFilterClosed = "closed"
)

// indexMatchesHealthFilter reports whether idx passes the health filter chip.
func indexMatchesHealthFilter(idx es.IndexSummary, filter string) bool {
	switch filter {
	case indexFilterRed:
		return idx.Health == "red"
	case indexFilterYellow:
		return idx.Health == "yellow"
	case indexFilterClosed:
		return idx.IsClosed()
	default:
		return true
	}
}

// indexMatchesQuery reports whether idx matches the search keyword in its
// name or any alias, case-insensitively. An empty keyword matches every index.
func indexMatchesQuery(idx es.IndexSummary, keyword string) bool {
	q := strings.TrimSpace(keyword)
	if q == "" {
		return true
	}
	if containsKeyword(idx.Name, q) {
		return true
	}
	for _, alias := range idx.Aliases {
		if containsKeyword(alias, q) {
			return true
		}
	}
	return false
}

// indexFilterCounts returns the shared counts (red / yellow / closed) and
// whether any anomaly exists at all.
func indexFilterCounts(indices []es.IndexSummary) (red, yellow, closed int, hasAnomaly bool) {
	for _, idx := range indices {
		switch {
		case idx.Health == "red":
			red++
		case idx.Health == "yellow":
			yellow++
		}
		if idx.IsClosed() {
			closed++
		}
	}
	return red, yellow, closed, red+yellow+closed > 0
}

// indexHealthChip renders one filter chip. label is the visible text while
// accessibleLabel names the action for keyboard/tests.
func indexHealthChip(label, accessibleLabel string, active bool, tone string, onClick func()) {
	style := s.Of(
		clickRow, s.Padding(space0, space2), s.Gap(space1), s.NoShrink(true),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
	)
	if active {
		style = s.Of(style,
			s.Background(s.Palette.Accent.Alpha(0.12)),
			s.BorderColor(s.Palette.Accent.Alpha(0.45)),
		)
	}
	ui.Row().Style(style).Label(accessibleLabel).OnClick(onClick).Children(func() {
		if tone != "" {
			toneDot(tone)
		}
		ui.Text(label).Style(tiny, s.FontWeight(s.Medium), s.NoWrap(true))
	})
}

// indexHealthFilterChips renders the ["全部"] [RED] [YELLOW] [关闭] chip row
// with counts, hiding empty categories. Callers decide whether to show the
// row at all (healthy clusters hide it to stay compact).
func indexHealthFilterChips(active *ui.Signal[string], indices []es.IndexSummary) {
	red, yellow, closed, _ := indexFilterCounts(indices)
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1), s.Wrap(true)).Children(func() {
		cur := active.Peek()
		indexHealthChip(trf("全部 %d", len(indices)), tr("筛选全部索引"), cur == "", "", func() {
			active.Set("")
		})
		if red > 0 {
			indexHealthChip(trf("RED %d", red), tr("筛选 RED 索引"), cur == indexFilterRed, "danger", func() {
				active.Set(indexFilterRed)
			})
		}
		if yellow > 0 {
			indexHealthChip(trf("YELLOW %d", yellow), tr("筛选 YELLOW 索引"), cur == indexFilterYellow, "warning", func() {
				active.Set(indexFilterYellow)
			})
		}
		if closed > 0 {
			indexHealthChip(trf("关闭 %d", closed), tr("筛选已关闭索引"), cur == indexFilterClosed, "", func() {
				active.Set(indexFilterClosed)
			})
		}
	})
}
