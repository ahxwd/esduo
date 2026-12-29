// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Filter operators available in the table filter panel. Text fields and
// numeric fields share the same operator list; numeric comparison operators
// use the accessor's numeric value when it has one and fall back to parsing
// the text value.
const (
	filterOpContains    = "contains"
	filterOpNotContains = "not_contains"
	filterOpEquals      = "equals"
	filterOpNotEquals   = "not_equals"
	filterOpStartsWith  = "starts_with"
	filterOpEndsWith    = "ends_with"
	filterOpGreater     = "gt"
	filterOpGreaterEq   = "gte"
	filterOpLess        = "lt"
	filterOpLessEq      = "lte"
	filterOpRegex       = "regex"
	filterOpEmpty       = "empty"
	filterOpNotEmpty    = "not_empty"
)

var tableFilterOperators = []string{
	filterOpContains,
	filterOpNotContains,
	filterOpEquals,
	filterOpNotEquals,
	filterOpStartsWith,
	filterOpEndsWith,
	filterOpGreater,
	filterOpGreaterEq,
	filterOpLess,
	filterOpLessEq,
	filterOpRegex,
	filterOpEmpty,
	filterOpNotEmpty,
}

func filterOperatorLabel(op string) string {
	switch op {
	case filterOpContains:
		return tr("包含")
	case filterOpNotContains:
		return tr("不包含")
	case filterOpEquals:
		return tr("等于")
	case filterOpNotEquals:
		return tr("不等于")
	case filterOpStartsWith:
		return tr("开头是")
	case filterOpEndsWith:
		return tr("结尾是")
	case filterOpGreater:
		return tr("大于")
	case filterOpGreaterEq:
		return tr("大于等于")
	case filterOpLess:
		return tr("小于")
	case filterOpLessEq:
		return tr("小于等于")
	case filterOpRegex:
		return tr("正则匹配")
	case filterOpEmpty:
		return tr("为空")
	case filterOpNotEmpty:
		return tr("不为空")
	default:
		return op
	}
}

func filterOpNeedsValue(op string) bool {
	return op != filterOpEmpty && op != filterOpNotEmpty
}

// tableColumnAccessor exposes one table column's values to filtering and
// sorting. Value is the displayed / text-filtered string. Number, when set,
// gives the raw numeric value behind a formatted cell (for byte sizes, counts
// and percentages) so numeric filters and sorting stay accurate. FilterText
// optionally adds extra text that text filters may match (such as raw state
// codes beside their localized labels).
type tableColumnAccessor[T any] struct {
	Key        string
	Label      string
	Value      func(T) string
	Number     func(T) (float64, bool)
	FilterText func(T) string
}

// tableToolColumn is the metadata the filter and sort panels need about a
// filterable/sortable column.
type tableToolColumn struct {
	Key   string
	Label string
}

func tableToolColumns[T any](cols []tableColumnAccessor[T]) []tableToolColumn {
	out := make([]tableToolColumn, 0, len(cols))
	for _, col := range cols {
		out = append(out, tableToolColumn{Key: col.Key, Label: col.Label})
	}
	return out
}

func pickTableColumns[T any](all []tableColumnAccessor[T], keys ...string) []tableColumnAccessor[T] {
	out := make([]tableColumnAccessor[T], 0, len(keys))
	for _, key := range keys {
		for _, col := range all {
			if col.Key == key {
				out = append(out, col)
				break
			}
		}
	}
	return out
}

// tableFilterRow is one editable condition in the filter popover. Each field
// is its own signal so typing only recomputes the rows that read it.
type tableFilterRow struct {
	id     int
	Column *ui.Signal[string]
	Op     *ui.Signal[string]
	Value  *ui.Signal[string]
}

// tableSortRow is one editable sort key in the sort popover, ordered by
// priority from top to bottom.
type tableSortRow struct {
	id     int
	Column *ui.Signal[string]
	Desc   *ui.Signal[bool]
}

