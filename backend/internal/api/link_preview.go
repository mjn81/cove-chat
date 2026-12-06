package api

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"cove/backend/internal/auth"
	"cove/backend/internal/linkpreview"
)

const (
	linkPreviewDefaultPerMinute = 20
	linkPreviewCacheTTL         = 5 * time.Minute
	linkPreviewCacheMax         = 256
)

// LinkPreviewService backs POST /api/link-preview: the page fetcher, a per-account rate limit and a short in-memory
// cache. Everything here is ephemeral on purpose and holds URLs only in memory, keyed by a hash-free copy that
// is dropped after linkPreviewCacheTTL; URLs are never logged or persisted.
type LinkPreviewService struct {
	fetcher   *linkpreview.Fetcher
	perMinute int

	mu       sync.Mutex
	limiters map[string]*rate.Limiter
	cache    map[string]cachedPreview
}

type cachedPreview struct {
	res     *linkpreview.Result
	err     error
	expires time.Time
}

// NewLinkPreviewService builds the service. perMinute <= 0 selects the default (20 per account per minute).
func NewLinkPreviewService(fetcher *linkpreview.Fetcher, perMinute int) *LinkPreviewService {
	if perMinute <= 0 {
		perMinute = linkPreviewDefaultPerMinute
	}
	return &LinkPreviewService{
		fetcher:   fetcher,
		perMinute: perMinute,
		limiters:  make(map[string]*rate.Limiter),
		cache:     make(map[string]cachedPreview),
	}
}

func (s *LinkPreviewService) allow(userID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[userID]
	if !ok {
		if len(s.limiters) > 10000 { // bound memory; a reset only gives a fresh burst
			s.limiters = make(map[string]*rate.Limiter)
		}
		l = rate.NewLimiter(rate.Limit(float64(s.perMinute)/60), s.perMinute)
		s.limiters[userID] = l
	}
	return l.Allow()
}

func (s *LinkPreviewService) lookup(key string) (cachedPreview, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.cache[key]
	if ok && time.Now().After(c.expires) {
		delete(s.cache, key)
		return cachedPreview{}, false
	}
	return c, ok
}

func (s *LinkPreviewService) store(key string, res *linkpreview.Result, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cache) >= linkPreviewCacheMax {
		now := time.Now()
		for k, v := range s.cache {
			if now.After(v.expires) {
				delete(s.cache, k)
			}
		}
		if len(s.cache) >= linkPreviewCacheMax { // still full: drop everything rather than grow
			s.cache = make(map[string]cachedPreview)
		}
	}
	s.cache[key] = cachedPreview{res: res, err: err, expires: time.Now().Add(linkPreviewCacheTTL)}
}

// get returns the preview of rawURL from the cache or the network. Failures are cached too, so a dead link is not
// refetched on every keystroke.
func (s *LinkPreviewService) get(ctx context.Context, rawURL string) (*linkpreview.Result, error) {
	if c, ok := s.lookup(rawURL); ok {
		return c.res, c.err
	}
	res, err := s.fetcher.Fetch(ctx, rawURL)
	if err == nil || errors.Is(err, linkpreview.ErrNoPreview) || errors.Is(err, linkpreview.ErrNotHTML) ||
		errors.Is(err, linkpreview.ErrBlockedAddress) || errors.Is(err, linkpreview.ErrInvalidURL) {
		s.store(rawURL, res, err)
	}
	return res, err
}

// LinkPreviewRequest is the body of POST /api/link-preview.
type LinkPreviewRequest struct {
	// URL is the absolute http or https link to preview.
	URL string `json:"url" example:"https://example.com/article"`
}

// LinkPreviewResponse is what the page says about itself. The image, when present, is the original picture as
// base64 (at most 1 MiB before encoding); the client shrinks it and ships it encrypted with the message.
type LinkPreviewResponse struct {
	URL         string `json:"url" example:"https://example.com/article"`
	SiteName    string `json:"site_name,omitempty" example:"Example"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	ImageMime   string `json:"image_mime,omitempty" example:"image/png"`
	// Image is standard base64.
	Image string `json:"image,omitempty"`
}

// LinkPreview godoc
//
//	@Summary     Fetch a link preview for the browser client
//	@Description Optional, OFF by default (config `[link_preview] enabled`; reported as `link_preview` in /api/server-info). Fetches the page
//	@Description at `url` and returns its title, description, site name, canonical URL and picture. **Privacy:** when this is enabled the
//	@Description server sees every URL a user previews; message content itself stays encrypted, and the preview that goes to the other
//	@Description members is embedded in the encrypted message by the sender's client. The desktop and Android apps fetch on the device
//	@Description and never call this. Limits: http/https only, 1 MiB read, 5 s, 3 redirects (each hop re-checked), no cookies, generic
//	@Description User-Agent, and no connection to loopback, private, link-local, multicast or metadata addresses (checked on the
//	@Description connected IP, so DNS rebinding does not help). Rate limited per account; results are cached in memory for a few minutes;
//	@Description URLs are never logged. A page without usable metadata or a non-HTML target answers 422.
//	@Description **Access:** Authenticated.
//	@Tags        link-previews
//	@Accept      json
//	@Produce     json
//	@Security    BearerAuth
//	@Param       body body LinkPreviewRequest true "The link"
//	@Success     200 {object} LinkPreviewResponse
//	@Failure     400 {object} ErrorResponse
//	@Failure     404 {object} ErrorResponse "The feature is switched off on this server"
//	@Failure     422 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     502 {object} ErrorResponse
//	@Router      /api/link-preview [post]
func (h *Handler) LinkPreview(w http.ResponseWriter, r *http.Request) {
	svc := h.LinkPreviews
	if svc == nil {
		writeError(w, http.StatusNotFound, "apiErrors.link_preview_disabled")
		return
	}
	session := auth.SessionFromContext(r.Context())
	var body LinkPreviewRequest
	if !decodeJSON(w, r, &body, "apiErrors.invalid_request") {
		return
	}
	if _, err := linkpreview.ValidateURL(body.URL); err != nil {
		writeError(w, http.StatusBadRequest, "apiErrors.link_preview_invalid_url")
		return
	}
	if !svc.allow(session.UserID) {
		w.Header().Set("Retry-After", "30")
		writeError(w, http.StatusTooManyRequests, "apiErrors.rate_limited")
		return
	}
	res, err := svc.get(r.Context(), body.URL)
	switch {
	case err == nil:
	case errors.Is(err, linkpreview.ErrNoPreview), errors.Is(err, linkpreview.ErrNotHTML):
		writeError(w, http.StatusUnprocessableEntity, "apiErrors.link_preview_none")
		return
	case errors.Is(err, linkpreview.ErrBlockedAddress), errors.Is(err, linkpreview.ErrInvalidURL):
		writeError(w, http.StatusBadRequest, "apiErrors.link_preview_invalid_url")
		return
	default: // network trouble: say nothing about the target
		writeError(w, http.StatusBadGateway, "apiErrors.link_preview_failed")
		return
	}
	out := LinkPreviewResponse{URL: res.URL, SiteName: res.SiteName, Title: res.Title, Description: res.Description, ImageMime: res.ImageMime}
	if len(res.Image) > 0 {
		out.Image = base64.StdEncoding.EncodeToString(res.Image)
	}
	writeJSON(w, http.StatusOK, out)
}
