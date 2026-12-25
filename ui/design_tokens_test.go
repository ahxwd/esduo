// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestDesignTokensAreUsedEverywhere guards the design system: views must not
// reintroduce raw font sizes (use the font* tokens through fs or a semantic
// title bundle) or off-grid positive gaps (use space0..space5 tokens). Only
// this file defines the token values; zero gaps (flush dividers) stay legal.
func TestDesignTokensAreUsedEverywhere(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	rawFont := regexp.MustCompile(`FontSize\([0-9]|FontSize\(fs\(\d`)
	rawFS := regexp.MustCompile(`\bfs\(\d`)
	rawGap := regexp.MustCompile(`s\.Gap\([1-9]`)
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "theme.go" || name == "fontscale.go" {
			continue
		}
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, re := range []*regexp.Regexp{rawFont, rawFS} {
				if re.MatchString(line) {
					t.Errorf("%s:%d uses a raw font size (%s); use a font* token or semantic title style",
						name, i+1, strings.TrimSpace(line))
				}
			}
			if rawGap.MatchString(line) {
				t.Errorf("%s:%d uses an off-grid Gap (%s); use space0..space5",
					name, i+1, strings.TrimSpace(line))
			}
		}
	}
}

func TestFontScaleSettingAffectsTextAndLayout(t *testing.T) {
	defer setFontScale(1)
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	prefs := st.Prefs.Peek()
	prefs.FontScale = 1.2
	st.Prefs.Set(prefs)

	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)
	tt.Frame()
	if got := fs(fontBody); got <= fontBody {
		t.Fatalf("fs(fontBody) = %v at 1.2 scale, want > %v", got, fontBody)
	}
	checkTesterClean(t, tt)

	prefs = st.Prefs.Peek()
	prefs.FontScale = 0.8
	st.Prefs.Set(prefs)
	setFontScale(0.8)
	tt.Frame()
	if got := fs(fontBody); got >= fontBody {
		t.Fatalf("fs(fontBody) = %v at 0.8 scale, want < %v", got, fontBody)
	}
}
