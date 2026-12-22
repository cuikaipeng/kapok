package core

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// MaxSessionDraftBytes caps inline unsaved draft text stored per tab in session.json
// so multi-hundred-MB files never stall session persistence or OS shutdown.
const MaxSessionDraftBytes = 8 << 20 // 8 MiB

// SessionTab describes one open document tab persisted across restarts and OS reboots.
type SessionTab struct {
	Path         string     `json:"path,omitempty"`
	Title        string     `json:"title,omitempty"`
	LangName     string     `json:"langName,omitempty"`
	Encoding     EncodingID `json:"encoding,omitempty"`
	Caret        int        `json:"caret,omitempty"`
	ScrollY      float64    `json:"scrollY,omitempty"`
	Dirty        bool       `json:"dirty,omitempty"`
	DraftContent string     `json:"draftContent,omitempty"`
	IsUntitled   bool       `json:"isUntitled,omitempty"`
}

// Session persists open tabs, the active tab index, and the open workspace folder
// across restarts, macOS reboots, and relaunches.
type Session struct {
	Version     int          `json:"version"`
	Tabs        []SessionTab `json:"tabs"`
	ActiveIndex int          `json:"activeIndex"`
	FolderPath  string       `json:"folderPath,omitempty"`
}

// SessionPathForSettings returns the session.json path stored alongside settingsPath.
func SessionPathForSettings(settingsPath string) string {
	if settingsPath == "" {
		settingsPath = SettingsPath()
	}
	return filepath.Join(filepath.Dir(settingsPath), "session.json")
}

// LoadSession reads a persisted session from path.
// It returns (session, true) when a valid session file exists, or (Session{}, false)
// when no session file exists yet or cannot be parsed.
func LoadSession(path string) (Session, bool) {
	if path == "" {
		return Session{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Session{}, false
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return Session{}, false
	}
	if s.ActiveIndex < 0 {
		s.ActiveIndex = 0
	}
	return s, true
}

// SaveSession atomically persists sess to path (temp file + fsync + rename in the same directory)
// so a sudden power loss or OS reboot mid-write can never leave a corrupted session file.
func SaveSession(path string, s Session) error {
	if path == "" {
		return nil
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if s.Version == 0 {
		s.Version = 1
	}
	if s.Tabs == nil {
		s.Tabs = []SessionTab{}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".session-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	ok = true
	return nil
}
