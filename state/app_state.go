// Copyright (C) 2026 EsDuo Authors
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// This file is part of EsDuo, licensed under the GNU Affero General
// Public License v3.0 (or any later version). See LICENSE for details.

package state

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"

	"mygo-esduo/biometric"
	"mygo-esduo/es"
	"mygo-esduo/storage"
)

// Connection states.
const (
	StatusIdle       = "idle"
	StatusConnecting = "connecting"
	StatusConnected  = "connected"
	StatusError      = "error"
)

// Tab kinds.
const (
	TabOverview = "overview"
	TabIndices  = "indices"
	TabBrowser  = "browser"
	TabQuery    = "query"
	TabConsole  = "request"
)

// ConnState is the runtime status of one saved profile.
type ConnState struct {
	Status      string
	Message     string
	CheckedAt   time.Time
	ClusterName string
	Version     string
	Health      string
	Nodes       int
	Indices     int
}

// WorkspaceTab is one open tab in the main workspace.
type WorkspaceTab struct {
	ID        string
	Kind      string
	Title     string
	ProfileID string
	Index     string
}

// AppState is the whole application model.
type AppState struct {
	Store *storage.Store

	Profiles        *ui.Signal[[]es.Profile]
	ActiveProfileID *ui.Signal[string]
	Prefs           *ui.Signal[storage.Preferences]
	SettingsOpen    *ui.Signal[bool]
	UpdateToken     *ui.Signal[string]
	Update          *UpdateState
	autoCheckOnce   sync.Once

	ConnStates  *ui.Signal[map[string]ConnState]
	Tabs        *ui.Signal[[]WorkspaceTab]
	ActiveTabID *ui.Signal[string]
	LoadErr     *ui.Signal[string]

	Debug *DebugLog

	// App lock: Locked replaces the workspace with the lock screen; AppLockSet
	// reports whether an app lock password is configured.
	Locked     *ui.Signal[bool]
	AppLockSet *ui.Signal[bool]
	// BiometricAvailable reports whether this device offers a biometric check
	// (Touch ID on macOS, Windows Hello on Windows) for the lock screen.
	BiometricAvailable *ui.Signal[bool]
	// BiometricBusy is true while the OS biometric prompt is showing.
	BiometricBusy *ui.Signal[bool]

	// Process monitor and one-click memory release shown in the status bar.
	ProcessCPU        *ui.Signal[float64]
	ProcessMem        *ui.Signal[int64]
	MemoryReleaseBusy *ui.Signal[bool]
	MemoryReleaseNote *ui.Signal[string]

	// FolderStates reports running folder batch-connect jobs keyed by folder
	// path so sidebar folder rows can show live progress and offer cancel.
	FolderStates *ui.Signal[map[string]FolderConnectProgress]

	runtimes      map[string]*ProfileRuntime
	folderConnect folderConnectRegistry
	browserData   map[string]*BrowserData
	queryData     map[string]*QueryData
	tabSeq        int

	processSampler  *ProcessSampler
	procLastCPU     float64
	procLastMem     int64
	procLastEmitAt  time.Time
	memoryReleaseAt time.Time
}

// ProfileRuntime is the per-profile session data: cluster snapshot and the
// Any Request console draft/history.
type ProfileRuntime struct {
	Health          *ui.Signal[*es.Health]
	HealthLoading   *ui.Signal[bool]
	HealthError     *ui.Signal[string]
	Info            *ui.Signal[*es.Info]
	Overview        *ui.Signal[*es.Overview]
	OverviewLoading *ui.Signal[bool]
	OverviewError   *ui.Signal[string]
	OverviewLoaded  *ui.Signal[bool]
	Console         *ConsoleData

	overviewSeq int
	healthSeq   int
	connectSeq  int
}

func newProfileRuntime(console *ConsoleData) *ProfileRuntime {
	return &ProfileRuntime{
		Health:          ui.NewSignal[*es.Health](nil),
		HealthLoading:   ui.NewSignal(false),
		HealthError:     ui.NewSignal(""),
		Info:            ui.NewSignal[*es.Info](nil),
		Overview:        ui.NewSignal[*es.Overview](nil),
		OverviewLoading: ui.NewSignal(false),
		OverviewError:   ui.NewSignal(""),
		OverviewLoaded:  ui.NewSignal(false),
		Console:         console,
	}
}

// New builds the application model and loads persisted profiles/preferences.
func New(store *storage.Store) *AppState {
	st := &AppState{
		Store:              store,
		Profiles:           ui.NewSignalFunc([]es.Profile{}, slices.Equal),
		ActiveProfileID:    ui.NewSignal(""),
		Prefs:              ui.NewSignalFunc(storage.Preferences{}, prefsEqual),
		SettingsOpen:       ui.NewSignal(false),
		UpdateToken:        ui.NewSignal(""),
		Update:             newUpdateState(),
		ConnStates:         ui.NewSignalFunc(map[string]ConnState{}, maps.Equal),
		Tabs:               ui.NewSignalFunc([]WorkspaceTab{}, slices.Equal),
		ActiveTabID:        ui.NewSignal(""),
		LoadErr:            ui.NewSignal(""),
		Locked:             ui.NewSignal(false),
		AppLockSet:         ui.NewSignal(false),
		BiometricAvailable: ui.NewSignal(biometric.Available() != biometric.KindNone),
		BiometricBusy:      ui.NewSignal(false),
		ProcessCPU:         ui.NewSignal(0.0),
		ProcessMem:         ui.NewSignal(int64(0)),
		MemoryReleaseBusy:  ui.NewSignal(false),
		MemoryReleaseNote:  ui.NewSignal(""),
		FolderStates:       ui.NewSignalFunc(map[string]FolderConnectProgress{}, maps.Equal),
		runtimes:           map[string]*ProfileRuntime{},
		browserData:        map[string]*BrowserData{},
		queryData:          map[string]*QueryData{},
	}
	debugDir := ""
	if store != nil {
		debugDir = store.Dir
	}
	st.Debug = newDebugLog(debugDir)
	es.SetDebugLogger(func(category, format string, args ...any) {
		if st.Debug != nil {
			st.Debug.LogfQuiet("es/"+category, format, args...)
		}
	})
	if store == nil {
		return st
	}
	data, err := store.Load()
	if err != nil {
		st.LoadErr.Set(err.Error())
		return st
	}
	profiles := make([]es.Profile, len(data.Profiles))
	for i, p := range data.Profiles {
		p.Normalize()
		profiles[i] = p
	}
	st.Profiles.Set(profiles)
	prefs := data.Preferences
	if prefs.LastIndex == nil {
		prefs.LastIndex = map[string]string{}
	}
	st.Prefs.Set(prefs)
	if st.Debug != nil {
		st.Debug.SetRetentionDays(prefs.EffectiveLogRetentionDays())
	}
	st.UpdateToken.Set(data.UpdateToken)
	st.AppLockSet.Set(data.AppLockSet)
	if prefs.ActiveProfileID != "" {
		for _, p := range profiles {
			if p.ID == prefs.ActiveProfileID {
				st.ActiveProfileID.Set(prefs.ActiveProfileID)
				break
			}
		}
	}
	if prefs.DebugMode {
		st.Debug.SetEnabled(true)
		st.logStartup()
	}
	return st
}

