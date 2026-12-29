// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/i18n"
	"mygo-esduo/state"
	"mygo-esduo/storage"
	"mygo-esduo/update"
)

var (
	updateChannels    = []string{update.ChannelStable, update.ChannelPrerelease}
	languageOptions   = []string{i18n.LanguageChinese, i18n.LanguageEnglish}
	autoLockOptions   = []string{"0", "1", "5", "15", "30", "60"}
	appIconOptions    = []string{"default", "dark", "light", "mono", "custom"}
	fontFamilyOptions = []string{"system", "sans", "serif", "mono"}
	opacityOptions    = []string{"1", "0.95", "0.9", "0.85", "0.8", "0.75"}
	fontScaleOptions  = []string{"0.8", "0.9", "1", "1.1", "1.2", "1.3", "1.4"}
)

func languageLabel(v string) string {
	if v == i18n.LanguageEnglish {
		return "English"
	}
	return "中文"
}

func updateChannelLabel(v string) string {
	if v == update.ChannelPrerelease {
		return tr("预发布版（Beta）")
	}
	return tr("稳定版")
}

func appIconLabel(v string) string {
	switch v {
	case "custom":
		return tr("自定义")
	case "dark":
		return tr("深色")
	case "light":
		return tr("浅色")
	case "mono":
		return tr("单色")
	default:
		return tr("默认")
	}
}

func fontFamilyLabel(v string) string {
	switch v {
	case "sans":
		return tr("无衬线（Sans）")
	case "serif":
		return tr("衬线（Serif）")
	case "mono":
		return tr("等宽（Monospace）")
	default:
		return tr("系统默认")
	}
}

func autoLockLabel(v string) string {
	if v == "" || v == "0" {
		return tr("关闭")
	}
	return v + tr(" 分钟")
}

// percentLabel formats a scale value such as 0.9 as "90%".
func percentLabel(v string) string {
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return v
	}
	return fmt.Sprintf("%.0f%%", f*100)
}

func formatScaleKey(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// formatPercentKey formats a scale multiplier as editable percent text.
func formatPercentKey(v float64) string {
	return fmt.Sprintf("%.0f", math.Round(v*100))
}

// parsePercentSetting parses a user-entered percent value (optionally with a
// trailing %) into a multiplier, rejecting values outside [minPct, maxPct].
func parsePercentSetting(raw string, minPct, maxPct float64) (float64, error) {
	text := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "%"))
	if text == "" {
		return 0, strconv.ErrSyntax
	}
	pct, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(pct) || math.IsInf(pct, 0) || pct < minPct || pct > maxPct {
		return 0, strconv.ErrRange
	}
	return pct / 100, nil
}

// settingItem stacks one setting vertically: its label, its control and an
// optional hint, all left-aligned from top to bottom.
func settingItem(label, hint string, control func()) {
	ui.Column().Style(s.Width(s.Fill), s.Direction(s.Vertical), s.Align(s.Start), s.Gap(space1)).Children(func() {
		labelledText(label, hint, fieldLabelStyle)
		control()
		inlineHint(hint, s.LineHeight(1.5), s.Width(s.Fill))
	})
}

// settingsCard renders one settings group as a vertical card with a title,
// optional description and its items stacked top to bottom.
func settingsCard(title, desc string, body func()) {
	ui.Column().Style(cardCol, s.Direction(s.Vertical), s.Align(s.Start), s.Gap(space2)).Children(func() {
		labelledText(title, desc, s.Of(cardTitle))
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		ui.Column().Style(s.Width(s.Fill), s.Direction(s.Vertical), s.Align(s.Start), s.Gap(space4)).Children(body)
	})
}

// themePreviewTheme returns the theme whose palette a preview card shows for
// key. "system" previews the window's current appearance.
func themePreviewTheme(key string, systemDark bool) *ui.Theme {
	if t := customTheme(key); t != nil {
		return t
	}
	switch key {
	case themeDark:
		return ui.DarkTheme()
	case themeLight:
		return ui.LightTheme()
	default:
		if systemDark {
			return ui.DarkTheme()
		}
		return ui.LightTheme()
	}
}

// themePreviewGrid renders one selectable miniature window per theme so the
// palette can be compared before it is applied.
func themePreviewGrid(selected *ui.Signal[string]) {
	ui.Dynamic(func() {
		systemDark := false
		if c := ui.Current(); c != nil {
			if t := c.Theme(); t != nil {
				systemDark = t.Dark
			}
		}
		// themeCard renders one selectable miniature window for key.
		themeCard := func(key string) {
			preview := themePreviewTheme(key, systemDark)
			bg, surface, border := preview.Background, preview.Surface, preview.Border
			accent, text, muted := preview.Accent, preview.Text, preview.TextMuted
			selectedAttr := func() bool { return selected.Get() == key }
			ui.Column().Style(s.Width(146), s.Gap(space1)).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill), s.Height(84), s.Radius(radiusLg), s.Overflow(s.Clip),
					s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
					s.Cursor(s.CursorPointer),
					s.When(selectedAttr,
						s.BorderWidth(2), s.BorderColor(accent),
						s.Shadow(s.BoxShadow{Blur: 10, Color: accent.Alpha(0.28)}),
					),
				).Label(tr("主题：") + themeLabel(key)).Tooltip(themeLabel(key)).OnClick(func() {
					selected.Set(key)
				}).Children(func() {
					if key == themeSystem {
						// Follow-system preview: a split miniature window, half
						// dark (black) and half light (white), so it reads as
						// both appearances instead of only the current one.
						dark := ui.DarkTheme()
						light := ui.LightTheme()
						miniHalf := func(t *ui.Theme) {
							ui.Column().Style(
								s.Grow(1), s.Height(s.Fill), s.Background(t.Background),
								s.Direction(s.Vertical),
							).Children(func() {
								ui.Row().Style(
									s.Width(s.Fill), s.Height(17), s.Padding(0, space1),
									s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
									s.Background(t.Surface), s.BorderWidth(0, 0, 1, 0), s.BorderColor(t.Border),
								).Children(func() {
									for i := 0; i < 3; i++ {
										ui.Box().Style(s.Width(4), s.Height(4), s.Radius(2), s.Background(t.TextMuted.Alpha(0.55)))
									}
								})
								ui.Column().Style(
									s.Grow(1), s.Width(s.Fill), s.Padding(space2, space1), s.Gap(space1),
									s.Direction(s.Vertical),
								).Children(func() {
									ui.Box().Style(s.Width(20), s.Height(4), s.Radius(2), s.Background(t.Text.Alpha(0.75)))
									ui.Box().Style(s.Width(28), s.Height(4), s.Radius(2), s.Background(t.TextMuted.Alpha(0.55)))
									ui.Box().Style(s.Width(16), s.Height(8), s.Radius(radiusSm), s.Background(t.Accent))
								})
							})
						}
						ui.Row().Style(
							s.Width(s.Fill), s.Height(s.Fill), s.Direction(s.Horizontal),
						).Children(func() {
							miniHalf(dark)
							miniHalf(light)
						})
						return
					}
					// Miniature title bar with the three macOS-style dots.
					ui.Row().Style(
						s.Width(s.Fill), s.Height(17), s.Padding(0, space2),
						s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1),
						s.Background(surface), s.BorderWidth(0, 0, 1, 0), s.BorderColor(border),
					).Children(func() {
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(radiusSm), s.Background(s.RGBA(255, 95, 86, 0.9)))
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(radiusSm), s.Background(s.RGBA(255, 189, 46, 0.9)))
						ui.Box().Style(s.Width(6), s.Height(6), s.Radius(radiusSm), s.Background(s.RGBA(39, 201, 63, 0.9)))
					})
					ui.Row().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
						// Sidebar column.
						ui.Column().Style(
							s.Width(34), s.Height(s.Fill), s.Padding(space2, space1), s.Gap(space1),
							s.Background(surface), s.BorderWidth(0, 1, 0, 0), s.BorderColor(border),
						).Children(func() {
							for i := 0; i < 3; i++ {
								ui.Box().Style(s.Width(20), s.Height(4), s.Radius(2), s.Background(muted.Alpha(0.45)))
							}
						})
						// Content column: title line, body line, primary action
						// and tiny semantic swatches so themes differing mainly in
						// accent / success / warning colors read at a glance.
						ui.Column().Style(s.Grow(1), s.Gap(space1), s.Padding(space2, space2), s.Background(bg)).Children(func() {
							ui.Box().Style(s.Width(42), s.Height(6), s.Radius(radiusSm), s.Background(text.Alpha(0.78)))
							ui.Box().Style(s.Width(60), s.Height(4), s.Radius(2), s.Background(muted.Alpha(0.5)))
							ui.Row().Style(s.Direction(s.Horizontal), s.Gap(space1), s.Align(s.Center)).Children(func() {
								ui.Box().Style(s.Width(26), s.Height(10), s.Radius(5), s.Background(accent))
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(preview.Success))
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(preview.Warning))
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(preview.Danger))
							})
						})
					})
				})
				ui.Dynamic(func() {
					if !selectedAttr() {
						return
					}
					// Non-color selection cue: accent check badge at the card's
					// top-right corner, clickable like the card itself.
					ui.Box().Style(
						s.Position(s.Absolute), s.Right(6), s.Top(6),
						s.Width(18), s.Height(18), s.Radius(9),
						s.Background(s.Palette.Accent), s.BorderWidth(1), s.BorderColor(s.Palette.AccentText),
						s.Align(s.Center), s.Justify(s.Center),
						s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: s.RGBA(0, 0, 0, 0.25)}),
					).OnClick(func() { selected.Set(key) }).Children(func() {
						ui.Text("✓").Style(s.FontSize(fs(fontCaption)), s.FontWeight(s.Bold), s.LineHeight(1), s.TextColor(s.Palette.AccentText))
					})
				})
				ui.Text(themeLabel(key)).Style(
					s.FontSize(fs(fontBody)),
					s.When(selectedAttr, s.TextColor(s.Palette.Accent), s.FontWeight(s.Medium)),
				)
			})
		}
		// themeGroup renders a titled section with one row of preview cards.
		themeGroup := func(title string, modes []string) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
				ui.Text(title).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				ui.Row().Style(s.Width(s.Fill), s.Gap(space3), s.Wrap(true)).Children(func() {
					for _, mode := range modes {
						themeCard(mode)
					}
				})
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(space4)).Children(func() {
			themeGroup(tr("系统主题"), []string{themeSystem})
			ui.Show(func() bool { return selected.Get() == themeSystem }, func() {
				ui.Text(tr("跟随系统：按系统外观自动在浅色 / 深色主题间切换")).Style(hintStyle).Tooltip(tr("系统切换浅色 / 深色外观时，应用标题栏、菜单与界面配色同步切换。"))
			})
			themeGroup(tr("浅色主题"), lightThemeModes)
			themeGroup(tr("深色主题"), darkThemeModes)
		})
	})
}

