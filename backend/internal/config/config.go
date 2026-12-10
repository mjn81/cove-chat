package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

// Config holds all server configuration values.
type Config struct {
	Server       ServerConfig       `toml:"server"`
	Security     SecurityConfig     `toml:"security"`
	Database     DatabaseConfig     `toml:"database"`
	Storage      StorageConfig      `toml:"storage"`
	RateLimit    RateLimitConfig    `toml:"rate_limit"`
	Voice        VoiceConfig        `toml:"voice"`
	Registration RegistrationConfig `toml:"registration"`
	Admin        AdminConfig        `toml:"admin"`
	Demo         DemoConfig         `toml:"demo"`
	Captcha      CaptchaConfig      `toml:"captcha"`
	Sessions     SessionsConfig     `toml:"sessions"`
	Update       UpdateConfig       `toml:"update"`
	Emoji        EmojiConfig        `toml:"emoji"`
	Packs        PacksConfig        `toml:"packs"`
	Bots         BotsConfig         `toml:"bots"`
	Marketplace  MarketplaceConfig  `toml:"marketplace"`
	Whisper      WhisperConfig      `toml:"whisper"`
	Metrics      MetricsConfig      `toml:"metrics"`
	Retention    RetentionConfig    `toml:"retention"`
	Privacy      PrivacyConfig      `toml:"privacy"`
	Cluster      ClusterConfig      `toml:"cluster"`
	Federation   FederationConfig   `toml:"federation"`
	LinkPreview  LinkPreviewConfig  `toml:"link_preview"`
	Gifs         GifsConfig         `toml:"gifs"`
	Push         PushConfig         `toml:"push"`
}

// PushConfig switches on push notifications: content-free wake-ups for devices whose owner is offline (Web Push for
// the browser app, UnifiedPush for Android). OFF by default because turning it on makes this server contact the
// push services people's devices use (Mozilla, Google, Apple, their UnifiedPush distributor). Those services see
// that a wake-up happened, when, and for which device, but never message text, sender or chat name: the payload is
// only a chat id and a message id, and it is encrypted for the device (RFC 8291).
type PushConfig struct {
	Enabled bool `toml:"enabled"`
	// VAPIDPublicKey and VAPIDPrivateKey (base64url) are the server's identity towards browser push services. Leave
	// both empty to let the server generate a pair on first start and keep it in the database; set both to pin one
	// (for instance to keep browser subscriptions valid when you rebuild the database).
	VAPIDPublicKey  string `toml:"vapid_public_key"`
	VAPIDPrivateKey string `toml:"vapid_private_key"`
	// Subscriber is the contact put in the VAPID token ("mailto:you@example.com" or an https URL) so a push service
	// can reach you if your server misbehaves. Default: https://<server.domain>.
	Subscriber string `toml:"subscriber"`
	// AllowPrivateEndpoints lets people register push endpoints on private, loopback or link-local addresses and
	// over plain http. Needed only when your UnifiedPush distributor (ntfy, NextPush) runs on your own network.
	// It disables the SSRF protection of the push client, so enable it only for such a setup.
	AllowPrivateEndpoints bool `toml:"allow_private_endpoints"`
}

// LinkPreviewConfig switches on POST /api/link-preview, the server-side page fetch the browser client uses to build
// link previews (browsers cannot fetch other sites' pages themselves). It is OFF by default because turning it on
// means this server sees every URL its users preview. The desktop and Android apps fetch on the device and never
// use it. Messages carry the finished preview inside their encrypted payload either way.
type LinkPreviewConfig struct {
	Enabled bool `toml:"enabled"`
	// RatePerMinute caps the previews one account may request per minute; 0 means the default of 20.
	RatePerMinute int `toml:"rate_per_minute"`
}

