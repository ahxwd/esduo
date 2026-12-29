// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

// Package storage persists EsDuo's connection profiles, preferences and
// request history locally with atomic writes, keeping passwords and API keys
// in a separate 0600 credentials file.
package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"mygo-esduo/es"
)

const (
	fileVersion     = 1
	connectionsName = "connections.json"
	credentialsName = "credentials.json"
	prefsName       = "preferences.json"
)

// Preferences holds app-level settings that survive restarts.
type Preferences struct {
	ActiveProfileID  string            `json:"active_profile_id,omitempty"`
	SidebarWidth     float32           `json:"sidebar_width,omitempty"`
	SidebarCollapsed bool              `json:"sidebar_collapsed,omitempty"`
	Theme            string            `json:"theme,omitempty"` // system | light | dark
	Language         string            `json:"language,omitempty"`
	DefaultSize      int               `json:"default_size,omitempty"`
	AutoConnect      bool              `json:"auto_connect,omitempty"`
	DebugMode        bool              `json:"debug_mode,omitempty"`
	LastIndex        map[string]string `json:"last_index,omitempty"` // profileID -> last browsed index
	// ConnectionFolders lists user-created sidebar folders. Connections are
	// assigned to a folder through Profile.Folder.
	ConnectionFolders []string `json:"connection_folders,omitempty"`

	AutoCheckUpdates *bool  `json:"auto_check_updates,omitempty"`
	UpdateChannel    string `json:"update_channel,omitempty"`
	UpdateFeedURL    string `json:"update_feed_url,omitempty"`
	// UpdateMirror is an optional download mirror for release assets (for
	// example "https://gh-proxy.com/" or "https://mirror.example.com/{url}")
	// used by the in-app updater. Empty downloads directly from GitHub.
	UpdateMirror    string `json:"update_mirror,omitempty"`
	AutoLockMinutes int    `json:"auto_lock_minutes,omitempty"`
	BiometricUnlock *bool  `json:"biometric_unlock,omitempty"`
	// FontFamily selects the UI font: "system" (default), "sans", "serif"
	// or "mono".
	FontFamily string `json:"font_family,omitempty"`
	// AppIcon selects the application icon variant: "default", "dark",
	// "light", "mono" or "custom".
	AppIcon       string  `json:"app_icon,omitempty"`
	WindowOpacity float64 `json:"window_opacity,omitempty"`
	// FontScale multiplies interface text sizes (1 = design size).
	FontScale float64 `json:"font_scale,omitempty"`
	// Zoom scales the whole interface (1 = 100%).
	Zoom float64 `json:"zoom,omitempty"`
	// BackgroundImage enables the custom window background image saved in
	// the config directory (background_image).
	BackgroundImage bool `json:"background_image,omitempty"`
	// LogRetentionDays is how many days compressed debug log archives are
	// kept (default 7, range 1–90).
	LogRetentionDays int `json:"log_retention_days,omitempty"`
}

// Default browser page size.
const (
	DefaultPageSize = 50
	MaxPageSize     = 10000
)

// Interface font scale and zoom bounds (1 = 100%).
const (
	DefaultFontScale = 1.0
	MinFontScale     = 0.8
	MaxFontScale     = 1.4
	DefaultZoom      = 1.0
	MinZoom          = 0.7
	MaxZoom          = 1.6
)

// Log archive retention defaults and bounds.
const (
	DefaultLogRetentionDays = 7
	MinLogRetentionDays     = 1
	MaxLogRetentionDays     = 90
)

// Supported UI languages.
const (
	LanguageChinese = "zh-CN"
	LanguageEnglish = "en-US"
)

// EffectiveLanguage returns zh-CN or en-US; unknown values default to Chinese.
func (p Preferences) EffectiveLanguage() string {
	switch strings.ToLower(strings.TrimSpace(p.Language)) {
	case "en", "en-us", "en_us", "english":
		return LanguageEnglish
	default:
		return LanguageChinese
	}
}

// EffectiveTheme returns system, light or dark.
func (p Preferences) EffectiveTheme() string {
	switch strings.ToLower(strings.TrimSpace(p.Theme)) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		return "system"
	}
}

// EffectiveDefaultSize clamps the default search page size.
func (p Preferences) EffectiveDefaultSize() int {
	switch {
	case p.DefaultSize < 1:
		return DefaultPageSize
	case p.DefaultSize > MaxPageSize:
		return MaxPageSize
	default:
		return p.DefaultSize
	}
}

// AutoCheckEnabled reports whether updates are checked on startup (off by default).
func (p Preferences) AutoCheckEnabled() bool {
	return p.AutoCheckUpdates != nil && *p.AutoCheckUpdates
}

// EffectiveUpdateChannel returns stable or prerelease.
func (p Preferences) EffectiveUpdateChannel() string {
	if p.UpdateChannel == "prerelease" {
		return "prerelease"
	}
	return "stable"
}

