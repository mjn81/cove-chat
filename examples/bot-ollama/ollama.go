package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// modelTimeout is how long one request to the model may take.
const modelTimeout = 120 * time.Second

// ollama talks to one Ollama server, the configured URL and nothing else.
type ollama struct {
	base    *url.URL
	model   string
	http    *http.Client
	timeout time.Duration
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// chat sends one non-streaming chat request and returns the model's answer.
func (o *ollama) chat(ctx context.Context, system, user string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()
	raw, err := json.Marshal(map[string]any{
		"model":    o.model,
		"stream":   false,
		"messages": []chatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}},
		"options":  map[string]any{"temperature": 0.2},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.base.JoinPath("/api/chat").String(), bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return "", fmt.Errorf("ollama: %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	var out struct {
		Message chatMessage `json:"message"`
		Error   string      `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&out); err != nil {
		return "", err
	}
	if out.Error != "" {
		return "", fmt.Errorf("ollama: %s", out.Error)
	}
	text := strings.TrimSpace(out.Message.Content)
	if text == "" {
		return "", fmt.Errorf("ollama: empty answer")
	}
	return text, nil
}

// ---- Prompts ----------------------------------------------------------------------------------------------------- //

const summarySystem = "Sen bir ekip sohbetini özetleyen yardımcısın. Yalnızca verilen iletilere dayan, bilgi uydurma. " +
	"Cevabı her zaman Türkçe yaz. Önce kısa bir özet ver (en fazla birkaç cümle). Sonra \"Aksiyon maddeleri:\" başlığı altında " +
	"kimin ne yapacağını madde madde yaz; aksiyon yoksa \"Aksiyon maddesi yok.\" yaz."

// historyMessage is one message of the history as the Bot API returns it (only what the prompt needs).
type historyMessage struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Content string    `json:"content"`
	SentAt  time.Time `json:"sent_at"`
	Author  struct {
		Username string `json:"username"`
		IsBot    bool   `json:"is_bot"`
	} `json:"author"`
}

// maxPromptRunes bounds the transcript so a long history fits the model's context; the oldest lines are dropped first.
const maxPromptRunes = 24000

// buildTranscript turns history (newest first, as the API returns it) into a chronological transcript with one line
// per message: "[15:04] name: text". Messages without text are skipped. When the transcript is longer than
// maxPromptRunes the oldest lines are dropped.
func buildTranscript(newestFirst []historyMessage) string {
	msgs := make([]historyMessage, 0, len(newestFirst))
	for _, m := range newestFirst {
		if strings.TrimSpace(m.Content) != "" {
			msgs = append(msgs, m)
		}
	}
	sort.SliceStable(msgs, func(i, j int) bool { return msgs[i].SentAt.Before(msgs[j].SentAt) })
	lines := make([]string, len(msgs))
	for i, m := range msgs {
		text := strings.Join(strings.Fields(m.Content), " ")
		lines[i] = fmt.Sprintf("[%s] %s: %s", m.SentAt.UTC().Format("15:04"), m.Author.Username, text)
	}
	total := 0
	start := len(lines)
	for start > 0 {
		n := utf8.RuneCountInString(lines[start-1]) + 1
		if total+n > maxPromptRunes {
			break
		}
		total += n
		start--
	}
	return strings.Join(lines[start:], "\n")
}

func summaryPrompt(transcript string) string {
	return "Aşağıdaki sohbeti özetle ve aksiyon maddelerini çıkar.\n\n" + transcript
}

// languages maps a language code to its English name for the prompt.
var languages = map[string]string{"tr": "Turkish", "en": "English", "fa": "Persian", "ar": "Arabic", "ru": "Russian"}

func translateSystem(code string) string {
	return "You are a translator. Translate the user's text into " + languages[code] + ". " +
		"Answer with the translation only: no quotes, no notes, no explanation. Keep names, numbers and formatting."
}

// ---- Splitting --------------------------------------------------------------------------------------------------- //

// maxMessageRunes is the size of one posted part; Cove messages may be longer, this keeps them easy to read.
const maxMessageRunes = 3500

// splitMessage cuts text into parts of at most limit runes, preferring paragraph breaks, then line breaks, then
// spaces, and cutting in the middle of a word only when a word is longer than the limit.
func splitMessage(text string, limit int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var parts []string
	for utf8.RuneCountInString(text) > limit {
		runes := []rune(text)
		cut := limit
		window := string(runes[:limit])
		if i := strings.LastIndex(window, "\n\n"); i > 0 {
			cut = utf8.RuneCountInString(window[:i])
		} else if i := strings.LastIndex(window, "\n"); i > 0 {
			cut = utf8.RuneCountInString(window[:i])
		} else if i := strings.LastIndex(window, " "); i > 0 {
			cut = utf8.RuneCountInString(window[:i])
		}
		parts = append(parts, strings.TrimSpace(string(runes[:cut])))
		text = strings.TrimSpace(string(runes[cut:]))
	}
	return append(parts, text)
}