// GifsConfig switches on the GIF picker: search and trending through this server, which proxies the provider's API
// and media so clients never contact the provider and the provider never sees a user's IP address. OFF by default
// because the server (not the clients) talks to a third party and sees the search words; it never logs them.
type GifsConfig struct {
	Enabled bool `toml:"enabled"`
	// Provider is the GIF source; only "giphy" exists (Google shut Tenor's API down on 30 June 2026).
	Provider string `toml:"provider"`
	// APIKey is the provider's key. COVE_GIFS_API_KEY overrides it. Never exposed through the API or the admin panel.
	APIKey string `toml:"api_key"`
	// Rating caps the content rating (g, pg, pg-13, r); default pg-13.
	Rating string `toml:"rating"`
	// RatePerMinute caps the picker calls one account may make per minute; 0 means the default of 60.
	RatePerMinute int `toml:"rate_per_minute"`
	// DevBaseURL replaces the provider's API address with a local mock (http://127.0.0.1:PORT). It only works
	// together with DevAllowLoopback and must name a loopback host; the media host allow-list still applies.
	DevBaseURL string `toml:"dev_base_url"`
	// DevAllowLoopback lets the proxy connect to loopback addresses. For local development against a mock only.
	DevAllowLoopback bool `toml:"dev_allow_loopback"`
}

func (g GifsConfig) validate() error {
	if g.Provider != "giphy" {
		return fmt.Errorf("config: gifs.provider must be \"giphy\", got %q", g.Provider)
	}
	switch g.Rating {
	case "g", "pg", "pg-13", "r":
	default:
		return fmt.Errorf("config: gifs.rating must be g, pg, pg-13 or r, got %q", g.Rating)
	}
	if g.RatePerMinute < 0 || g.RatePerMinute > 10000 {
		return fmt.Errorf("config: gifs.rate_per_minute must be between 0 and 10000, got %d", g.RatePerMinute)
	}
	if g.DevBaseURL != "" {
		if !g.DevAllowLoopback {
			return errors.New("config: gifs.dev_base_url needs gifs.dev_allow_loopback = true")
		}
		u, err := url.Parse(g.DevBaseURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
			return errors.New("config: gifs.dev_base_url is not a valid http(s) URL")
		}
		if ip := net.ParseIP(u.Hostname()); (ip == nil || !ip.IsLoopback()) && u.Hostname() != "localhost" {
			return errors.New("config: gifs.dev_base_url must be a loopback address (127.0.0.1, ::1 or localhost)")
		}
	}
	if g.Enabled && g.APIKey == "" && g.DevBaseURL == "" {
		return errors.New("config: gifs.enabled needs gifs.api_key (or COVE_GIFS_API_KEY)")
	}
	return nil
}

// ClusterConfig makes several servers behind one address work as one (see the clustering docs). With an empty
// RedisURL the server is on its own and connects to no Redis.
type ClusterConfig struct {
	// RedisURL is a redis:// or rediss:// URL; COVE_REDIS_URL overrides it. It may carry a password.
	RedisURL string `toml:"redis_url"`
	// NodeID names this server among the others; default the host name.
	NodeID string `toml:"node_id"`
	// Media says whether this server may host calls. In raw_udp mode exactly one server must.
	Media bool `toml:"media"`
}

// Enabled reports whether the server is one of a cluster.
func (c ClusterConfig) Enabled() bool { return c.RedisURL != "" }

// Registration modes.
const (
	RegistrationOpen       = "open"        // anyone can sign up
	RegistrationInviteOnly = "invite_only" // a valid invitation code is required
	RegistrationClosed     = "closed"      // nobody can sign up
)

// RegistrationConfig controls who may create an account. It can be edited by
// hand here or from the admin panel; both write the same keys.
type RegistrationConfig struct {
	Mode    string         `toml:"mode"`
	Invites []InviteConfig `toml:"invites"` // static codes seeded at startup
}

// InviteConfig is an invitation code declared in config.toml.
type InviteConfig struct {
	Code      string `toml:"code"`
	ExpiresAt string `toml:"expires_at"` // RFC 3339, empty = never expires
	MaxUses   int    `toml:"max_uses"`   // 0 = unlimited
	Note      string `toml:"note"`
}

// AdminConfig holds server-administration settings.
type AdminConfig struct {
	// OwnerUsername assigns the owner role to an existing account at startup.
	// It is the recovery path if the owner is locked out; leave empty normally.
	OwnerUsername string `toml:"owner_username"`
}

