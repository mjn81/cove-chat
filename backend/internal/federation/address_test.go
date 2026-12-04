package federation

import (
	"errors"
	"testing"
)

func TestParseAddress(t *testing.T) {
	// The address is "name@server"; the last "@" separates, a leading one is tolerated and ":" is an ordinary character.
	for address, want := range map[string][2]string{
		"aya@chat.example.org":      {"aya", "chat.example.org"},
		" Aya @ CHAT.Example.ORG ":  {"Aya", "chat.example.org"},
		"@aya@chat.example.org":     {"aya", "chat.example.org"},
		"Jane Doe@chat.example.org": {"Jane Doe", "chat.example.org"},
		"tr:old@chat.example.org":   {"tr:old", "chat.example.org"},
	} {
		name, domain, err := ParseAddress(address)
		if err != nil || name != want[0] || domain != want[1] {
			t.Errorf("ParseAddress(%q) = %q, %q, %v; want %q, %q", address, name, domain, err, want[0], want[1])
		}
	}
	for _, address := range []string{
		"", "aya", "aya:", "@chat.example.org", "aya@", "aya@@chat.example.org", "aya@b@chat.example.org",
		"aya:chat.example.org", // the old notation
		"aya@127.0.0.1", "aya@localhost", "aya@-chat.example.org", "aya@chat.example.org:443",
		"ab@chat.example.org", // names have at least three characters
	} {
		if _, _, err := ParseAddress(address); !errors.Is(err, ErrBadAddress) {
			t.Errorf("ParseAddress(%q) was accepted (%v)", address, err)
		}
	}
}