// RunAsync runs fn on a goroutine with a timeout and posts its outcome back
// to the UI thread.
func RunAsync[T any](c *ui.Context, timeout time.Duration, fn func(ctx context.Context) (T, error), onDone func(T, error)) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		v, err := fn(ctx)
		if c == nil {
			return
		}
		c.Post(func() { onDone(v, err) })
	}()
}

func prefsEqual(a, b storage.Preferences) bool {
	sameAuto := (a.AutoCheckUpdates == nil) == (b.AutoCheckUpdates == nil)
	if sameAuto && a.AutoCheckUpdates != nil {
		sameAuto = *a.AutoCheckUpdates == *b.AutoCheckUpdates
	}
	sameBio := (a.BiometricUnlock == nil) == (b.BiometricUnlock == nil)
	if sameBio && a.BiometricUnlock != nil {
		sameBio = *a.BiometricUnlock == *b.BiometricUnlock
	}
	return a.ActiveProfileID == b.ActiveProfileID && a.SidebarWidth == b.SidebarWidth &&
		a.Theme == b.Theme && a.Language == b.Language && a.DefaultSize == b.DefaultSize &&
		a.AutoConnect == b.AutoConnect && a.DebugMode == b.DebugMode &&
		maps.Equal(a.LastIndex, b.LastIndex) && sameAuto && sameBio &&
		a.UpdateChannel == b.UpdateChannel && a.UpdateFeedURL == b.UpdateFeedURL &&
		a.UpdateMirror == b.UpdateMirror &&
		a.AutoLockMinutes == b.AutoLockMinutes && a.FontFamily == b.FontFamily &&
		a.AppIcon == b.AppIcon && a.WindowOpacity == b.WindowOpacity && a.FontScale == b.FontScale &&
		a.Zoom == b.Zoom && a.BackgroundImage == b.BackgroundImage && a.LogRetentionDays == b.LogRetentionDays &&
		a.SidebarCollapsed == b.SidebarCollapsed &&
		slices.Equal(a.ConnectionFolders, b.ConnectionFolders)
}

// RunErrAsync is RunAsync for work that only reports an error.
func RunErrAsync(c *ui.Context, timeout time.Duration, fn func(ctx context.Context) error, onDone func(error)) {
	RunAsync(c, timeout, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, fn(ctx)
	}, func(_ struct{}, err error) { onDone(err) })
}

// Runtime returns the per-profile runtime, creating it on first use.
func (s *AppState) Runtime(id string) *ProfileRuntime {
	if s.runtimes == nil {
		s.runtimes = map[string]*ProfileRuntime{}
	}
	if rt, ok := s.runtimes[id]; ok {
		return rt
	}
	var hist []storage.RequestHistoryEntry
	if s.Store != nil {
		hist, _ = s.Store.LoadRequestHistoryFor(id)
	}
	baseURL := ""
	if p, ok := s.Profile(id); ok {
		baseURL = p.PrimaryAddress()
	}
	rt := newProfileRuntime(newConsoleData(id, baseURL, hist))
	s.runtimes[id] = rt
	return rt
}

func (s *AppState) resetRuntime(id string) {
	if rt, ok := s.runtimes[id]; ok {
		rt.connectSeq++
		rt.overviewSeq++
		rt.healthSeq++
		rt.Health.Set(nil)
		rt.HealthLoading.Set(false)
		rt.HealthError.Set("")
		rt.Info.Set(nil)
		rt.Overview.Set(nil)
		rt.OverviewLoading.Set(false)
		rt.OverviewError.Set("")
		rt.OverviewLoaded.Set(false)
	}
}

// Profile returns the profile with the given ID.
func (s *AppState) Profile(id string) (es.Profile, bool) {
	for _, p := range s.Profiles.Peek() {
		if p.ID == id {
			return p, true
		}
	}
	return es.Profile{}, false
}

// ActiveProfile returns the selected profile; it reads through Get so
// bindings follow selection and profile edits.
func (s *AppState) ActiveProfile() (es.Profile, bool) {
	id := s.ActiveProfileID.Get()
	for _, p := range s.Profiles.Get() {
		if p.ID == id {
			return p, true
		}
	}
	return es.Profile{}, false
}

