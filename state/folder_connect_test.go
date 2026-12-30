// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

func TestConnectFolderDeepConnectionsAndDisconnect(t *testing.T) {
	srvA, _ := mockCluster(t, "A")
	srvB, _ := mockCluster(t, "B")
	mk := func(id, name, url, folder string) es.Profile {
		p := es.NewProfile()
		p.ID, p.Name, p.URLs, p.AuthMode = id, name, url, es.AuthNone
		p.Folder = folder
		p.Normalize()
		return p
	}
	pA := mk("fc-a", "批量连接A", srvA.URL, "批量")
	pB := mk("fc-b", "批量连接B", srvB.URL, "批量/支付")
	pC := mk("fc-c", "外部连接C", "http://127.0.0.1:1", "外部")
	st := newLockTestState(t)
	st.Profiles.Set([]es.Profile{pA, pB, pC})
	if err := st.Store.SaveProfiles(st.Profiles.Peek()); err != nil {
		t.Fatal(err)
	}
	if got := len(st.FolderProfiles("批量")); got != 2 {
		t.Fatalf("FolderProfiles(批量) = %d, want 2 (deep)", got)
	}

	tt := ui.NewTester(func() {
		ui.Button("batch").OnClick(func() { st.ConnectFolder(ui.Current(), "批量") })
	}, 300, 120)
	t.Cleanup(tt.Close)
	if err := tt.Click("batch"); err != nil {
		t.Fatalf("click batch: %v", err)
	}
	if _, ok := st.FolderStates.Peek()["批量"]; !ok {
		t.Fatalf("folder progress not published: %+v", st.FolderStates.Peek())
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		tt.Frame()
		if st.ConnStateOf(pA.ID).Status == StatusConnected && st.ConnStateOf(pB.ID).Status == StatusConnected {
			break
		}
		tt.Advance(20 * time.Millisecond)
		time.Sleep(5 * time.Millisecond)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if !st.waitFolderConnect(ctx, "批量") {
		t.Fatal("folder batch connect did not finish")
	}
	for _, p := range []es.Profile{pA, pB} {
		if got := st.ConnStateOf(p.ID).Status; got != StatusConnected {
			t.Errorf("profile %s status = %s, want connected", p.Name, got)
		}
	}
	if got := st.ConnStateOf(pC.ID).Status; got != StatusIdle {
		t.Errorf("unrelated profile status = %s, want idle", got)
	}
	if got := st.DisconnectFolder(nil, "批量"); got != 2 {
		t.Fatalf("DisconnectFolder = %d, want 2", got)
	}
	for _, p := range []es.Profile{pA, pB} {
		if got := st.ConnStateOf(p.ID).Status; got != StatusIdle {
			t.Errorf("profile %s status after folder disconnect = %s, want idle", p.Name, got)
		}
		if _, ok := st.Profile(p.ID); !ok {
			t.Errorf("saved profile %s should remain after folder disconnect", p.Name)
		}
	}
	if got := st.DisconnectFolder(nil, "批量"); got != 0 {
		t.Errorf("second DisconnectFolder = %d, want 0", got)
	}
}
