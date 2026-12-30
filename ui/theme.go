// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

// Package uiapp holds EsDuo's MyGo native UI views. The package is named
// uiapp so that it can import the toolkit's package ui without aliasing.
package uiapp

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// sidebarDivider is the single remaining pane divider: a very light
// hairline that fades out smoothly at the top and bottom. It uses the active
// theme's Border token, so every theme gets its own subtle tint.
var sidebarDivider = ui.LinearGradient{
	Angle: 180,
	Stops: []ui.GradientStop{
		{Color: s.Palette.Border.Alpha(0), At: 0},
		{Color: s.Palette.Border.Alpha(0.42), At: 0.08},
		{Color: s.Palette.Border.Alpha(0.42), At: 0.92},
		{Color: s.Palette.Border.Alpha(0), At: 1},
	},
}

// Design tokens. Layout spacing sits on a 4-point grid (space0 is the only
// hairline step), radii follow a 4/6/8 scale and controls share one 28px row
// height; the surface/border bundles below build the hierarchy from quiet
// canvas (Background) to raised card (Surface) to interactive feedback
// (SurfaceHover / SurfacePressed).
const (
	space0 float32 = 2
	space1 float32 = 4
	space2 float32 = 8
	space3 float32 = 12
	space4 float32 = 16
	space5 float32 = 24

	radiusSm float32 = 4
	radiusMd float32 = 6
	radiusLg float32 = 8

	// Control metrics shared across the chrome, sidebar, toolbars and cards.
	rowHeight     float32 = 28 // buttons, card header rows, top-level list rows
	treeRowHeight float32 = 24 // nested sidebar tree rows (dense lists)
	iconSm        float32 = 12
	iconMd        float32 = 14
	iconLg        float32 = 16
)

// Typography scale (DIP at 1.0 font scale). Every explicit font size goes
// through fs with one of these tokens; a regression test rejects raw numeric
// sizes outside this file so views cannot drift into ad-hoc sizes again.
const (
	fontCaption float32 = 12 // hints, labels, badges, table headers
	fontBody    float32 = 13 // body copy, table cells, controls
	fontSection float32 = 13 // card and section titles
	fontTitle   float32 = 16 // page / dialog titles, KPI values
	fontHero    float32 = 22 // empty-state brand, lock screen
)

// Shared style bundles. Later attributes win, so these compose by listing.
// rebuildStyles fills them in and runs again whenever the font size setting
// changes, so every font size is multiplied by fs.
var (
	fillCol = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical))

	sidebarBox       s.Attr
	mainBox          s.Attr
	topBar           s.Attr
	statusBar        s.Attr
	tabBar           s.Attr
	cardCol          s.Attr
	tableBox         s.Attr
	insetBox         s.Attr
	sectionTitle     s.Attr
	fieldLabelStyle  s.Attr
	hintStyle        s.Attr
	monoStyle        s.Attr
	pageTitle        s.Attr
	cardTitle        s.Attr
	heroTitle        s.Attr
	muted            s.Attr
	small            s.Attr
	tiny             s.Attr
	bold             s.Attr
	rowSelected      s.Attr
	clickRow         s.Attr
	smallBtn         s.Attr
	iconBtn          s.Attr
	sidebarIconBtn   s.Attr
	compactActionBtn s.Attr
	titleBarIconBtn  s.Attr
	ghostBtn         s.Attr
	dangerBtn        s.Attr
	primaryDanger    s.Attr
	tabChip          s.Attr
	tabChipActive    s.Attr
	statusAnchorBtn  s.Attr
	letterStripBtn   s.Attr
)

func init() { rebuildStyles() }

