package marketplace

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const websiteCatalog = "../../../website/public/marketplace/v1/catalog.json"

func readWebsiteCatalog(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(websiteCatalog)
	if err != nil {
		t.Skipf("website catalog not available: %v", err)
	}
	return b
}

func TestShippedCatalogIsValid(t *testing.T) {
	t.Parallel()
	var c Catalog
	if err := json.Unmarshal(readWebsiteCatalog(t), &c); err != nil {
		t.Fatal(err)
	}
	good, problems := ValidateCatalog(&c)
	if len(problems) != 0 {
		t.Fatalf("catalog problems: %v", problems)
	}
	if len(good) < 6 || len(good) > 8 {
		t.Fatalf("expected 6-8 starter bots, got %d", len(good))
	}
	kinds := map[string]bool{}
	for _, e := range good {
		kinds[e.Kind] = true
		if _, err := os.Stat(filepath.Join(filepath.Dir(websiteCatalog), e.Avatar)); err != nil {
			t.Errorf("%s: avatar %s is missing", e.ID, e.Avatar)
		}
		for _, lang := range []string{"fa", "ar", "ru", "tr"} {
			tr := e.Translations[lang]
			if tr.Name == "" || tr.Short == "" || tr.Long == "" {
				t.Errorf("%s: translation %s is incomplete", e.ID, lang)
			}
			// every config label is translated too
			for _, f := range e.Definition.Config {
				if tr.Config[f.Key] == "" {
					t.Errorf("%s: %s has no %s label", e.ID, f.Key, lang)
				}
				for _, o := range f.Options {
					if tr.Config[f.Key+"."+o.Value] == "" {
						t.Errorf("%s: option %s.%s has no %s label", e.ID, f.Key, o.Value, lang)
					}
				}
			}
		}
		// A definition's own defaults must validate as a whole install config unless it has required fields without one.
		if _, err := e.Definition.ValidateConfig(nil, nil); err != nil {
			var ce *ConfigError
			if !errors.As(err, &ce) || ce.Reason != ReasonRequired {
				t.Errorf("%s: defaults do not validate: %v", e.ID, err)
			}
		}
	}
	for _, k := range []string{KindCommands, KindWelcome, KindScheduled, KindRSS, KindPoll} {
		if !kinds[k] {
			t.Errorf("no starter bot of kind %s", k)
		}
	}
}

func TestBuiltinSnapshotMatchesTheWebsiteCatalog(t *testing.T) {
	t.Parallel()
	if !bytes.Equal(BuiltinCatalogBytes(), readWebsiteCatalog(t)) {
		t.Fatal("backend/internal/marketplace/snapshot/catalog.json differs from website/public/marketplace/v1/catalog.json; run scripts/sync-marketplace-snapshot.mjs")
	}
	r := Builtin()
	if r.Source != SourceBuiltin || len(r.Entries) < 6 {
		t.Fatalf("builtin = %+v", r)
	}
	// Every avatar is embedded, and is the file the website publishes.
	for _, e := range r.Entries {
		want, err := os.ReadFile(filepath.Join(filepath.Dir(websiteCatalog), e.Avatar))
		if err != nil {
			t.Fatal(err)
		}
		if got := BuiltinAvatar(e.Avatar); !bytes.Equal(got, want) {
			t.Errorf("%s: embedded avatar %s differs from the website's; run scripts/sync-marketplace-snapshot.mjs", e.ID, e.Avatar)
		}
	}
}

