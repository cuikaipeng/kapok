package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
	"github.com/egoist/mygo/ui/editor"

	"github.com/cuikaipeng/kapok/assets"
	"github.com/cuikaipeng/kapok/internal/core"
	"github.com/cuikaipeng/kapok/internal/i18n"
	"github.com/cuikaipeng/kapok/internal/theme"
)

// Settings section indices for the standalone Settings window left navigation.
const (
	SettingsSecAppearance = iota
	SettingsSecToolbar
	SettingsSecLanguage
	SettingsSecEditor
	SettingsSecUpdates
)

// App holds the reactive state shared across Kapok's editor and standalone settings windows.
type App struct {
	Window              *mygo.Window
	SettingsWindow      *mygo.Window
	SettingsPath        string
	SessionPath         string
	Settings            core.Settings
	UpdaterPluginActive bool
	CheckReleaseFn      ReleaseCheckFunc

	// Unified Theme Family + Appearance Mode ("system", "light", "dark").
	// Switching between Light and Dark keeps the selected ThemeID while swapping
	// seamlessly to that family's Light or Dark variant.
	AppearanceMode *ui.Signal[string]
	SystemDark     *ui.Signal[bool]
	ThemeID        *ui.Signal[string]
	Theme          *ui.Signal[*theme.Preset]
	UITheme        *ui.Memo[*ui.Theme]

	// Multi-language localization ("system", "en", "zh-Hans").
	LangMode     *ui.Signal[string]
	SystemLocale *ui.Signal[string]
	Lang         *ui.Memo[i18n.Lang]

	// Documents and workspace folder.
	Docs       *ui.Signal[[]*Document]
	ActiveID   *ui.Signal[string]
	FolderRoot *ui.Signal[*core.FileNode]
	untitledN  int

	// Layout & panel state.
	SidebarTab        *ui.Signal[int] // 0 = Files, 1 = Outline
	SettingsSection   *ui.Signal[int]
	ViewMode          *ui.Signal[int] // 0 = Editor, 1 = Split, 2 = Diff
	DiffLayout        *ui.Signal[int] // 0 = Split, 1 = Unified
	ShowSidebar       *ui.Signal[bool]
	ShowInspector     *ui.Signal[bool]
	ShowStatusBar     *ui.Signal[bool]
	SidebarWidth      *ui.Signal[float32]
	InspectorWidth    *ui.Signal[float32]
	SplitPercent      *ui.Signal[float32]
	ToolbarButtons    *ui.Signal[[]core.ToolbarButtonConfig]
	PendingCloseDocID *ui.Signal[string]
	CloseConfirmOpen  *ui.Signal[bool]

	// Editor preferences (reactive).
	FontFamily       *ui.Signal[string]
	FontSize         *ui.Signal[float32]
	LineHeight       *ui.Signal[float32]
	TabSize          *ui.Signal[int]
	SoftWrap         *ui.Signal[bool]
	ShowLineNumbers  *ui.Signal[bool]
	ShowInvisibles   *ui.Signal[bool]
	ShowIndentGuides *ui.Signal[bool]
	BracketColors    *ui.Signal[bool]
	AutoSpaceCJK     *ui.Signal[bool]
	AutoSave         *ui.Signal[bool]
	AutoSaveDelay    time.Duration
	autoSaveMu       sync.Mutex
	autoSaveTimers   map[string]*time.Timer

	// Session persistence (open tabs, active tab, workspace folder, unsaved drafts).
	SessionDelay    time.Duration
	sessionMu       sync.Mutex
	sessionTimer    *time.Timer
	sessionActive   bool
	lastSessionData []byte

	// Software update state.
	AutoCheckUpdates    *ui.Signal[bool]
	AutoDownloadUpdates *ui.Signal[bool]
	UpdateState         *ui.Signal[string] // idle, checking, latest, available, norelease, error
	UpdateVersion       *ui.Signal[string]
	UpdateNotes         *ui.Signal[string]
	UpdateURL           *ui.Signal[string]
	UpdateError         *ui.Signal[string]
	UpdateLastChecked   *ui.Signal[string]
	UpdateDialogOpen    *ui.Signal[bool]

	// Command Palette.
	Palette *command.State

	// Advanced PCRE/ICU-style Regex Find & Replace state (powered by regexp2).
	RegexFindOpen *ui.Signal[bool]
	RegexQuery    *ui.Signal[string]
	RegexReplace  *ui.Signal[string]
	RegexUseRegex *ui.Signal[bool]
	RegexCase     *ui.Signal[bool]
	RegexWord     *ui.Signal[bool]
	RegexError    *ui.Signal[string]
	RegexMatches  *ui.Signal[[]core.SearchMatch]
	RegexIndex    *ui.Signal[int]

	// Hooks wired when views mount.
	notify  func(msg string)
	openURL func(url string)
	postUI  func(fn func())
}

// New creates a Kapok App using persisted settings at settingsPath (or default when empty).
func New(settingsPath string) *App {
	if settingsPath == "" {
		settingsPath = core.SettingsPath()
	}
	cfg := core.LoadSettings(settingsPath)
	// Only register the user's configured bundled font (0 fonts when using System Default)
	// so unused embedded TTF binaries are never copied into CoreText/CFData memory at startup.
	assets.EnsureFontRegistered(cfg.FontFamily)

	sysDark := false
	sysLocale := detectInitialSystemLocale()
	resolvedLang := i18n.ResolveMode(cfg.Language, sysLocale)

	fam := theme.FamilyByID(cfg.ThemeID)
	cfg.ThemeID = fam.ID
	effectiveDark := effectiveDarkFor(cfg.AppearanceMode, sysDark)
	initialPreset := fam.Variant(effectiveDark)

	a := &App{
		SettingsPath:        settingsPath,
		SessionPath:         core.SessionPathForSettings(settingsPath),
		Settings:            cfg,
		AppearanceMode:      ui.NewSignal(cfg.AppearanceMode),
		SystemDark:          ui.NewSignal(sysDark),
		ThemeID:             ui.NewSignal(fam.ID),
		Theme:               ui.NewSignal(initialPreset),
		LangMode:            ui.NewSignal(cfg.Language),
		SystemLocale:        ui.NewSignal(sysLocale),
		Docs:                ui.NewSignalFunc[[]*Document](nil, nil),
		ActiveID:            ui.NewSignal(""),
		FolderRoot:          ui.NewSignalFunc[*core.FileNode](nil, nil),
		SidebarTab:          ui.NewSignal(0),
		SettingsSection:     ui.NewSignal(0),
		ViewMode:            ui.NewSignal(0),
		DiffLayout:          ui.NewSignal(0),
		ShowSidebar:         ui.NewSignal(cfg.ShowSidebar),
		ShowInspector:       ui.NewSignal(cfg.ShowInspector),
		ShowStatusBar:       ui.NewSignal(cfg.ShowStatusBar),
		SidebarWidth:        ui.NewSignal(cfg.SidebarWidth),
		InspectorWidth:      ui.NewSignal(cfg.InspectorWidth),
		SplitPercent:        ui.NewSignal[float32](50),
		ToolbarButtons:      ui.NewSignalFunc(core.NormalizeToolbarButtons(cfg.ToolbarButtons), nil),
		PendingCloseDocID:   ui.NewSignal(""),
		CloseConfirmOpen:    ui.NewSignal(false),
		FontFamily:          ui.NewSignal(cfg.FontFamily),
		FontSize:            ui.NewSignal(cfg.FontSize),
		LineHeight:          ui.NewSignal(cfg.LineHeight),
		TabSize:             ui.NewSignal(cfg.TabSize),
		SoftWrap:            ui.NewSignal(cfg.SoftWrap),
		ShowLineNumbers:     ui.NewSignal(cfg.ShowLineNumbers),
		ShowInvisibles:      ui.NewSignal(cfg.ShowInvisibles),
		ShowIndentGuides:    ui.NewSignal(cfg.ShowIndentGuides),
		BracketColors:       ui.NewSignal(cfg.BracketColors),
		AutoSpaceCJK:        ui.NewSignal(cfg.AutoSpaceCJK),
		AutoSave:            ui.NewSignal(cfg.AutoSave),
		AutoSaveDelay:       800 * time.Millisecond,
		autoSaveTimers:      map[string]*time.Timer{},
		SessionDelay:        400 * time.Millisecond,
		AutoCheckUpdates:    ui.NewSignal(cfg.AutoCheckUpdates),
		AutoDownloadUpdates: ui.NewSignal(cfg.AutoDownloadUpdates),
		UpdateState:         ui.NewSignal("idle"),
		UpdateVersion:       ui.NewSignal(AppVersion),
		UpdateNotes:         ui.NewSignal(""),
		UpdateURL:           ui.NewSignal("https://github.com/" + GitHubRepo + "/releases"),
		UpdateError:         ui.NewSignal(""),
		UpdateLastChecked:   ui.NewSignal(""),
		UpdateDialogOpen:    ui.NewSignal(false),
		Palette:             command.NewState(),
		RegexFindOpen:       ui.NewSignal(false),
		RegexQuery:          ui.NewSignal(""),
		RegexReplace:        ui.NewSignal(""),
		RegexUseRegex:       ui.NewSignal(true),
		RegexCase:           ui.NewSignal(false),
		RegexWord:           ui.NewSignal(false),
		RegexError:          ui.NewSignal(""),
		RegexMatches:        ui.NewSignalFunc[[]core.SearchMatch](nil, nil),
		RegexIndex:          ui.NewSignal(0),
	}

	a.UITheme = ui.NewMemo(func() *ui.Theme {
		return a.Theme.Get().UI
	})
	a.Lang = ui.NewMemo(func() i18n.Lang {
		return i18n.ResolveMode(a.LangMode.Get(), a.SystemLocale.Get())
	})
	a.syncPaletteLabels(resolvedLang)

	if !a.restoreSession(resolvedLang, initialPreset, cfg) {
		welcome := NewWelcomeDocument(resolvedLang, initialPreset, cfg)
		a.Docs.Set([]*Document{welcome})
		a.ActiveID.Set(welcome.ID)
	}
	return a
}

