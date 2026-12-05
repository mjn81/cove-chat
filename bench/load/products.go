package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// password satisfies every product's default policy. It only ever exists inside a throwaway stack on 127.0.0.1.
const password = "Benchmark-only-Passw0rd!"

type client interface {
	Chat
	base(url string)
}

// newChat returns the driver, its default address and its compose project.
func newChat(name string) (client, string, string, error) {
	switch name {
	case "cove":
		port := os.Getenv("COVE_BENCH_PORT")
		if port == "" {
			port = "4000"
		}
		return &cove{}, "http://127.0.0.1:" + port, "covebench-cove", nil
	case "cove-postgres":
		c, url, _, err := newChat("cove")
		return c, url, "covebench-cove-postgres", err
	case "mattermost":
		return &mattermost{}, "http://127.0.0.1:8065", "covebench-mattermost", nil
	case "rocketchat":
		return &rocketchat{}, "http://127.0.0.1:3000", "covebench-rocketchat", nil
	case "synapse":
		return &synapse{}, "http://127.0.0.1:8008", "covebench-synapse", nil
	case "nextcloud-talk":
		port := os.Getenv("NEXTCLOUD_BENCH_PORT")
		if port == "" {
			port = "8080"
		}
		return &nextcloud{}, "http://127.0.0.1:" + port, "covebench-nextcloud", nil
	}
	return nil, "", "", fmt.Errorf("unknown product %q", name)
}

type api struct{ url string }

type clientKey struct{}

func (a *api) base(u string) { a.url = strings.TrimRight(u, "/") }

var httpClient = &http.Client{Transport: &http.Transport{MaxIdleConns: 4096, MaxIdleConnsPerHost: 4096}}

// call does one JSON request. out may be nil. A status of 300 or more is an error that carries the body.
func (a *api) call(ctx context.Context, method, path string, headers map[string]string, in, out any) (*http.Response, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.url+path, body)
	if err != nil {
		return nil, err
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	hc, ok := ctx.Value(clientKey{}).(*http.Client)
	if !ok {
		hc = httpClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return res, err
	}
	if res.StatusCode >= 300 {
		return res, fmt.Errorf("%s %s: %d %.200s", method, path, res.StatusCode, data)
	}
	if raw, ok := out.(*[]byte); ok {
		*raw = data
		return res, nil
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return res, fmt.Errorf("%s %s: %w: %.200s", method, path, err, data)
		}
	}
	return res, nil
}

func (a *api) dial(ctx context.Context, path string, header http.Header) (*websocket.Conn, error) {
	dctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(dctx, "ws"+strings.TrimPrefix(a.url, "http")+path, &websocket.DialOptions{HTTPHeader: header})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(32 << 20)
	return conn, nil
}

// pump reads frames until the connection or ctx ends.
func pump(ctx context.Context, conn *websocket.Conn, frame func([]byte)) {
	defer conn.CloseNow()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		frame(data)
	}
}

func userName(i int) string { return fmt.Sprintf("bench%04d", i) }

// ---- Cove ------------------------------------------------------------------ //

type cove struct {
	api
	tokens []string
	conns  []*websocket.Conn
	room   string
}

func (c *cove) auth(i int) map[string]string {
	return map[string]string{"Authorization": "Bearer " + c.tokens[i]}
}

