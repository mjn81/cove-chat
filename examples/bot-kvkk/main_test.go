package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"example.com/cove-bot-kvkk/detect"
)

type posted struct {
	path string
	body outgoing
}

func newTestBot(t *testing.T, l lang, alert string) (*bot, *[]posted, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	var got []posted
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var o outgoing
		_ = json.NewDecoder(r.Body).Decode(&o)
		if r.Header.Get("Authorization") != "Bot tok" {
			t.Errorf("missing bot auth")
		}
		mu.Lock()
		got = append(got, posted{r.URL.Path, o})
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	return &bot{api: &client{base: u, token: "tok", http: srv.Client()}, lang: l, alertChan: alert,
		warnings: newLimiter(time.Minute), now: func() time.Time { return now }}, &got, &mu
}

func msg(id, ch, author, content string) incoming {
	m := incoming{ID: id, ChannelID: ch, Content: content}
	m.Author.Username = author
	return m
}

const tckn = "10000000146"

func TestWarnsWithoutEchoingValue(t *testing.T) {
	b, got, _ := newTestBot(t, "tr", "")
	b.onMessage(context.Background(), msg("m1", "c1", "ayse", "kimlik no: "+tckn))
	if len(*got) != 1 {
		t.Fatalf("want 1 post, got %d", len(*got))
	}
	p := (*got)[0]
	if p.path != "/api/bots/me/channels/c1/messages" || p.body.ReplyToID != "m1" {
		t.Errorf("unexpected post %+v", p)
	}
	if strings.Contains(p.body.Text, tckn) || !strings.Contains(p.body.Text, "T.C. Kimlik") {
		t.Errorf("warning text %q", p.body.Text)
	}
	if len(p.body.Buttons) != 1 || p.body.Buttons[0][0].Label != "Anladım" {
		t.Errorf("buttons %+v", p.body.Buttons)
	}
}

func TestEnglish(t *testing.T) {
	b, got, _ := newTestBot(t, parseLang("EN"), "")
	b.onMessage(context.Background(), msg("m1", "c1", "ayse", "iban TR330006100519786457841326"))
	text := (*got)[0].body.Text
	if !strings.Contains(text, "IBAN") || !strings.Contains(text, "delete") || (*got)[0].body.Buttons[0][0].Label != "Understood" {
		t.Errorf("text %q", text)
	}
}

func TestIgnores(t *testing.T) {
	b, got, _ := newTestBot(t, "tr", "")
	b.onMessage(context.Background(), msg("m1", "c1", "ayse", "merhaba, saat 14:30"))
	bm := msg("m2", "c1", "bot", tckn)
	bm.Author.IsBot = true
	b.onMessage(context.Background(), bm)
	if len(*got) != 0 {
		t.Fatalf("unexpected posts %+v", *got)
	}
}

func TestRateLimitPerAuthorPerChannel(t *testing.T) {
	b, got, _ := newTestBot(t, "tr", "")
	ctx := context.Background()
	b.onMessage(ctx, msg("m1", "c1", "ayse", tckn))
	b.onMessage(ctx, msg("m2", "c1", "ayse", tckn)) // same author, same channel: suppressed
	b.onMessage(ctx, msg("m3", "c2", "ayse", tckn)) // other channel
	b.onMessage(ctx, msg("m4", "c1", "can", tckn))  // other author
	if len(*got) != 3 {
		t.Fatalf("want 3 warnings, got %d", len(*got))
	}
	later := b.now().Add(61 * time.Second)
	b.now = func() time.Time { return later }
	b.onMessage(ctx, msg("m5", "c1", "ayse", tckn))
	if len(*got) != 4 {
		t.Fatalf("want a warning after the window, got %d", len(*got))
	}
}

func TestAlertChannel(t *testing.T) {
	b, got, _ := newTestBot(t, "tr", "ops")
	b.onMessage(context.Background(), msg("m1", "c1", "ayse", "kart 4111 1111 1111 1111"))
	if len(*got) != 2 {
		t.Fatalf("want warning and alert, got %d", len(*got))
	}
	a := (*got)[1]
	if a.path != "/api/bots/me/channels/ops/messages" {
		t.Errorf("alert path %q", a.path)
	}
	for _, want := range []string{"ayse", "c1", "ödeme kartı", "2026-01-02 03:04"} {
		if !strings.Contains(a.body.Text, want) {
			t.Errorf("alert %q lacks %q", a.body.Text, want)
		}
	}
	if strings.Contains(a.body.Text, "4111") {
		t.Errorf("alert echoes the value: %q", a.body.Text)
	}
}

func TestAckButtonEditsWarning(t *testing.T) {
	b, got, _ := newTestBot(t, "tr", "")
	in := interaction{ID: "i1", Token: "t1", Type: "button"}
	in.Data.CustomID = ackID
	b.onInteraction(context.Background(), in)
	if len(*got) != 1 || (*got)[0].path != "/api/interactions/i1/t1/callback" {
		t.Fatalf("unexpected %+v", *got)
	}
}

func TestKindNamesNeverEmpty(t *testing.T) {
	for _, l := range []lang{"tr", "en"} {
		for _, k := range []detect.Kind{detect.TCKN, detect.VKN, detect.IBAN, detect.Card} {
			if l.kindName(k) == "" {
				t.Errorf("%s %s empty", l, k)
			}
		}
	}
}