func TestAvatarsAreFetchedCachedAndChecked(t *testing.T) {
	t.Parallel()
	good := BuiltinAvatar("dice.png")
	if good == nil {
		t.Fatal("no embedded dice.png")
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		switch {
		case strings.HasSuffix(r.URL.Path, "dice.png"):
			_, _ = w.Write([]byte("<svg onload=alert(1)/>")) // not a PNG: never stored or served as one
		case strings.HasSuffix(r.URL.Path, "faq.png"):
			_, _ = w.Write(good)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	s := &Source{Settings: func() Settings { return Settings{Enabled: true, URL: srv.URL + "/v1/catalog.json"} }}
	res := Result{Source: SourceRemote, BaseURL: srv.URL + "/v1/"}
	ctx := context.Background()
	if !bytes.Equal(s.Avatar(ctx, res, "faq.png"), good) {
		t.Fatal("remote avatar not returned")
	}
	if !bytes.Equal(s.Avatar(ctx, res, "faq.png"), good) || hits.Load() != 1 {
		t.Fatalf("not cached: %d requests", hits.Load())
	}
	// A bad image on the site falls back to the embedded one, a missing one with no embedded copy to nothing.
	if !bytes.Equal(s.Avatar(ctx, res, "dice.png"), good) {
		t.Fatal("bad remote avatar must fall back to the embedded one")
	}
	if s.Avatar(ctx, res, "nowhere.png") != nil {
		t.Fatal("unknown avatar must be nil")
	}
	if !bytes.Equal(s.Avatar(ctx, Result{Source: SourceBuiltin}, "dice.png"), good) {
		t.Fatal("built-in avatar")
	}
}

func TestVersions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		want int
	}{{"1.0.0", "1.0.0", 0}, {"1.0.1", "1.0.0", 1}, {"1.2.0", "1.10.0", -1}, {"2.0.0", "1.99.99", 1}, {"v0.11.13", "0.12.0", -1}} {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%s,%s)=%d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
	e := Entry{MinServerVersion: "0.12.0"}
	if e.Compatible("0.11.13") || !e.Compatible("0.12.0") || !e.Compatible("1.0.0") || !e.Compatible("dev") {
		t.Error("Compatible is wrong")
	}
}

func goodEntry() Entry {
	return Entry{
		ID: "dev.example.test", Name: "Test", Username: "testbot", Short: "short", Long: "long", Author: "me", Version: "1.0.0",
		Category: "fun", Avatar: "t.svg", Kind: KindCommands,
		Definition: Definition{Commands: []Command{{Name: "hi", Description: "say hi", Reply: "hi"}}},
	}
}

func TestEntryValidation(t *testing.T) {
	t.Parallel()
	if err := (func() error { e := goodEntry(); return e.Validate() })(); err != nil {
		t.Fatalf("good entry: %v", err)
	}
	bad := map[string]func(e *Entry){
		"id":       func(e *Entry) { e.ID = "Not An Id" },
		"username": func(e *Entry) { e.Username = "A" },
		"version":  func(e *Entry) { e.Version = "one" },
		"category": func(e *Entry) { e.Category = "crypto" },
		"avatar":   func(e *Entry) { e.Avatar = "../../etc/passwd" },
		"kind":     func(e *Entry) { e.Kind = "script" },
		"no reply": func(e *Entry) { e.Definition.Commands[0].Reply = "" },
		"two polls": func(e *Entry) {
			e.Kind = KindPoll
			e.Definition.Commands = append(e.Definition.Commands, Command{Name: "b", Description: "b"})
		},
		"welcome without template": func(e *Entry) { e.Kind = KindWelcome },
		"scheduled without time": func(e *Entry) {
			e.Kind = KindScheduled
			e.Definition.Template = "x"
			e.Definition.Schedule = &Schedule{Mode: "recurring"}
		},
		"bad field type":            func(e *Entry) { e.Definition.Config = []Field{{Key: "a", Type: "code", Label: "A"}} },
		"bad pattern":               func(e *Entry) { e.Definition.Config = []Field{{Key: "a", Type: FieldString, Label: "A", Pattern: "("}} },
		"select needs options":      func(e *Entry) { e.Definition.Config = []Field{{Key: "a", Type: FieldSelect, Label: "A"}} },
		"lookup needs a text field": func(e *Entry) { e.Definition.Commands[0].Lookup = "nope" },
	}
	for name, mut := range bad {
		e := goodEntry()
		mut(&e)
		if err := e.Validate(); err == nil {
			t.Errorf("%s: expected a validation error", name)
		}
	}
	// A bad entry does not hide the good ones, and a duplicate id is dropped.
	c := &Catalog{Schema: 1, Bots: []Entry{goodEntry(), {ID: "bad"}, goodEntry()}}
	good, problems := ValidateCatalog(c)
	if len(good) != 1 || len(problems) != 2 {
		t.Fatalf("good=%d problems=%v", len(good), problems)
	}
	if _, problems := ValidateCatalog(&Catalog{Schema: 2}); len(problems) == 0 {
		t.Fatal("an unknown schema must be refused")
	}
}

