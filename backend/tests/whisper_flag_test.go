package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"cove/backend/internal/models"
	"cove/backend/internal/ws"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// whisperFlagEnv is an admin test server that also serves the WebSocket hub, wired to the live Whisper switch.
type whisperFlagEnv struct {
	*adminEnv
	hub   *ws.Hub
	wsURL string
}

func newWhisperFlagEnv(t *testing.T) *whisperFlagEnv {
	t.Helper()
	e := newAdminEnv(t, "open")
	hub := ws.NewHub(e.store, e.handler.Sessions, e.handler.KEK, true, "http://localhost:5173")
	hub.SetWhisperEnabled(e.settings.WhisperEnabled)
	e.handler.Hub = hub
	mux := http.NewServeMux()
	mux.Handle("/ws", hub)
	mux.Handle("/", e.srv.Config.Handler)
	srv := httptest.NewServer(mux)
	t.Cleanup(func() {
		dropWSConns(t)
		srv.Close()
		hub.Close()
	})
	e.srv = srv // later requests (and the WebSocket) go through the combined mux
	return &whisperFlagEnv{adminEnv: e, hub: hub, wsURL: "ws" + srv.URL[4:] + "/ws"}
}

func (e *whisperFlagEnv) hasWhisperCap(t *testing.T) bool {
	t.Helper()
	var v struct {
		Capabilities []string `json:"capabilities"`
	}
	readJSON(t, e.get(t, "/api/version", "", nil), &v)
	return slices.Contains(v.Capabilities, "whisper")
}

func (e *whisperFlagEnv) dial(t *testing.T, ctx context.Context, token string) *websocket.Conn {
	t.Helper()
	c, _, err := websocket.Dial(ctx, e.wsURL, &websocket.DialOptions{HTTPHeader: http.Header{"Authorization": []string{"Bearer " + token}}})
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	t.Cleanup(func() { _ = c.CloseNow() })
	return c
}

// readUntil reads events until one of the given type arrives.
func readUntil(t *testing.T, ctx context.Context, c *websocket.Conn, typ string) models.WSMessage {
	t.Helper()
	for {
		var m models.WSMessage
		if err := wsjson.Read(ctx, c, &m); err != nil {
			t.Fatalf("waiting for %q: %v", typ, err)
		}
		if m.Type == typ {
			return m
		}
	}
}

func whisperEvent(t *testing.T, typ string, body map[string]any) *models.WSMessage {
	t.Helper()
	p, _ := json.Marshal(body)
	return &models.WSMessage{Type: typ, Payload: p}
}

func TestWhisperFlag_DefaultOn(t *testing.T) {
	t.Parallel()
	e := newWhisperFlagEnv(t)
	if !e.hasWhisperCap(t) {
		t.Fatal("whisper capability missing on a default server")
	}
	e.mustRegister(t, "owner")
	var cfg struct {
		Settings []struct {
			Key   string `json:"key"`
			Value any    `json:"value"`
		} `json:"settings"`
	}
	readJSON(t, e.get(t, "/api/admin/config", e.login(t, "owner"), nil), &cfg)
	found := false
	for _, s := range cfg.Settings {
		if s.Key == "whisper.enabled" {
			found = true
			if s.Value != true {
				t.Errorf("whisper.enabled = %v, want true", s.Value)
			}
		}
	}
	if !found {
		t.Error("whisper.enabled is not in the admin settings")
	}
}

func TestWhisperFlag_AdminToggleAndForbidden(t *testing.T) {
	t.Parallel()
	e := newWhisperFlagEnv(t)
	_, admin, member := e.seedRoles(t)

	resp := e.patchConfig(t, member, map[string]any{"whisper.enabled": false})
	wantStatus(t, resp, http.StatusForbidden)
	resp.Body.Close()
	if !e.hasWhisperCap(t) {
		t.Fatal("a non-admin switched Whisper off")
	}

	resp = e.patchConfig(t, admin, map[string]any{"whisper.enabled": false})
	wantStatus(t, resp, http.StatusOK)
	resp.Body.Close()
	if e.hasWhisperCap(t) {
		t.Fatal("whisper capability still advertised after the admin switched it off")
	}

	resp = e.patchConfig(t, admin, map[string]any{"whisper.enabled": true})
	wantStatus(t, resp, http.StatusOK)
	resp.Body.Close()
	if !e.hasWhisperCap(t) {
		t.Fatal("whisper capability not back after switching on")
	}

	// Persisted in config.toml and written to the audit log.
	var audit struct {
		Items []struct {
			Action string `json:"action"`
			Target string `json:"target"`
		} `json:"items"`
	}
	readJSON(t, e.do(t, "GET", "/api/admin/audit", admin, nil), &audit)
	n := 0
	for _, a := range audit.Items {
		if a.Action == "config.update" && a.Target == "whisper.enabled" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("audit has %d whisper.enabled changes, want 2: %+v", n, audit.Items)
	}
}

