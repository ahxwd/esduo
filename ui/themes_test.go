// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/i18n"
)

func TestThemeModesAndLabels(t *testing.T) {
	want := []string{themeSystem, themeLight, themeDark}
	if len(themeModes) != len(want) {
		t.Fatalf("themeModes = %v, want exactly %v", themeModes, want)
	}
	for i, key := range want {
		if themeModes[i] != key {
			t.Fatalf("themeModes = %v, want %v", themeModes, want)
		}
		if got := themeIndex(key); got != i {
			t.Errorf("themeIndex(%q) = %d, want %d", key, got, i)
		}
		if label := themeLabel(key); label == "" {
			t.Errorf("themeLabel(%q) is empty", key)
		}
	}
	if themeLabel(themeSystem) != "跟随系统" || themeLabel(themeLight) != "浅色" || themeLabel(themeDark) != "深色" {
		t.Errorf("unexpected labels: %q %q %q", themeLabel(themeSystem), themeLabel(themeLight), themeLabel(themeDark))
	}
	// Unknown, empty and legacy theme keys fall back to follow-system.
	for _, key := range []string{"", "no-such-theme", "one-dark-pro-flat", "nord"} {
		if got := themeIndex(key); got != 0 {
			t.Errorf("themeIndex(%q) = %d, want 0 (system)", key, got)
		}
		if got := ThemeSourceFor(key); got != "system" {
			t.Errorf("ThemeSourceFor(%q) = %q, want system", key, got)
		}
	}
}

func TestAppThemePalettes(t *testing.T) {
	cases := []struct {
		key     string
		dark    bool
		bg      string
		surface string
		text    string
		accent  string
	}{
		{themeLight, false, "#f8f9fb", "#f8f9fb", "#1f242c", "#007acc"},
		{themeDark, true, "#17191a", "#17191a", "#d3d7d6", "#789098"},
	}
	for _, tc := range cases {
		th := customTheme(tc.key)
		if th == nil {
			t.Fatalf("customTheme(%q) = nil", tc.key)
		}
		if th != customTheme(tc.key) {
			t.Errorf("customTheme(%q) returns a new pointer each call", tc.key)
		}
		if th.Dark != tc.dark {
			t.Errorf("%s Dark = %v, want %v", tc.key, th.Dark, tc.dark)
		}
		if th.Background != s.Hex(tc.bg) {
			t.Errorf("%s Background = %v, want %s", tc.key, th.Background, tc.bg)
		}
		if th.Surface != s.Hex(tc.surface) {
			t.Errorf("%s Surface = %v, want %s", tc.key, th.Surface, tc.surface)
		}
		if th.Surface != th.Background {
			t.Errorf("%s Surface = %v, want unified Background %v", tc.key, th.Surface, th.Background)
		}
		if th.Text != s.Hex(tc.text) {
			t.Errorf("%s Text = %v, want %s", tc.key, th.Text, tc.text)
		}
		if th.Accent != s.Hex(tc.accent) {
			t.Errorf("%s Accent = %v, want %s", tc.key, th.Accent, tc.accent)
		}
		if th.FontSize <= 0 || th.Radius <= 0 || th.FocusRingWidth <= 0 {
			t.Errorf("%s lost inherited metrics: %+v", tc.key, th)
		}
		for name, c := range map[string]s.Color{
			"SurfaceHover": th.SurfaceHover, "SurfacePressed": th.SurfacePressed, "Border": th.Border,
			"BorderStrong": th.BorderStrong, "TextMuted": th.TextMuted, "AccentHover": th.AccentHover,
			"AccentPressed": th.AccentPressed, "AccentText": th.AccentText, "Danger": th.Danger,
			"Warning": th.Warning, "Success": th.Success, "Selection": th.Selection, "Focus": th.Focus,
			"Scrollbar": th.Scrollbar, "Inverse": th.Inverse, "InverseText": th.InverseText,
		} {
			if !c.IsSet() {
				t.Errorf("%s token %s is unset", tc.key, name)
			}
		}
	}
	// Follow-system hands control to the OS appearance instead of a single
	// fixed custom palette.
	if customTheme(themeSystem) != nil {
		t.Error("customTheme(system) should be nil so the window follows the OS")
	}
}

func TestThemeSourceFor(t *testing.T) {
	want := map[string]string{
		themeSystem: "system",
		themeLight:  "light",
		themeDark:   "dark",
		"unknown":   "system",
	}
	for key, src := range want {
		if got := string(ThemeSourceFor(key)); got != src {
			t.Errorf("ThemeSourceFor(%q) = %q, want %q", key, got, src)
		}
	}
}

// sidebarPixel samples the sidebar surface, which is painted with the
// window theme's Surface token.
func sidebarPixel(tt *ui.Tester) color.RGBA {
	img := tt.Image()
	return img.RGBAAt(6, img.Bounds().Dy()/2)
}

