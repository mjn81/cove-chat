package marketplace

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"cove/backend/internal/logger"
)

// snapshot is the catalog as it was when this server was built. It is what an offline server shows, so the
// marketplace works behind a firewall, and what a server falls back to while the official site cannot be reached.
// scripts/sync-marketplace-snapshot.mjs refreshes it from website/public/marketplace/v1/catalog.json; a test fails when
// the two differ.
//
//go:embed snapshot/catalog.json
var snapshot []byte

// Where a catalog result came from.
const (
	SourceRemote  = "remote"  // fetched (or still fresh from an earlier fetch)
	SourceStale   = "stale"   // the last good fetch, shown while a refresh failed
	SourceBuiltin = "builtin" // the list built into this server
)

// Error codes of a catalog result; the admin UI translates them.
const (
	ErrCodeFetch        = "fetch_failed"
	ErrCodeSignature    = "bad_signature"
	ErrCodeNoPublicKey  = "no_public_key"
	ErrCodeInvalid      = "invalid_catalog"
	ErrCodeUnsigned     = "unsigned"
	maxCatalogBytes     = 2 << 20
	maxSignatureBytes   = 4096
	defaultCacheTTL     = time.Hour
	defaultFailureRetry = time.Minute
)

// Settings is the live marketplace configuration (marketplace.* in config.toml).
type Settings struct {
	Enabled          bool
	URL              string
	RequireSignature bool
	PublicKey        string
}

// Result is what the marketplace has to show.
type Result struct {
	Entries []Entry
	// Source is SourceRemote, SourceStale or SourceBuiltin.
	Source string
	// Error is the reason the remote catalog was not used (an ErrCode*), empty when it was.
	Error string
	// FetchedAt is when Entries were fetched; zero for the built-in list.
	FetchedAt time.Time
	// Signed is true when the catalog's signature was checked and is valid.
	Signed bool
	// BaseURL is the directory of the catalog; entry avatars are relative to it.
	BaseURL string
	// Official is true when the entries are Cove's own: the embedded snapshot, the official catalog fetched over
	// HTTPS from DefaultURL, or any catalog whose signature verifies against an official key. A catalog from an
	// admin's own URL is never official. Bots installed from an official result get the verified badge.
	Official bool
}

// Source fetches the catalog and caches it. A failed refresh keeps showing the last good catalog, and a server that has
// never reached the site shows the built-in snapshot.
type Source struct {
	// Settings returns the live configuration.
	Settings func() Settings
	// Client fetches the catalog; nil uses a client with a 10 second timeout. The URL is an owner-only setting, and
	// the answer is only ever parsed as data.
	Client *http.Client
	// Now is the clock; nil uses time.Now.
	Now func() time.Time
	// TTL is how long a fetched catalog is used before the next fetch (default 1 hour).
	TTL time.Duration

	mu         sync.Mutex
	cached     *Result
	cachedAt   time.Time
	cachedBy   string // the URL the cache belongs to
	failedAt   time.Time
	failedBy   string
	failedCode string

	avatars avatarCache
}

