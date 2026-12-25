// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
	"mygo-esduo/state"
)

// TestTwoConnectedClustersUISwitchIsolation connects two profiles at once and
// opens an overview tab for each, both exposing the same index name. Switching
// active profile/tab must show only that cluster's snapshot with no bleed.
func TestTwoConnectedClustersUISwitchIsolation(t *testing.T) {
	st := newTestState(t)
	pA := sampleProfile()
	pA.ID, pA.Name, pA.URLs = "pA", "ConnA", "http://127.0.0.1:9201"
	pA.AuthMode = es.AuthNone
	pA.Normalize()
	pB := sampleProfile()
	pB.ID, pB.Name, pB.URLs = "pB", "ConnB", "http://127.0.0.1:9202"
	pB.AuthMode = es.AuthNone
	pB.Normalize()
	if err := st.Store.SaveProfiles([]es.Profile{pA, pB}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{pA, pB})
	st.ActiveProfileID.Set(pA.ID)
	prefs := st.Prefs.Peek()
	prefs.ActiveProfileID = pA.ID
	st.Prefs.Set(prefs)

	for _, tc := range []struct {
		p       es.Profile
		cluster string
		docs    int64
	}{
		{pA, "cluster-A", 111},
		{pB, "cluster-B", 222},
	} {
		markConnected(st, tc.p.ID)
		rt := st.Runtime(tc.p.ID)
		ov := *rt.Overview.Peek()
		ov.Health.ClusterName = tc.cluster
		ov.Indices = []es.IndexSummary{{
			Name: "logs-a", Health: "green", Status: "open", Pri: 1, Rep: 1,
			DocsCount: tc.docs, StoreSizeBytes: 1024, Aliases: []string{tc.cluster},
		}}
		ov.Nodes = []es.NodeInfo{{
			ID: "n-" + tc.cluster, Name: "node-" + tc.cluster,
			Roles: []string{"master", "data"}, Master: true,
		}}
		rt.Overview.Set(&ov)
		rt.Health.Set(&ov.Health)
	}
	// markConnected replaces the connection-state map, so seed both at once.
	st.ConnStates.Set(map[string]state.ConnState{
		pA.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "cluster-A", Nodes: 1, Indices: 1},
		pB.ID: {Status: state.StatusConnected, Message: "已连接", ClusterName: "cluster-B", Nodes: 1, Indices: 1},
	})
	st.ActiveProfileID.Set(pA.ID)

	tt := ui.NewTester(func() { Root(st) }, 1440, 1000)
	t.Cleanup(tt.Close)
	tt.Frame()
	// Collapse the sidebar so its per-connection index tree does not appear in
	// the text assertions; this test checks the workspace view of each tab.
	clickText(t, tt, "收起侧边栏")

	st.OpenOverviewTab(nil)
	tt.Frame()
	var tabA, tabB string
	for _, tab := range st.Tabs.Peek() {
		if tab.ProfileID == pA.ID {
			tabA = tab.ID
		}
	}
	if tabA == "" || !tt.HasText("集群 cluster-A") || !tt.HasText("111") {
		t.Fatalf("cluster A overview missing; tabs=%+v texts=%q", st.Tabs.Peek(), tt.Texts())
	}

	// Switch to cluster B and open its own overview tab.
	st.ActivateProfile(nil, pB.ID)
	st.OpenOverviewTab(nil)
	tt.Frame()
	for _, tab := range st.Tabs.Peek() {
		if tab.ProfileID == pB.ID {
			tabB = tab.ID
		}
	}
	if tabB == "" || tabA == tabB {
		t.Fatalf("overview tabs not per-profile: A=%q B=%q", tabA, tabB)
	}
	if !tt.HasText("集群 cluster-B") || !tt.HasText("222") {
		t.Fatalf("cluster B overview missing; texts=%q", tt.Texts())
	}
	if tt.HasText("集群 cluster-A") || tt.HasText("111") {
		t.Fatalf("cluster A data leaked into cluster B view; texts=%q", tt.Texts())
	}

	// Switch back to tab A: its runtime snapshot is still untouched.
	st.SelectTab(nil, tabA)
	tt.Frame()
	if !tt.HasText("集群 cluster-A") || !tt.HasText("111") {
		t.Fatalf("cluster A overview lost after switching; texts=%q", tt.Texts())
	}
	if tt.HasText("集群 cluster-B") || tt.HasText("222") {
		t.Fatalf("cluster B data leaked into cluster A view; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}