// settingsCategory is one entry of the settings navigation. keywords lets
// the search field find a category by related terms in both languages.
type settingsCategory struct {
	key, label string
	keywords   []string
	matches    func(query string) bool
}

func newSettingsCategory(key, label string, keywords ...string) settingsCategory {
	c := settingsCategory{key: key, label: label, keywords: keywords}
	c.matches = func(query string) bool {
		q := strings.ToLower(strings.TrimSpace(query))
		if q == "" {
			return true
		}
		if strings.Contains(strings.ToLower(c.label), q) {
			return true
		}
		for _, k := range c.keywords {
			if strings.Contains(strings.ToLower(k), q) {
				return true
			}
		}
		return false
	}
	return c
}

// applyThemeMode switches the native appearance and the window palette when
// the app is running. Headless testers and pre-Run calls skip the native
// switch (main applies the saved theme before the window opens); the window
// palette is still applied so tests can exercise theme switching.
func applyThemeMode(mode string) {
	applyThemeModeWithFont(mode, "")
}

// applyThemeModeWithFont applies mode together with the chosen font family.
func applyThemeModeWithFont(mode, fontFamily string) {
	if mygo.App.IsReady() {
		mygo.Theme.SetSource(ThemeSourceFor(mode))
	}
	applyWindowTheme(ui.Current(), mode, fontFamily)
}

