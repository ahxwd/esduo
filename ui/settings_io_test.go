// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"
	"testing"

	"mygo-esduo/storage"
)

// TestSettingsExportImportRoundTrip verifies that exported settings omit
// per-install state and secrets, and import back to the same preferences.
func TestSettingsExportImportRoundTrip(t *testing.T) {
	f := false
	orig := storage.Preferences{
		ActiveProfileID:  "conn-1",
		SidebarWidth:     300,
		SidebarCollapsed: true,
		Theme:            themeOneDarkProFlat,
		Language:         "en-US",
		DefaultSize:      200,
		AutoConnect:      true,
		DebugMode:        true,
		LastIndex:        map[string]string{"conn-1": "logs"},
		UpdateChannel:    "prerelease",
		AutoLockMinutes:  15,
		BiometricUnlock:  &f,
		FontFamily:       "mono",
		AppIcon:          "custom",
		WindowOpacity:    0.9,
	}
	data, err := exportSettingsJSON(orig, "2026-12-21T10:00:00Z")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	text := string(data)
	for _, secret := range []string{"conn-1", "app_lock", "password", "api_key", "update_token"} {
		if strings.Contains(text, secret) {
			t.Errorf("exported settings must not contain %q: %s", secret, text)
		}
	}
	if !strings.Contains(text, `"kind": "esduo-settings"`) {
		t.Errorf("export missing kind envelope: %s", text)
	}

	got, err := importSettingsJSON(data)
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if got.ActiveProfileID != "" || got.LastIndex != nil || got.SidebarWidth != 0 || got.SidebarCollapsed {
		t.Errorf("per-install state should not survive export: %+v", got)
	}
	if got.Theme != orig.Theme || got.Language != orig.Language || got.DefaultSize != 200 ||
		!got.AutoConnect || !got.DebugMode || got.UpdateChannel != "prerelease" ||
		got.AutoLockMinutes != 15 || got.EffectiveBiometricUnlock() ||
		got.FontFamily != "mono" || got.AppIcon != "custom" || got.WindowOpacity != 0.9 {
		t.Errorf("imported preferences differ: %+v", got)
	}
}

// TestImportSettingsAcceptsBarePreferences verifies a plain preferences object
// (without the app/kind envelope) is accepted too.
func TestImportSettingsAcceptsBarePreferences(t *testing.T) {
	got, err := importSettingsJSON([]byte(`{"theme":"github-light","default_size":500,"font_family":"serif"}`))
	if err != nil {
		t.Fatalf("import bare prefs: %v", err)
	}
	if got.Theme != themeGitHubLight || got.DefaultSize != 500 || got.FontFamily != "serif" {
		t.Errorf("bare prefs = %+v", got)
	}
}

// TestImportSettingsRejectsForeignKind verifies files exported by other apps
// are rejected instead of silently importing garbage.
func TestImportSettingsRejectsForeignKind(t *testing.T) {
	_, err := importSettingsJSON([]byte(`{"kind":"other-app","preferences":{"theme":"dark"}}`))
	if err == nil {
		t.Fatal("foreign settings kind should be rejected")
	}
	if !strings.Contains(err.Error(), "unsupported settings kind") {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := importSettingsJSON([]byte(`{"kind":"esduo-settings"}`)); err == nil {
		t.Error("envelope without preferences should be rejected")
	}
	if _, err := importSettingsJSON([]byte(`{not json`)); err == nil {
		t.Error("malformed JSON should be rejected")
	}
}