// ActiveProfilePeek is the untracked variant for handlers.
func (s *AppState) ActiveProfilePeek() (es.Profile, bool) {
	id := s.ActiveProfileID.Peek()
	for _, p := range s.Profiles.Peek() {
		if p.ID == id {
			return p, true
		}
	}
	return es.Profile{}, false
}

func (s *AppState) connectedProfile(id string) (es.Profile, bool) {
	p, ok := s.Profile(id)
	if !ok || s.ConnStateOf(id).Status != StatusConnected {
		return es.Profile{}, false
	}
	return p, true
}

func (s *AppState) connectedActiveProfile() (es.Profile, bool) {
	id := s.ActiveProfileID.Peek()
	return s.connectedProfile(id)
}

// ProfileBusy reports whether a profile has a live session (connecting or
// connected). Editing, duplicating or deleting is only allowed when idle.
func (s *AppState) ProfileBusy(id string) bool {
	st := s.ConnStates.Peek()[id]
	return st.Status == StatusConnected || st.Status == StatusConnecting
}

// ConnStateOf returns the runtime status of a profile (tracked read).
func (s *AppState) ConnStateOf(id string) ConnState {
	if st, ok := s.ConnStates.Get()[id]; ok {
		return st
	}
	return ConnState{Status: StatusIdle}
}

func (s *AppState) setConnState(id string, st ConnState) {
	m := maps.Clone(s.ConnStates.Peek())
	if m == nil {
		m = map[string]ConnState{}
	}
	m[id] = st
	s.ConnStates.Set(m)
}

// SaveProfiles persists the profile list and toasts on failure.
func (s *AppState) SaveProfiles(c *ui.Context) {
	if s.Store == nil {
		return
	}
	if err := s.Store.SaveProfiles(s.Profiles.Peek()); err != nil {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("保存连接失败"), Description: err.Error(), Type: "error"})
		}
	}
}

// SavePrefs persists preferences, reporting failures once.
func (s *AppState) SavePrefs(c *ui.Context) {
	if s.Store == nil {
		return
	}
	if err := s.Store.SavePreferences(s.Prefs.Peek()); err != nil {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("保存偏好失败"), Description: err.Error(), Type: "error"})
		}
	}
}

// UpdatePrefs stores new preferences and persists them.
func (s *AppState) UpdatePrefs(c *ui.Context, prefs storage.Preferences) {
	if prefs.LastIndex == nil {
		prefs.LastIndex = map[string]string{}
	}
	s.Prefs.Set(prefs)
	s.SavePrefs(c)
}

// SetLastIndex remembers the last browsed index of a profile.
func (s *AppState) SetLastIndex(c *ui.Context, profileID, index string) {
	if profileID == "" || index == "" {
		return
	}
	prefs := s.Prefs.Peek()
	if prefs.LastIndex == nil {
		prefs.LastIndex = map[string]string{}
	}
	if prefs.LastIndex[profileID] == index {
		return
	}
	cp := maps.Clone(prefs.LastIndex)
	cp[profileID] = index
	prefs.LastIndex = cp
	s.Prefs.Set(prefs)
	s.SavePrefs(c)
}

// SetActiveProfile selects a profile and persists the choice.
func (s *AppState) SetActiveProfile(c *ui.Context, id string) {
	s.ActiveProfileID.Set(id)
	prefs := s.Prefs.Peek()
	if prefs.ActiveProfileID != id {
		prefs.ActiveProfileID = id
		s.Prefs.Set(prefs)
		s.SavePrefs(c)
	}
}

// ActivateProfile switches to a connected profile; disconnected ones are ignored.
func (s *AppState) ActivateProfile(c *ui.Context, id string) {
	if id == "" || s.ActiveProfileID.Peek() == id {
		return
	}
	if _, ok := s.connectedProfile(id); !ok {
		return
	}
	s.SetActiveProfile(c, id)
}

// UpsertProfile saves a new or edited profile. Editing while connected or
// connecting is refused. It reports whether the profile was saved.
func (s *AppState) UpsertProfile(c *ui.Context, p es.Profile) bool {
	p.Normalize()
	profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
	replaced := false
	for i := range profiles {
		if profiles[i].ID == p.ID {
			replaced = true
			break
		}
	}
	if replaced && s.ProfileBusy(p.ID) {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("请先断开连接"), Description: tr("编辑连接配置前需要先断开当前连接"), Type: "error"})
		}
		return false
	}
	if problems := p.Validate(); len(problems) > 0 {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("连接配置无效"), Description: strings.Join(problems, "；"), Type: "error"})
		}
		return false
	}
	found := false
	for i := range profiles {
		if profiles[i].ID == p.ID {
			profiles[i] = p
			found = true
			break
		}
	}
	if !found {
		profiles = append(profiles, p)
	}
	s.Profiles.Set(profiles)
	s.SaveProfiles(c)
	if s.ActiveProfileID.Peek() == "" {
		s.SetActiveProfile(c, p.ID)
	}
	s.Debugf("profile", tr("保存连接 %s（ID=%s，地址=%s）"), p.Name, p.ID, p.URLs)
	return true
}

// BulkUpsertProfiles imports a batch of connections in one pass, persisting
// connections.json once instead of rewriting the whole file per profile.
// UpsertProfile is write-through and costs O(list size) bytes per call, so a
// bulk import looped through it would choke on disk I/O long before memory
// became a problem; this is the O(N)-write path future import features use.
// Invalid entries are skipped, existing IDs are updated in place (busy
// connections are skipped), and duplicates within the batch collapse to the
// last one. It reports how many entries were stored and skipped.
func (s *AppState) BulkUpsertProfiles(c *ui.Context, batch []es.Profile) (stored, skipped int) {
	profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
	byID := make(map[string]int, len(profiles))
	for i := range profiles {
		byID[profiles[i].ID] = i
	}
	for _, p := range batch {
		p.Normalize()
		if len(p.Validate()) > 0 {
			skipped++
			continue
		}
		if idx, ok := byID[p.ID]; ok {
			if s.ProfileBusy(p.ID) {
				skipped++
				continue
			}
			profiles[idx] = p
		} else {
			byID[p.ID] = len(profiles)
			profiles = append(profiles, p)
		}
		stored++
	}
	if stored == 0 {
		return stored, skipped
	}
	s.Profiles.Set(profiles)
	s.SaveProfiles(c)
	if s.ActiveProfileID.Peek() == "" && len(profiles) > 0 {
		s.SetActiveProfile(c, profiles[0].ID)
	}
	return stored, skipped
}