func TestValidateConfig(t *testing.T) {
	t.Parallel()
	min, max := 1.0, 5.0
	def := Definition{Config: []Field{
		{Key: "name", Type: FieldString, Label: "N", Required: true, MaxLength: 10},
		{Key: "n", Type: FieldNumber, Label: "N", Default: 3.0, Min: &min, Max: &max},
		{Key: "pick", Type: FieldSelect, Label: "P", Default: "a", Options: []Option{{"a", "A"}, {"b", "B"}}},
		{Key: "on", Type: FieldBool, Label: "O", Default: true},
		{Key: "channel", Type: FieldChannel, Label: "C"},
		{Key: "time", Type: FieldString, Label: "T", Default: "09:30"},
		{Key: "timezone", Type: FieldString, Label: "Z", Default: "UTC"},
		{Key: "feed_url", Type: FieldString, Label: "F"},
		{Key: "dates", Type: FieldText, Label: "D"},
	}}
	chk := func(id string) bool { return id == "ch-ok" }
	out, err := def.ValidateConfig(map[string]any{"name": " Bob "}, chk)
	if err != nil {
		t.Fatal(err)
	}
	if out["name"] != "Bob" || out["n"] != 3.0 || out["pick"] != "a" || out["on"] != true || out["time"] != "09:30" {
		t.Fatalf("defaults not applied: %v", out)
	}
	bad := []struct {
		in     map[string]any
		key    string
		reason string
	}{
		{map[string]any{}, "name", ReasonRequired},
		{map[string]any{"name": "x", "nope": 1}, "nope", ReasonUnknown},
		{map[string]any{"name": "waytoolongforthis"}, "name", ReasonLength},
		{map[string]any{"name": "x", "n": 9.0}, "n", ReasonRange},
		{map[string]any{"name": "x", "n": "abc"}, "n", ReasonType},
		{map[string]any{"name": "x", "pick": "z"}, "pick", ReasonOption},
		{map[string]any{"name": "x", "on": "maybe"}, "on", ReasonType},
		{map[string]any{"name": "x", "channel": "ch-bad"}, "channel", ReasonChannel},
		{map[string]any{"name": "x", "time": "25:99"}, "time", ReasonFormat},
		{map[string]any{"name": "x", "timezone": "Mars/Base"}, "timezone", ReasonFormat},
		{map[string]any{"name": "x", "feed_url": "ftp://x"}, "feed_url", ReasonFormat},
		{map[string]any{"name": "x", "feed_url": "https://user:pw@example.com/f"}, "feed_url", ReasonFormat},
		{map[string]any{"name": "x", "dates": "02-30 | Nobody"}, "dates", ReasonFormat},
	}
	for _, tc := range bad {
		_, err := def.ValidateConfig(tc.in, chk)
		var ce *ConfigError
		if !errors.As(err, &ce) || ce.Key != tc.key || ce.Reason != tc.reason {
			t.Errorf("%v: got %v, want %s/%s", tc.in, err, tc.key, tc.reason)
		}
	}
	if _, err := def.ValidateConfig(map[string]any{"name": "x", "channel": "ch-ok", "n": "4", "dates": "02-29 | Leap | born in a leap year"}, chk); err != nil {
		t.Fatalf("valid config refused: %v", err)
	}
}

