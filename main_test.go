package main

import (
	"strings"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

func newTestModel(t *testing.T) *model {
	t.Helper()
	m := newModelAt(t.TempDir())
	m.allowIndex = false
	return m
}

func open(t *testing.T, m *model) *app.Driver {
	t.Helper()
	page := ui.NewPage(ui.PageConfig{View: m.page, Theme: &m.theme})
	driver, err := app.NewDriver(ui.Configure(page, config(m)), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(driver.Close)
	return driver
}

func shows(driver *app.Driver, want string) bool {
	for _, label := range driver.Snapshot().Labels {
		if strings.Contains(label.Value, want) {
			return true
		}
	}
	return false
}

func TestPageShowsTheTree(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.sln")
	driver := open(t, m)

	for _, want := range []string{"sample.sln", "src", "Core.Domain", "App.Tests", "Gen", "6 projects · 3 folders"} {
		if !shows(driver, want) {
			t.Fatalf("the window does not show %q", want)
		}
	}
}

func TestCollapseHidesChildrenAndSurvivesReload(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.sln")
	before := len(m.rows)

	m.toggle(0) // the "src" folder
	if len(m.rows) >= before {
		t.Fatalf("collapsing src left %d rows of %d", len(m.rows), before)
	}
	if !m.collapsed[findNode(m.root.Root, "src").Key] {
		t.Fatal("the collapsed branch was not recorded")
	}

	m.openPath("testdata/sample.sln")
	if len(m.rows) >= before {
		t.Fatal("reopening the file forgot the collapsed branch")
	}
}

func TestSlnxPageRendersCyrillic(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.slnx")
	driver := open(t, m)

	for _, want := range []string{"Инструменты", "readme.md", "F#", "7 projects · 5 folders · 1 file"} {
		if !shows(driver, want) {
			t.Fatalf("the window does not show %q", want)
		}
	}
}

func hitByLabel(driver *app.Driver, label string, narrow bool) (gfx.Hit, bool) {
	for _, h := range driver.Snapshot().Hits {
		if h.Label != label || h.IsLabel {
			continue
		}
		if narrow != (h.Bounds.Width < 40) {
			continue
		}
		return h, true
	}
	return gfx.Hit{}, false
}

func TestClickingDisclosureCollapses(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.sln")
	driver := open(t, m)
	before := len(m.rows)

	chevron, ok := hitByLabel(driver, "src", true)
	if !ok {
		t.Fatal("no disclosure hit for src")
	}
	if err := driver.Click(chevron.Bounds.X+chevron.Bounds.Width/2, chevron.Bounds.Y+chevron.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	if len(m.rows) >= before {
		t.Fatalf("clicking the chevron left %d rows of %d", len(m.rows), before)
	}
	if shows(driver, "Core.Domain") {
		t.Fatal("a child of the collapsed folder is still shown")
	}
}

func TestClickingRowSelects(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.sln")
	driver := open(t, m)

	row, ok := hitByLabel(driver, "Core.Domain", false)
	if !ok {
		t.Fatal("no row hit for Core.Domain")
	}
	if err := driver.Click(row.Bounds.X+120, row.Bounds.Y+row.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	if want := findNode(m.root.Root, "Core.Domain").Key; m.selectedKey != want {
		t.Fatalf("selected %q, want %q", m.selectedKey, want)
	}
}

func TestExpandAndCollapseAll(t *testing.T) {
	m := newTestModel(t)
	m.openPath("testdata/sample.sln")
	expanded := len(m.rows)

	m.setAllExpanded(false)
	if len(m.rows) >= expanded {
		t.Fatalf("collapse all left %d rows of %d", len(m.rows), expanded)
	}
	if len(m.rows) != 3 {
		t.Fatalf("collapse all left %d top-level rows, want 3", len(m.rows))
	}

	m.setAllExpanded(true)
	if len(m.rows) != expanded {
		t.Fatalf("expand all restored %d rows, want %d", len(m.rows), expanded)
	}
}

func TestPickerOpensTheChosenSolution(t *testing.T) {
	m := newTestModel(t)
	driver := open(t, m)

	button, ok := hitByLabel(driver, "Open file…", false)
	if !ok {
		t.Fatal("no Open file… button")
	}
	// Queue the driver's answer before the click that asks for it.
	if err := driver.QueueOpenFiles([]string{"testdata/sample.slnx"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := driver.Click(button.Bounds.X+button.Bounds.Width/2, button.Bounds.Y+button.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()

	if m.root == nil {
		t.Fatal("the picker answer did not open a solution")
	}
	if !shows(driver, "Инструменты") {
		t.Fatal("the opened solution is not on screen")
	}
}

func TestPickerIsNotOpenedTwice(t *testing.T) {
	m := newTestModel(t)
	driver := open(t, m)

	button, ok := hitByLabel(driver, "Open file…", false)
	if !ok {
		t.Fatal("no Open file… button")
	}
	// Two answers are queued: a second panel would consume the second one.
	if err := driver.QueueOpenFiles([]string{"testdata/sample.sln"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := driver.QueueOpenFiles([]string{"testdata/sample.slnx"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := driver.DoubleClick(button.Bounds.X+button.Bounds.Width/2, button.Bounds.Y+button.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()

	if m.root == nil {
		t.Fatal("the first picker answer did not open a solution")
	}
	if m.root.Format != "sln" {
		t.Fatalf("a second picker opened %q instead of the first choice", m.root.Format)
	}
	if m.pickerOpens != 1 {
		t.Fatalf("opened the picker %d times for one click", m.pickerOpens)
	}
}

func TestPickerIgnoresRepaintsWhileOpen(t *testing.T) {
	m := newTestModel(t)
	driver := open(t, m)

	button, ok := hitByLabel(driver, "Open file…", false)
	if !ok {
		t.Fatal("no Open file… button")
	}
	if err := driver.QueueOpenFiles([]string{"testdata/sample.slnx"}, nil); err != nil {
		t.Fatal(err)
	}
	x, y := button.Bounds.X+button.Bounds.Width/2, button.Bounds.Y+button.Bounds.Height/2
	if err := driver.Click(x, y); err != nil {
		t.Fatal(err)
	}
	// While the native panel is open Viva keeps painting; a click state that
	// survives into those paints must not open a second panel.
	for i := 0; i < 3; i++ {
		_ = driver.Paint()
		_ = driver.Move(x, y)
		_ = driver.Click(x, y)
	}
	driver.Pump()

	if m.pickerOpens != 1 {
		t.Fatalf("opened the picker %d times for one click", m.pickerOpens)
	}
	if m.root == nil || m.root.Format != "slnx" {
		t.Fatal("the chosen solution was not opened")
	}
}