// tableQueryState holds the persistent multi-condition filter and multi-column
// sort state of one table. It is shared by the toolbar buttons, the popovers,
// the table's SortBy binding and the row transformation memo.
type tableQueryState struct {
	filterOpen   *ui.Signal[bool]
	sortOpen     *ui.Signal[bool]
	filterRows   *ui.Signal[[]*tableFilterRow]
	sortRows     *ui.Signal[[]*tableSortRow]
	matchMode    *ui.Signal[string]
	orders       *ui.Signal[[]ui.SortOrder]
	nextFilterID int
	nextSortID   int
}

func newTableQueryState() *tableQueryState {
	return &tableQueryState{
		filterOpen: ui.NewSignal(false),
		sortOpen:   ui.NewSignal(false),
		filterRows: ui.NewSignalFunc([]*tableFilterRow{}, func(a, b []*tableFilterRow) bool {
			return slices.Equal(a, b)
		}),
		sortRows: ui.NewSignalFunc([]*tableSortRow{}, func(a, b []*tableSortRow) bool {
			return slices.Equal(a, b)
		}),
		matchMode: ui.NewSignal("all"),
		orders:    ui.NewSignalFunc([]ui.SortOrder{}, slices.Equal),
	}
}

func (q *tableQueryState) activeFilterCount() int {
	rows := q.filterRows.Get()
	n := 0
	for _, r := range rows {
		if r == nil {
			continue
		}
		if strings.TrimSpace(r.Column.Get()) == "" {
			continue
		}
		op := r.Op.Get()
		if !filterOpNeedsValue(op) || strings.TrimSpace(r.Value.Get()) != "" {
			n++
		}
	}
	return n
}

func (q *tableQueryState) activeSortCount() int {
	n := 0
	for _, o := range q.orders.Get() {
		if strings.TrimSpace(o.Column) != "" {
			n++
		}
	}
	return n
}

func (q *tableQueryState) hasActiveQuery() bool {
	return q.activeFilterCount() > 0 || q.activeSortCount() > 0
}

func (q *tableQueryState) addFilterRow(cols []tableToolColumn) {
	if len(cols) == 0 {
		return
	}
	rows := q.filterRows.Peek()
	used := map[string]bool{}
	for _, r := range rows {
		if r != nil {
			used[r.Column.Peek()] = true
		}
	}
	key := cols[0].Key
	for _, c := range cols {
		if !used[c.Key] {
			key = c.Key
			break
		}
	}
	if len(rows) == 0 {
		q.nextFilterID = 0
	}
	row := &tableFilterRow{
		id:     q.nextFilterID, // id 0 labels the first row without a number
		Column: ui.NewSignal(key),
		Op:     ui.NewSignal(filterOpContains),
		Value:  ui.NewSignal(""),
	}
	q.nextFilterID++
	q.filterRows.Set(append(slices.Clone(rows), row))
}

func (q *tableQueryState) removeFilterRow(id int) {
	rows := q.filterRows.Peek()
	next := make([]*tableFilterRow, 0, len(rows))
	for _, r := range rows {
		if r != nil && r.id != id {
			next = append(next, r)
		}
	}
	if len(next) == 0 {
		q.nextFilterID = 0
	}
	q.filterRows.Set(next)
}

func (q *tableQueryState) clearFilters() {
	if len(q.filterRows.Peek()) == 0 {
		return
	}
	q.nextFilterID = 0
	q.filterRows.Set([]*tableFilterRow{})
}

func (q *tableQueryState) addSortRow(cols []tableToolColumn) {
	if len(cols) == 0 {
		return
	}
	rows := q.sortRows.Peek()
	used := map[string]bool{}
	for _, r := range rows {
		if r != nil {
			used[r.Column.Peek()] = true
		}
	}
	key := cols[0].Key
	for _, c := range cols {
		if !used[c.Key] {
			key = c.Key
			break
		}
	}
	if len(rows) == 0 {
		q.nextSortID = 0
	}
	row := &tableSortRow{
		id:     q.nextSortID,
		Column: ui.NewSignal(key),
		Desc:   ui.NewSignal(false),
	}
	q.nextSortID++
	q.sortRows.Set(append(slices.Clone(rows), row))
	q.syncOrdersFromRows()
}

func (q *tableQueryState) removeSortRow(id int) {
	rows := q.sortRows.Peek()
	next := make([]*tableSortRow, 0, len(rows))
	for _, r := range rows {
		if r != nil && r.id != id {
			next = append(next, r)
		}
	}
	if len(next) == 0 {
		q.nextSortID = 0
	}
	q.sortRows.Set(next)
	q.syncOrdersFromRows()
}

