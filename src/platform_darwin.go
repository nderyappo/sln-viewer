//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// macOS talks to the desktop through `open`: it opens files and folders, and
// reveals an item in Finder. The window maximize lives in zoom_darwin.go, where
// it is a small Cocoa bridge.

func openInDefaultApp(path string) error {
	return exec.Command("open", path).Start()
}

func revealPath(path string) error {
	return exec.Command("open", "-R", path).Start()
}

func revealLabel() string { return "Reveal in Finder" }

func defaultEditorPath() string { return "/Applications/Focus.app" }

func editorPlaceholder() string { return "/Applications/Focus.app" }

func platformMaximized() bool { return false }

func platformEditorCommand(editor, file string) (*exec.Cmd, error) {
	info, err := os.Stat(editor)
	if err != nil {
		// A bare application name the system can resolve still works.
		if !strings.ContainsRune(editor, filepath.Separator) {
			return exec.Command("open", "-a", editor, file), nil
		}
		return nil, fmt.Errorf("editor not found: %s", editor)
	}
	if info.IsDir() || strings.HasSuffix(strings.ToLower(editor), ".app") {
		return exec.Command("open", "-a", editor, file), nil
	}
	if info.Mode()&0o111 == 0 {
		return nil, fmt.Errorf("editor is not executable: %s", editor)
	}
	return exec.Command(editor, file), nil
}
