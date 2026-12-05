package federation

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// Requests to other servers go to host names that other people choose, so the client here is the guard against
// server-side request forgery: HTTPS only, no proxy, no redirects, and the address actually being dialled (after DNS
// resolution, so rebinding does not help) must be a public one.

var errBlockedAddress = errors.New("federation: the address is not allowed (private, loopback or reserved)")

// neverAllowed are ranges no setting opens: they reach this host, its link, cloud metadata services, or embed an
// IPv4 address that would slip past the checks.
var neverAllowed = prefixes(
	"0.0.0.0/8", "192.0.0.0/24", "192.0.2.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4",
	"::/96", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/32", "2001:db8::/32", "2002::/16", "fec0::/10",
	"fd00:ec2::254/128", "100.100.100.200/32",
)

// carrierGradeNAT is private space that netip does not report as private.
var carrierGradeNAT = netip.MustParsePrefix("100.64.0.0/10")

func prefixes(list ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(list))
	for i, s := range list {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// blockedAddress reports whether ip must not be connected to. allowPrivate opens private networks (RFC 1918, ULA,
// carrier-grade NAT) and nothing else.
func blockedAddress(ip netip.Addr, allowPrivate bool) bool {
	if !ip.IsValid() || ip.Zone() != "" {
		return true
	}
	ip = ip.Unmap()
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() {
		return true
	}
	for _, p := range neverAllowed {
		if p.Contains(ip) {
			return true
		}
	}
	if ip.IsPrivate() || carrierGradeNAT.Contains(ip) {
		return !allowPrivate
	}
	return false
}

// dialControl refuses a connection to a blocked address just before it is made.
func dialControl(allowPrivate bool) func(network, address string, c syscall.RawConn) error {
	return func(_, address string, _ syscall.RawConn) error {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return errBlockedAddress
		}
		ip, err := netip.ParseAddr(host)
		if err != nil || blockedAddress(ip, allowPrivate) {
			return errBlockedAddress
		}
		return nil
	}
}

// Options tune the outgoing connections. Apart from ClientCert they are hooks for tests: production always uses the
// guarded dialer and the system's certificate roots, and there is no configuration that changes that.
type Options struct {
	// ClientCert, when set, is presented to a peer that asks for a TLS client certificate (mutual TLS).
	ClientCert *tls.Certificate
	// Dial replaces the guarded dialer.
	Dial func(ctx context.Context, network, address string) (net.Conn, error)
	// RootCAs replaces the system roots.
	RootCAs *x509.CertPool
	// RetryMin and RetryMax bound the delivery back-off.
	RetryMin, RetryMax time.Duration
	// Now replaces the clock used for signing.
	Now func() time.Time
}

func newHTTPClient(allowPrivate bool, o Options) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: dialControl(allowPrivate)}
	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            dialer.DialContext,
		ForceAttemptHTTP2:      true,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: o.RootCAs},
		TLSHandshakeTimeout:    10 * time.Second,
		ResponseHeaderTimeout:  30 * time.Second,
		MaxResponseHeaderBytes: 16 << 10,
		MaxIdleConnsPerHost:    4,
		IdleConnTimeout:        60 * time.Second,
	}
	if o.Dial != nil {
		transport.DialContext = o.Dial
	}
	if o.ClientCert != nil {
		transport.TLSClientConfig.Certificates = []tls.Certificate{*o.ClientCert}
	}
	return &http.Client{
		Transport: transport,
		// A redirect is never followed, to the same host or another.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
