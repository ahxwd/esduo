// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"strings"
	"testing"

	"mygo-esduo/es"
)

func folderTestState(t *testing.T) *AppState {
	t.Helper()
	st := newLockTestState(t)
	p1 := es.NewProfile()
	p1.ID, p1.Name = "p1", "prod-es"
	p2 := es.NewProfile()
	p2.ID, p2.Name = "p2", "staging-es"
	st.Profiles.Set([]es.Profile{p1, p2})
	st.ActiveProfileID.Set(p1.ID)
	if err := st.Store.SaveProfiles(st.Profiles.Peek()); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestCreateFolderValidationAndPersistence(t *testing.T) {
	st := folderTestState(t)
	if got := st.FolderList(); len(got) != 0 {
		t.Fatalf("FolderList on fresh state = %v, want empty", got)
	}
	if err := st.CreateFolder(nil, "   "); err == nil || !strings.Contains(err.Error(), "不能为空") {
		t.Errorf("empty folder name error = %v", err)
	}
	if err := st.CreateFolder(nil, strings.Repeat("长", 41)); err == nil || !strings.Contains(err.Error(), "40") {
		t.Errorf("overlong folder name error = %v", err)
	}
	if err := st.CreateFolder(nil, " 生产环境 "); err != nil {
		t.Fatalf("create folder: %v", err)
	}
	if err := st.CreateFolder(nil, "生产环境"); err == nil || !strings.Contains(err.Error(), "已存在同名文件夹") {
		t.Errorf("duplicate folder error = %v", err)
	}
	if got := st.FolderList(); len(got) != 1 || got[0] != "生产环境" {
		t.Errorf("FolderList = %v, want [生产环境]", got)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Preferences.ConnectionFolders; len(got) != 1 || got[0] != "生产环境" {
		t.Errorf("persisted folders = %v", got)
	}
}

func TestMoveProfileToFolderPersists(t *testing.T) {
	st := folderTestState(t)
	if err := st.CreateFolder(nil, "生产环境"); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateFolder(nil, "测试环境"); err != nil {
		t.Fatal(err)
	}
	// Unknown folder is ignored.
	st.MoveProfileToFolder(nil, "p1", "不存在的文件夹")
	if p, _ := st.Profile("p1"); p.Folder != "" {
		t.Errorf("profile moved to unknown folder: %+v", p)
	}
	// Assign, move between folders, then move back to the top level.
	st.MoveProfileToFolder(nil, "p1", "生产环境")
	if p, _ := st.Profile("p1"); p.Folder != "生产环境" {
		t.Errorf("p1.Folder = %q, want 生产环境", p.Folder)
	}
	st.MoveProfileToFolder(nil, "p1", "测试环境")
	if p, _ := st.Profile("p1"); p.Folder != "测试环境" {
		t.Errorf("p1.Folder = %q, want 测试环境", p.Folder)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range loaded.Profiles {
		if p.ID == "p1" && p.Folder != "测试环境" {
			t.Errorf("persisted p1.Folder = %q, want 测试环境", p.Folder)
		}
	}
	st.MoveProfileToFolder(nil, "p1", "")
	if p, _ := st.Profile("p1"); p.Folder != "" {
		t.Errorf("p1.Folder after moving out = %q, want empty", p.Folder)
	}
}

func TestRenameFolderReassignsProfiles(t *testing.T) {
	st := folderTestState(t)
	if err := st.CreateFolder(nil, "生产环境"); err != nil {
		t.Fatal(err)
	}
	st.MoveProfileToFolder(nil, "p1", "生产环境")

	if err := st.RenameFolder(nil, "不存在", "新名字"); err == nil || !strings.Contains(err.Error(), "文件夹不存在") {
		t.Errorf("rename missing folder error = %v", err)
	}
	if err := st.CreateFolder(nil, "测试环境"); err != nil {
		t.Fatal(err)
	}
	if err := st.RenameFolder(nil, "生产环境", "测试环境"); err == nil || !strings.Contains(err.Error(), "已存在同名文件夹") {
		t.Errorf("rename to existing folder error = %v", err)
	}
	if err := st.RenameFolder(nil, "生产环境", "核心生产"); err != nil {
		t.Fatalf("rename folder: %v", err)
	}
	folders := st.FolderList()
	if len(folders) != 2 || folders[0] != "核心生产" || folders[1] != "测试环境" {
		t.Errorf("folders after rename = %v", folders)
	}
	if p, _ := st.Profile("p1"); p.Folder != "核心生产" {
		t.Errorf("p1.Folder = %q, want 核心生产", p.Folder)
	}
	loaded, err := st.Store.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range loaded.Profiles {
		if p.ID == "p1" && p.Folder != "核心生产" {
			t.Errorf("persisted p1.Folder = %q, want 核心生产", p.Folder)
		}
	}
}

func TestDeleteFolderKeepsConnections(t *testing.T) {
	st := folderTestState(t)
	if err := st.CreateFolder(nil, "生产环境"); err != nil {
		t.Fatal(err)
	}
	st.MoveProfileToFolder(nil, "p1", "生产环境")
	st.DeleteFolder(nil, "生产环境")
	if folders := st.FolderList(); len(folders) != 0 {
		t.Errorf("folders after delete = %v, want empty", folders)
	}
	if len(st.Profiles.Peek()) != 2 {
		t.Fatalf("profiles after folder delete = %d, want 2", len(st.Profiles.Peek()))
	}
	if p, _ := st.Profile("p1"); p.Folder != "" {
		t.Errorf("p1.Folder after folder delete = %q, want empty", p.Folder)
	}
}

func TestNestedFoldersCreateRenameAndLimits(t *testing.T) {
	st := folderTestState(t)
	if err := st.CreateFolder(nil, "生产环境/支付团队/核心链路"); err != nil {
		t.Fatalf("create nested path: %v", err)
	}
	folders := st.FolderList()
	want := []string{"生产环境", "生产环境/支付团队", "生产环境/支付团队/核心链路"}
	if len(folders) != len(want) {
		t.Fatalf("FolderList = %v, want %v", folders, want)
	}
	for i := range want {
		if folders[i] != want[i] {
			t.Fatalf("FolderList = %v, want %v", folders, want)
		}
	}
	if err := st.CreateFolder(nil, "生产环境/支付团队/核心链路/第四层"); err == nil || !strings.Contains(err.Error(), "3 层") {
		t.Errorf("4-level folder error = %v", err)
	}
	if err := st.CreateFolderIn(nil, "生产环境", "子/孙"); err == nil || !strings.Contains(err.Error(), "/") {
		t.Errorf("slash leaf name error = %v", err)
	}
	if err := st.CreateFolderIn(nil, "不存在", "子"); err == nil || !strings.Contains(err.Error(), "父文件夹不存在") {
		t.Errorf("missing parent error = %v", err)
	}
	st.MoveProfileToFolder(nil, "p1", "生产环境/支付团队")
	if p, _ := st.Profile("p1"); p.Folder != "生产环境/支付团队" {
		t.Fatalf("p1.Folder = %q", p.Folder)
	}
	if err := st.RenameFolder(nil, "生产环境/支付团队", "结算团队"); err != nil {
		t.Fatalf("rename nested folder: %v", err)
	}
	if p, _ := st.Profile("p1"); p.Folder != "生产环境/结算团队" {
		t.Fatalf("p1.Folder after rename = %q", p.Folder)
	}
	folders = st.FolderList()
	if !strings.Contains(strings.Join(folders, ","), "生产环境/结算团队/核心链路") {
		t.Fatalf("descendant folder not renamed: %v", folders)
	}
}

func TestDeleteNestedFolderMovesUpOneLevel(t *testing.T) {
	st := folderTestState(t)
	if err := st.CreateFolder(nil, "A/B/C"); err != nil {
		t.Fatal(err)
	}
	st.MoveProfileToFolder(nil, "p1", "A/B")
	st.MoveProfileToFolder(nil, "p2", "A/B/C")
	st.DeleteFolder(nil, "A/B")
	folders := st.FolderList()
	joined := strings.Join(folders, ",")
	if !strings.Contains(joined, "A/C") || strings.Contains(joined, "A/B") {
		t.Fatalf("folders after delete = %v, want A/C promoted", folders)
	}
	if p, _ := st.Profile("p1"); p.Folder != "A" {
		t.Errorf("p1.Folder = %q, want A", p.Folder)
	}
	if p, _ := st.Profile("p2"); p.Folder != "A/C" {
		t.Errorf("p2.Folder = %q, want A/C", p.Folder)
	}
}

func TestMoveFolderAndMoveProfilesBatch(t *testing.T) {
	st := folderTestState(t)
	for _, f := range []string{"A", "A/Child", "B", "B/Target"} {
		if err := st.CreateFolder(nil, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.MoveFolder(nil, "A/Child", "A/Child"); err == nil {
		t.Error("moving a folder into itself should fail")
	}
	if err := st.MoveFolder(nil, "A", "A/Child"); err == nil || !strings.Contains(err.Error(), "子文件夹") {
		t.Errorf("moving folder into descendant error = %v", err)
	}
	if err := st.MoveFolder(nil, "A/Child", "B"); err != nil {
		t.Fatalf("move child folder: %v", err)
	}
	if p, _ := st.Profile("p1"); p.Folder != "" {
		t.Fatalf("unexpected p1 folder %q", p.Folder)
	}
	folders := strings.Join(st.FolderList(), ",")
	if !strings.Contains(folders, "B/Child") || strings.Contains(folders, "A/Child") {
		t.Fatalf("folders after move = %s", folders)
	}
	if err := st.CreateFolder(nil, "B/Child/Leaf"); err != nil {
		t.Fatal(err)
	}
	if err := st.MoveFolder(nil, "B/Child", "B/Target"); err == nil || !strings.Contains(err.Error(), "3 层") {
		t.Errorf("moving above max depth error = %v", err)
	}
	st.MoveProfilesToFolder(nil, []string{"p1", "p2"}, "B/Target")
	if p1, _ := st.Profile("p1"); p1.Folder != "B/Target" {
		t.Errorf("p1.Folder = %q", p1.Folder)
	}
	if p2, _ := st.Profile("p2"); p2.Folder != "B/Target" {
		t.Errorf("p2.Folder = %q", p2.Folder)
	}
}
