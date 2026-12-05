package config

import (
	"crypto/tls"
	"path/filepath"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Federation policies (federation.mode).
const (
	FederationAllowlist = "allowlist" // only the domains in allow may federate (default)
	FederationOpen      = "open"      // any domain not in deny may federate
)

// maxFederationDomains bounds the allow and deny lists.
const maxFederationDomains = 1000

// FederationConfig lets users of this server talk to users of other Cove servers (see the federation docs). It is off
// by default, and while it is off the server publishes no key, serves no federation route and contacts no other server.
type FederationConfig struct {
	Enabled bool `toml:"enabled"`
	// Mode is "allowlist" (default) or "open". Editable from the admin panel by the owner and applied live.
	Mode string `toml:"mode"`
	// Allow lists the domains that may federate in "allowlist" mode. A subdomain must be listed on its own.
	Allow []string `toml:"allow"`
	// Deny lists domains that may never federate, in either mode.
	Deny []string `toml:"deny"`
	// Domain is the name other servers know this one by (the part after "@" in an address); default server.domain.
	// Changing it after other servers have talked to this one breaks those conversations.
	Domain string `toml:"domain"`
	// APIURL is the https URL other servers reach this one at; default https://<domain>. Its host must be the domain
	// or a subdomain of it.
	APIURL string `toml:"api_url"`
	// AllowPrivateNetworks lets peers resolve to private (RFC 1918, ULA, CGNAT) addresses, for servers inside one
	// institution's network. Loopback and link-local addresses stay refused. File only.
	AllowPrivateNetworks bool `toml:"allow_private_networks"`
	// ClientCertFile and ClientKeyFile (PEM, relative to config.toml) are presented to peers whose proxy requires a
	// TLS client certificate. Optional; requests are signed either way. Both or neither.
	ClientCertFile string `toml:"client_cert_file"`
	ClientKeyFile  string `toml:"client_key_file"`
}

// DefaultFederation is the safe default: off, and allowlist-only once switched on.
func DefaultFederation() FederationConfig {
	return FederationConfig{Mode: FederationAllowlist, Allow: []string{}, Deny: []string{}}
}

// FederationDomain is the name this server uses towards other servers.
func (c *Config) FederationDomain() string {
	if d := strings.TrimSpace(c.Federation.Domain); d != "" {
		return strings.ToLower(d)
	}
	return strings.ToLower(strings.TrimSpace(c.Server.Domain))
}

// FederationAPIURL is where other servers send their requests.
func (c *Config) FederationAPIURL() string {
	if u := strings.TrimRight(strings.TrimSpace(c.Federation.APIURL), "/"); u != "" {
		return u
	}
	return "https://" + c.FederationDomain()
}

// ValidFederationDomain reports whether d can name a federating server: a lowercase ASCII (or punycode) DNS name with
// at least one dot. IP addresses, ports and localhost names are not accepted.
func ValidFederationDomain(d string) bool {
	if len(d) == 0 || len(d) > 253 || net.ParseIP(d) != nil {
		return false
	}
	labels := strings.Split(d, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if len(l) == 0 || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for i := 0; i < len(l); i++ {
			c := l[i]
			if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
				return false
			}
		}
	}
	last := labels[len(labels)-1]
	// A numeric top label is how "10.1" and friends are read as IPv4 addresses.
	if strings.Trim(last, "0123456789") == "" || last == "localhost" {
		return false
	}
	return true
}

// ValidFederationAPIURL reports whether raw is an https origin on domain or one of its subdomains.
func ValidFederationAPIURL(raw, domain string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("must be an https URL without path, query or user")
	}
	host := strings.ToLower(u.Hostname())
	if host != domain && !strings.HasSuffix(host, "."+domain) {
		return fmt.Errorf("host %q must be %q or a subdomain of it", host, domain)
	}
	if !ValidFederationDomain(host) {
		return fmt.Errorf("host %q is not a valid domain name", host)
	}
	return nil
}