func detectInitialSystemLocale() string {
	for _, k := range []string{"MYGO_LOCALE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			tag, _, _ := strings.Cut(v, ".")
			if tag != "" && tag != "C" && tag != "POSIX" {
				return tag
			}
		}
	}
	return "en"
}

func effectiveDarkFor(mode string, systemDark bool) bool {
	switch mode {
	case core.AppearanceLight:
		return false
	case core.AppearanceDark:
		return true
	default:
		return systemDark
	}
}

// EffectiveDark reports reactively whether the app is currently displaying dark polarity.
func (a *App) EffectiveDark() bool {
	return effectiveDarkFor(a.AppearanceMode.Get(), a.SystemDark.Get())
}

// EffectiveDarkPeek reports non-reactively whether the app is currently displaying dark polarity.
func (a *App) EffectiveDarkPeek() bool {
	return effectiveDarkFor(a.AppearanceMode.Peek(), a.SystemDark.Peek())
}

// T returns the localized string catalog reactively (use inside view bindings).
func (a *App) T() *i18n.Strings { return i18n.For(a.Lang.Get()) }

// TPeek returns the localized string catalog without reactive tracking (use in handlers).
func (a *App) TPeek() *i18n.Strings { return i18n.For(a.Lang.Peek()) }

// IsZH reports reactively whether the active display language is Chinese.
func (a *App) IsZH() bool { return a.Lang.Get() == i18n.LangZH }

// IsZHPeek reports non-reactively whether the active display language is Chinese.
func (a *App) IsZHPeek() bool { return a.Lang.Peek() == i18n.LangZH }

func (a *App) syncPaletteLabels(lang i18n.Lang) {
	tr := i18n.For(lang)
	a.Palette.Label = tr.PaletteLabel
	a.Palette.Placeholder = tr.PalettePlaceholder
	a.Palette.EmptyText = tr.PaletteEmpty
}

// OpenSettings opens or focuses Kapok's standalone Settings window.
func (a *App) OpenSettings() {
	if a.SettingsWindow != nil {
		a.SettingsWindow.Focus()
		return
	}
	if a.Window == nil {
		return // headless tests render a.SettingsView directly
	}
	preset := a.Theme.Peek()
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:           a.TPeek().SettingsTitle + " — Kapok",
		Width:           760,
		Height:          600,
		MinWidth:        640,
		MinHeight:       460,
		StateKey:        "kapok-settings",
		TitleBarStyle:   mygo.TitleBarHiddenInset,
		TitleBarHeight:  38,
		BackgroundColor: preset.ChromeBg,
		Content:         ui.View(a.SettingsView),
	})
	_ = w.SetIcon(assets.IconPNG)
	a.SettingsWindow = w
	w.OnClosed(func() {
		if a.SettingsWindow == w {
			a.SettingsWindow = nil
		}
	})
}

// OpenSettingsSection opens or focuses the standalone Settings window on a specific category.
func (a *App) OpenSettingsSection(sec int) {
	a.SettingsSection.Set(sec)
	a.OpenSettings()
}

// SetToolbarButtonVisible shows or hides a customizable right-side titlebar button.
func (a *App) SetToolbarButtonVisible(id string, visible bool) {
	items := slices.Clone(a.ToolbarButtons.Peek())
	changed := false
	for i := range items {
		if items[i].ID == id && items[i].Visible != visible {
			items[i].Visible = visible
			changed = true
			break
		}
	}
	if !changed {
		return
	}
	a.ToolbarButtons.Set(items)
	a.PersistSettings()
}

// MoveToolbarButton reorders a customizable right-side titlebar button by delta (-1 left/up, +1 right/down).
func (a *App) MoveToolbarButton(id string, delta int) {
	items := slices.Clone(a.ToolbarButtons.Peek())
	idx := slices.IndexFunc(items, func(c core.ToolbarButtonConfig) bool { return c.ID == id })
	if idx < 0 {
		return
	}
	next := idx + delta
	if next < 0 || next >= len(items) {
		return
	}
	items[idx], items[next] = items[next], items[idx]
	a.ToolbarButtons.Set(items)
	a.PersistSettings()
}

// ReorderToolbarButtons reorders customizable titlebar buttons using MyGo's list drag semantics.
func (a *App) ReorderToolbarButtons(rows []int, to int) {
	items := a.ToolbarButtons.Peek()
	if len(rows) == 0 || len(items) == 0 {
		return
	}
	next := ui.MoveItems(items, rows, to)
	a.ToolbarButtons.Set(next)
	a.PersistSettings()
}

// MoveToolbarButtonTo moves srcID to the position currently occupied by dstID.
func (a *App) MoveToolbarButtonTo(srcID, dstID string) {
	a.PlaceToolbarButton(srcID, dstID)
}

// SetToolbarButtonAtVisibleIndex enables id (if hidden) and places it at exact visual
// insertion slot insertSlot (0..len(visible)) among the currently visible top-bar buttons.
// Because ordering operates strictly on visible slots (separate from hidden buttons),
// reordering and inserting can never scramble order or mis-index around hidden items.
func (a *App) SetToolbarButtonAtVisibleIndex(id string, insertSlot int) {
	if id == "" {
		return
	}
	cur := a.ToolbarButtons.Peek()
	exists := false
	var vis, hidden []core.ToolbarButtonConfig
	oldVisIdx := -1
	for _, it := range cur {
		if it.ID == id {
			exists = true
		}
		if it.Visible {
			if it.ID == id {
				oldVisIdx = len(vis)
			}
			vis = append(vis, it)
		} else {
			hidden = append(hidden, it)
		}
	}
	if !exists {
		return
	}

	if oldVisIdx >= 0 {
		vis = slices.Delete(vis, oldVisIdx, oldVisIdx+1)
		if oldVisIdx < insertSlot {
			insertSlot--
		}
	} else {
		hidden = slices.DeleteFunc(hidden, func(c core.ToolbarButtonConfig) bool { return c.ID == id })
	}

	if insertSlot < 0 {
		insertSlot = 0
	}
	if insertSlot > len(vis) {
		insertSlot = len(vis)
	}
	vis = slices.Insert(vis, insertSlot, core.ToolbarButtonConfig{ID: id, Visible: true})

	next := make([]core.ToolbarButtonConfig, 0, len(vis)+len(hidden))
	next = append(next, vis...)
	next = append(next, hidden...)
	a.ToolbarButtons.Set(next)
	a.PersistSettings()
}

