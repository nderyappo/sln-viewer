package main

import (
	"os"
	"strings"
	"testing"
)

func TestAboutDialogShowsProgramInfo(t *testing.T) {
	m := newTestModel(t)
	driver := open(t, m)

	button, ok := hitByLabel(driver, "About "+appName, true)
	if !ok {
		t.Fatal("no About button in the tab bar")
	}
	if err := driver.Click(button.Bounds.X+button.Bounds.Width/2, button.Bounds.Y+button.Bounds.Height/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()

	if !m.aboutOpen {
		t.Fatal("clicking About did not open the dialog")
	}
	for _, want := range []string{"About " + appName, appVersion, appAuthor, appRepo, appTagline} {
		if !shows(driver, want) {
			t.Fatalf("the About dialog does not show %q", want)
		}
	}
}

func TestAppVersionMatchesVivaManifest(t *testing.T) {
	data, err := os.ReadFile("../viva.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `version = "`+appVersion+`"`) {
		t.Fatalf("appVersion = %q does not match viva.toml", appVersion)
	}
}
