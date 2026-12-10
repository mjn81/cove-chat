package version

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFromEmbedded(t *testing.T) {
	for in, want := range map[string]string{
		"0.11.14 // x-release-please-version\n": "0.11.14",
		"1.2.3-rc.1\n":                          "1.2.3-rc.1",
		"  2.0.0  ":                             "2.0.0",
		"":                                      "0.0.0",
	} {
		if got := fromEmbedded(in); got != want {
			t.Errorf("fromEmbedded(%q) = %q, want %q", in, got, want)
		}
	}
}

// An unstamped build must report the version of the tree it was built from, not a number nobody updates.
func TestUnstampedVersionIsTheRootVERSION(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "VERSION"))
	if err != nil {
		t.Skipf("the root VERSION file is not part of this checkout (%v)", err)
	}
	if want := strings.TrimSpace(string(raw)); Version != want {
		t.Fatalf("version.Version = %q but VERSION says %q; run `make version/sync`", Version, want)
	}
}
