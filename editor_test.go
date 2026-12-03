package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEditorCommand(t *testing.T) {
	m := newModelAt(t.TempDir())

	m.settings.EditorPath = ""
	if _, err := m.editorCommand("/tmp/file.cs"); !errors.Is(err, errNoEditor) {
		t.Fatalf("empty editor error = %v, want errNoEditor", err)
	}

	m.settings.EditorPath = "/Applications/Focus.app"
	cmd, err := m.editorCommand("/tmp/file.cs")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != "/usr/bin/open" {
		t.Fatalf("command = %q, want /usr/bin/open", cmd.Path)
	}
	want := []string{"open", "-a", "/Applications/Focus.app", "/tmp/file.cs"}
	if len(cmd.Args) != len(want) {
		t.Fatalf("args = %v", cmd.Args)
	}
	for i := range want {
		if cmd.Args[i] != want[i] {
			t.Fatalf("args = %v, want %v", cmd.Args, want)
		}
	}

	binary := filepath.Join(t.TempDir(), "editor")
	if err := os.WriteFile(binary, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.settings.EditorPath = binary
	cmd, err = m.editorCommand("/tmp/file.cs")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Path != binary || len(cmd.Args) != 2 || cmd.Args[1] != "/tmp/file.cs" {
		t.Fatalf("direct editor command = %q %v", cmd.Path, cmd.Args)
	}
}

func TestMissingEditorShowsTheAlert(t *testing.T) {
	m := newModelAt(t.TempDir())
	m.settings.EditorPath = ""
	m.openInEditor("/tmp/file.cs")

	if !m.alertOpen {
		t.Fatal("no alert was raised")
	}
	if m.alertTitle != "Code editor is not set in Settings" {
		t.Fatalf("alert title = %q", m.alertTitle)
	}
}
