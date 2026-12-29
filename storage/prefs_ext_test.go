// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package storage

import "testing"

func TestExtendedPreferencesPersistAndClamp(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	prefs, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if prefs.Preferences.EffectiveZoom() != DefaultZoom ||
		prefs.Preferences.EffectiveLogRetentionDays() != DefaultLogRetentionDays ||
		prefs.Preferences.BackgroundImage {
		t.Fatalf("defaults = %+v", prefs.Preferences)
	}
	p := prefs.Preferences
	p.Zoom = 1.25
	p.BackgroundImage = true
	p.LogRetentionDays = 14
	if err := s.SavePreferences(p); err != nil {
		t.Fatal(err)
	}
	loaded, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	got := loaded.Preferences
	if got.Zoom != 1.25 || !got.BackgroundImage || got.LogRetentionDays != 14 {
		t.Fatalf("extended preferences not persisted: %+v", got)
	}
	// Out-of-range values clamp for display/behavior.
	if (Preferences{Zoom: 0.1}).EffectiveZoom() != MinZoom ||
		(Preferences{Zoom: 9}).EffectiveZoom() != MaxZoom ||
		(Preferences{LogRetentionDays: -1}).EffectiveLogRetentionDays() != DefaultLogRetentionDays ||
		(Preferences{LogRetentionDays: 999}).EffectiveLogRetentionDays() != MaxLogRetentionDays {
		t.Fatalf("clamping broken: zoom=%v retention=%v",
			(Preferences{Zoom: 0.1}).EffectiveZoom(), (Preferences{LogRetentionDays: 999}).EffectiveLogRetentionDays())
	}
}