// Setup creates the first user and the room, then the others a few at a time: password hashing makes each sign-up and
// sign-in slow on purpose, and a thousand of them one after another would take minutes.
func (c *cove) Setup(ctx context.Context, n int) error {
	c.tokens, c.conns = make([]string, n), make([]*websocket.Conn, n)
	signUp := func(i int) error {
		creds := map[string]string{"username": userName(i), "password": password}
		if _, err := c.call(ctx, "POST", "/api/register", nil, creds, nil); err != nil {
			return err
		}
		var login struct {
			Token string `json:"token"`
		}
		if _, err := c.call(ctx, "POST", "/api/login", nil, creds, &login); err != nil {
			return err
		}
		c.tokens[i] = login.Token
		return nil
	}
	if err := signUp(0); err != nil {
		return err
	}
	var ch struct {
		ID         string `json:"id"`
		InviteLink string `json:"invite_link"`
	}
	if _, err := c.call(ctx, "POST", "/api/channels", c.auth(0), map[string]any{"name": "bench"}, &ch); err != nil {
		return err
	}
	c.room = ch.ID
	link := ch.InviteLink[strings.LastIndex(ch.InviteLink, "/")+1:]

	workers := 1
	if v, err := strconv.Atoi(os.Getenv("SETUP_PARALLEL")); err == nil && v > 1 {
		workers = v
	}
	var wg sync.WaitGroup
	var next atomic.Int64
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := int(next.Add(1)); i < n; i = int(next.Add(1)) {
				err := signUp(i)
				if err == nil {
					_, err = c.call(ctx, "POST", "/api/join/"+url.PathEscape(link), c.auth(i), nil, nil)
				}
				if err != nil {
					errs <- err
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	return <-errs
}

func (c *cove) Listen(ctx context.Context, i int, got func([]byte)) error {
	conn, err := c.dial(ctx, "/ws", http.Header{"Authorization": {"Bearer " + c.tokens[i]}})
	if err != nil {
		return err
	}
	c.conns[i] = conn
	go pump(ctx, conn, func(data []byte) {
		var m struct {
			Type    string `json:"type"`
			Payload struct {
				Ciphertext []byte `json:"ciphertext"`
			} `json:"payload"`
		}
		if json.Unmarshal(data, &m) == nil && m.Type == "message" {
			got(m.Payload.Ciphertext)
		}
	})
	return nil
}

// Send writes the message on the user's socket. Cove has no separate acknowledgement; a message that is not stored
// is never delivered, which the delivered fraction shows. Real clients encrypt the body and the server does not
// read text messages, so the marker travels in the ciphertext field as it is.
func (c *cove) Send(ctx context.Context, i int, text string) error {
	if c.conns[i] == nil {
		return fmt.Errorf("user %d is not connected", i)
	}
	frame, err := json.Marshal(map[string]any{"type": "message", "payload": map[string]any{
		"channel_id": c.room, "type": "text", "ciphertext": []byte(text),
		"nonce": base64.StdEncoding.EncodeToString(make([]byte, 12)),
	}})
	if err != nil {
		return err
	}
	return c.conns[i].Write(ctx, websocket.MessageText, frame)
}

// ---- Mattermost ------------------------------------------------------------ //

type mattermost struct {
	api
	tokens []string
	room   string
}

func (m *mattermost) auth(i int) map[string]string {
	return map[string]string{"Authorization": "Bearer " + m.tokens[i]}
}

func (m *mattermost) Setup(ctx context.Context, n int) error {
	m.tokens = make([]string, n)
	var team struct {
		ID string `json:"id"`
	}
	for i := range n {
		var u struct {
			ID string `json:"id"`
		}
		// The first account is the system administrator, who creates all the others.
		var admin map[string]string
		if i > 0 {
			admin = m.auth(0)
		}
		if _, err := m.call(ctx, "POST", "/api/v4/users", admin, map[string]string{
			"email": userName(i) + "@example.test", "username": userName(i), "password": password}, &u); err != nil {
			return err
		}
		res, err := m.call(ctx, "POST", "/api/v4/users/login", nil, map[string]string{"login_id": userName(i), "password": password}, nil)
		if err != nil {
			return err
		}
		m.tokens[i] = res.Header.Get("Token")
		if i == 0 {
			if _, err := m.call(ctx, "POST", "/api/v4/teams", m.auth(0), map[string]string{"name": "bench", "display_name": "bench", "type": "O"}, &team); err != nil {
				return err
			}
			var ch struct {
				ID string `json:"id"`
			}
			if _, err := m.call(ctx, "POST", "/api/v4/channels", m.auth(0), map[string]string{"team_id": team.ID, "name": "bench", "display_name": "bench", "type": "O"}, &ch); err != nil {
				return err
			}
			m.room = ch.ID
			continue
		}
		if _, err := m.call(ctx, "POST", "/api/v4/teams/"+team.ID+"/members", m.auth(0), map[string]string{"team_id": team.ID, "user_id": u.ID}, nil); err != nil {
			return err
		}
		if _, err := m.call(ctx, "POST", "/api/v4/channels/"+m.room+"/members", m.auth(0), map[string]string{"user_id": u.ID}, nil); err != nil {
			return err
		}
	}
	return nil
}

func (m *mattermost) Listen(ctx context.Context, i int, got func([]byte)) error {
	conn, err := m.dial(ctx, "/api/v4/websocket", http.Header{"Authorization": {"Bearer " + m.tokens[i]}})
	if err != nil {
		return err
	}
	go pump(ctx, conn, func(data []byte) {
		if bytes.Contains(data, []byte(`"posted"`)) {
			got(data)
		}
	})
	return nil
}

func (m *mattermost) Send(ctx context.Context, i int, text string) error {
	_, err := m.call(ctx, "POST", "/api/v4/posts", m.auth(i), map[string]string{"channel_id": m.room, "message": text}, nil)
	return err
}

// ---- Rocket.Chat ----------------------------------------------------------- //

type rocketchat struct {
	api
	tokens, ids []string
	room        string
}

func (r *rocketchat) auth(i int) map[string]string {
	return map[string]string{"X-Auth-Token": r.tokens[i], "X-User-Id": r.ids[i]}
}

func (r *rocketchat) login(ctx context.Context, user, pass string) (token, id string, err error) {
	var out struct {
		Data struct {
			AuthToken string `json:"authToken"`
			UserID    string `json:"userId"`
		} `json:"data"`
	}
	_, err = r.call(ctx, "POST", "/api/v1/login", nil, map[string]string{"user": user, "password": pass}, &out)
	return out.Data.AuthToken, out.Data.UserID, err
}

func (r *rocketchat) Setup(ctx context.Context, n int) error {
	r.tokens, r.ids = make([]string, n), make([]string, n)
	token, id, err := r.login(ctx, "benchadmin", "benchmark-only-password")
	if err != nil {
		return err
	}
	admin := map[string]string{"X-Auth-Token": token, "X-User-Id": id}
	names := make([]string, n)
	for i := range n {
		names[i] = userName(i)
		if _, err := r.call(ctx, "POST", "/api/v1/users.create", admin, map[string]any{
			"email": names[i] + "@example.test", "name": names[i], "username": names[i], "password": password,
			"verified": true, "joinDefaultChannels": false, "requirePasswordChange": false, "sendWelcomeEmail": false}, nil); err != nil {
			return err
		}
		if r.tokens[i], r.ids[i], err = r.login(ctx, names[i], password); err != nil {
			return err
		}
	}
	var ch struct {
		Channel struct {
			ID string `json:"_id"`
		} `json:"channel"`
	}
	if _, err := r.call(ctx, "POST", "/api/v1/channels.create", admin, map[string]any{"name": "bench", "members": names}, &ch); err != nil {
		return err
	}
	r.room = ch.Channel.ID
	return nil
}

func (r *rocketchat) Listen(ctx context.Context, i int, got func([]byte)) error {
	conn, err := r.dial(ctx, "/websocket", nil)
	if err != nil {
		return err
	}
	write := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		return conn.Write(ctx, websocket.MessageText, b)
	}
	// await reads until a frame of the wanted kind arrives, answering keep-alives meanwhile.
	await := func(kind string) error {
		wctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		for {
			_, data, err := conn.Read(wctx)
			if err != nil {
				return fmt.Errorf("waiting for %s: %w", kind, err)
			}
			var m struct {
				Msg   string          `json:"msg"`
				Error json.RawMessage `json:"error"`
			}
			_ = json.Unmarshal(data, &m)
			switch {
			case m.Msg == "ping":
				_ = write(map[string]string{"msg": "pong"})
			case m.Msg == kind && m.Error == nil:
				return nil
			case m.Error != nil || m.Msg == "nosub":
				return fmt.Errorf("waiting for %s: %.200s", kind, data)
			}
		}
	}
	steps := []struct {
		send any
		want string
	}{
		{map[string]any{"msg": "connect", "version": "1", "support": []string{"1"}}, "connected"},
		{map[string]any{"msg": "method", "method": "login", "id": "login", "params": []any{map[string]string{"resume": r.tokens[i]}}}, "result"},
		{map[string]any{"msg": "sub", "id": "room", "name": "stream-room-messages", "params": []any{r.room, false}}, "ready"},
	}
	for _, s := range steps {
		if err := write(s.send); err != nil {
			return err
		}
		if err := await(s.want); err != nil {
			conn.CloseNow()
			return err
		}
	}
	go pump(ctx, conn, func(data []byte) {
		if bytes.Contains(data, []byte(`"ping"`)) && len(data) < 40 {
			_ = write(map[string]string{"msg": "pong"})
			return
		}
		got(data)
	})
	return nil
}

func (r *rocketchat) Send(ctx context.Context, i int, text string) error {
	_, err := r.call(ctx, "POST", "/api/v1/chat.postMessage", r.auth(i), map[string]string{"roomId": r.room, "text": text}, nil)
	return err
}

// ---- Matrix Synapse -------------------------------------------------------- //

type synapse struct {
	api
	tokens []string
	room   string
	txn    atomic.Int64
}

func (s *synapse) auth(i int) map[string]string {
	return map[string]string{"Authorization": "Bearer " + s.tokens[i]}
}

func (s *synapse) Setup(ctx context.Context, n int) error {
	s.tokens = make([]string, n)
	for i := range n {
		var u struct {
			Token string `json:"access_token"`
		}
		if _, err := s.call(ctx, "POST", "/_matrix/client/v3/register", nil, map[string]any{
			"username": userName(i), "password": password, "auth": map[string]string{"type": "m.login.dummy"}}, &u); err != nil {
			return err
		}
		s.tokens[i] = u.Token
		if i == 0 {
			var room struct {
				ID string `json:"room_id"`
			}
			if _, err := s.call(ctx, "POST", "/_matrix/client/v3/createRoom", s.auth(0), map[string]string{"preset": "public_chat", "name": "bench"}, &room); err != nil {
				return err
			}
			s.room = room.ID
			continue
		}
		if _, err := s.call(ctx, "POST", "/_matrix/client/v3/join/"+url.PathEscape(s.room), s.auth(i), map[string]any{}, nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *synapse) Listen(ctx context.Context, i int, got func([]byte)) error {
	filter := url.QueryEscape(`{"room":{"timeline":{"limit":5000}}}`)
	sync := func(since string, wait int) (string, []byte, error) {
		path := "/_matrix/client/v3/sync?timeout=" + strconv.Itoa(wait) + "&filter=" + filter
		if since != "" {
			path += "&since=" + url.QueryEscape(since)
		}
		var raw []byte
		if _, err := s.call(ctx, "GET", path, s.auth(i), nil, &raw); err != nil {
			return since, nil, err
		}
		var out struct {
			Next string `json:"next_batch"`
		}
		if err := json.Unmarshal(raw, &out); err != nil {
			return since, nil, err
		}
		return out.Next, raw, nil
	}
	since, _, err := sync("", 0)
	if err != nil {
		return err
	}
	go func() {
		for ctx.Err() == nil {
			next, raw, err := sync(since, 30000)
			if err != nil {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			since = next
			got(raw)
		}
	}()
	return nil
}

func (s *synapse) Send(ctx context.Context, i int, text string) error {
	path := fmt.Sprintf("/_matrix/client/v3/rooms/%s/send/m.room.message/t%d", url.PathEscape(s.room), s.txn.Add(1))
	_, err := s.call(ctx, "PUT", path, s.auth(i), map[string]string{"msgtype": "m.text", "body": text}, nil)
	return err
}

// ---- Nextcloud Talk -------------------------------------------------------- //

type nextcloud struct {
	api
	tokens []string // Authorization header values built from app passwords
	// Each user keeps its session cookies, as real clients do; without them every request starts a new session.
	jars []*http.Client
	room string
}

func (n *nextcloud) as(ctx context.Context, i int) context.Context {
	return context.WithValue(ctx, clientKey{}, n.jars[i])
}

func basic(user, pass string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

func ocs(auth string) map[string]string {
	// "localhost" is the trusted domain of a fresh installation.
	return map[string]string{"Authorization": auth, "OCS-APIRequest": "true", "Host": "localhost"}
}

const chatPath = "/ocs/v2.php/apps/spreed/api/v1/chat/"

func (n *nextcloud) Setup(ctx context.Context, count int) error {
	n.tokens, n.jars = make([]string, count), make([]*http.Client, count)
	for i := range n.jars {
		jar, err := cookiejar.New(nil)
		if err != nil {
			return err
		}
		n.jars[i] = &http.Client{Transport: httpClient.Transport, Jar: jar}
	}
	admin := ocs(basic("admin", "benchmark-only-password"))
	var room struct {
		OCS struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		} `json:"ocs"`
	}
	if _, err := n.call(ctx, "POST", "/ocs/v2.php/apps/spreed/api/v4/room", admin, map[string]any{"roomType": 2, "roomName": "bench"}, &room); err != nil {
		return err
	}
	n.room = room.OCS.Data.Token
	for i := range count {
		name := userName(i)
		if _, err := n.call(ctx, "POST", "/ocs/v2.php/cloud/users", admin, map[string]string{"userid": name, "password": password}, nil); err != nil {
			return err
		}
		if _, err := n.call(ctx, "POST", "/ocs/v2.php/apps/spreed/api/v4/room/"+n.room+"/participants", admin, map[string]string{"newParticipant": name, "source": "users"}, nil); err != nil {
			return err
		}
		// Real clients sign in once and then use an app password, which the server checks far faster than a password.
		var app struct {
			OCS struct {
				Data struct {
					Password string `json:"apppassword"`
				} `json:"data"`
			} `json:"ocs"`
		}
		if _, err := n.call(ctx, "GET", "/ocs/v2.php/core/getapppassword", ocs(basic(name, password)), nil, &app); err != nil {
			return err
		}
		n.tokens[i] = basic(name, app.OCS.Data.Password)
	}
	return nil
}

func (n *nextcloud) Listen(ctx context.Context, i int, got func([]byte)) error {
	var raw []byte
	res, err := n.call(n.as(ctx, i), "GET", chatPath+n.room+"?lookIntoFuture=0&limit=1", ocs(n.tokens[i]), nil, &raw)
	if err != nil {
		return err
	}
	last := res.Header.Get("X-Chat-Last-Given")
	if last == "" {
		last = "0"
	}
	go func() {
		for ctx.Err() == nil {
			var data []byte
			res, err := n.call(n.as(ctx, i), "GET", chatPath+n.room+"?lookIntoFuture=1&limit=200&timeout=30&lastKnownMessageId="+last, ocs(n.tokens[i]), nil, &data)
			if res != nil && res.StatusCode == http.StatusNotModified {
				continue
			}
			if err != nil {
				time.Sleep(200 * time.Millisecond)
				continue
			}
			if h := res.Header.Get("X-Chat-Last-Given"); h != "" {
				last = h
			}
			got(data)
		}
	}()
	return nil
}

func (n *nextcloud) Send(ctx context.Context, i int, text string) error {
	_, err := n.call(n.as(ctx, i), "POST", chatPath+n.room, ocs(n.tokens[i]), map[string]string{"message": text}, nil)
	return err
}
