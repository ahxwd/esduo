// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"errors"
	"strings"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/es"
)

// MaxFolderDepth is the deepest folder nesting the sidebar supports.
const MaxFolderDepth = 3

const folderSeparator = "/"

// NormalizeFolderPath trims whitespace around the path and each segment and
// joins the non-empty segments with "/". "A / B" becomes "A/B".
func NormalizeFolderPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if !strings.Contains(path, folderSeparator) {
		return path
	}
	parts := strings.Split(path, folderSeparator)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return strings.Join(out, folderSeparator)
}

// FolderBaseName returns the last segment of a folder path.
func FolderBaseName(path string) string {
	path = NormalizeFolderPath(path)
	if i := strings.LastIndex(path, folderSeparator); i >= 0 {
		return path[i+1:]
	}
	return path
}

// FolderParent returns the parent path of a folder path, or "" for a
// top-level folder.
func FolderParent(path string) string {
	path = NormalizeFolderPath(path)
	if i := strings.LastIndex(path, folderSeparator); i >= 0 {
		return path[:i]
	}
	return ""
}

// FolderDepth returns how many levels a folder path has (0 for "", 1 for a
// top-level folder, up to MaxFolderDepth for supported folders).
func FolderDepth(path string) int {
	path = NormalizeFolderPath(path)
	if path == "" {
		return 0
	}
	depth := 1
	for _, r := range path {
		if r == '/' {
			depth++
		}
	}
	return depth
}

// joinFolderPath joins a parent folder and a leaf name.
func joinFolderPath(parent, name string) string {
	parent = NormalizeFolderPath(parent)
	name = strings.TrimSpace(name)
	if parent == "" {
		return name
	}
	if name == "" {
		return parent
	}
	return parent + folderSeparator + name
}

// orderFolderPaths deduplicates folder paths and inserts missing ancestors
// root-first, preserving the order in which paths were first seen.
func orderFolderPaths(raw []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	add := func(path string) {
		path = NormalizeFolderPath(path)
		if path == "" {
			return
		}
		if !strings.Contains(path, folderSeparator) {
			if !seen[path] {
				seen[path] = true
				out = append(out, path)
			}
			return
		}
		prefix := ""
		for _, part := range strings.Split(path, folderSeparator) {
			if prefix == "" {
				prefix = part
			} else {
				prefix += folderSeparator + part
			}
			if !seen[prefix] {
				seen[prefix] = true
				out = append(out, prefix)
			}
		}
	}
	for _, path := range raw {
		add(path)
	}
	return out
}

// FolderList returns the user-created sidebar folders in display order,
// including implicit ancestors of nested folders, folders that only exist in
// preferences and folders referenced by connections (for imported / older
// configs). Nested folders are represented as "parent/child" paths.
func (s *AppState) FolderList() []string {
	if s == nil {
		return nil
	}
	raw := make([]string, 0, len(s.Prefs.Peek().ConnectionFolders)+len(s.Profiles.Peek()))
	raw = append(raw, s.Prefs.Peek().ConnectionFolders...)
	for _, p := range s.Profiles.Peek() {
		raw = append(raw, p.Folder)
	}
	return orderFolderPaths(raw)
}

func validateFolderName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New(tr("文件夹名称不能为空"))
	}
	if name == "." || name == ".." {
		return "", errors.New(tr("文件夹名称不能为 . 或 .."))
	}
	if strings.Contains(name, folderSeparator) {
		return "", errors.New(tr("文件夹名称不能包含 /"))
	}
	if len([]rune(name)) > 40 {
		return "", errors.New(tr("文件夹名称不能超过 40 个字符"))
	}
	return name, nil
}

func (s *AppState) saveFolderPrefs(c *ui.Context, folders []string) {
	prefs := s.Prefs.Peek()
	prefs.ConnectionFolders = orderFolderPaths(folders)
	s.UpdatePrefs(c, prefs)
}

func folderInList(folders []string, path string) bool {
	for _, f := range folders {
		if f == path {
			return true
		}
	}
	return false
}

// CreateFolder adds a sidebar folder and persists it. A plain name creates a
// top-level folder; a "parent/child" path creates the missing path segments
// up to MaxFolderDepth levels.
func (s *AppState) CreateFolder(c *ui.Context, name string) error {
	path := NormalizeFolderPath(name)
	if strings.Contains(path, folderSeparator) {
		parts := strings.Split(path, folderSeparator)
		if len(parts) > MaxFolderDepth {
			return errors.New(tr("文件夹嵌套最多支持 3 层"))
		}
		for _, part := range parts {
			if _, err := validateFolderName(part); err != nil {
				return err
			}
		}
		folders := s.FolderList()
		prefix := ""
		for i, part := range parts {
			next := joinFolderPath(prefix, part)
			if folderInList(folders, next) {
				if i == len(parts)-1 {
					return errors.New(tr("已存在同名文件夹"))
				}
				prefix = next
				continue
			}
			for _, f := range folders {
				if FolderParent(f) == prefix && strings.EqualFold(FolderBaseName(f), part) {
					return errors.New(tr("已存在同名文件夹"))
				}
			}
			folders = append(folders, next)
			prefix = next
		}
		s.saveFolderPrefs(c, folders)
		s.Debugf("folder", tr("创建连接文件夹：%s"), path)
		return nil
	}
	return s.CreateFolderIn(c, "", name)
}

