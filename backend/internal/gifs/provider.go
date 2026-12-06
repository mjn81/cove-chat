package gifs

import (
	"context"
	"regexp"
)

// Item is one GIF as the provider describes it. URLs are provider URLs and never leave the server: clients get the
// opaque ID and fetch bytes through the proxy.
type Item struct {
	ID    string
	Title string
	// Width and Height are the dimensions of the full rendition.
	Width, Height int
	// PreviewURL is a small animated rendition (WebP when the provider has one) for the picker grid.
	PreviewURL string
	// FullURL is the GIF sent as an attachment; FullSize is its size in bytes when the provider says (0 = unknown).
	FullURL  string
	FullSize int
}

// Page is one page of results. Next is an opaque cursor for the following page, empty at the end.
type Page struct {
	Items []Item
	Next  string
}

// Provider is the small surface a GIF source must implement. Everything it fetches goes through the Client it is
// given, which enforces the host allow-list and the address checks.
type Provider interface {
	// Name is the provider id used in config and advertised to clients ("giphy").
	Name() string
	// Attribution is the credit line the provider's terms require next to its content.
	Attribution() string
	// Hosts lists the provider's API and media domains: the only hosts the proxy will ever contact.
	Hosts() HostPolicy
	Trending(ctx context.Context, pos string, limit int) (Page, error)
	Search(ctx context.Context, query, pos string, limit int) (Page, error)
	// Lookup returns one GIF by id (used when a media request outlives the cached listing).
	Lookup(ctx context.Context, id string) (Item, error)
}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// ValidID reports whether id looks like a provider GIF id. Ids are interpolated into provider paths, so nothing
// else gets through.
func ValidID(id string) bool { return idPattern.MatchString(id) }
