// Command bot-ollama is an example bot that runs a local language model (Ollama) for a Cove server.
//
// Commands (docs/bots-api.md):
//
//	/ozet [n]            reads the last n messages of the channel (default 50, at most 200) through the Bot API and
//	                     posts a Turkish summary and "Aksiyon maddeleri"
//	/ceviri <dil> <metin>  translates the text into tr, en, fa, ar or ru
//
// The bot calls only your Cove server and the Ollama URL you configure, so no message leaves your network.
// Message text is never logged.
//
// Configuration comes from the environment, or a .env.local file next to the program (never committed):
//
//	COVE_URL             base URL of the server (required)
//	COVE_BOT_TOKEN       the bot token (required); the bot needs the messages.read and messages.send scopes
//	OLLAMA_URL           default http://127.0.0.1:11434
//	OLLAMA_MODEL         default qwen2.5:7b-instruct
//	COVE_WEBHOOK_ADDR    listen address to receive webhooks instead of using the gateway
//	COVE_WEBHOOK_SECRET  the webhook signing secret (required with COVE_WEBHOOK_ADDR)
package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
)

type client struct {
	base  *url.URL
	token string
	http  *http.Client
}

// call sends a JSON request authenticated as the bot and decodes a JSON answer into out (when not nil).
func (c *client) call(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	path, query, _ := strings.Cut(path, "?")
	target := c.base.JoinPath(path)
	target.RawQuery = query
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Cove-Client", "bot-ollama/0.1 (api 2)")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(msg)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type event struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type interaction struct {
	ID        string `json:"id"`
	Token     string `json:"token"`
	Type      string `json:"type"`
	ChannelID string `json:"channel_id"`
	Data      struct {
		Name    string         `json:"name"`
		Options map[string]any `json:"options"`
	} `json:"data"`
}

// Short messages shown to people. They never contain message text or the model's error.
const (
	errModel   = "Model şu anda yanıt vermiyor. Lütfen biraz sonra yeniden deneyin."
	errHistory = "Kanal iletileri okunamadı. Botun bu kanalda messages.read yetkisi olduğundan emin olun."
	errEmpty   = "Özetlenecek ileti bulunamadı."
	errBusy    = "Şu anda başka bir istek işleniyor. Lütfen biraz sonra yeniden deneyin."
)

type bot struct {
	api   *client
	model *ollama
	busy  chan struct{} // one model request at a time
}

func (b *bot) post(ctx context.Context, channelID, text string) {
	err := b.api.call(ctx, http.MethodPost, "/api/bots/me/channels/"+channelID+"/messages", map[string]any{"text": text}, nil)
	if err != nil {
		log.Printf("posting in %s: %v", channelID, err)
	}
}

func (b *bot) postParts(ctx context.Context, channelID, text string) {
	for _, part := range splitMessage(text, maxMessageRunes) {
		b.post(ctx, channelID, part)
	}
}

// ack answers the interaction at once so the person sees the bot is working; the result follows as messages.
func (b *bot) ack(ctx context.Context, in interaction, text string) {
	body := map[string]any{"type": "message", "text": text}
	if err := b.api.call(ctx, http.MethodPost, "/api/interactions/"+in.ID+"/"+in.Token+"/callback", body, nil); err != nil {
		log.Printf("answering interaction %s: %v", in.ID, err)
	}
}

