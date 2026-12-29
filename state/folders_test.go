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
