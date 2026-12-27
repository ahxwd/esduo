// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/update"
)

// TestUpdateCardOffersInAppInstall verifies the about/update section presents
// the in-app update action with the mirror field instead of a browser download
// link once a release is found.
func TestUpdateCardOffersInAppInstall(t *testing.T) {
	st := newTestState(t)
	rel := &update.Release{
		Version: "0.9.9",
		Notes:   "test release notes",
		PageURL: "https://github.com/ahxwd/esduo/releases/tag/v0.9.9",
		Assets: []update.Asset{
			{Name: "esduo-0.9.9-arm64-portable.zip", URL: "https://github.com/ahxwd/esduo/releases/download/v0.9.9/esduo-0.9.9-arm64-portable.zip", Size: 1024},
			{Name: "esduo-setup-0.9.9-amd64.exe", URL: "https://github.com/ahxwd/esduo/releases/download/v0.9.9/esduo-setup-0.9.9-amd64.exe", Size: 1024},
			{Name: "esduo-0.9.9-linux-amd64.tar.gz", URL: "https://github.com/ahxwd/esduo/releases/download/v0.9.9/esduo-0.9.9-linux-amd64.tar.gz", Size: 1024},
		},
	}
	st.Update.Checking.Set(false)
	st.Update.Checked.Set(true)
	st.Update.Err.Set("")
	st.Update.Release.Set(rel)
	st.Update.Installing.Set(false)

	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("关于"); err != nil {
		t.Fatalf("open about: %v", err)
	}
	tt.Frame()
	scrollSettingsTo(t, tt, "立即更新")
	tt.Frame()

	for _, want := range []string{
		"发现新版本 v0.9.9", "test release notes",
		"下载镜像（可选）", "立即更新", "打开发布页面",
	} {
		if !tt.HasText(want) {
			t.Errorf("update card missing %q; texts=%q", want, tt.Texts())
		}
	}
	for _, text := range tt.Texts() {
		if text == "下载安装包" {
			t.Errorf("update card still offers browser installer download")
		}
	}
	checkTesterClean(t, tt)
}

// TestConsoleAddressFieldPrefillsCluster verifies the Any Request console
// carries the active cluster address inside the API address field instead of
// repeating it in the page header.
func TestConsoleAddressFieldPrefillsCluster(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	p.URLs = "http://127.0.0.1:9200"
	p.Normalize()
	installProfile(t, st, p)
	markConnected(st, p.ID)

	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	clickText(t, tt, "任意请求")
	if !tt.HasText("接口地址") {
		t.Errorf("console missing API address field; texts=%q", tt.Texts())
	}
	if got, want := st.Runtime(p.ID).Console.Path.Peek(), "http://127.0.0.1:9200/_search"; got != want {
		t.Errorf("console prefilled address = %q, want %q", got, want)
	}
	checkTesterClean(t, tt)
}

// TestSettingsFoldsLongHintsIntoLabels keeps the settings page compact: long
// explanatory copy must not print as visible paragraphs.
func TestSettingsFoldsLongHintsIntoLabels(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText("外观") {
		t.Fatalf("settings missing appearance card; texts=%q", tt.Texts())
	}
	if tt.HasText("主题决定配色与原生窗口外观，点击预览卡片即可选择；应用图标作用于 Dock / 任务栏；界面语言支持中文与 English。") {
		t.Fatal("long settings card description should be folded into the title tooltip")
	}
	checkTesterClean(t, tt)
}

// TestUpdateCardRejectsInvalidMirrorBeforePersisting verifies the immediate
// update action validates the optional mirror before saving it or starting a
// download, so a typo cannot poison preferences or hit the network.
func TestUpdateCardRejectsInvalidMirrorBeforePersisting(t *testing.T) {
	st := newTestState(t)
	rel := &update.Release{
		Version: "0.9.9",
		Notes:   "test release notes",
		Assets: []update.Asset{
			{Name: "esduo-0.9.9-arm64-portable.zip", URL: "https://example.com/a.zip", Size: 1024},
			{Name: "esduo-setup-0.9.9-amd64.exe", URL: "https://example.com/a.exe", Size: 1024},
			{Name: "esduo-0.9.9-linux-amd64.tar.gz", URL: "https://example.com/a.tar.gz", Size: 1024},
		},
	}
	st.Update.Checked.Set(true)
	st.Update.Release.Set(rel)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("关于"); err != nil {
		t.Fatalf("open about: %v", err)
	}
	tt.Frame()
	scrollSettingsTo(t, tt, "立即更新")
	tt.Frame()
	if err := tt.Click("下载镜像"); err != nil {
		t.Fatalf("focus mirror field: %v", err)
	}
	tt.Type("http://insecure.example/")
	if err := tt.Click("立即更新"); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if got := st.Prefs.Peek().UpdateMirror; got != "" {
		t.Fatalf("invalid mirror was persisted: %q", got)
	}
	if st.Update.Installing.Peek() {
		t.Fatal("invalid mirror started an install")
	}
	if got := st.Update.InstallErr.Peek(); !strings.Contains(got, "https://") {
		t.Fatalf("invalid mirror error = %q, want https validation error", got)
	}
	checkTesterClean(t, tt)
}
