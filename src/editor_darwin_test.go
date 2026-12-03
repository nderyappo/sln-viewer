//go:build darwin

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEditorCommandApplicationBundle(t *testing.T) {
	m := newModelAt(t.TempDir())
	app := filepath.Join(t.TempDir(), "Test Editor.app")
	if err := os.MkdirAll(app, 0o755); err != nil {
		t.Fatal(err)
	}
	m.settings.EditorPath = app

	cmd, err := m.editorCommand("/tmp/file.cs")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"open", "-a", app, "/tmp/file.cs"}
	if len(cmd.Args) != len(want) {
		t.Fatalf("args = %v, want %v", cmd.Args, want)
	}
	for i := range want {
		if cmd.Args[i] != want[i] {
			t.Fatalf("args = %v, want %v", cmd.Args, want)
		}
	}
}