// VoiceConfig selects and configures the group audio/video calling engine.
//
// Mode "webrtc" is the production, internet-capable path: a self-hosted SFU
// (internal/rtc) using DTLS-SRTP encrypted media, with an embedded STUN/TURN
// server for NAT traversal — no external signaling/media services involved.
//
// Mode "raw_udp" runs the encrypted UDP media router (internal/mediarouter,
// docs/udp-media.md) for isolated/LAN deployments where every client can
// already reach the server directly and ICE/STUN/TURN isn't available. It
// carries audio, video and screen share with per-session AES-256-GCM, but
// only native clients can speak it: browsers cannot open raw UDP sockets,
// so the web client disables its call buttons in this mode.
type VoiceConfig struct {
	Mode string `toml:"mode"` // "webrtc" (default) | "raw_udp"

	MaxParticipantsPerCall int `toml:"max_participants_per_call"`

	// WebRTC media (ICE/DTLS/SRTP) UDP port range. Firewall this range on
	// the host; each active track negotiation uses one ephemeral port.
	WebRTCPortMin int `toml:"webrtc_port_min"`
	WebRTCPortMax int `toml:"webrtc_port_max"`

	// PublicIP is announced to clients as a server-reflexive candidate via
	// ICE's NAT 1:1 mapping. Required whenever the process is behind NAT/a
	// cloud load balancer/Docker port mapping — otherwise clients will only
	// ever be offered the container's private IP, which they can't reach.
	//
	// Mode "webrtc" is the internet-capable calling engine, so it's fine —
	// and the default — for it to assume outbound internet access is
	// available. A deployment with no internet egress at all (genuinely
	// isolated/air-gapped) should set Mode to "raw_udp" instead
	// (internal/mediarouter's encrypted UDP router), not run "webrtc" with this unset.
	//
	//   "auto"    - (default) discover it via a one-time STUN query at
	//             startup (see internal/rtc/discover.go). A public IP can
	//             only ever be learned from a vantage point outside your own
	//             NAT, so this does mean one outbound UDP request at boot —
	//             never anything ongoing, and never used for relaying media.
	//             Falls back to running without a public IP (same as "") if
	//             every STUN server is unreachable, rather than failing.
	//   ""        - don't announce one; only for direct/LAN "webrtc" mode
	//             deployments where the bind address is already reachable.
	//   "1.2.3.4" - explicit manual value (e.g. one you already looked up
	//             from your cloud provider's own metadata service).
	PublicIP string `toml:"public_ip"`
	// PublicIPDiscoverySTUNServers overrides the STUN servers tried for
	// "auto" above, in order (default: Google's and Cloudflare's public STUN).
	PublicIPDiscoverySTUNServers []string `toml:"public_ip_discovery_stun_servers"`

	// EmbeddedTURNEnabled starts our own STUN+TURN relay (github.com/pion/turn)
	// in-process on EmbeddedTURNPort. This is what lets WebRTC calls work
	// across restrictive NATs/firewalls without depending on any external
	// TURN provider — the relay is just another goroutine in this binary.
	EmbeddedTURNEnabled bool   `toml:"embedded_turn_enabled"`
	EmbeddedTURNPort    int    `toml:"embedded_turn_port"`
	TURNRealm           string `toml:"turn_realm"`
	// TURNSharedSecret drives short-lived (HMAC-derived) TURN credentials
	// minted per call-join, per the TURN REST API convention — never a
	// static shared username/password baked into the client. Generated
	// randomly on first run and persisted, like the master password.
	TURNSharedSecret string `toml:"turn_shared_secret"`
}

type ServerConfig struct {
	Domain string `toml:"domain"`
	// BindHost is the interface the HTTP server listens on, as in "127.0.0.1". Empty (the default) listens on every
	// interface, which Docker and real deployments need. A local dev server on Windows triggers the firewall prompt
	// once per network for an all-interfaces bind, so dev setups set "127.0.0.1" (or COVE_BIND_HOST, which wins).
	BindHost            string `toml:"bind_host"`
	HTTPPort            int    `toml:"http_port"`
	// UDPPort is the encrypted UDP media router port; it is used only when voice.mode = "raw_udp" (otherwise nothing
	// listens on it). Old config files that still carry the key keep loading.
	UDPPort             int    `toml:"udp_port"`
	MaxFileSizeMB       int    `toml:"max_file_size_mb"`
	MaxVideoSizeMB      int    `toml:"max_video_size_mb"`
	MaxVideoDurationSec int    `toml:"max_video_duration_sec"`
	FFmpegPath          string `toml:"ffmpeg_path"`
	Dev                 bool   `toml:"dev"`
	FrontendOrigin      string `toml:"frontend_origin"`
	// TrustProxyHeaders enables reading the client IP from CF-Connecting-IP /
	// X-Real-IP / X-Forwarded-For. Only enable this when the server sits
	// behind a reverse proxy that overwrites these headers itself — otherwise
	// any client can spoof its own rate-limit/log IP by setting them directly.
	TrustProxyHeaders bool `toml:"trust_proxy_headers"`
	// MinClientVersion is the oldest client semver (MAJOR.MINOR.PATCH) this server supports. Empty disables the
	// check. Clients below it are warned via GET /api/version and, with EnforceMinClient, refused with HTTP 426.
	MinClientVersion string `toml:"min_client_version"`
	// EnforceMinClient turns the minimum into a hard limit (default off: warn only). When on, requests that send
	// no X-Cove-Client header are refused too.
	EnforceMinClient bool `toml:"enforce_min_client"`
}

