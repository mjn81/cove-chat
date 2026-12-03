package store

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// turkishI maps the Turkish dotted and dotless capital and small i onto a plain "i".
var turkishI = strings.NewReplacer("İ", "i", "ı", "i")

// FoldSearch normalises text for matching a search query. The Turkish dotted and dotless i (İ, I, ı, i) all become
// "i", the text is lower-cased, decomposed (NFD), stripped of combining marks (Turkish cedilla and breve, Russian
// breve, Arabic harakat) and recomposed (NFC). So "cagri" finds "Çağrı", "ёлка" is found by "елка" and an Arabic
// word with harakat is found without them. Persian letters without marks are left unchanged.
func FoldSearch(s string) string {
	s = strings.ToLower(turkishI.Replace(s))
	s = norm.NFD.String(s)
	s = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, s)
	return norm.NFC.String(s)
}