// PlaceToolbarButton enables id and places it at dstID's slot (or appends it before
// the pinned Settings button when dstID is empty).
func (a *App) PlaceToolbarButton(id, dstID string) {
	if id == "" {
		return
	}
	cur := a.ToolbarButtons.Peek()
	if dstID == "" {
		visCount := 0
		for _, it := range cur {
			if it.Visible {
				visCount++
			}
		}
		a.SetToolbarButtonAtVisibleIndex(id, visCount)
		return
	}
	if dstID == id {
		return
	}
	visIdx := 0
	srcVis := -1
	dstVis := -1
	for _, it := range cur {
		if !it.Visible {
			continue
		}
		if it.ID == id {
			srcVis = visIdx
		}
		if it.ID == dstID {
			dstVis = visIdx
		}
		visIdx++
	}
	if dstVis < 0 {
		a.SetToolbarButtonAtVisibleIndex(id, visIdx)
		return
	}
	if srcVis >= 0 && srcVis < dstVis {
		a.SetToolbarButtonAtVisibleIndex(id, dstVis+1)
		return
	}
	a.SetToolbarButtonAtVisibleIndex(id, dstVis)
}

// ResetToolbarButtons restores the default visibility and order of right-side titlebar buttons.
func (a *App) ResetToolbarButtons() {
	a.ToolbarButtons.Set(core.DefaultToolbarButtons())
	a.PersistSettings()
}

// SetFontFamily switches the active editor font family (empty string = system default monospace).
func (a *App) SetFontFamily(family string) {
	assets.EnsureFontRegistered(family)
	a.FontFamily.Set(family)
	a.SyncAllEditors()
	label := family
	if label == "" {
		label = a.TPeek().FontSystemDefault
	}
	a.toast(fmt.Sprintf(a.TPeek().ToastFontSwitched, label))
}

// Current returns the currently active document (reactive).
func (a *App) Current() *Document {
	docs := a.Docs.Get()
	id := a.ActiveID.Get()
	for _, d := range docs {
		if d.ID == id {
			return d
		}
	}
	if len(docs) > 0 {
		return docs[0]
	}
	return nil
}

// CurrentPeek returns the active document without registering reactive subscriptions.
func (a *App) CurrentPeek() *Document {
	docs := a.Docs.Peek()
	id := a.ActiveID.Peek()
	for _, d := range docs {
		if d.ID == id {
			return d
		}
	}
	if len(docs) > 0 {
		return docs[0]
	}
	return nil
}

func (a *App) toast(msg string) {
	if a.notify != nil && msg != "" {
		a.notify(msg)
	}
}

func (a *App) currentSettings() core.Settings {
	s := a.Settings
	s.AppearanceMode = a.AppearanceMode.Peek()
	s.ThemeID = a.ThemeID.Peek()
	s.Language = a.LangMode.Peek()
	s.FontFamily = a.FontFamily.Peek()
	s.FontSize = a.FontSize.Peek()
	s.LineHeight = a.LineHeight.Peek()
	s.TabSize = a.TabSize.Peek()
	s.SoftWrap = a.SoftWrap.Peek()
	s.ShowLineNumbers = a.ShowLineNumbers.Peek()
	s.ShowInvisibles = a.ShowInvisibles.Peek()
	s.ShowIndentGuides = a.ShowIndentGuides.Peek()
	s.BracketColors = a.BracketColors.Peek()
	s.AutoSpaceCJK = a.AutoSpaceCJK.Peek()
	s.AutoSave = a.AutoSave.Peek()
	s.ShowSidebar = a.ShowSidebar.Peek()
	s.ShowInspector = a.ShowInspector.Peek()
	s.ShowStatusBar = a.ShowStatusBar.Peek()
	s.SidebarWidth = a.SidebarWidth.Peek()
	s.InspectorWidth = a.InspectorWidth.Peek()
	s.ToolbarButtons = slices.Clone(a.ToolbarButtons.Peek())
	s.AutoCheckUpdates = a.AutoCheckUpdates.Peek()
	s.AutoDownloadUpdates = a.AutoDownloadUpdates.Peek()
	return s
}

// PersistSettings saves current settings to disk (best-effort).
func (a *App) PersistSettings() {
	a.Settings = a.currentSettings()
	if a.SettingsPath != "" {
		_ = core.SaveSettings(a.SettingsPath, a.Settings)
	}
}

// BuildSession snapshots open tabs, active tab, workspace folder, caret/scroll positions,
// and unsaved drafts so restarts and macOS reboots resume cleanly.
func (a *App) BuildSession() core.Session {
	return ui.Untrack(func() core.Session {
		docs := a.Docs.Peek()
		activeID := a.ActiveID.Peek()
		tabs := make([]core.SessionTab, 0, len(docs))
		activeIdx := 0

		for _, d := range docs {
			path := d.Path.Peek()
			modified := d.Buffer.Modified()

			// Skip unmodified Welcome.md so the intro doc never lingers after the user opens real files.
			if d.IsWelcome && !modified {
				continue
			}

			scrollY := d.Primary.ScrollY()
			if scrollY == 0 && d.pendingScrollY > 0 {
				scrollY = d.pendingScrollY
			}

			if path != "" {
				tab := core.SessionTab{
					Path:     path,
					Title:    d.Title.Peek(),
					LangName: d.LangName.Peek(),
					Encoding: d.Encoding.Peek(),
					Caret:    d.Primary.Cursor(),
					ScrollY:  scrollY,
				}
				if modified && d.Buffer.Len() <= core.MaxSessionDraftBytes {
					tab.Dirty = true
					tab.DraftContent = d.Buffer.String()
				}
				if d.ID == activeID {
					activeIdx = len(tabs)
				}
				tabs = append(tabs, tab)
				continue
			}

			// Preserve unsaved non-empty untitled tabs (e.g. across macOS reboot or crash).
			if modified && d.Buffer.Len() > 0 && d.Buffer.Len() <= core.MaxSessionDraftBytes {
				tab := core.SessionTab{
					Title:        d.Title.Peek(),
					LangName:     d.LangName.Peek(),
					Encoding:     d.Encoding.Peek(),
					Caret:        d.Primary.Cursor(),
					ScrollY:      scrollY,
					Dirty:        true,
					DraftContent: d.Buffer.String(),
					IsUntitled:   true,
				}
				if d.ID == activeID {
					activeIdx = len(tabs)
				}
				tabs = append(tabs, tab)
			}
		}

		var folderPath string
		if root := a.FolderRoot.Peek(); root != nil {
			folderPath = root.Path
		}

		return core.Session{
			Version:     1,
			Tabs:        tabs,
			ActiveIndex: activeIdx,
			FolderPath:  folderPath,
		}
	})
}

// CancelPendingSessionSave cancels any queued debounced session write.
func (a *App) CancelPendingSessionSave() {
	a.sessionMu.Lock()
	if a.sessionTimer != nil {
		a.sessionTimer.Stop()
		a.sessionTimer = nil
	}
	a.sessionMu.Unlock()
}

// PersistSession immediately and atomically writes the current session to disk.
func (a *App) PersistSession() {
	a.CancelPendingSessionSave()
	if a.SessionPath == "" {
		return
	}
	sess := a.BuildSession()
	if !a.sessionActive && len(sess.Tabs) == 0 && sess.FolderPath == "" {
		return
	}
	a.sessionActive = true
	encoded, err := json.Marshal(sess)
	if err == nil && len(a.lastSessionData) > 0 && bytes.Equal(encoded, a.lastSessionData) {
		return
	}
	if err := core.SaveSession(a.SessionPath, sess); err == nil && len(encoded) > 0 {
		a.lastSessionData = encoded
	}
}