func TestExpand(t *testing.T) {
	t.Parallel()
	first := func(n int) int { return 0 }
	last := func(n int) int { return n - 1 }
	c := Context{Username: "alice", Channel: "General", Args: "20", Config: map[string]any{"message": "Hi {user} in {channel}", "x": "{config.message}"}}
	for _, tc := range []struct {
		tpl  string
		rnd  func(int) int
		want string
	}{
		{"Hi {user} / {username} / {channel}", first, "Hi @alice / alice / General"},
		{"{roll} on {sides}", last, "20 on 20"},
		{"{roll:12}", last, "20"}, // the person's number wins over the default
		{"{number:5-9}", last, "9"},
		{"{pick:a|b|c}", last, "c"},
		{"{config.message}", first, "Hi @alice in General"},
		{"{config.x}", first, ""}, // config is expanded once, with no further config lookups
		{"{unknown} {config.missing}!", first, "{unknown} !"},
		{"{number:9-5}", first, "{number:9-5}"},
	} {
		if got := Expand(tc.tpl, c, tc.rnd); got != tc.want {
			t.Errorf("Expand(%q) = %q, want %q", tc.tpl, got, tc.want)
		}
	}
	// The person's text is never expanded again.
	if got := Expand("{args}", Context{Args: "{config.secret}", Config: map[string]any{"secret": "s"}}, first); got != "{config.secret}" {
		t.Errorf("args were expanded: %q", got)
	}
	if got := Expand("{choose}", Context{Args: "pizza, tacos or sushi"}, last); got != "tacos or sushi" {
		t.Errorf("choose = %q", got)
	}
	if got := Expand("{choose}", Context{Args: "pizza or tacos or sushi"}, last); got != "sushi" {
		t.Errorf("choose = %q", got)
	}
	if got := Expand("{roll}", Context{Args: "99999"}, last); got != "6" {
		t.Errorf("an absurd die = %q", got)
	}
	long := strings.Repeat("x", 9000)
	if got := Expand(long, c, first); len([]rune(got)) > maxMessageRunes {
		t.Error("expansion is not bounded")
	}
}

func TestFAQMatching(t *testing.T) {
	t.Parallel()
	entries := parseFAQ("hours, open | Nine to five\nwifi, wi-fi password | Ask the desk\nbad line without a bar\n | no keywords")
	if len(entries) != 2 {
		t.Fatalf("entries = %+v", entries)
	}
	for q, want := range map[string]string{"what are your hours": "Nine to five", "WIFI?": "Ask the desk", "wi-fi password please": "Ask the desk", "ope": "Nine to five"} {
		if got := bestFAQ(entries, q); got == nil || got.answer != want {
			t.Errorf("bestFAQ(%q) = %v, want %s", q, got, want)
		}
	}
	if bestFAQ(entries, "parking") != nil {
		t.Error("matched something that is not there")
	}
}

func TestParseFeed(t *testing.T) {
	t.Parallel()
	rss := `<?xml version="1.0"?><rss version="2.0"><channel><title>T</title><link>https://example.com</link>
	<item><title>One &amp; two</title><link>https://example.com/1</link><guid>g1</guid><description>&lt;p&gt;Hello &lt;b&gt;world&lt;/b&gt;&lt;/p&gt;</description></item>
	<item><title>Bad link</title><link>javascript:alert(1)</link></item></channel></rss>`
	items, err := parseFeed(strings.NewReader(rss))
	if err != nil || len(items) != 2 {
		t.Fatalf("rss: %v %+v", err, items)
	}
	if items[0].Title != "One & two" || items[0].ID != "g1" || items[0].Summary != "Hello world" || items[1].Link != "" {
		t.Fatalf("rss items = %+v", items)
	}
	atom := `<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>A</title><id>urn:1</id><link rel="alternate" href="https://example.com/a"/><summary>S</summary></entry></feed>`
	items, err = parseFeed(strings.NewReader(atom))
	if err != nil || len(items) != 1 || items[0].Link != "https://example.com/a" || items[0].ID != "urn:1" {
		t.Fatalf("atom: %v %+v", err, items)
	}
	if _, err := parseFeed(strings.NewReader("not xml at all <<<")); err == nil {
		t.Fatal("garbage was accepted")
	}
}

