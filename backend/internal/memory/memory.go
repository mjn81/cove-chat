// Package memory finds out how much memory the server may use, so that a small host or container gets smaller buffers
// instead of being killed by the operating system.
package memory

import (
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

const (
	mib = int64(1 << 20)
	// smallBudget is the largest budget treated as small.
	smallBudget = 1024 * mib
	// perHash is what one Argon2id password hash holds while it runs.
	perHash = 64 * mib
)

// Budget is the memory available to the process in bytes, or 0 when that is not known (not Linux and no GOMEMLIMIT).
// GOMEMLIMIT wins; otherwise it is the smaller of the container's limit and the machine's memory.
func Budget() int64 {
	if l := debug.SetMemoryLimit(-1); l != math.MaxInt64 {
		return l
	}
	return detect(os.ReadFile)
}

func detect(read func(string) ([]byte, error)) int64 {
	var budget int64
	use := func(v int64) {
		if v > 0 && (budget == 0 || v < budget) {
			budget = v
		}
	}
	// cgroup v2, then v1. "max" (no limit) does not parse and is skipped; v1 says "no limit" with a huge number,
	// which the machine's memory below undercuts.
	for _, p := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		if b, err := read(p); err == nil {
			if v, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64); err == nil {
				use(v)
			}
		}
	}
	if b, err := read("/proc/meminfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if f := strings.Fields(line); len(f) >= 2 && f[0] == "MemTotal:" {
				if kb, err := strconv.ParseInt(f[1], 10, 64); err == nil {
					use(kb * 1024)
				}
			}
		}
	}
	return budget
}

// Profile is what the server does differently for a given budget.
type Profile struct {
	// Small asks for small database buffers and for hashing memory to be freed at once.
	Small bool
	// Hashes is how many password hashes may run at the same time.
	Hashes int
	// SoftLimit is the Go runtime's memory limit to set, 0 to leave it alone.
	SoftLimit int64
}

// For picks the profile for a budget on a machine with cpus processors.
func For(budget int64, cpus int) Profile {
	p := Profile{Hashes: max(cpus, 1)}
	if budget <= 0 {
		return p
	}
	// A quarter of the budget for password hashing, at least one at a time.
	p.Hashes = int(min(int64(p.Hashes), max(budget/4/perHash, 1)))
	if budget <= smallBudget {
		p.Small = true
		p.SoftLimit = budget / 100 * 85
	}
	return p
}
