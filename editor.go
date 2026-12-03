package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/vivaui/viva/ui"
)

var errNoEditor = errors.New("code editor is not set in Settings")

// editorCommand builds the command that opens file in the configured editor.
// An application bundle is opened with `open -a`; a plain executable runs with
// the file as its argument.
func (m *model) editorCommand(file string) (*exec.Cmd, error) {
	editor := strings.TrimSpace(m.settings.EditorPath)
	if editor == "" {
		return nil, errNoEditor
	}
	editor = expandHomePath(editor)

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

func (m *model) openInEditor(file string) {
	command, err := m.editorCommand(file)
	switch {
	case errors.Is(err, errNoEditor):
		m.showAlert("Code editor is not set in Settings",
			"Open Settings and choose the path to your code editor, for example /Applications/Focus.app.")
		return
	case err != nil:
		m.showAlert("Cannot open the file", err.Error())
		return
	}
	if err := command.Start(); err != nil {
		m.showAlert("Cannot open the file", err.Error())
	}
}

func (m *model) showAlert(title, body string) {
	m.alertTitle = title
	m.alertBody = body
	m.alertOpen = true
}

func (m *model) alertDialog(c ui.C) {
	if !m.alertOpen {
		return
	}
	ui.Modal(c, &m.alertOpen, m.alertTitle, ui.ModalSpec{
		Description: m.alertBody,
		Width:       440,
	}, nil, func() {
		if ui.Button(c, "OK").Clicked() {
			m.alertOpen = false
		}
	})
}

func expandHomePath(path string) string {
	if path == "~" || strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(path, "~"), "/"))
		}
	}
	return path
}