// MaxAutoLockMinutes is the longest automatic lock interval (24 hours).
const MaxAutoLockMinutes = 24 * 60

// EffectiveAutoLockMinutes returns the automatic lock delay in minutes, or 0
// when automatic locking is disabled.
func (p Preferences) EffectiveAutoLockMinutes() int {
	if p.AutoLockMinutes < 1 || p.AutoLockMinutes > MaxAutoLockMinutes {
		return 0
	}
	return p.AutoLockMinutes
}

// EffectiveBiometricUnlock reports whether biometric unlock is enabled. It
// defaults to true when unset; devices without biometrics ignore it.
func (p Preferences) EffectiveBiometricUnlock() bool {
	return p.BiometricUnlock == nil || *p.BiometricUnlock
}

// EffectiveFontFamily returns the selected font family key: "system",
// "sans", "serif" or "mono".
func (p Preferences) EffectiveFontFamily() string {
	switch strings.ToLower(strings.TrimSpace(p.FontFamily)) {
	case "sans", "serif", "mono":
		return strings.ToLower(strings.TrimSpace(p.FontFamily))
	default:
		return "system"
	}
}

// EffectiveAppIcon returns the selected app icon variant.
func (p Preferences) EffectiveAppIcon() string {
	switch strings.ToLower(strings.TrimSpace(p.AppIcon)) {
	case "dark", "light", "mono", "custom":
		return strings.ToLower(strings.TrimSpace(p.AppIcon))
	default:
		return "default"
	}
}

// EffectiveZoom clamps the interface zoom factor.
func (p Preferences) EffectiveZoom() float64 {
	switch {
	case p.Zoom <= 0:
		return DefaultZoom
	case p.Zoom < MinZoom:
		return MinZoom
	case p.Zoom > MaxZoom:
		return MaxZoom
	default:
		return p.Zoom
	}
}

// EffectiveLogRetentionDays clamps the debug log archive retention period.
func (p Preferences) EffectiveLogRetentionDays() int {
	switch {
	case p.LogRetentionDays <= 0:
		return DefaultLogRetentionDays
	case p.LogRetentionDays < MinLogRetentionDays:
		return MinLogRetentionDays
	case p.LogRetentionDays > MaxLogRetentionDays:
		return MaxLogRetentionDays
	default:
		return p.LogRetentionDays
	}
}

// EffectiveWindowOpacity clamps the window opacity to 0.5–1.0 (default 1).
func (p Preferences) EffectiveWindowOpacity() float64 {
	switch {
	case p.WindowOpacity <= 0:
		return 1
	case p.WindowOpacity < 0.5:
		return 0.5
	case p.WindowOpacity > 1:
		return 1
	default:
		return p.WindowOpacity
	}
}

// EffectiveFontScale clamps the interface text scale multiplier.
func (p Preferences) EffectiveFontScale() float64 {
	switch {
	case p.FontScale <= 0:
		return DefaultFontScale
	case p.FontScale < MinFontScale:
		return MinFontScale
	case p.FontScale > MaxFontScale:
		return MaxFontScale
	default:
		return p.FontScale
	}
}

// Data is everything Load returns.
type Data struct {
	Profiles    []es.Profile
	Preferences Preferences
	UpdateToken string
	AppLockSalt string
	AppLockHash string
	AppLockSet  bool
}

type connectionsFile struct {
	Version     int          `json:"version"`
	UpdatedAt   string       `json:"updated_at"`
	Connections []es.Profile `json:"connections"`
}

type credentialsFile struct {
	Version     int               `json:"version"`
	Passwords   map[string]string `json:"passwords"`
	APIKeys     map[string]string `json:"api_keys,omitempty"`
	UpdateToken string            `json:"update_token,omitempty"`
	AppLockSalt string            `json:"app_lock_salt,omitempty"`
	AppLockHash string            `json:"app_lock_hash,omitempty"`
}

// Store is rooted at a directory holding the JSON files.
type Store struct {
	Dir string
}

// DefaultStore opens the per-user configuration directory:
// Windows %AppData%\EsDuo, macOS ~/Library/Application Support/EsDuo,
// Linux ~/.config/EsDuo. ESDUO_HOME overrides it.
func DefaultStore() (*Store, error) {
	if dir := strings.TrimSpace(os.Getenv("ESDUO_HOME")); dir != "" {
		return New(dir)
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return nil, fmt.Errorf("无法定位用户配置目录：%w", herr)
		}
		base = filepath.Join(home, ".config")
	}
	return New(filepath.Join(base, "EsDuo"))
}

// New returns a Store rooted at dir, creating the directory if needed.
func New(dir string) (*Store, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("配置目录不能为空")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("创建配置目录 %s 失败：%w", dir, err)
	}
	if runtime.GOOS != "windows" {
		// Tighten an existing directory that was created with a wider mode so
		// credentials and request history stay private to this user.
		if err := os.Chmod(dir, 0o700); err != nil {
			return nil, fmt.Errorf("设置配置目录权限 %s 失败：%w", dir, err)
		}
	}
	return &Store{Dir: dir}, nil
}