func (q *tableQueryState) moveSortRow(id, delta int) {
	rows := slices.Clone(q.sortRows.Peek())
	idx := -1
	for i, r := range rows {
		if r != nil && r.id == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	to := idx + delta
	if to < 0 || to >= len(rows) {
		return
	}
	rows[idx], rows[to] = rows[to], rows[idx]
	q.sortRows.Set(rows)
	q.syncOrdersFromRows()
}

func (q *tableQueryState) clearSorts() {
	if len(q.sortRows.Peek()) == 0 {
		return
	}
	q.nextSortID = 0
	q.sortRows.Set([]*tableSortRow{})
	q.syncOrdersFromRows()
}

func (q *tableQueryState) clearAll() {
	q.clearFilters()
	q.clearSorts()
}

func (q *tableQueryState) sortRowIndex(id int) int {
	for i, r := range q.sortRows.Get() {
		if r != nil && r.id == id {
			return i
		}
	}
	return -1
}

// ordersFromSortRows reads the current sort rows without tracking, for event
// handlers and watch apply callbacks.
func ordersFromSortRows(rows []*tableSortRow) []ui.SortOrder {
	out := make([]ui.SortOrder, 0, len(rows))
	for _, r := range rows {
		if r == nil {
			continue
		}
		col := strings.TrimSpace(r.Column.Peek())
		if col == "" {
			continue
		}
		out = append(out, ui.SortOrder{Column: col, Descending: r.Desc.Peek()})
	}
	return out
}

func (q *tableQueryState) syncOrdersFromRows() {
	next := ordersFromSortRows(q.sortRows.Peek())
	if slices.Equal(q.orders.Peek(), next) {
		return
	}
	q.orders.Set(next)
}

func (q *tableQueryState) syncRowsFromOrders(orders []ui.SortOrder) {
	if slices.Equal(ordersFromSortRows(q.sortRows.Peek()), orders) {
		return
	}
	rows := make([]*tableSortRow, 0, len(orders))
	if len(orders) > 0 {
		q.nextSortID = 0
	}
	for _, o := range orders {
		if strings.TrimSpace(o.Column) == "" {
			continue
		}
		rows = append(rows, &tableSortRow{
			id:     q.nextSortID,
			Column: ui.NewSignal(o.Column),
			Desc:   ui.NewSignal(o.Descending),
		})
		q.nextSortID++
	}
	q.sortRows.Set(rows)
}

func (q *tableQueryState) openFilterPanel(cols []tableToolColumn) {
	if q.filterOpen.Peek() {
		q.filterOpen.Set(false)
		return
	}
	if len(q.filterRows.Peek()) == 0 {
		q.addFilterRow(cols)
	}
	q.sortOpen.Set(false)
	q.filterOpen.Set(true)
}

func (q *tableQueryState) openSortPanel(cols []tableToolColumn) {
	if q.sortOpen.Peek() {
		q.sortOpen.Set(false)
		return
	}
	if len(q.sortRows.Peek()) == 0 {
		q.addSortRow(cols)
	}
	q.filterOpen.Set(false)
	q.sortOpen.Set(true)
}

type tableResolvedFilter[T any] struct {
	col    tableColumnAccessor[T]
	op     string
	target string
	re     *regexp.Regexp
}

func filterTextFor[T any](col tableColumnAccessor[T], row T, val string) string {
	if col.FilterText != nil {
		if extra := col.FilterText(row); extra != "" {
			return val + " " + extra
		}
	}
	return val
}

func parseFloatText(v string) (float64, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, false
	}
	return f, true
}

func compareFloatOp(a, b float64, op string) bool {
	switch op {
	case filterOpGreater:
		return a > b
	case filterOpGreaterEq:
		return a >= b
	case filterOpLess:
		return a < b
	case filterOpLessEq:
		return a <= b
	default:
		return false
	}
}

func compareTextOp(a, b, op string) bool {
	a = strings.ToLower(a)
	b = strings.ToLower(b)
	switch op {
	case filterOpGreater:
		return a > b
	case filterOpGreaterEq:
		return a >= b
	case filterOpLess:
		return a < b
	case filterOpLessEq:
		return a <= b
	default:
		return false
	}
}