// fetchHistory reads up to n messages of the channel, newest first, in pages of 100.
func (b *bot) fetchHistory(ctx context.Context, channelID string, n int) ([]historyMessage, error) {
	var all []historyMessage
	cursor := ""
	for len(all) < n {
		limit := min(100, n-len(all))
		path := fmt.Sprintf("/api/bots/me/channels/%s/messages?limit=%d", channelID, limit)
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var page struct {
			Items      []historyMessage `json:"items"`
			NextCursor string           `json:"next_cursor"`
		}
		if err := b.api.call(ctx, http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextCursor == "" || len(page.Items) == 0 {
			break
		}
		cursor = page.NextCursor
	}
	if len(all) > n {
		all = all[:n]
	}
	return all, nil
}

func (b *bot) acquire() bool {
	select {
	case b.busy <- struct{}{}:
		return true
	default:
		return false
	}
}

func (b *bot) release() { <-b.busy }

func (b *bot) summarize(ctx context.Context, in interaction) {
	n := parseCount(in.Data.Options)
	if !b.acquire() {
		b.ack(ctx, in, errBusy)
		return
	}
	defer b.release()
	b.ack(ctx, in, fmt.Sprintf("Son %d ileti özetleniyor...", n))
	history, err := b.fetchHistory(ctx, in.ChannelID, n)
	if err != nil {
		log.Printf("reading history of %s: %v", in.ChannelID, err)
		b.post(ctx, in.ChannelID, errHistory)
		return
	}
	transcript := buildTranscript(history)
	if transcript == "" {
		b.post(ctx, in.ChannelID, errEmpty)
		return
	}
	answer, err := b.model.chat(ctx, summarySystem, summaryPrompt(transcript))
	if err != nil {
		log.Printf("model: %v", err)
		b.post(ctx, in.ChannelID, errModel)
		return
	}
	b.postParts(ctx, in.ChannelID, answer)
}

func (b *bot) translate(ctx context.Context, in interaction) {
	code, text, err := parseTranslate(in.Data.Options)
	if err != nil {
		b.ack(ctx, in, "Kullanım: /ceviri <tr|en|fa|ar|ru> <metin> ("+err.Error()+")")
		return
	}
	if !b.acquire() {
		b.ack(ctx, in, errBusy)
		return
	}
	defer b.release()
	b.ack(ctx, in, "Çevriliyor...")
	answer, err := b.model.chat(ctx, translateSystem(code), text)
	if err != nil {
		log.Printf("model: %v", err)
		b.post(ctx, in.ChannelID, errModel)
		return
	}
	b.postParts(ctx, in.ChannelID, answer)
}

func (b *bot) handle(ctx context.Context, ev event) {
	if ev.Type != "interaction_create" {
		return
	}
	var in interaction
	if json.Unmarshal(ev.Payload, &in) != nil || in.Type != "command" {
		return
	}
	switch in.Data.Name {
	case "ozet":
		b.summarize(ctx, in)
	case "ceviri":
		b.translate(ctx, in)
	}
}

func (b *bot) runGateway(ctx context.Context) {
	wsURL := *b.api.base
	wsURL.Scheme = map[string]string{"https": "wss", "http": "ws"}[wsURL.Scheme]
	wsURL.Path = "/gateway/bot"
	backoff := time.Second
	for ctx.Err() == nil {
		err := b.gatewayOnce(ctx, wsURL.String())
		log.Printf("gateway closed: %v (reconnecting in %s)", err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func (b *bot) gatewayOnce(ctx context.Context, wsURL string) error {
	conn, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bot " + b.api.token}}})
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	log.Print("connected to the gateway")
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var ev event
		if json.Unmarshal(data, &ev) != nil {
			continue
		}
		go b.handle(ctx, ev)
	}
}

// verifySignature checks X-Cove-Signature = "sha256=" + hex(HMAC-SHA256(secret, timestamp + "." + body)) in constant
// time and rejects timestamps more than five minutes old.
func verifySignature(secret, timestamp, signature string, body []byte) bool {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || time.Since(time.Unix(ts, 0)).Abs() > 5*time.Minute {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(want), []byte(signature))
}

func (b *bot) webhookHandler(ctx context.Context, secret string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil || !verifySignature(secret, r.Header.Get("X-Cove-Timestamp"), r.Header.Get("X-Cove-Signature"), body) {
			http.Error(w, "bad signature", http.StatusUnauthorized)
			return
		}
		var ev event
		if json.Unmarshal(body, &ev) != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		go b.handle(ctx, ev)
	})
}

// loadDotEnv reads KEY=VALUE lines from path into the environment without overriding variables that are already set.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
		if os.Getenv(k) == "" {
			_ = os.Setenv(k, v)
		}
	}
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func main() {
	loadDotEnv(".env.local")
	base, err := url.Parse(os.Getenv("COVE_URL"))
	token := os.Getenv("COVE_BOT_TOKEN")
	if err != nil || base.Host == "" || token == "" {
		log.Fatal("set COVE_URL (for example https://chat.example.com) and COVE_BOT_TOKEN")
	}
	ollamaURL, err := url.Parse(envOr("OLLAMA_URL", "http://127.0.0.1:11434"))
	if err != nil || ollamaURL.Host == "" {
		log.Fatal("OLLAMA_URL is not a valid URL")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	b := &bot{
		api:   &client{base: base, token: token, http: &http.Client{Timeout: 15 * time.Second}},
		model: &ollama{base: ollamaURL, model: envOr("OLLAMA_MODEL", "qwen2.5:7b-instruct"), http: &http.Client{}, timeout: modelTimeout},
		busy:  make(chan struct{}, 1),
	}
	if err := b.api.call(ctx, http.MethodPut, "/api/bots/me/commands", commands, nil); err != nil {
		log.Fatalf("registering commands: %v", err)
	}
	log.Printf("commands registered; model %s at %s", b.model.model, ollamaURL.Host)

	if addr := os.Getenv("COVE_WEBHOOK_ADDR"); addr != "" {
		secret := os.Getenv("COVE_WEBHOOK_SECRET")
		if secret == "" {
			log.Fatal("COVE_WEBHOOK_SECRET is required with COVE_WEBHOOK_ADDR")
		}
		srv := &http.Server{Addr: addr, Handler: b.webhookHandler(ctx, secret), ReadHeaderTimeout: 5 * time.Second}
		go func() {
			<-ctx.Done()
			_ = srv.Shutdown(context.Background())
		}()
		log.Printf("listening for webhooks on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
		return
	}
	b.runGateway(ctx)
}
