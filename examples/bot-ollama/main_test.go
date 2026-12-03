package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

func at(h, m int) time.Time { return time.Date(2026, 3, 4, h, m, 0, 0, time.UTC) }

func hm(id, author, text string, t time.Time) historyMessage {
	m := historyMessage{ID: id, Content: text, SentAt: t}
	m.Author.Username = author
	return m
}

func TestBuildTranscriptChronologicalWithNames(t *testing.T) {
	newestFirst := []historyMessage{
		hm("3", "can", "tamam, yarın bakarım", at(10, 7)),
		hm("2", "ayse", "rapor\nhazır mı?", at(10, 5)),
		hm("x", "bot", "   ", at(10, 4)), // no text: skipped
		hm("1", "can", "günaydın", at(10, 1)),
	}
	got := buildTranscript(newestFirst)
	want := "[10:01] can: günaydın\n[10:05] ayse: rapor hazır mı?\n[10:07] can: tamam, yarın bakarım"
	if got != want {
		t.Errorf("transcript:\n%s\nwant:\n%s", got, want)
	}
}

func TestBuildTranscriptDropsOldestWhenTooLong(t *testing.T) {
	long := strings.Repeat("a", 9000)
	got := buildTranscript([]historyMessage{
		hm("3", "c", long, at(10, 3)), hm("2", "b", long, at(10, 2)), hm("1", "a", long, at(10, 1)),
	})
	if utf8.RuneCountInString(got) > maxPromptRunes {
		t.Fatalf("transcript has %d runes", utf8.RuneCountInString(got))
	}
	if strings.Contains(got, " a: ") || !strings.Contains(got, " c: ") {
		t.Errorf("expected the oldest message dropped and the newest kept")
	}
}

func TestSplitMessage(t *testing.T) {
	if parts := splitMessage("kısa", 100); !reflect.DeepEqual(parts, []string{"kısa"}) {
		t.Errorf("short: %v", parts)
	}
	if parts := splitMessage("  ", 100); parts != nil {
		t.Errorf("blank: %v", parts)
	}
	text := "Özet birinci paragraf.\n\nİkinci paragraf burada.\n\nÜçüncü."
	parts := splitMessage(text, 30)
	if len(parts) < 2 {
		t.Fatalf("want several parts, got %v", parts)
	}
	for _, p := range parts {
		if utf8.RuneCountInString(p) > 30 || p == "" {
			t.Errorf("bad part %q", p)
		}
	}
	if strings.Join(parts, "\n\n") != text {
		t.Errorf("parts do not rebuild the text: %q", parts)
	}
	// A word longer than the limit is cut, and multi-byte letters stay whole.
	for _, p := range splitMessage(strings.Repeat("ğ", 25), 10) {
		if !utf8.ValidString(p) || utf8.RuneCountInString(p) > 10 {
			t.Errorf("bad cut %q", p)
		}
	}
}

