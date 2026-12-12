package config

import (
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/BurntSushi/toml"
)

// Setting describes one config key the admin panel may edit. Anything not
// listed here (master password, TURN secret, S3 keys, database and upload
// paths) can never be read or written through the panel.
type Setting struct {
	Key     string   `json:"key"`     // "section.key", e.g. "registration.mode"
	Section string   `json:"section"` // TOML table
	Name    string   `json:"name"`    // TOML key
	Group   string   `json:"group"`   // panel grouping
	Type    string   `json:"type"`    // "enum" | "int" | "bool" | "string" | "list" | "domains"
	Options []string `json:"options,omitempty"`
	Min     int      `json:"min,omitempty"`
	Max     int      `json:"max,omitempty"`
	// OwnerOnly keys change network exposure or session security, so only the
	// owner (with their password) may touch them.
	OwnerOnly bool `json:"owner_only"`
	// RestartRequired keys are saved to the file but only take effect after a
	// restart. The others are applied live.
	RestartRequired bool `json:"restart_required"`

	get func(*Config) any
}

// Value returns the setting's current value in c.
func (s Setting) Value(c *Config) any { return s.get(c) }

var schema = []Setting{
	{Key: "registration.mode", Group: "registration", Type: "enum",
		Options: []string{RegistrationOpen, RegistrationInviteOnly, RegistrationClosed},
		get:     func(c *Config) any { return c.Registration.Mode }},

	{Key: "server.max_file_size_mb", Group: "limits", Type: "int", Min: 1, Max: 4096,
		get: func(c *Config) any { return c.Server.MaxFileSizeMB }},
	{Key: "server.max_video_size_mb", Group: "limits", Type: "int", Min: 1, Max: 2048,
		get: func(c *Config) any { return c.Server.MaxVideoSizeMB }},
	{Key: "server.max_video_duration_sec", Group: "limits", Type: "int", Min: 5, Max: 900,
		get: func(c *Config) any { return c.Server.MaxVideoDurationSec }},

	{Key: "rate_limit.global_rps", Group: "limits", Type: "int", Min: 1, Max: 100000, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.RateLimit.GlobalRPS }},
	{Key: "rate_limit.auth_rps", Group: "limits", Type: "int", Min: 1, Max: 1000, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.RateLimit.AuthRPS }},

	{Key: "voice.mode", Group: "calls", Type: "enum", Options: []string{"webrtc", "raw_udp"}, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Voice.Mode }},
	{Key: "voice.max_participants_per_call", Group: "calls", Type: "int", Min: 2, Max: 200, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Voice.MaxParticipantsPerCall }},
	{Key: "voice.public_ip", Group: "calls", Type: "string", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Voice.PublicIP }},
	{Key: "voice.embedded_turn_enabled", Group: "calls", Type: "bool", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Voice.EmbeddedTURNEnabled }},

	{Key: "server.domain", Group: "network", Type: "string", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Server.Domain }},
	{Key: "server.frontend_origin", Group: "network", Type: "string", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Server.FrontendOrigin }},
	{Key: "server.trust_proxy_headers", Group: "network", Type: "bool", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Server.TrustProxyHeaders }},
	{Key: "server.http_port", Group: "network", Type: "int", Min: 1, Max: 65535, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Server.HTTPPort }},
	{Key: "server.dev", Group: "network", Type: "bool", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Server.Dev }},
	{Key: "captcha.enabled", Group: "security", Type: "bool",
		get: func(c *Config) any { return c.Captcha.Enabled }},
	{Key: "captcha.difficulty", Group: "security", Type: "enum", Options: []string{"low", "medium", "high"},
		get: func(c *Config) any { return c.Captcha.Difficulty }},
	{Key: "update.manifest_url", Group: "updates", Type: "string", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Update.ManifestURL }},
	{Key: "update.github_fallback", Group: "updates", Type: "bool", OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Update.GitHubFallback }},
	{Key: "update.notify_admins", Group: "updates", Type: "bool", RestartRequired: true,
		get: func(c *Config) any { return c.Update.NotifyAdmins }},
	{Key: "emoji.enabled_styles", Group: "emoji", Type: "list", Options: EmojiStyleIDs,
		get: func(c *Config) any { return c.Emoji.EnabledStyles }},
	{Key: "emoji.default_style", Group: "emoji", Type: "enum", Options: EmojiStyleIDs,
		get: func(c *Config) any { return c.Emoji.DefaultStyle }},
	{Key: "packs.user_uploads_enabled", Group: "emoji", Type: "bool",
		get: func(c *Config) any { return c.Packs.UserUploadsEnabled }},
	{Key: "packs.max_packs_per_user", Group: "emoji", Type: "int", Min: 1, Max: 200,
		get: func(c *Config) any { return c.Packs.MaxPacksPerUser }},
	{Key: "packs.max_stickers_per_pack", Group: "emoji", Type: "int", Min: 1, Max: 500,
		get: func(c *Config) any { return c.Packs.MaxStickersPerPack }},
	{Key: "packs.max_user_storage_mb", Group: "emoji", Type: "int", Min: 1, Max: 1024,
		get: func(c *Config) any { return c.Packs.MaxUserStorageMB }},
	{Key: "whisper.enabled", Group: "whisper", Type: "bool",
		get: func(c *Config) any { return c.Whisper.Enabled }},
	{Key: "bots.enabled", Group: "bots", Type: "bool",
		get: func(c *Config) any { return c.Bots.Enabled }},
	{Key: "bots.creation", Group: "bots", Type: "enum", Options: []string{BotCreationAdmins, BotCreationUsers, BotCreationDisabled},
		get: func(c *Config) any { return c.Bots.Creation }},
	{Key: "bots.max_per_user", Group: "bots", Type: "int", Min: 1, Max: 50,
		get: func(c *Config) any { return c.Bots.MaxPerUser }},
	{Key: "bots.max_sub_bots_per_bot", Group: "bots", Type: "int", Min: 0, Max: 50,
		get: func(c *Config) any { return c.Bots.MaxSubBotsPerBot }},
	{Key: "bots.webhook_allow_private", Group: "bots", Type: "bool", OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.WebhookAllowPrivate }},
	{Key: "bots.rate_limit_rps", Group: "bots", Type: "int", Min: 1, Max: 500,
		get: func(c *Config) any { return c.Bots.RateLimitRPS }},
	{Key: "bots.uploads.enabled", Group: "bots", Type: "bool",
		get: func(c *Config) any { return c.Bots.Uploads.Enabled }},
	// Code runs inside the server (in a sandbox), so the owner alone decides on it, and on who is trusted.
	{Key: "bots.uploads.code_enabled", Group: "bots", Type: "bool", OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.CodeEnabled }},
	{Key: "bots.uploads.require_signature", Group: "bots", Type: "bool", OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.RequireSignature }},
	{Key: "bots.uploads.public_key", Group: "bots", Type: "string", OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.PublicKey }},
	{Key: "bots.uploads.max_package_mb", Group: "bots", Type: "int", Min: 1, Max: 32,
		get: func(c *Config) any { return c.Bots.Uploads.MaxPackageMB }},
	{Key: "bots.uploads.max_installed", Group: "bots", Type: "int", Min: 1, Max: 100,
		get: func(c *Config) any { return c.Bots.Uploads.MaxInstalled }},
	{Key: "bots.uploads.default_call_ms", Group: "bots", Type: "int", Min: 50, Max: 60000,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultCallMS }},
	{Key: "bots.uploads.max_call_ms", Group: "bots", Type: "int", Min: 50, Max: 60000, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxCallMS }},
	{Key: "bots.uploads.default_memory_mb", Group: "bots", Type: "int", Min: 8, Max: 1024,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultMemoryMB }},
	{Key: "bots.uploads.max_memory_mb", Group: "bots", Type: "int", Min: 8, Max: 1024, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxMemoryMB }},
	{Key: "bots.uploads.default_calls_per_minute", Group: "bots", Type: "int", Min: 1, Max: 6000,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultCallsPerMinute }},
	{Key: "bots.uploads.max_calls_per_minute", Group: "bots", Type: "int", Min: 1, Max: 6000, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxCallsPerMinute }},
	{Key: "bots.uploads.default_cpu_sec_per_minute", Group: "bots", Type: "int", Min: 1, Max: 60,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultCPUSecPerMinute }},
	{Key: "bots.uploads.max_cpu_sec_per_minute", Group: "bots", Type: "int", Min: 1, Max: 60, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxCPUSecPerMinute }},
	{Key: "bots.uploads.default_storage_kb", Group: "bots", Type: "int", Min: 16, Max: 102400,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultStorageKB }},
	{Key: "bots.uploads.max_storage_kb", Group: "bots", Type: "int", Min: 16, Max: 102400, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxStorageKB }},
	{Key: "bots.uploads.default_http_per_minute", Group: "bots", Type: "int", Min: 1, Max: 600,
		get: func(c *Config) any { return c.Bots.Uploads.DefaultHTTPPerMinute }},
	{Key: "bots.uploads.max_http_per_minute", Group: "bots", Type: "int", Min: 1, Max: 600, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxHTTPPerMinute }},
	{Key: "bots.uploads.fetch_timeout_sec", Group: "bots", Type: "int", Min: 5, Max: 300, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.FetchTimeoutSec }},
	{Key: "bots.uploads.max_fetch_response_mb", Group: "bots", Type: "int", Min: 1, Max: 100, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxFetchResponseMB }},
	{Key: "bots.uploads.max_fetch_request_mb", Group: "bots", Type: "int", Min: 1, Max: 50, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxFetchRequestMB }},
	{Key: "bots.uploads.max_event_wall_sec", Group: "bots", Type: "int", Min: 5, Max: 900, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.MaxEventWallSec }},
	{Key: "bots.uploads.crash_limit", Group: "bots", Type: "int", Min: 1, Max: 100, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.CrashLimit }},
	{Key: "bots.uploads.crash_window_min", Group: "bots", Type: "int", Min: 1, Max: 1440, OwnerOnly: true,
		get: func(c *Config) any { return c.Bots.Uploads.CrashWindowMin }},
	{Key: "marketplace.enabled", Group: "marketplace", Type: "bool",
		get: func(c *Config) any { return c.Marketplace.Enabled }},
	// What the server accepts as a catalog, so owner only.
	{Key: "marketplace.url", Group: "marketplace", Type: "string", OwnerOnly: true,
		get: func(c *Config) any { return c.Marketplace.URL }},
	{Key: "marketplace.require_signature", Group: "marketplace", Type: "bool", OwnerOnly: true,
		get: func(c *Config) any { return c.Marketplace.RequireSignature }},
	{Key: "marketplace.public_key", Group: "marketplace", Type: "string", OwnerOnly: true,
		get: func(c *Config) any { return c.Marketplace.PublicKey }},
	// Deletes data, so only the owner (with their password) may change it. Applied live: the next hourly purge uses it.
	{Key: "retention.messages_days", Group: "retention", Type: "int", Min: 0, Max: 36500, OwnerOnly: true,
		get: func(c *Config) any { return c.Retention.MessagesDays }},
	// Federation opens the server to other servers, so only the owner may change it. Applied live. The domain, API URL
	// and private-network switch are file only.
	{Key: "federation.enabled", Group: "federation", Type: "bool", OwnerOnly: true,
		get: func(c *Config) any { return c.Federation.Enabled }},
	{Key: "federation.mode", Group: "federation", Type: "enum", Options: []string{FederationAllowlist, FederationOpen}, OwnerOnly: true,
		get: func(c *Config) any { return c.Federation.Mode }},
	{Key: "federation.allow", Group: "federation", Type: "domains", OwnerOnly: true,
		get: func(c *Config) any { return c.Federation.Allow }},
	{Key: "federation.deny", Group: "federation", Type: "domains", OwnerOnly: true,
		get: func(c *Config) any { return c.Federation.Deny }},
	{Key: "security.token_expire_hours", Group: "security", Type: "int", Min: 1, Max: 8760, OwnerOnly: true, RestartRequired: true,
		get: func(c *Config) any { return c.Security.TokenExpireHours }},
}

