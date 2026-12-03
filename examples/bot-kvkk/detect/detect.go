// Package detect finds Turkish personal-data identifiers in text with rules only: the T.C. Kimlik No, the vergi
// kimlik numarası (VKN), a Turkish IBAN and payment card numbers. Each candidate is checked with its official
// checksum, so ordinary numbers rarely match, and a number inside a longer run of digits never does.
//
// The functions are pure and never return the matched text, only its kind and position, so callers cannot echo a
// value by accident.
package detect

import (
	"regexp"
	"strings"
)

// Kind names a type of personal data.
type Kind string

// The kinds Find reports.
const (
	TCKN Kind = "tckn" // T.C. Kimlik No
	VKN  Kind = "vkn"  // Vergi Kimlik Numarası
	IBAN Kind = "iban" // Turkish IBAN
	Card Kind = "card" // payment card number
)

// Finding is one match: its kind and where it sits in the text (byte offsets). It does not carry the value.
type Finding struct {
	Kind       Kind
	Start, End int
}

var (
	digitRun  = regexp.MustCompile(`[0-9]+`)
	ibanShape = regexp.MustCompile(`(?i)TR[0-9]{2}(?: ?[0-9]{4}){5} ?[0-9]{2}`)
)

// Find returns every identifier in text that passes its checksum, in order of position. A value inside a longer run
// of digits is ignored: "9" + a valid TC number is not reported.
func Find(text string) []Finding {
	var out []Finding

	// IBANs first; their spans are blanked so their digit groups are not also read as a card number.
	masked := []byte(text)
	for _, loc := range ibanShape.FindAllStringIndex(text, -1) {
		if boundaryOK(text, loc[0], loc[1]) && ValidIBAN(text[loc[0]:loc[1]]) {
			out = append(out, Finding{IBAN, loc[0], loc[1]})
			for i := loc[0]; i < loc[1]; i++ {
				masked[i] = ' '
			}
		}
	}
	rest := string(masked)

	for _, loc := range digitRun.FindAllStringIndex(rest, -1) {
		run := rest[loc[0]:loc[1]]
		switch len(run) {
		case 11:
			if ValidTCKN(run) {
				out = append(out, Finding{TCKN, loc[0], loc[1]})
			}
		case 10:
			if ValidVKN(run) {
				out = append(out, Finding{VKN, loc[0], loc[1]})
			}
		}
	}
	out = append(out, findCards(rest)...)
	// Keep position order.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Start < out[j-1].Start; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Kinds returns the distinct kinds found in text, in order of first appearance.
func Kinds(text string) []Kind {
	seen := map[Kind]bool{}
	var kinds []Kind
	for _, f := range Find(text) {
		if !seen[f.Kind] {
			seen[f.Kind] = true
			kinds = append(kinds, f.Kind)
		}
	}
	return kinds
}

// boundaryOK reports that the match is not glued to more letters or digits on either side.
func boundaryOK(s string, start, end int) bool {
	isWord := func(b byte) bool { return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }
	return (start == 0 || !isWord(s[start-1])) && (end >= len(s) || !isWord(s[end]))
}

func digits(s string) []int {
	d := make([]int, 0, len(s))
	for _, r := range s {
		if r < '0' || r > '9' {
			return nil
		}
		d = append(d, int(r-'0'))
	}
	return d
}

// ValidTCKN checks a T.C. Kimlik No: 11 digits, the first not 0, and the official checksums for digits 10 and 11.
func ValidTCKN(s string) bool {
	d := digits(s)
	if len(d) != 11 || d[0] == 0 {
		return false
	}
	odd := d[0] + d[2] + d[4] + d[6] + d[8]
	even := d[1] + d[3] + d[5] + d[7]
	if ((odd*7-even)%10+10)%10 != d[9] {
		return false
	}
	sum := 0
	for _, v := range d[:10] {
		sum += v
	}
	return sum%10 == d[10]
}

// ValidVKN checks a vergi kimlik numarası: 10 digits and the GİB check digit.
func ValidVKN(s string) bool {
	d := digits(s)
	if len(d) != 10 {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		t := (d[i] + (9 - i)) % 10
		if t != 0 {
			t = (t * pow2mod9(9-i)) % 9
			if t == 0 {
				t = 9
			}
		}
		sum += t
	}
	return (10-sum%10)%10 == d[9]
}

// pow2mod9 returns 2^n mod 9.
func pow2mod9(n int) int {
	r := 1
	for i := 0; i < n; i++ {
		r = r * 2 % 9
	}
	return r
}

// ValidIBAN checks a Turkish IBAN: "TR" and 24 digits (spaces allowed, any case) with a valid mod-97 checksum.
func ValidIBAN(s string) bool {
	s = strings.ToUpper(strings.ReplaceAll(s, " ", ""))
	if len(s) != 26 || !strings.HasPrefix(s, "TR") || digits(s[2:]) == nil {
		return false
	}
	// Move the first four characters to the end and read letters as numbers (T=29, R=27).
	rearranged := s[4:] + "2927" + s[2:4]
	rem := 0
	for _, r := range rearranged {
		rem = (rem*10 + int(r-'0')) % 97
	}
	return rem == 1
}

// ValidCard checks a payment card number: 13 to 19 digits, single spaces or dashes allowed between digits, and the
// Luhn checksum.
func ValidCard(s string) bool {
	var d []int
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			d = append(d, int(r-'0'))
		case r == ' ' || r == '-':
		default:
			return false
		}
	}
	if len(d) < 13 || len(d) > 19 {
		return false
	}
	sum := 0
	for i := range d {
		v := d[len(d)-1-i]
		if i%2 == 1 {
			v *= 2
			if v > 9 {
				v -= 9
			}
		}
		sum += v
	}
	return sum%10 == 0
}

// findCards looks for card numbers written as groups of digits joined by single spaces or dashes. Groups are whole
// digit runs, so a number is never cut out of a longer run; every consecutive range of groups holding 13 to 19 digits
// is tried, and a range that passes Luhn is reported once, the earliest and longest first.
func findCards(s string) []Finding {
	runs := digitRun.FindAllStringIndex(s, -1)
	var out []Finding
	for i := 0; i < len(runs); i++ {
		best := -1
		count := 0
		for j := i; j < len(runs); j++ {
			if j > i && !singleSep(s[runs[j-1][1]:runs[j][0]]) {
				break
			}
			count += runs[j][1] - runs[j][0]
			if count > 19 {
				break
			}
			if count >= 13 && ValidCard(s[runs[i][0]:runs[j][1]]) {
				best = j
			}
		}
		if best >= 0 {
			out = append(out, Finding{Card, runs[i][0], runs[best][1]})
			for i < best {
				i++
			}
		}
	}
	return out
}

func singleSep(sep string) bool { return sep == " " || sep == "-" }