// SchedulePersistSession debounces a session save during typing or scrolling so drafts
// and cursor/scroll state stay fresh without excessive disk writes.
func (a *App) SchedulePersistSession() {
	if a.SessionPath == "" {
		return
	}
	delay := a.SessionDelay
	if delay <= 0 {
		delay = 400 * time.Millisecond
	}
	a.sessionMu.Lock()
	if a.sessionTimer != nil {
		a.sessionTimer.Stop()
	}
	a.sessionTimer = time.AfterFunc(delay, func() {
		run := func() {
			a.PersistSession()
		}
		if a.Window != nil {
			a.Window.Update(run)
		} else if a.postUI != nil {
			a.postUI(run)
		} else {
			run()
		}
	})
	a.sessionMu.Unlock()
}

// restoreSession loads session.json (if present) and restores open tabs, active tab,
// unsaved drafts, caret/scroll state, and workspace folder. Returns false on a brand-new
// install with no saved session so Welcome.md is shown once.
func (a *App) restoreSession(lang i18n.Lang, preset *theme.Preset, cfg core.Settings) bool {
	sess, ok := core.LoadSession(a.SessionPath)
	if !ok {
		return false
	}
	a.sessionActive = true

	if sess.FolderPath != "" {
		if info, err := os.Stat(sess.FolderPath); err == nil && info.IsDir() {
			if node, err := core.ScanFolder(sess.FolderPath, 4); err == nil {
				a.FolderRoot.Set(node)
			}
		}
	}

	seenPaths := make(map[string]bool, len(sess.Tabs))
	restored := make([]*Document, 0, len(sess.Tabs))
	activeRestored := -1

	for i, tab := range sess.Tabs {
		var doc *Document
		if tab.Path != "" {
			abs, err := filepath.Abs(tab.Path)
			if err != nil {
				abs = tab.Path
			}
			if seenPaths[abs] {
				continue
			}
			d, err := OpenFileDocument(abs, preset, cfg)
			if err != nil {
				// File was moved, deleted, or on an unmounted volume; skip cleanly.
				continue
			}
			seenPaths[abs] = true
			if tab.Encoding != "" && tab.Encoding != d.Encoding.Peek() {
				if tab.Dirty {
					d.Encoding.Set(tab.Encoding)
				} else {
					_ = d.ReopenWithEncoding(tab.Encoding)
				}
			}
			if tab.LangName != "" && tab.LangName != d.LangName.Peek() {
				d.SetLanguage(tab.LangName)
			}
			if tab.Dirty && tab.DraftContent != d.Buffer.String() {
				d.Buffer.Edit(editor.Edit{Start: 0, End: d.Buffer.Len(), Text: tab.DraftContent})
				d.lastAutoSpaceVer = d.Buffer.Version()
				d.lastAutoSpaceLen = d.Buffer.Len()
			}
			doc = d
		} else if tab.IsUntitled && tab.DraftContent != "" {
			a.untitledN++
			d := NewUntitledDocument(a.untitledN, i18n.For(lang).Untitled, preset, cfg)
			if tab.Title != "" {
				d.Title.Set(tab.Title)
			}
			d.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: tab.DraftContent})
			d.lastAutoSpaceVer = d.Buffer.Version()
			d.lastAutoSpaceLen = d.Buffer.Len()
			if tab.LangName != "" && tab.LangName != "Plain Text" {
				d.SetLanguage(tab.LangName)
			}
			if tab.Encoding != "" {
				d.Encoding.Set(tab.Encoding)
			}
			doc = d
		}
		if doc == nil {
			continue
		}
		if tab.Caret > 0 {
			c := min(tab.Caret, doc.Buffer.Len())
			doc.Primary.Select(c, c)
		}
		if tab.ScrollY > 0 {
			doc.pendingScrollY = tab.ScrollY
		}
		if i == sess.ActiveIndex {
			activeRestored = len(restored)
		}
		restored = append(restored, doc)
	}

	if len(restored) == 0 {
		a.untitledN++
		fresh := NewUntitledDocument(a.untitledN, i18n.For(lang).Untitled, preset, cfg)
		a.Docs.Set([]*Document{fresh})
		a.ActiveID.Set(fresh.ID)
		return true
	}

	if activeRestored < 0 {
		activeRestored = min(sess.ActiveIndex, len(restored)-1)
	}
	a.Docs.Set(restored)
	a.ActiveID.Set(restored[activeRestored].ID)
	return true
}

// LoadGitBases kicks off background Git HEAD diff loading for all open disk-backed tabs
// once the native window is ready.
func (a *App) LoadGitBases() {
	if a.Window == nil {
		return
	}
	for _, d := range a.Docs.Peek() {
		d.LoadGitBaseAsync(a.Window)
	}
}

// ActivateDoc switches the active tab to id and persists the active tab index.
func (a *App) ActivateDoc(id string) {
	if id == "" || a.ActiveID.Peek() == id {
		return
	}
	if a.FindDoc(id) == nil {
		return
	}
	a.ActiveID.Set(id)
	if a.sessionActive {
		a.PersistSession()
	}
}

