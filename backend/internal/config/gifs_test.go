package config

import "testing"

func TestGifsConfig(t *testing.T) {
	ok := func(g GifsConfig) GifsConfig {
		if g.Provider == "" {
			g.Provider = "giphy"
		}
		if g.Rating == "" {
			g.Rating = "pg-13"
		}
		return g
	}
	if d := defaults(); d.Gifs.Enabled || d.Gifs.APIKey != "" {
		t.Fatal("GIF search must be off by default and carry no key")
	}
	good := []GifsConfig{
		ok(GifsConfig{}),
		ok(GifsConfig{Enabled: true, APIKey: "k"}),
		ok(GifsConfig{Enabled: true, DevBaseURL: "http://127.0.0.1:4690", DevAllowLoopback: true}),
	}
	for i, g := range good {
		if err := g.validate(); err != nil {
			t.Errorf("good[%d]: %v", i, err)
		}
	}
	bad := map[string]GifsConfig{
		"enabled without key":           ok(GifsConfig{Enabled: true}),
		"unknown provider":              ok(GifsConfig{Provider: "tenor"}),
		"bad rating":                    ok(GifsConfig{Rating: "x"}),
		"base url without dev flag":     ok(GifsConfig{DevBaseURL: "http://127.0.0.1:1"}),
		"base url not loopback":         ok(GifsConfig{DevBaseURL: "http://example.com", DevAllowLoopback: true}),
		"base url private not loopback": ok(GifsConfig{DevBaseURL: "http://10.0.0.1", DevAllowLoopback: true}),
		"negative rate":                 ok(GifsConfig{RatePerMinute: -1}),
	}
	for name, g := range bad {
		if err := g.validate(); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
