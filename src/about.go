package main

import (
	"runtime"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// aboutDialog is the small About window behind the question mark in the tab
// bar. It stays a modal, so Escape and a click outside close it like any other
// dialog.
func (m *model) aboutDialog(c ui.C) {
	if !m.aboutOpen {
		return
	}
	theme := *c.Theme()

	ui.Modal(c, &m.aboutOpen, "About "+appName, ui.ModalSpec{Width: 460}, func() {
		ui.Column(c).Gap(14).Children(func() {
			ui.Row(c).Gap(12).Items(ui.Center).Children(func() {
				ui.Row(c).Size(44, 44).Radius(10).Background(theme.Selection).Center().Children(func() {
					ui.Icon(c, Layers).Size(22, 22).Color(theme.Primary)
				})
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, appName).FontSize(m.fs(18)).Weight(gfx.WeightSemibold)
					ui.Text(c, "Version "+appVersion).FontSize(m.fs(11.5)).Muted()
				})
			})

			ui.Text(c, appTagline).FontSize(m.fs(12)).Muted()
			ui.Divider(c)

			m.aboutLine(c, "Author", appAuthor)
			m.aboutLine(c, "GitHub", appRepo)
			m.aboutLine(c, "Built with", "Go + Viva")
			m.aboutLine(c, "Platform", platformName()+" "+runtime.GOARCH)
		})
	}, func() {
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, "Open GitHub").Outline().Small().Clicked() {
				if err := openInDefaultApp(appURL); err != nil {
					m.showAlert("Cannot open the link", err.Error())
				}
			}
			if ui.Button(c, "Close").Small().Clicked() {
				m.aboutOpen = false
			}
		})
	})
}

func (m *model) aboutLine(c ui.C, label, value string) {
	ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(m.fs(11.5)).Muted().Width(m.fs(84))
		ui.Text(c, value).FontSize(m.fs(12.5)).Grow(1).Ellipsis()
	})
}

func platformName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	}
	return runtime.GOOS
}