func TestParseCount(t *testing.T) {
	for in, want := range map[any]int{nil: 50, float64(10): 10, float64(0): 50, float64(-3): 50, float64(200): 200, float64(5000): 200, "x": 50} {
		opts := map[string]any{}
		if in != nil {
			opts["n"] = in
		}
		if got := parseCount(opts); got != want {
			t.Errorf("parseCount(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestParseTranslate(t *testing.T) {
	code, text, err := parseTranslate(map[string]any{"dil": " EN ", "metin": " merhaba dünya "})
	if err != nil || code != "en" || text != "merhaba dünya" {
		t.Errorf("got %q %q %v", code, text, err)
	}
	for _, bad := range []map[string]any{{"dil": "de", "metin": "x"}, {"dil": "tr", "metin": " "}, {"metin": "x"}, {}} {
		if _, _, err := parseTranslate(bad); err == nil {
			t.Errorf("expected an error for %v", bad)
		}
	}
	code, text, err = parseTranslateLine("fa Günaydın arkadaşlar")
	if err != nil || code != "fa" || text != "Günaydın arkadaşlar" {
		t.Errorf("line: %q %q %v", code, text, err)
	}
	if _, _, err := parseTranslateLine("ru"); err == nil {
		t.Error("expected an error for a line without text")
	}
}

// ---- fake servers -------------------------------------------------------------------------------------------------- //

type fakeOllama struct {
	mu       sync.Mutex
	requests []map[string]any
	answer   string
	status   int
	delay    time.Duration
}

func (f *fakeOllama) start(t *testing.T) *url.URL {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.mu.Lock()
		f.requests = append(f.requests, body)
		f.mu.Unlock()
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		time.Sleep(f.delay)
		if f.status != 0 {
			http.Error(w, "boom", f.status)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]string{"role": "assistant", "content": f.answer}})
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return u
}

type fakeCove struct {
	mu        sync.Mutex
	posts     []string // texts posted as the bot
	callbacks []string // texts of interaction answers
	history   []historyMessage
	pages     int
	failing   bool
}

func (f *fakeCove) start(t *testing.T) *url.URL {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/messages"):
			if f.failing {
				http.Error(w, "no", http.StatusForbidden)
				return
			}
			f.pages++
			limit := 50
			if l := r.URL.Query().Get("limit"); l != "" {
				var n int
				_ = json.Unmarshal([]byte(l), &n)
				limit = n
			}
			start := 0
			if c := r.URL.Query().Get("cursor"); c != "" {
				_ = json.Unmarshal([]byte(c), &start)
			}
			end := min(start+limit, len(f.history))
			out := map[string]any{"items": f.history[start:end]}
			if end < len(f.history) {
				out["next_cursor"] = strconv.Itoa(end)
			}
			_ = json.NewEncoder(w).Encode(out)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/callback"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			f.callbacks = append(f.callbacks, b["text"].(string))
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/messages"):
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			f.posts = append(f.posts, b["text"].(string))
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	return u
}

func newBot(cove, oll *url.URL) *bot {
	return &bot{
		api:   &client{base: cove, token: "tok", http: &http.Client{Timeout: 5 * time.Second}},
		model: &ollama{base: oll, model: "test-model", http: &http.Client{}, timeout: 2 * time.Second},
		busy:  make(chan struct{}, 1),
	}
}

func cmd(name string, opts map[string]any) interaction {
	in := interaction{ID: "i1", Token: "t1", Type: "command", ChannelID: "c1"}
	in.Data.Name = name
	in.Data.Options = opts
	return in
}

func TestSummaryEndToEnd(t *testing.T) {
	cove := &fakeCove{history: []historyMessage{
		hm("2", "ayse", "toplantı notlarını gönderir misin?", at(9, 5)),
		hm("1", "can", "toplantı 10'da", at(9, 1)),
	}}
	oll := &fakeOllama{answer: "Özet: toplantı 10'da.\n\nAksiyon maddeleri:\n- Ayşe notları gönderecek."}
	b := newBot(cove.start(t), oll.start(t))
	b.handle(context.Background(), event{Type: "interaction_create", Payload: mustJSON(cmd("ozet", map[string]any{"n": float64(2)}))})

	if len(cove.callbacks) != 1 || len(cove.posts) != 1 || !strings.Contains(cove.posts[0], "Aksiyon maddeleri") {
		t.Fatalf("callbacks %v posts %v", cove.callbacks, cove.posts)
	}
	if len(oll.requests) != 1 {
		t.Fatalf("want one model call, got %d", len(oll.requests))
	}
	req := oll.requests[0]
	if req["model"] != "test-model" || req["stream"] != false {
		t.Errorf("request %v", req)
	}
	msgs := req["messages"].([]any)
	user := msgs[1].(map[string]any)["content"].(string)
	if strings.Index(user, "can: toplantı") > strings.Index(user, "ayse: toplantı") {
		t.Errorf("history is not chronological:\n%s", user)
	}
	if !strings.Contains(msgs[0].(map[string]any)["content"].(string), "Aksiyon maddeleri") {
		t.Errorf("system prompt lacks the action items instruction")
	}
}

func TestSummaryPagesHistory(t *testing.T) {
	cove := &fakeCove{}
	for i := 0; i < 150; i++ {
		cove.history = append(cove.history, hm("m", "u", "ileti", at(9, 0)))
	}
	oll := &fakeOllama{answer: "ok"}
	b := newBot(cove.start(t), oll.start(t))
	h, err := b.fetchHistory(context.Background(), "c1", 120)
	if err != nil || len(h) != 120 || cove.pages != 2 {
		t.Fatalf("len %d pages %d err %v", len(h), cove.pages, err)
	}
}

func TestSummarySplitsLongAnswer(t *testing.T) {
	cove := &fakeCove{history: []historyMessage{hm("1", "can", "merhaba", at(9, 1))}}
	oll := &fakeOllama{answer: strings.Repeat("Uzun bir cümle. ", 600)}
	b := newBot(cove.start(t), oll.start(t))
	b.summarize(context.Background(), cmd("ozet", nil))
	if len(cove.posts) < 2 {
		t.Fatalf("want several posts, got %d", len(cove.posts))
	}
	for _, p := range cove.posts {
		if utf8.RuneCountInString(p) > maxMessageRunes {
			t.Errorf("part of %d runes", utf8.RuneCountInString(p))
		}
	}
}

func TestSummaryErrors(t *testing.T) {
	// model returns 500
	cove := &fakeCove{history: []historyMessage{hm("1", "can", "merhaba", at(9, 1))}}
	oll := &fakeOllama{status: 500}
	b := newBot(cove.start(t), oll.start(t))
	b.summarize(context.Background(), cmd("ozet", nil))
	if len(cove.posts) != 1 || cove.posts[0] != errModel {
		t.Errorf("posts %v", cove.posts)
	}
	// history cannot be read: the model is never called
	cove2 := &fakeCove{failing: true}
	oll2 := &fakeOllama{answer: "x"}
	b2 := newBot(cove2.start(t), oll2.start(t))
	b2.summarize(context.Background(), cmd("ozet", nil))
	if len(cove2.posts) != 1 || cove2.posts[0] != errHistory || len(oll2.requests) != 0 {
		t.Errorf("posts %v, model calls %d", cove2.posts, len(oll2.requests))
	}
	// empty history
	cove3 := &fakeCove{}
	b3 := newBot(cove3.start(t), (&fakeOllama{answer: "x"}).start(t))
	b3.summarize(context.Background(), cmd("ozet", nil))
	if len(cove3.posts) != 1 || cove3.posts[0] != errEmpty {
		t.Errorf("posts %v", cove3.posts)
	}
}

func TestModelTimeout(t *testing.T) {
	cove := &fakeCove{}
	oll := &fakeOllama{answer: "gec", delay: 300 * time.Millisecond}
	b := newBot(cove.start(t), oll.start(t))
	b.model.timeout = 50 * time.Millisecond
	b.translate(context.Background(), cmd("ceviri", map[string]any{"dil": "en", "metin": "merhaba"}))
	if len(cove.posts) != 1 || cove.posts[0] != errModel {
		t.Errorf("posts %v", cove.posts)
	}
	if modelTimeout != 120*time.Second {
		t.Errorf("modelTimeout = %s", modelTimeout)
	}
}

func TestTranslate(t *testing.T) {
	cove := &fakeCove{}
	oll := &fakeOllama{answer: "Hello world"}
	b := newBot(cove.start(t), oll.start(t))
	b.handle(context.Background(), event{Type: "interaction_create", Payload: mustJSON(cmd("ceviri", map[string]any{"dil": "en", "metin": "merhaba dünya"}))})
	if len(cove.posts) != 1 || cove.posts[0] != "Hello world" {
		t.Fatalf("posts %v", cove.posts)
	}
	msgs := oll.requests[0]["messages"].([]any)
	if !strings.Contains(msgs[0].(map[string]any)["content"].(string), "English") || msgs[1].(map[string]any)["content"] != "merhaba dünya" {
		t.Errorf("messages %v", msgs)
	}
}

func TestTranslateUsageError(t *testing.T) {
	cove := &fakeCove{}
	oll := &fakeOllama{answer: "x"}
	b := newBot(cove.start(t), oll.start(t))
	b.translate(context.Background(), cmd("ceviri", map[string]any{"dil": "de", "metin": "x"}))
	if len(cove.callbacks) != 1 || !strings.HasPrefix(cove.callbacks[0], "Kullanım:") || len(oll.requests) != 0 {
		t.Errorf("callbacks %v, model calls %d", cove.callbacks, len(oll.requests))
	}
}

func TestIgnoresOtherEvents(t *testing.T) {
	cove := &fakeCove{}
	oll := &fakeOllama{answer: "x"}
	b := newBot(cove.start(t), oll.start(t))
	b.handle(context.Background(), event{Type: "message_create", Payload: []byte(`{}`)})
	in := cmd("ozet", nil)
	in.Type = "button"
	b.handle(context.Background(), event{Type: "interaction_create", Payload: mustJSON(in)})
	if len(cove.callbacks)+len(cove.posts)+len(oll.requests) != 0 {
		t.Errorf("unexpected activity")
	}
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return raw
}