type SecurityConfig struct {
	MasterPassword   string `toml:"master_password"`
	TokenExpireHours int    `toml:"token_expire_hours"`
}

type DatabaseConfig struct {
	// Driver selects the database: "badger" (default, embedded, nothing to install) or "postgres".
	Driver string `toml:"driver"`
	// Path is the BadgerDB directory (driver "badger").
	Path string `toml:"path"`
	// DSN is the PostgreSQL connection string (driver "postgres"). It usually carries a password: prefer the
	// COVE_DATABASE_DSN environment variable, which overrides this key. Never logged.
	DSN string `toml:"dsn"`
	// MaxConns caps the PostgreSQL connection pool.
	MaxConns int `toml:"max_conns"`
	// Schema is the PostgreSQL schema Cove's tables live in.
	Schema string `toml:"schema"`
	// AutoRepair makes the server drop zero-filled database table files (left by a power loss or a killed process)
	// at start-up instead of refusing to start, and tell the admins. On by default; see db.Repair. BadgerDB only.
	AutoRepair bool `toml:"auto_repair"`
}

// Database drivers and storage backends.
const (
	DriverBadger   = "badger"
	DriverPostgres = "postgres"
	StorageLocal   = "local"
	StorageS3      = "s3"
)

type StorageConfig struct {
	// Backend selects where uploaded files live: "local" (default, UploadDir) or "s3" (any S3-compatible service).
	Backend   string    `toml:"backend"`
	UploadDir string    `toml:"upload_dir"`
	S3        *S3Config `toml:"s3"`
}

type S3Config struct {
	// Enabled is the older way to switch to S3; storage.backend = "s3" is the same thing.
	Enabled   bool   `toml:"enabled"`
	Endpoint  string `toml:"endpoint"`
	Region    string `toml:"region"`
	Bucket    string `toml:"bucket"`
	// AccessKey and SecretKey may come from COVE_S3_ACCESS_KEY and COVE_S3_SECRET_KEY, which override the file.
	AccessKey string `toml:"access_key"`
	SecretKey string `toml:"secret_key"`
	// UseSSL talks HTTPS to the endpoint (an endpoint written as a URL decides for itself).
	UseSSL bool `toml:"use_ssl"`
	// Prefix goes in front of every object key ("cove/<id>").
	Prefix string `toml:"prefix"`
	// PresignDownloads redirects downloads to a short-lived presigned URL instead of streaming them through the server.
	PresignDownloads bool `toml:"presign_downloads"`
	// SSE asks the service to encrypt objects at rest: "" or "AES256".
	SSE string `toml:"sse"`
	// Addressing is how the bucket appears in request URLs: "auto" (default: virtual-hosted style for AWS, path style
	// for every other endpoint), "path" or "virtual".
	Addressing string `toml:"addressing"`
	// PublicEndpoint is where browsers reach the service when that differs from Endpoint (presigned links only).
	PublicEndpoint string `toml:"public_endpoint"`
}

// ActiveStorageBackend is the configured file storage, with the legacy s3.enabled switch honoured.
func (c *Config) ActiveStorageBackend() string {
	if c.Storage.Backend == "" && c.Storage.S3 != nil && c.Storage.S3.Enabled {
		return StorageS3
	}
	if c.Storage.Backend == "" {
		return StorageLocal
	}
	return c.Storage.Backend
}

