// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// scrollSettingsTo scrolls the settings dialog content until label is inside
// the visible scroll area.
func scrollSettingsTo(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	panel, ok := tt.Find("设置")
	if !ok {
		panel, ok = tt.Find("Settings")
	}
	if !ok {
		t.Fatalf("settings dialog not found; texts=%q", tt.Texts())
	}
	pt := ui.Point{X: panel.X + panel.W - 40, Y: panel.Y + panel.H*0.5}
	top, bottom := panel.Y+64, panel.Y+panel.H-64
	for i := 0; i < 24; i++ {
		r, found := tt.Find(label)
		if !found {
			t.Fatalf("settings item %q not found; texts=%q", label, tt.Texts())
		}
		cy := r.Center().Y
		if cy >= top && cy <= bottom {
			return
		}
		dy := float32(160)
		if cy < top {
			dy = -160
		}
		tt.Scroll(pt, 0, dy)
		tt.Frame()
	}
	t.Fatalf("could not scroll settings item %q into view", label)
}

// TestMergedChromeHostsActionsAndStatusAnchors verifies that the merged top
// chrome row keeps the sidebar collapse / expand toggle and the new
// connection action reachable, while the status bar keeps the settings
// anchor working even when the sidebar is collapsed.
func TestMergedChromeHostsActionsAndStatusAnchors(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 820)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("收起侧边栏"); err != nil {
		t.Fatalf("collapse sidebar from chrome row: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !st.Prefs.Peek().SidebarCollapsed {
		t.Fatal("sidebar collapse not persisted")
	}
	// The sidebar is gone but the top chrome keeps the new connection action.
	if _, ok := tt.Find("搜索连接"); ok {
		t.Errorf("sidebar search still visible after collapse; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("新建连接"); !ok {
		t.Errorf("new connection action should stay in the merged chrome row; texts=%q", tt.Texts())
	}
	// Settings stays reachable through the status bar anchor.
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings while collapsed: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("外观") || !tt.HasText("保存设置") {
		t.Fatalf("settings dialog did not open while collapsed; texts=%q", tt.Texts())
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("close settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click("展开侧边栏"); err != nil {
		t.Fatalf("expand sidebar from chrome row: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if st.Prefs.Peek().SidebarCollapsed {
		t.Fatal("sidebar expand not persisted")
	}
	if _, ok := tt.Find("搜索连接"); !ok {
		t.Errorf("sidebar not restored; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestSettingsCategoriesSearchAndPageSize exercises the categorized settings
// center: navigation between categories, keyword search jumping to the first
// match, empty search state and the page-size default persisting on save.
func TestSettingsCategoriesSearchAndPageSize(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	// The general category is selected by default and shows appearance.
	if !tt.HasText("外观") || !tt.HasText("主题") {
		t.Fatalf("general category missing appearance; texts=%q", tt.Texts())
	}
	for _, cat := range []string{"通用", "浏览与查询", "日志", "关于"} {
		if _, ok := tt.Find(cat); !ok {
			t.Errorf("category %q missing; texts=%q", cat, tt.Texts())
		}
	}

	// Browse & query category: change the default page size and save.
	if err := tt.Click("浏览与查询"); err != nil {
		t.Fatalf("open browse category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("默认每页条数") {
		t.Fatalf("browse category missing page size; texts=%q", tt.Texts())
	}
	if err := tt.Click("默认每页条数"); err != nil {
		t.Fatalf("focus page size: %v (texts=%q)", err, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("200")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if got := st.Prefs.Peek().EffectiveDefaultSize(); got != 200 {
		t.Errorf("saved page size = %d, want 200", got)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Preferences.DefaultSize; got != 200 {
		t.Errorf("persisted page size = %d, want 200", got)
	}

	// Logs category is reachable and shows the debug mode switch.
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("reopen settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("日志"); err != nil {
		t.Fatalf("open logs category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("启用调试模式（采集运行日志）") {
		t.Fatalf("logs category missing debug switch; texts=%q", tt.Texts())
	}

	// About category lists version, links and online updates.
	if err := tt.Click("关于"); err != nil {
		t.Fatalf("open about category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"关于 EsDuo", "当前版本", "更新日志", "软件更新", "检查更新"} {
		if !tt.HasText(want) {
			t.Errorf("about category missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Search jumps from About to the first matching category (page size is
	// only listed under 浏览与查询).
	if err := tt.Click("搜索设置"); err != nil {
		t.Fatalf("focus settings search: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("每页")
	tt.Frame()
	if !tt.HasText("默认每页条数") {
		t.Fatalf("search did not jump to browse category; texts=%q", tt.Texts())
	}
	// A query matching nothing shows the empty message and hides categories.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zzzz-no-match")
	tt.Frame()
	if !tt.HasText("没有匹配的设置") {
		t.Errorf("missing empty search message; texts=%q", tt.Texts())
	}
	for _, cat := range []string{"通用", "日志", "关于"} {
		if tt.HasText(cat) {
			t.Errorf("category %q should be filtered out; texts=%q", cat, tt.Texts())
		}
	}
	checkTesterClean(t, tt)
}

// TestSettingsAppLockPasswordFlow sets an app lock password through the
// settings center, verifies persistence and clears it again via the confirm
// dialog.
func TestSettingsAppLockPasswordFlow(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("通用"); err != nil {
		t.Fatalf("open general category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	scrollSettingsTo(t, tt, "新应用锁密码")
	if !tt.HasText("未设置应用锁密码") {
		t.Fatalf("missing unset app lock pill; texts=%q", tt.Texts())
	}

	// Mismatched confirmation is rejected.
	if err := tt.Click("新应用锁密码"); err != nil {
		t.Fatalf("focus new password: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("abcd")
	scrollSettingsTo(t, tt, "确认新应用锁密码")
	if err := tt.Click("确认新应用锁密码"); err != nil {
		t.Fatalf("focus confirm password: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("abce")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save with mismatch: %v", err)
	}
	tt.Frame()
	if st.AppLockSet.Peek() {
		t.Fatal("mismatched passwords must not set the app lock")
	}
	if !tt.HasText("两次输入的应用锁密码不一致") {
		t.Errorf("missing mismatch error; texts=%q", tt.Texts())
	}

	// Fix the confirmation and save again.
	scrollSettingsTo(t, tt, "确认新应用锁密码")
	if err := tt.Click("确认新应用锁密码"); err != nil {
		t.Fatalf("focus confirm password again: %v (texts=%q)", err, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abcd")
	if err := tt.Click("保存设置"); err != nil {
		t.Fatalf("save with matching passwords: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !st.AppLockSet.Peek() {
		t.Fatalf("app lock not set after saving; texts=%q", tt.Texts())
	}
	if !tt.HasText("锁定") {
		t.Errorf("status bar lock button missing after setting password; texts=%q", tt.Texts())
	}

	// Reopen settings, clear the password through the confirm dialog.
	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("reopen settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	scrollSettingsTo(t, tt, "清除应用锁密码")
	if err := tt.Click("清除应用锁密码"); err != nil {
		t.Fatalf("open clear app lock dialog: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("当前应用锁密码"); err != nil {
		t.Fatalf("focus clear password input: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("wrong")
	if err := tt.Click("确认清除"); err != nil {
		t.Fatalf("confirm clear with wrong password: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !st.AppLockSet.Peek() {
		t.Fatal("wrong password must not clear the app lock")
	}
	if err := tt.Click("当前应用锁密码"); err != nil {
		t.Fatalf("refocus clear password input: %v", err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("abcd")
	if err := tt.Click("确认清除"); err != nil {
		t.Fatalf("confirm clear with right password: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if st.AppLockSet.Peek() {
		t.Fatal("app lock should be cleared")
	}
	if tt.HasText("清除应用锁密码") && tt.HasText("确认清除") {
		t.Errorf("clear dialog should close after success; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestStatusBarLockButtonLocksAndUnlocks covers the lock screen: the status
// bar lock button disconnects everything and clears tabs, a wrong password
// shows an error and the right password (submitted with Enter) unlocks.
func TestStatusBarLockButtonLocksAndUnlocks(t *testing.T) {
	st := newTestState(t)
	if err := st.SetAppLockPassword(nil, "", "abcd"); err != nil {
		t.Fatal(err)
	}
	st.BiometricAvailable.Set(false)
	st.Tabs.Set(nil)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	if _, ok := tt.Find("新建连接"); !ok {
		t.Fatalf("workspace should render before locking; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("锁定"); !ok {
		t.Fatalf("status bar lock button missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("锁定"); err != nil {
		t.Fatalf("click lock button: %v", err)
	}
	tt.Frame()
	if !st.Locked.Peek() {
		t.Fatal("Locked signal should be true after clicking the lock button")
	}
	for _, gone := range []string{"新建连接", "打开设置"} {
		if tt.HasText(gone) {
			t.Errorf("workspace text %q still visible while locked; texts=%q", gone, tt.Texts())
		}
	}
	for _, want := range []string{"EsDuo已锁定", "所有连接已断开。输入密码解锁以继续使用。", "输入密码解锁", "解锁"} {
		if !tt.HasText(want) {
			t.Errorf("lock screen missing %q; texts=%q", want, tt.Texts())
		}
	}

	// Wrong password keeps the app locked and shows the inline error.
	if err := tt.Click("输入密码解锁"); err != nil {
		t.Fatalf("focus password input: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("wrong")
	if err := tt.Click("解锁"); err != nil {
		t.Fatalf("click unlock with wrong password: %v", err)
	}
	tt.Frame()
	if !st.Locked.Peek() {
		t.Fatal("wrong password must keep the app locked")
	}
	if !tt.HasText("密码错误，请重试") {
		t.Errorf("missing wrong-password error; texts=%q", tt.Texts())
	}
	if !tt.HasText("EsDuo已锁定") {
		t.Errorf("lock screen disappeared after wrong password; texts=%q", tt.Texts())
	}

	// Correct password (submitted with Enter) unlocks and restores the UI.
	if err := tt.Click("输入密码解锁"); err != nil {
		t.Fatalf("focus password input again: %v", err)
	}
	tt.Type("abcd")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if st.Locked.Peek() {
		t.Fatalf("correct password should unlock; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("新建连接"); !ok {
		t.Errorf("workspace not restored after unlock; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("解锁"); ok {
		t.Errorf("lock screen still visible after unlock; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestStatusBarAutoLockLabel shows the idle auto-lock interval in the status
// bar and the lock button hides when no password is configured.
func TestStatusBarAutoLockLabel(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()
	if tt.HasText("自动锁定已关闭") {
		t.Errorf("status bar should not show auto-lock controls without a password; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("锁定"); ok {
		t.Error("status bar lock button should be hidden without a configured password")
	}
	st.SetAppLockPassword(nil, "", "abcd")
	prefs := st.Prefs.Peek()
	prefs.AutoLockMinutes = 5
	st.UpdatePrefs(nil, prefs)
	tt.Frame()
	if !tt.HasText("自动锁定 5 分钟") {
		t.Errorf("status bar missing auto-lock interval; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("锁定"); !ok {
		t.Errorf("status bar lock button missing; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestEmbeddedChangelogMatchesRoot guards the bundled changelog copy against
// drifting from the repository's CHANGELOG.md shown by the About page.
func TestEmbeddedChangelogMatchesRoot(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read root changelog: %v", err)
	}
	if !changelogInSync(string(data)) {
		t.Error("ui/changelog.md is out of sync with CHANGELOG.md; copy CHANGELOG.md to ui/changelog.md")
	}
	if changelogMarkdown() == "" {
		t.Error("embedded changelog is empty")
	}
	text := string(data)
	// The bundled changelog only carries the current release; older notes
	// stay on GitHub Releases. English must come before Chinese.
	if n := strings.Count(text, "\n## v"); n != 1 {
		t.Errorf("CHANGELOG.md must contain exactly one release section, found %d", n)
	}
	en := strings.Index(text, "### English")
	zh := strings.Index(text, "### 中文")
	if en < 0 || zh < 0 || en > zh {
		t.Errorf("CHANGELOG.md must contain ### English followed by ### 中文 (en=%d zh=%d)", en, zh)
	}
}

// TestChangelogLocalDialog verifies the About page's changelog button opens
// the bundled changelog inside the app instead of navigating to GitHub.
func TestChangelogLocalDialog(t *testing.T) {
	st := newTestState(t)
	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)

	if err := tt.Click("打开设置"); err != nil {
		t.Fatalf("open settings: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("关于"); err != nil {
		t.Fatalf("open about category: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if err := tt.Click("更新日志"); err != nil {
		t.Fatalf("open local changelog: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	for _, want := range []string{"EsDuo Changelog", "English", "中文"} {
		if !tt.HasText(want) {
			t.Errorf("local changelog missing %q; texts=%q", want, tt.Texts())
		}
	}
	if err := tt.Click("关闭更新日志"); err != nil {
		t.Fatalf("close local changelog: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if tt.HasText("EsDuo Changelog") {
		t.Errorf("local changelog should close; texts=%q", tt.Texts())
	}
	if !st.SettingsOpen.Peek() {
		t.Error("closing the changelog should keep the settings dialog open")
	}
	checkTesterClean(t, tt)
}

// TestSidebarSearchFoldersAndExpandAll covers the kafkaduo-style sidebar:
// header connection search with match counts and empty state, folder
// creation dialog, folder grouping, and the expand-all / collapse-all toggle.
func TestSidebarSearchFoldersAndExpandAll(t *testing.T) {
	st := newTestState(t)
	p1 := sampleProfile()
	p2 := es.NewProfile()
	p2.ID, p2.Name, p2.URLs = "conn-prod", "生产集群", "http://127.0.0.1:2"
	p2.AuthMode = es.AuthNone
	p2.Normalize()
	if err := st.Store.SaveProfiles([]es.Profile{p1, p2}); err != nil {
		t.Fatal(err)
	}
	st.Profiles.Set([]es.Profile{p1, p2})
	st.ActiveProfileID.Set(p1.ID)
	prefs := st.Prefs.Peek()
	prefs.ActiveProfileID = p1.ID
	st.Prefs.Set(prefs)
	if err := st.CreateFolder(nil, "核心生产"); err != nil {
		t.Fatal(err)
	}
	st.MoveProfileToFolder(nil, p2.ID, "核心生产")

	tt := ui.NewTester(func() { Root(st) }, 1380, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	// Header stats, search field and folder grouping.
	if !tt.HasText("2 个连接 · 0 个在线") {
		t.Errorf("missing connection stats; texts=%q", tt.Texts())
	}
	for _, want := range []string{"本地测试", "生产集群", "核心生产", "(1)"} {
		if !tt.HasText(want) {
			t.Errorf("sidebar missing %q; texts=%q", want, tt.Texts())
		}
	}
	if _, ok := tt.Find("搜索连接"); !ok {
		t.Fatalf("sidebar search field missing; texts=%q", tt.Texts())
	}

	// Collapse all / expand all toggles the expanded connection hint.
	if !tt.HasText("连接后加载集群入口与索引信息") {
		t.Errorf("active connection should start expanded; texts=%q", tt.Texts())
	}
	if err := tt.Click("全部展开或收起连接"); err != nil {
		t.Fatalf("collapse all: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if tt.HasText("连接后加载集群入口与索引信息") {
		t.Errorf("connection tree should collapse; texts=%q", tt.Texts())
	}
	if err := tt.Click("全部展开或收起连接"); err != nil {
		t.Fatalf("expand all: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("连接后加载集群入口与索引信息") {
		t.Errorf("connection tree should expand; texts=%q", tt.Texts())
	}

	// Create a folder through the inline creator at the bottom of the sidebar.
	if err := tt.Click("新建文件夹"); err != nil {
		t.Fatalf("open inline folder creator: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if _, ok := tt.Find("文件夹名称"); !ok {
		t.Fatalf("inline folder creator missing name field; texts=%q", tt.Texts())
	}
	if err := tt.Click("文件夹名称"); err != nil {
		t.Fatalf("focus folder name: %v", err)
	}
	tt.Type("测试团队")
	if err := tt.Click("保存"); err != nil {
		t.Fatalf("save folder: %v (texts=%q)", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("测试团队") || !tt.HasText("核心生产") {
		t.Errorf("new folder missing from sidebar; texts=%q", tt.Texts())
	}

	// Search narrows the connection list and updates the stats line.
	if err := tt.Click("搜索连接"); err != nil {
		t.Fatalf("focus connection search: %v (texts=%q)", err, tt.Texts())
	}
	tt.Type("生产")
	tt.Frame()
	if !tt.HasText("匹配 1 / 2 个连接") {
		t.Errorf("missing match count; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("展开或收起 生产集群"); !ok {
		t.Errorf("matching connection hidden; texts=%q", tt.Texts())
	}
	if _, ok := tt.Find("展开或收起 本地测试"); ok {
		t.Errorf("non-matching connection still visible; texts=%q", tt.Texts())
	}
	// Folders with no matching connections are hidden while searching.
	if _, ok := tt.Find("展开或收起文件夹 测试团队"); ok {
		t.Errorf("empty folder should be filtered while searching; texts=%q", tt.Texts())
	}

	// A query without matches shows the hint.
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("zzz-no-such-connection")
	tt.Frame()
	if !tt.HasText("没有匹配的连接，试试其它关键词或清空搜索框。") {
		t.Errorf("missing no-match hint; texts=%q", tt.Texts())
	}
	checkTesterClean(t, tt)
}

// TestStatusBarKafkaDuoStyleResourceAndMemoryRelease verifies the status bar
// follows KafkaDuo's design: disambiguated connection title with env /
// read-only badges, wide context info, process RSS / CPU text and a one-click
// memory release action.
func TestStatusBarKafkaDuoStyleResourceAndMemoryRelease(t *testing.T) {
	st := newTestState(t)
	p := sampleProfile()
	installProfile(t, st, p)
	markConnected(st, p.ID)
	st.ProcessCPU.Set(18.0)
	st.ProcessMem.Set(88 << 20)
	tt := ui.NewTester(func() { Root(st) }, 1440, 900)
	t.Cleanup(tt.Close)
	tt.Frame()

	for _, want := range []string{"本地测试", "生产", "只读", "已连接", "RSS 88MB · CPU 18%"} {
		if !tt.HasText(want) {
			t.Errorf("status bar missing %q; texts=%q", want, tt.Texts())
		}
	}
	if _, ok := tt.Find("status:resource"); !ok {
		t.Errorf("status:resource label missing; texts=%q", tt.Texts())
	}
	if err := tt.Click("一键释放内存"); err != nil {
		t.Fatalf("click release memory: %v (texts=%q)", err, tt.Texts())
	}
	deadline := time.Now().Add(2 * time.Second)
	for st.MemoryReleaseBusy.Peek() || st.MemoryReleaseNote.Peek() == "" || st.MemoryReleaseNote.Peek() == tr("正在释放内存…") {
		if time.Now().After(deadline) {
			t.Fatalf("memory release did not finish: busy=%v note=%q", st.MemoryReleaseBusy.Peek(), st.MemoryReleaseNote.Peek())
		}
		tt.Advance(20 * time.Millisecond)
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	if !strings.Contains(st.MemoryReleaseNote.Peek(), "已释放") {
		t.Errorf("memory release note = %q", st.MemoryReleaseNote.Peek())
	}
	checkTesterClean(t, tt)
}