func (f tableResolvedFilter[T]) matches(row T) bool {
	val := f.col.Value(row)
	text := filterTextFor(f.col, row, val)
	switch f.op {
	case filterOpEmpty:
		trimmed := strings.TrimSpace(val)
		return trimmed == "" || trimmed == "-"
	case filterOpNotEmpty:
		trimmed := strings.TrimSpace(val)
		return trimmed != "" && trimmed != "-"
	case filterOpRegex:
		if f.re == nil {
			return false
		}
		return f.re.MatchString(text)
	case filterOpContains:
		return strings.Contains(strings.ToLower(text), strings.ToLower(f.target))
	case filterOpNotContains:
		return !strings.Contains(strings.ToLower(text), strings.ToLower(f.target))
	case filterOpStartsWith:
		return strings.HasPrefix(strings.ToLower(strings.TrimSpace(val)), strings.ToLower(f.target))
	case filterOpEndsWith:
		return strings.HasSuffix(strings.ToLower(strings.TrimSpace(val)), strings.ToLower(f.target))
	case filterOpEquals, filterOpNotEquals:
		eq := false
		if f.col.Number != nil {
			if targetNum, ok := parseFloatText(f.target); ok {
				if vnum, vok := f.col.Number(row); vok {
					eq = vnum == targetNum
				}
			}
		}
		if !eq {
			eq = strings.EqualFold(strings.TrimSpace(val), f.target) ||
				strings.EqualFold(strings.TrimSpace(text), f.target)
		}
		if f.op == filterOpEquals {
			return eq
		}
		return !eq
	case filterOpGreater, filterOpGreaterEq, filterOpLess, filterOpLessEq:
		if f.col.Number != nil {
			if targetNum, ok := parseFloatText(f.target); ok {
				if vnum, vok := f.col.Number(row); vok {
					return compareFloatOp(vnum, targetNum, f.op)
				}
			}
		}
		if vnum, ok := parseFloatText(val); ok {
			if targetNum, ok := parseFloatText(f.target); ok {
				return compareFloatOp(vnum, targetNum, f.op)
			}
		}
		return compareTextOp(strings.TrimSpace(val), f.target, f.op)
	}
	return true
}

func compareTableValues[T any](col tableColumnAccessor[T], a, b T) int {
	if col.Number != nil {
		an, aok := col.Number(a)
		bn, bok := col.Number(b)
		if aok && bok {
			switch {
			case an < bn:
				return -1
			case an > bn:
				return 1
			default:
				return 0
			}
		}
		if aok != bok {
			if aok {
				return -1
			}
			return 1
		}
	}
	as := strings.TrimSpace(col.Value(a))
	bs := strings.TrimSpace(col.Value(b))
	if af, ok := parseFloatText(as); ok {
		if bf, ok := parseFloatText(bs); ok {
			switch {
			case af < bf:
				return -1
			case af > bf:
				return 1
			default:
				return 0
			}
		}
	}
	al := strings.ToLower(as)
	bl := strings.ToLower(bs)
	if al < bl {
		return -1
	}
	if al > bl {
		return 1
	}
	if as < bs {
		return -1
	}
	if as > bs {
		return 1
	}
	return 0
}

