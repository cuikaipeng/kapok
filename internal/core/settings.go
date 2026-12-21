package core

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Appearance mode constants.
const (
	AppearanceSystem = "system"
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
)

// ToolbarButtonConfig stores visibility for one customizable right-side titlebar button.
// The slice order in Settings.ToolbarButtons defines the left-to-right order.
// The Settings button is always pinned at the far right and cannot be hidden.
type ToolbarButtonConfig struct {
	ID      string `json:"id"`
	Visible bool   `json:"visible"`
}

// DefaultToolbarButtons returns the default order and visibility of customizable
// right-side titlebar buttons (excluding the always-pinned Settings button).
func DefaultToolbarButtons() []ToolbarButtonConfig {
	return []ToolbarButtonConfig{
		{ID: "search", Visible: true},
		{ID: "split", Visible: true},
		{ID: "diff", Visible: true},
		{ID: "inspector", Visible: true},
		{ID: "command", Visible: true},
	}
}

// NormalizeToolbarButtons validates, deduplicates, and fills missing customizable
// toolbar button entries while preserving user-specified order and visibility.
func NormalizeToolbarButtons(in []ToolbarButtonConfig) []ToolbarButtonConfig {
	defaults := DefaultToolbarButtons()
	known := make(map[string]bool, len(defaults))
	for _, d := range defaults {
		known[d.ID] = true
	}
	seen := make(map[string]bool, len(defaults))
	out := make([]ToolbarButtonConfig, 0, len(defaults))
	for _, item := range in {
		if !known[item.ID] || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		out = append(out, item)
	}
	for _, d := range defaults {
		if !seen[d.ID] {
			out = append(out, d)
		}
	}
	return out
}

// Settings stores persisted user preferences across sessions.
type Settings struct {
	// Unified theme family + appearance mode ("system", "light", "dark").
	AppearanceMode string `json:"appearanceMode"`
	ThemeID        string `json:"themeId"`

	// Display language: "system" (default), "en", "zh-Hans".
	Language string `json:"language"`

	// Customizable right-side titlebar buttons (order & visibility).
	ToolbarButtons []ToolbarButtonConfig `json:"toolbarButtons,omitempty"`

	// Typography & editing.
	FontFamily       string  `json:"fontFamily"`
	FontSize         float32 `json:"fontSize"`
	LineHeight       float32 `json:"lineHeight"`
	TabSize          int     `json:"tabSize"`
	SoftWrap         bool    `json:"softWrap"`
	ShowLineNumbers  bool    `json:"showLineNumbers"`
	ShowInvisibles   bool    `json:"showInvisibles"`
	ShowIndentGuides bool    `json:"showIndentGuides"`
	BracketColors    bool    `json:"bracketColors"`
	AutoSpaceCJK     bool    `json:"autoSpaceCjk"`
	AutoSave         bool    `json:"autoSave"`

	// Layout panels.
	ShowSidebar    bool    `json:"showSidebar"`
	ShowInspector  bool    `json:"showInspector"`
	ShowStatusBar  bool    `json:"showStatusBar"`
	SidebarWidth   float32 `json:"sidebarWidth"`
	InspectorWidth float32 `json:"inspectorWidth"`

	// Software updates.
	AutoCheckUpdates    bool `json:"autoCheckUpdates"`
	AutoDownloadUpdates bool `json:"autoDownloadUpdates"`

	RecentFiles []string `json:"recentFiles,omitempty"`
}

// DefaultSettings returns clean, airy out-of-the-box defaults.
func DefaultSettings() Settings {
	return Settings{
		AppearanceMode:      AppearanceSystem,
		ThemeID:             "kapok-paper",
		Language:            "system",
		ToolbarButtons:      DefaultToolbarButtons(),
		FontFamily:          "",
		FontSize:            14,
		LineHeight:          1.6,
		TabSize:             4,
		SoftWrap:            true,
		ShowLineNumbers:     true,
		ShowInvisibles:      false,
		ShowIndentGuides:    true,
		BracketColors:       false,
		AutoSpaceCJK:        false,
		AutoSave:            true,
		ShowSidebar:         true,
		ShowInspector:       false,
		ShowStatusBar:       true,
		SidebarWidth:        228,
		InspectorWidth:      272,
		AutoCheckUpdates:    true,
		AutoDownloadUpdates: false,
	}
}

// SettingsPath returns the platform-standard config file path for Kapok.
func SettingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "Kapok", "settings.json")
}

// LoadSettings reads persisted settings from path, filling missing fields with defaults.
func LoadSettings(path string) Settings {
	def := DefaultSettings()
	data, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	// Start from defaults so newly introduced boolean defaults (like AutoCheckUpdates=true)
	// preserve sensible defaults when loading older config files.
	s := def
	if err := json.Unmarshal(data, &s); err != nil {
		return def
	}
	switch s.AppearanceMode {
	case AppearanceSystem, AppearanceLight, AppearanceDark:
	default:
		s.AppearanceMode = def.AppearanceMode
	}
	if s.ThemeID == "" {
		s.ThemeID = def.ThemeID
	}
	switch s.Language {
	case "system", "en", "zh-Hans":
	default:
		s.Language = def.Language
	}
	if s.FontSize < 9 || s.FontSize > 32 {
		s.FontSize = def.FontSize
	}
	if s.LineHeight < 1.1 || s.LineHeight > 2.4 {
		s.LineHeight = def.LineHeight
	}
	if s.TabSize <= 0 || s.TabSize > 16 {
		s.TabSize = def.TabSize
	}
	if s.SidebarWidth < 140 || s.SidebarWidth > 480 {
		s.SidebarWidth = def.SidebarWidth
	}
	if s.InspectorWidth < 180 || s.InspectorWidth > 480 {
		s.InspectorWidth = def.InspectorWidth
	}
	s.ToolbarButtons = NormalizeToolbarButtons(s.ToolbarButtons)
	return s
}

// SaveSettings writes settings to path.
func SaveSettings(path string, s Settings) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// AddRecentFile prepends path to recent files, deduplicating and capping at 12 entries.
func (s *Settings) AddRecentFile(path string) {
	if path == "" {
		return
	}
	out := make([]string, 0, min(len(s.RecentFiles)+1, 12))
	out = append(out, path)
	for _, existing := range s.RecentFiles {
		if existing == path {
			continue
		}
		out = append(out, existing)
		if len(out) >= 12 {
			break
		}
	}
	s.RecentFiles = out
}