// settingsDialog renders the app settings. The dialog is split into a
// searchable category navigation column and a scrollable content pane whose
// items all stack top to bottom, so related options stay together as the page
// grows.
func settingsDialog(st *state.AppState, open *ui.Signal[bool]) {
	// The clear-password confirmation and changelog dialogs sit on top of the
	// settings dialog; their open signals and the callback that resets the
	// app lock fields in the settings form live outside the dialog body so
	// the nested dialogs can trigger them.
	clearLockOpen := ui.NewSignal(false)
	changelogOpen := ui.NewSignal(false)
	var afterClearLock func()
	ui.Show(open, func() {
		c := ui.Current()
		prefs := st.Prefs.Peek()

		category := ui.NewSignal("general")
		search := ui.NewSignal("")
		theme := ui.NewSignal(themeModes[themeIndex(prefs.Theme)])
		appIcon := ui.NewSignal(prefs.EffectiveAppIcon())
		customIconVer := ui.NewSignal(0)
		backgroundImage := ui.NewSignal(prefs.BackgroundImage)
		backgroundVer := ui.NewSignal(0)
		fontFamily := ui.NewSignal(prefs.EffectiveFontFamily())
		fontScale := ui.NewSignal(formatPercentKey(prefs.EffectiveFontScale()))
		zoom := ui.NewSignal(formatPercentKey(prefs.EffectiveZoom()))
		language := ui.NewSignal(prefs.EffectiveLanguage())
		opacity := ui.NewSignal(formatPercentKey(prefs.EffectiveWindowOpacity()))
		logRetention := ui.NewSignal(strconv.Itoa(prefs.EffectiveLogRetentionDays()))
		defaultSize := ui.NewSignal(strconv.Itoa(prefs.EffectiveDefaultSize()))
		autoConnect := ui.NewSignal(prefs.AutoConnect)
		debugMode := ui.NewSignal(prefs.DebugMode)
		autoCheck := ui.NewSignal(prefs.AutoCheckEnabled())
		channel := ui.NewSignal(prefs.EffectiveUpdateChannel())
		updateMirror := ui.NewSignal(prefs.UpdateMirror)
		lockCurrent := ui.NewSignal("")
		lockNew := ui.NewSignal("")
		lockConfirm := ui.NewSignal("")
		lockNotice := ui.NewSignal("")
		autoLock := ui.NewSignal(strconv.Itoa(prefs.EffectiveAutoLockMinutes()))
		biometricUnlock := ui.NewSignal(prefs.EffectiveBiometricUnlock())
		settingsNotice := ui.NewSignal("")
		formErr := ui.NewSignal("")

		// loadForm copies persisted preferences into the form signals.
		loadForm := func(p storage.Preferences) {
			theme.Set(themeModes[themeIndex(p.Theme)])
			appIcon.Set(p.EffectiveAppIcon())
			customIconVer.Set(customIconVer.Peek() + 1)
			backgroundImage.Set(p.BackgroundImage)
			backgroundVer.Set(backgroundVer.Peek() + 1)
			fontFamily.Set(p.EffectiveFontFamily())
			fontScale.Set(formatPercentKey(p.EffectiveFontScale()))
			zoom.Set(formatPercentKey(p.EffectiveZoom()))
			language.Set(p.EffectiveLanguage())
			opacity.Set(formatPercentKey(p.EffectiveWindowOpacity()))
			logRetention.Set(strconv.Itoa(p.EffectiveLogRetentionDays()))
			defaultSize.Set(strconv.Itoa(p.EffectiveDefaultSize()))
			autoConnect.Set(p.AutoConnect)
			debugMode.Set(p.DebugMode)
			autoCheck.Set(p.AutoCheckEnabled())
			channel.Set(p.EffectiveUpdateChannel())
			updateMirror.Set(p.UpdateMirror)
			autoLock.Set(strconv.Itoa(p.EffectiveAutoLockMinutes()))
			biometricUnlock.Set(p.EffectiveBiometricUnlock())
		}
		afterClearLock = func() {
			lockCurrent.Set("")
			lockNew.Set("")
			lockConfirm.Set("")
			autoLock.Set("0")
			formErr.Set("")
			lockNotice.Set(tr("已清除应用锁密码，自动锁定已关闭"))
		}

		resetDefaults := func() {
			loadForm(storage.Preferences{})
			settingsNotice.Set("")
			lockCurrent.Set("")
			lockNew.Set("")
			lockConfirm.Set("")
			lockNotice.Set("")
			formErr.Set("")
		}

		// apply validates the form and persists every setting without closing
		// the dialog; save closes it after a successful apply.
		apply := func() bool {
			size, err := strconv.Atoi(strings.TrimSpace(defaultSize.Peek()))
			if err != nil || size < 1 || size > storage.MaxPageSize {
				formErr.Set(fmt.Sprintf(tr("默认每页条数需为 1–%d 的整数"), storage.MaxPageSize))
				return false
			}
			autoLockMins, err := strconv.Atoi(strings.TrimSpace(autoLock.Peek()))
			if err != nil || autoLockMins < 0 || autoLockMins > storage.MaxAutoLockMinutes {
				formErr.Set(fmt.Sprintf(tr("无操作自动锁定时间无效（0–%d 分钟）"), storage.MaxAutoLockMinutes))
				return false
			}
			if lockNew.Peek() != "" {
				if lockNew.Peek() != lockConfirm.Peek() {
					formErr.Set(tr("两次输入的应用锁密码不一致"))
					return false
				}
				if err := st.SetAppLockPassword(c, lockCurrent.Peek(), lockNew.Peek()); err != nil {
					formErr.Set(err.Error())
					return false
				}
				lockCurrent.Set("")
				lockNew.Set("")
				lockConfirm.Set("")
				lockNotice.Set(tr("应用锁密码已更新"))
			}
			if autoLockMins > 0 && !st.AppLockSet.Peek() {
				formErr.Set(tr("请先设置应用锁密码，再开启自动锁定"))
				return false
			}
			fScale, ferr := parsePercentSetting(fontScale.Peek(), storage.MinFontScale*100, storage.MaxFontScale*100)
			if ferr != nil {
				formErr.Set(fmt.Sprintf(tr("字体大小需为 %d–%d 的百分比"), int(math.Round(storage.MinFontScale*100)), int(math.Round(storage.MaxFontScale*100))))
				return false
			}
			zVal, zerr := parsePercentSetting(zoom.Peek(), storage.MinZoom*100, storage.MaxZoom*100)
			if zerr != nil {
				formErr.Set(fmt.Sprintf(tr("界面缩放需为 %d–%d 的百分比"), int(math.Round(storage.MinZoom*100)), int(math.Round(storage.MaxZoom*100))))
				return false
			}
			oVal, oerr := parsePercentSetting(opacity.Peek(), 50, 100)
			if oerr != nil {
				formErr.Set(tr("窗口透明度需为 50–100 的百分比"))
				return false
			}
			logDays, lerr := strconv.Atoi(strings.TrimSpace(logRetention.Peek()))
			if lerr != nil || logDays < storage.MinLogRetentionDays || logDays > storage.MaxLogRetentionDays {
				formErr.Set(fmt.Sprintf(tr("日志保留周期需为 %d–%d 天的整数"), storage.MinLogRetentionDays, storage.MaxLogRetentionDays))
				return false
			}
			if backgroundImage.Peek() && !hasBackgroundImage(st.Store.Dir) {
				formErr.Set(tr("请先选择背景图图片"))
				return false
			}
			if appIcon.Peek() == appIconCustom && !hasCustomIcon(st.Store.Dir) {
				formErr.Set(tr("请选择自定义图标图片"))
				return false
			}
			formErr.Set("")
			np := st.Prefs.Peek()
			np.Theme = theme.Peek()
			np.AppIcon = appIcon.Peek()
			np.BackgroundImage = backgroundImage.Peek()
			np.FontFamily = fontFamily.Peek()
			np.FontScale = fScale
			np.Zoom = zVal
			np.Language = language.Peek()
			i18n.Set(np.EffectiveLanguage())
			np.WindowOpacity = oVal
			np.LogRetentionDays = logDays
			np.DefaultSize = size
			np.AutoConnect = autoConnect.Peek()
			np.DebugMode = debugMode.Peek()
			ac := autoCheck.Peek()
			np.AutoCheckUpdates = &ac
			np.UpdateChannel = channel.Peek()
			mirrorVal := strings.TrimSpace(updateMirror.Peek())
			if mirrorVal != "" {
				if err := update.ValidateMirror(mirrorVal); err != nil {
					formErr.Set(err.Error())
					return false
				}
			}
			np.UpdateMirror = mirrorVal
			np.AutoLockMinutes = autoLockMins
			bu := biometricUnlock.Peek()
			np.BiometricUnlock = &bu
			st.UpdatePrefs(c, np)
			st.SetDebugEnabled(np.DebugMode)
			mygo.Updater.SetPrereleases(np.EffectiveUpdateChannel() == update.ChannelPrerelease)
			applyDisplayPrefs(c, np, st.Store.Dir)
			if st.Debug != nil {
				st.Debug.SetRetentionDays(np.EffectiveLogRetentionDays())
			}
			st.Debugf("settings", tr("保存设置：主题=%s 字体=%s 语言=%s 默认每页=%d 自动连接=%v 调试模式=%v 应用锁=%v 自动锁定=%d分钟"),
				np.Theme, np.EffectiveFontFamily(), np.EffectiveLanguage(), np.EffectiveDefaultSize(),
				np.AutoConnect, np.DebugMode, st.AppLockSet.Peek(), np.AutoLockMinutes)
			return true
		}

		save := func() {
			if !apply() {
				return
			}
			open.Set(false)
			c.Toast(tr("设置已保存"))
		}
		applyOnly := func() {
			if !apply() {
				return
			}
			settingsNotice.Set(tr("设置已应用"))
			c.Toast(tr("设置已应用"))
		}

		// pickBackgroundImage asks for a local PNG / JPEG and stores it as the
		// config-dir background image for the window backdrop.
		pickBackgroundImage := func() {
			go func() {
				paths, derr := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Title: tr("选择背景图"),
					Filters: []mygo.FileFilter{
						{Name: tr("图片文件"), Extensions: []string{"png", "jpg", "jpeg"}},
						{Name: tr("所有文件"), Extensions: []string{"*"}},
					},
				})
				if derr != nil || len(paths) == 0 {
					return
				}
				data, rerr := readBackgroundImage(paths[0])
				if rerr == nil {
					rerr = saveBackgroundImage(st.Store.Dir, data)
				}
				c.Post(func() {
					if rerr != nil {
						c.AddToast(ui.Toast{Title: tr("设置背景图失败"), Description: rerr.Error(), Type: "error"})
						return
					}
					backgroundImage.Set(true)
					backgroundVer.Set(backgroundVer.Peek() + 1)
					settingsNotice.Set(tr("已选择背景图，点击应用或保存设置生效"))
					c.Toast(tr("已选择背景图"))
				})
			}()
		}
		clearBackgroundImage := func() {
			if err := removeBackgroundImage(st.Store.Dir); err != nil {
				c.AddToast(ui.Toast{Title: tr("清除背景图失败"), Description: err.Error(), Type: "error"})
				return
			}
			backgroundImage.Set(false)
			backgroundVer.Set(backgroundVer.Peek() + 1)
			settingsNotice.Set(tr("已清除背景图，点击应用或保存设置生效"))
			c.Toast(tr("已清除背景图"))
		}

		// pickCustomIcon asks for a local PNG / JPEG, crops it to a square
		// 512px PNG saved in the config dir, and selects the custom icon.
		pickCustomIcon := func() {
			go func() {
				paths, derr := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Title: tr("选择自定义图标"),
					Filters: []mygo.FileFilter{
						{Name: tr("图片文件"), Extensions: []string{"png", "jpg", "jpeg"}},
						{Name: tr("所有文件"), Extensions: []string{"*"}},
					},
				})
				if derr != nil || len(paths) == 0 {
					return
				}
				data, rerr := os.ReadFile(paths[0])
				if rerr == nil {
					rerr = saveCustomIcon(st.Store.Dir, data)
				}
				c.Post(func() {
					if rerr != nil {
						c.AddToast(ui.Toast{Title: tr("设置自定义图标失败"), Description: rerr.Error(), Type: "error"})
						return
					}
					appIcon.Set(appIconCustom)
					customIconVer.Set(customIconVer.Peek() + 1)
					settingsNotice.Set(tr("已选择自定义图标，点击应用或保存设置生效"))
					c.Toast(tr("已选择自定义图标"))
				})
			}()
		}

		// exportSettings writes the current preferences to a JSON file the
		// user picks; apply first so the file matches the form.
		exportSettings := func() {
			if !apply() {
				return
			}
			data, err := exportSettingsJSON(st.Prefs.Peek(), time.Now().Format(time.RFC3339))
			if err != nil {
				c.AddToast(ui.Toast{Title: tr("导出设置失败"), Description: err.Error(), Type: "error"})
				return
			}
			go func() {
				path, derr := mygo.Dialog.Save(mygo.SaveDialogOptions{
					Title:       tr("导出设置"),
					DefaultPath: "esduo-settings.json",
				})
				if derr != nil || path == "" {
					return
				}
				werr := os.WriteFile(path, data, 0o600)
				c.Post(func() {
					if werr != nil {
						c.AddToast(ui.Toast{Title: tr("写入设置文件失败"), Description: werr.Error(), Type: "error"})
						return
					}
					settingsNotice.Set(tr("设置已导出到 ") + path)
					c.Toast(tr("设置已导出到 ") + path)
				})
			}()
		}

		// importSettings reads a settings file and applies it right away,
		// keeping the active connection and secrets that are never exported.
		importSettings := func() {
			go func() {
				paths, derr := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Title:   tr("导入设置"),
					Filters: []mygo.FileFilter{{Name: tr("JSON 文件"), Extensions: []string{"json"}}, {Name: tr("所有文件"), Extensions: []string{"*"}}},
				})
				if derr != nil || len(paths) == 0 {
					return
				}
				data, rerr := os.ReadFile(paths[0])
				c.Post(func() {
					if rerr != nil {
						c.AddToast(ui.Toast{Title: tr("读取设置文件失败"), Description: rerr.Error(), Type: "error"})
						return
					}
					imported, ierr := importSettingsJSON(data)
					if ierr != nil {
						c.AddToast(ui.Toast{Title: tr("设置文件格式不正确"), Description: ierr.Error(), Type: "error"})
						return
					}
					cur := st.Prefs.Peek()
					imported.ActiveProfileID = cur.ActiveProfileID
					imported.LastIndex = cur.LastIndex
					imported.SidebarWidth = cur.SidebarWidth
					imported.SidebarCollapsed = cur.SidebarCollapsed
					st.UpdatePrefs(c, imported)
					loadForm(st.Prefs.Peek())
					i18n.Set(imported.EffectiveLanguage())
					applyDisplayPrefs(c, imported, st.Store.Dir)
					settingsNotice.Set(tr("设置已导入并应用"))
					c.Toast(tr("设置已导入"))
				})
			}()
		}

		// feedbackBundle compresses the debug log and opens a new GitHub
		// issue with the environment details prefilled.
		feedbackBundle := func() {
			logText := ""
			if st.Debug != nil {
				if path := st.Debug.Path(); path != "" {
					if data, rerr := os.ReadFile(path); rerr == nil && len(data) > 0 {
						logText = string(data)
						const maxBundleLog = 5 << 20
						if len(logText) > maxBundleLog {
							logText = logText[len(logText)-maxBundleLog:]
						}
					}
				}
				if strings.TrimSpace(logText) == "" {
					if snap := st.Debug.Snapshot(); strings.TrimSpace(snap) != "" {
						logText = snap
					}
				}
			}
			if strings.TrimSpace(logText) == "" {
				logText = tr("(暂无调试日志)") + "\n"
			}
			info := fmt.Sprintf("EsDuo: v%s\nOS: %s/%s\nLanguage: %s\n", st.CurrentVersion(), runtime.GOOS, runtime.GOARCH, i18n.Current())
			path, err := createFeedbackZip(logText, info)
			if err != nil {
				c.AddToast(ui.Toast{Title: tr("压缩日志失败"), Description: err.Error(), Type: "error"})
				return
			}
			c.WriteClipboard(path)
			issueURL := feedbackIssueURL(st.CurrentVersion(), path, info)
			if err := mygo.Shell.OpenExternal(issueURL); err != nil {
				c.AddToast(ui.Toast{Title: tr("无法打开 Issue 页面"), Description: err.Error(), Type: "error"})
				return
			}
			settingsNotice.Set(tr("日志已压缩并复制路径，请在 Issue 页面附加该文件：") + path)
			c.Toast(tr("已打开 Issue 提交页面，压缩日志路径已复制到剪贴板"))
		}

		openLink := func(url, title string) {
			if err := mygo.Shell.OpenExternal(url); err != nil {
				c.AddToast(ui.Toast{Title: title, Description: err.Error(), Type: "error"})
			}
		}

		cats := []settingsCategory{
			newSettingsCategory("general", tr("通用"),
				"通用", "外观", "主题", "主题预览", "颜色", "配色", "theme", "appearance", "应用图标", "图标", "icon",
				"字体", "字型", "font", "字体大小", "字号", "界面缩放", "缩放", "zoom", "界面语言", "语言", "language", "透明度", "不透明度", "opacity", "背景图", "背景", "background",
				"启动", "自动连接", "连接", "startup", "auto connect", "配置目录", "config", "目录",
				"导出", "导入", "export", "import", "应用锁", "密码", "锁定", "自动锁定", "生物识别", "Touch ID",
				"Windows Hello", "app lock", "lock", "password", "biometric"),
			newSettingsCategory("browse", tr("浏览与查询"),
				"浏览", "查询", "每页", "条数", "分页", "默认", "browse", "query", "page", "size"),
			newSettingsCategory("logs", tr("日志"),
				"日志", "调试", "调试模式", "日志保留", "归档", "压缩", "反馈", "反馈问题", "Issue", "log", "debug", "retention", "archive", "feedback", "issue", "zip"),
			newSettingsCategory("about", tr("关于"),
				"关于", "更新", "升级", "版本", "软件更新", "检查更新", "自动检查更新", "更新通道",
				"更新日志", "官网", "GitHub", "赞助", "许可", "开源", "开源许可", "AGPL", "AGPL-3.0", "第三方", "协议",
				"about", "update", "upgrade", "version", "website", "sponsor", "license", "changelog"),
		}

		// Typing in the search box jumps to the first matching category when
		// the current one is filtered out.
		ui.Watch(search.Get, func(q string, _ string) {
			trimmed := strings.TrimSpace(q)
			if trimmed == "" {
				return
			}
			cur := category.Peek()
			first := ""
			found := false
			for _, cat := range cats {
				if !cat.matches(trimmed) {
					continue
				}
				if first == "" {
					first = cat.key
				}
				if cat.key == cur {
					found = true
				}
			}
			if !found && first != "" {
				category.Set(first)
			}
		})

		ui.Column().Style(fillCol).Label(tr("设置")).Children(func() {
			// ---- Header ----
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2), s.Padding(14, 18),
				s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text(tr("设置")).Style(pageTitle)
				ui.Spacer()
				ui.Button(tr("关闭")).Style(ghostBtn).OnClick(func() { open.Set(false) })
			})

			// ---- Body: category nav + content ----
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.Column().Style(
					s.Width(196), s.NoShrink(true), s.Height(s.Fill), s.Padding(space2), s.Gap(space0),
					s.Background(s.Palette.Surface),
					s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.TextInput(search).Placeholder(tr("搜索设置")).Label(tr("搜索设置")).
						Style(s.Width(s.Fill), s.Margin(0, 0, space2, 0))
					ui.Dynamic(func() {
						q := search.Get()
						anyMatched := false
						for _, cat := range cats {
							if !cat.matches(q) {
								continue
							}
							anyMatched = true
							key, label := cat.key, cat.label
							ui.Row().Style(
								s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(7, 10), s.Radius(radiusMd),
								s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.When(func() bool { return category.Get() == key },
									s.Of(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))),
							).Label(label).OnClick(func() { category.Set(key) }).Children(func() {
								ui.Text(label).Style(s.FontSize(fs(fontBody)), s.FontWeight(s.Medium))
							})
						}
						if !anyMatched {
							ui.Text(tr("没有匹配的设置")).Style(hintStyle, s.Padding(6, 8))
						}
					})
				})

				ui.ScrollView().Style(
					s.Grow(1), s.Height(s.Fill), s.MinHeight(0), s.Width(s.Fill),
					s.Direction(s.Vertical), s.Align(s.Start), s.Justify(s.Start),
					s.Padding(16, 18), s.Gap(space3),
				).Children(func() {
					ui.DynamicOn(category.Get, func(key string) {
						switch key {
						case "general":
							// Appearance: theme previews, app icon and language.
							settingsCard(tr("外观"), tr("主题决定配色与原生窗口外观，点击预览卡片即可选择；应用图标作用于 Dock / 任务栏；可设置窗口背景图；界面语言支持中文与 English。"), func() {
								settingItem(tr("主题"), tr("点击卡片预览并选择主题。"), func() {
									themePreviewGrid(theme)
								})
								settingItem(tr("应用图标"), tr("选择默认、深色、浅色、单色图标，或选择本地图片作为自定义图标。"), func() {
									ui.SelectNamed(appIcon, appIconOptions, appIconLabel).Label(tr("应用图标")).Style(s.Width(220))
									ui.Dynamic(func() {
										_ = customIconVer.Get()
										if appIcon.Get() != appIconCustom {
											return
										}
										ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
											if bmp := appIconBitmap(appIconCustom, st.Store.Dir); bmp != nil {
												ui.Image(bmp).Fit(ui.Contain).Style(s.Width(36), s.Height(36), s.Radius(8))
											}
											ui.Button(tr("选择自定义图标…")).Label(tr("选择自定义图标")).OnClick(pickCustomIcon)
											if hasCustomIcon(st.Store.Dir) {
												ui.Text(tr("已加载自定义图标")).Style(hintStyle)
											} else {
												ui.Text(tr("尚未选择自定义图标图片")).Style(hintStyle)
											}
										})
									})
								})
								settingItem(tr("背景图"), tr("选择本地 PNG / JPEG 作为窗口背景（最大 32 MB、8192×8192）；面板以半透明显示，保存或应用后生效。"), func() {
									ui.Dynamic(func() {
										_ = backgroundVer.Get()
										hasImage := backgroundImage.Get() && hasBackgroundImage(st.Store.Dir)
										ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
											if hasImage {
												if bmp := backgroundImageBitmap(st.Store.Dir); bmp != nil {
													ui.Image(bmp).Fit(ui.Cover).Style(s.Width(96), s.Height(54), s.Radius(radiusMd))
												}
												ui.Text(tr("已启用自定义背景图")).Style(hintStyle)
											} else {
												ui.Text(tr("未设置背景图")).Style(hintStyle)
											}
											ui.Button(tr("选择背景图…")).Label(tr("选择背景图")).OnClick(pickBackgroundImage)
											if hasImage || hasBackgroundImage(st.Store.Dir) {
												ui.Button(tr("清除背景图")).Label(tr("清除背景图")).Style(ghostBtn).OnClick(clearBackgroundImage)
											}
										})
									})
								})
								settingItem(tr("界面语言"), "", func() {
									ui.SelectNamed(language, languageOptions, languageLabel).Label(tr("界面语言")).Style(s.Width(220))
								})
							})

							// Display and layout: fonts, sizes, zoom and opacity.
							settingsCard(tr("显示与布局"), tr("字体设置界面文字字体；字体大小缩放界面文字；界面缩放等比放大整个界面（含间距与控件）；透明度调整窗口不透明度。"), func() {
								settingItem(tr("字体"), tr("可选系统默认、无衬线、衬线与等宽字体。"), func() {
									ui.SelectNamed(fontFamily, fontFamilyOptions, fontFamilyLabel).Label(tr("字体")).Style(s.Width(220))
								})
								settingItem(tr("字体大小"), tr("80–140，默认 100"), func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
										ui.TextInput(fontScale).Placeholder("80–140").Label(tr("字体大小")).Style(s.Width(140))
										ui.Text("%").Style(hintStyle)
										ui.Button(tr("重置")).Label(tr("重置字体大小为默认")).Style(ghostBtn).OnClick(func() { fontScale.Set("100") })
									})
								})
								settingItem(tr("界面缩放"), tr("70–160，默认 100"), func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
										ui.TextInput(zoom).Placeholder("70–160").Label(tr("界面缩放")).Style(s.Width(140))
										ui.Text("%").Style(hintStyle)
										ui.Button(tr("重置")).Label(tr("重置界面缩放为默认")).Style(ghostBtn).OnClick(func() { zoom.Set("100") })
									})
								})
								settingItem(tr("窗口透明度"), tr("50–100，默认 100"), func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
										ui.TextInput(opacity).Placeholder("50–100").Label(tr("窗口透明度")).Style(s.Width(140))
										ui.Text("%").Style(hintStyle)
										ui.Button(tr("重置")).Label(tr("重置窗口透明度为默认")).Style(ghostBtn).OnClick(func() { opacity.Set("100") })
									})
								})
							})

							// Startup behaviour.
							settingsCard(tr("启动行为"), tr("默认情况下首次打开不会自动连接任何 Elasticsearch 集群，需要在左侧手动点击“连接”。"), func() {
								ui.Switch(autoConnect, tr("启动时自动连接上次活跃连接（默认关闭）"))
							})

							// Config directory.
							if st.Store != nil {
								settingsCard(tr("配置目录"), tr("connections.json 不保存密码与 API Key；credentials.json（0600）保存 Basic 密码、API Key、应用锁哈希与更新 Token；request_history.json 保存任意请求历史。"), func() {
									kvRow(tr("配置目录"), st.Store.Dir)
									ui.Row().Style(s.Gap(space2)).Children(func() {
										ui.Button(tr("打开配置目录")).Style(smallBtn).OnClick(func() {
											if err := mygo.Shell.OpenPath(st.Store.Dir); err != nil {
												c.AddToast(ui.Toast{Title: tr("无法打开配置目录"), Description: err.Error(), Type: "error"})
											}
										})
									})
								})
							}

							// Export / import settings.
							settingsCard(tr("导出与导入"), tr("导出设置会保存偏好设置为 JSON 文件（不包含密码、API Key、应用锁哈希与更新 Token）；导入后会立即应用文件中的设置。"), func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Button(tr("导出设置")).Style(smallBtn).Tooltip(tr("把当前设置导出为 JSON 文件")).OnClick(exportSettings)
									ui.Button(tr("导入设置")).Style(smallBtn).Tooltip(tr("从 JSON 文件导入设置并立即应用")).OnClick(importSettings)
									ui.Show(func() bool { return settingsNotice.Get() != "" }, func() {
										ui.Text(settingsNotice).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success), s.Wrap(true))
									})
								})
							})

							// App lock: password, idle auto-lock, biometric unlock and immediate lock.
							settingsCard(tr("应用锁"), tr("锁定后会立即断开所有连接并清空工作区标签，只显示锁屏界面；解锁需要输入应用锁密码，或在支持的设备上使用生物识别。应用锁密码仅保存加盐哈希（credentials.json，0600）。"), func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Text(tr("应用锁状态")).Style(fieldLabelStyle)
									ui.Show(st.AppLockSet, func() {
										pill(tr("已设置应用锁密码"), "success")
									})
									ui.Show(func() bool { return !st.AppLockSet.Get() }, func() {
										pill(tr("未设置应用锁密码"), "")
									})
								})
								ui.Show(st.AppLockSet, func() {
									settingItem(tr("当前密码"), tr("修改应用锁密码时需要填写当前密码；清除密码请在清除对话框中输入。"), func() {
										ui.TextInput(lockCurrent).Password(true).Placeholder(tr("当前应用锁密码")).Label(tr("当前应用锁密码")).Style(s.Width(260))
									})
								})
								settingItem(tr("新密码（至少 4 个字符）"), tr("留空表示不修改密码；填写后点击“保存设置”或“应用”生效。"), func() {
									ui.TextInput(lockNew).Password(true).Placeholder(tr("设置新的应用锁密码")).Label(tr("新应用锁密码")).Style(s.Width(260))
								})
								settingItem(tr("确认新密码"), "", func() {
									ui.TextInput(lockConfirm).Password(true).Placeholder(tr("再次输入新密码")).Label(tr("确认新应用锁密码")).Style(s.Width(260))
								})
								settingItem(tr("无操作自动锁定"), tr("超过该时间没有鼠标或键盘操作时自动锁定并断开所有连接；选择“关闭”不自动锁定。需要先设置应用锁密码。"), func() {
									ui.SelectNamed(autoLock, autoLockOptions, autoLockLabel).Label(tr("无操作自动锁定")).Style(s.Width(220))
								})
								settingItem(tr("生物识别解锁"), tr("在支持 ")+biometricName()+tr(" 的设备上，锁屏时可直接使用生物识别快速解锁；关闭后将只使用密码解锁。"), func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
										ui.Switch(biometricUnlock, tr("启用生物识别解锁"))
										ui.Show(st.BiometricAvailable, func() {
											pill(tr("已支持 ")+biometricName(), "success")
										}, func() {
											pill(tr("当前设备不支持"), "")
										})
									})
								})
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Button(tr("立即锁定")).Style(smallBtn).Disabled(func() bool { return !st.AppLockSet.Get() }).
										Tooltip(tr("立即锁定应用并断开所有连接（需先保存应用锁密码）")).OnClick(func() {
										if !apply() {
											return
										}
										st.LockApp(c)
									})
									ui.Show(st.AppLockSet, func() {
										ui.Button(tr("清除应用锁密码")).Style(dangerBtn).Tooltip(tr("打开确认对话框，输入当前密码后清除应用锁密码并关闭自动锁定")).OnClick(func() {
											lockNotice.Set("")
											clearLockOpen.Set(true)
										})
									})
									ui.Show(func() bool { return lockNotice.Get() != "" }, func() {
										ui.Text(lockNotice).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success))
									})
								})
							})

						case "browse":
							// Browsing and query defaults.
							settingsCard(tr("浏览与查询默认值"), tr("仅影响之后新打开的文档浏览与结构化查询标签页；已打开的标签保持当前设置。"), func() {
								settingItem(tr("默认每页条数"), tr("文档浏览与结构化查询使用 query_string / bool 查询；每页条数范围 1–10000。"), func() {
									ui.TextInput(defaultSize).Placeholder("1–10000").Label(tr("默认每页条数")).Style(s.Width(130))
								})
							})

						case "logs":
							// Debug mode & diagnostic log collection.
							settingsCard(tr("调试模式"), tr("开启后会采集连接测试、集群概览刷新、搜索查询、索引操作、任意请求与错误等运行日志，写入配置目录下的 debug.log（不包含密码、API Key 与访问 Token）。遇到问题时开启并复现一次，再复制或导出日志，或使用“反馈问题”把压缩日志随 Issue 提交。"), func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
									ui.Switch(debugMode, tr("启用调试模式（采集运行日志）"))
									ui.Show(func() bool { return st.Debug != nil && st.Debug.Enabled.Get() }, func() {
										pill(tr("采集中"), "warning")
									})
								})
								settingItem(tr("日志保留周期"), tr("压缩归档日志保留 1–90 天（默认 7 天）；当前 debug.log 超过 4 MiB 或跨天自动压缩归档，过期归档自动删除。"), func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
										ui.TextInput(logRetention).Placeholder("1–90").Label(tr("日志保留周期")).Style(s.Width(120))
										ui.Text(tr("天")).Style(hintStyle)
										ui.Button(tr("立即压缩并清理")).Label(tr("立即压缩并清理日志")).Style(smallBtn).OnClick(func() {
											if st.Debug == nil {
												return
											}
											archived, removed, _, _, err := st.Debug.Maintain(time.Now())
											if err != nil {
												c.AddToast(ui.Toast{Title: tr("清理日志失败"), Description: err.Error(), Type: "error"})
												return
											}
											c.Toast(fmt.Sprintf(tr("日志压缩归档 %d 个，清理过期归档 %d 个"), archived, removed))
										})
									})
								})
								if st.Debug != nil {
									kvRow(tr("日志文件"), st.Debug.Path())
									ui.Dynamic(func() {
										count, bytes, _ := st.Debug.ArchiveStats()
										if count > 0 {
											ui.Text(fmt.Sprintf(tr("压缩归档：%d 个，共 %s"), count, formatBytes(bytes))).Style(hintStyle)
										}
									})
								}
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Button(tr("复制日志")).Style(smallBtn).OnClick(func() {
										if st.Debug == nil {
											return
										}
										snap := st.Debug.Snapshot()
										if strings.TrimSpace(snap) == "" {
											c.Toast(tr("暂无调试日志"))
											return
										}
										c.WriteClipboard(snap)
										c.Toast(tr("调试日志已复制到剪贴板"))
									})
									ui.Button(tr("导出日志…")).Style(smallBtn).OnClick(func() {
										if st.Debug == nil {
											return
										}
										snap := st.Debug.Snapshot()
										if strings.TrimSpace(snap) == "" {
											snap = tr("(暂无调试日志)\n")
										}
										go func() {
											path, derr := mygo.Dialog.Save(mygo.SaveDialogOptions{
												Title:       tr("导出调试日志"),
												DefaultPath: "esduo-debug.log",
											})
											if derr != nil || path == "" {
												return
											}
											werr := os.WriteFile(path, []byte(snap), 0o600)
											c.Post(func() {
												if werr != nil {
													c.AddToast(ui.Toast{Title: tr("写入调试日志失败"), Description: werr.Error(), Type: "error"})
													return
												}
												c.Toast(tr("调试日志已导出到 ") + path)
											})
										}()
									})
									ui.Button(tr("清空日志")).Style(smallBtn).OnClick(func() {
										if st.Debug == nil {
											return
										}
										st.Debug.Clear()
										c.Toast(tr("调试日志已清空"))
									})
									ui.Button(tr("打开日志目录")).Style(smallBtn).OnClick(func() {
										if st.Store == nil {
											return
										}
										if err := mygo.Shell.OpenPath(st.Store.Dir); err != nil {
											c.AddToast(ui.Toast{Title: tr("无法打开配置目录"), Description: err.Error(), Type: "error"})
										}
									})
								})
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Button(tr("反馈问题")).Style(smallBtn).Tooltip(tr("压缩调试日志并打开 GitHub Issue 提交页面")).OnClick(feedbackBundle)
									ui.Text(tr("把调试日志压缩为 zip，复制路径并打开提交 Issue 页面，将 zip 拖入附件即可。")).Style(hintStyle, s.LineHeight(1.4), s.Grow(1))
								})
								ui.Show(func() bool { return settingsNotice.Get() != "" }, func() {
									ui.Text(settingsNotice).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success), s.Wrap(true))
								})
								ui.Show(func() bool { return st.Debug != nil && len(st.Debug.Lines.Get()) > 0 }, func() {
									ui.ScrollView().Style(s.Width(s.Fill), s.Height(140), s.Padding(space2, space3), s.Radius(radiusSm),
										s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Selectable().Children(func() {
										ui.Text(func() string {
											if st.Debug == nil {
												return ""
											}
											return strings.Join(st.Debug.Lines.Get(), "\n")
										}).Style(s.FontSize(fs(fontCaption)), s.LineHeight(1.5), s.Width(s.Fill), s.BreakAll(true))
									})
								})
							})

						case "about":
							// About: version, project links and online updates.
							settingsCard(tr("关于 EsDuo"), tr("原生 GPU 渲染的跨平台 Elasticsearch 桌面客户端。"), func() {
								kvRow(tr("当前版本"), "v"+st.CurrentVersion())
								ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
									ui.Button(tr("更新日志")).Style(smallBtn).Tooltip(tr("在应用内查看更新日志")).OnClick(func() {
										changelogOpen.Set(true)
									})
									ui.Button(tr("官网")).Style(smallBtn).Tooltip("https://esduo.pages.dev/").OnClick(func() {
										openLink("https://esduo.pages.dev/", tr("无法打开官网"))
									})
									ui.Button("GitHub").Style(smallBtn).Tooltip(feedbackRepoURL).OnClick(func() {
										openLink(feedbackRepoURL, tr("无法打开 GitHub"))
									})
									ui.Button(tr("赞助")).Style(smallBtn).Tooltip(tr("支持 EsDuo 的持续开发")).OnClick(func() {
										openLink("https://github.com/sponsors/ahxwd", tr("无法打开赞助页面"))
									})
									ui.Button(tr("开源许可")).Style(smallBtn).Tooltip("GNU AGPL v3.0 License").OnClick(func() {
										openLink("https://github.com/ahxwd/esduo/blob/main/LICENSE", tr("无法打开开源许可"))
									})
								})
								ui.Text(tr("EsDuo 以 GNU AGPL-3.0 协议开源；第三方依赖许可声明见 THIRD_PARTY_NOTICES.md。")).Style(hintStyle, s.LineHeight(1.4), s.Wrap(true))
							})
							// Online updates.
							ui.Dynamic(func() {
								updateDesc := tr("应用内下载并覆盖安装")
								if st.Update.NativeAvailable.Get() {
									updateDesc = tr("支持应用内签名自更新")
								}
								settingsCard(tr("软件更新"), updateDesc, func() {
									ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
										ui.Text(tr("当前版本 v")+st.CurrentVersion()).Style(tiny, muted)
									})
									settingItem(tr("自动检查更新"), "", func() {
										ui.Switch(autoCheck, tr("启动时自动检查更新（正式构建生效）"))
									})
									settingItem(tr("更新通道"), "", func() {
										ui.SelectNamed(channel, updateChannels, updateChannelLabel).Label(tr("更新通道")).Style(s.Width(220))
									})
									ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
										ui.Button(tr("检查更新")).Style(smallBtn).Tooltip(tr("手动检查是否有新版本")).Disabled(st.Update.Checking).OnClick(func() {
											st.CheckUpdates(ui.Current())
										})
										ui.Show(st.Update.Checking, func() {
											ui.Row().Style(s.Gap(space1), s.Align(s.Center)).Children(func() {
												ui.Spinner().Style(s.Width(14), s.Height(14))
												ui.Text(tr("正在检查更新…")).Style(hintStyle)
											})
										})
										ui.Text(func() string {
											if st.Update.Checking.Get() {
												return ""
											}
											if st.Update.NativeAvailable.Get() {
												return tr("将优先通过应用内签名更新检查最新版本。")
											}
											return tr("将读取 GitHub Releases 的发布信息。")
										}).Style(hintStyle)
									})
									errorBanner(func() string { return st.Update.Err.Get() })
									ui.Show(func() bool {
										return st.Update.Checked.Get() && st.Update.Err.Get() == "" && st.Update.Release.Get() == nil
									}, func() {
										ui.Text(tr("当前已是最新版本。")).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success))
									})
									ui.Dynamic(func() {
										rel := st.Update.Release.Get()
										nativeAvailable := st.Update.NativeAvailable.Get()
										if rel == nil {
											return
										}
										ui.Column().Style(
											s.Width(s.Fill), s.Padding(space3), s.Gap(space2), s.Radius(radiusMd),
											s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
										).Children(func() {
											ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
												ui.Text(tr("发现新版本 v")+rel.Version).Style(cardTitle, s.TextColor(s.Palette.Accent))
												if rel.Prerelease {
													pill(tr("预发布"), "warning")
												}
												if !rel.PublishedAt.IsZero() {
													ui.Text(rel.PublishedAt.Local().Format("2006-01-02")).Style(tiny, muted)
												}
											})
											notes := strings.TrimSpace(rel.Notes)
											if notes == "" {
												notes = tr("（该版本没有提供更新说明）")
											}
											ui.ScrollView().Style(s.Width(s.Fill), s.Height(150), s.Padding(space2, space3), s.Radius(radiusSm),
												s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Selectable().Children(func() {
												ui.Text(notes).Style(monoStyle, s.Width(s.Fill), s.BreakAll(true)).Selectable()
											})
											ui.Show(func() bool { return !(rel.Native && nativeAvailable) }, func() {
												ui.Column().Style(s.Width(s.Fill), s.Gap(space1)).Children(func() {
													ui.Text(tr("下载镜像（可选）")).Style(tiny, muted)
													ui.TextInput(updateMirror).Placeholder(tr("留空直连 GitHub；支持前缀式镜像（如 https://gh-proxy.com/）或 {url} 模板")).Label(tr("下载镜像")).Style(s.Width(s.Fill))
													ui.Text(tr("下载安装包时优先走镜像，失败会自动回退 GitHub 直连；安装包会使用官方 SHA-256 校验值验证，请仅信任可信镜像。")).Style(tiny, muted)
													ui.Show(func() bool { return strings.TrimSpace(updateMirror.Get()) != "" }, func() {
														ui.Text(tr("安全提示：镜像无法自行验证完整性，请仅信任可信镜像；仅支持 https:// 地址，校验不匹配的下载会被丢弃。")).Style(tiny, s.TextColor(s.Palette.Warning))
													})
												})
											})
											ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
												if rel.Native && nativeAvailable {
													ui.PrimaryButton(tr("下载并安装更新")).Style(smallBtn).Disabled(st.Update.Installing).OnClick(func() {
														st.InstallUpdate(ui.Current())
													})
												} else {
													if asset := update.PickUpdateAsset(rel.Assets, runtime.GOOS, runtime.GOARCH); asset != nil {
														a := asset
														size := ""
														if a.Size > 0 {
															size = " · " + formatBytes(a.Size)
														}
														ui.PrimaryButton(tr("立即更新")).Style(smallBtn).Disabled(st.Update.Installing).OnClick(func() {
															mirrorVal := strings.TrimSpace(updateMirror.Peek())
															if mirrorVal != "" {
																if err := update.ValidateMirror(mirrorVal); err != nil {
																	st.Update.InstallErr.Set(err.Error())
																	return
																}
															}
															st.SetUpdateMirror(ui.Current(), mirrorVal)
															st.InstallUpdate(ui.Current())
														})
														ui.Text(a.Name+size).Style(tiny, muted)
													} else {
														ui.Text(tr("当前平台暂无可用的自动更新安装包，请前往发布页面手动下载。")).Style(tiny, muted)
													}
													if rel.PageURL != "" {
														page := rel.PageURL
														ui.Button(tr("打开发布页面")).Style(smallBtn).OnClick(func() {
															if err := mygo.Shell.OpenExternal(page); err != nil {
																c.AddToast(ui.Toast{Title: tr("无法打开发布页面"), Description: err.Error(), Type: "error"})
															}
														})
													}
												}
											})
											ui.Show(st.Update.Installing, func() {
												ui.Column().Style(s.Width(s.Fill), s.Gap(space1)).Children(func() {
													ui.Row().Style(s.Align(s.Center), s.Gap(space2)).Children(func() {
														ui.ProgressBar(func() float64 { return float64(st.Update.Progress.Get()) }).
															Style(s.Grow(1), s.MinWidth(120))
														ui.Text(func() string {
															return fmt.Sprintf("%d%%", int(st.Update.Progress.Get()*100))
														}).Style(tiny, muted)
													})
													ui.Text(func() string {
														phase := st.Update.Phase.Get()
														label := tr("正在下载更新…")
														if phase == "installing" {
															label = tr("正在安装更新…")
														}
														if phase != "installing" {
															downloaded, total := st.Update.Downloaded.Get(), st.Update.Total.Get()
															if total > 0 {
																return label + " " + formatBytes(downloaded) + " / " + formatBytes(total)
															}
															if downloaded > 0 {
																return label + " " + formatBytes(downloaded)
															}
														}
														return label
													}).Style(tiny, muted)
												})
											})
											errorBanner(func() string { return st.Update.InstallErr.Get() })
											ui.Show(st.Update.Installed, func() {
												ui.Row().Style(s.Align(s.Center), s.Gap(space2), s.Wrap(true)).Children(func() {
													ui.Text(fmt.Sprintf(tr("已覆盖安装 v%s，立即重启后生效。"), rel.Version)).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Success))
													ui.PrimaryButton(tr("立即重启")).Style(smallBtn).OnClick(func() { st.RelaunchUpdate() })
												})
											})
										})
									})
								})
							})
						}
					})
				})
			})

			// ---- Footer ----
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2), s.Padding(12, 18),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border)).Children(func() {
				ui.Text(func() string { return formErr.Get() }).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Danger), s.Grow(1))
				ui.Button(tr("恢复默认")).Style(ghostBtn).OnClick(resetDefaults)
				ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { open.Set(false) })
				ui.Button(tr("应用")).Style(smallBtn).Tooltip(tr("应用设置但不关闭对话框")).OnClick(applyOnly)
				ui.PrimaryButton(tr("保存设置")).Style(smallBtn).Tooltip(tr("应用设置并关闭对话框")).OnClick(save)
			})
		})
	})
	// Rendered after the settings dialog so its modal layer sits on top of
	// the settings dialog while both stay open. The callback reads
	// afterClearLock lazily because the settings dialog body (which assigns
	// it) only runs once the settings dialog opens.
	clearAppLockDialog(st, clearLockOpen, func() {
		if afterClearLock != nil {
			afterClearLock()
		}
	})
	// Local changelog viewer, opened from the About page instead of sending
	// the user to GitHub.
	changelogDialog(st, changelogOpen)
}