type RateLimitConfig struct {
	GlobalRPS int `toml:"global_rps"`
	AuthRPS   int `toml:"auth_rps"`
}

const configPath = "config.toml"

// defaults returns the built-in configuration every file is decoded on top of.
func defaults() *Config {
	return &Config{
		Captcha: CaptchaConfig{Difficulty: "medium"},
		Gifs:    GifsConfig{Provider: "giphy", Rating: "pg-13"},
		Cluster: ClusterConfig{Media: true},
		Federation: DefaultFederation(),
		Emoji:   EmojiConfig{EnabledStyles: append([]string(nil), EmojiStyleIDs...), DefaultStyle: DefaultEmojiStyle},
		Bots:    DefaultBots(),
		Marketplace: DefaultMarketplace(),
		Whisper: WhisperConfig{Enabled: true},
		Packs:   PacksConfig{UserUploadsEnabled: true, MaxPacksPerUser: 10, MaxStickersPerPack: 60, MaxUserStorageMB: 20},
		Sessions: SessionsConfig{LoginNotifications: true},
		Update:   UpdateConfig{ManifestURL: "https://covechat.dev/releases/manifest.json", GitHubFallback: true, NotifyAdmins: true},
		Server: ServerConfig{
			Domain:              "localhost",
			HTTPPort:            4000,
			UDPPort:             9090,
			MaxFileSizeMB:       100, // Default 100MB
			MaxVideoSizeMB:      50,  // Default 50MB
			MaxVideoDurationSec: 60,  // Default 60 seconds
			FFmpegPath:          "ffmpeg",
			Dev:                 false,
			FrontendOrigin:      "http://localhost:5173",
			TrustProxyHeaders:   false,
		},
		Security: SecurityConfig{
			MasterPassword:   "",
			TokenExpireHours: 24,
		},
		Database: DatabaseConfig{
			Driver:     DriverBadger,
			Path:       "./data/db",
			MaxConns:   20,
			Schema:     "public",
			AutoRepair: true,
		},
		Storage: StorageConfig{
			Backend:   StorageLocal,
			UploadDir: "./data/uploads",
			S3: &S3Config{
				Enabled: false,
				UseSSL:  true,
				Prefix:  "cove/",
			},
		},
		RateLimit: RateLimitConfig{
			GlobalRPS: 100,
			AuthRPS:   5,
		},
		Registration: RegistrationConfig{Mode: RegistrationOpen},
		Voice: VoiceConfig{
			Mode:                   "webrtc",
			MaxParticipantsPerCall: 10,
			WebRTCPortMin:          50000,
			WebRTCPortMax:          50100,
			// "webrtc" mode is the internet-capable path — a deployment
			// that genuinely has no internet egress (air-gapped/isolated)
			// should use Mode "raw_udp" instead (internal/mediarouter), not
			// "webrtc" with this left empty. So it's safe, and more useful
			// out of the box, to default to auto-detecting the public IP
			// via STUN here rather than requiring every operator to set it
			// manually before calls work across NAT.
			PublicIP:            "auto",
			EmbeddedTURNEnabled: true,
			EmbeddedTURNPort:    3478,
			TURNRealm:           "cove",
		},
	}
}

// Path returns the config file in use: COVE_CONFIG or ./config.toml.
func Path() string {
	if envPath := os.Getenv("COVE_CONFIG"); envPath != "" {
		return envPath
	}
	return configPath
}

