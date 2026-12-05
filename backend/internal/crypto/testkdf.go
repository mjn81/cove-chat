package crypto

import (
	"sync/atomic"
	"testing"
)

// cheapKDF makes every Argon2id derivation use the smallest legal cost. It exists so that test suites which register
// hundreds of users and open hundreds of databases do not spend most of their time hashing. Nothing outside a test
// binary can switch it on: there is no configuration or environment path to it, and UseCheapKDFForTests refuses to
// run unless the process is a `go test` binary.
var cheapKDF atomic.Bool

// UseCheapKDFForTests lowers the Argon2id cost for the rest of the process. It panics outside a test binary. Call it
// from TestMain. Hashes made before or after the switch are not interchangeable, so call it before any are stored.
func UseCheapKDFForTests() {
	if !testing.Testing() {
		panic("crypto: UseCheapKDFForTests called outside a test binary")
	}
	cheapKDF.Store(true)
}
