// Package botrt runs uploaded code bots: WebAssembly modules in a wazero sandbox that can only act through the
// versioned host API (module "cove_v1"). See docs/design/bot-packages.md.
package botrt

import (
	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
)

// DefaultHTTPPerMinute is how many http_fetch calls a bot may make a minute when it does not ask.
const DefaultHTTPPerMinute = 60

// MaxHTTPPerMinute is the hard cap on http_fetch calls a minute, whatever a package asks.
const MaxHTTPPerMinute = 300

// Grant works out the limits a package runs under: what it asked for, capped by the server's maximum, and the
// server's default for what it left out. storage is the approved storage_kb.
func Grant(asked *botpkg.Limits, perm models.BotPermissions, pol config.BotUploadsConfig) models.BotLimits {
	pick := func(want, def, max int) int {
		if want <= 0 {
			want = def
		}
		return min(want, max)
	}
	var a botpkg.Limits
	if asked != nil {
		a = *asked
	}
	storage := perm.StorageKB
	if storage > 0 {
		storage = min(storage, pol.MaxStorageKB)
	}
	return models.BotLimits{
		CallMS:          pick(a.CallMS, pol.DefaultCallMS, pol.MaxCallMS),
		MemoryMB:        pick(a.MemoryMB, pol.DefaultMemoryMB, pol.MaxMemoryMB),
		CallsPerMinute:  pick(a.CallsPerMinute, pol.DefaultCallsPerMinute, pol.MaxCallsPerMinute),
		CPUSecPerMinute: pick(a.CPUSecPerMinute, pol.DefaultCPUSecPerMinute, pol.MaxCPUSecPerMinute),
		StorageKB:       storage,
		HTTPPerMinute:   pick(a.HTTPPerMinute, DefaultHTTPPerMinute, MaxHTTPPerMinute),
	}
}

// Clamp re-applies the server's current maximum to limits granted earlier, so lowering a maximum in the admin panel
// takes effect for bots that are already installed.
func Clamp(l models.BotLimits, pol config.BotUploadsConfig) models.BotLimits {
	l.CallMS = min(max(l.CallMS, 1), pol.MaxCallMS)
	l.MemoryMB = min(max(l.MemoryMB, 1), pol.MaxMemoryMB)
	l.CallsPerMinute = min(max(l.CallsPerMinute, 1), pol.MaxCallsPerMinute)
	l.CPUSecPerMinute = min(max(l.CPUSecPerMinute, 1), pol.MaxCPUSecPerMinute)
	l.StorageKB = min(l.StorageKB, pol.MaxStorageKB)
	l.HTTPPerMinute = min(max(l.HTTPPerMinute, 1), MaxHTTPPerMinute)
	return l
}