func (s *Store) path(name string) string { return filepath.Join(s.Dir, name) }

// Load reads connections, merges isolated credentials and reads preferences.
func (s *Store) Load() (*Data, error) {
	data := &Data{Profiles: []es.Profile{}}

	if raw, err := os.ReadFile(s.path(connectionsName)); err == nil {
		var cf connectionsFile
		if err := json.Unmarshal(raw, &cf); err != nil {
			return nil, fmt.Errorf("解析 %s 失败：%w", connectionsName, err)
		}
		data.Profiles = cf.Connections
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 %s 失败：%w", connectionsName, err)
	}

	if raw, err := os.ReadFile(s.path(credentialsName)); err == nil {
		var creds credentialsFile
		if err := json.Unmarshal(raw, &creds); err != nil {
			return nil, fmt.Errorf("解析 %s 失败：%w", credentialsName, err)
		}
		for i := range data.Profiles {
			if pw, ok := creds.Passwords[data.Profiles[i].ID]; ok {
				data.Profiles[i].Password = pw
			}
			if key, ok := creds.APIKeys[data.Profiles[i].ID]; ok {
				data.Profiles[i].APIKey = key
			}
		}
		data.UpdateToken = creds.UpdateToken
		data.AppLockSalt = creds.AppLockSalt
		data.AppLockHash = creds.AppLockHash
		data.AppLockSet = creds.AppLockSalt != "" && creds.AppLockHash != ""
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 %s 失败：%w", credentialsName, err)
	}

	if raw, err := os.ReadFile(s.path(prefsName)); err == nil {
		if err := json.Unmarshal(raw, &data.Preferences); err != nil {
			return nil, fmt.Errorf("解析 %s 失败：%w", prefsName, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("读取 %s 失败：%w", prefsName, err)
	}
	if data.Preferences.LastIndex == nil {
		data.Preferences.LastIndex = map[string]string{}
	}
	return data, nil
}

// SaveProfiles writes connections.json without secrets and credentials.json
// (0600) with passwords and API keys. Both writes are atomic.
func (s *Store) SaveProfiles(profiles []es.Profile) error {
	sanitized := make([]es.Profile, len(profiles))
	passwords := map[string]string{}
	apiKeys := map[string]string{}
	for i, p := range profiles {
		c := p.Clone()
		if c.Password != "" {
			passwords[c.ID] = c.Password
		}
		c.Password = ""
		if c.APIKey != "" {
			apiKeys[c.ID] = c.APIKey
		}
		c.APIKey = ""
		sanitized[i] = c
	}
	cf := connectionsFile{
		Version:     fileVersion,
		UpdatedAt:   time.Now().Format(time.RFC3339),
		Connections: sanitized,
	}
	raw, err := json.MarshalIndent(cf, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(s.path(connectionsName), raw, 0o600); err != nil {
		return fmt.Errorf("写入 %s 失败：%w", connectionsName, err)
	}
	creds := s.readCredentials()
	creds.Passwords = passwords
	creds.APIKeys = apiKeys
	if err := s.writeCredentials(creds); err != nil {
		return err
	}
	return nil
}

func (s *Store) readCredentials() credentialsFile {
	var creds credentialsFile
	if raw, err := os.ReadFile(s.path(credentialsName)); err == nil {
		_ = json.Unmarshal(raw, &creds)
	}
	if creds.Passwords == nil {
		creds.Passwords = map[string]string{}
	}
	if creds.APIKeys == nil {
		creds.APIKeys = map[string]string{}
	}
	return creds
}

func (s *Store) writeCredentials(creds credentialsFile) error {
	creds.Version = fileVersion
	craw, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(s.path(credentialsName), craw, 0o600); err != nil {
		return fmt.Errorf("写入 %s 失败：%w", credentialsName, err)
	}
	return nil
}

// SaveUpdateToken stores the optional release-feed access token in
// credentials.json, preserving stored passwords and API keys.
func (s *Store) SaveUpdateToken(token string) error {
	creds := s.readCredentials()
	creds.UpdateToken = strings.TrimSpace(token)
	return s.writeCredentials(creds)
}

// SavePreferences writes preferences.json atomically.
func (s *Store) SavePreferences(prefs Preferences) error {
	if prefs.LastIndex == nil {
		prefs.LastIndex = map[string]string{}
	}
	raw, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(s.path(prefsName), raw, 0o600); err != nil {
		return fmt.Errorf("写入 %s 失败：%w", prefsName, err)
	}
	return nil
}

// writeFileAtomic writes data to path via a temp file in the same directory,
// fsyncs it, renames it over path and fsyncs the directory.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if err := tmp.Chmod(perm); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
