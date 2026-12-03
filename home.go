package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// The home screen: recent solutions on the left, the solutions found under the
// configured folders on the right. The gear opens the settings popover.

func (m *model) homeView(c ui.C, theme gfx.Theme) {
	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(m.split.Pos).Children(func() {
			m.homeRecent(c, theme)
		})
		ui.Splitter(c, &m.split).Mins(300, 420).Label("Resize home panes")
		ui.Column(c).Grow(1).Children(func() {
			m.homeIndexed(c, theme)
		})
	})
}

func (m *model) homeRecent(c ui.C, theme gfx.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(48).PadX(16).Gap(8).Items(ui.Center).Children(func() {
			ui.Text(c, "RECENT").FontSize(m.fs(10.5)).Muted()
			ui.Text(c, fmt.Sprintf("%d", len(m.settings.Recent))).FontSize(m.fs(10.5)).Muted()
			ui.Spacer(c)
			if ui.Button(c, "Open file…").Ghost().Small().Clicked() {
				m.chooseFile(c)
			}
		})
		ui.Divider(c)

		if len(m.settings.Recent) == 0 {
			m.paneEmpty(c, theme, Clock, "No recent solutions", "Open a solution and it appears here.")
			return
		}

		ui.List(c, &m.recentList, len(m.settings.Recent), m.recentRow).Label("Recent solutions").Grow(1)
		if i, ok := m.recentList.Submitted(); ok && i >= 0 && i < len(m.settings.Recent) {
			path := m.settings.Recent[i].Path
			c.After(func() { m.openPath(path) })
		}
	})
}

func (m *model) recentRow(row ui.ListRow) {
	theme := *row.C.Theme()
	entry := m.settings.Recent[row.Index]

	row.Element.Height(m.fs(46)).PadX(14).Gap(10).Items(ui.Center).
		Hover(ui.Look{}.Background(theme.Hover))
	if row.Selected() {
		row.Element.Background(theme.Hover)
	}

	ui.Icon(row.C, Clock).Size(m.fs(15), m.fs(15)).Color(theme.MutedForeground)
	ui.Column(row.C).Grow(1).Gap(1).Children(func() {
		ui.Text(row.C, filepath.Base(entry.Path)).FontSize(m.fs(13.5)).Ellipsis()
		ui.Text(row.C, filepath.Dir(entry.Path)).FontSize(m.fs(11)).Muted().Ellipsis()
	})
	ui.Text(row.C, relativeTime(entry.OpenedAt)).FontSize(m.fs(11)).Muted().Width(m.fs(52)).TextEnd()

	ui.ContextMenu(row.C, row.Element, func(menu *ui.MenuItems) {
		if menu.Item("Open").Clicked() {
			path := entry.Path
			row.C.After(func() { m.openPath(path) })
		}
		if menu.Item("Reveal in Finder").Clicked() {
			revealInFinder(entry.Path)
		}
		menu.Separator()
		if menu.Item("Remove from list").Clicked() {
			path := entry.Path
			row.C.After(func() { m.removeRecent(path) })
		}
	})
}

func (m *model) homeIndexed(c ui.C, theme gfx.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(48).PadX(16).Gap(10).Items(ui.Center).Children(func() {
			ui.Text(c, "INDEXED").FontSize(m.fs(10.5)).Muted()
			ui.Text(c, fmt.Sprintf("%d", len(m.filtered))).FontSize(m.fs(10.5)).Muted()
			if m.indexing {
				ui.Spinner(c)
				ui.Text(c, fmt.Sprintf("%d found", m.indexFound)).FontSize(m.fs(11)).Muted()
			}
			ui.Spacer(c)
			filter := ui.TextField(c, &m.indexFilter, "Filter indexed solutions", "Filter by path").Icon(Search).Width(230)
			if filter.Changed() {
				m.rebuildIndexedView()
			}
			if ui.Button(c, "Reindex").Icon(RefreshCw).Ghost().Small().Tooltip("Reindex the folders from Settings").Clicked() {
				m.startIndexing()
			}
		})
		if m.indexing {
			muted := m.indexCurrent
			ui.Row(c).PadX(16).PadY(2).Children(func() {
				ui.Text(c, "Scanning "+muted).FontSize(m.fs(10.5)).Muted().Ellipsis()
			})
		}
		ui.Divider(c)

		if len(m.filtered) == 0 {
			switch {
			case m.indexing:
				m.paneEmpty(c, theme, Search, "Searching for solutions…", "The list fills as folders are scanned.")
			case len(splitFolders(m.settings.SearchFolders)) == 0:
				m.paneEmpty(c, theme, Settings, "No folders configured", "Add folders in Settings to index your solutions.")
			default:
				m.paneEmpty(c, theme, Search, "No solutions found", "Change the folders in Settings.")
			}
			return
		}

		ui.List(c, &m.indexList, len(m.filtered), m.indexedRow).Label("Indexed solutions").Grow(1)
		if i, ok := m.indexList.Submitted(); ok && i >= 0 && i < len(m.filtered) {
			path := m.indexed[m.filtered[i]].Path
			c.After(func() { m.openPath(path) })
		}
	})
}

