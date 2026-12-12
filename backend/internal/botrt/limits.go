// Package botrt runs uploaded code bots: WebAssembly modules in a wazero sandbox that can only act through the
// versioned host API (module "cove_v1"). See docs/design/bot-packages.md.
package botrt

import (
	"cove/backend/internal/botpkg"
	"cove/backend/internal/config"
	"cove/backend/internal/models"
)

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
		HTTPPerMinute:   pick(a.HTTPPerMinute, pol.DefaultHTTPPerMinute, pol.MaxHTTPPerMinute),
	}
}

// Clamp re-applies the server's current maximums to the limits an installed bot was granted earlier, so changing a
// maximum in the admin panel takes effect for bots that are already installed.
//
// Lowering a maximum lowers what a bot gets. Raising one lifts a bot only as far as it asked (in its manifest, which
// the admin saw at install; storage is the approved storage): a bot that asked for more than the old maximum
// allowed now gets up to what it asked for, and never more. A limit the bot did not ask for keeps the value it was
// granted, so changing a default or a maximum never hands it more than it was given.
func Clamp(l models.BotLimits, asked *botpkg.Limits, perm models.BotPermissions, pol config.BotUploadsConfig) models.BotLimits {
	var a botpkg.Limits
	if asked != nil {
		a = *asked
	}
	apply := func(granted, want, limit int) int {
		if want > 0 {
			return min(want, limit) // what it asked for, as far as the maximum now allows
		}
		return min(max(granted, 1), limit)
	}
	out := models.BotLimits{
		CallMS:          apply(l.CallMS, a.CallMS, pol.MaxCallMS),
		MemoryMB:        apply(l.MemoryMB, a.MemoryMB, pol.MaxMemoryMB),
		CallsPerMinute:  apply(l.CallsPerMinute, a.CallsPerMinute, pol.MaxCallsPerMinute),
		CPUSecPerMinute: apply(l.CPUSecPerMinute, a.CPUSecPerMinute, pol.MaxCPUSecPerMinute),
		HTTPPerMinute:   apply(l.HTTPPerMinute, a.HTTPPerMinute, pol.MaxHTTPPerMinute),
		StorageKB:       l.StorageKB,
	}
	if perm.StorageKB > 0 {
		out.StorageKB = min(perm.StorageKB, pol.MaxStorageKB)
	}
	out.StorageKB = min(out.StorageKB, pol.MaxStorageKB)
	return out
}
