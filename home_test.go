package main

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/vivaui/viva/gfx"
)

func homeModel(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t)
	recent, _ := filepath.Abs("testdata/sample.sln")
	indexed, _ := filepath.Abs("testdata/sample.slnx")
	m.settings.Recent = []Recent{{Path: recent, OpenedAt: time.Now()}}
	m.indexed = []IndexEntry{{Path: indexed}}
	m.rebuildIndexedView()
	return m
}

func TestHomeShowsRecentsAndIndex(t *testing.T) {
	m := homeModel(t)
	driver := open(t, m)

	for _, want := range []string{"RECENT", "sample.sln", "INDEXED", "sample.slnx"} {
		if !shows(driver, want) {
			t.Fatalf("home does not show %q", want)
		}
	}
}

func TestHomeFilterHidesEntries(t *testing.T) {
	m := homeModel(t)
	driver := open(t, m)

	m.indexFilter = "does-not-match"
	m.rebuildIndexedView()
	if err := driver.Paint(); err != nil {
		t.Fatal(err)
	}
	if shows(driver, "sample.slnx") {
		t.Fatal("the filtered index still shows the entry")
	}
	if !shows(driver, "No solutions found") {
		t.Fatal("the empty filter state is missing")
	}
}

func TestSettingsPopoverOpens(t *testing.T) {
	m := newTestModel(t)
	driver := open(t, m)

	var settings gfx.Hit
	found := false
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "Settings" && !hit.IsLabel {
			settings, found = hit, true
			break
		}
	}
	if !found {
		t.Fatal("no Settings button")
	}
	if err := driver.Click(settings.Bounds.X+settings.Bounds.Width/2, settings.Bounds.Y+settings.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Font size", "Code editor", "Search folders", "Reindex now"} {
		if !shows(driver, want) {
			t.Fatalf("settings panel does not show %q", want)
		}
	}
	if !m.settingsOpen {
		t.Fatal("settingsOpen was not set")
	}
}

func TestRecentRowOpensTheSolution(t *testing.T) {
	m := homeModel(t)
	driver := open(t, m)

	var row gfx.Hit
	found := false
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "sample.sln" && !hit.IsLabel && hit.Bounds.Width > 100 {
			row, found = hit, true
			break
		}
	}
	if !found {
		t.Fatal("no recent row")
	}
	if err := driver.DoubleClick(row.Bounds.X+40, row.Bounds.Y+row.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()
	if m.root == nil || !m.showTree {
		t.Fatal("double-clicking the recent row did not open the solution")
	}
}