// ApplyResolvedTheme resolves the Light or Dark variant of the selected Theme Family
// and updates every open editor plus both main and Settings windows.
func (a *App) ApplyResolvedTheme() {
	mode := a.AppearanceMode.Peek()
	preset := theme.Resolve(a.ThemeID.Peek(), a.EffectiveDarkPeek())
	a.Theme.Set(preset)

	cfg := a.currentSettings()
	for _, d := range a.Docs.Peek() {
		d.ApplyAppearance(preset, cfg)
	}
	if a.Window != nil {
		_ = a.Window.SetBackgroundColor(preset.ChromeBg)
		if a.SettingsWindow != nil {
			_ = a.SettingsWindow.SetBackgroundColor(preset.ChromeBg)
		}
		switch mode {
		case core.AppearanceLight:
			mygo.Theme.SetSource(mygo.ThemeLight)
		case core.AppearanceDark:
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
	}
}

// SetAppearanceMode switches between "system", "light", and "dark" while keeping the active Theme Family.
func (a *App) SetAppearanceMode(mode string) {
	switch mode {
	case core.AppearanceSystem, core.AppearanceLight, core.AppearanceDark:
	default:
		mode = core.AppearanceSystem
	}
	a.AppearanceMode.Set(mode)
	a.ApplyResolvedTheme()
	a.PersistSettings()
	if a.Window != nil {
		mygo.App.SetMenu(a.BuildMenu())
	}
	tr := a.TPeek()
	modeLabel := tr.ModeSystemLabel
	if mode == core.AppearanceLight {
		modeLabel = tr.ModeLightLabel
	} else if mode == core.AppearanceDark {
		modeLabel = tr.ModeDarkLabel
	}
	a.toast(fmt.Sprintf(tr.ToastAppearanceSet, modeLabel))
}

// OnSystemAppearanceChanged responds to OS light/dark changes automatically.
func (a *App) OnSystemAppearanceChanged(dark bool) {
	if a.SystemDark.Peek() == dark {
		return
	}
	a.SystemDark.Set(dark)
	if a.AppearanceMode.Peek() == core.AppearanceSystem {
		a.ApplyResolvedTheme()
	}
}

// SelectTheme chooses a unified Theme Family. Its Light or Dark variant is chosen
// automatically according to the active AppearanceMode and OS theme.
func (a *App) SelectTheme(familyID string) {
	fam := theme.FamilyByID(familyID)
	a.ThemeID.Set(fam.ID)
	a.ApplyResolvedTheme()
	a.PersistSettings()
	if a.Window != nil {
		mygo.App.SetMenu(a.BuildMenu())
	}
	a.toast(fmt.Sprintf(a.TPeek().ToastThemeSwitched, fam.DisplayName(a.IsZHPeek())))
}

// SetLanguageMode switches the display language between "system", "en", and "zh-Hans" live.
func (a *App) SetLanguageMode(mode string) {
	switch mode {
	case i18n.ModeSystem, i18n.ModeEN, i18n.ModeZH:
	default:
		mode = i18n.ModeSystem
	}
	a.LangMode.Set(mode)

	if a.Window != nil {
		if mode == i18n.ModeSystem {
			mygo.App.SetLocale("")
			a.SystemLocale.Set(mygo.App.Locale())
		} else {
			mygo.App.SetLocale(mode)
		}
	}

	resolved := i18n.ResolveMode(mode, a.SystemLocale.Peek())
	a.syncPaletteLabels(resolved)
	for _, d := range a.Docs.Peek() {
		d.RefreshWelcomeLanguage(resolved)
	}
	if a.Window != nil {
		mygo.App.SetMenu(a.BuildMenu())
	}
	if a.SettingsWindow != nil {
		a.SettingsWindow.SetTitle(i18n.For(resolved).SettingsTitle + " — Kapok")
	}
	a.PersistSettings()

	tr := i18n.For(resolved)
	label := tr.LangSystemOpt
	if mode == i18n.ModeEN {
		label = tr.LangEnglishOpt
	} else if mode == i18n.ModeZH {
		label = tr.LangChineseOpt
	}
	a.toast(fmt.Sprintf(tr.ToastLanguageSet, label))
}

// OnSystemLocaleChanged reacts when the operating system language changes.
func (a *App) OnSystemLocaleChanged(locale string) {
	if locale == "" || a.SystemLocale.Peek() == locale {
		return
	}
	a.SystemLocale.Set(locale)
	resolved := i18n.ResolveMode(a.LangMode.Peek(), locale)
	a.syncPaletteLabels(resolved)
	for _, d := range a.Docs.Peek() {
		d.RefreshWelcomeLanguage(resolved)
	}
	if a.Window != nil {
		mygo.App.SetMenu(a.BuildMenu())
	}
	if a.SettingsWindow != nil {
		a.SettingsWindow.SetTitle(i18n.For(resolved).SettingsTitle + " — Kapok")
	}
}

// SyncAllEditors applies current font/wrap/guide/theme settings to every open document.
func (a *App) SyncAllEditors() {
	p := a.Theme.Peek()
	cfg := a.currentSettings()
	for _, d := range a.Docs.Peek() {
		d.ApplyAppearance(p, cfg)
	}
	a.PersistSettings()
}

// NewDocument opens a clean untitled document tab.
func (a *App) NewDocument() *Document {
	a.untitledN++
	doc := NewUntitledDocument(a.untitledN, a.TPeek().Untitled, a.Theme.Peek(), a.currentSettings())
	docs := append(slices.Clone(a.Docs.Peek()), doc)
	a.Docs.Set(docs)
	a.ActiveID.Set(doc.ID)
	a.ViewMode.Set(0)
	return doc
}

// OpenPaths handles files or directories passed via CLI, file association, or drag-and-drop.
func (a *App) OpenPaths(paths []string) {
	tr := a.TPeek()
	for _, p := range paths {
		if p == "" {
			continue
		}
		info, err := os.Stat(p)
		if err != nil {
			a.toast(tr.ToastOpenFailed + filepath.Base(p))
			continue
		}
		if info.IsDir() {
			a.OpenFolderPath(p)
		} else {
			a.OpenFilePath(p)
		}
	}
}

// OpenFilePath opens a file in a tab (or activates it if already open).
func (a *App) OpenFilePath(path string) {
	tr := a.TPeek()
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	for _, d := range a.Docs.Peek() {
		if d.Path.Peek() == abs {
			a.ActiveID.Set(d.ID)
			a.sessionActive = true
			a.PersistSession()
			return
		}
	}
	doc, err := OpenFileDocument(abs, a.Theme.Peek(), a.currentSettings())
	if err != nil {
		a.toast(tr.ToastOpenFailed + err.Error())
		return
	}
	docs := slices.Clone(a.Docs.Peek())
	if len(docs) == 1 && !docs[0].Buffer.Modified() && (docs[0].IsWelcome || (docs[0].Path.Peek() == "" && docs[0].Buffer.Len() == 0)) {
		docs = []*Document{doc}
	} else {
		docs = append(docs, doc)
	}
	a.Docs.Set(docs)
	a.ActiveID.Set(doc.ID)
	a.sessionActive = true
	a.Settings.AddRecentFile(abs)
	a.PersistSettings()
	a.PersistSession()
	doc.LoadGitBaseAsync(a.Window)
	a.toast(fmt.Sprintf(tr.ToastOpenedFmt, doc.Title.Peek(), core.LookupEncoding(doc.Encoding.Peek()).Name))
}

// OpenFolderPath loads a folder tree into the left sidebar.
func (a *App) OpenFolderPath(dir string) {
	tr := a.TPeek()
	node, err := core.ScanFolder(dir, 4)
	if err != nil {
		a.toast(tr.ToastFolderFailed + err.Error())
		return
	}
	a.FolderRoot.Set(node)
	a.ShowSidebar.Set(true)
	a.SidebarTab.Set(0)
	a.sessionActive = true
	a.PersistSession()
	a.toast(fmt.Sprintf(tr.ToastFolderLoadedFmt, node.Name))
}

// OpenFileDialog shows the native OS open-file dialog on a background goroutine.
func (a *App) OpenFileDialog() {
	title := a.TPeek().OpenFileBtn
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   a.Window,
			Title:    title,
			Multiple: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if a.Window != nil {
			a.Window.Update(func() { a.OpenPaths(paths) })
		}
	}()
}

// OpenFolderDialog shows the native OS open-folder dialog.
func (a *App) OpenFolderDialog() {
	title := a.TPeek().MenuOpenFolder
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.Window,
			Title:     title,
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if a.Window != nil {
			a.Window.Update(func() { a.OpenFolderPath(paths[0]) })
		}
	}()
}

// SaveActive saves the current document, prompting Save As if untitled.
func (a *App) SaveActive() {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	if doc.Path.Peek() == "" {
		a.SaveActiveAs()
		return
	}
	a.saveDocTo(doc, doc.Path.Peek())
}

// SaveActiveAs opens the native Save As dialog for the active document.
func (a *App) SaveActiveAs() {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	a.saveDocAsThen(doc, nil)
}

func (a *App) saveDocAsThen(doc *Document, onSaved func()) {
	if doc == nil {
		return
	}
	defaultPath := doc.Path.Peek()
	if defaultPath == "" {
		defaultPath = doc.Title.Peek()
		if !strings.Contains(defaultPath, ".") {
			defaultPath += ".txt"
		}
	}
	title := a.TPeek().MenuSaveAs
	go func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent:            a.Window,
			Title:             title,
			DefaultPath:       defaultPath,
			CreateDirectories: true,
		})
		if err != nil || path == "" {
			return
		}
		if a.Window != nil {
			a.Window.Update(func() {
				if a.saveDocTo(doc, path) && onSaved != nil {
					onSaved()
				}
			})
		}
	}()
}

// CancelAutoSave stops any pending debounced auto-save timer for docID.
func (a *App) CancelAutoSave(docID string) {
	a.autoSaveMu.Lock()
	if t, ok := a.autoSaveTimers[docID]; ok {
		t.Stop()
		delete(a.autoSaveTimers, docID)
	}
	a.autoSaveMu.Unlock()
}

// ScheduleAutoSave debounces a silent save for an existing disk-backed document.
// Untitled tabs (Path == "") are never auto-saved silently so no unexpected Save As pops up.
func (a *App) ScheduleAutoSave(doc *Document) {
	if doc == nil || !a.AutoSave.Peek() || doc.Path.Peek() == "" || !doc.Buffer.Modified() || doc.Primary.Composing() {
		return
	}
	delay := a.AutoSaveDelay
	if delay <= 0 {
		delay = 800 * time.Millisecond
	}
	docID := doc.ID
	a.autoSaveMu.Lock()
	if old, ok := a.autoSaveTimers[docID]; ok {
		old.Stop()
	}
	a.autoSaveTimers[docID] = time.AfterFunc(delay, func() {
		run := func() {
			if d := a.FindDoc(docID); d != nil {
				a.AutoSaveDoc(d)
			}
		}
		if a.Window != nil {
			a.Window.Update(run)
		} else if a.postUI != nil {
			a.postUI(run)
		} else {
			run()
		}
	})
	a.autoSaveMu.Unlock()
}

