package main

import (
	"path/filepath"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// The tab bar: Home pinned first, one chip per open solution, settings at the
// right. Chips scroll sideways when there are more than fit.

func (m *model) tabBar(c ui.C, theme gfx.Theme) {
	ui.Row(c).Height(38).FillWidth().Background(theme.Card).PadX(8).Gap(6).Items(ui.Center).Children(func() {
		m.homeChip(c, theme)
		ui.Scroll(c).Height(30).Grow(1).Sideways().Children(func() {
			ui.Row(c).Height(30).Gap(4).Items(ui.Center).Children(func() {
				for i := 1; i < len(m.tabs); i++ {
					m.solutionChip(c, theme, i)
				}
			})
		})
		m.aboutButton(c)
		m.settingsPopover(c)
	})
}

func (m *model) aboutButton(c ui.C) {
	if ui.Button(c, "About "+appName).Icon(CircleHelp).IconOnly().Ghost().
		Tooltip("About " + appName).Clicked() {
		m.settingsOpen = false
		m.aboutOpen = true
	}
}

func (m *model) homeChip(c ui.C, theme gfx.Theme) {
	active := m.active == 0
	chip := ui.Row(c).Height(28).PadX(10).Gap(6).Radius(6).Items(ui.Center).
		Hover(ui.Look{}.Background(theme.Hover)).Hit(ui.ID(c), "Home")
	if active {
		chip = chip.Background(theme.Selection)
	}
	color := theme.MutedForeground
	if active {
		color = theme.Foreground
	}
	chip.Children(func() {
		ui.Icon(c, House).Size(m.fs(13), m.fs(13)).Color(color)
		ui.Text(c, "Home").FontSize(m.fs(12)).Color(color)
	})
	if chip.Clicked() {
		m.activateTab(0)
	}
}

func (m *model) solutionChip(c ui.C, theme gfx.Theme, i int) {
	tab := m.tabs[i]
	name := filepath.Base(tab.path)
	active := m.active == i

	chip := ui.Row(c.KeyInt(tab.id)).Height(28).PadX(8).Gap(6).Radius(6).Items(ui.Center).
		Hover(ui.Look{}.Background(theme.Hover)).Hit(ui.ID(c), name)
	if active {
		chip = chip.Background(theme.Selection)
	}
	color := theme.MutedForeground
	if active {
		color = theme.Foreground
	}

	chip.Children(func() {
		ui.Icon(c, FileCode).Size(m.fs(12), m.fs(12)).Color(theme.Primary)
		ui.Text(c, name).FontSize(m.fs(12)).Color(color).MaxWidth(m.fs(180)).Ellipsis()
		close := ui.Row(c).Size(18, 18).Radius(4).Center().
			Hover(ui.Look{}.Background(theme.Hover)).Hit(ui.ID(c), "Close tab")
		close.Children(func() {
			ui.Icon(c, X).Size(m.fs(11), m.fs(11)).Color(color)
		})
		if close.Clicked() {
			id := tab.id
			c.After(func() {
				if index := m.tabIndex(id); index > 0 {
					m.closeTab(index)
				}
			})
		}
	})

	if chip.Clicked() {
		m.activateTab(i)
	}
}

func (m *model) tabIndex(id int) int {
	for i, tab := range m.tabs {
		if tab.id == id {
			return i
		}
	}
	return -1
}