// DuplicateProfile copies a profile under a new ID and name.
func (s *AppState) DuplicateProfile(c *ui.Context, id string) {
	p, ok := s.Profile(id)
	if !ok {
		return
	}
	if s.ProfileBusy(id) {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("请先断开连接"), Description: tr("复制连接前需要先断开当前连接"), Type: "error"})
		}
		return
	}
	cp := p.Clone()
	cp.ID = es.NewID()
	cp.Name = p.Name + tr(" 副本")
	profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
	profiles = append(profiles, cp)
	s.Profiles.Set(profiles)
	s.SaveProfiles(c)
	s.SetActiveProfile(c, cp.ID)
	if c != nil {
		c.Toast(tr("已复制连接：") + cp.Name)
	}
}

// DeleteProfile removes a profile, its credentials and its runtime data.
func (s *AppState) DeleteProfile(c *ui.Context, id string) {
	p, ok := s.Profile(id)
	if !ok {
		return
	}
	if s.ProfileBusy(id) {
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("请先断开连接"), Description: tr("删除连接前需要先断开当前连接"), Type: "error"})
		}
		return
	}
	profiles := make([]es.Profile, 0, len(s.Profiles.Peek()))
	for _, item := range s.Profiles.Peek() {
		if item.ID != id {
			profiles = append(profiles, item)
		}
	}
	s.Profiles.Set(profiles)
	s.dropProfileRuntime(id)
	s.SaveProfiles(c)
	if s.ActiveProfileID.Peek() == id {
		next := ""
		if len(profiles) > 0 {
			next = profiles[0].ID
		}
		s.SetActiveProfile(c, next)
	}
	if c != nil {
		c.Toast(tr("已删除连接：") + p.Name)
	}
}

func (s *AppState) dropProfileRuntime(id string) {
	delete(s.runtimes, id)
	for _, t := range s.Tabs.Peek() {
		if t.ProfileID == id {
			delete(s.browserData, t.ID)
			delete(s.queryData, t.ID)
		}
	}
	kept := make([]WorkspaceTab, 0, len(s.Tabs.Peek()))
	for _, t := range s.Tabs.Peek() {
		if t.ProfileID != id {
			kept = append(kept, t)
		}
	}
	s.Tabs.Set(kept)
	s.ensureActiveTab()
}

// SelectTab focuses a tab and switches the active profile / cluster group when
// needed.
func (s *AppState) SelectTab(c *ui.Context, tabID string) {
	s.SettingsOpen.Set(false)
	if tab, ok := s.TabByID(tabID); ok && tab.ProfileID != "" && s.ActiveProfileID.Peek() != tab.ProfileID {
		if _, ok := s.Profile(tab.ProfileID); ok {
			s.SetActiveProfile(c, tab.ProfileID)
		}
	}
	s.ActiveTabID.Set(tabID)
}

// TabByID finds a tab; reads through Get so bindings follow tab updates.
func (s *AppState) TabByID(id string) (WorkspaceTab, bool) {
	for _, t := range s.Tabs.Get() {
		if t.ID == id {
			return t, true
		}
	}
	return WorkspaceTab{}, false
}

// TabByIDPeek is the untracked variant for handlers.
func (s *AppState) TabByIDPeek(id string) (WorkspaceTab, bool) {
	for _, t := range s.Tabs.Peek() {
		if t.ID == id {
			return t, true
		}
	}
	return WorkspaceTab{}, false
}

func (s *AppState) newTab(kind, title, profileID, index string) WorkspaceTab {
	s.tabSeq++
	return WorkspaceTab{ID: kind + "-" + es.NewID(), Kind: kind, Title: title, ProfileID: profileID, Index: index}
}

func (s *AppState) addTab(c *ui.Context, tab WorkspaceTab) {
	tabs := append([]WorkspaceTab(nil), s.Tabs.Peek()...)
	tabs = append(tabs, tab)
	s.Tabs.Set(tabs)
	s.ActiveTabID.Set(tab.ID)
	if c != nil && tab.ProfileID != "" {
		s.ActivateProfile(c, tab.ProfileID)
	}
}

func (s *AppState) findTab(profileID, kind, index string) (WorkspaceTab, bool) {
	for _, t := range s.Tabs.Peek() {
		if t.ProfileID == profileID && t.Kind == kind && (kind != TabBrowser || t.Index == index) {
			return t, true
		}
	}
	return WorkspaceTab{}, false
}

// OpenOverviewTab opens (or focuses) the cluster overview tab.
func (s *AppState) OpenOverviewTab(c *ui.Context) {
	p, ok := s.connectedActiveProfile()
	s.SettingsOpen.Set(false)
	if !ok {
		return
	}
	if t, exists := s.findTab(p.ID, TabOverview, ""); exists {
		s.SelectTab(c, t.ID)
		return
	}
	tab := s.newTab(TabOverview, tr("集群概览"), p.ID, "")
	s.addTab(c, tab)
}

// OpenIndicesTab opens (or focuses) the indices management tab.
func (s *AppState) OpenIndicesTab(c *ui.Context) {
	p, ok := s.connectedActiveProfile()
	s.SettingsOpen.Set(false)
	if !ok {
		return
	}
	if t, exists := s.findTab(p.ID, TabIndices, ""); exists {
		s.SelectTab(c, t.ID)
		return
	}
	tab := s.newTab(TabIndices, tr("索引管理"), p.ID, "")
	s.addTab(c, tab)
}

