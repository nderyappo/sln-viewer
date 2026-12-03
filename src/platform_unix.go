//go:build !darwin && !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Linux and the other Unix systems use the freedesktop opener. There is no
// universal "select this file" command, so revealing an item opens its folder.

func openInDefaultApp(path string) error {
	return exec.Command("xdg-open", path).Start()
}

func revealPath(path string) error {
	target := path
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		target = filepath.Dir(path)
	}
	return exec.Command("xdg-open", target).Start()
}

func revealLabel() string { return "Show in Folder" }

func defaultEditorPath() string { return "" }

func editorPlaceholder() string { return "code" }

func platformMaximized() bool { return true }

func platformEditorCommand(editor, file string) (*exec.Cmd, error) {
	info, err := os.Stat(editor)
	if err != nil {
		if !strings.ContainsRune(editor, filepath.Separator) {
			return exec.Command(editor, file), nil
		}
		return nil, fmt.Errorf("editor not found: %s", editor)
	}
	if info.IsDir() || info.Mode()&0o111 == 0 {
		return nil, fmt.Errorf("editor is not an executable: %s", editor)
	}
	return exec.Command(editor, file), nil
}
