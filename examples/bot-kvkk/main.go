// Command bot-kvkk is a small data-loss-prevention example bot for a Cove server (docs/bots-api.md).
//
// It reads every message of the channels it is a member of (scope messages.read) and, when a message holds a Turkish
// national ID number, a tax ID number, a Turkish IBAN or a payment card number, replies to it with a short notice
// asking the author to delete and resend it. The notice names the kind of data and never repeats the value. Detection
// is rule-based (see package detect and the README for its limits).
//
// Configuration comes from the environment, or a .env.local file next to the program (never committed):
//
//	COVE_URL                 base URL of the server (required)
//	COVE_BOT_TOKEN           the bot token (required)
//	COVE_BOT_LANG            "tr" (default) or "en"
//	COVE_KVKK_ALERT_CHANNEL  optional channel id that receives an alert (channel, author, kind, time; never the value)
//	COVE_WEBHOOK_ADDR        listen address to receive webhooks instead of using the gateway
//	COVE_WEBHOOK_SECRET      the webhook signing secret (required with COVE_WEBHOOK_ADDR)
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

	"example.com/cove-bot-kvkk/detect"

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
	req, err := http.NewRequestWithContext(ctx, method, c.base.JoinPath(path).String(), body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Cove-Client", "bot-kvkk/0.1 (api 2)")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		// The error text is the server's; it never contains message content.
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(msg)))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

type button struct {
	Label    string `json:"label"`
	Style    string `json:"style,omitempty"`
	CustomID string `json:"custom_id,omitempty"`
}

type outgoing struct {
	Text      string     `json:"text"`
	Buttons   [][]button `json:"buttons,omitempty"`
	ReplyToID string     `json:"reply_to_id,omitempty"`
}

type event struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type incoming struct {
	ID        string `json:"id"`
	ChannelID string `json:"channel_id"`
	Content   string `json:"content"`
	Author    struct {
		Username string `json:"username"`
		IsBot    bool   `json:"is_bot"`
	} `json:"author"`
}

type interaction struct {
	ID    string `json:"id"`
	Token string `json:"token"`
	Type  string `json:"type"`
	Data  struct {
		CustomID string `json:"custom_id"`
	} `json:"data"`
}

const ackID = "kvkk:ack"

type bot struct {
	api       *client
	lang      lang
	alertChan string
	warnings  *limiter
	now       func() time.Time
}

func (b *bot) post(ctx context.Context, channelID string, m outgoing) {
	if err := b.api.call(ctx, http.MethodPost, "/api/bots/me/channels/"+channelID+"/messages", m, nil); err != nil {
		log.Printf("posting in %s: %v", channelID, err)
	}
}

// onMessage checks one message. The text is never logged.
func (b *bot) onMessage(ctx context.Context, m incoming) {
	if m.Author.IsBot || m.Content == "" {
		return
	}
	kinds := detect.Kinds(m.Content)
	if len(kinds) == 0 {
		return
	}
	now := b.now()
	if !b.warnings.allow(m.ChannelID, m.Author.Username, now) {
		return
	}
	b.post(ctx, m.ChannelID, outgoing{
		Text:      b.lang.warning(kinds),
		ReplyToID: m.ID,
		Buttons:   [][]button{{{Label: b.lang.ackLabel(), CustomID: ackID}}},
	})
	if b.alertChan != "" && b.alertChan != m.ChannelID {
		b.post(ctx, b.alertChan, outgoing{Text: b.lang.alert(m.ChannelID, m.Author.Username, kinds, now)})
	}
}

// onInteraction handles a press on "Anladım": the warning is edited to a short thanks without the button.
func (b *bot) onInteraction(ctx context.Context, in interaction) {
	if in.Type != "button" || in.Data.CustomID != ackID {
		return
	}
	body := map[string]any{"type": "update_message", "text": b.lang.thanks(), "buttons": [][]button{}}
	if err := b.api.call(ctx, http.MethodPost, "/api/interactions/"+in.ID+"/"+in.Token+"/callback", body, nil); err != nil {
		log.Printf("answering interaction %s: %v", in.ID, err)
	}
}

func (b *bot) handle(ctx context.Context, ev event) {
	switch ev.Type {
	case "message_create":
		var m incoming
		if json.Unmarshal(ev.Payload, &m) == nil {
			b.onMessage(ctx, m)
		}
	case "interaction_create":
		var in interaction
		if json.Unmarshal(ev.Payload, &in) == nil {
			b.onInteraction(ctx, in)
		}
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

func main() {
	loadDotEnv(".env.local")
	base, err := url.Parse(os.Getenv("COVE_URL"))
	token := os.Getenv("COVE_BOT_TOKEN")
	if err != nil || base.Host == "" || token == "" {
		log.Fatal("set COVE_URL (for example https://chat.example.com) and COVE_BOT_TOKEN")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	b := &bot{
		api:       &client{base: base, token: token, http: &http.Client{Timeout: 15 * time.Second}},
		lang:      parseLang(os.Getenv("COVE_BOT_LANG")),
		alertChan: strings.TrimSpace(os.Getenv("COVE_KVKK_ALERT_CHANNEL")),
		warnings:  newLimiter(time.Minute),
		now:       time.Now,
	}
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