// AutoSaveDoc quietly persists doc to its existing file path when AutoSave is on,
// skipping untitled documents, active IME compositions, or lossy non-UTF8 encodings.
func (a *App) AutoSaveDoc(doc *Document) bool {
	if doc == nil || !a.AutoSave.Peek() {
		return false
	}
	if a.FindDoc(doc.ID) != doc {
		return false
	}
	path := doc.Path.Peek()
	if path == "" || !doc.Buffer.Modified() || doc.Primary.Composing() {
		return false
	}
	if enc := doc.Encoding.Peek(); !core.IsUnicodeEncoding(enc) {
		if len(core.FindIncompatibleChars(doc.Buffer.String(), enc, 1)) > 0 {
			return false
		}
	}
	a.CancelAutoSave(doc.ID)
	if doc.Save(path, false) == nil {
		a.sessionActive = true
		a.PersistSession()
		return true
	}
	return false
}

// AutoSaveAllDirty flushes auto-save across every modified disk-backed tab.
func (a *App) AutoSaveAllDirty() {
	if !a.AutoSave.Peek() {
		return
	}
	for _, d := range a.Docs.Peek() {
		a.AutoSaveDoc(d)
	}
}

// OnAutoSaveChanged persists AutoSave preference, refreshes menu state, and flushes dirty files if turned on.
func (a *App) OnAutoSaveChanged() {
	a.PersistSettings()
	if a.AutoSave.Peek() {
		a.AutoSaveAllDirty()
	}
	if a.Window != nil {
		mygo.App.SetMenu(a.BuildMenu())
	}
}

func (a *App) saveDocTo(doc *Document, path string) bool {
	a.CancelAutoSave(doc.ID)
	tr := a.TPeek()
	if enc := doc.Encoding.Peek(); !core.IsUnicodeEncoding(enc) {
		issues := core.FindIncompatibleChars(doc.Buffer.String(), enc, 10)
		if len(issues) > 0 {
			a.ShowInspector.Set(true)
			a.toast(fmt.Sprintf(tr.ToastIncompatSaveFmt, len(issues), core.LookupEncoding(enc).Name))
			return false
		}
	}
	if err := doc.Save(path, false); err != nil {
		a.toast(tr.ToastSaveFailed + err.Error())
		return false
	}
	a.Settings.AddRecentFile(doc.Path.Peek())
	a.PersistSettings()
	a.sessionActive = true
	a.PersistSession()
	a.toast(fmt.Sprintf(tr.ToastSavedFmt, doc.Title.Peek()))
	return true
}

