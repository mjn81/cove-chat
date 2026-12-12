package botpkg

import "testing"

func TestValidAllowHost(t *testing.T) {
	good := []string{"example.com", "api.example.com", "*.googleusercontent.com", "*.docs.google.com", "*.example.co.uk", "*.cdn.example.org"}
	bad := []string{
		"*", "*.", "*.com", "*.co.uk", "*.github.io", "*.blogspot.com", "*.localhost", "**.example.com", "*example.com", "a.*.example.com",
		"example.*", "*.*.example.com", "*.example.com:443", "*.127.0.0.1", "*.EXAMPLE.com", "https://example.com", "localhost", "",
	}
	for _, h := range good {
		if why := ValidAllowHost(h); why != "" {
			t.Errorf("%q refused: %s", h, why)
		}
	}
	for _, h := range bad {
		if why := ValidAllowHost(h); why == "" {
			t.Errorf("%q was accepted", h)
		}
	}
}

func TestMatchHost(t *testing.T) {
	for _, c := range []struct {
		entry, host string
		want        bool
	}{
		{"example.com", "example.com", true},
		{"example.com", "a.example.com", false},
		{"*.example.com", "a.example.com", true},
		{"*.example.com", "a.b.example.com", true},
		{"*.example.com", "example.com", false},
		{"*.example.com", "notexample.com", false},
		{"*.example.com", "example.com.evil.org", false},
		{"*.example.com", ".example.com", false},
	} {
		if got := MatchHost(c.entry, c.host); got != c.want {
			t.Errorf("MatchHost(%q, %q) = %v", c.entry, c.host, got)
		}
	}
}
