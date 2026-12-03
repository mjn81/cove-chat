package store

import (
	"strings"
	"testing"
)

func TestFoldSearchMatchesTurkishLetters(t *testing.T) {
	for _, c := range []struct{ stored, typed string }{
		{"İstanbul", "istanbul"}, {"IŞIK", "ışık"}, {"Işık", "IŞIK"}, {"Berlin", "BER"},
	} {
		if !strings.Contains(FoldSearch(c.stored), FoldSearch(c.typed)) {
			t.Errorf("%q should match %q", c.typed, c.stored)
		}
	}
}

func TestFoldSearchIgnoresAccentsAndMarks(t *testing.T) {
	for _, c := range []struct{ stored, typed string }{
		{"Çağrı", "cagri"}, {"İŞLEM", "islem"}, {"Öğrenci", "ogrenci"}, {"ёлка", "елка"}, {"Ёлка", "елка"},
		{"فارسی", "فارسی"}, {"كَتَبَ", "كتب"}, {"كتب", "كَتَبَ"},
	} {
		if !strings.Contains(FoldSearch(c.stored), FoldSearch(c.typed)) {
			t.Errorf("%q should match %q", c.typed, c.stored)
		}
	}
	if got := FoldSearch("فارسی"); got != "فارسی" {
		t.Errorf("Persian text changed: %q", got)
	}
}
