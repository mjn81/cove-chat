package models

import (
	"encoding/json"
	"time"
)

// Bot package kinds (manifest "kind").
const (
	PackageKindRules     = "rules"
	PackageKindWasm      = "wasm"
	PackageKindRulesWasm = "rules+wasm"
)

// BotPermissions is what a package asks for and what the admin approved: the events it receives, the actions it may
// take, the hosts it may call and how much it may store.
type BotPermissions struct {
	Events       []string `json:"events"`
	Actions      []string `json:"actions"`
	NetworkAllow []string `json:"network_allow"`
	StorageKB    int      `json:"storage_kb"`
}

// BotLimits are the resource limits a code bot runs under (what it asked for, capped by the server's policy).
type BotLimits struct {
	CallMS          int `json:"call_ms"`
	MemoryMB        int `json:"memory_mb"`
	CallsPerMinute  int `json:"calls_per_minute"`
	CPUSecPerMinute int `json:"cpu_sec_per_minute"`
	StorageKB       int `json:"storage_kb"`
	HTTPPerMinute   int `json:"http_per_minute"`
}

// BotUsage is what the runtime measured, saved about every half minute by the node that runs the bot.
type BotUsage struct {
	Calls        int64      `json:"calls"`
	Errors       int64      `json:"errors"`
	Timeouts     int64      `json:"timeouts"`
	Dropped      int64      `json:"dropped"`
	CPUMillis    int64      `json:"cpu_ms"`
	HTTPCalls    int64      `json:"http_calls"`
	MemoryPages  int        `json:"memory_pages"`
	StorageBytes int64      `json:"storage_bytes"`
	LastCallAt   *time.Time `json:"last_call_at,omitempty"`
	LastError    string     `json:"last_error,omitempty"`
	LastErrorAt  *time.Time `json:"last_error_at,omitempty"`
}

// BotPackage is the install record of an uploaded bot: botpkg:{bot_id}. The package's manifest and rules are kept in
// the record; the code (bot.wasm) lives in blob storage under WasmPath. Settings are sealed with the server key.
type BotPackage struct {
	BotID       string `json:"bot_id"`
	PackageID   string `json:"package_id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Homepage    string `json:"homepage,omitempty"`
	Kind        string `json:"kind"`
	// Manifest is the validated manifest.json as uploaded.
	Manifest json.RawMessage `json:"manifest"`
	// Rules is the rules.json of a rules or rules+wasm package.
	Rules json.RawMessage `json:"rules,omitempty"`
	// WasmPath is the blob path of bot.wasm; WasmSHA256 its hex digest.
	WasmPath   string `json:"wasm_path,omitempty"`
	WasmSHA256 string `json:"wasm_sha256,omitempty"`
	// PackageSHA256 is the hex digest of the whole .covebot file.
	PackageSHA256 string `json:"package_sha256"`
	// Signed is true when the package carried a signature that verified against the server's trusted key.
	Signed bool `json:"signed"`

	Approved BotPermissions `json:"approved"`
	Limits   BotLimits      `json:"limits"`
	// SettingsSealed is the settings JSON sealed with the server key (nonce+ciphertext). Never returned as is.
	SettingsSealed []byte `json:"settings_sealed,omitempty"`

	AvatarFileID string `json:"avatar_file_id,omitempty"`
	// InstalledBy is the admin who approved the package; code packages are only ever installed by the owner.
	InstalledBy string `json:"installed_by"`
	// DisabledReason says why the server switched the bot off ("crashes", "timeouts"); empty when an admin did it
	// or it is on.
	DisabledReason string    `json:"disabled_reason,omitempty"`
	InstalledAt    time.Time `json:"installed_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// HasCode reports whether the package runs code.
func (p *BotPackage) HasCode() bool {
	return p.Kind == PackageKindWasm || p.Kind == PackageKindRulesWasm
}

// BotLogLine is one line of a bot's log: botlog:{bot_id}:{sequence}.
type BotLogLine struct {
	At      time.Time `json:"at"`
	Level   string    `json:"level"` // debug, info, warn, error, system
	Message string    `json:"message"`
}

// BotTimer is a timer a code bot set: bottm:{bot_id}:{name}.
type BotTimer struct {
	BotID string `json:"bot_id"`
	Name  string `json:"name"`
	// At is when it fires next; EveryMS makes it repeat.
	At      time.Time `json:"at"`
	EveryMS int64     `json:"every_ms,omitempty"`
	Payload string    `json:"payload,omitempty"`
}
