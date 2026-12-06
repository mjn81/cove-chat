package linkpreview

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Fixed limits (see the package comment).
const (
	MaxBodyBytes    = 1 << 20
	MaxImageBytes   = 1 << 20
	Timeout         = 5 * time.Second
	MaxRedirects    = 3
	UserAgent       = "Mozilla/5.0 (compatible; CoveLinkPreview/1.0)"
	maxURLLength    = 2048
	maxTitleRunes   = 200
	maxDescRunes    = 300
	maxSiteRunes    = 100
	maxURLFieldSize = 2048
)

// Errors a caller can tell apart.
var (
	ErrInvalidURL = errors.New("linkpreview: invalid url")
	ErrNotHTML    = errors.New("linkpreview: not an html page")
	ErrTooMany    = errors.New("linkpreview: too many redirects")
	ErrNoPreview  = errors.New("linkpreview: page has no preview data")
)

// Result is what a page said about itself. Image holds the raw bytes of the picture (at most MaxImageBytes), left
// to the caller to resize.
type Result struct {
	URL         string `json:"url"`
	SiteName    string `json:"site_name,omitempty"`
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	ImageMime   string `json:"image_mime,omitempty"`
	Image       []byte `json:"image,omitempty"`
}

// Options tune a Fetcher. The zero value is the production configuration.
type Options struct {
	// LookupIP replaces DNS resolution (tests); nil uses the system resolver.
	LookupIP func(ctx context.Context, host string) ([]net.IP, error)
	// UnsafeAllowPrivate switches the address check off. It exists so tests can talk to a 127.0.0.1 server and is
	// never set from configuration.
	UnsafeAllowPrivate bool
}

// Fetcher fetches and parses pages. It is safe for concurrent use.
type Fetcher struct {
	client *http.Client
}

// New builds a Fetcher.
func New(opts Options) *Fetcher {
	lookup := opts.LookupIP
	if lookup == nil {
		lookup = func(ctx context.Context, host string) ([]net.IP, error) {
			addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}
			ips := make([]net.IP, len(addrs))
			for i, a := range addrs {
				ips[i] = a.IP
			}
			return ips, nil
		}
	}
	dialer := &net.Dialer{Timeout: Timeout}
	if !opts.UnsafeAllowPrivate {
		dialer.Control = dialControl
	}
	transport := &http.Transport{
		Proxy:              nil,
		DisableKeepAlives:  true,
		DisableCompression: false,
		// Resolve here, once, and dial the literal IP: the connected address is the one that was checked.
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			var ips []net.IP
			if ip := net.ParseIP(host); ip != nil {
				ips = []net.IP{ip}
			} else if ips, err = lookup(ctx, host); err != nil {
				return nil, err
			}
			if len(ips) == 0 {
				return nil, fmt.Errorf("linkpreview: no address for %s", host)
			}
			var lastErr error
			for _, ip := range ips {
				if !opts.UnsafeAllowPrivate && BlockedIP(ip) {
					lastErr = ErrBlockedAddress
					continue
				}
				c, derr := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
				if derr == nil {
					return c, nil
				}
				lastErr = derr
			}
			return nil, lastErr
		},
		TLSHandshakeTimeout:    Timeout,
		ResponseHeaderTimeout:  Timeout,
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &Fetcher{client: &http.Client{
		Transport:     transport,
		Timeout:       Timeout,
		Jar:           nil, // no cookies
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// ValidateURL accepts only absolute http(s) URLs without credentials. It returns the parsed URL.
func ValidateURL(raw string) (*url.URL, error) {
	if raw == "" || len(raw) > maxURLLength {
		return nil, ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return nil, ErrInvalidURL
	}
	return u, nil
}

// get performs one GET, following up to MaxRedirects redirects by hand so that each hop is validated. It returns
// the final response (body still open) and the final URL.
func (f *Fetcher) get(ctx context.Context, start *url.URL, accept string) (*http.Response, *url.URL, error) {
	cur := start
	for hop := 0; ; hop++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, cur.String(), nil)
		if err != nil {
			return nil, nil, ErrInvalidURL
		}
		req.Header.Set("User-Agent", UserAgent)
		req.Header.Set("Accept", accept)
		resp, err := f.client.Do(req)
		if err != nil {
			return nil, nil, err
		}
		if resp.StatusCode >= 300 && resp.StatusCode < 400 && resp.Header.Get("Location") != "" {
			loc := resp.Header.Get("Location")
			_ = resp.Body.Close()
			if hop >= MaxRedirects {
				return nil, nil, ErrTooMany
			}
			next, perr := cur.Parse(loc)
			if perr != nil {
				return nil, nil, ErrInvalidURL
			}
			if _, verr := ValidateURL(next.String()); verr != nil {
				return nil, nil, ErrInvalidURL
			}
			cur = next
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			_ = resp.Body.Close()
			return nil, nil, fmt.Errorf("linkpreview: status %d", resp.StatusCode)
		}
		return resp, cur, nil
	}
}

// Fetch returns the preview of rawURL, including the page image when it has one and it is usable.
func (f *Fetcher) Fetch(ctx context.Context, rawURL string) (*Result, error) {
	start, err := ValidateURL(rawURL)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()

	resp, final, err := f.get(ctx, start, "text/html,application/xhtml+xml")
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mt != "text/html" && mt != "application/xhtml+xml" {
		return nil, ErrNotHTML
	}
	meta := ParseHead(io.LimitReader(resp.Body, MaxBodyBytes))
	res := &Result{
		URL:         canonicalURL(final, meta.CanonicalURL),
		SiteName:    truncate(meta.SiteName, maxSiteRunes),
		Title:       truncate(meta.Title, maxTitleRunes),
		Description: truncate(meta.Description, maxDescRunes),
	}
	if res.Title == "" && res.Description == "" && res.SiteName == "" {
		return nil, ErrNoPreview
	}
	if res.SiteName == "" {
		res.SiteName = strings.TrimPrefix(strings.ToLower(final.Hostname()), "www.")
	}
	if meta.Image != "" {
		if imgURL, perr := final.Parse(meta.Image); perr == nil {
			if _, verr := ValidateURL(imgURL.String()); verr == nil {
				res.ImageMime, res.Image = f.fetchImage(ctx, imgURL)
			}
		}
	}
	return res, nil
}

// fetchImage downloads an image through the same guarded path. Any problem just means "no image".
func (f *Fetcher) fetchImage(ctx context.Context, u *url.URL) (string, []byte) {
	resp, _, err := f.get(ctx, u, "image/jpeg,image/png,image/webp,image/gif")
	if err != nil {
		return "", nil
	}
	defer func() { _ = resp.Body.Close() }()
	mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	switch mt {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return "", nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxImageBytes+1))
	if err != nil || len(data) > MaxImageBytes || len(data) == 0 {
		return "", nil
	}
	return mt, data
}

// canonicalURL prefers the page's og:url only when it is http(s) on the same host (ignoring a leading "www.");
// anything else could let a page claim to be another site.
func canonicalURL(final *url.URL, claimed string) string {
	if claimed != "" && len(claimed) <= maxURLFieldSize {
		if c, err := final.Parse(claimed); err == nil {
			if _, verr := ValidateURL(c.String()); verr == nil && sameHost(c, final) {
				return c.String()
			}
		}
	}
	return final.String()
}

func sameHost(a, b *url.URL) bool {
	norm := func(u *url.URL) string { return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") }
	return norm(a) == norm(b)
}

func truncate(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