// OpenBrowserTab opens or focuses a document browser tab for an index.
func (s *AppState) OpenBrowserTab(c *ui.Context, index string) {
	p, ok := s.connectedActiveProfile()
	s.SettingsOpen.Set(false)
	if !ok {
		return
	}
	index = strings.TrimSpace(index)
	if index == "" {
		index = "_all"
	}
	if t, exists := s.findTab(p.ID, TabBrowser, index); exists {
		s.SelectTab(c, t.ID)
		return
	}
	tab := s.newTab(TabBrowser, tr("浏览 ")+index, p.ID, index)
	bd := newBrowserData(p.ID, tab.ID, index, s.Prefs.Peek().EffectiveDefaultSize())
	s.browserData[tab.ID] = bd
	s.addTab(c, tab)
	s.SetLastIndex(c, p.ID, index)
	s.LoadBrowserFields(c, tab.ID)
	s.SearchBrowser(c, tab.ID)
}

// OpenQueryTab opens or focuses the structured query tab.
func (s *AppState) OpenQueryTab(c *ui.Context) {
	p, ok := s.connectedActiveProfile()
	s.SettingsOpen.Set(false)
	if !ok {
		return
	}
	if t, exists := s.findTab(p.ID, TabQuery, ""); exists {
		s.SelectTab(c, t.ID)
		return
	}
	tab := s.newTab(TabQuery, tr("结构化查询"), p.ID, "")
	index := s.Prefs.Peek().LastIndex[p.ID]
	if index == "" {
		index = "_all"
	}
	qd := newQueryData(p.ID, tab.ID, index, s.Prefs.Peek().EffectiveDefaultSize())
	s.queryData[tab.ID] = qd
	s.addTab(c, tab)
	// Entering the page must not fire a request automatically; field mappings
	// load lazily and the search runs when the user clicks 搜索.
	s.LoadQueryFields(c, tab.ID)
}

// OpenConsoleTab opens or focuses the Any Request console tab.
func (s *AppState) OpenConsoleTab(c *ui.Context) {
	p, ok := s.connectedActiveProfile()
	s.SettingsOpen.Set(false)
	if !ok {
		return
	}
	if t, exists := s.findTab(p.ID, TabConsole, ""); exists {
		s.SelectTab(c, t.ID)
		return
	}
	tab := s.newTab(TabConsole, tr("任意请求"), p.ID, "")
	s.addTab(c, tab)
	s.Runtime(p.ID).Console.SyncBaseURL(p.PrimaryAddress())
}

// CloseTabsToLeft closes every tab left of tabID.
func (s *AppState) CloseTabsToLeft(tabID string) {
	tabs := append([]WorkspaceTab(nil), s.Tabs.Peek()...)
	idx := -1
	for i, t := range tabs {
		if t.ID == tabID {
			idx = i
			break
		}
	}
	if idx <= 0 {
		return
	}
	for i := idx - 1; i >= 0; i-- {
		s.CloseTab(tabs[i].ID)
	}
}

// CloseTabsToRight closes every tab right of tabID.
func (s *AppState) CloseTabsToRight(tabID string) {
	tabs := append([]WorkspaceTab(nil), s.Tabs.Peek()...)
	idx := -1
	for i, t := range tabs {
		if t.ID == tabID {
			idx = i
			break
		}
	}
	if idx < 0 || idx >= len(tabs)-1 {
		return
	}
	for i := len(tabs) - 1; i > idx; i-- {
		s.CloseTab(tabs[i].ID)
	}
}