// CreateFolderIn adds a sidebar folder below parent ("" creates a top-level
// folder). Nesting is capped at MaxFolderDepth levels.
func (s *AppState) CreateFolderIn(c *ui.Context, parent, name string) error {
	parent = NormalizeFolderPath(parent)
	clean, err := validateFolderName(name)
	if err != nil {
		return err
	}
	folders := s.FolderList()
	if parent != "" {
		if !folderInList(folders, parent) {
			return errors.New(tr("父文件夹不存在"))
		}
		if FolderDepth(parent) >= MaxFolderDepth {
			return errors.New(tr("文件夹嵌套最多支持 3 层"))
		}
	}
	full := joinFolderPath(parent, clean)
	if FolderDepth(full) > MaxFolderDepth {
		return errors.New(tr("文件夹嵌套最多支持 3 层"))
	}
	for _, f := range folders {
		if FolderParent(f) == parent && strings.EqualFold(FolderBaseName(f), clean) {
			return errors.New(tr("已存在同名文件夹"))
		}
	}
	folders = append(folders, full)
	s.saveFolderPrefs(c, folders)
	s.Debugf("folder", tr("创建连接文件夹：%s"), full)
	return nil
}

// RenameFolder renames a folder's leaf name and reassigns every connection
// and subfolder inside it to the renamed path. newName is the new leaf name
// (for top-level folders this is the same as the full new name).
func (s *AppState) RenameFolder(c *ui.Context, oldName, newName string) error {
	oldPath := NormalizeFolderPath(oldName)
	clean, err := validateFolderName(newName)
	if err != nil {
		return err
	}
	folders := s.FolderList()
	if !folderInList(folders, oldPath) {
		return errors.New(tr("文件夹不存在"))
	}
	parent := FolderParent(oldPath)
	newPath := joinFolderPath(parent, clean)
	if oldPath == newPath {
		return nil
	}
	for _, f := range folders {
		if f != oldPath && !strings.HasPrefix(f, oldPath+folderSeparator) &&
			FolderParent(f) == parent && strings.EqualFold(FolderBaseName(f), clean) {
			return errors.New(tr("已存在同名文件夹"))
		}
	}
	rewritten := make([]string, 0, len(folders))
	for _, f := range folders {
		switch {
		case f == oldPath:
			rewritten = append(rewritten, newPath)
		case strings.HasPrefix(f, oldPath+folderSeparator):
			rewritten = append(rewritten, newPath+strings.TrimPrefix(f, oldPath))
		default:
			rewritten = append(rewritten, f)
		}
	}
	s.saveFolderPrefs(c, rewritten)
	s.rewriteProfilesFolder(c, func(folder string) string {
		switch {
		case folder == oldPath:
			return newPath
		case strings.HasPrefix(folder, oldPath+folderSeparator):
			return newPath + strings.TrimPrefix(folder, oldPath)
		default:
			return folder
		}
	})
	s.Debugf("folder", tr("重命名连接文件夹：%s → %s"), oldPath, newPath)
	return nil
}

// DeleteFolder removes a folder and moves its connections and subfolders up
// one level (to the top level when deleting a top-level folder). Connections
// themselves are never deleted.
func (s *AppState) DeleteFolder(c *ui.Context, name string) {
	path := NormalizeFolderPath(name)
	if path == "" {
		return
	}
	folders := s.FolderList()
	if !folderInList(folders, path) {
		return
	}
	parent := FolderParent(path)
	kept := make([]string, 0, len(folders))
	for _, f := range folders {
		if f == path {
			continue
		}
		if strings.HasPrefix(f, path+folderSeparator) {
			kept = append(kept, joinFolderPath(parent, strings.TrimPrefix(f, path+folderSeparator)))
		} else {
			kept = append(kept, f)
		}
	}
	s.saveFolderPrefs(c, kept)
	s.rewriteProfilesFolder(c, func(folder string) string {
		switch {
		case folder == path:
			return parent
		case strings.HasPrefix(folder, path+folderSeparator):
			return joinFolderPath(parent, strings.TrimPrefix(folder, path+folderSeparator))
		default:
			return folder
		}
	})
	s.Debugf("folder", tr("删除连接文件夹：%s"), path)
}

