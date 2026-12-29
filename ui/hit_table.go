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

func hitRowAccessors(cs []string) []tableColumnAccessor[hitRow] {
	out := []tableColumnAccessor[hitRow]{
		{
			Key:   "_index",
			Label: "_index",
			Value: func(r hitRow) string { return r.Hit.Index },
		},
		{
			Key:   "_id",
			Label: "_id",
			Value: func(r hitRow) string { return r.Hit.ID },
		},
		{
			Key:   "_score",
			Label: "_score",
			Value: func(r hitRow) string { return r.Hit.Value("_score") },
			Number: func(r hitRow) (float64, bool) {
				if !r.Hit.HasScore {
					return 0, false
				}
				return r.Hit.Score, true
			},
		},
	}
	for _, c := range cs {
		field := c
		out = append(out, tableColumnAccessor[hitRow]{
			Key:   field,
			Label: field,
			Value: func(r hitRow) string { return r.Hit.Value(field) },
		})
	}
	return out
}

// searchResultTable renders a search result as a virtualized table whose
// columns follow the flattened _source keys of the current result. It shows
// emptyText when the result is nil or has no hits. A non-nil filter hides
// rows that do not match the keyword and highlights the matches in cells.
// The table also carries multi-condition filter and sort controls at its top
// right, backed by query when non-nil.
func searchResultTable(res *ui.Signal[*es.SearchResult], selected *ui.Signal[int], maxCols int, emptyText string, label string, filter *ui.Signal[string], query *tableQueryState) {
	if query == nil {
		query = newTableQueryState()
	}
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

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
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
		ui.DynamicOn(func() string { return strings.Join(cols.Get(), "\x1f") }, func(key string) {
			cs := cols.Peek()
			accessors := hitRowAccessors(cs)
			shownRows := ui.NewMemoFunc(func() []hitRow {
				return applyTableQuery(rows.Get(), accessors, query)
			}, nil)
			ui.Show(func() bool { return total.Get() > 0 }, func() {
				tableRowToolbar(label, query, tableToolColumns(accessors),
					func() int { return len(shownRows.Get()) }, func() int { return total.Get() })
			})
			ui.Show(func() bool {
				return total.Get() > 0 && len(rows.Get()) > 0 && len(shownRows.Get()) == 0
			}, func() {
				ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(space4)).Children(func() {
					ui.Text(tr("没有符合筛选条件的结果")).Style(hintStyle)
				})
			})
			ui.Show(func() bool { return len(shownRows.Get()) > 0 }, func() {
				tableCols := []ui.TableColumn{
					{ID: "_index", Title: "_index", Width: 140, Sortable: true},
					{ID: "_id", Title: "_id", Width: 150, Sortable: true},
					{ID: "_score", Title: "_score", Width: 84, Align: s.End, Sortable: true},
				}
				for _, c := range cs {
					tableCols = append(tableCols, ui.TableColumn{ID: c, Title: c, Width: 170, MinWidth: 110, Sortable: true})
				}
				tbl := ui.Table(shownRows, func(r hitRow) int { return r.Idx }, tableCols, func(r hitRow, col int) {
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
				}).RowHeight(30).Select(selected).SortBy(query.orders).Label(label).Style(s.Grow(1), s.MinHeight(0))
				tbl.Rows.Selectable()
			})
		})
	})
}