// Load reads config.toml, applying defaults where values are missing.
// If a master_password is not set, it generates one, prints it to the terminal,
// and persists it back into config.toml.
func Load() (*Config, error) {
	cfg := defaults()

	path := Path()

	if _, err := toml.DecodeFile(path, cfg); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("config: failed to decode %s: %w", path, err)
	}

	// Secrets can come from the environment, which wins over the file (12-Factor App pattern).
	if v := os.Getenv("COVE_DATABASE_DSN"); v != "" {
		cfg.Database.DSN = v
	}
	if cfg.Storage.S3 == nil {
		cfg.Storage.S3 = &S3Config{UseSSL: true, Prefix: "cove/"}
	}
	for env, dst := range map[string]*string{
		"COVE_S3_ENDPOINT": &cfg.Storage.S3.Endpoint,
		"COVE_S3_BUCKET":   &cfg.Storage.S3.Bucket,
		"COVE_S3_REGION":   &cfg.Storage.S3.Region,
	} {
		if v := os.Getenv(env); v != "" {
			*dst = v
		}
	}
	if v := os.Getenv("COVE_S3_ACCESS_KEY"); v != "" {
		cfg.Storage.S3.AccessKey = v
	}
	if v := os.Getenv("COVE_S3_SECRET_KEY"); v != "" {
		cfg.Storage.S3.SecretKey = v
	}
	if v := os.Getenv("COVE_GIFS_API_KEY"); v != "" {
		cfg.Gifs.APIKey = v
	}
	if v := os.Getenv("COVE_REDIS_URL"); v != "" {
		cfg.Cluster.RedisURL = v
	}
	// `make dev-back` sets this to 127.0.0.1 so a local server opens no socket Windows Firewall would ask about.
	if v := os.Getenv("COVE_BIND_HOST"); v != "" {
		cfg.Server.BindHost = v
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	// Override master password from environment if set (12-Factor App pattern).
	if envPwd := os.Getenv("COVE_MASTER_PASSWORD"); envPwd != "" {
		cfg.Security.MasterPassword = envPwd
	}

	// Dev mode override (keeps development convenience)
	if os.Getenv("NODE_ENV") == "development" || os.Getenv("GO_ENV") == "development" {
		cfg.Server.Dev = true
	}

	// Every node of a cluster must hold the same password, so one is never made up for a single node.
	if cfg.Security.MasterPassword == "" && cfg.Cluster.Enabled() {
		return nil, errors.New("config: a cluster needs the same master password on every node: set COVE_MASTER_PASSWORD or security.master_password")
	}

	// If still unset, generate a secure random password and persist it.
	if cfg.Security.MasterPassword == "" {
		pwd, err := generateMasterPassword()
		if err != nil {
			return nil, fmt.Errorf("config: failed to generate master password: %w", err)
		}
		cfg.Security.MasterPassword = pwd
		printPasswordWarning(pwd)
		if err := PatchFile(path, []Change{{Section: "security", Key: "master_password", Value: pwd}}); err != nil {
			// Non-fatal — just warn, the server can still run.
			fmt.Fprintf(os.Stderr, "WARNING: Could not persist master password to %s: %v\n", path, err)
			fmt.Fprintln(os.Stderr, "Store the password shown above manually in config.toml or COVE_MASTER_PASSWORD.")
		}
	}

	// The embedded TURN server's short-lived credentials are HMAC-derived
	// from this secret (see internal/rtc/turn.go) — generate and persist it
	// the same way as the master password if it's missing, rather than
	// shipping with (or defaulting to) any fixed value.
	if cfg.Voice.EmbeddedTURNEnabled && cfg.Voice.TURNSharedSecret == "" {
		secret, err := generateMasterPassword() // same shape: 32 random bytes, base64url
		if err != nil {
			return nil, fmt.Errorf("config: failed to generate TURN shared secret: %w", err)
		}
		cfg.Voice.TURNSharedSecret = secret
		if err := PatchFile(path, []Change{{Section: "voice", Key: "turn_shared_secret", Value: secret}}); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: Could not persist TURN shared secret to %s: %v\n", path, err)
		}
	}

	return cfg, nil
}

// generateMasterPassword creates a cryptographically secure 32-byte random
// string encoded as URL-safe Base64.
func generateMasterPassword() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// printPasswordWarning prints the generated master password to the terminal
// in a highly visible format so the operator cannot miss it.
func printPasswordWarning(pwd string) {
	border := "================================================================"
	fmt.Println()
	fmt.Println(border)
	fmt.Println("  !!  COVE: MASTER PASSWORD GENERATED — ACTION REQUIRED  !!")
	fmt.Println(border)
	fmt.Printf("  Password: %s\n", pwd)
	fmt.Println()
	fmt.Println("  This password has been saved to config.toml.")
	fmt.Println("  BACK IT UP. Losing it makes the database UNRECOVERABLE.")
	fmt.Println(border)
	fmt.Println()
}

