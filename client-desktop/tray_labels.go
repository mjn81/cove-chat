package main

import (
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"cove/desktop/internal/tray"
)

// maxTrayLabelRunes bounds a menu text; the menu is 236 px wide.
const maxTrayLabelRunes = 60

// TrayLabels are the texts of the tray menu (and the macOS Quit item) in the UI language.
type TrayLabels struct {
	Open        string `json:"open"`
	CloseToTray string `json:"close_to_tray"`
	Autostart   string `json:"autostart"`
	Quit        string `json:"quit"`
}

// defaultTrayLabels are used until the web UI has sent translated ones.
func defaultTrayLabels() TrayLabels {
	return TrayLabels{Open: "Open Cove", CloseToTray: "Keep running when closed", Autostart: "Start with " + osName(), Quit: "Quit Cove"}
}

// cleanTrayLabel trims a text from the web UI and rejects what cannot be shown as one short menu row.
func cleanTrayLabel(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > maxTrayLabelRunes || strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return ""
	}
	return s
}

// trayLabels returns the saved labels, with English for any that are missing.
func (a *App) trayLabels() TrayLabels {
	l := defaultTrayLabels()
	if s := a.config.TrayLabels; s != nil {
		for _, f := range []struct {
			dst *string
			src string
		}{{&l.Open, s.Open}, {&l.CloseToTray, s.CloseToTray}, {&l.Autostart, s.Autostart}, {&l.Quit, s.Quit}} {
			if v := cleanTrayLabel(f.src); v != "" {
				*f.dst = v
			}
		}
	}
	return l
}

// SetTrayLabels is called by the web UI with the tray texts in its language whenever the language changes. They are
// applied at once and saved for the next start.
func (a *App) SetTrayLabels(open, closeToTray, autostart, quit string) {
	next := TrayLabels{Open: cleanTrayLabel(open), CloseToTray: cleanTrayLabel(closeToTray), Autostart: cleanTrayLabel(autostart), Quit: cleanTrayLabel(quit)}
	if a.config.TrayLabels != nil && *a.config.TrayLabels == next {
		return
	}
	a.config.TrayLabels = &next
	a.saveConfig()
	l := a.trayLabels()
	tray.SetLabels(tray.Labels{Show: l.Open, Toggles: []string{l.CloseToTray, l.Autostart}, Quit: l.Quit})
	if runtime.GOOS == "darwin" && a.ctx != nil {
		wruntime.MenuSetApplicationMenu(a.ctx, a.appMenu())
	}
}
