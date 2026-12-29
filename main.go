// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/i18n"
	"mygo-esduo/state"
	"mygo-esduo/storage"
	uiapp "mygo-esduo/ui"
	"mygo-esduo/update"
)

func main() {
	store, err := storage.DefaultStore()
	if err != nil {
		log.Fatalf("初始化配置目录失败：%v", err)
	}
	st := state.New(store)

	// Restore appearance, language and update channel before the window opens.
	prefs := st.Prefs.Peek()
	i18n.Set(prefs.EffectiveLanguage())
	// Pin the native appearance (title bar, window buttons, menus) to the
	// saved theme's light/dark family; Root installs the window palette.
	mygo.Theme.SetSource(uiapp.ThemeSourceFor(prefs.Theme))
	mygo.Updater.SetPrereleases(prefs.EffectiveUpdateChannel() == update.ChannelPrerelease)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "EsDuo",
			Width:     1380,
			Height:    880,
			MinWidth:  1040,
			MinHeight: 680,
			// Remember where the user left the window.
			StateKey: "main",
			Content:  ui.View(func() { uiapp.Root(st) }),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