// waitForTheme pumps frames until cond holds or the deadline passes.
func waitForTheme(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		tt.Frame()
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		tt.Advance(20 * time.Millisecond)
		time.Sleep(10 * time.Millisecond)
	}
}

func checkTesterClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
	if u := tt.OwnedWrites(); len(u) > 0 {
		t.Errorf("signals written while a binding ran: %v", u)
	}
}

func TestSettingsSelectTheme(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(func() {
		i18n.Set(i18n.LanguageChinese)
		tt.Close()
	})

	// The default follow-system theme resolves to the app light palette.
	if got := sidebarPixel(tt); got != (color.RGBA{0xf8, 0xf9, 0xfb, 0xff}) {
		t.Errorf("default sidebar pixel = %v, want #f8f9fb", got)
	}

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, label := range []string{"主题：跟随系统", "主题：浅色", "主题：深色"} {
		if !tt.HasText(label) {
			t.Fatalf("theme option %q missing; texts=%q", label, tt.Texts())
		}
	}
	for _, gone := range []string{"One Dark Pro Flat", "GitHub Light", "Nord", "Dracula", "Catppuccin Mocha"} {
		if tt.HasText(gone) {
			t.Errorf("removed theme %q still listed", gone)
		}
	}
	if err := tt.Click("主题：深色"); err != nil {
		t.Fatalf("choose dark: %v (texts=%q)", err, tt.Texts())
	}
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v (texts=%q)", err, tt.Texts())
	}
	waitForTheme(t, tt, "dark theme applied", func() bool {
		return sidebarPixel(tt) == (color.RGBA{0x17, 0x19, 0x1a, 0xff})
	})
	if got := st.Prefs.Peek().Theme; got != themeDark {
		t.Errorf("saved theme = %q, want %q", got, themeDark)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Preferences.Theme; got != themeDark {
		t.Errorf("persisted theme = %q, want %q", got, themeDark)
	}

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("主题：浅色"); err != nil {
		t.Fatalf("choose light: %v (texts=%q)", err, tt.Texts())
	}
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v (texts=%q)", err, tt.Texts())
	}
	waitForTheme(t, tt, "light theme applied", func() bool {
		return sidebarPixel(tt) == (color.RGBA{0xf8, 0xf9, 0xfb, 0xff}) && st.Prefs.Peek().Theme == themeLight
	})
	checkTesterClean(t, tt)
}

func TestRootRestoresSelectedTheme(t *testing.T) {
	st := newTestState(t)
	prefs := st.Prefs.Peek()
	prefs.Theme = themeDark
	st.Prefs.Set(prefs)

	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)
	if got := sidebarPixel(tt); got != (color.RGBA{0x17, 0x19, 0x1a, 0xff}) {
		t.Errorf("restored dark sidebar pixel = %v, want #17191a", got)
	}
	checkTesterClean(t, tt)
}

// TestSettingsShowsOnlyThreeThemes verifies the picker offers exactly the
// follow-system, light and dark cards.
func TestSettingsShowsOnlyThreeThemes(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 920)
	t.Cleanup(func() {
		i18n.Set(i18n.LanguageChinese)
		tt.Close()
	})
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, label := range []string{"主题：跟随系统", "主题：浅色", "主题：深色"} {
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing theme card %q; texts=%q", label, tt.Texts())
		}
	}
	if _, ok := tt.Find("主题：One Dark Pro Flat"); ok {
		t.Error("removed custom theme card is still shown")
	}
	checkTesterClean(t, tt)
}

// TestStatusBarOneClickThemeToggle verifies the bottom status bar flips
// directly between light and dark and persists the choice.
func TestStatusBarOneClickThemeToggle(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)
	tt.Frame()
	if got := sidebarPixel(tt); got != (color.RGBA{0xf8, 0xf9, 0xfb, 0xff}) {
		t.Fatalf("initial sidebar pixel = %v, want light surface", got)
	}
	if err := tt.Click("切换浅色或深色模式"); err != nil {
		t.Fatalf("toggle to dark: %v (texts=%q)", err, tt.Texts())
	}
	waitForTheme(t, tt, "dark theme applied", func() bool {
		return sidebarPixel(tt) == (color.RGBA{0x17, 0x19, 0x1a, 0xff}) && st.Prefs.Peek().Theme == themeDark
	})
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Preferences.Theme != themeDark {
		t.Errorf("persisted theme = %q, want dark", loaded.Preferences.Theme)
	}
	if err := tt.Click("切换浅色或深色模式"); err != nil {
		t.Fatalf("toggle to light: %v (texts=%q)", err, tt.Texts())
	}
	waitForTheme(t, tt, "light theme applied", func() bool {
		return sidebarPixel(tt) == (color.RGBA{0xf8, 0xf9, 0xfb, 0xff}) && st.Prefs.Peek().Theme == themeLight
	})
	checkTesterClean(t, tt)
}