func (m *model) indexedRow(row ui.ListRow) {
	theme := *row.C.Theme()
	entry := m.indexed[m.filtered[row.Index]]
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(entry.Path)), ".")

	row.Element.Height(m.fs(42)).PadX(14).Gap(10).Items(ui.Center).
		Hover(ui.Look{}.Background(theme.Hover))
	if row.Selected() {
		row.Element.Background(theme.Hover)
	}

	ui.Icon(row.C, FileCode).Size(m.fs(15), m.fs(15)).Color(theme.Primary)
	ui.Column(row.C).Grow(1).Gap(1).Children(func() {
		ui.Text(row.C, filepath.Base(entry.Path)).FontSize(m.fs(13.5)).Ellipsis()
		ui.Text(row.C, filepath.Dir(entry.Path)).FontSize(m.fs(11)).Muted().Ellipsis()
	})
	ui.Text(row.C, "."+format).FontSize(m.fs(10)).Mono().PadX(6).PadY(1).Radius(4).
		Background(theme.Primary.WithAlpha(0.14)).Color(theme.Primary)

	ui.ContextMenu(row.C, row.Element, func(menu *ui.MenuItems) {
		if menu.Item("Open").Clicked() {
			path := entry.Path
			row.C.After(func() { m.openPath(path) })
		}
		if menu.Item("Reveal in Finder").Clicked() {
			revealInFinder(entry.Path)
		}
	})
}

func (m *model) paneEmpty(c ui.C, theme gfx.Theme, icon gfx.Icon, title, text string) {
	ui.Column(c).Fill().Center().Gap(8).Children(func() {
		ui.Icon(c, icon).Size(30, 30).Color(theme.MutedForeground)
		ui.Text(c, title).FontSize(m.fs(14)).Weight(gfx.WeightMedium)
		ui.Text(c, text).FontSize(m.fs(11.5)).Muted()
	})
}

// settingsPopover draws the gear and the settings panel anchored to it.
func (m *model) settingsPopover(c ui.C) {
	gear := ui.Button(c, "Settings").Icon(Settings).IconOnly().Ghost().Tooltip("Settings")
	if gear.Clicked() {
		m.settingsOpen = !m.settingsOpen
	}
	ui.Popover(c, gear, &m.settingsOpen, ui.PopoverSpec{
		Title: "Settings",
		Width: 420,
		Align: ui.End,
	}, func() {
		ui.Column(c).Gap(14).Children(func() {
			ui.Text(c, "Tree indent").FontSize(11).Muted()
			ui.Row(c).Gap(12).Items(ui.Center).Children(func() {
				slider := ui.Slider(c, &m.indentSlider).Range(12, 48).Step(1).Grow(1).Label("Tree indent")
				ui.Text(c, fmt.Sprintf("%.0f px", m.indentSlider.Value)).FontSize(12).Width(52).TextEnd()
				if slider.Changed() {
					m.settings.TreeIndent = m.indentSlider.Value
					m.saveSettings()
				}
			})

			ui.Text(c, "Font size").FontSize(11).Muted()
			ui.Row(c).Gap(12).Items(ui.Center).Children(func() {
				slider := ui.Slider(c, &m.fontSlider).Range(11, 20).Step(1).Grow(1).Label("Font size")
				ui.Text(c, fmt.Sprintf("%.0f pt", m.fontSlider.Value)).FontSize(12).Width(48).TextEnd()
				if slider.Changed() {
					m.settings.FontSize = m.fontSlider.Value
					m.saveSettings()
				}
			})

			ui.Text(c, "Code editor").FontSize(11).Muted()
			editor := ui.TextField(c, &m.settings.EditorPath, "Code editor", "/Applications/Focus.app")
			if editor.Changed() {
				m.saveSettings()
			}
			ui.Text(c, "Application used when a file is opened (double-click).").
				FontSize(11).Muted()

			ui.Text(c, "Search folders").FontSize(11).Muted()
			area := ui.TextArea(c, &m.settings.SearchFolders, "Search folders", "~/work/repos").Height(110)
			if area.Changed() {
				m.saveSettings()
			}
			ui.Text(c, "One folder per line. ~ is your home folder; # comments out the rest.").
				FontSize(11).Muted()
			ui.Text(c, "Index: "+filepath.Join(m.dataDir, "index.json")).FontSize(10.5).Muted().Ellipsis()

			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				if ui.Button(c, "Reindex now").Outline().Small().Clicked() {
					m.startIndexing()
				}
				if ui.Button(c, "Done").Small().Clicked() {
					m.settingsOpen = false
				}
			})
		})
	})
}

func relativeTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
	return t.Format("Jan 2")
}

func revealInFinder(path string) {
	_ = exec.Command("open", "-R", path).Start()
}
