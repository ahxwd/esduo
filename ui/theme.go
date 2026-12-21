// Package uiapp holds EsDuo's MyGo native UI views. The package is named
// uiapp so that it can import the toolkit's package ui without aliasing.
package uiapp

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// Design tokens: a compact 4/8/12/16 spacing scale and a 4/6/8 radius scale
// shared by every view.
const (
	space1 float32 = 4
	space2 float32 = 8
	space3 float32 = 12
	space4 float32 = 16

	radiusSm float32 = 4
	radiusMd float32 = 6
	radiusLg float32 = 8
)

var (
	fillCol = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical))

	sidebarBox = s.Of(
		s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
	)
	mainBox = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Vertical), s.Background(s.Palette.Background))

	sectionTitle    = s.Of(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.LetterSpacing(0.5))
	fieldLabelStyle = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
	hintStyle       = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	monoStyle       = s.Of(s.FontSize(12), s.LineHeight(1.65))

	topBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2),
		s.Padding(space1, space4), s.MinHeight(40),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	)
	tabBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(space1, space3), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)
	statusBar = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space3),
		s.Padding(0, space4), s.Height(26),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
	)

	cardCol = s.Of(
		s.Width(s.Fill), s.Direction(s.Vertical), s.Gap(space2),
		s.Padding(space3), s.Radius(radiusLg),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)
	tableBox = s.Of(
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(radiusMd),
		s.Background(s.Palette.Surface), s.Overflow(s.Clip),
	)
	insetBox = s.Of(
		s.Width(s.Fill), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	)

	muted = s.TextColor(s.Palette.TextMuted)
	small = s.FontSize(12)
	tiny  = s.FontSize(11)
	bold  = s.FontWeight(s.Semibold)

	rowSelected = s.Of(
		s.Background(s.Palette.SurfacePressed),
		s.BorderColor(s.Palette.BorderStrong.Alpha(0.55)),
		s.Hover(s.Background(s.Palette.SurfacePressed)),
	)

	clickRow = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(3, space2), s.Radius(radiusSm),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)

	smallBtn = s.Of(s.Padding(4, 10), s.FontSize(12), s.Radius(radiusMd), s.MinHeight(26), s.NoShrink(true))
	iconBtn  = s.Of(
		s.Padding(2, 6), s.FontSize(12), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(22),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	sidebarIconBtn = s.Of(
		s.Width(28), s.Height(28), s.MinWidth(28), s.MinHeight(28), s.Padding(0),
		s.FontSize(16), s.FontWeight(s.Medium), s.LineHeight(1), s.Radius(radiusMd),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
	)
	// compactActionBtn is the small inline action on a sidebar connection row
	// and header controls (folder / expand-all).
	compactActionBtn = s.Of(
		s.Padding(1, 5), s.FontSize(10), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(20),
		s.NoShrink(true), s.NoWrap(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfacePressed), s.TextColor(s.Palette.Text)),
	)
	// titleBarIconBtn is the compact icon-only button used in the window
	// title bar (settings, sidebar toggle).
	titleBarIconBtn = s.Of(
		s.Width(30), s.Height(28), s.MinWidth(30), s.MinHeight(28), s.Padding(0),
		s.Radius(radiusMd), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	ghostBtn = s.Of(
		s.Padding(3, 7), s.FontSize(11), s.Radius(radiusSm), s.MinWidth(0), s.MinHeight(22),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	)
	dangerBtn = s.Of(
		s.Padding(4, 10), s.FontSize(12), s.Radius(radiusMd), s.MinHeight(26), s.NoShrink(true),
		s.Background(s.Transparent), s.BorderWidth(0), s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Danger.Alpha(0.12)), s.TextColor(s.Palette.Danger)),
	)
	primaryDanger = s.Of(
		s.Padding(5, 14), s.FontSize(12), s.Radius(radiusMd), s.MinHeight(28),
		s.Background(s.Palette.Danger), s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.Danger)),
	)

	tabChip = s.Of(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
		s.Padding(4, 10), s.Radius(radiusMd),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
	tabChipActive = s.Of(
		s.Background(s.Palette.Accent.Alpha(0.12)),
		s.BorderColor(s.Palette.Accent.Alpha(0.45)),
		s.TextColor(s.Palette.Accent),
	)
)

func field(label string, hint string, control func()) {
	ui.Column().Style(s.Gap(space1)).Children(func() {
		ui.Text(label).Style(fieldLabelStyle)
		control()
		if hint != "" {
			ui.Text(hint).Style(hintStyle)
		}
	})
}

func kvRow(label, value string) {
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(10)).Children(func() {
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
			ui.Text(text).Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.LineHeight(1.5))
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

func statusDot(status func() string) {
	ui.Box().Style(
		s.Width(8), s.Height(8), s.NoShrink(true), s.Radius(4),
		s.Dynamic(func() s.Attr {
			switch status() {
			case "connected":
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
	pill(envLabel(p.Env), envTone(p.Env))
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

// readOnlyBadge renders the read-only lock pill.
func readOnlyBadge() {
	pill(tr("只读"), "warning")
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

// fs returns a font size for the given base size. EsDuo keeps a fixed scale;
// the helper mirrors the shared style helpers used by ported views.
func fs(base float32) float32 { return base }

func itoa(n int) string { return strconv.Itoa(n) }