// rebuildStyles recomputes the shared style bundles with the active font
// scale. It runs at package init and whenever the font size preference
// changes.
func rebuildStyles() {
	sidebarBox = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Transparent),
		ui.BorderGradient(sidebarDivider),
	)
	mainBox = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(s.Palette.Background))

	sectionTitle = s.Of(s.FontSize(fs(fontCaption)), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.LetterSpacing(0.5))
	fieldLabelStyle = s.Of(s.FontSize(fs(fontCaption)), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	hintStyle = s.Of(s.FontSize(fs(fontCaption)), s.TextColor(s.Palette.TextMuted))
	monoStyle = s.Of(s.FontSize(fs(fontBody)), s.LineHeight(1.65))
	pageTitle = s.Of(s.FontSize(fs(fontTitle)), s.FontWeight(s.Bold))
	cardTitle = s.Of(s.FontSize(fs(fontSection)), s.FontWeight(s.Bold))
	heroTitle = s.Of(s.FontSize(fs(fontHero)), s.FontWeight(s.Bold))

	topBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2),
		s.Padding(space1, space4), s.MinHeight(40),
		s.Background(s.Palette.Background),
	)
	tabBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(space1, space3),
		s.Background(s.Palette.Surface),
	)
	statusBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2),
		s.Padding(0, space2, 0, space3), s.Height(statusBarHeight),
		s.Background(s.Palette.Surface),
	)

	cardCol = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(space2),
		s.Padding(space3), s.Radius(radiusLg),
		s.Background(s.Palette.Surface),
	)
	tableBox = s.Of(
		s.Radius(radiusMd),
		s.Background(s.Palette.Surface), s.Overflow(s.Clip),
	)
	insetBox = s.Of(
		s.Width(s.Fill), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Background),
	)

	muted = s.TextColor(s.Palette.TextMuted)
	small = s.FontSize(fs(fontBody))
	tiny = s.FontSize(fs(fontCaption))
	bold = s.FontWeight(s.Semibold)

	rowSelected = s.Of(
		s.Background(s.Palette.SurfacePressed),
		s.BorderColor(s.Palette.BorderStrong.Alpha(0.55)),
		s.Hover(s.Background(s.Palette.SurfacePressed)),
	)

	clickRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(space0, space2), s.Radius(radiusSm),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)

	smallBtn = s.Of(s.Padding(space1, 10), s.FontSize(fs(fontBody)), s.Radius(radiusMd), s.MinHeight(rowHeight), s.NoShrink(true))
	iconBtn = s.Of(
		s.Padding(space0, 6), s.FontSize(fs(fontBody)), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(treeRowHeight),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	sidebarIconBtn = s.Of(
		s.Width(rowHeight), s.Height(rowHeight), s.MinWidth(rowHeight), s.MinHeight(rowHeight), s.Padding(0),
		s.FontSize(fs(fontTitle)), s.FontWeight(s.Medium), s.LineHeight(1), s.Radius(radiusMd),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
	)
	// compactActionBtn is the small inline action on a sidebar connection row
	// and header controls (folder / expand-all).
	compactActionBtn = s.Of(
		s.Padding(space0, space1), s.FontSize(fs(fontCaption)), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(20),
		s.NoShrink(true), s.NoWrap(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
	)
	// titleBarIconBtn is the compact icon-only button used in the window
	// title bar (new connection, sidebar toggle).
	titleBarIconBtn = s.Of(
		s.Width(rowHeight), s.Height(rowHeight), s.MinWidth(rowHeight), s.MinHeight(rowHeight), s.Padding(0),
		s.Radius(radiusMd), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	ghostBtn = s.Of(
		s.Padding(space0, space1+space0), s.FontSize(fs(fontCaption)), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(treeRowHeight),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	dangerBtn = s.Of(
		s.Padding(space1, 10), s.FontSize(fs(fontBody)), s.Radius(radiusMd), s.MinHeight(rowHeight), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)),
	)
	primaryDanger = s.Of(
		s.Padding(space1, 14), s.FontSize(fs(fontBody)), s.Radius(radiusMd), s.MinHeight(rowHeight),
		s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.Danger)),
	)

	tabChip = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(space0, 10), s.Radius(radiusMd),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	tabChipActive = s.Of(
		s.Background(s.Palette.Accent.Alpha(0.12)),
		s.BorderColor(s.Palette.Accent.Alpha(0.45)),
		s.TextColor(s.Palette.Accent),
	)
	// letterStripBtn is a compact anchor letter on the sidebar's letter
	// strips: clicking one centers that letter's first row in the viewport.
	letterStripBtn = s.Of(
		s.Padding(space0, space1), s.MinHeight(20), s.Radius(radiusSm),
		s.FontSize(fs(fontCaption)), s.LineHeight(1), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	// statusAnchorBtn is the compact icon button in the status bar's fixed
	// right anchor group (all tabs, notifications, settings, lock).
	statusAnchorBtn = s.Of(
		s.Width(26), s.Height(26), s.MinWidth(26), s.MinHeight(26), s.Padding(0),
		s.Radius(radiusSm), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
}

// visibleHintRunes is the longest helper sentence still shown inline. Longer
// explanations fold into the label's tooltip so forms read as label + control
// while the full rationale stays one hover away.
const visibleHintRunes = 28

// labelledText renders a form/settings label. A hint longer than
// visibleHintRunes is attached as its tooltip instead of printing a paragraph.
func labelledText(label, hint string, style s.Attr) {
	if hint != "" && utf8.RuneCountInString(hint) > visibleHintRunes {
		ui.Text(label).Style(style).Tooltip(hint)
		return
	}
	ui.Text(label).Style(style)
}

// inlineHint prints a hint line only when it is short enough to stay a phrase.
func inlineHint(hint string, attrs ...s.Attr) {
	if hint == "" || utf8.RuneCountInString(hint) > visibleHintRunes {
		return
	}
	ui.Text(hint).Style(append([]s.Attr{hintStyle}, attrs...)...)
}

// field wraps a label, control and optional hint in a column. Long hints live
// in the label tooltip; only short ones print below the control.
func field(label string, hint string, control func()) {
	ui.Column().Style(s.Gap(space1)).Children(func() {
		labelledText(label, hint, fieldLabelStyle)
		control()
		inlineHint(hint)
	})
}

func kvRow(label, value string) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(space2)).Selectable().Children(func() {
		ui.Text(label).Style(s.Width(110), s.NoShrink(true), hintStyle)
		ui.Text(value).Style(s.Grow(1), small)
	})
}

