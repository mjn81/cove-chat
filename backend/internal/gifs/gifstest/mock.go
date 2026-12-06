// Package gifstest is a local stand-in for the GIPHY API: it serves a handful of generated animated GIFs through
// GIPHY-shaped JSON. Tests and the dev mock command use it; nothing here ever contacts the real provider.
package gifstest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
)

// Item is a sample GIF.
type Item struct {
	ID    string
	Title string
	Color color.RGBA
}

// Samples are the GIFs the mock knows. Titles double as search terms.
var Samples = []Item{
	{"cat1", "happy cat dance", color.RGBA{0xE5, 0x39, 0x35, 255}},
	{"cat2", "sleepy cat", color.RGBA{0xFB, 0x8C, 0x00, 255}},
	{"dog1", "excited dog", color.RGBA{0x43, 0xA0, 0x47, 255}},
	{"dog2", "dog zoomies", color.RGBA{0x1E, 0x88, 0xE5, 255}},
	{"wow1", "wow surprised", color.RGBA{0x8E, 0x24, 0xAA, 255}},
	{"yes1", "yes celebration", color.RGBA{0x00, 0x89, 0x7B, 255}},
	{"no1", "nope no way", color.RGBA{0x6D, 0x4C, 0x41, 255}},
	{"hi1", "hello wave", color.RGBA{0xF4, 0x51, 0x1E, 255}},
}

// Mock is an http.Handler speaking enough of GIPHY's v1 API.
type Mock struct {
	// APIKey, when set, must arrive as api_key or the mock answers 401.
	APIKey string
	// Hits counts API and media requests.
	APIHits, MediaHits atomic.Int64
	// Keys records every api_key value seen.
	LastKey atomic.Value
	// Extra adds items (for example one pointing at a host outside the allow-list).
	Extra []map[string]any
}

// Render returns an animated GIF of the sample colour, w x h pixels, 4 frames.
func Render(c color.RGBA, w, h int) []byte {
	g := &gif.GIF{LoopCount: 0}
	for i := 0; i < 4; i++ {
		shade := color.RGBA{c.R/2 + uint8(i*30), c.G/2 + uint8(i*30), c.B/2 + uint8(i*30), 255}
		img := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{c, shade})
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if (x+y*2+i*20)%48 < 24 {
					img.SetColorIndex(x, y, 0)
				} else {
					img.SetColorIndex(x, y, 1)
				}
			}
		}
		g.Image = append(g.Image, img)
		g.Delay = append(g.Delay, 12)
	}
	var buf bytes.Buffer
	_ = gif.EncodeAll(&buf, g)
	return buf.Bytes()
}

func find(id string) (Item, bool) {
	for _, s := range Samples {
		if s.ID == id {
			return s, true
		}
	}
	return Item{}, false
}

func (m *Mock) object(base string, it Item) map[string]any {
	img := func(w, h int) map[string]any {
		data := Render(it.Color, w, h)
		u := fmt.Sprintf("%s/media/%s/%d.gif", base, it.ID, w)
		return map[string]any{"url": u, "width": strconv.Itoa(w), "height": strconv.Itoa(h), "size": strconv.Itoa(len(data))}
	}
	return map[string]any{"id": it.ID, "title": it.Title, "images": map[string]any{
		"fixed_width": img(200, 150), "fixed_width_small": img(100, 75),
	}}
}

func (m *Mock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	base := "http://" + r.Host
	switch {
	case strings.HasPrefix(r.URL.Path, "/media/"):
		m.MediaHits.Add(1)
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/media/"), "/")
		it, ok := find(parts[0])
		if !ok || len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		wd, _ := strconv.Atoi(strings.TrimSuffix(parts[1], ".gif"))
		w.Header().Set("Content-Type", "image/gif")
		_, _ = w.Write(Render(it.Color, wd, wd*3/4))
		return
	case strings.HasPrefix(r.URL.Path, "/v1/gifs/"):
	default:
		http.NotFound(w, r)
		return
	}
	m.APIHits.Add(1)
	key := r.URL.Query().Get("api_key")
	m.LastKey.Store(key)
	if m.APIKey != "" && key != m.APIKey {
		http.Error(w, `{"meta":{"status":401}}`, http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	rest := strings.TrimPrefix(r.URL.Path, "/v1/gifs/")
	if rest != "trending" && rest != "search" {
		it, ok := find(rest)
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": m.object(base, it)})
		return
	}
	var matches []Item
	q := strings.ToLower(r.URL.Query().Get("q"))
	for _, s := range Samples {
		if rest == "trending" || strings.Contains(strings.ToLower(s.Title), q) {
			matches = append(matches, s)
		}
	}
	off, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 25
	}
	total := len(matches)
	if off > total {
		off = total
	}
	end := min(off+limit, total)
	data := []map[string]any{}
	for _, s := range matches[off:end] {
		data = append(data, m.object(base, s))
	}
	if off == 0 {
		data = append(data, m.Extra...)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"data":       data,
		"pagination": map[string]any{"total_count": total, "count": end - off, "offset": off},
		"meta":       map[string]any{"status": 200},
	})
}
