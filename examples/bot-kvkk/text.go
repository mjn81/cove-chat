package main

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"example.com/cove-bot-kvkk/detect"
)

// lang is the language of the bot's messages: "tr" (default) or "en".
type lang string

func parseLang(s string) lang {
	if strings.EqualFold(strings.TrimSpace(s), "en") {
		return "en"
	}
	return "tr"
}

// kindName names a kind of data in the bot's language. It never contains the value.
func (l lang) kindName(k detect.Kind) string {
	if l == "en" {
		switch k {
		case detect.TCKN:
			return "a Turkish national ID number (T.C. Kimlik No)"
		case detect.VKN:
			return "a tax ID number (VKN)"
		case detect.IBAN:
			return "an IBAN"
		case detect.Card:
			return "a payment card number"
		}
		return "personal data"
	}
	switch k {
	case detect.TCKN:
		return "bir T.C. Kimlik Numarası"
	case detect.VKN:
		return "bir Vergi Kimlik Numarası"
	case detect.IBAN:
		return "bir IBAN"
	case detect.Card:
		return "bir ödeme kartı numarası"
	}
	return "kişisel veri"
}

func (l lang) names(kinds []detect.Kind) string {
	parts := make([]string, len(kinds))
	for i, k := range kinds {
		parts[i] = l.kindName(k)
	}
	if l == "en" {
		return strings.Join(parts, ", ")
	}
	return strings.Join(parts, ", ")
}

// warning is the reply to the author. It names the kinds of data and never repeats a value.
func (l lang) warning(kinds []detect.Kind) string {
	if l == "en" {
		return "This message seems to contain " + l.names(kinds) + ". Personal data should not be shared in chat. " +
			"Please delete the message and send it again without that data."
	}
	return "Bu iletide " + l.names(kinds) + " olduğu görülüyor. Kişisel veriler (KVKK) sohbette paylaşılmamalıdır. " +
		"Lütfen iletiyi silin ve bu veri olmadan yeniden gönderin."
}

func (l lang) ackLabel() string {
	if l == "en" {
		return "Understood"
	}
	return "Anladım"
}

func (l lang) thanks() string {
	if l == "en" {
		return "Thank you."
	}
	return "Teşekkürler."
}

// alert is the optional report for the compliance channel: channel, author, kinds and time, never the value.
func (l lang) alert(channelID, author string, kinds []detect.Kind, at time.Time) string {
	if l == "en" {
		return fmt.Sprintf("KVKK alert: %s shared %s in channel %s at %s.", author, l.names(kinds), channelID, at.UTC().Format("2006-01-02 15:04 UTC"))
	}
	return fmt.Sprintf("KVKK uyarısı: %s, %s kanalında %s paylaştı (%s).", author, channelID, l.names(kinds), at.UTC().Format("2006-01-02 15:04 UTC"))
}

// limiter allows one warning per author per channel per window.
type limiter struct {
	mu     sync.Mutex
	window time.Duration
	last   map[string]time.Time
}

func newLimiter(window time.Duration) *limiter {
	return &limiter{window: window, last: map[string]time.Time{}}
}

// allow reports whether a warning may be sent now, and records it when so.
func (l *limiter) allow(channelID, author string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := channelID + "\x00" + author
	if t, ok := l.last[key]; ok && now.Sub(t) < l.window {
		return false
	}
	l.last[key] = now
	// Forget old entries so the map does not grow without bound.
	for k, t := range l.last {
		if now.Sub(t) >= l.window {
			delete(l.last, k)
		}
	}
	return true
}
