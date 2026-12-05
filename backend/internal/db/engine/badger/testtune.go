package badger

import (
	"sync/atomic"
	"testing"
)

// smallFiles makes databases opened afterwards use small value-log files. Badger creates a value log by extending a
// file to twice ValueLogFileSize (2 GiB by default), which is by far the slowest part of opening a database on
// Windows and makes a suite that opens hundreds of them crawl. Nothing outside a test binary can switch it on: there
// is no configuration path to it, and UseSmallFilesForTests refuses to run unless the process is a `go test` binary.
var smallFiles atomic.Bool

// UseSmallFilesForTests makes every database opened for the rest of the process use 32 MiB value-log files. It panics
// outside a test binary. Call it from TestMain.
func UseSmallFilesForTests() {
	if !testing.Testing() {
		panic("badger: UseSmallFilesForTests called outside a test binary")
	}
	smallFiles.Store(true)
}