// clearAppLockDialog asks for the current app lock password before clearing
// it, instead of reusing the "current password" field of the change-password
// form. On success it closes itself and runs onCleared so the settings form
// drops its stale password drafts and auto-lock selection.
func clearAppLockDialog(st *state.AppState, open *ui.Signal[bool], onCleared func()) {
	appDialog(open, st, func(panel ui.Element) {
		panel.Label(tr("清除应用锁密码"))
		panel.Style(s.Width(420), s.Padding(18), s.Gap(space2))
		c := ui.Current()
		pw := ui.NewSignal("")
		errSig := ui.NewSignal("")
		confirm := func() {
			if strings.TrimSpace(pw.Peek()) == "" {
				errSig.Set(tr("请输入当前应用锁密码"))
				return
			}
			if err := st.ClearAppLockPassword(c, pw.Peek()); err != nil {
				errSig.Set(err.Error())
				return
			}
			errSig.Set("")
			pw.Set("")
			open.Set(false)
			if onCleared != nil {
				onCleared()
			}
		}
		ui.Text(tr("清除应用锁密码")).Style(pageTitle)
		ui.Text(tr("清除后将关闭应用锁与无操作自动锁定，下次打开应用无需输入密码。请输入当前应用锁密码以确认清除。")).Style(hintStyle, s.LineHeight(1.5))
		ui.Text(tr("当前应用锁密码")).Style(fieldLabelStyle)
		ui.TextInput(pw).Password(true).Placeholder(tr("当前应用锁密码")).OnSubmit(confirm).Label(tr("当前应用锁密码")).Style(s.Width(s.Fill))
		ui.Show(func() bool { return errSig.Get() != "" }, func() {
			ui.Text(errSig).Style(s.FontSize(fs(fontBody)), s.TextColor(s.Palette.Danger))
		})
		ui.Row().Style(s.Align(s.End), s.Gap(space2)).Children(func() {
			ui.Button(tr("取消")).Style(smallBtn).OnClick(func() { open.Set(false) })
			ui.Button(tr("确认清除")).Style(dangerBtn).OnClick(confirm)
		})
	})
}
