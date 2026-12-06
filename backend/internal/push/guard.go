package push

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"time"

	"cove/backend/internal/linkpreview"
)

// Subscription endpoints are URLs chosen by the client that the server will POST to, which is a textbook SSRF
// vector. Two layers protect against it:
//
//  1. ValidateEndpoint rejects a URL that is not https, carries credentials, or names a loopback / private /
//     link-local / metadata address or a local-looking host name, when the subscription is registered.
//  2. The HTTP client used for delivery refuses to connect to such an address at dial time, on the literal IP it is
//     about to connect to (the address check shared with the link preview fetcher, linkpreview.BlockedIP), so a
//     DNS name that later resolves to an internal address, or a rebinding trick, is still stopped. Redirects are
//     never followed.
//
// Self-hosters who run their push distributor (ntfy, NextPush) on the same network can lift both with
// [push] allow_private_endpoints = true.

// MaxEndpointLength bounds a stored endpoint URL.
const MaxEndpointLength = 2048

// ErrBadEndpoint is returned for an endpoint URL that must not be used.
var ErrBadEndpoint = errors.New("push: endpoint is not allowed")

// ValidateEndpoint checks a client-supplied endpoint URL and returns it unchanged when it is acceptable.
func ValidateEndpoint(raw string, allowPrivate bool) (string, error) {
	if raw == "" || len(raw) > MaxEndpointLength {
		return "", fmt.Errorf("%w: bad length", ErrBadEndpoint)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "", fmt.Errorf("%w: not a URL", ErrBadEndpoint)
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !allowPrivate {
			return "", fmt.Errorf("%w: https is required", ErrBadEndpoint)
		}
	default:
		return "", fmt.Errorf("%w: https is required", ErrBadEndpoint)
	}
	if u.User != nil {
		return "", fmt.Errorf("%w: credentials in the URL", ErrBadEndpoint)
	}
	if allowPrivate {
		return raw, nil
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".localdomain") {
		return "", fmt.Errorf("%w: local host name", ErrBadEndpoint)
	}
	if addr, perr := netip.ParseAddr(strings.Trim(host, "[]")); perr == nil {
		if linkpreview.BlockedIP(net.IP(addr.AsSlice())) {
			return "", fmt.Errorf("%w: address is not public", ErrBadEndpoint)
		}
	}
	return raw, nil
}

const (
	deliverTimeout = 10 * time.Second
	maxResponse    = 4 << 10
)

// newHTTPClient builds the client that delivers pushes. Unless allowPrivate is set it refuses to connect to a
// non-public address, checked at dial time. lookup replaces DNS resolution (tests).
func newHTTPClient(allowPrivate bool, lookup func(ctx context.Context, host string) ([]net.IP, error)) *http.Client {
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
	dialer := &net.Dialer{Timeout: deliverTimeout}
	if !allowPrivate {
		dialer.Control = func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if linkpreview.BlockedIP(net.ParseIP(host)) {
				return linkpreview.ErrBlockedAddress
			}
			return nil
		}
	}
	transport := &http.Transport{
		Proxy:             nil,
		DisableKeepAlives: true,
		// Resolve here and dial the literal IP, so the address that was checked is the address connected to.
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
				return nil, errors.New("push: no address for host")
			}
			var lastErr error
			for _, ip := range ips {
				if !allowPrivate && linkpreview.BlockedIP(ip) {
					lastErr = linkpreview.ErrBlockedAddress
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
		TLSHandshakeTimeout:    deliverTimeout,
		ResponseHeaderTimeout:  deliverTimeout,
		MaxResponseHeaderBytes: 16 << 10,
	}
	return &http.Client{
		Transport:     transport,
		Timeout:       deliverTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
