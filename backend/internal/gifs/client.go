// Package gifs implements the optional GIF search feature: a small Provider interface (one implementation, GIPHY), an
// SSRF-safe HTTP client that only talks to the provider's own hosts, and a Service that proxies search, trending and
// the media itself so clients never contact the provider and the provider never sees a user's IP address.
//
// The package never logs queries, URLs or the API key. The API key travels in the query string of provider requests
// (that is how GIPHY authenticates), so every error leaving this package is scrubbed: net/http's *url.Error would
// otherwise carry the full URL, key included.
package gifs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"

	"cove/backend/internal/linkpreview"
)

// Fixed limits.
const (
	// RequestTimeout bounds one provider request, headers and body.
	RequestTimeout = 8 * time.Second
	// MaxAPIBodyBytes bounds a JSON answer from the provider.
	MaxAPIBodyBytes = 2 << 20
	// MaxMediaBytes bounds one proxied GIF/WebP. GIPHY's 200 px wide renditions are typically 0.1 to 1 MiB.
	MaxMediaBytes = 4 << 20
	userAgent     = "CoveGifProxy/1.0"
)

// Errors a caller can tell apart.
var (
	ErrHostNotAllowed = errors.New("gifs: host is not a provider media host")
	ErrBlocked        = errors.New("gifs: address is not allowed")
	ErrUpstream       = errors.New("gifs: provider request failed")
	ErrTooLarge       = errors.New("gifs: media is too large")
	ErrBadMedia       = errors.New("gifs: provider returned something that is not an image")
	ErrNotFound       = errors.New("gifs: not found")
)

// HostPolicy decides which hosts the proxy may contact.
type HostPolicy struct {
	// Suffixes are provider domains; "giphy.com" allows giphy.com and any subdomain such as media2.giphy.com.
	Suffixes []string
	// Exact are literal host names (host only, no port) allowed as-is. Used for the dev mock provider.
	Exact []string
}

// Allows reports whether host (no port) is on the list.
func (p HostPolicy) Allows(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "" {
		return false
	}
	for _, e := range p.Exact {
		if host == strings.ToLower(e) {
			return true
		}
	}
	for _, s := range p.Suffixes {
		s = strings.ToLower(s)
		if host == s || strings.HasSuffix(host, "."+s) {
			return true
		}
	}
	return false
}

// ClientOptions tune a Client.
type ClientOptions struct {
	Hosts HostPolicy
	// AllowLoopback lets the client connect to loopback addresses (and only those: private, link-local and the rest
	// stay blocked). Set only from the explicit dev switch in the config, for the local mock provider.
	AllowLoopback bool
	// LookupIP replaces DNS resolution (tests).
	LookupIP func(ctx context.Context, host string) ([]net.IP, error)
}

// Client is an HTTP client that refuses everything except GET requests to allowed hosts, checks the connected IP at
// dial time and never follows redirects.
type Client struct {
	hc    *http.Client
	hosts HostPolicy
}

func blockedForClient(ip net.IP, allowLoopback bool) bool {
	if allowLoopback && ip.IsLoopback() {
		return false
	}
	return linkpreview.BlockedIP(ip)
}

// NewClient builds the guarded client.
func NewClient(opts ClientOptions) *Client {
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
	dialer := &net.Dialer{
		Timeout: RequestTimeout,
		// Second line of defence: runs on the literal address being connected, after resolution.
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if blockedForClient(net.ParseIP(host), opts.AllowLoopback) {
				return ErrBlocked
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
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
			lastErr := ErrBlocked
			for _, ip := range ips {
				if blockedForClient(ip, opts.AllowLoopback) {
					lastErr = ErrBlocked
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
		TLSHandshakeTimeout:    RequestTimeout,
		ResponseHeaderTimeout:  RequestTimeout,
		MaxResponseHeaderBytes: 64 << 10,
	}
	return &Client{
		hosts: opts.Hosts,
		hc: &http.Client{
			Transport:     transport,
			Timeout:       RequestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// CheckURL validates a URL the provider handed us or we are about to call: http(s), no credentials, allowed host.
func (c *Client) CheckURL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Hostname() == "" {
		return nil, ErrHostNotAllowed
	}
	if !c.hosts.Allows(u.Hostname()) {
		return nil, ErrHostNotAllowed
	}
	return u, nil
}

// Get performs one GET and returns the body, read up to limit bytes (ErrTooLarge beyond), plus the response
// Content-Type. Non-2xx answers, redirects included, are ErrUpstream (ErrNotFound for 404). Errors never contain
// the URL.
func (c *Client) Get(ctx context.Context, raw, accept string, limit int64) ([]byte, string, error) {
	u, err := c.CheckURL(raw)
	if err != nil {
		return nil, "", err
	}
	ctx, cancel := context.WithTimeout(ctx, RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, "", ErrUpstream
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)
	resp, err := c.hc.Do(req)
	if err != nil {
		if errors.Is(err, ErrBlocked) {
			return nil, "", ErrBlocked
		}
		return nil, "", ErrUpstream // drops *url.Error, which would carry the API key
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return nil, "", ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return nil, "", ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", ErrUpstream
	}
	if int64(len(data)) > limit {
		return nil, "", ErrTooLarge
	}
	return data, resp.Header.Get("Content-Type"), nil
}
