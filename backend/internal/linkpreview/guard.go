// KEEP backend/internal/linkpreview AND client-desktop/internal/linkpreview IDENTICAL. The desktop app is a separate
// Go module and cannot import backend/internal, so it carries a verbatim copy; CI (scripts/check-linkpreview-sync.sh)
// fails when the two differ, so an SSRF fix cannot reach only one of them. Edit one, then copy the files to the other.

// Package linkpreview fetches a web page on someone's behalf and extracts its OpenGraph / Twitter card / title
// metadata. It is deliberately self-contained (standard library plus golang.org/x/net/html) because the desktop
// client carries a verbatim copy of it: keep client-desktop/internal/linkpreview in step.
//
// Every fetch is hostile-input territory: the URL and the page come from strangers. The limits are fixed here:
// http/https only, at most 1 MiB read, 5 s overall, at most 3 redirects (each hop re-validated), no cookies, no
// proxy, a generic User-Agent, and no connection to private, loopback, link-local, multicast or metadata addresses.
// The address check runs at dial time on the very IP being connected to, so DNS rebinding cannot swap it.
package linkpreview

import (
	"errors"
	"net"
	"net/netip"
	"syscall"
)

// ErrBlockedAddress is returned when a URL resolves to an address that must not be contacted.
var ErrBlockedAddress = errors.New("linkpreview: address is not allowed")

var blockedPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"), // NAT64: would embed an IPv4 address
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("fc00::/7"),
}

// BlockedIP reports whether ip is loopback, private, link-local (which covers the 169.254.169.254 metadata
// address), unspecified, multicast, reserved or otherwise not a public unicast address. IPv4-mapped IPv6 addresses
// are judged by the IPv4 address inside.
func BlockedIP(ip net.IP) bool {
	addr, ok := netip.AddrFromSlice(ip)
	if !ok {
		return true
	}
	addr = addr.Unmap().WithZone("")
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
		addr.IsInterfaceLocalMulticast() || addr.IsMulticast() || addr.IsUnspecified() || !addr.IsGlobalUnicast() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// dialControl is a net.Dialer Control hook: it runs after name resolution with the literal address about to be
// connected, so it cannot be bypassed by DNS tricks.
func dialControl(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	if BlockedIP(net.ParseIP(host)) {
		return ErrBlockedAddress
	}
	return nil
}