// CloseTab closes one tab and selects a neighbour.
func (s *AppState) CloseTab(tabID string) {
	tabs := s.Tabs.Peek()
	idx := -1
	for i, t := range tabs {
		if t.ID == tabID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	closing := tabs[idx]
	delete(s.browserData, tabID)
	delete(s.queryData, tabID)
	kept := append(append([]WorkspaceTab(nil), tabs[:idx]...), tabs[idx+1:]...)
	s.Tabs.Set(kept)
	if s.ActiveTabID.Peek() == tabID {
		next := ""
		if len(kept) > 0 {
			if idx < len(kept) {
				next = kept[idx].ID
			} else {
				next = kept[len(kept)-1].ID
			}
		}
		s.ActiveTabID.Set(next)
		if next != "" {
			if t, ok := s.TabByIDPeek(next); ok && t.ProfileID != "" && s.ActiveProfileID.Peek() != t.ProfileID {
				if _, ok := s.connectedProfile(t.ProfileID); ok {
					s.ActiveProfileID.Set(t.ProfileID)
				}
			}
		}
	}
	if closing.ProfileID != "" {
		s.Debugf("tab", tr("关闭标签 %s"), closing.Title)
	}
}

func (s *AppState) ensureActiveTab() {
	tabs := s.Tabs.Peek()
	if len(tabs) == 0 {
		s.ActiveTabID.Set("")
		return
	}
	active := s.ActiveTabID.Peek()
	activeProfile := s.ActiveProfileID.Peek()
	for _, t := range tabs {
		if t.ID == active && (activeProfile == "" || t.ProfileID == activeProfile) {
			return
		}
	}
	// Prefer the first tab of the active profile, else the first tab.
	for _, t := range tabs {
		if t.ProfileID == activeProfile {
			s.ActiveTabID.Set(t.ID)
			return
		}
	}
	s.ActiveTabID.Set(tabs[0].ID)
	if tabs[0].ProfileID != "" && s.ActiveProfileID.Peek() != tabs[0].ProfileID {
		if _, ok := s.connectedProfile(tabs[0].ProfileID); ok {
			s.ActiveProfileID.Set(tabs[0].ProfileID)
		}
	}
}

// ConnectProfile tests and connects the profile, loads the cluster snapshot
// and opens its overview tab.
func (s *AppState) ConnectProfile(c *ui.Context, id string) {
	p, ok := s.Profile(id)
	if !ok {
		return
	}
	s.connectProfile(c, id, p, false)
}

// ReconnectCluster reloads persisted credentials and reconnects. Open tabs of
// the active profile are preserved and refreshed.
func (s *AppState) ReconnectCluster(c *ui.Context, id string) {
	p, ok := s.Profile(id)
	if !ok || s.ConnStateOf(id).Status == StatusConnecting {
		return
	}
	if s.Store != nil {
		if data, err := s.Store.Load(); err == nil {
			for _, saved := range data.Profiles {
				if saved.ID != id {
					continue
				}
				saved.Normalize()
				p = saved
				profiles := append([]es.Profile(nil), s.Profiles.Peek()...)
				for i := range profiles {
					if profiles[i].ID == id {
						profiles[i] = p
						break
					}
				}
				s.Profiles.Set(profiles)
				break
			}
		}
	}
	preserve := s.ConnStateOf(id).Status == StatusConnected
	s.Debugf("conn", tr("重新连接 %s（保留标签=%v）"), p.Name, preserve)
	s.connectProfile(c, id, p, preserve)
}

// DisconnectCluster clears one profile's session: tabs closed, runtime data
// cleared, saved configuration kept.
func (s *AppState) DisconnectCluster(c *ui.Context, id string) {
	s.disconnectProfile(c, id, true)
}

// disconnectProfile tears down one live or in-flight session and discards its
// runtime data while keeping the saved connection configuration. Folder batch
// disconnects aggregate one toast in DisconnectFolder, so notify is false there.
func (s *AppState) disconnectProfile(c *ui.Context, id string, notify bool) bool {
	p, ok := s.Profile(id)
	if !ok {
		return false
	}
	if s.ConnStateOf(id).Status == StatusIdle {
		return false
	}
	// A single disconnect while a folder batch job is working on this profile
	// must stop that job too, otherwise a queued or in-flight attempt would
	// reconnect it afterward.
	s.cancelFolderJobsForProfile(id)
	s.resetRuntime(id)
	s.setConnState(id, ConnState{Status: StatusIdle, Message: tr("已断开"), CheckedAt: time.Now()})
	var kept []WorkspaceTab
	closed := 0
	for _, t := range s.Tabs.Peek() {
		if t.ProfileID == id {
			delete(s.browserData, t.ID)
			delete(s.queryData, t.ID)
			closed++
			continue
		}
		kept = append(kept, t)
	}
	s.Tabs.Set(kept)
	wasActive := s.ActiveProfileID.Peek() == id
	if wasActive {
		for _, t := range kept {
			if _, ok := s.connectedProfile(t.ProfileID); ok {
				s.SetActiveProfile(c, t.ProfileID)
				break
			}
		}
	}
	s.ensureActiveTab()
	if wasActive {
		// Force active tab to the newly selected profile's tab if any.
		if len(kept) == 0 {
			s.ActiveTabID.Set("")
		} else {
			s.ensureActiveTab()
		}
	}
	s.Debugf("conn", tr("断开连接 %s，关闭 %d 个标签"), p.Name, closed)
	if notify && c != nil {
		c.AddToast(ui.Toast{Title: tr("已断开 ") + p.Name, Description: tr("连接配置仍保留，可随时重新连接")})
	}
	return true
}

func (s *AppState) connectProfile(c *ui.Context, id string, p es.Profile, preserveTabs bool) {
	s.connectProfileWithDone(c, id, p, preserveTabs, nil)
}

// connectProfileWithDone runs the connection flow and invokes done on the UI
// thread once the attempt finishes (success, failure or cancellation). The
// folder batch connector uses it to release its concurrency slot; done may be
// nil.
func (s *AppState) connectProfileWithDone(c *ui.Context, id string, p es.Profile, preserveTabs bool, done func()) {
	finish := func() {
		if done != nil {
			done()
		}
	}
	if s.ConnStateOf(id).Status == StatusConnecting {
		finish()
		return
	}
	runRT := s.Runtime(id)
	runRT.connectSeq++
	seq := runRT.connectSeq
	s.setConnState(id, ConnState{Status: StatusConnecting, Message: tr("正在连接…")})
	s.Debugf("connect", tr("开始连接 %s（ID=%s，地址=%s，认证=%s，跳过TLS=%v）"),
		p.Name, p.ID, p.URLs, p.AuthLabel(), p.InsecureSkipVerify)

	type result struct {
		test  *es.TestResult
		ov    *es.Overview
		ovErr error
	}
	RunAsync(c, 45*time.Second, func(ctx context.Context) (result, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return result{}, err
		}
		defer client.Close()
		test := es.TestConnection(ctx, p)
		if !test.OK {
			return result{test: test}, errors.New(test.Error)
		}
		res := result{test: test}
		res.ov, res.ovErr = es.FetchOverview(ctx, client)
		return res, nil
	}, func(res result, err error) {
		defer finish()
		if runRT.connectSeq != seq {
			return
		}
		if res.test != nil {
			for _, step := range res.test.Steps {
				s.Debugf("connect", "test step [%s] %s (%dms): %s", step.Status, step.Name, step.DurationMs, step.Detail)
			}
		}
		if err != nil || res.test == nil || !res.test.OK {
			msg := es.FriendlyError(err)
			if res.test != nil && res.test.Error != "" {
				msg = res.test.Error
			}
			if msg == "" {
				msg = tr("连接失败")
			}
			s.setConnState(id, ConnState{Status: StatusError, Message: msg, CheckedAt: time.Now()})
			s.Debugf("connect", tr("连接失败 %s：%s"), p.Name, msg)
			title := tr("连接失败：") + p.Name
			if preserveTabs {
				title = tr("重新连接失败：") + p.Name
			}
			if c != nil {
				c.AddToast(ui.Toast{Title: title, Description: msg, Type: "error"})
			}
			return
		}
		rt := s.Runtime(id)
		rt.Info.Set(res.test.Info)
		rt.Health.Set(res.test.Health)
		rt.HealthError.Set("")
		rt.HealthLoading.Set(false)
		if res.ov != nil {
			rt.Overview.Set(res.ov)
			rt.Health.Set(&res.ov.Health)
			rt.OverviewLoaded.Set(true)
			rt.OverviewError.Set("")
		} else if res.ovErr != nil {
			rt.OverviewError.Set(es.FriendlyError(res.ovErr))
		}
		rt.OverviewLoading.Set(false)
		clusterName := ""
		version := ""
		if res.test.Info != nil {
			clusterName = res.test.Info.ClusterName
			version = res.test.Info.Version
		}
		health := ""
		nodes := 0
		indices := 0
		if res.test.Health != nil {
			health = strings.ToLower(res.test.Health.Status)
			nodes = res.test.Health.NumberOfNodes
		}
		if res.ov != nil {
			indices = len(res.ov.Indices)
		}
		rt.Console.SyncBaseURL(p.PrimaryAddress())
		s.setConnState(id, ConnState{
			Status: StatusConnected, Message: tr("已连接"), CheckedAt: time.Now(),
			ClusterName: clusterName, Version: version, Health: health, Nodes: nodes, Indices: indices,
		})
		s.Debugf("connect", tr("连接成功 %s：集群 %s，版本 %s，健康 %s，%d 节点 / %d 索引"),
			p.Name, clusterName, version, strings.ToUpper(health), nodes, indices)
		s.SetActiveProfile(c, id)
		summary := trf("%s · %s · %d 节点 / %d 索引", clusterName, strings.ToUpper(health), nodes, indices)
		if preserveTabs {
			// Refresh open browser tabs of this profile.
			for _, t := range s.Tabs.Peek() {
				if t.ProfileID == id && t.Kind == TabBrowser {
					s.SearchBrowser(c, t.ID)
				}
			}
			if c != nil {
				c.AddToast(ui.Toast{Title: tr("已重新连接 ") + p.Name, Description: summary})
			}
			return
		}
		s.OpenOverviewTab(c)
		if c != nil {
			c.AddToast(ui.Toast{Title: tr("已连接 ") + p.Name, Description: summary})
		}
	})
}

