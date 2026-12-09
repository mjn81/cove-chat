package config

import (
	"fmt"
	"net/url"
)

// MarketplaceDefaultURL is the official catalog of ready-made bots (docs/marketplace.md).
const MarketplaceDefaultURL = "https://covechat.dev/marketplace/v1/catalog.json"

// MarketplaceConfig controls the Bot Marketplace: where server admins find ready-made bots and whether the catalog must
// be signed. Every key is editable from the admin panel and applied live; the address and signature settings are
// owner-only because they decide what the server accepts as a catalog.
type MarketplaceConfig struct {
	// Enabled switches the marketplace (browsing, installing and running its bots) on or off.
	Enabled bool `toml:"enabled"`
	// URL is the catalog document. A detached signature is expected next to it at URL + ".sig".
	URL string `toml:"url"`
	// RequireSignature refuses a catalog that is not signed with the key in PublicKey.
	RequireSignature bool `toml:"require_signature"`
	// PublicKey is the ed25519 public key (raw, base64) the catalog signature is checked against. Run
	// scripts/sign-marketplace.mjs to sign a catalog with the matching private key.
	PublicKey string `toml:"public_key"`
}

// DefaultMarketplace is on, points at the official catalog and does not require a signature until a key is configured.
func DefaultMarketplace() MarketplaceConfig {
	return MarketplaceConfig{Enabled: true, URL: MarketplaceDefaultURL}
}

// ValidateMarketplace rejects an address that is not an http(s) URL.
func ValidateMarketplace(m MarketplaceConfig) error {
	u, err := url.Parse(m.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return fmt.Errorf("config: marketplace.url must be an http or https address")
	}
	return nil
}
