// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// deleteConfirmWord returns the word the user must type to confirm a
// destructive delete operation on a writable connection.
func deleteConfirmWord() string { return tr("确认") }

// deleteConfirmOK reports whether the confirmation word was typed exactly.
func deleteConfirmOK(input *ui.Signal[string]) bool {
	return strings.TrimSpace(input.Get()) == deleteConfirmWord()
}

// deleteConfirmField renders the mandatory secondary confirmation input for
// destructive delete operations. The target resource name is shown as
// selectable text with a copy button so long names can be copied instead of
// retyped; the confirm button stays disabled until the user types the word.
func deleteConfirmField(input *ui.Signal[string], resourceLabel, want string) {
	confirmWord := deleteConfirmWord()
	copiedNote := ui.NewSignal("")
	ui.Column().Style(
		s.Gap(space1), s.Padding(space2, space3), s.Radius(radiusMd),
		s.Background(s.Palette.Danger.Alpha(0.1)),
	).Children(func() {
		ui.Row().Style(s.Gap(space2), s.Align(s.Center)).Children(func() {
			ui.Text(fmt.Sprintf("%s：%s", resourceLabel, want)).
				Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Medium), s.Width(s.Fill)).Selectable()
			ui.Button(tr("复制资源名")).Style(smallBtn).OnClick(func() {
				ui.Current().WriteClipboard(want)
				copiedNote.Set(trf("已复制到剪贴板，可在下方粘贴（%s）", pasteShortcutLabel()))
			})
		})
		ui.Textf("%s", copiedNote).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success))
		ui.Text(fmt.Sprintf(tr("删除操作不可恢复：请输入“%s”以继续。"), confirmWord)).
			Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Danger), s.LineHeight(1.5))
		ui.TextInput(input).Placeholder(confirmWord).Label(tr("输入确认以删除")).Style(s.Width(s.Fill))
	})
}
