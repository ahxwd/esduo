// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

// Dynamic content sizing helpers.
//
// Detail cards and dialogs size tables to their full row count so the page or
// dialog scrolls as one surface instead of nesting table scrollbars inside
// the outer scroll area; the index management table instead fills its
// remaining workspace height and scrolls internally.
const (
	// tableFitChrome is the frame above the data rows: MyGo's 32 DIP table
	// header + its 1 DIP divider. The table box itself is borderless now, so
	// the height matches the rows exactly and no inner scroll range remains.
	tableFitChrome float32 = 32 + 1
	// tableFitMin is the smallest comfortable table box (header + one row).
	tableFitMin float32 = tableFitChrome + 30
)

// fitRowsHeight returns the height of a scroll pane holding rows rows of
// rowHeight, clamped to [minRows, maxRows] and never below floor.
func fitRowsHeight(rows, minRows, maxRows int, rowHeight, chrome, floor float32) float32 {
	if minRows < 1 {
		minRows = 1
	}
	if maxRows < minRows {
		maxRows = minRows
	}
	if rows < minRows {
		rows = minRows
	}
	if rows > maxRows {
		rows = maxRows
	}
	h := chrome + float32(rows)*rowHeight
	if h < floor {
		h = floor
	}
	return h
}

// fitTableHeight sizes a MyGo Table box for rows rows of rowHeight, showing
// at least minRows and at most maxRows before the table scrolls internally.
func fitTableHeight(rows int, rowHeight float32, minRows, maxRows int) float32 {
	return fitRowsHeight(rows, minRows, maxRows, rowHeight, tableFitChrome, tableFitMin)
}
