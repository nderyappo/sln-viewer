package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Everything the application remembers lives in one folder inside
// ~/Library/Application Support: settings, the recent list and the index of
// solutions found under the configured folders.

const dataFolderName = "SlnViewer"
const legacyDataFolderName = "sln-tree"

type Recent struct {
	Path     string    `json:"path"`
	OpenedAt time.Time `json:"opened_at"`
}

type Prefs struct {
	FontSize      float32  `json:"font_size"`
	TreeIndent    float32  `json:"tree_indent"`
	EditorPath    string   `json:"editor_path"`
	SearchFolders string   `json:"search_folders"`
	Recent        []Recent `json:"recent"`
}

func defaultSettings() Prefs {
	return Prefs{
		FontSize:      14,
		TreeIndent:    24,
		EditorPath:    "/Applications/Focus.app",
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
	if len(settings.Recent) > 15 {
		settings.Recent = settings.Recent[:15]
	}
	return settings
}

func saveSettings(dir string, settings Prefs) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "settings.json"))
}

func (m *model) saveSettings() {
	_ = saveSettings(m.dataDir, m.settings)
}

func (m *model) addRecent(path string) {
	if path == "" {
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	next := make([]Recent, 0, len(m.settings.Recent)+1)
	next = append(next, Recent{Path: path, OpenedAt: time.Now()})
	for _, entry := range m.settings.Recent {
		if filepath.Clean(entry.Path) != filepath.Clean(path) {
			next = append(next, entry)
		}
	}
	if len(next) > 15 {
		next = next[:15]
	}
	m.settings.Recent = next
	m.saveSettings()
}

func (m *model) removeRecent(path string) {
	next := m.settings.Recent[:0]
	for _, entry := range m.settings.Recent {
		if filepath.Clean(entry.Path) != filepath.Clean(path) {
			next = append(next, entry)
		}
	}
	m.settings.Recent = next
	m.saveSettings()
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
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	doc := IndexDoc{GeneratedAt: time.Now(), Folders: folders, Files: files}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "index.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "index.json"))
}
