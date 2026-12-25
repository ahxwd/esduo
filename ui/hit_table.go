// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// hitRow pairs a hit with its index in the result so tables can key rows and
// selection without relying on duplicate _id values across indices.
type hitRow struct {
	Idx int
	Hit es.Hit
}

// searchResultTable renders a search result as a virtualized table whose
// columns follow the flattened _source keys of the current result. It shows
// emptyText when the result is nil or has no hits. A non-nil filter hides
// rows that do not match the keyword and highlights the matches in cells.
func searchResultTable(res *ui.Signal[*es.SearchResult], selected *ui.Signal[int], maxCols int, emptyText string, label string, filter *ui.Signal[string]) {
	rows := ui.NewMemoFunc(func() []hitRow {
		r := res.Get()
		if r == nil {
			return nil
		}
		var kw string
		if filter != nil {
			kw = strings.TrimSpace(filter.Get())
		}
		out := make([]hitRow, 0, len(r.Hits))
		for i, h := range r.Hits {
			if hitMatches(h, kw) {
				out = append(out, hitRow{Idx: i, Hit: h})
			}
		}
		return out
	}, nil)
	cols := ui.NewMemoFunc(func() []string {
		r := res.Get()
		if r == nil {
			return nil
		}
		return r.Columns(maxCols)
	}, slices.Equal)
	total := ui.NewMemoFunc(func() int {
		r := res.Get()
		if r == nil {
			return 0
		}
		return len(r.Hits)
	}, nil)

	ui.Show(func() bool { return len(rows.Get()) == 0 && total.Get() == 0 }, func() {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
			ui.Text(emptyText).Style(hintStyle)
		})
	})
	ui.Show(func() bool { return len(rows.Get()) == 0 && total.Get() > 0 }, func() {
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
			ui.Text(tr("无命中结果，请调整搜索关键字")).Style(hintStyle)
		})
	})
	ui.Show(func() bool { return len(rows.Get()) > 0 }, func() {
		ui.DynamicOn(func() string { return strings.Join(cols.Get(), "\x1f") }, func(key string) {
			cs := cols.Peek()
			tableCols := []ui.TableColumn{
				{Title: "_index", Width: 140},
				{Title: "_id", Width: 150},
				{Title: "_score", Width: 84, Align: s.End},
			}
			for _, c := range cs {
				tableCols = append(tableCols, ui.TableColumn{Title: c, Width: 170, MinWidth: 110})
			}
			ui.Table(rows, func(r hitRow) int { return r.Idx }, tableCols, func(r hitRow, col int) {
				switch col {
				case 0:
					cellText(r.Hit.Index, filter, small, s.SingleLine(true))
				case 1:
					cellText(r.Hit.ID, filter, small, s.SingleLine(true))
				case 2:
					ui.Text(r.Hit.Value("_score")).Style(small, muted, s.NoWrap(true))
				default:
					field := cs[col-3]
					val := r.Hit.Value(field)
					if val == "" {
						ui.Text("-").Style(small, muted)
					} else {
						cellText(val, filter, small, s.SingleLine(true))
					}
				}
			}).RowHeight(30).Select(selected).Label(label).Style(s.Grow(1), s.MinHeight(0))
		})
	})
}