// applyTableQuery filters and sorts rows according to the table's current
// query state. It reads signals through Get so it composes inside memos and
// dynamic bindings. The source slice is never mutated.
func applyTableQuery[T any](rows []T, cols []tableColumnAccessor[T], q *tableQueryState) []T {
	if q == nil {
		return rows
	}
	filterRows := q.filterRows.Get()
	matchMode := q.matchMode.Get()
	colByKey := make(map[string]tableColumnAccessor[T], len(cols))
	for _, col := range cols {
		colByKey[col.Key] = col
	}

	var resolved []tableResolvedFilter[T]
	for _, r := range filterRows {
		if r == nil {
			continue
		}
		key := strings.TrimSpace(r.Column.Get())
		col, ok := colByKey[key]
		if !ok {
			continue
		}
		op := r.Op.Get()
		if op == "" {
			op = filterOpContains
		}
		target := strings.TrimSpace(r.Value.Get())
		if filterOpNeedsValue(op) && target == "" {
			continue
		}
		var re *regexp.Regexp
		if op == filterOpRegex {
			compiled, err := regexp.Compile("(?i)" + target)
			if err != nil {
				continue
			}
			re = compiled
		}
		resolved = append(resolved, tableResolvedFilter[T]{col: col, op: op, target: target, re: re})
	}

	out := slices.Clone(rows)
	if len(resolved) > 0 {
		filtered := out[:0]
		for _, row := range out {
			pass := false
			if matchMode == "any" {
				for _, f := range resolved {
					if f.matches(row) {
						pass = true
						break
					}
				}
			} else {
				pass = true
				for _, f := range resolved {
					if !f.matches(row) {
						pass = false
						break
					}
				}
			}
			if pass {
				filtered = append(filtered, row)
			}
		}
		out = filtered
	}

	orders := q.orders.Get()
	if len(orders) > 0 && len(out) > 1 {
		sort.SliceStable(out, func(i, j int) bool {
			for _, o := range orders {
				col, ok := colByKey[o.Column]
				if !ok {
					continue
				}
				cmp := compareTableValues(col, out[i], out[j])
				if cmp == 0 {
					continue
				}
				if o.Descending {
					return cmp > 0
				}
				return cmp < 0
			}
			return false
		})
	}
	return out
}

// tableQueryControlsInline renders the compact "筛选" / "排序" buttons (with
// live active counts) used in table and card headers. label names the table
// in tooltips and popover semantics.
func tableQueryControlsInline(label string, q *tableQueryState, cols []tableToolColumn) {
	if q == nil {
		return
	}
	ui.WatchFunc(q.orders.Get, func(orders []ui.SortOrder, _ []ui.SortOrder) {
		q.syncRowsFromOrders(orders)
	}, slices.Equal)

	buttonStyle := func(active func() bool) s.Attr {
		return s.Of(
			smallBtn, s.Gap(space1), s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				if active() {
					return s.Of(
						s.Background(s.Palette.Accent.Alpha(0.12)),
						s.BorderColor(s.Palette.Accent.Alpha(0.45)),
						s.TextColor(s.Palette.Accent),
					)
				}
				return s.Attr{}
			}),
		)
	}

	filterBtn := ui.Button(func() string {
		if n := q.activeFilterCount(); n > 0 {
			return trf("筛选 (%d)", n)
		}
		return tr("筛选")
	}).Style(buttonStyle(func() bool { return q.activeFilterCount() > 0 })).
		Label(tr("筛选")).Tooltip(tr("多条件筛选当前表格") + " · " + label).
		OnClick(func() { q.openFilterPanel(cols) })
	ui.Popover(filterBtn, q.filterOpen, func(panel ui.Element) {
		panel.Style(s.Width(600), s.MaxWidth(700), s.Padding(space3)).Selectable()
		tableFilterPanel(q, cols)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End})

	sortBtn := ui.Button(func() string {
		if n := q.activeSortCount(); n > 0 {
			return trf("排序 (%d)", n)
		}
		return tr("排序")
	}).Style(buttonStyle(func() bool { return q.activeSortCount() > 0 })).
		Label(tr("排序")).Tooltip(tr("多列排序当前表格") + " · " + label).
		OnClick(func() { q.openSortPanel(cols) })
	ui.Popover(sortBtn, q.sortOpen, func(panel ui.Element) {
		panel.Style(s.Width(480), s.MaxWidth(600), s.Padding(space3)).Selectable()
		tableSortPanel(q, cols)
	}, ui.Placement{Side: ui.SideBottom, Align: s.End})
}