// validateDomainList checks one allow or deny list.
func validateDomainList(key string, list []string) error {
	if len(list) > maxFederationDomains {
		return fmt.Errorf("config: %s has more than %d entries", key, maxFederationDomains)
	}
	for _, d := range list {
		if !ValidFederationDomain(d) {
			return fmt.Errorf("config: %s entry %q is not a domain name (lowercase, no scheme or port)", key, d)
		}
	}
	return nil
}

// validateFederation checks the [federation] table. The domain is only checked while federation is on, so a server
// that never federates can keep any server.domain.
func (c *Config) validateFederation() error {
	f := c.Federation
	switch f.Mode {
	case FederationAllowlist, FederationOpen:
	default:
		return fmt.Errorf("config: federation.mode must be %q or %q, got %q", FederationAllowlist, FederationOpen, f.Mode)
	}
	if err := validateDomainList("federation.allow", f.Allow); err != nil {
		return err
	}
	if err := validateDomainList("federation.deny", f.Deny); err != nil {
		return err
	}
	if (f.ClientCertFile == "") != (f.ClientKeyFile == "") {
		return fmt.Errorf("config: federation.client_cert_file and federation.client_key_file must be set together")
	}
	if !f.Enabled {
		return nil
	}
	domain := c.FederationDomain()
	if !ValidFederationDomain(domain) {
		return fmt.Errorf("config: federation needs a public domain name: %q cannot be used (set federation.domain or server.domain)", domain)
	}
	if err := ValidFederationAPIURL(c.FederationAPIURL(), domain); err != nil {
		return fmt.Errorf("config: federation.api_url: %w", err)
	}
	return nil
}

// CheckFederationChange validates the federation settings as they would be after applying changes on top of current,
// so the panel cannot save a combination that stops the server from starting.
func CheckFederationChange(current *Config, changes []ValidatedChange) error {
	next := *current
	touched := false
	for _, c := range changes {
		switch c.Setting.Key {
		case "federation.enabled":
			next.Federation.Enabled, touched = c.Value.(bool), true
		case "federation.mode":
			next.Federation.Mode, touched = c.Value.(string), true
		case "federation.allow":
			next.Federation.Allow, touched = c.Value.([]string), true
		case "federation.deny":
			next.Federation.Deny, touched = c.Value.([]string), true
		case "server.domain":
			next.Server.Domain, touched = c.Value.(string), true
		}
	}
	if !touched {
		return nil
	}
	return next.validateFederation()
}

// coerceDomains accepts a JSON array (or []string) of domain names. Entries are lowercased and trimmed; duplicates
// and empty entries are dropped.
func coerceDomains(v any) (any, error) {
	var raw []any
	switch x := v.(type) {
	case []string:
		for _, e := range x {
			raw = append(raw, e)
		}
	case []any:
		raw = x
	default:
		return nil, fmt.Errorf("must be a list of domain names")
	}
	if len(raw) > maxFederationDomains {
		return nil, fmt.Errorf("has more than %d entries", maxFederationDomains)
	}
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, e := range raw {
		str, ok := e.(string)
		if !ok {
			return nil, fmt.Errorf("must be a list of domain names")
		}
		str = strings.ToLower(strings.TrimSpace(str))
		if str == "" || seen[str] {
			continue
		}
		if !ValidFederationDomain(str) {
			return nil, fmt.Errorf("%q is not a domain name", str)
		}
		seen[str] = true
		out = append(out, str)
	}
	return out, nil
}

// ClientCertificate loads the certificate this server presents to peers, or nil when none is configured.
func (f FederationConfig) ClientCertificate(configPath string) (*tls.Certificate, error) {
	if f.ClientCertFile == "" {
		return nil, nil
	}
	resolve := func(file string) string {
		if filepath.IsAbs(file) {
			return file
		}
		return filepath.Join(filepath.Dir(configPath), file)
	}
	cert, err := tls.LoadX509KeyPair(resolve(f.ClientCertFile), resolve(f.ClientKeyFile))
	if err != nil {
		return nil, fmt.Errorf("config: federation client certificate: %w", err)
	}
	return &cert, nil
}