// Validate checks values that would otherwise fail later and more confusingly.
func (c *Config) Validate() error {
	switch c.Database.Driver {
	case DriverBadger, DriverPostgres:
	default:
		return fmt.Errorf("config: database.driver must be %q or %q, got %q", DriverBadger, DriverPostgres, c.Database.Driver)
	}
	if c.Database.MaxConns < 0 {
		return fmt.Errorf("config: database.max_conns cannot be negative")
	}
	switch c.ActiveStorageBackend() {
	case StorageLocal, StorageS3:
	default:
		return fmt.Errorf("config: storage.backend must be %q or %q, got %q", StorageLocal, StorageS3, c.Storage.Backend)
	}
	if c.Storage.S3 != nil && c.Storage.S3.SSE != "" && c.Storage.S3.SSE != "AES256" {
		return fmt.Errorf("config: storage.s3.sse must be empty or \"AES256\", got %q", c.Storage.S3.SSE)
	}
	if c.Storage.S3 != nil {
		switch c.Storage.S3.Addressing {
		case "", "auto", "path", "virtual":
		default:
			return fmt.Errorf("config: storage.s3.addressing must be \"auto\", \"path\" or \"virtual\", got %q", c.Storage.S3.Addressing)
		}
	}
	if c.Retention.MessagesDays < 0 || c.Retention.MessagesDays > 36500 {
		return fmt.Errorf("config: retention.messages_days must be 0 (keep forever) or a number of days up to 36500, got %d", c.Retention.MessagesDays)
	}
	switch c.Registration.Mode {
	case RegistrationOpen, RegistrationInviteOnly, RegistrationClosed:
	default:
		return fmt.Errorf("config: registration.mode must be %q, %q or %q, got %q", RegistrationOpen, RegistrationInviteOnly, RegistrationClosed, c.Registration.Mode)
	}
	if err := c.Gifs.validate(); err != nil {
		return err
	}
	switch c.Captcha.Difficulty {
	case "low", "medium", "high":
	default:
		return fmt.Errorf("config: captcha.difficulty must be \"low\", \"medium\" or \"high\", got %q", c.Captcha.Difficulty)
	}
	if err := ValidateEmojiStyles(c.Emoji.EnabledStyles, c.Emoji.DefaultStyle); err != nil {
		return err
	}
	if c.Packs.MaxPacksPerUser < 0 || c.Packs.MaxStickersPerPack < 0 || c.Packs.MaxUserStorageMB < 0 {
		return fmt.Errorf("config: packs limits cannot be negative")
	}
	if err := ValidateMarketplace(c.Marketplace); err != nil {
		return err
	}
	if err := ValidateBots(c.Bots); err != nil {
		return err
	}
	if err := c.validateFederation(); err != nil {
		return err
	}
	for i, inv := range c.Registration.Invites {
		if strings.TrimSpace(inv.Code) == "" {
			return fmt.Errorf("config: registration.invites[%d] has an empty code", i)
		}
		if inv.MaxUses < 0 {
			return fmt.Errorf("config: registration.invites[%d] max_uses cannot be negative", i)
		}
		if inv.ExpiresAt != "" {
			if _, err := time.Parse(time.RFC3339, inv.ExpiresAt); err != nil {
				return fmt.Errorf("config: registration.invites[%d] expires_at must be RFC 3339: %w", i, err)
			}
		}
	}
	return nil
}

// MetricsConfig controls the Prometheus scrape endpoint (GET /metrics). /healthz and /readyz are always on.
type MetricsConfig struct {
	// Enabled serves GET /metrics in the Prometheus text format. Off by default.
	Enabled bool `toml:"enabled"`
	// Token, when set, must be sent as "Authorization: Bearer <token>" to read /metrics. Empty means no token is
	// required, which is only sensible when the endpoint is reachable from a private network only.
	Token string `toml:"token"`
}

// PrivacyConfig asks people to acknowledge a privacy notice when they sign up. It is off while NoticeVersion is empty.
type PrivacyConfig struct {
	// NoticeVersion identifies the notice (for example "2026-01"). Sign-up then requires a client to send this exact
	// version as privacy_notice_version, and the server stores it with the time of acceptance on the new account.
	// Change it when the text changes; existing accounts are not blocked, they simply keep the version they accepted.
	NoticeVersion string `toml:"notice_version"`
	// NoticeFile is the notice text as Markdown, relative to config.toml. Required when NoticeVersion is set.
	NoticeFile string `toml:"notice_file"`
}