func TestWhisperFlag_OffRefusesRequestsAndPushesCapabilities(t *testing.T) {
	t.Parallel()
	e := newWhisperFlagEnv(t)
	_, admin, _ := e.seedRoles(t)
	for _, n := range []string{"alice", "bob"} {
		if _, err := e.store.CreateUser(n, testPassword, "chat.test"); err != nil {
			t.Fatal(err)
		}
	}
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	var ua, ub models.User
	readJSON(t, e.get(t, "/api/me", alice, nil), &ua)
	readJSON(t, e.get(t, "/api/me", bob, nil), &ub)
	if err := e.store.SendFriendRequest(ua.ID, ub.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.store.AcceptFriendRequest(ub.ID, ua.ID); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ca, cb := e.dial(t, ctx, alice), e.dial(t, ctx, bob)
	readUntil(t, ctx, ca, "hello")
	hello := readUntil(t, ctx, cb, "hello")
	if !slices.Contains(helloCaps(t, hello), "whisper") {
		t.Fatal("hello lacks whisper while it is on")
	}

	// A pending invitation exists before the switch goes off.
	if err := wsjson.Write(ctx, ca, whisperEvent(t, "whisper_init", map[string]any{"session_id": "s1", "target_user_id": ub.ID, "pub_key": "k", "expiry_mode": "persistent"})); err != nil {
		t.Fatal(err)
	}
	readUntil(t, ctx, cb, "whisper_init")

	resp := e.patchConfig(t, admin, map[string]any{"whisper.enabled": false})
	wantStatus(t, resp, http.StatusOK)
	resp.Body.Close()

	// Connected clients are told at once: a new hello without the capability.
	for _, c := range []*websocket.Conn{ca, cb} {
		m := readUntil(t, ctx, c, "hello")
		if slices.Contains(helloCaps(t, m), "whisper") {
			t.Fatal("pushed hello still lists whisper")
		}
	}

	// The pending invite cannot be accepted, new ones cannot be started, messages are not relayed.
	for _, tc := range []struct {
		conn *websocket.Conn
		ev   *models.WSMessage
	}{
		{cb, whisperEvent(t, "whisper_accept", map[string]any{"session_id": "s1", "pub_key": "k2"})},
		{ca, whisperEvent(t, "whisper_init", map[string]any{"session_id": "s2", "target_user_id": ub.ID, "pub_key": "k", "expiry_mode": "persistent"})},
		{ca, whisperEvent(t, "whisper_msg", map[string]any{"session_id": "s1", "ciphertext": "x", "nonce": "y"})},
	} {
		if err := wsjson.Write(ctx, tc.conn, tc.ev); err != nil {
			t.Fatal(err)
		}
		m := readUntil(t, ctx, tc.conn, "whisper_error")
		var p struct {
			Error  string `json:"error"`
			Code   string `json:"code"`
			Status int    `json:"status"`
		}
		_ = json.Unmarshal(m.Payload, &p)
		if p.Error != "whisper disabled on this server" || p.Code != "whisper_disabled" || p.Status != http.StatusForbidden {
			t.Errorf("%s refused with %+v", tc.ev.Type, p)
		}
	}
	if s, ok := e.hub.GetWhisperSession("s1"); !ok || !s.Pending {
		t.Error("the pending session was changed or deleted while Whisper was off")
	}

	// A new connection gets no invite replay and a hello without whisper.
	cb2 := e.dial(t, ctx, bob)
	if slices.Contains(helloCaps(t, readUntil(t, ctx, cb2, "hello")), "whisper") {
		t.Fatal("hello on a new connection lists whisper")
	}

	// Switching on again restores it for existing sessions.
	resp = e.patchConfig(t, admin, map[string]any{"whisper.enabled": true})
	wantStatus(t, resp, http.StatusOK)
	resp.Body.Close()
	if !slices.Contains(helloCaps(t, readUntil(t, ctx, cb, "hello")), "whisper") {
		t.Fatal("hello after switching on lacks whisper")
	}
	if err := wsjson.Write(ctx, cb, whisperEvent(t, "whisper_accept", map[string]any{"session_id": "s1", "pub_key": "k2"})); err != nil {
		t.Fatal(err)
	}
	readUntil(t, ctx, ca, "whisper_accept")
}

func helloCaps(t *testing.T, m models.WSMessage) []string {
	t.Helper()
	var p struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := json.Unmarshal(m.Payload, &p); err != nil {
		t.Fatal(err)
	}
	return p.Capabilities
}