// rewriteProfilesFolder applies fn to each profile's folder, persists
// connections.json once when anything changed, and returns whether it did.
func (s *AppState) rewriteProfilesFolder(c *ui.Context, fn func(string) string) bool {
	profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
	changed := false
	for i := range profiles {
		old := NormalizeFolderPath(profiles[i].Folder)
		next := NormalizeFolderPath(fn(old))
		if profiles[i].Folder != next {
			profiles[i].Folder = next
			changed = true
		}
	}
	if !changed {
		return false
	}
	s.Profiles.Set(profiles)
	s.SaveProfiles(c)
	return true
}

// MoveProfileToFolder assigns a connection to a folder ("" moves it back to
// the top level) and persists connections.json. Moving does not change the
// connection configuration and works even while connected.
func (s *AppState) MoveProfileToFolder(c *ui.Context, profileID, folder string) {
	s.MoveProfilesToFolder(c, []string{profileID}, folder)
}

// MoveProfilesToFolder assigns several connections to one folder in a single
// write. Unknown folders and profile IDs are ignored.
func (s *AppState) MoveProfilesToFolder(c *ui.Context, profileIDs []string, folder string) {
	folder = NormalizeFolderPath(folder)
	if folder != "" && !folderInList(s.FolderList(), folder) {
		return
	}
	wanted := make(map[string]bool, len(profileIDs))
	for _, id := range profileIDs {
		wanted[id] = true
	}
	if len(wanted) == 0 {
		return
	}
	profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
	moved := make([]string, 0, len(profileIDs))
	for i := range profiles {
		if !wanted[profiles[i].ID] {
			continue
		}
		current := NormalizeFolderPath(profiles[i].Folder)
		if current == folder {
			continue
		}
		profiles[i].Folder = folder
		moved = append(moved, profiles[i].ID)
	}
	if len(moved) == 0 {
		return
	}
	s.Profiles.Set(profiles)
	s.SaveProfiles(c)
	for _, id := range moved {
		s.Debugf("folder", tr("移动连接 %s 到文件夹：%s"), id, folder)
	}
}

// MoveFolder moves a folder subtree under newParent ("" for the top level)
// without changing connections. It rejects cycles and nesting deeper than
// MaxFolderDepth.
func (s *AppState) MoveFolder(c *ui.Context, path, newParent string) error {
	path = NormalizeFolderPath(path)
	newParent = NormalizeFolderPath(newParent)
	folders := s.FolderList()
	if path == "" || !folderInList(folders, path) {
		return errors.New(tr("文件夹不存在"))
	}
	if newParent != "" && !folderInList(folders, newParent) {
		return errors.New(tr("父文件夹不存在"))
	}
	if newParent == path || strings.HasPrefix(newParent, path+folderSeparator) {
		return errors.New(tr("不能将文件夹移动到自身或其子文件夹"))
	}
	if newParent == FolderParent(path) {
		return nil
	}
	base := FolderBaseName(path)
	if FolderDepth(newParent)+1 > MaxFolderDepth {
		return errors.New(tr("文件夹嵌套最多支持 3 层"))
	}
	maxDepth := FolderDepth(path)
	for _, f := range folders {
		if strings.HasPrefix(f, path+folderSeparator) {
			if depth := FolderDepth(f); depth > maxDepth {
				maxDepth = depth
			}
		}
	}
	if FolderDepth(newParent)+1+(maxDepth-FolderDepth(path)) > MaxFolderDepth {
		return errors.New(tr("文件夹嵌套最多支持 3 层"))
	}
	newPath := joinFolderPath(newParent, base)
	if newPath == path {
		return nil
	}
	for _, f := range folders {
		if f == path || strings.HasPrefix(f, path+folderSeparator) {
			continue
		}
		if FolderParent(f) == newParent && strings.EqualFold(FolderBaseName(f), base) {
			return errors.New(tr("已存在同名文件夹"))
		}
	}
	rewritten := make([]string, 0, len(folders))
	for _, f := range folders {
		switch {
		case f == path:
			rewritten = append(rewritten, newPath)
		case strings.HasPrefix(f, path+folderSeparator):
			rewritten = append(rewritten, newPath+strings.TrimPrefix(f, path))
		default:
			rewritten = append(rewritten, f)
		}
	}
	s.saveFolderPrefs(c, rewritten)
	s.rewriteProfilesFolder(c, func(folder string) string {
		switch {
		case folder == path:
			return newPath
		case strings.HasPrefix(folder, path+folderSeparator):
			return newPath + strings.TrimPrefix(folder, path)
		default:
			return folder
		}
	})
	s.Debugf("folder", tr("移动连接文件夹：%s → %s"), path, newPath)
	return nil
}
