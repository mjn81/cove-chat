package main

import "testing"

func TestTrayLabelsFallBackToEnglishPerEntry(t *testing.T) {
	a := &App{config: Config{TrayLabels: &TrayLabels{Open: "  Cove'u aç ", Quit: "bad\nlabel"}}}
	l := a.trayLabels()
	if l.Open != "Cove'u aç" {
		t.Errorf("open = %q", l.Open)
	}
	if l.Quit != "Quit Cove" {
		t.Errorf("a label with a line break must fall back, got %q", l.Quit)
	}
	if l.CloseToTray != defaultTrayLabels().CloseToTray {
		t.Errorf("missing label must fall back, got %q", l.CloseToTray)
	}
}

func TestCleanTrayLabelRejectsOverlongText(t *testing.T) {
	long := make([]rune, maxTrayLabelRunes+1)
	for i := range long {
		long[i] = 'ş'
	}
	if cleanTrayLabel(string(long)) != "" {
		t.Error("overlong label accepted")
	}
}