// RefreshHealth reloads only _cluster/health for a profile.
func (s *AppState) RefreshHealth(c *ui.Context, id string) {
	p, ok := s.connectedProfile(id)
	if !ok {
		return
	}
	rt := s.Runtime(id)
	rt.healthSeq++
	seq := rt.healthSeq
	rt.HealthLoading.Set(true)
	rt.HealthError.Set("")
	RunAsync(c, 20*time.Second, func(ctx context.Context) (*es.Health, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.FetchHealth(ctx, client)
	}, func(h *es.Health, err error) {
		if rt.healthSeq != seq {
			return
		}
		rt.HealthLoading.Set(false)
		if err != nil {
			rt.HealthError.Set(es.FriendlyError(err))
			return
		}
		rt.Health.Set(h)
		cs := s.ConnStateOf(id)
		cs.Health = strings.ToLower(h.Status)
		cs.Nodes = h.NumberOfNodes
		if cs.ClusterName == "" {
			cs.ClusterName = h.ClusterName
		}
		s.setConnState(id, cs)
	})
}

// RefreshOverview reloads the full cluster snapshot (health, nodes, indices,
// aliases, shards) of a profile.
func (s *AppState) RefreshOverview(c *ui.Context, id string) {
	p, ok := s.connectedProfile(id)
	if !ok {
		return
	}
	rt := s.Runtime(id)
	rt.overviewSeq++
	seq := rt.overviewSeq
	rt.OverviewLoading.Set(true)
	rt.OverviewError.Set("")
	RunAsync(c, 30*time.Second, func(ctx context.Context) (*es.Overview, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.FetchOverview(ctx, client)
	}, func(ov *es.Overview, err error) {
		if rt.overviewSeq != seq {
			return
		}
		rt.OverviewLoading.Set(false)
		if err != nil {
			rt.OverviewError.Set(es.FriendlyError(err))
			s.Debugf("overview", tr("刷新集群概览失败 %s：%s"), p.Name, es.FriendlyError(err))
			return
		}
		rt.Overview.Set(ov)
		rt.Health.Set(&ov.Health)
		rt.OverviewLoaded.Set(true)
		rt.OverviewError.Set("")
		cs := s.ConnStateOf(id)
		cs.Health = strings.ToLower(ov.Health.Status)
		cs.Nodes = ov.Health.NumberOfNodes
		cs.Indices = len(ov.Indices)
		if cs.ClusterName == "" {
			cs.ClusterName = ov.Health.ClusterName
		}
		s.setConnState(id, cs)
		s.Debugf("overview", tr("刷新集群概览成功 %s：%d 节点 / %d 索引 / %d 分片"), p.Name, len(ov.Nodes), len(ov.Indices), len(ov.Shards))
	})
}

// RefreshOverviewQuiet refreshes a profile's overview without a UI context
// (used after index mutations).
func (s *AppState) refreshOverviewForAction(c *ui.Context, id, message string) {
	if message != "" && c != nil {
		c.Toast(message)
	}
	if s.Store != nil {
		s.Debugf("action", "%s", message)
	}
	s.RefreshOverview(c, id)
}