func hDivider() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
}

func errorBanner(text func() string) {
	ui.Show(func() bool { return text() != "" }, func() {
		ui.Box().Style(
			s.Width(s.Fill), s.Padding(space2, space3), s.Radius(radiusMd),
			s.Background(s.Palette.Danger.Alpha(0.10)),
			s.BorderWidth(1), s.BorderColor(s.Palette.Danger.Alpha(0.35)),
		).Children(func() {
			ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.LineHeight(1.5)).Selectable()
		})
	})
}

func toneColor(tone string) s.Color {
	switch tone {
	case "accent":
		return s.Palette.Accent
	case "success":
		return s.Palette.Success
	case "danger":
		return s.Palette.Danger
	case "warning":
		return s.Palette.Warning
	default:
		return s.Palette.BorderStrong
	}
}

func toneDot(tone string) {
	ui.Box().Style(
		s.Width(6), s.Height(6), s.NoShrink(true), s.Radius(3),
		s.Background(toneColor(tone)),
	)
}

func statusDot(status func() string) { statusDotEnv(status, nil) }

// statusDotEnv draws the connection status dot. When a connection is live and
// envHex returns a warning colour, the dot folds the environment colour into
// itself so a row shows one status dot instead of a status dot plus a separate
// environment swatch.
func statusDotEnv(status func() string, envHex func() string) {
	ui.Box().Style(
		s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(4),
		s.Dynamic(func() s.Attr {
			switch status() {
			case "connected":
				if envHex != nil {
					if hex := envHex(); hex != "" {
						return s.Background(s.Hex(hex))
					}
				}
				return s.Background(s.Palette.Success)
			case "connecting":
				return s.Background(s.Palette.Warning)
			case "error":
				return s.Background(s.Palette.Danger)
			default:
				return s.Background(s.Palette.BorderStrong)
			}
		}),
	)
}

func pill(text string, tone string) {
	base := s.Of(s.Padding(1, 6), s.Radius(radiusSm), s.FontSize(10), s.FontWeight(s.Medium), s.NoWrap(true),
		s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted))
	switch tone {
	case "accent":
		base = s.Of(base, s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	case "success":
		base = s.Of(base, s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success))
	case "danger":
		base = s.Of(base, s.Background(s.Palette.Danger.Alpha(0.14)), s.TextColor(s.Palette.Danger))
	case "warning":
		base = s.Of(base, s.Background(s.Palette.Warning.Alpha(0.16)), s.TextColor(s.Palette.Warning))
	}
	ui.Text(text).Style(base)
}

// envLabel returns the short display label of a connection environment.
func envLabel(env string) string {
	switch es.NormalizeEnv(env) {
	case es.EnvProd:
		return tr("生产")
	case es.EnvStaging:
		return tr("预发")
	case es.EnvTest:
		return tr("测试")
	default:
		return tr("开发")
	}
}

