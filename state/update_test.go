// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import "testing"

func TestSetUpdateMirrorPersists(t *testing.T) {
	st := newLockTestState(t)
	st.SetUpdateMirror(nil, "  https://gh-proxy.com/  ")
	if got := st.Prefs.Peek().UpdateMirror; got != "https://gh-proxy.com/" {
		t.Fatalf("mirror = %q, want trimmed prefix mirror", got)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Preferences.UpdateMirror; got != "https://gh-proxy.com/" {
		t.Fatalf("persisted mirror = %q, want https://gh-proxy.com/", got)
	}
	// Clearing the mirror persists an empty value (direct GitHub download).
	st.SetUpdateMirror(nil, "")
	loaded, err = st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Preferences.UpdateMirror != "" {
		t.Fatalf("cleared mirror = %q, want empty", loaded.Preferences.UpdateMirror)
	}
}
