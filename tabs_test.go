package main

import (
	"os"
	"path/filepath"
	"testing"
)

func makeSolution(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name+".sln")
	content := `Microsoft Visual Studio Solution File, Format Version 12.00
Project("{9A19103F-16F7-4668-BE54-9A1E7A4F7556}") = "` + name + `.App", "App\\App.csproj", "{11111111-2222-3333-4444-555555555555}"
EndProject
Global
EndGlobal
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTabsOpenSwitchAndDedupe(t *testing.T) {
	m := newTestModel(t)
	a := makeSolution(t, "Alpha")
	b := makeSolution(t, "Beta")

	m.openPath(a)
	if len(m.tabs) != 2 || m.active != 1 || !m.showTree {
		t.Fatalf("after opening Alpha: tabs=%d active=%d showTree=%v", len(m.tabs), m.active, m.showTree)
	}

	m.openPath(a)
	if len(m.tabs) != 2 {
		t.Fatalf("opening the same solution duplicated it: %d tabs", len(m.tabs))
	}

	m.openPath(b)
	if len(m.tabs) != 3 || m.active != 2 {
		t.Fatalf("after opening Beta: tabs=%d active=%d", len(m.tabs), m.active)
	}

	m.activateTab(1)
	if m.active != 1 || filepath.Base(m.path) != "Alpha.sln" {
		t.Fatalf("switch to Alpha: active=%d path=%q", m.active, m.path)
	}
}

func TestCloseTabPicksNeighbourAndHome(t *testing.T) {
	m := newTestModel(t)
	a := makeSolution(t, "Alpha")
	b := makeSolution(t, "Beta")
	m.openPath(a)
	m.openPath(b)

	m.closeTab(2) // active Beta -> Alpha
	if m.active != 1 || filepath.Base(m.path) != "Alpha.sln" {
		t.Fatalf("close Beta: active=%d path=%q", m.active, m.path)
	}
	m.closeTab(1) // active Alpha -> Home
	if m.active != 0 || m.showTree {
		t.Fatalf("close Alpha: active=%d showTree=%v", m.active, m.showTree)
	}
	if len(m.tabs) != 1 {
		t.Fatalf("tabs left: %d", len(m.tabs))
	}

	session := loadSession(m.dataDir)
	if len(session.OpenTabs) != 0 || session.ActiveTab != 0 {
		t.Fatalf("session after closing all: %+v", session)
	}
}

func TestSessionRestoresTabs(t *testing.T) {
	dir := t.TempDir()
	m := newModelAt(dir)
	a := makeSolution(t, "Alpha")
	b := makeSolution(t, "Beta")
	m.openPath(a)
	m.openPath(b)

	session := loadSession(m.dataDir)
	if len(session.OpenTabs) != 2 || session.ActiveTab != 2 {
		t.Fatalf("saved session: %+v", session)
	}

	restored := newModelAt(dir)
	defer restored.stopWatcher()
	if len(restored.tabs) != 3 || restored.active != 2 {
		t.Fatalf("restored tabs=%d active=%d", len(restored.tabs), restored.active)
	}
	if filepath.Base(restored.path) != "Beta.sln" || !restored.showTree {
		t.Fatalf("restored path=%q showTree=%v", restored.path, restored.showTree)
	}
}

func TestTabBarSwitchesBetweenHomeAndSolution(t *testing.T) {
	m := newTestModel(t)
	m.openPath(makeSolution(t, "Alpha"))
	driver := open(t, m)

	find := func(label string) (float32, float32, float32, float32, bool) {
		for _, hit := range driver.Snapshot().Hits {
			if hit.Label == label && !hit.IsLabel {
				return hit.Bounds.X, hit.Bounds.Y, hit.Bounds.Width, hit.Bounds.Height, true
			}
		}
		return 0, 0, 0, 0, false
	}

	x, y, w, h, ok := find("Home")
	if !ok {
		t.Fatal("no Home tab")
	}
	if err := driver.Click(x+w/2, y+h/2); err != nil {
		t.Fatal(err)
	}
	if m.showTree || m.active != 0 {
		t.Fatalf("Home tab did not activate: active=%d showTree=%v", m.active, m.showTree)
	}

	x, y, w, h, ok = find("Alpha.sln")
	if !ok {
		t.Fatal("no Alpha solution tab")
	}
	if err := driver.Click(x+30, y+h/2); err != nil {
		t.Fatal(err)
	}
	if !m.showTree || m.active != 1 {
		t.Fatalf("solution tab did not activate: active=%d showTree=%v", m.active, m.showTree)
	}
}

func TestTabCloseButtonClosesTheTab(t *testing.T) {
	m := newTestModel(t)
	m.openPath(makeSolution(t, "Alpha"))
	driver := open(t, m)

	var closeBudget struct{ x, y, w, h float32 }
	found := false
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "Close tab" && !hit.IsLabel {
			closeBudget.x, closeBudget.y = hit.Bounds.X, hit.Bounds.Y
			closeBudget.w, closeBudget.h = hit.Bounds.Width, hit.Bounds.Height
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no close button on the tab")
	}
	if err := driver.Click(closeBudget.x+closeBudget.w/2, closeBudget.y+closeBudget.h/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()
	if len(m.tabs) != 1 || m.active != 0 || m.showTree {
		t.Fatalf("close button left tabs=%d active=%d showTree=%v", len(m.tabs), m.active, m.showTree)
	}
}
