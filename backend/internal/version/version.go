// Package version exposes the build version of the Cove server.
package version

import (
	_ "embed"
	"strings"
)

// Version is the semantic version of this build. Release builds stamp it with
// -ldflags "-X cove/backend/internal/version.Version=1.2.3" from the root VERSION file. A build that is not stamped
// (plain `go build`, `go run`, `go test`, a Docker build without the VERSION argument) reports the version of the
// source tree instead, see embedded.
var Version string

// embedded is a copy of the repository's root VERSION file. go:embed cannot reach outside this module directory, so
// `make version/sync` keeps the copy up to date (release-please bumps it with the root file) and `make version/check`,
// which CI runs, fails when the two differ. The line carries a marker comment for release-please; only its first
// word is the version.
//
//go:embed embedded.txt
var embedded string

func init() {
	if Version == "" {
		Version = fromEmbedded(embedded)
	}
}

// fromEmbedded returns the version in the embedded file: its first word, so the marker comment is ignored.
func fromEmbedded(content string) string {
	if fields := strings.Fields(content); len(fields) > 0 {
		return fields[0]
	}
	return "0.0.0"
}

// Display returns the human-readable form used in the startup banner, e.g. "Cove v0.11.14".
func Display() string {
	return "Cove v" + Version
}