func init() {
	for i := range schema {
		s := &schema[i]
		// The table is everything before the last dot ("bots.uploads" for bots.uploads.enabled).
		for j := len(s.Key) - 1; j >= 0; j-- {
			if s.Key[j] == '.' {
				s.Section, s.Name = s.Key[:j], s.Key[j+1:]
				break
			}
		}
	}
}

// Schema returns the editable settings in display order (a copy, safe to modify).
func Schema() []Setting { return append([]Setting(nil), schema...) }

// LookupSetting finds an editable setting by its "section.key".
func LookupSetting(key string) (Setting, bool) {
	for _, s := range schema {
		if s.Key == key {
			return s, true
		}
	}
	return Setting{}, false
}

// Read decodes the config file at path on top of the defaults without any
// side effects (no secret generation, no rewriting). The admin panel uses it
// to show what is saved on disk, including values that still await a restart.
func Read(path string) (*Config, error) {
	cfg := defaults()
	if _, err := toml.DecodeFile(path, cfg); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("config: failed to decode %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// ValidatedChange is one accepted edit plus the schema entry it matched.
type ValidatedChange struct {
	Change
	Setting Setting
}

// ValidateChanges checks a whole edit request against the schema. It is
// all-or-nothing: the first problem rejects everything, so a half-applied
// request can never reach the file. JSON numbers arrive as float64 and are
// converted to int here.
func ValidateChanges(raw map[string]any) ([]ValidatedChange, error) {
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]ValidatedChange, 0, len(keys))
	for _, key := range keys {
		s, ok := LookupSetting(key)
		if !ok {
			return nil, fmt.Errorf("%q is not an editable setting", key)
		}
		val, err := coerce(s, raw[key])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		out = append(out, ValidatedChange{Change: Change{Section: s.Section, Key: s.Name, Value: val}, Setting: s})
	}
	return out, nil
}