func (s *Source) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Source) client() *http.Client {
	if s.Client != nil {
		return s.Client
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (s *Source) ttl() time.Duration {
	if s.TTL > 0 {
		return s.TTL
	}
	return defaultCacheTTL
}

// Builtin returns the catalog embedded in the server.
func Builtin() Result {
	var c Catalog
	res := Result{Source: SourceBuiltin, BaseURL: baseOf(DefaultURL), Official: true}
	if err := json.Unmarshal(snapshot, &c); err != nil {
		logger.Errorf("marketplace: built-in catalog is unreadable: %v", err)
		return res
	}
	res.Entries, _ = ValidateCatalog(&c)
	return res
}

// BuiltinCatalogBytes returns the embedded catalog document (for tests and tooling).
func BuiltinCatalogBytes() []byte { return append([]byte(nil), snapshot...) }

func baseOf(catalogURL string) string {
	u, err := url.Parse(catalogURL)
	if err != nil {
		return ""
	}
	u.RawQuery, u.Fragment = "", ""
	if i := strings.LastIndex(u.Path, "/"); i >= 0 {
		u.Path = u.Path[:i+1]
	}
	return u.String()
}

// Get returns the catalog. force skips the cache (the admin's Refresh button); a failed fetch is not retried more
// than once a minute unless forced.
func (s *Source) Get(ctx context.Context, force bool) Result {
	set := s.Settings()
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if s.cached != nil && s.cachedBy == set.URL && !force && now.Sub(s.cachedAt) < s.ttl() {
		return *s.cached
	}
	if !force && !s.failedAt.IsZero() && s.failedBy == set.URL && now.Sub(s.failedAt) < defaultFailureRetry {
		return s.fallbackLocked(s.failedCode)
	}
	entries, signed, official, code, err := s.fetch(ctx, set)
	if err != nil {
		logger.Warnf("marketplace: catalog %s not used: %v", set.URL, err)
		s.failedAt, s.failedBy, s.failedCode = now, set.URL, code
		return s.fallbackLocked(code)
	}
	res := Result{Entries: entries, Source: SourceRemote, FetchedAt: now, Signed: signed, BaseURL: baseOf(set.URL), Official: official}
	s.cached, s.cachedAt, s.cachedBy, s.failedAt = &res, now, set.URL, time.Time{}
	return res
}

// fallbackLocked is the last good catalog for the current URL, or the built-in list.
func (s *Source) fallbackLocked(code string) Result {
	if s.cached != nil && s.cachedBy == s.Settings().URL {
		r := *s.cached
		r.Source, r.Error = SourceStale, code
		return r
	}
	r := Builtin()
	r.Error = code
	return r
}

func (s *Source) fetch(ctx context.Context, set Settings) (entries []Entry, signed, official bool, code string, err error) {
	body, err := s.get(ctx, set.URL, maxCatalogBytes)
	if err != nil {
		return nil, false, false, ErrCodeFetch, err
	}
	pub, perr := ParsePublicKey(set.PublicKey)
	switch {
	case set.RequireSignature && perr != nil:
		return nil, false, false, ErrCodeNoPublicKey, perr
	case perr == nil:
		sig, serr := s.get(ctx, set.URL+".sig", maxSignatureBytes)
		switch {
		case serr == nil:
			if verr := Verify(pub, body, sig); verr != nil {
				return nil, false, false, ErrCodeSignature, verr
			}
			signed = true
			official = IsOfficialKey(set.PublicKey)
		case set.RequireSignature:
			return nil, false, false, ErrCodeUnsigned, serr
		}
	}
	var c Catalog
	if err := json.Unmarshal(body, &c); err != nil {
		return nil, false, false, ErrCodeInvalid, fmt.Errorf("decode: %w", err)
	}
	good, problems := ValidateCatalog(&c)
	for _, p := range problems {
		logger.Warnf("marketplace: catalog entry skipped: %v", p)
	}
	if len(good) == 0 && len(problems) > 0 {
		return nil, false, false, ErrCodeInvalid, problems[0]
	}
	// The official site over HTTPS is official on its own: the catalog is not signed yet, and TLS to covechat.dev is
	// what vouches for it. A signed catalog is official when its key is one of Cove's (OfficialPublicKeys).
	if set.URL == DefaultURL {
		official = true
	}
	return good, signed, official, "", nil
}

func (s *Source) get(ctx context.Context, rawURL string, limit int64) ([]byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return nil, errors.New("the catalog address must be an http or https URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Cove-Marketplace/1")
	req.Header.Set("Accept", "application/json")
	resp, err := s.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("answered %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, errors.New("answer is too large")
	}
	return body, nil
}

// Find returns the entry with the id from a result.
func (r Result) Find(id string) (Entry, bool) {
	for _, e := range r.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}
