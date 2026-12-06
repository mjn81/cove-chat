package main

import (
	"context"
	"encoding/base64"
	"sync"
	"time"

	"cove/desktop/internal/linkpreview"
)

// LinkPreviewResult is what FetchLinkPreview hands the web UI. Image is the picture as base64 (at most 1 MiB
// before encoding); the UI shrinks it and sends it encrypted with the message.
type LinkPreviewResult struct {
	URL         string `json:"url"`
	SiteName    string `json:"site_name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageMime   string `json:"image_mime"`
	Image       string `json:"image"`
}

var (
	previewFetcherOnce sync.Once
	previewFetcher     *linkpreview.Fetcher
	previewSlots       = make(chan struct{}, 4) // at most four pages are fetched at once
)

// FetchLinkPreview fetches a page ON THIS DEVICE (never through the Cove server, which therefore never learns the
// link) and returns its title, description, site name and picture. The limits are fixed in internal/linkpreview:
// http/https only, 1 MiB, 5 s, 3 redirects, no cookies, a generic User-Agent, and no private, loopback, link-local
// or metadata addresses (checked on the connected IP, on every hop). An error means "no preview".
func (a *App) FetchLinkPreview(rawURL string) (*LinkPreviewResult, error) {
	previewFetcherOnce.Do(func() { previewFetcher = linkpreview.New(linkpreview.Options{}) })
	return fetchPreview(previewFetcher, rawURL)
}

func fetchPreview(f *linkpreview.Fetcher, rawURL string) (*LinkPreviewResult, error) {
	select {
	case previewSlots <- struct{}{}:
		defer func() { <-previewSlots }()
	case <-time.After(linkpreview.Timeout):
		return nil, context.DeadlineExceeded
	}
	res, err := f.Fetch(context.Background(), rawURL)
	if err != nil {
		return nil, err
	}
	out := &LinkPreviewResult{
		URL: res.URL, SiteName: res.SiteName, Title: res.Title, Description: res.Description, ImageMime: res.ImageMime,
	}
	if len(res.Image) > 0 {
		out.Image = base64.StdEncoding.EncodeToString(res.Image)
	}
	return out, nil
}
