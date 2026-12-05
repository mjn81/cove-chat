package crypto

import (
	"runtime"
	"sync/atomic"

	"golang.org/x/crypto/argon2"
)

// Every Argon2id derivation holds its full memory cost while it runs, so a burst of sign-ins would otherwise use that
// many times over and get a small server killed. They take turns instead.
type hashGate struct {
	slots chan struct{}
	// collect frees a finished hash's memory before the next one allocates its own.
	collect bool
}

var gate atomic.Pointer[hashGate]

func init() { LimitHashing(runtime.NumCPU(), false) }

// LimitHashing sets how many password derivations may run at once. With collect, each one's memory is garbage
// collected before the next starts, for hosts with little memory. Call it at start-up.
func LimitHashing(concurrent int, collect bool) {
	gate.Store(&hashGate{slots: make(chan struct{}, max(concurrent, 1)), collect: collect})
}

// IDKey is argon2.IDKey with a 32-byte result, run under the limit set by LimitHashing. All of Cove's Argon2id use
// goes through it.
func IDKey(password, salt []byte, time, memory uint32, threads uint8) []byte {
	g := gate.Load()
	g.slots <- struct{}{}
	defer func() { <-g.slots }()
	if cheapKDF.Load() {
		time, memory, threads = 1, 8, 1 // the smallest legal cost, test binaries only (testkdf.go)
	}
	key := argon2.IDKey(password, salt, time, memory, threads, argonKeyLen)
	if g.collect {
		runtime.GC()
	}
	return key
}
