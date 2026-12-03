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
	if settings.EditorPath != "/Applications/Focus.app" {
		t.Fatalf("default editor = %q", settings.EditorPath)
	}
	settings.FontSize = 17
	settings.TreeIndent = 32
	settings.EditorPath = "/Applications/Other.app"
	settings.Recent = []Recent{{Path: "/tmp/a.sln", OpenedAt: time.Now().Round(time.Second)}}

	if err := saveSettings(dir, settings); err != nil {
		t.Fatal(err)
	}
	got := loadSettings(dir)
	if got.FontSize != 17 || got.TreeIndent != 32 || got.EditorPath != settings.EditorPath || got.SearchFolders != settings.SearchFolders {
		t.Fatalf("loaded %+v", got)
	}
	if len(got.Recent) != 1 || got.Recent[0].Path != "/tmp/a.sln" {
		t.Fatalf("recent not restored: %+v", got.Recent)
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
	m.settings.Recent = []Recent{{Path: "/tmp/old.sln"}}
	m.addRecent("/tmp/new.sln")
	m.addRecent("/tmp/old.sln")

	if len(m.settings.Recent) != 2 {
		t.Fatalf("recent = %+v", m.settings.Recent)
	}
	if m.settings.Recent[0].Path != "/tmp/old.sln" || m.settings.Recent[1].Path != "/tmp/new.sln" {
		t.Fatalf("order = %+v", m.settings.Recent)
	}
}
