package config

import "fmt"

// BotUploadsConfig is the policy for uploaded bot packages (.covebot, docs/design/bot-packages.md). A package asks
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
}

// DefaultBotUploads is on for admins (rules) and for the owner (code), with modest limits.
func DefaultBotUploads() BotUploadsConfig {
	return BotUploadsConfig{
		Enabled: true, CodeEnabled: true, MaxPackageMB: 8, MaxInstalled: 20,
		DefaultCallMS: 1000, MaxCallMS: 10000,
		DefaultMemoryMB: 32, MaxMemoryMB: 128,
		DefaultCallsPerMinute: 120, MaxCallsPerMinute: 600,
		DefaultCPUSecPerMinute: 10, MaxCPUSecPerMinute: 30,
		DefaultStorageKB: 1024, MaxStorageKB: 10240,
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
	} {
		if l.def < l.lo || l.max > l.hi || l.def > l.max {
			return fmt.Errorf("config: bots.uploads default_%s and max_%s must be %d..%d with the default not above the maximum", l.name, l.name, l.lo, l.hi)
		}
	}
	if u.MaxPackageMB < 1 || u.MaxPackageMB > 32 {
		return fmt.Errorf("config: bots.uploads.max_package_mb must be 1..32")
	}
	if u.MaxInstalled < 1 || u.MaxInstalled > 100 {
		return fmt.Errorf("config: bots.uploads.max_installed must be 1..100")
	}
	return nil
}
