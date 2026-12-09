package marketplace

import (
	"bytes"
	"context"
	"embed"
	"image/png"
	"sync"
	"time"
)

// Avatar images are PNG files (an uploaded avatar must be a raster image), at most maxAvatarBytes and maxAvatarSide
// pixels wide and high. The server embeds the starter bots' avatars, so they show offline too.
const (
	maxAvatarBytes = 256 << 10
	maxAvatarSide  = 512
	avatarTimeout  = 4 * time.Second
)

//go:embed snapshot/avatars/*.png
var builtinAvatars embed.FS

// BuiltinAvatar returns the embedded avatar with the file name, or nil.
func BuiltinAvatar(name string) []byte {
	b, err := builtinAvatars.ReadFile("snapshot/avatars/" + name)
	if err != nil || !validAvatar(b) {
		return nil
	}
	return b
}

// validAvatar accepts a small, real PNG; the bytes are stored and served as an image, so nothing else gets through.
func validAvatar(b []byte) bool {
	if len(b) == 0 || len(b) > maxAvatarBytes {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(b))
	return err == nil && cfg.Width > 0 && cfg.Height > 0 && cfg.Width <= maxAvatarSide && cfg.Height <= maxAvatarSide
}

type avatarEntry struct {
	data []byte // nil: the last try failed
	at   time.Time
}

type avatarCache struct {
	mu sync.Mutex
	m  map[string]avatarEntry
}

// Avatar returns the avatar image of a catalog entry: the one next to the catalog on the site (cached for the catalog
// TTL, a failed fetch is retried after a minute), else the last one that was fetched, else the one embedded in the
// server, else nil (the screens then show a plain tile with the bot's initial).
func (s *Source) Avatar(ctx context.Context, res Result, name string) []byte {
	embedded := BuiltinAvatar(name)
	if res.Source == SourceBuiltin || res.BaseURL == "" {
		return embedded
	}
	key := res.BaseURL + name
	now := s.now()
	s.avatars.mu.Lock()
	cur, have := s.avatars.m[key]
	s.avatars.mu.Unlock()
	if have {
		ttl := s.ttl()
		if cur.data == nil {
			ttl = defaultFailureRetry
		}
		if now.Sub(cur.at) < ttl {
			if cur.data != nil {
				return cur.data
			}
			return embedded
		}
	}
	fctx, cancel := context.WithTimeout(ctx, avatarTimeout)
	defer cancel()
	body, err := s.get(fctx, key, maxAvatarBytes)
	if err != nil || !validAvatar(body) {
		body = nil
	}
	s.avatars.mu.Lock()
	if s.avatars.m == nil {
		s.avatars.m = map[string]avatarEntry{}
	}
	if body == nil && have && cur.data != nil {
		body = cur.data // keep the last good image, retry later
	}
	s.avatars.m[key] = avatarEntry{data: body, at: now}
	s.avatars.mu.Unlock()
	if body != nil {
		return body
	}
	return embedded
}