// tableRowToolbar renders the persistent controls row at the top-right of a
// full-height result table, with a left summary of active conditions.
func tableRowToolbar(label string, q *tableQueryState, cols []tableToolColumn, shown func() int, total func() int) {
	ui.Row().Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(space0, space2), s.MinHeight(34),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Text(func() string {
			nf := q.activeFilterCount()
			ns := q.activeSortCount()
			if nf == 0 && ns == 0 {
				return ""
			}
			return trf("筛选 %d 项 · 排序 %d 项 · 显示 %d / %d 行", nf, ns, shown(), total())
		}).Style(hintStyle, s.SingleLine(true))
		ui.Spacer()
		ui.Show(func() bool { return q.hasActiveQuery() }, func() {
			ui.Button(tr("清除筛选排序")).Style(ghostBtn).Label(tr("清除筛选排序")).
				Tooltip(tr("清除当前表格的全部筛选与排序") + " · " + label).
				OnClick(func() { q.clearAll() })
		})
		tableQueryControlsInline(label, q, cols)
	})
}

func tableFilterPanel(q *tableQueryState, cols []tableToolColumn) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("筛选条件")).Style(cardTitle)
			ui.Text(tr("多个条件可组合过滤，留空条件不会生效")).Style(tiny, muted)
			ui.Spacer()
			ui.Button(tr("清空筛选")).Style(ghostBtn).Label(tr("清空筛选")).
				Disabled(func() bool { return len(q.filterRows.Get()) == 0 }).
				OnClick(func() { q.clearFilters() })
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("条件组合")).Style(fieldLabelStyle)
			ui.SelectNamed(q.matchMode, []string{"all", "any"}, func(v string) string {
				if v == "any" {
					return tr("满足任一条件（OR）")
				}
				return tr("满足全部条件（AND）")
			}).Label(tr("筛选组合方式")).Style(s.Width(210))
			ui.Text(func() string {
				if n := q.activeFilterCount(); n > 0 {
					return trf("当前生效 %d 个条件", n)
				}
				return ""
			}).Style(tiny, muted)
		})
		ui.Show(func() bool { return len(q.filterRows.Get()) == 0 }, func() {
			ui.Text(tr("暂无筛选条件，点击“添加筛选条件”创建。")).Style(hintStyle)
		})
		ui.Column().Style(s.Gap(space1)).Children(func() {
			ui.For(q.filterRows, func(r *tableFilterRow) int { return r.id }, func(r *tableFilterRow) {
				tableFilterRowView(q, r, cols)
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Button(tr("添加筛选条件")).Style(smallBtn).Label(tr("添加筛选条件")).
				Disabled(len(cols) == 0).
				OnClick(func() { q.addFilterRow(cols) })
			ui.Text(tr("支持包含、等于、比较、正则与空值判断")).Style(tiny, muted)
		})
	})
}

func tableFilterRowLabel(base string, id int) string {
	if id == 0 {
		return base
	}
	return base + " " + strconv.Itoa(id+1)
}

func tableFilterRowView(q *tableQueryState, r *tableFilterRow, cols []tableToolColumn) {
	options := make([]string, 0, len(cols)+1)
	labels := make(map[string]string, len(cols))
	for _, c := range cols {
		options = append(options, c.Key)
		labels[c.Key] = c.Label
	}
	cur := r.Column.Peek()
	if cur != "" && !slices.Contains(options, cur) {
		options = append(options, cur)
		labels[cur] = cur
	}
	colLabel := tableFilterRowLabel(tr("筛选列"), r.id)
	opLabel := tableFilterRowLabel(tr("筛选运算符"), r.id)
	valueLabel := tableFilterRowLabel(tr("筛选值"), r.id)
	removeLabel := tableFilterRowLabel(tr("移除筛选条件"), r.id)

	ui.Row().Style(s.Align(s.Center), s.Gap(space1), s.Wrap(true)).Children(func() {
		ui.SelectNamed(r.Column, options, func(v string) string {
			if label, ok := labels[v]; ok && label != "" {
				return label
			}
			return v
		}).Label(colLabel).Style(s.Width(142))
		ui.SelectNamed(r.Op, tableFilterOperators, filterOperatorLabel).
			Label(opLabel).Style(s.Width(112))
		ui.Show(func() bool { return filterOpNeedsValue(r.Op.Get()) }, func() {
			ui.TextInput(r.Value).Placeholder(tr("筛选值")).Label(valueLabel).Style(s.Width(176))
		})
		ui.Button(tr("移除")).Style(ghostBtn).Label(removeLabel).
			OnClick(func() { q.removeFilterRow(r.id) })
	})
}

