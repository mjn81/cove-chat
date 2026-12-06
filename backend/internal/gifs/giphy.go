package gifs

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
	"strings"
)

// DefaultGiphyBase is GIPHY's public API.
const DefaultGiphyBase = "https://api.giphy.com"

// Giphy implements Provider on GIPHY's v1 API (https://developers.giphy.com/docs/api/endpoint/). GIPHY was chosen
// because Google shut Tenor's API down on 30 June 2026. GIPHY's terms require the "Powered by GIPHY" credit, which
// the pickers show.
type Giphy struct {
	client  *Client
	apiKey  string
	base    string
	rating  string
	extraOK []string
}

// GiphyOptions configure the provider.
type GiphyOptions struct {
	APIKey string
	// BaseURL replaces https://api.giphy.com (dev mock only, see config); its host joins the allow-list.
	BaseURL string
	// Rating is g, pg, pg-13 or r; default pg-13.
	Rating string
}

// NewGiphy builds the provider. The client must be built with Hosts equal to Giphy.Hosts().
func NewGiphy(client *Client, opts GiphyOptions) *Giphy {
	g := &Giphy{client: client, apiKey: opts.APIKey, base: strings.TrimRight(opts.BaseURL, "/"), rating: opts.Rating}
	if g.base == "" {
		g.base = DefaultGiphyBase
	}
	if g.rating == "" {
		g.rating = "pg-13"
	}
	if u, err := url.Parse(g.base); err == nil && g.base != DefaultGiphyBase {
		g.extraOK = []string{u.Hostname()}
	}
	return g
}

// Name implements Provider.
func (g *Giphy) Name() string { return "giphy" }

// Attribution implements Provider.
func (g *Giphy) Attribution() string { return "Powered by GIPHY" }

// Hosts implements Provider: api.giphy.com and the media*.giphy.com / i.giphy.com family, all under giphy.com.
func (g *Giphy) Hosts() HostPolicy {
	return HostPolicy{Suffixes: []string{"giphy.com"}, Exact: g.extraOK}
}

type giphyImage struct {
	URL    string  `json:"url"`
	WebP   string  `json:"webp"`
	Width  flexInt `json:"width"`
	Height flexInt `json:"height"`
	Size   flexInt `json:"size"`
}

type giphyGIF struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Images struct {
		FixedWidth      giphyImage `json:"fixed_width"`
		FixedWidthSmall giphyImage `json:"fixed_width_small"`
		Downsized       giphyImage `json:"downsized"`
	} `json:"images"`
}

// flexInt decodes GIPHY's numbers, which arrive as JSON strings.
type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	n, err := strconv.Atoi(s)
	if err != nil {
		*f = 0
		return nil
	}
	*f = flexInt(n)
	return nil
}

type giphyList struct {
	Data       []giphyGIF `json:"data"`
	Pagination struct {
		TotalCount int `json:"total_count"`
		Count      int `json:"count"`
		Offset     int `json:"offset"`
	} `json:"pagination"`
}

// item converts one GIPHY object; ok is false when it lacks a usable rendition or points off the allow-list.
func (g *Giphy) item(x giphyGIF) (Item, bool) {
	if !ValidID(x.ID) {
		return Item{}, false
	}
	full := x.Images.FixedWidth
	if full.URL == "" || (full.Size > MaxMediaBytes && x.Images.FixedWidthSmall.URL != "") {
		full = x.Images.FixedWidthSmall
	}
	if full.URL == "" || int(full.Size) > MaxMediaBytes {
		return Item{}, false
	}
	prev := x.Images.FixedWidthSmall
	previewURL := prev.WebP
	if previewURL == "" {
		previewURL = prev.URL
	}
	if previewURL == "" {
		previewURL = full.URL
	}
	for _, u := range []string{full.URL, previewURL} {
		if _, err := g.client.CheckURL(u); err != nil {
			return Item{}, false
		}
	}
	title := strings.Join(strings.Fields(x.Title), " ")
	if r := []rune(title); len(r) > 120 {
		title = string(r[:120])
	}
	return Item{ID: x.ID, Title: title, Width: int(full.Width), Height: int(full.Height), PreviewURL: previewURL, FullURL: full.URL, FullSize: int(full.Size)}, true
}

func (g *Giphy) list(ctx context.Context, path string, q url.Values, pos string, limit int) (Page, error) {
	off, _ := strconv.Atoi(pos)
	if off < 0 {
		off = 0
	}
	q.Set("api_key", g.apiKey)
	q.Set("limit", strconv.Itoa(limit))
	q.Set("offset", strconv.Itoa(off))
	q.Set("rating", g.rating)
	body, _, err := g.client.Get(ctx, g.base+path+"?"+q.Encode(), "application/json", MaxAPIBodyBytes)
	if err != nil {
		return Page{}, err
	}
	var l giphyList
	if err := json.Unmarshal(body, &l); err != nil {
		return Page{}, ErrUpstream
	}
	page := Page{}
	for _, x := range l.Data {
		if it, ok := g.item(x); ok {
			page.Items = append(page.Items, it)
		}
	}
	if next := off + l.Pagination.Count; l.Pagination.Count > 0 && next < l.Pagination.TotalCount {
		page.Next = strconv.Itoa(next)
	}
	return page, nil
}

// Trending implements Provider.
func (g *Giphy) Trending(ctx context.Context, pos string, limit int) (Page, error) {
	return g.list(ctx, "/v1/gifs/trending", url.Values{}, pos, limit)
}

// Search implements Provider.
func (g *Giphy) Search(ctx context.Context, query, pos string, limit int) (Page, error) {
	return g.list(ctx, "/v1/gifs/search", url.Values{"q": {query}}, pos, limit)
}

// Lookup implements Provider.
func (g *Giphy) Lookup(ctx context.Context, id string) (Item, error) {
	if !ValidID(id) {
		return Item{}, ErrNotFound
	}
	q := url.Values{"api_key": {g.apiKey}}
	body, _, err := g.client.Get(ctx, g.base+"/v1/gifs/"+id+"?"+q.Encode(), "application/json", MaxAPIBodyBytes)
	if err != nil {
		return Item{}, err
	}
	var one struct {
		Data giphyGIF `json:"data"`
	}
	if err := json.Unmarshal(body, &one); err != nil {
		return Item{}, ErrUpstream
	}
	it, ok := g.item(one.Data)
	if !ok {
		return Item{}, ErrNotFound
	}
	return it, nil
}
