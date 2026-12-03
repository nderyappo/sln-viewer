package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Everything the application remembers lives in one folder inside
// ~/Library/Application Support: preferences, the current session (open tabs and
// history) and the index of solutions found under the configured folders.

const dataFolderName = "SlnViewer"
const legacyDataFolderName = "sln-tree"

const (
	maxRecent = 15
	maxTabs   = 20
)

type Recent struct {
	Path     string    `json:"path"`
	OpenedAt time.Time `json:"opened_at"`
}

// Prefs is what the user chose; it outlives any session.
type Prefs struct {
	FontSize      float32 `json:"font_size"`
	TreeIndent    float32 `json:"tree_indent"`
	EditorPath    string  `json:"editor_path"`
	SearchFolders string  `json:"search_folders"`
}

// Session is what is open right now: the solution tabs and the recent history.
type Session struct {
	OpenTabs  []string `json:"open_tabs"`
	ActiveTab int      `json:"active_tab"` // 0 is Home, 1.. are open_tabs entries
	Recent    []Recent `json:"recent"`
}

func defaultSettings() Prefs {
	return Prefs{
		FontSize:      14,
		TreeIndent:    24,
		EditorPath:    defaultEditorPath(),
		SearchFolders: "~/work/repos",
	}
}

func dataDirFor(dir string) string {
	if dir != "" {
		return dir
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		return filepath.Join(os.TempDir(), dataFolderName)
	}
	dir = filepath.Join(base, dataFolderName)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		legacy := filepath.Join(base, legacyDataFolderName)
		if _, legacyErr := os.Stat(legacy); legacyErr == nil {
			_ = os.Rename(legacy, dir)
		}
	}
	return dir
}

func loadSettings(dir string) Prefs {
	settings := defaultSettings()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return settings
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return defaultSettings()
	}
	if settings.FontSize < 11 || settings.FontSize > 20 {
		settings.FontSize = 14
	}
	if settings.TreeIndent < 12 || settings.TreeIndent > 48 {
		settings.TreeIndent = 24
	}
	return settings
}

func saveSettings(dir string, settings Prefs) error {
	return writeJSON(filepath.Join(dir, "settings.json"), settings)
}

func (m *model) saveSettings() {
	_ = saveSettings(m.dataDir, m.settings)
}

func loadSession(dir string) Session {
	var session Session
	data, err := os.ReadFile(filepath.Join(dir, "session.json"))
	if err == nil && json.Unmarshal(data, &session) == nil {
		return cleanSession(session)
	}

	// Migrate the recent list older versions kept inside settings.json.
	var legacy struct {
		Recent []Recent `json:"recent"`
	}
	if data, err := os.ReadFile(filepath.Join(dir, "settings.json")); err == nil {
		_ = json.Unmarshal(data, &legacy)
	}
	session.Recent = legacy.Recent
	return cleanSession(session)
}

func cleanSession(session Session) Session {
	if len(session.Recent) > maxRecent {
		session.Recent = session.Recent[:maxRecent]
	}
	if len(session.OpenTabs) > maxTabs {
		session.OpenTabs = session.OpenTabs[:maxTabs]
	}
	return session
}

func saveSession(dir string, session Session) error {
	return writeJSON(filepath.Join(dir, "session.json"), cleanSession(session))
}

func (m *model) saveSession() {
	m.session.OpenTabs = m.session.OpenTabs[:0]
	for _, tab := range m.tabs[1:] {
		m.session.OpenTabs = append(m.session.OpenTabs, tab.path)
	}
	if m.active > len(m.tabs)-1 {
		m.active = len(m.tabs) - 1
	}
	m.session.ActiveTab = m.active
	_ = saveSession(m.dataDir, m.session)
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (m *model) addRecent(path string) {
	if path == "" {
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	next := make([]Recent, 0, len(m.session.Recent)+1)
	next = append(next, Recent{Path: path, OpenedAt: time.Now()})
	for _, entry := range m.session.Recent {
		if !samePath(entry.Path, path) {
			next = append(next, entry)
		}
	}
	if len(next) > maxRecent {
		next = next[:maxRecent]
	}
	m.session.Recent = next
	m.saveSession()
}

func (m *model) removeRecent(path string) {
	next := m.session.Recent[:0]
	for _, entry := range m.session.Recent {
		if !samePath(entry.Path, path) {
			next = append(next, entry)
		}
	}
	m.session.Recent = next
	m.saveSession()
}

// samePath compares two recorded paths after making them absolute, so a path
// written as /tmp/x and later as D:\tmp\x (or a relative one) is the same
// recent solution.
func samePath(a, b string) bool {
	if abs, err := filepath.Abs(a); err == nil {
		a = abs
	}
	if abs, err := filepath.Abs(b); err == nil {
		b = abs
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

// splitFolders reads the settings text: one folder per line, and ';' or ','
// work as separators too. '~' stands for the home folder and '#' comments out
// the rest of a line.
func splitFolders(text string) []string {
	var out []string
	seen := make(map[string]struct{})
	home, _ := os.UserHomeDir()

	for _, line := range strings.FieldsFunc(text, func(r rune) bool {
		return r == '\n' || r == ';' || r == ','
	}) {
		line = strings.TrimSpace(line)
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		if line == "~" || strings.HasPrefix(line, "~/") {
			line = filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(line, "~"), "/"))
		}
		abs, err := filepath.Abs(line)
		if err != nil {
			continue
		}
		abs = filepath.Clean(abs)
		if _, ok := seen[abs]; ok {
			continue
		}
		seen[abs] = struct{}{}
		out = append(out, abs)
	}
	return out
}

// ----- solution index -----------------------------------------------------

type IndexEntry struct {
	Path string `json:"path"`
}

type IndexDoc struct {
	GeneratedAt time.Time    `json:"generated_at"`
	Folders     []string     `json:"folders"`
	Files       []IndexEntry `json:"files"`
}

func loadIndex(dir string) []IndexEntry {
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return nil
	}
	var doc IndexDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil
	}
	out := doc.Files[:0]
	for _, entry := range doc.Files {
		if isSolutionPath(entry.Path) {
			out = append(out, entry)
		}
	}
	return out
}

func saveIndex(dir string, folders []string, files []IndexEntry) error {
	doc := IndexDoc{GeneratedAt: time.Now(), Folders: folders, Files: files}
	return writeJSON(filepath.Join(dir, "index.json"), doc)
}