// envTone maps an environment to the restrained badge tone.
func envTone(env string) string {
	switch es.NormalizeEnv(env) {
	case es.EnvProd:
		return "danger"
	case es.EnvStaging:
		return "warning"
	case es.EnvTest:
		return "accent"
	default:
		return ""
	}
}

// envBadge renders the environment tag pill of a connection.
func envBadge(p es.Profile) {
	compactPill(envLabel(p.Env), envTone(p.Env))
}

// envColorLabel returns the localized label of a top-border warning color.
func envColorLabel(v string) string {
	switch es.NormalizeEnvColor(v) {
	case "red":
		return tr("红色警戒")
	case "orange":
		return tr("橙色警戒")
	case "yellow":
		return tr("黄色提醒")
	case "green":
		return tr("绿色安全")
	case "blue":
		return tr("蓝色标识")
	case "purple":
		return tr("紫色标识")
	case "gray":
		return tr("灰色标识")
	default:
		return tr("跟随环境默认")
	}
}

// envColorDot renders a small swatch of the connection's effective top-border
// color (or nothing when no color applies).
func envColorDot(p es.Profile) {
	hex := p.EffectiveEnvColorHex()
	if hex == "" {
		return
	}
	ui.Box().Style(
		s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(4),
		s.Background(s.Hex(hex)),
	)
}

// compactPill is the tighter sidebar badge variant with smaller horizontal
// padding, used for environment and access-mode tags.
func compactPill(text, tone string) {
	base := s.Of(s.Padding(0, space1), s.Radius(radiusSm), s.FontSize(fs(fontCaption)), s.FontWeight(s.Medium), s.NoWrap(true),
		s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.TextMuted))
	switch tone {
	case "accent":
		base = s.Of(base, s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	case "success":
		base = s.Of(base, s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.Success))
	case "danger":
		base = s.Of(base, s.Background(s.Palette.Danger.Alpha(0.14)), s.TextColor(s.Palette.Danger))
	case "warning":
		base = s.Of(base, s.Background(s.Palette.Warning.Alpha(0.16)), s.TextColor(s.Palette.Warning))
	}
	ui.Text(text).Style(base)
}

// readOnlyBadge renders the read-only lock pill.
func readOnlyBadge() {
	compactPill(tr("只读"), "warning")
}

// writableBadge renders the neutral write-access pill shown for connections
// without read-only protection. Danger red stays reserved for production and
// destructive actions instead of competing with this routine state badge.
func writableBadge() {
	compactPill(tr("可写"), "")
}

// healthTone maps an Elasticsearch cluster health color to a pill tone.
func healthTone(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "green":
		return "success"
	case "yellow":
		return "warning"
	case "red":
		return "danger"
	default:
		return ""
	}
}

func healthLabel(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "green":
		return "GREEN"
	case "yellow":
		return "YELLOW"
	case "red":
		return "RED"
	default:
		return strings.ToUpper(strings.TrimSpace(status))
	}
}

// indexHealthTone maps an index / shard health color to a pill tone.
func indexHealthTone(status string) string { return healthTone(status) }

func formatExact(n int64) string { return es.FormatCount(n) }

func formatBytes(n int64) string { return es.FormatBytes(n) }

func atoiDefault(sv string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(sv))
	if err != nil {
		return def
	}
	return n
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "esduo"
	}
	repl := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_", " ", "_")
	return repl.Replace(name)
}

func percent(used, total int64) string {
	if total <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", float64(used)*100/float64(total))
}

func itoa(n int) string { return strconv.Itoa(n) }

// sidebarScrollbarTrackWidth is the width of the sidebar tree's scrollbar and
// right-edge shortcut strip. The wider track is easier to grab and makes
// right-clicking the shortcut strip reliable without blocking left drags.
const sidebarScrollbarTrackWidth float32 = 14

// sidebarScrollbarStyle returns the sidebar tree's scrollbar look: a wide
// VS Code-style thumb that stays visible while the tree can scroll.
func sidebarScrollbarStyle() ui.ScrollbarStyle {
	thumb := s.Palette.Scrollbar
	return ui.ScrollbarStyle{
		TrackWidth: sidebarScrollbarTrackWidth, ThumbWidth: 10, Radius: 5, MinLength: 40,
		Track:  thumb.Alpha(0.12),
		Thumb:  thumb.Alpha(0.75),
		Hover:  thumb,
		Active: thumb,
	}
}