// FindDoc returns the open document matching id, or nil.
func (a *App) FindDoc(id string) *Document {
	for _, d := range a.Docs.Peek() {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// PendingCloseDoc returns reactively the document awaiting unsaved-close confirmation, if any.
func (a *App) PendingCloseDoc() *Document {
	id := a.PendingCloseDocID.Get()
	if id == "" {
		return nil
	}
	for _, d := range a.Docs.Get() {
		if d.ID == id {
			return d
		}
	}
	return nil
}

// CloseDoc requests closing the tab with id. If the document has unsaved edits,
// it activates the tab and opens an unsaved-changes confirmation dialog instead
// of closing immediately.
func (a *App) CloseDoc(id string) {
	doc := a.FindDoc(id)
	if doc == nil {
		return
	}
	// If Auto-Save is enabled for a disk-backed file, flush it seamlessly before closing.
	if a.AutoSave.Peek() && doc.Path.Peek() != "" && doc.Buffer.Modified() {
		a.AutoSaveDoc(doc)
	}
	if doc.Buffer.Modified() {
		a.ActiveID.Set(doc.ID)
		a.PendingCloseDocID.Set(doc.ID)
		a.CloseConfirmOpen.Set(true)
		return
	}
	a.ForceCloseDoc(id)
}

// CancelPendingClose dismisses the unsaved-tab prompt and keeps the tab open.
func (a *App) CancelPendingClose() {
	a.CloseConfirmOpen.Set(false)
	a.PendingCloseDocID.Set("")
}

// DiscardPendingClose discards unsaved edits on the pending tab and closes it.
func (a *App) DiscardPendingClose() {
	id := a.PendingCloseDocID.Peek()
	a.CloseConfirmOpen.Set(false)
	a.PendingCloseDocID.Set("")
	if id != "" {
		a.ForceCloseDoc(id)
	}
}

// SaveAndClosePending saves the pending tab (prompting Save As if untitled) and
// closes it once saved cleanly.
func (a *App) SaveAndClosePending() {
	id := a.PendingCloseDocID.Peek()
	doc := a.FindDoc(id)
	a.CloseConfirmOpen.Set(false)
	a.PendingCloseDocID.Set("")
	if doc == nil {
		return
	}
	if doc.Path.Peek() != "" {
		if a.saveDocTo(doc, doc.Path.Peek()) {
			a.ForceCloseDoc(doc.ID)
		}
		return
	}
	a.saveDocAsThen(doc, func() { a.ForceCloseDoc(doc.ID) })
}

// ForceCloseDoc closes the tab with id immediately without prompting. Always keeps at least one tab open.
func (a *App) ForceCloseDoc(id string) {
	a.CancelAutoSave(id)
	if a.PendingCloseDocID.Peek() == id {
		a.CloseConfirmOpen.Set(false)
		a.PendingCloseDocID.Set("")
	}
	docs := slices.Clone(a.Docs.Peek())
	idx := slices.IndexFunc(docs, func(d *Document) bool { return d.ID == id })
	if idx < 0 {
		return
	}
	closed := docs[idx]
	largeClosed := closed != nil && closed.Buffer != nil && closed.Buffer.Len() >= 256*1024
	if closed != nil {
		closed.Release()
	}
	docs = append(docs[:idx], docs[idx+1:]...)
	if len(docs) == 0 {
		a.untitledN++
		fresh := NewUntitledDocument(a.untitledN, a.TPeek().Untitled, a.Theme.Peek(), a.currentSettings())
		docs = []*Document{fresh}
		a.Docs.Set(docs)
		a.ActiveID.Set(fresh.ID)
		a.sessionActive = true
		a.PersistSession()
		if largeClosed {
			go releaseLargeDocMemory()
		}
		return
	}
	a.Docs.Set(docs)
	if a.ActiveID.Peek() == id {
		nextIdx := min(idx, len(docs)-1)
		a.ActiveID.Set(docs[nextIdx].ID)
	}
	a.sessionActive = true
	a.PersistSession()
	if largeClosed {
		go releaseLargeDocMemory()
	}
}

func releaseLargeDocMemory() {
	runtime.GC()
	debug.FreeOSMemory()
}

// CloseActive closes the currently active tab.
func (a *App) CloseActive() {
	if d := a.CurrentPeek(); d != nil {
		a.CloseDoc(d.ID)
	}
}

// SwitchTabDelta moves to the next (+1) or previous (-1) open tab.
func (a *App) SwitchTabDelta(delta int) {
	docs := a.Docs.Peek()
	if len(docs) <= 1 {
		return
	}
	cur := a.ActiveID.Peek()
	idx := slices.IndexFunc(docs, func(d *Document) bool { return d.ID == cur })
	if idx < 0 {
		idx = 0
	}
	next := (idx + delta + len(docs)) % len(docs)
	a.ActivateDoc(docs[next].ID)
}

// HasUnsavedDocs reports whether any open document has unsaved edits.
func (a *App) HasUnsavedDocs() bool {
	for _, d := range a.Docs.Peek() {
		if d.Buffer.Modified() {
			return true
		}
	}
	return false
}

// ZoomDelta adjusts editor font size smoothly between 10 and 28 DIPs.
func (a *App) ZoomDelta(delta float32) {
	next := max(float32(10), min(float32(28), a.FontSize.Peek()+delta))
	a.FontSize.Set(next)
	a.SyncAllEditors()
}

// ZoomReset resets editor font size to default 14 DIPs.
func (a *App) ZoomReset() {
	a.FontSize.Set(14)
	a.SyncAllEditors()
}

// ConvertActiveEncoding changes the target save encoding of the current document.
func (a *App) ConvertActiveEncoding(enc core.EncodingID) {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	tr := a.TPeek()
	doc.Encoding.Set(enc)
	var issues []core.IncompatibleChar
	if !core.IsUnicodeEncoding(enc) {
		issues = core.FindIncompatibleChars(doc.Buffer.String(), enc, 20)
	}
	if len(issues) > 0 {
		a.ShowInspector.Set(true)
		a.toast(fmt.Sprintf(tr.ToastEncIncompatFmt, core.LookupEncoding(enc).Name, len(issues)))
	} else {
		a.toast(fmt.Sprintf(tr.ToastEncConvertedFmt, core.LookupEncoding(enc).Name))
	}
}

// ReopenActiveEncoding re-interprets the current file's bytes from disk with enc.
func (a *App) ReopenActiveEncoding(enc core.EncodingID) {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	tr := a.TPeek()
	if err := doc.ReopenWithEncoding(enc); err != nil {
		a.toast(tr.ToastReopenFailed + err.Error())
		return
	}
	a.toast(fmt.Sprintf(tr.ToastReopenedFmt, core.LookupEncoding(enc).Name))
}

// ApplyTransform applies a text transformation to the active document (or selection if non-empty).
func (a *App) ApplyTransform(label string, fn func(string) (string, error)) {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	tr := a.TPeek()
	sel := doc.Primary.Selection()
	start, end := min(sel.Anchor, sel.Head), max(sel.Anchor, sel.Head)
	if start != end {
		in := doc.Buffer.Slice(start, end)
		out, err := fn(in)
		if err != nil {
			a.toast(fmt.Sprintf(tr.ToastFailedFmt, label, err.Error()))
			return
		}
		doc.Buffer.Edit(editor.Edit{Start: start, End: end, Text: out})
		doc.lastAutoSpaceVer = doc.Buffer.Version()
		doc.lastAutoSpaceLen = doc.Buffer.Len()
		doc.Primary.Select(start, start+len(out))
		doc.Primary.Refresh()
		if doc.Secondary != nil {
			doc.Secondary.Refresh()
		}
		a.toast(fmt.Sprintf(tr.ToastSelectionFmt, label))
		return
	}
	out, err := fn(doc.Buffer.String())
	if err != nil {
		a.toast(fmt.Sprintf(tr.ToastFailedFmt, label, err.Error()))
		return
	}
	doc.ReplaceAllText(out)
	a.toast(fmt.Sprintf(tr.ToastAppliedFmt, label))
}

// RunRegexSearch refreshes advanced regex matches for the active document.
func (a *App) RunRegexSearch() {
	doc := a.CurrentPeek()
	if doc == nil {
		a.RegexMatches.Set(nil)
		a.RegexError.Set("")
		return
	}
	q := a.RegexQuery.Peek()
	if q == "" {
		a.RegexMatches.Set(nil)
		a.RegexError.Set("")
		a.RegexIndex.Set(0)
		return
	}
	ms, err := core.FindAllMatches(doc.Buffer.String(), core.SearchOptions{
		Query:         q,
		Regex:         a.RegexUseRegex.Peek(),
		CaseSensitive: a.RegexCase.Peek(),
		WholeWord:     a.RegexWord.Peek(),
	})
	if err != nil {
		a.RegexError.Set(err.Error())
		a.RegexMatches.Set(nil)
		return
	}
	a.RegexError.Set("")
	a.RegexMatches.Set(ms)
	if len(ms) == 0 {
		a.RegexIndex.Set(0)
		return
	}
	idx := a.RegexIndex.Peek()
	if idx >= len(ms) || idx < 0 {
		idx = 0
	}
	a.RegexIndex.Set(idx)
}

// StepRegexMatch selects the next (+1) or previous (-1) regex match in the active editor.
func (a *App) StepRegexMatch(delta int) {
	a.RunRegexSearch()
	ms := a.RegexMatches.Peek()
	doc := a.CurrentPeek()
	if doc == nil || len(ms) == 0 {
		return
	}
	idx := (a.RegexIndex.Peek() + delta + len(ms)) % len(ms)
	a.RegexIndex.Set(idx)
	m := ms[idx]
	doc.Primary.Select(m.Start, m.End)
	doc.Primary.Refresh()
}

// ReplaceAllRegex performs full regexp2 Replace All on the active document.
func (a *App) ReplaceAllRegex() {
	doc := a.CurrentPeek()
	if doc == nil {
		return
	}
	tr := a.TPeek()
	opts := core.SearchOptions{
		Query:         a.RegexQuery.Peek(),
		Regex:         a.RegexUseRegex.Peek(),
		CaseSensitive: a.RegexCase.Peek(),
		WholeWord:     a.RegexWord.Peek(),
	}
	out, n, err := core.ReplaceAll(doc.Buffer.String(), opts, a.RegexReplace.Peek())
	if err != nil {
		a.RegexError.Set(err.Error())
		return
	}
	if n == 0 {
		a.toast(tr.ToastNoMatches)
		return
	}
	doc.ReplaceAllText(out)
	a.RunRegexSearch()
	a.toast(fmt.Sprintf(tr.ToastReplacedFmt, n))
}

// Commands builds the dynamic localized item list for the Command Palette.
func (a *App) Commands() []command.Item {
	tr := a.T()
	isZH := a.IsZH()
	items := []command.Item{
		{ID: "file.new", Title: tr.NewDocument, Detail: tr.CmdNewDetail, Keywords: "new file untitled 新建", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyN}},
		{ID: "file.open", Title: tr.MenuOpenFile, Detail: tr.CmdOpenDetail, Keywords: "open file 打开", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyO}},
		{ID: "file.openFolder", Title: tr.MenuOpenFolder, Detail: tr.CmdFolderDetail, Keywords: "open folder workspace directory 文件夹", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyO}},
		{ID: "file.save", Title: tr.MenuSave, Detail: tr.CmdSaveDetail, Keywords: "save write 保存", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyS}},
		{ID: "file.saveAs", Title: tr.MenuSaveAs, Detail: tr.CmdSaveAsDetail, Keywords: "save as 另存为", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyS}},
		{ID: "file.autoSave", Title: tr.MenuAutoSave, Detail: tr.AutoSaveDesc, Keywords: "auto save autosave 自动保存"},
		{ID: "file.close", Title: tr.MenuCloseTab, Keywords: "close tab 关闭", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyW}},
		{ID: "app.checkUpdates", Title: tr.MenuCheckUpdates, Keywords: "update upgrade release version 更新 检查"},

		{ID: "search.find", Title: tr.MenuQuickFind, Detail: tr.CmdFindDetail, Keywords: "find search 查找", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyF}},
		{ID: "search.regex", Title: tr.MenuRegexFind, Detail: tr.CmdRegexDetail, Keywords: "regex pcre icu replace find 正则 替换", Shortcut: command.Shortcut{Mods: ui.Cmd | ui.Shift, Key: ui.KeyF}},
		{ID: "search.goto", Title: tr.MenuGoToLine, Keywords: "goto line jump 跳转", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyG}},

		{ID: "view.sidebar", Title: tr.MenuToggleSidebar, Keywords: "sidebar files outline toggle 侧边栏", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyBackslash}},
		{ID: "view.inspector", Title: tr.MenuToggleInspect, Keywords: "inspector stats unicode encoding 检查器", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyI}},
		{ID: "view.split", Title: tr.MenuSplitEditor, Detail: tr.CmdSplitDetail, Keywords: "split pane view 分屏"},
		{ID: "view.diff", Title: tr.MenuDiffView, Detail: tr.CmdDiffDetail, Keywords: "diff git changes 对比"},
		{ID: "view.wrap", Title: tr.MenuSoftWrap, Keywords: "soft wrap word wrap 换行"},
		{ID: "view.invisibles", Title: tr.MenuInvisibles, Keywords: "whitespace invisible characters 不可见"},
		{ID: "view.linenumbers", Title: tr.MenuLineNumbers, Keywords: "line numbers gutter 行号"},
		{ID: "view.statusbar", Title: tr.MenuToggleStatus, Keywords: "status bar footer 状态栏"},
		{ID: "view.settings", Title: tr.MenuPreferences, Keywords: "settings preferences themes language 设置 偏好", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.KeyComma}},

		{ID: "appearance.system", Title: tr.MenuFollowSystem, Keywords: "appearance system auto dark light 跟随系统"},
		{ID: "appearance.light", Title: tr.MenuAlwaysLight, Keywords: "appearance light 浅色"},
		{ID: "appearance.dark", Title: tr.MenuAlwaysDark, Keywords: "appearance dark 深色"},

		{ID: "lang.system", Title: tr.LanguageLabel + ": " + tr.LangSystemOpt, Keywords: "language locale system 语言 跟随系统"},
		{ID: "lang.en", Title: tr.LanguageLabel + ": English", Keywords: "language locale english 英文"},
		{ID: "lang.zh-Hans", Title: tr.LanguageLabel + ": 简体中文", Keywords: "language locale chinese 中文"},

		{ID: "text.spaceCJK", Title: tr.MenuSpaceCJK, Detail: tr.CmdSpaceCJKDetail, Keywords: "pangu space cjk chinese english 空格 中英文"},
		{ID: "text.autoSpaceCJK", Title: tr.MenuAutoSpaceCJK, Keywords: "auto space cjk pangu 自动空格"},
		{ID: "text.sort", Title: tr.MenuSortLines, Keywords: "sort lines 排序"},
		{ID: "text.unique", Title: tr.MenuUniqueLines, Keywords: "unique deduplicate lines 去重"},
		{ID: "text.reverse", Title: tr.MenuReverseLines, Keywords: "reverse lines 反转"},
		{ID: "text.trim", Title: tr.MenuTrimTrailing, Keywords: "trim trailing whitespace 空白"},
		{ID: "text.jsonPretty", Title: tr.MenuPrettyJSON, Keywords: "format pretty json 格式化"},
		{ID: "text.jsonMinify", Title: tr.MenuMinifyJSON, Keywords: "minify compact json 压缩"},
		{ID: "text.nfc", Title: tr.MenuNormalizeNFC, Keywords: "unicode normalize nfc"},
		{ID: "text.nfd", Title: tr.MenuNormalizeNFD, Keywords: "unicode normalize nfd"},
		{ID: "eol.lf", Title: "LF (\\n)", Keywords: "line ending unix lf 换行"},
		{ID: "eol.crlf", Title: "CRLF (\\r\\n)", Keywords: "line ending windows crlf 换行"},
	}

	curFamily := a.ThemeID.Get()
	for _, f := range theme.Families() {
		detail := f.DisplaySubtitle(isZH)
		if f.ID == curFamily {
			detail += tr.CmdThemeCurrent
		}
		items = append(items, command.Item{
			ID:       "theme." + f.ID,
			Title:    tr.CmdThemePrefix + f.DisplayName(isZH),
			Detail:   detail,
			Keywords: "theme color 主题 " + f.ID + " " + f.Name + " " + f.NameEN,
		})
	}
	return items
}