// CreateIndex creates an index and refreshes the profile's overview.
func (s *AppState) CreateIndex(c *ui.Context, profileID, name string, shards, replicas int) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	if err := p.GuardWrite(es.WriteCreateIndex); err != nil {
		s.actionFailed(c, tr("创建索引失败"), err)
		return
	}
	RunErrAsync(c, 30*time.Second, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return es.CreateIndex(ctx, client, name, shards, replicas)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, tr("创建索引失败"), err)
			return
		}
		s.refreshOverviewForAction(c, profileID, tr("已创建索引：")+name)
	})
}

// DeleteIndex deletes an index, closes its browser tabs and refreshes.
func (s *AppState) DeleteIndex(c *ui.Context, profileID, name string) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	if err := p.GuardWrite(es.WriteDeleteIndex); err != nil {
		s.actionFailed(c, tr("删除索引失败"), err)
		return
	}
	RunErrAsync(c, 30*time.Second, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return es.DeleteIndex(ctx, client, name)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, tr("删除索引失败"), err)
			return
		}
		// Close browser tabs showing the deleted index.
		var kept []WorkspaceTab
		for _, t := range s.Tabs.Peek() {
			if t.ProfileID == profileID && t.Kind == TabBrowser && t.Index == name {
				delete(s.browserData, t.ID)
				continue
			}
			kept = append(kept, t)
		}
		s.Tabs.Set(kept)
		if _, ok := s.TabByIDPeek(s.ActiveTabID.Peek()); !ok {
			s.ensureActiveTab()
		}
		s.refreshOverviewForAction(c, profileID, tr("已删除索引：")+name)
	})
}

// RefreshIndexAction runs a simple per-index action: refresh, flush, open or
// close.
func (s *AppState) RunIndexAction(c *ui.Context, profileID, name, action string) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	var (
		label string
		op    es.WriteOp
		fn    func(context.Context, *es.Client, string) error
	)
	switch action {
	case "refresh":
		label = tr("刷新索引")
		op = es.WriteRefreshIndex
		fn = es.RefreshIndex
	case "flush":
		label = tr("Flush 索引")
		op = es.WriteFlushIndex
		fn = es.FlushIndex
	case "open":
		label = tr("打开索引")
		op = es.WriteOpenIndex
		fn = es.OpenIndex
	case "close":
		label = tr("关闭索引")
		op = es.WriteCloseIndex
		fn = es.CloseIndex
	default:
		return
	}
	if err := p.GuardWrite(op); err != nil {
		s.actionFailed(c, label+tr("失败"), err)
		return
	}
	RunErrAsync(c, 30*time.Second, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return fn(ctx, client, name)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, label+tr("失败"), err)
			return
		}
		s.refreshOverviewForAction(c, profileID, label+tr("成功：")+name)
	})
}

// ForceMergeIndex runs _forcemerge with the dialog options.
func (s *AppState) ForceMergeIndex(c *ui.Context, profileID, name string, opt es.ForceMergeOptions) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	if err := p.GuardWrite(es.WriteForceMerge); err != nil {
		s.actionFailed(c, tr("Force Merge 失败"), err)
		return
	}
	RunErrAsync(c, 2*time.Minute, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return es.ForceMergeIndex(ctx, client, name, opt)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, tr("Force Merge 失败"), err)
			return
		}
		s.refreshOverviewForAction(c, profileID, tr("Force Merge 完成：")+name)
	})
}

// AddAlias adds an alias to an index and refreshes the overview.
func (s *AppState) AddAlias(c *ui.Context, profileID, index, alias string) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	if err := p.GuardWrite(es.WriteAddAlias); err != nil {
		s.actionFailed(c, tr("创建别名失败"), err)
		return
	}
	RunErrAsync(c, 30*time.Second, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return es.AddAlias(ctx, client, index, alias)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, tr("创建别名失败"), err)
			return
		}
		s.refreshOverviewForAction(c, profileID, tr("已为 ")+index+tr(" 创建别名：")+alias)
	})
}

// RemoveAlias removes an alias from an index and refreshes the overview.
func (s *AppState) RemoveAlias(c *ui.Context, profileID, index, alias string) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		return
	}
	if err := p.GuardWrite(es.WriteRemoveAlias); err != nil {
		s.actionFailed(c, tr("删除别名失败"), err)
		return
	}
	RunErrAsync(c, 30*time.Second, func(ctx context.Context) error {
		client, err := es.NewClient(p)
		if err != nil {
			return err
		}
		defer client.Close()
		return es.RemoveAlias(ctx, client, index, alias)
	}, func(err error) {
		if err != nil {
			s.actionFailed(c, tr("删除别名失败"), err)
			return
		}
		s.refreshOverviewForAction(c, profileID, tr("已删除别名：")+alias)
	})
}

// AnalyzeText runs the analyze API and delivers tokens to onDone on the UI thread.
func (s *AppState) AnalyzeText(c *ui.Context, profileID, index, analyzer, text string, onDone func([]es.AnalyzeToken, error)) {
	p, ok := s.connectedProfile(profileID)
	if !ok {
		if onDone != nil {
			onDone(nil, errors.New(tr("连接未就绪")))
		}
		return
	}
	RunAsync(c, 20*time.Second, func(ctx context.Context) ([]es.AnalyzeToken, error) {
		client, err := es.NewClient(p)
		if err != nil {
			return nil, err
		}
		defer client.Close()
		return es.AnalyzeText(ctx, client, index, analyzer, text)
	}, func(tokens []es.AnalyzeToken, err error) {
		if err != nil {
			if onDone != nil {
				onDone(nil, errors.New(es.FriendlyError(err)))
			}
			return
		}
		if onDone != nil {
			onDone(tokens, nil)
		}
	})
}

func (s *AppState) actionFailed(c *ui.Context, title string, err error) {
	msg := es.FriendlyError(err)
	s.Debugf("action", "%s: %s", title, msg)
	if c != nil {
		c.AddToast(ui.Toast{Title: title, Description: msg, Type: "error"})
	}
}
