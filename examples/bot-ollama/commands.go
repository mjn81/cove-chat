package main

import (
	"fmt"
	"strings"
)

const (
	defaultSummaryCount = 50
	maxSummaryCount     = 200
)

// commands is the body of PUT /api/bots/me/commands.
var commands = map[string]any{"commands": []map[string]any{
	{"name": "ozet", "description": "Son iletileri özetle ve aksiyon maddelerini çıkar", "options": []map[string]any{{
		"name": "n", "description": "Kaç ileti okunsun (varsayılan 50, en fazla 200)", "type": "integer", "required": false,
	}}},
	{"name": "ceviri", "description": "Metni çevir", "options": []map[string]any{
		{"name": "dil", "description": "Hedef dil", "type": "string", "required": true, "choices": []map[string]any{
			{"name": "Türkçe", "value": "tr"}, {"name": "English", "value": "en"}, {"name": "فارسی", "value": "fa"},
			{"name": "العربية", "value": "ar"}, {"name": "Русский", "value": "ru"},
		}},
		{"name": "metin", "description": "Çevrilecek metin (birden çok sözcük için tırnak kullanın)", "type": "string", "required": true},
	}},
}}

// parseCount reads the optional message count of /ozet. A missing or non-positive value means the default and a
// value above the maximum is lowered to it. The option arrives as a JSON number.
func parseCount(options map[string]any) int {
	n, ok := options["n"].(float64)
	if !ok || n < 1 {
		return defaultSummaryCount
	}
	if n > maxSummaryCount {
		return maxSummaryCount
	}
	return int(n)
}

// parseTranslate reads the target language code and the text of /ceviri. The language may also be written in
// capitals or with spaces around it.
func parseTranslate(options map[string]any) (code, text string, err error) {
	code, _ = options["dil"].(string)
	code = strings.ToLower(strings.TrimSpace(code))
	if _, ok := languages[code]; !ok {
		return "", "", fmt.Errorf("desteklenen diller: tr, en, fa, ar, ru")
	}
	text, _ = options["metin"].(string)
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "", fmt.Errorf("çevrilecek metin boş")
	}
	return code, text, nil
}

// parseTranslateLine parses "<lang> <text>" as typed after /ceviri, for clients that send the whole line.
func parseTranslateLine(line string) (code, text string, err error) {
	line = strings.TrimSpace(line)
	first, rest, _ := strings.Cut(line, " ")
	return parseTranslate(map[string]any{"dil": first, "metin": rest})
}