func TestDayMatchesAndSlots(t *testing.T) {
	t.Parallel()
	mon := time.Date(2026, 12, 7, 9, 31, 0, 0, time.UTC)
	if !dayMatches("weekdays", mon.Weekday()) || dayMatches("weekends", mon.Weekday()) || !dayMatches("mon", mon.Weekday()) || dayMatches("tue", mon.Weekday()) || !dayMatches("", mon.Weekday()) {
		t.Fatal("dayMatches is wrong")
	}
	cfg := map[string]any{"time": "09:30", "timezone": "UTC"}
	if _, key, ok := slotOf(cfg, mon); !ok || key != "2026-12-07T09:30" {
		t.Fatalf("slot = %q %v", key, ok)
	}
	if _, _, ok := slotOf(cfg, mon.Add(-5*time.Minute)); ok {
		t.Fatal("slot is due before its time")
	}
	if _, _, ok := slotOf(cfg, mon.Add(7*time.Hour)); ok {
		t.Fatal("slot is still due after the late window")
	}
	// The timezone decides the day and the hour: 09:30 in Tehran is 06:00 UTC (+03:30).
	tehran := map[string]any{"time": "09:30", "timezone": "Asia/Tehran"}
	if _, _, ok := slotOf(tehran, time.Date(2026, 12, 7, 6, 1, 0, 0, time.UTC)); !ok {
		t.Fatal("timezone is ignored")
	}
}

// ---- Signature and source ---------------------------------------------------------------------------------------- //

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestSignatureVerification(t *testing.T) {
	t.Parallel()
	pub, priv := newKey(t)
	body := []byte(`{"schema":1,"bots":[]}`)
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, body))
	if err := Verify(pub, body, []byte(sig+"\n")); err != nil {
		t.Fatalf("a good signature was refused: %v", err)
	}
	if err := Verify(pub, append(body, ' '), []byte(sig)); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("a changed body passed: %v", err)
	}
	other, _ := newKey(t)
	if err := Verify(other, body, []byte(sig)); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("the wrong key passed: %v", err)
	}
	if err := Verify(pub, body, []byte("not base64!")); !errors.Is(err, ErrBadSignature) {
		t.Fatalf("garbage passed: %v", err)
	}
	if _, err := ParsePublicKey(""); !errors.Is(err, ErrNoPublicKey) {
		t.Fatal("an empty key must be reported as missing")
	}
	if _, err := ParsePublicKey("AAAA"); err == nil {
		t.Fatal("a short key was accepted")
	}
	if got, err := ParsePublicKey(base64.StdEncoding.EncodeToString(pub)); err != nil || !got.Equal(pub) {
		t.Fatalf("round trip: %v", err)
	}
}

// catalogServer serves a catalog and optionally its signature, and counts requests. Its behaviour can change between
// requests.
type catalogServer struct {
	*httptest.Server
	mu        sync.Mutex
	body, sig []byte
	status    int
	hits      atomic.Int32
}

func newCatalogServer(t *testing.T, body []byte) *catalogServer {
	t.Helper()
	cs := &catalogServer{body: body, status: http.StatusOK}
	cs.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cs.mu.Lock()
		defer cs.mu.Unlock()
		if strings.HasSuffix(r.URL.Path, ".sig") {
			if cs.sig == nil {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(cs.sig)
			return
		}
		cs.hits.Add(1)
		if cs.status != http.StatusOK {
			http.Error(w, "down", cs.status)
			return
		}
		_, _ = w.Write(cs.body)
	}))
	t.Cleanup(cs.Close)
	return cs
}

