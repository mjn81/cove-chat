package gifs

import (
	"context"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// Defaults and caps.
const (
	DefaultRatePerMinute = 60
	// mediaRateFactor: one picker page loads ~25 previews, so media gets a larger allowance than API calls.
	mediaRateFactor = 30
	listCacheTTL    = 2 * time.Minute
	listCacheMax    = 128
	itemCacheTTL    = 30 * time.Minute
	itemCacheMax    = 4000
	mediaCacheTTL   = 10 * time.Minute
	mediaCacheBytes = 32 << 20
	MaxQueryRunes   = 50
	DefaultLimit    = 24
	MaxLimit        = 48
)

// Media kinds clients may request.
const (
	KindPreview = "preview"
	KindFull    = "full"
)

// Media is a proxied image with the type the server vouches for.
type Media struct {
	Data []byte
	Mime string
}

// Service is the GIF proxy: provider calls, short caches and per-user rate limits. It holds nothing durable and
// never logs queries or URLs.
type Service struct {
	provider Provider
	client   *Client
	perMin   int

	mu       sync.Mutex
	limiters map[string]*rate.Limiter // "api:"/"media:" + user
	lists    map[string]cachedPage
	items    map[string]cachedItem
	media    map[string]cachedMedia
	mediaLen int
}

type cachedPage struct {
	page    Page
	expires time.Time
}
type cachedItem struct {
	item    Item
	expires time.Time
}
type cachedMedia struct {
	m       Media
	expires time.Time
}

// NewService wires a provider and the guarded client it was built with. perMinute <= 0 selects the default.
func NewService(p Provider, c *Client, perMinute int) *Service {
	if perMinute <= 0 {
		perMinute = DefaultRatePerMinute
	}
	return &Service{
		provider: p, client: c, perMin: perMinute,
		limiters: map[string]*rate.Limiter{}, lists: map[string]cachedPage{}, items: map[string]cachedItem{}, media: map[string]cachedMedia{},
	}
}

// Provider returns the configured provider (for attribution).
func (s *Service) Provider() Provider { return s.provider }

func (s *Service) allow(bucket, user string, perMinute int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := bucket + ":" + user
	l, ok := s.limiters[key]
	if !ok {
		if len(s.limiters) > 20000 {
			s.limiters = map[string]*rate.Limiter{}
		}
		l = rate.NewLimiter(rate.Limit(float64(perMinute)/60), perMinute)
		s.limiters[key] = l
	}
	return l.Allow()
}

// AllowAPI and AllowMedia are the per-user rate limits for list calls and media downloads.
func (s *Service) AllowAPI(user string) bool { return s.allow("api", user, s.perMin) }
func (s *Service) AllowMedia(user string) bool {
	return s.allow("media", user, s.perMin*mediaRateFactor)
}

// NormalizeQuery trims and caps a search query; empty means "trending".
func NormalizeQuery(q string) string {
	q = strings.Join(strings.Fields(q), " ")
	if r := []rune(q); len(r) > MaxQueryRunes {
		q = string(r[:MaxQueryRunes])
	}
	return q
}

// List returns trending (query empty) or search results. Results are cached briefly and every item is remembered
// so its media can be fetched by id.
func (s *Service) List(ctx context.Context, query, pos string, limit int) (Page, error) {
	if limit <= 0 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	key := strings.ToLower(query) + "\x00" + pos + "\x00" + string(rune(limit))
	now := time.Now()
	s.mu.Lock()
	if c, ok := s.lists[key]; ok && now.Before(c.expires) {
		s.mu.Unlock()
		return c.page, nil
	}
	s.mu.Unlock()

	var (
		page Page
		err  error
	)
	if query == "" {
		page, err = s.provider.Trending(ctx, pos, limit)
	} else {
		page, err = s.provider.Search(ctx, query, pos, limit)
	}
	if err != nil {
		return Page{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.lists) >= listCacheMax {
		s.lists = map[string]cachedPage{}
	}
	if len(s.items) >= itemCacheMax {
		s.items = map[string]cachedItem{}
	}
	s.lists[key] = cachedPage{page, now.Add(listCacheTTL)}
	for _, it := range page.Items {
		s.items[it.ID] = cachedItem{it, now.Add(itemCacheTTL)}
	}
	return page, nil
}

func (s *Service) item(ctx context.Context, id string) (Item, error) {
	s.mu.Lock()
	c, ok := s.items[id]
	s.mu.Unlock()
	if ok && time.Now().Before(c.expires) {
		return c.item, nil
	}
	it, err := s.provider.Lookup(ctx, id)
	if err != nil {
		return Item{}, err
	}
	s.mu.Lock()
	if len(s.items) >= itemCacheMax {
		s.items = map[string]cachedItem{}
	}
	s.items[id] = cachedItem{it, time.Now().Add(itemCacheTTL)}
	s.mu.Unlock()
	return it, nil
}

// Fetch returns the preview or full rendition of a GIF, from the cache or through the guarded client. The bytes
// are checked to be an image (declared type and sniffed content must agree on gif/webp/png/jpeg).
func (s *Service) Fetch(ctx context.Context, id, kind string) (Media, error) {
	if !ValidID(id) || (kind != KindPreview && kind != KindFull) {
		return Media{}, ErrNotFound
	}
	key := id + "/" + kind
	now := time.Now()
	s.mu.Lock()
	if c, ok := s.media[key]; ok && now.Before(c.expires) {
		s.mu.Unlock()
		return c.m, nil
	}
	s.mu.Unlock()

	it, err := s.item(ctx, id)
	if err != nil {
		return Media{}, err
	}
	u := it.PreviewURL
	if kind == KindFull {
		u = it.FullURL
	}
	data, ct, err := s.client.Get(ctx, u, "image/gif,image/webp,image/*;q=0.5", MaxMediaBytes)
	if err != nil {
		return Media{}, err
	}
	m, ok := checkImage(data, ct)
	if !ok {
		return Media{}, ErrBadMedia
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(data) <= mediaCacheBytes/4 {
		for s.mediaLen+len(data) > mediaCacheBytes && len(s.media) > 0 {
			s.evictMediaLocked(now)
		}
		s.media[key] = cachedMedia{m, now.Add(mediaCacheTTL)}
		s.mediaLen += len(data)
	}
	return m, nil
}

// evictMediaLocked drops expired entries first, then an arbitrary one.
func (s *Service) evictMediaLocked(now time.Time) {
	for k, v := range s.media {
		if now.After(v.expires) {
			s.mediaLen -= len(v.m.Data)
			delete(s.media, k)
			return
		}
	}
	for k, v := range s.media {
		s.mediaLen -= len(v.m.Data)
		delete(s.media, k)
		return
	}
}

// checkImage accepts only animated-image types and requires the sniffed content to match the declared type.
func checkImage(data []byte, declared string) (Media, bool) {
	mt, _, err := mime.ParseMediaType(declared)
	if err != nil {
		return Media{}, false
	}
	sniffed := http.DetectContentType(data)
	switch mt {
	case "image/gif", "image/webp", "image/png", "image/jpeg":
		if sniffed != mt {
			return Media{}, false
		}
		return Media{Data: data, Mime: mt}, true
	}
	return Media{}, false
}
