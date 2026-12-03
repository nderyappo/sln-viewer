//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Windows opens documents through the shell's URL handler, folders through
// Explorer, and selects an item in an Explorer window. Executables are started
// directly.

func openInDefaultApp(path string) error {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return exec.Command("explorer", path).Start()
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", path).Start()
}

func revealPath(path string) error {
	return exec.Command("explorer", "/select,"+path).Start()
}

func revealLabel() string { return "Show in Explorer" }

func defaultEditorPath() string { return "" }

func editorPlaceholder() string { return `C:\Program Files\Microsoft VS Code\Code.exe` }

func platformMaximized() bool { return true }

func platformEditorCommand(editor, file string) (*exec.Cmd, error) {
	info, err := os.Stat(editor)
	if err != nil {
		if !strings.ContainsAny(editor, `\/`) {
			return exec.Command(editor, file), nil
		}
		return nil, fmt.Errorf("editor not found: %s", editor)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("editor is a folder: %s", editor)
	}
	return exec.Command(editor, file), nil
}
