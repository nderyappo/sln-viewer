package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/vivaui/viva/ui"
)

var errNoEditor = errors.New("code editor is not set in Settings")

// editorCommand builds the command that opens file in the configured editor.
// How an application bundle, a bare application name or an executable is
// started depends on the platform (see platform_*.go).
func (m *model) editorCommand(file string) (*exec.Cmd, error) {
	editor := strings.TrimSpace(m.settings.EditorPath)
	if editor == "" {
		return nil, errNoEditor
	}
	return platformEditorCommand(expandHomePath(editor), file)
}

func (m *model) openInEditor(file string) {
	command, err := m.editorCommand(file)
	switch {
	case errors.Is(err, errNoEditor):
		body := "Open Settings and choose the path to your code editor."
		if example := editorPlaceholder(); example != "" {
			body = "Open Settings and choose the path to your code editor, for example " + example + "."
		}
		m.showAlert("Code editor is not set in Settings", body)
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