func (c *catalogServer) set(fn func(c *catalogServer)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	fn(c)
}

func catalogBytes(t *testing.T, version string) []byte {
	t.Helper()
	e := goodEntry()
	e.Version = version
	b, err := json.Marshal(Catalog{Schema: 1, Bots: []Entry{e}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestSourceFetchCacheAndFallback(t *testing.T) {
	t.Parallel()
	cs := newCatalogServer(t, catalogBytes(t, "1.0.0"))
	clk := &clock{t: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)}
	set := Settings{Enabled: true, URL: cs.URL + "/m/v1/catalog.json"}
	src := &Source{Settings: func() Settings { return set }, Now: clk.now}
	ctx := context.Background()

	r := src.Get(ctx, false)
	if r.Source != SourceRemote || r.Error != "" || len(r.Entries) != 1 || r.Entries[0].Version != "1.0.0" || r.Signed {
		t.Fatalf("first fetch = %+v", r)
	}
	if want := cs.URL + "/m/v1/"; r.BaseURL != want {
		t.Fatalf("BaseURL = %q, want %q", r.BaseURL, want)
	}

	// Cached for an hour, even when the site changes.
	cs.set(func(c *catalogServer) { c.body = catalogBytes(t, "1.1.0") })
	clk.t = clk.t.Add(59 * time.Minute)
	if r := src.Get(ctx, false); r.Entries[0].Version != "1.0.0" || cs.hits.Load() != 1 {
		t.Fatalf("not cached: %+v hits=%d", r, cs.hits.Load())
	}
	// A forced refresh fetches again.
	if r := src.Get(ctx, true); r.Entries[0].Version != "1.1.0" || cs.hits.Load() != 2 {
		t.Fatalf("refresh = %+v hits=%d", r, cs.hits.Load())
	}
	// After the hour it refetches by itself.
	cs.set(func(c *catalogServer) { c.body = catalogBytes(t, "1.2.0") })
	clk.t = clk.t.Add(61 * time.Minute)
	if r := src.Get(ctx, false); r.Entries[0].Version != "1.2.0" {
		t.Fatalf("not refreshed after the ttl: %+v", r)
	}

	// The site goes down: the last good copy is shown, marked stale, and it is not hammered.
	cs.set(func(c *catalogServer) { c.status = http.StatusBadGateway })
	clk.t = clk.t.Add(2 * time.Hour)
	r = src.Get(ctx, false)
	if r.Source != SourceStale || r.Error != ErrCodeFetch || r.Entries[0].Version != "1.2.0" {
		t.Fatalf("stale = %+v", r)
	}
	before := cs.hits.Load()
	clk.t = clk.t.Add(10 * time.Second)
	_ = src.Get(ctx, false)
	if cs.hits.Load() != before {
		t.Fatal("a failing site was retried at once")
	}
	// It recovers.
	cs.set(func(c *catalogServer) { c.status = http.StatusOK })
	clk.t = clk.t.Add(2 * time.Minute)
	if r := src.Get(ctx, false); r.Source != SourceRemote {
		t.Fatalf("recovery = %+v", r)
	}

	// Pointing at another URL never shows the old URL's catalog.
	set.URL = cs.URL + "/other/catalog.json"
	cs.set(func(c *catalogServer) { c.status = http.StatusNotFound })
	if r := src.Get(ctx, false); r.Source != SourceBuiltin || r.Error != ErrCodeFetch || len(r.Entries) < 6 {
		t.Fatalf("a new url with no answer must show the built-in list: %+v", r)
	}
}

func TestSourceFallsBackToTheBuiltinListAtFirst(t *testing.T) {
	t.Parallel()
	for name, body := range map[string][]byte{
		"not json":          []byte("<html>captive portal</html>"),
		"wrong schema":      []byte(`{"schema":9,"bots":[]}`),
		"only bad entries":  []byte(`{"schema":1,"bots":[{"id":"x"}]}`),
		"oversize document": bytes.Repeat([]byte(" "), maxCatalogBytes+10),
	} {
		cs := newCatalogServer(t, body)
		src := &Source{Settings: func() Settings { return Settings{Enabled: true, URL: cs.URL + "/c.json"} }}
		r := src.Get(context.Background(), false)
		if r.Source != SourceBuiltin || r.Error == "" || len(r.Entries) < 6 {
			t.Errorf("%s: %+v", name, r)
		}
	}
	// No server at all.
	src := &Source{Settings: func() Settings { return Settings{URL: "http://127.0.0.1:1/c.json"} }}
	if r := src.Get(context.Background(), false); r.Source != SourceBuiltin || r.Error != ErrCodeFetch {
		t.Fatalf("unreachable: %+v", r)
	}
	// A bad entry is dropped, the good one is kept.
	good := goodEntry()
	b, _ := json.Marshal(Catalog{Schema: 1, Bots: []Entry{{ID: "bad"}, good}})
	cs := newCatalogServer(t, b)
	src = &Source{Settings: func() Settings { return Settings{URL: cs.URL + "/c.json"} }}
	if r := src.Get(context.Background(), false); r.Source != SourceRemote || len(r.Entries) != 1 {
		t.Fatalf("partial catalog: %+v", r)
	}
}

func TestSourceSignatures(t *testing.T) {
	t.Parallel()
	pub, priv := newKey(t)
	pubText := base64.StdEncoding.EncodeToString(pub)
	body := catalogBytes(t, "1.0.0")
	sign := func(b []byte) []byte { return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, b))) }
	get := func(cs *catalogServer, set Settings) Result {
		set.URL = cs.URL + "/c.json"
		return (&Source{Settings: func() Settings { return set }}).Get(context.Background(), false)
	}

	t.Run("required and valid", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		cs.sig = sign(body)
		if r := get(cs, Settings{RequireSignature: true, PublicKey: pubText}); r.Source != SourceRemote || !r.Signed {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("required but unsigned", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		if r := get(cs, Settings{RequireSignature: true, PublicKey: pubText}); r.Source != SourceBuiltin || r.Error != ErrCodeUnsigned {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("required with a wrong signature", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		cs.sig = sign([]byte("something else"))
		if r := get(cs, Settings{RequireSignature: true, PublicKey: pubText}); r.Source != SourceBuiltin || r.Error != ErrCodeSignature {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("required without a key", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		cs.sig = sign(body)
		if r := get(cs, Settings{RequireSignature: true}); r.Source != SourceBuiltin || r.Error != ErrCodeNoPublicKey {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("not required and unsigned", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		if r := get(cs, Settings{}); r.Source != SourceRemote || r.Signed {
			t.Fatalf("%+v", r)
		}
		if r := get(cs, Settings{PublicKey: pubText}); r.Source != SourceRemote || r.Signed {
			t.Fatalf("a missing signature is fine when none is required: %+v", r)
		}
	})
	t.Run("not required but a signature that does not match is still refused", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		cs.sig = sign([]byte("tampered"))
		if r := get(cs, Settings{PublicKey: pubText}); r.Source != SourceBuiltin || r.Error != ErrCodeSignature {
			t.Fatalf("%+v", r)
		}
	})
	t.Run("not required, no key, valid sig is simply not checked", func(t *testing.T) {
		cs := newCatalogServer(t, body)
		cs.sig = sign(body)
		if r := get(cs, Settings{}); r.Source != SourceRemote || r.Signed {
			t.Fatalf("%+v", r)
		}
	})
}
