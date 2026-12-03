package store

import "strings"

// FoldSearch lower-cases text for matching a search query. The Turkish dotted and dotless i (İ, I, ı, i) all become
// "i", so "istanbul" finds "İstanbul" and "ışık" finds "IŞIK".
func FoldSearch(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), "ı", "i")
}
