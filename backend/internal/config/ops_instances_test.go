package config

import (
	"os"
	"path/filepath"
	"testing"
)

// The instance configs under ops/ are deployed as they are, so a typo must fail here and not on the server.
func TestOpsInstanceConfigsLoad(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "ops", "instances", "*", "config.toml"))
	if err != nil || len(files) == 0 {
		t.Skip("ops/instances not found")
	}
	for _, f := range files {
		name := filepath.Base(filepath.Dir(f))
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			// A copy, because Load writes generated secrets back into the file it reads.
			path := filepath.Join(t.TempDir(), "config.toml")
			if err := os.WriteFile(path, data, 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("COVE_CONFIG", path)
			t.Setenv("COVE_MASTER_PASSWORD", "test-only-master-password")
			cfg, err := Load()
			if err != nil {
				t.Fatalf("ops/instances/%s/config.toml does not load: %v", name, err)
			}
			if name == "official" {
				if !cfg.Federation.Enabled || cfg.Federation.Mode != FederationOpen {
					t.Error("official must have open federation")
				}
				if !cfg.Push.Enabled || !cfg.Bots.Enabled || !cfg.Marketplace.Enabled || !cfg.LinkPreview.Enabled {
					t.Error("official must have push, bots, the marketplace and link previews on")
				}
				if cfg.Demo.Enabled {
					t.Error("official must not run in demo mode")
				}
				if cfg.Voice.WebRTCPortMin != 50400 || cfg.Voice.WebRTCPortMax != 50500 || cfg.Voice.EmbeddedTURNPort != 3479 {
					t.Error("official media ports must be 50400-50500 and TURN 3479")
				}
			}
		})
	}
}
