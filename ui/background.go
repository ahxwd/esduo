// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package uiapp

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"mygo-esduo/storage"
)

const (
	backgroundImageFileName = "background_image"
	maxBackgroundImageInput = 32 << 20
	maxBackgroundImageSide  = 8192
	backgroundRenderMaxSide = 2560
)

var (
	backgroundMu      sync.Mutex
	backgroundBitmaps = map[string]*ui.Bitmap{}
)

// backgroundImagePath resolves the persisted custom background image path.
func backgroundImagePath(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		if s, err := storage.DefaultStore(); err == nil {
			dir = s.Dir
		}
	}
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, backgroundImageFileName)
}

// hasBackgroundImage reports whether a background image file exists in dir.
func hasBackgroundImage(dir string) bool {
	path := backgroundImagePath(dir)
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Size() > 0
}

// readBackgroundImage reads a local background image while enforcing the
// maximum input size.
func readBackgroundImage(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, errors.New(tr("无法读取图片文件"))
	}
	if info.Size() > maxBackgroundImageInput {
		return nil, errors.New(tr("背景图文件过大（最大 32 MB）"))
	}
	return os.ReadFile(path)
}

// saveBackgroundImage validates a PNG or JPEG image and writes it atomically
// into the config directory with 0600 permissions.
func saveBackgroundImage(dir string, data []byte) error {
	if len(data) == 0 {
		return errors.New(tr("背景图文件为空"))
	}
	if len(data) > maxBackgroundImageInput {
		return errors.New(tr("背景图文件过大（最大 32 MB）"))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf(tr("无法解析图片：%v"), err)
	}
	if format != "png" && format != "jpeg" {
		return errors.New(tr("仅支持 PNG 或 JPEG 图片"))
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxBackgroundImageSide || cfg.Height > maxBackgroundImageSide {
		return errors.New(tr("图片尺寸过大（最大 8192×8192）"))
	}
	target := backgroundImagePath(dir)
	if target == "" {
		return errors.New(tr("无法写入背景图"))
	}
	root := filepath.Dir(target)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(root, ".background-image-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, target); err != nil {
		os.Remove(tmpName)
		return err
	}
	backgroundMu.Lock()
	backgroundBitmaps = map[string]*ui.Bitmap{}
	backgroundMu.Unlock()
	return nil
}

// removeBackgroundImage deletes the stored background image if present.
func removeBackgroundImage(dir string) error {
	path := backgroundImagePath(dir)
	if path == "" {
		return nil
	}
	backgroundMu.Lock()
	backgroundBitmaps = map[string]*ui.Bitmap{}
	backgroundMu.Unlock()
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// backgroundImageBitmap decodes and caches the background image for in-window
// surfaces (main backdrop and settings preview), bounded to a safe side size.
func backgroundImageBitmap(dirs ...string) *ui.Bitmap {
	path := backgroundImagePath(firstIconDir(dirs))
	if path == "" {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return nil
	}
	key := fmt.Sprintf("%s:%d:%d", path, info.ModTime().UnixNano(), info.Size())
	backgroundMu.Lock()
	if b, ok := backgroundBitmaps[key]; ok {
		backgroundMu.Unlock()
		return b
	}
	backgroundMu.Unlock()
	data, err := readBackgroundImage(path)
	if err != nil {
		return nil
	}
	b, err := ui.DecodeBitmapScaled(data, backgroundRenderMaxSide)
	if err != nil {
		return nil
	}
	backgroundMu.Lock()
	backgroundBitmaps = map[string]*ui.Bitmap{key: b}
	backgroundMu.Unlock()
	return b
}

// backgroundVariant returns a translucent copy of base so the custom
// background image shows through the sidebar, cards and chrome while text
// remains readable.
func backgroundVariant(base *ui.Theme, fontFamily string) *ui.Theme {
	if base == nil {
		return nil
	}
	t := *base
	if family := resolveFontFamily(fontFamily); family != "" {
		t.Font = family
	}
	t.Background = t.Background.Alpha(0.76)
	t.Surface = t.Surface.Alpha(0.84)
	t.SurfaceHover = t.SurfaceHover.Alpha(0.92)
	t.SurfacePressed = t.SurfacePressed.Alpha(0.94)
	t.Border = t.Border.Alpha(0.60)
	return &t
}

// applyBackgroundBackdropTheme installs a translucent copy of the selected
// palette when a custom background image is enabled. It derives the palette
// from the preference rather than reading c.Theme(), so the call during Root
// construction does not read a reactive signal outside a binding.
func applyBackgroundBackdropTheme(c *ui.Context, prefs storage.Preferences, dirs ...string) {
	if c == nil || !prefs.BackgroundImage || !hasBackgroundImage(firstIconDir(dirs)) {
		return
	}
	family := prefs.EffectiveFontFamily()
	key := prefs.Theme
	if key == "" || key == themeSystem {
		c.SetThemes(backgroundVariant(ui.LightTheme(), family), backgroundVariant(ui.DarkTheme(), family))
		return
	}
	if base := customTheme(key); base != nil {
		c.SetTheme(backgroundVariant(base, family))
		return
	}
	switch ThemeSourceFor(key) {
	case mygo.ThemeLight:
		c.SetTheme(backgroundVariant(ui.LightTheme(), family))
	case mygo.ThemeDark:
		c.SetTheme(backgroundVariant(ui.DarkTheme(), family))
	default:
		c.SetThemes(backgroundVariant(ui.LightTheme(), family), backgroundVariant(ui.DarkTheme(), family))
	}
}
