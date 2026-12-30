// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tablePager holds the current page of one client-side paginated table or
// list. The page size comes from the shared default page size preference so
// users can tune how many rows each overview / detail page shows.
type tablePager struct {
	page *ui.Signal[int]
}

func newTablePager() *tablePager {
	return &tablePager{page: ui.NewSignal(0)}
}

// window returns the visible slice bounds and page metadata for total rows.
// Out-of-range page numbers are clamped for display without writing back to
// the signal, so filters that shrink a list never trigger writes from render.
func (p *tablePager) window(total, pageSize int) (start, end, current, pages int) {
	if pageSize < 1 {
		pageSize = 1
	}
	if total <= 0 {
		return 0, 0, 0, 1
	}
	pages = (total + pageSize - 1) / pageSize
	current = p.page.Get()
	if current < 0 {
		current = 0
	}
	if current >= pages {
		current = pages - 1
	}
	start = current * pageSize
	end = min(start+pageSize, total)
	return start, end, current, pages
}

// slicePage paginates rows with pager and returns the visible page plus
// metadata.
func slicePage[T any](p *tablePager, rows []T, pageSize int) (pageRows []T, start, end, current, pages int) {
	start, end, current, pages = p.window(len(rows), pageSize)
	if start >= end {
		return nil, start, end, current, pages
	}
	return rows[start:end], start, end, current, pages
}

// renderTablePager draws the shared pagination footer for total rows. It is
// omitted when everything fits on one page.
func renderTablePager(page *ui.Signal[int], current, pages, start, end, total int) {
	if total <= 0 || pages <= 1 {
		return
	}
	ui.Row().Style(
		s.Align(s.Center), s.Gap(space2), s.Wrap(true), s.Padding(space1, space0, 0, 0),
	).Children(func() {
		ui.Text(trf("第 %d / %d 页 · 显示 %d–%d / 共 %d 条", current+1, pages, start+1, end, total)).
			Style(tiny, muted)
		ui.Spacer()
		ui.Button(tr("首页")).Style(ghostBtn).Disabled(current <= 0).OnClick(func() {
			page.Set(0)
		})
		ui.Button(tr("上一页")).Style(ghostBtn).Disabled(current <= 0).OnClick(func() {
			page.Set(current - 1)
		})
		ui.Button(tr("下一页")).Style(ghostBtn).Disabled(current >= pages-1).OnClick(func() {
			page.Set(current + 1)
		})
		ui.Button(tr("末页")).Style(ghostBtn).Disabled(current >= pages-1).OnClick(func() {
			page.Set(pages - 1)
		})
	})
}
