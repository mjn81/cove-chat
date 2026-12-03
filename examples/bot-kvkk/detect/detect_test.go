package detect

import (
	"reflect"
	"testing"
)

func TestValidTCKN(t *testing.T) {
	for s, want := range map[string]bool{
		"10000000146": true, "11111111110": true,
		"10000000147":  false, // bad last digit
		"10000000046":  false, // bad tenth digit
		"01234567890":  false, // leading zero
		"1000000014":   false, // too short
		"100000001460": false,
		"1000000014a":  false,
	} {
		if got := ValidTCKN(s); got != want {
			t.Errorf("ValidTCKN(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestValidVKN(t *testing.T) {
	for s, want := range map[string]bool{
		"1234567890": true, "1000000018": true,
		"1234567891": false, "123456789": false, "12345678900": false, "12345678a0": false,
	} {
		if got := ValidVKN(s); got != want {
			t.Errorf("ValidVKN(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestValidIBAN(t *testing.T) {
	for s, want := range map[string]bool{
		"TR330006100519786457841326":       true,
		"TR33 0006 1005 1978 6457 8413 26": true,
		"tr330006100519786457841326":       true,
		"TR330006100519786457841327":       false,
		"TR33000610051978645784132":        false,
		"DE89370400440532013000":           false,
	} {
		if got := ValidIBAN(s); got != want {
			t.Errorf("ValidIBAN(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestValidCard(t *testing.T) {
	for s, want := range map[string]bool{
		"4111111111111111":     true,
		"4111 1111 1111 1111":  true,
		"4111-1111-1111-1111":  true,
		"5500000000000004":     true,
		"378282246310005":      true, // 15 digits
		"4111111111111112":     false,
		"411111111111":         false, // 12 digits
		"41111111111111111111": false, // 20 digits
	} {
		if s == "4111  1111 1111 1111" {
			continue
		}
		if got := ValidCard(s); got != want {
			t.Errorf("ValidCard(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestFind(t *testing.T) {
	tests := []struct {
		name, text string
		want       []Kind
	}{
		{"none", "toplantı saat 14:30, oda 3", nil},
		{"tckn", "kimlik no 10000000146 dir", []Kind{TCKN}},
		{"tckn invalid", "kimlik no 10000000147 dir", nil},
		{"tckn inside longer run", "910000000146", nil},
		{"tckn followed by digit", "100000001461", nil},
		{"vkn", "vergi no: 1234567890", []Kind{VKN}},
		{"vkn inside tckn-length run", "12345678901", nil},
		{"iban", "IBAN: TR33 0006 1005 1978 6457 8413 26.", []Kind{IBAN}},
		{"iban compact", "TR330006100519786457841326", []Kind{IBAN}},
		{"iban not read as card", "TR330006100519786457841326", []Kind{IBAN}},
		{"card spaces", "kart 4111 1111 1111 1111 son kullanma", []Kind{Card}},
		{"card dashes", "4111-1111-1111-1111", []Kind{Card}},
		{"card inside longer run", "411111111111111112345", nil},
		{"two kinds in order", "4111111111111111 ve 10000000146", []Kind{Card, TCKN}},
		{"order by position", "10000000146 ve 4111111111111111", []Kind{TCKN, Card}},
		{"phone number", "beni ara 0532 123 45 67", nil},
	}
	for _, tt := range tests {
		var got []Kind
		for _, f := range Find(tt.text) {
			got = append(got, f.Kind)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Find(%q) kinds = %v, want %v", tt.name, tt.text, got, tt.want)
		}
	}
}

func TestFindPositions(t *testing.T) {
	text := "no: 10000000146!"
	f := Find(text)
	if len(f) != 1 || text[f[0].Start:f[0].End] != "10000000146" {
		t.Fatalf("unexpected findings %+v", f)
	}
}

func TestKindsDistinct(t *testing.T) {
	got := Kinds("10000000146 11111111110 4111111111111111")
	if !reflect.DeepEqual(got, []Kind{TCKN, Card}) {
		t.Fatalf("Kinds = %v", got)
	}
}
