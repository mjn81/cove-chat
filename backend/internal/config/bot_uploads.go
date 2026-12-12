package config

import "fmt"

// BotUploadsConfig is the policy for uploaded bot packages (docs/design/bot-packages.md). A package asks
// for resource limits in its manifest; the server grants min(asked, Max*), and Default* when the package does not ask.
type BotUploadsConfig struct {
	// Enabled switches uploading, installing and running uploaded bots on or off.
	Enabled bool `toml:"enabled"`
	// CodeEnabled lets the server owner install packages that carry code (bot.wasm). Plain admins can never install
	// code, whatever this says; it is the owner's own switch for it.
	CodeEnabled bool `toml:"code_enabled"`
	// MaxPackageMB is the largest .covebot file accepted.
	MaxPackageMB int `toml:"max_package_mb"`
	// MaxInstalled caps how many uploaded bots one server runs.
	MaxInstalled int `toml:"max_installed"`
	// RequireSignature refuses packages without a valid signature by PublicKey. Owner only.
	RequireSignature bool `toml:"require_signature"`
	// PublicKey is the ed25519 public key (base64) package signatures are checked against. Owner only.
	PublicKey string `toml:"public_key"`

	// DefaultCallMS and MaxCallMS are the time one event may spend running the bot's own code. Time spent waiting
	// for an http_fetch answer does not count; MaxEventWallSec bounds the whole event.
	DefaultCallMS          int `toml:"default_call_ms"`
	MaxCallMS              int `toml:"max_call_ms"`
	DefaultMemoryMB        int `toml:"default_memory_mb"`
	MaxMemoryMB            int `toml:"max_memory_mb"`
	DefaultCallsPerMinute  int `toml:"default_calls_per_minute"`
	MaxCallsPerMinute      int `toml:"max_calls_per_minute"`
	DefaultCPUSecPerMinute int `toml:"default_cpu_sec_per_minute"`
	MaxCPUSecPerMinute     int `toml:"max_cpu_sec_per_minute"`
	DefaultStorageKB       int `toml:"default_storage_kb"`
	MaxStorageKB           int `toml:"max_storage_kb"`

	// DefaultHTTPPerMinute and MaxHTTPPerMinute are the http_fetch calls a bot may make a minute.
	DefaultHTTPPerMinute int `toml:"default_http_per_minute"`
	MaxHTTPPerMinute     int `toml:"max_http_per_minute"`
	// FetchTimeoutSec is the longest one http_fetch may take (connecting, waiting and reading the answer).
	FetchTimeoutSec int `toml:"fetch_timeout_sec"`
	// MaxFetchResponseMB and MaxFetchRequestMB cap the body an http_fetch may read and send.
	MaxFetchResponseMB int `toml:"max_fetch_response_mb"`
	MaxFetchRequestMB  int `toml:"max_fetch_request_mb"`
	// MaxEventWallSec is the most one event may take from start to end, network waits included. call_ms only counts
	// the time the bot's own code runs; this stops a bot that waits for ever.
	MaxEventWallSec int `toml:"max_event_wall_sec"`
	// CrashLimit crashes within CrashWindowMin minutes switch a bot off.
	CrashLimit     int `toml:"crash_limit"`
	CrashWindowMin int `toml:"crash_window_min"`
}

// DefaultBotUploads is on for admins (rules) and for the owner (code), with limits that fit a bot that calls an AI
// service: long answers to wait for, large pages and documents to read.
func DefaultBotUploads() BotUploadsConfig {
	return BotUploadsConfig{
		Enabled: true, CodeEnabled: true, MaxPackageMB: 32, MaxInstalled: 20,
		DefaultCallMS: 1000, MaxCallMS: 60000,
		DefaultMemoryMB: 32, MaxMemoryMB: 256,
		DefaultCallsPerMinute: 120, MaxCallsPerMinute: 600,
		DefaultCPUSecPerMinute: 10, MaxCPUSecPerMinute: 60,
		DefaultStorageKB: 1024, MaxStorageKB: 51200,
		DefaultHTTPPerMinute: 60, MaxHTTPPerMinute: 600,
		FetchTimeoutSec: 60, MaxFetchResponseMB: 25, MaxFetchRequestMB: 10,
		MaxEventWallSec: 120, CrashLimit: 5, CrashWindowMin: 10,
	}
}

// ValidateBotUploads rejects out-of-range limits and defaults above their maximum.
func ValidateBotUploads(u BotUploadsConfig) error {
	type lim struct {
		name     string
		def, max int
		lo, hi   int
	}
	for _, l := range []lim{
		{"call_ms", u.DefaultCallMS, u.MaxCallMS, 50, 60000},
		{"memory_mb", u.DefaultMemoryMB, u.MaxMemoryMB, 8, 1024},
		{"calls_per_minute", u.DefaultCallsPerMinute, u.MaxCallsPerMinute, 1, 6000},
		{"cpu_sec_per_minute", u.DefaultCPUSecPerMinute, u.MaxCPUSecPerMinute, 1, 60},
		{"storage_kb", u.DefaultStorageKB, u.MaxStorageKB, 16, 102400},
		{"http_per_minute", u.DefaultHTTPPerMinute, u.MaxHTTPPerMinute, 1, 600},
	} {
		if l.def < l.lo || l.max > l.hi || l.def > l.max {
			return fmt.Errorf("config: bots.uploads default_%s and max_%s must be %d..%d with the default not above the maximum", l.name, l.name, l.lo, l.hi)
		}
	}
	for _, r := range []struct {
		name   string
		v      int
		lo, hi int
	}{
		{"max_package_mb", u.MaxPackageMB, 1, 32},
		{"max_installed", u.MaxInstalled, 1, 100},
		{"fetch_timeout_sec", u.FetchTimeoutSec, 5, 300},
		{"max_fetch_response_mb", u.MaxFetchResponseMB, 1, 100},
		{"max_fetch_request_mb", u.MaxFetchRequestMB, 1, 50},
		{"max_event_wall_sec", u.MaxEventWallSec, 5, 900},
		{"crash_limit", u.CrashLimit, 1, 100},
		{"crash_window_min", u.CrashWindowMin, 1, 1440},
	} {
		if r.v < r.lo || r.v > r.hi {
			return fmt.Errorf("config: bots.uploads.%s must be %d..%d", r.name, r.lo, r.hi)
		}
	}
	return nil
}
