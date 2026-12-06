package api

import (
	"errors"
	"net/http"
	"strconv"

	"cove/backend/internal/auth"
	"cove/backend/internal/gifs"
)

// GifInfo is the public description of the GIF feature in /api/server-info. Absent while the feature is off.
type GifInfo struct {
	// Provider is the GIF source id ("giphy").
	Provider string `json:"provider" example:"giphy"`
	// Attribution is the credit line the provider's terms require next to its content.
	Attribution string `json:"attribution" example:"Powered by GIPHY"`
}

// GifResult is one GIF in a picker listing. Fetch its bytes with GET /api/gifs/{id}/media?kind=preview|full; the
// provider's own URLs are never exposed.
type GifResult struct {
	ID    string `json:"id" example:"xT9IgzoKnwFNmISR8I"`
	Title string `json:"title,omitempty"`
	// Width and Height are the full rendition's size in pixels (0 = unknown).
	Width  int `json:"width"`
	Height int `json:"height"`
}

// GifListResponse is one page of trending or search results.
type GifListResponse struct {
	Results []GifResult `json:"results"`
	// Next is the cursor for the following page (pass it as pos); empty on the last page.
	Next string `json:"next,omitempty"`
}

func (h *Handler) gifsService(w http.ResponseWriter) *gifs.Service {
	if h.Gifs == nil {
		writeError(w, http.StatusNotFound, "apiErrors.gifs_disabled")
		return nil
	}
	return h.Gifs
}

func writeGifError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gifs.ErrNotFound):
		writeError(w, http.StatusNotFound, "apiErrors.gif_not_found")
	default: // do not say what failed: the provider, a blocked host and an oversized file all look the same
		writeError(w, http.StatusBadGateway, "apiErrors.gifs_failed")
	}
}

// listGifs serves both listing endpoints.
func (h *Handler) listGifs(w http.ResponseWriter, r *http.Request, query string) {
	svc := h.gifsService(w)
	if svc == nil {
		return
	}
	if !svc.AllowAPI(auth.SessionFromContext(r.Context()).UserID) {
		w.Header().Set("Retry-After", "30")
		writeError(w, http.StatusTooManyRequests, "apiErrors.rate_limited")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := svc.List(r.Context(), query, r.URL.Query().Get("pos"), limit)
	if err != nil {
		writeGifError(w, err)
		return
	}
	out := GifListResponse{Results: make([]GifResult, 0, len(page.Items)), Next: page.Next}
	for _, it := range page.Items {
		out.Results = append(out.Results, GifResult{ID: it.ID, Title: it.Title, Width: it.Width, Height: it.Height})
	}
	w.Header().Set("Cache-Control", "private, max-age=60")
	writeJSON(w, http.StatusOK, out)
}

// GifsTrending godoc
//
//	@Summary     Trending GIFs
//	@Description Optional, OFF by default (config `[gifs] enabled`; advertised as `gifs` in /api/server-info). The server asks the GIF
//	@Description provider on the user's behalf, so the provider sees the server's address and never the user's. Results are cached for
//	@Description two minutes and rate limited per account. **Access:** Authenticated.
//	@Tags        gifs
//	@Produce     json
//	@Security    BearerAuth
//	@Param       pos   query string false "Cursor from the previous page's `next`"
//	@Param       limit query int    false "Page size, default 24, at most 48"
//	@Success     200 {object} GifListResponse
//	@Failure     404 {object} ErrorResponse "The feature is switched off on this server"
//	@Failure     429 {object} ErrorResponse
//	@Failure     502 {object} ErrorResponse
//	@Router      /api/gifs/trending [get]
func (h *Handler) GifsTrending(w http.ResponseWriter, r *http.Request) { h.listGifs(w, r, "") }

// GifsSearch godoc
//
//	@Summary     Search GIFs
//	@Description Like trending, for the search words in `q` (at most 50 characters; the server never logs them). An empty `q` is trending.
//	@Description **Access:** Authenticated.
//	@Tags        gifs
//	@Produce     json
//	@Security    BearerAuth
//	@Param       q     query string true  "Search words"
//	@Param       pos   query string false "Cursor from the previous page's `next`"
//	@Param       limit query int    false "Page size, default 24, at most 48"
//	@Success     200 {object} GifListResponse
//	@Failure     404 {object} ErrorResponse "The feature is switched off on this server"
//	@Failure     429 {object} ErrorResponse
//	@Failure     502 {object} ErrorResponse
//	@Router      /api/gifs/search [get]
func (h *Handler) GifsSearch(w http.ResponseWriter, r *http.Request) {
	h.listGifs(w, r, gifs.NormalizeQuery(r.URL.Query().Get("q")))
}

// GifMedia godoc
//
//	@Summary     GIF media through the proxy
//	@Description Returns the bytes of one GIF: `kind=preview` is a small animated rendition for the picker grid, `kind=full` the GIF to send as an
//	@Description attachment (at most 4 MiB). Only the provider's own media hosts are ever contacted, never a private address, with no
//	@Description redirects; the answer is verified to be an image and cached in memory for ten minutes. **Access:** Authenticated.
//	@Tags        gifs
//	@Produce     image/gif,image/webp
//	@Security    BearerAuth
//	@Param       id   path  string true  "GIF id from a listing"
//	@Param       kind query string false "preview (default) or full"
//	@Success     200 {file} binary
//	@Failure     404 {object} ErrorResponse
//	@Failure     429 {object} ErrorResponse
//	@Failure     502 {object} ErrorResponse
//	@Router      /api/gifs/{id}/media [get]
func (h *Handler) GifMedia(w http.ResponseWriter, r *http.Request) {
	svc := h.gifsService(w)
	if svc == nil {
		return
	}
	if !svc.AllowMedia(auth.SessionFromContext(r.Context()).UserID) {
		w.Header().Set("Retry-After", "10")
		writeError(w, http.StatusTooManyRequests, "apiErrors.rate_limited")
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = gifs.KindPreview
	}
	m, err := svc.Fetch(r.Context(), r.PathValue("id"), kind)
	if err != nil {
		writeGifError(w, err)
		return
	}
	hd := w.Header()
	hd.Set("Content-Type", m.Mime)
	hd.Set("Content-Length", strconv.Itoa(len(m.Data)))
	hd.Set("Cache-Control", "private, max-age=600")
	hd.Set("X-Content-Type-Options", "nosniff")
	hd.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(m.Data)
}