// maxPrivacyNoticeBytes bounds the notice file so a wrong path cannot load something huge into every server-info answer.
const maxPrivacyNoticeBytes = 64 << 10

// LoadPrivacyNotice reads the notice text when the feature is on. It returns an empty string when it is off. The file
// is resolved relative to the directory of the config file at configPath.
func (c *Config) LoadPrivacyNotice(configPath string) (string, error) {
	p := c.Privacy
	if strings.TrimSpace(p.NoticeVersion) == "" {
		return "", nil
	}
	if strings.TrimSpace(p.NoticeFile) == "" {
		return "", fmt.Errorf("config: privacy.notice_file is required when privacy.notice_version is set")
	}
	file := p.NoticeFile
	if !filepath.IsAbs(file) {
		file = filepath.Join(filepath.Dir(configPath), file)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("config: privacy.notice_file: %w", err)
	}
	if len(raw) > maxPrivacyNoticeBytes {
		return "", fmt.Errorf("config: privacy.notice_file %s is larger than %d bytes", file, maxPrivacyNoticeBytes)
	}
	if strings.TrimSpace(string(raw)) == "" {
		return "", fmt.Errorf("config: privacy.notice_file %s is empty", file)
	}
	return string(raw), nil
}

// RetentionConfig controls how long messages are kept. Channels may set a shorter period of their own; the stricter
// value wins. Files that belong to a deleted message are removed with it.
type RetentionConfig struct {
	// MessagesDays deletes messages (and their files) older than this many days, checked hourly. 0 keeps them for ever.
	MessagesDays int `toml:"messages_days"`
}

// UpdateConfig controls where the server looks for new releases and whether admins are told about them.
type UpdateConfig struct {
	// ManifestURL is the release manifest (see docs/auto-update.md). Point it at a mirror for air-gapped installs;
	// empty means GitHub only.
	ManifestURL string `toml:"manifest_url"`
	// GitHubFallback lets the check fall back to the GitHub releases API when the manifest cannot be reached.
	// Turn it off on networks that cannot reach GitHub.
	GitHubFallback bool `toml:"github_fallback"`
	// NotifyAdmins sends the owner and admins one message from the Cove account per new version.
	NotifyAdmins bool `toml:"notify_admins"`
}

// SessionsConfig controls the active-devices list and the login notices sent from the Cove system account.
type SessionsConfig struct {
	// GeoIPDBPath is an optional MaxMind GeoLite2-City .mmdb file. When set, devices show a city and country;
	// lookups are offline so user IPs never leave the server. Empty means IP only.
	GeoIPDBPath string `toml:"geoip_db_path"`
	// LoginNotifications sends a "new login" message from Cove to the user's chat on each new sign-in.
	LoginNotifications bool `toml:"login_notifications"`
}

// CaptchaConfig is the self-hosted sign-up check: a proof-of-work challenge (ALTCHA) every client solves
// automatically, so mass sign-ups cost CPU time without any third-party service. Both keys can be changed
// live from the admin panel.
type CaptchaConfig struct {
	Enabled bool `toml:"enabled"`
	// Difficulty is "low", "medium" (default) or "high": how much work a client does per sign-up.
	Difficulty string `toml:"difficulty"`
}

// DemoConfig turns the server into a public, abuse-resistant demo. Everything is off by default;
// the limits only apply while Enabled is true. The first account on a fresh server (the owner
// bootstrap) is exempt from the per-IP limit so the operator can always set the instance up.
type DemoConfig struct {
	Enabled bool `toml:"enabled"`
	// MaxUsers caps the total number of accounts; 0 means no cap.
	MaxUsers int `toml:"max_users"`
	// SignupsPerIPPerDay caps new accounts per client IP in any rolling 24h; 0 means no cap.
	SignupsPerIPPerDay int `toml:"signups_per_ip_per_day"`
	// TurnstileSiteKey is the public Cloudflare Turnstile key; the web client renders the widget with it.
	TurnstileSiteKey string `toml:"turnstile_site_key"`
	// TurnstileSecretKey verifies sign-up tokens server-side. Prefer the COVE_TURNSTILE_SECRET_KEY environment
	// variable so the secret stays out of config.toml. The bot check is off unless both keys are set.
	TurnstileSecretKey string `toml:"turnstile_secret_key"`
}