func tableSortPanel(q *tableQueryState, cols []tableToolColumn) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Text(tr("排序条件")).Style(cardTitle)
			ui.Text(tr("按从上到下的优先级依次排序")).Style(tiny, muted)
			ui.Spacer()
			ui.Button(tr("清空排序")).Style(ghostBtn).Label(tr("清空排序")).
				Disabled(func() bool { return len(q.orders.Get()) == 0 }).
				OnClick(func() { q.clearSorts() })
		})
		ui.Show(func() bool { return len(q.sortRows.Get()) == 0 }, func() {
			ui.Text(tr("暂无排序条件，点击“添加排序条件”创建。")).Style(hintStyle)
		})
		ui.Column().Style(s.Gap(space1)).Children(func() {
			ui.For(q.sortRows, func(r *tableSortRow) int { return r.id }, func(r *tableSortRow) {
				tableSortRowView(q, r, cols)
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
			ui.Button(tr("添加排序条件")).Style(smallBtn).Label(tr("添加排序条件")).
				Disabled(len(cols) == 0).
				OnClick(func() { q.addSortRow(cols) })
			ui.Text(tr("表头点击同样可快速排序，Shift 或 Cmd 点击可追加多列排序")).Style(tiny, muted)
		})
	})
}

func tableSortRowView(q *tableQueryState, r *tableSortRow, cols []tableToolColumn) {
	ui.Watch(r.Column.Get, func(v, prev string) {
		if v != prev {
			q.syncOrdersFromRows()
		}
	})
	ui.Watch(r.Desc.Get, func(v, prev bool) {
		if v != prev {
			q.syncOrdersFromRows()
		}
	})

	options := make([]string, 0, len(cols)+1)
	labels := make(map[string]string, len(cols))
	for _, c := range cols {
		options = append(options, c.Key)
		labels[c.Key] = c.Label
	}
	cur := r.Column.Peek()
	if cur != "" && !slices.Contains(options, cur) {
		options = append(options, cur)
		labels[cur] = cur
	}
	colLabel := tableSortRowLabel(tr("排序列"), r.id)
	ascLabel := tableSortRowLabel(tr("升序"), r.id)
	descLabel := tableSortRowLabel(tr("降序"), r.id)
	upLabel := tableSortRowLabel(tr("上移排序条件"), r.id)
	downLabel := tableSortRowLabel(tr("下移排序条件"), r.id)
	removeLabel := tableSortRowLabel(tr("移除排序条件"), r.id)

	directionStyle := func(desc bool) s.Attr {
		return s.Of(ghostBtn, s.Dynamic(func() s.Attr {
			if r.Desc.Get() == desc {
				return s.Of(
					s.Background(s.Palette.Accent.Alpha(0.12)),
					s.TextColor(s.Palette.Accent),
				)
			}
			return s.Attr{}
		}))
	}

	ui.Row().Style(s.Align(s.Center), s.Gap(space1), s.Wrap(true)).Children(func() {
		ui.SelectNamed(r.Column, options, func(v string) string {
			if label, ok := labels[v]; ok && label != "" {
				return label
			}
			return v
		}).Label(colLabel).Style(s.Width(170))
		ui.Button(tr("升序")).Style(directionStyle(false)).Label(ascLabel).
			OnClick(func() { r.Desc.Set(false) })
		ui.Button(tr("降序")).Style(directionStyle(true)).Label(descLabel).
			OnClick(func() { r.Desc.Set(true) })
		ui.Button(tr("上移")).Style(ghostBtn).Label(upLabel).
			Disabled(func() bool { return q.sortRowIndex(r.id) <= 0 }).
			OnClick(func() { q.moveSortRow(r.id, -1) })
		ui.Button(tr("下移")).Style(ghostBtn).Label(downLabel).
			Disabled(func() bool {
				idx := q.sortRowIndex(r.id)
				return idx < 0 || idx >= len(q.sortRows.Get())-1
			}).
			OnClick(func() { q.moveSortRow(r.id, 1) })
		ui.Button(tr("移除")).Style(ghostBtn).Label(removeLabel).
			OnClick(func() { q.removeSortRow(r.id) })
	})
}

func tableSortRowLabel(base string, id int) string {
	if id == 0 {
		return base
	}
	return base + " " + strconv.Itoa(id+1)
}
