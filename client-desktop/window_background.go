package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/options"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// defaultWindowBackground is the Tidewater dark chat-area colour (#0D131B). The native window paints it before the
// web view has drawn anything, so a dark theme never flashes white.
var defaultWindowBackground = options.RGBA{R: 13, G: 19, B: 27, A: 255}

func windowBackgroundFile() string { return filepath.Join(dataDir(), "window-bg") }

// parseWindowBackground reads "r,g,b" (each 0-255). ok is false for anything else.
func parseWindowBackground(s string) (c options.RGBA, ok bool) {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) != 3 {
		return c, false
	}
	var v [3]uint8
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n < 0 || n > 255 {
			return c, false
		}
		v[i] = uint8(n)
	}
	return options.RGBA{R: v[0], G: v[1], B: v[2], A: 255}, true
}

// savedWindowBackground is the colour the web UI last reported, or the default before the first run.
func savedWindowBackground() options.RGBA {
	if dataDir() == "" {
		return defaultWindowBackground
	}
	b, err := os.ReadFile(windowBackgroundFile())
	if err != nil {
		return defaultWindowBackground
	}
	if c, ok := parseWindowBackground(string(b)); ok {
		return c
	}
	return defaultWindowBackground
}

// SetWindowBackground is called by the web UI whenever its theme changes: it recolours the native window and
// remembers the colour, so the next start paints the theme's own background (no dark flash on a light theme).
func (a *App) SetWindowBackground(r, g, b int) {
	c, ok := parseWindowBackground(strconv.Itoa(r) + "," + strconv.Itoa(g) + "," + strconv.Itoa(b))
	if !ok || a.ctx == nil {
		return
	}
	wailsruntime.WindowSetBackgroundColour(a.ctx, c.R, c.G, c.B, 255)
	if dir := dataDir(); dir != "" {
		_ = writePrivateFile(windowBackgroundFile(), []byte(strconv.Itoa(r)+","+strconv.Itoa(g)+","+strconv.Itoa(b)))
	}
}
