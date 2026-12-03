package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSettingsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	settings := defaultSettings()
	if settings.SearchFolders != "~/work/repos" {
		t.Fatalf("default search folders = %q", settings.SearchFolders)
	}
	if settings.EditorPath != defaultEditorPath() {
		t.Fatalf("default editor = %q, want %q", settings.EditorPath, defaultEditorPath())
	}
	settings.FontSize = 17
	settings.TreeIndent = 32
	settings.EditorPath = "/Applications/Other.app"

	if err := saveSettings(dir, settings); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(dir)
	if got.FontSize != 17 || got.TreeIndent != 32 || got.EditorPath != settings.EditorPath || got.SearchFolders != settings.SearchFolders {
		t.Fatalf("loaded %+v", got)
	}
}

func TestSessionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	session := Session{
		OpenTabs:  []string{"/tmp/a.sln", "/tmp/b.slnx"},
		ActiveTab: 2,
		Recent:    []Recent{{Path: "/tmp/a.sln", OpenedAt: time.Now().Round(time.Second)}},
	}
	if err := saveSession(dir, session); err != nil {
		t.Fatal(err)
	}
	got := loadSession(dir)
	if len(got.OpenTabs) != 2 || got.OpenTabs[1] != "/tmp/b.slnx" || got.ActiveTab != 2 {
		t.Fatalf("session not restored: %+v", got)
	}
	if len(got.Recent) != 1 || got.Recent[0].Path != "/tmp/a.sln" {
		t.Fatalf("recent not restored: %+v", got.Recent)
	}
}

func TestSessionMigratesRecentFromSettings(t *testing.T) {
	dir := t.TempDir()
	legacy := `{"recent":[{"path":"/tmp/legacy.sln","opened_at":"2026-01-01T00:00:00Z"}]}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	got := loadSession(dir)
	if len(got.Recent) != 1 || got.Recent[0].Path != "/tmp/legacy.sln" {
		t.Fatalf("recent was not migrated: %+v", got.Recent)
	}
}

func TestSplitFolders(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory")
	}
	got := splitFolders("~/work/repos\n# comment\n/tmp/a;/tmp/b\n/tmp/a\n")
	if len(got) != 3 {
		t.Fatalf("folders = %v", got)
	}
	want := filepath.Join(home, "work", "repos")
	if got[0] != want {
		t.Fatalf("~ not expanded: %q, want %q", got[0], want)
	}
}

func TestRecentListKeepsNewestFirst(t *testing.T) {
	m := newModelAt(t.TempDir())
	m.session.Recent = []Recent{{Path: "/tmp/old.sln"}}
	m.addRecent("/tmp/new.sln")
	m.addRecent("/tmp/old.sln")

	if len(m.session.Recent) != 2 {
		t.Fatalf("recent = %+v", m.session.Recent)
	}
	wantOld, _ := filepath.Abs("/tmp/old.sln")
	wantNew, _ := filepath.Abs("/tmp/new.sln")
	if m.session.Recent[0].Path != wantOld || m.session.Recent[1].Path != wantNew {
		t.Fatalf("order = %+v, want %q then %q", m.session.Recent, wantOld, wantNew)
	}
}