// RunCommand executes a command ID from the Command Palette or menu bar.
func (a *App) RunCommand(id string) {
	if familyID, ok := strings.CutPrefix(id, "theme."); ok {
		a.SelectTheme(familyID)
		return
	}
	if mode, ok := strings.CutPrefix(id, "appearance."); ok {
		a.SetAppearanceMode(mode)
		return
	}
	if langMode, ok := strings.CutPrefix(id, "lang."); ok {
		a.SetLanguageMode(langMode)
		return
	}

	tr := a.TPeek()
	doc := a.CurrentPeek()
	switch id {
	case "file.new":
		a.NewDocument()
	case "file.open":
		a.OpenFileDialog()
	case "file.openFolder":
		a.OpenFolderDialog()
	case "file.save":
		a.SaveActive()
	case "file.saveAs":
		a.SaveActiveAs()
	case "file.autoSave":
		a.AutoSave.Set(!a.AutoSave.Peek())
		a.OnAutoSaveChanged()
	case "file.close":
		a.CloseActive()
	case "app.checkUpdates":
		a.CheckForUpdates(true)
	case "search.find":
		if doc != nil {
			doc.Primary.Run(editor.Find)
		}
	case "search.regex":
		a.RegexFindOpen.Set(!a.RegexFindOpen.Peek())
		if a.RegexFindOpen.Peek() {
			a.RunRegexSearch()
		}
	case "search.goto":
		if doc != nil {
			doc.Primary.Run(editor.GoToLine)
		}
	case "view.sidebar":
		a.ShowSidebar.Set(!a.ShowSidebar.Peek())
		a.PersistSettings()
	case "view.inspector":
		a.ShowInspector.Set(!a.ShowInspector.Peek())
		a.PersistSettings()
	case "view.split":
		if a.ViewMode.Peek() == 1 {
			a.ViewMode.Set(0)
		} else {
			a.ViewMode.Set(1)
		}
	case "view.diff":
		if a.ViewMode.Peek() == 2 {
			a.ViewMode.Set(0)
		} else {
			a.ViewMode.Set(2)
		}
	case "view.wrap":
		a.SoftWrap.Set(!a.SoftWrap.Peek())
		a.SyncAllEditors()
	case "view.invisibles":
		a.ShowInvisibles.Set(!a.ShowInvisibles.Peek())
		a.SyncAllEditors()
	case "view.linenumbers":
		a.ShowLineNumbers.Set(!a.ShowLineNumbers.Peek())
		a.SyncAllEditors()
	case "view.statusbar":
		a.ShowStatusBar.Set(!a.ShowStatusBar.Peek())
		a.PersistSettings()
	case "view.settings":
		a.OpenSettings()
	case "text.spaceCJK":
		a.ApplyTransform(tr.MenuSpaceCJK, func(s string) (string, error) { return core.SpaceCJK(s), nil })
	case "text.autoSpaceCJK":
		a.AutoSpaceCJK.Set(!a.AutoSpaceCJK.Peek())
		a.PersistSettings()
	case "text.sort":
		a.ApplyTransform(tr.MenuSortLines, func(s string) (string, error) { return core.SortLines(s, false), nil })
	case "text.unique":
		a.ApplyTransform(tr.MenuUniqueLines, func(s string) (string, error) { return core.UniqueLines(s), nil })
	case "text.reverse":
		a.ApplyTransform(tr.MenuReverseLines, func(s string) (string, error) { return core.ReverseLines(s), nil })
	case "text.trim":
		a.ApplyTransform(tr.MenuTrimTrailing, func(s string) (string, error) { return core.TrimTrailingWhitespace(s), nil })
	case "text.jsonPretty":
		a.ApplyTransform(tr.MenuPrettyJSON, core.PrettyJSON)
	case "text.jsonMinify":
		a.ApplyTransform(tr.MenuMinifyJSON, core.MinifyJSON)
	case "text.nfc":
		a.ApplyTransform(tr.MenuNormalizeNFC, func(s string) (string, error) { return core.NormalizeNFC(s), nil })
	case "text.nfd":
		a.ApplyTransform(tr.MenuNormalizeNFD, func(s string) (string, error) { return core.NormalizeNFD(s), nil })
	case "eol.lf":
		if doc != nil {
			doc.SetLineEnding("\n")
			a.toast(fmt.Sprintf(tr.ToastEOLSet, "LF"))
		}
	case "eol.crlf":
		if doc != nil {
			doc.SetLineEnding("\r\n")
			a.toast(fmt.Sprintf(tr.ToastEOLSet, "CRLF"))
		}
	}
}
