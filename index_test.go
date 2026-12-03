package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("<Solution></Solution>\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestIndexerFindsSolutionsAndSkipsNoise(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "repo-a", "App.sln"))
	writeFile(t, filepath.Join(root, "repo-a", "sub", "Tool.slnx"))
	writeFile(t, filepath.Join(root, "repo-a", "node_modules", "skip.sln"))
	writeFile(t, filepath.Join(root, "repo-a", ".git", "hidden.sln"))
	writeFile(t, filepath.Join(root, "repo-b", "Lib.slnx"))
	writeFile(t, filepath.Join(root, "readme.txt"))

	m := newModelAt(t.TempDir())
	m.settings.SearchFolders = root
	driver := open(t, m)

	m.startIndexing()
	deadline := time.Now().Add(5 * time.Second)
	for m.indexing && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		driver.Pump()
	}
	if m.indexing {
		t.Fatal("indexing did not finish")
	}
	if len(m.indexed) != 3 {
		t.Fatalf("indexed %d files: %+v", len(m.indexed), m.indexed)
	}
	for _, entry := range m.indexed {
		if filepath.Base(entry.Path) == "skip.sln" || filepath.Base(entry.Path) == "hidden.sln" {
			t.Fatalf("indexed a skipped file: %s", entry.Path)
		}
	}

	data, err := os.ReadFile(filepath.Join(m.dataDir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("index.json is empty")
	}
	if loaded := loadIndex(m.dataDir); len(loaded) != 3 {
		t.Fatalf("loaded %d entries from index.json", len(loaded))
	}
}

func TestSkipIndexDir(t *testing.T) {
	for _, name := range []string{".git", "node_modules", "obj", "bin", "Library"} {
		if !skipIndexDir(name) {
			t.Fatalf("%q should be skipped", name)
		}
	}
	for _, name := range []string{"src", "repos", "MyApp"} {
		if skipIndexDir(name) {
			t.Fatalf("%q should be scanned", name)
		}
	}
}
