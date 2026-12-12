package botpkg

import (
	"strings"

	"golang.org/x/net/publicsuffix"
)

// WildcardPrefix starts a network.allow entry that stands for every subdomain of a domain ("*.googleusercontent.com").
const WildcardPrefix = "*."

// ValidAllowHost reports why h cannot be a network.allow entry, or "" when it can. An entry is a lower case host
// name, or WildcardPrefix followed by a registered domain (or a subdomain of one). A bare "*", a wildcard over a
// public suffix ("*.com", "*.co.uk", "*.github.io") and wildcards in other places are refused: a wildcard may widen
// a bot's reach inside one owner's domain, never across the public internet.
func ValidAllowHost(h string) string {
	base, wild := strings.CutPrefix(h, WildcardPrefix)
	if len(h) > 253 || !hostRe.MatchString(base) {
		return "is not a host name (lower case, no port, no IP address; a leading \"*.\" is allowed)"
	}
	if wild {
		if _, err := publicsuffix.EffectiveTLDPlusOne(base); err != nil {
			return "is a wildcard over a public suffix, which is never allowed"
		}
	}
	return ""
}

// MatchHost reports whether host (lower case, no trailing dot, no port) is covered by one network.allow entry. A
// wildcard entry covers every subdomain of its domain and not the domain itself.
func MatchHost(entry, host string) bool {
	if suffix, wild := strings.CutPrefix(entry, WildcardPrefix); wild {
		return len(host) > len(suffix)+1 && strings.HasSuffix(host, "."+suffix)
	}
	return entry == host
}

// HostAllowed reports whether any entry of allow covers host.
func HostAllowed(allow []string, host string) bool {
	for _, a := range allow {
		if MatchHost(a, host) {
			return true
		}
	}
	return false
}