func coerce(s Setting, v any) (any, error) {
	switch s.Type {
	case "bool":
		b, ok := v.(bool)
		if !ok {
			return nil, fmt.Errorf("must be true or false")
		}
		return b, nil
	case "int":
		f, ok := v.(float64)
		if !ok || f != math.Trunc(f) {
			return nil, fmt.Errorf("must be a whole number")
		}
		n := int(f)
		if n < s.Min || n > s.Max {
			return nil, fmt.Errorf("must be between %d and %d", s.Min, s.Max)
		}
		return n, nil
	case "enum":
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("must be text")
		}
		for _, o := range s.Options {
			if o == str {
				return str, nil
			}
		}
		return nil, fmt.Errorf("must be one of %v", s.Options)
	case "list":
		return coerceList(s, v)
	case "domains":
		return coerceDomains(v)
	case "string":
		str, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("must be text")
		}
		if len(str) > 512 {
			return nil, fmt.Errorf("is too long")
		}
		if s.Key == "marketplace.url" {
			// A bad address would make the whole file fail validation on the next read.
			if err := ValidateMarketplace(MarketplaceConfig{URL: str}); err != nil {
				return nil, fmt.Errorf("must be an http or https address")
			}
		}
		return str, nil
	}
	return nil, fmt.Errorf("unsupported type %q", s.Type)
}
