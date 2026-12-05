package tests

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"cove/backend/internal/api"
	"cove/backend/internal/auth"
	"cove/backend/internal/bots"
	"cove/backend/internal/calls"
	"cove/backend/internal/cluster"
	"cove/backend/internal/clusternode"
	"cove/backend/internal/config"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/mediarouter"
	"cove/backend/internal/models"
	"cove/backend/internal/observe"
	"cove/backend/internal/rtc"
	"cove/backend/internal/storage"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"

	"github.com/alicebob/miniredis/v2"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	clusterTTL      = 1500 * time.Millisecond
	clusterPassword = "cluster-test-password"
)

// wireTap is a TCP proxy between one node and Redis. It records every byte in both directions, and cutting it
// simulates a node that lost Redis (a crash or a network partition). It listens on 127.0.0.1 only.
type wireTap struct {
	ln       net.Listener
	upstream string

	mu    sync.Mutex
	seen  bytes.Buffer
	conns []net.Conn
	cut   bool
}

func newWireTap(t *testing.T, upstream string) *wireTap {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	w := &wireTap{ln: ln, upstream: upstream}
	t.Cleanup(func() { _ = ln.Close(); w.setCut(true) })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go w.serve(c)
		}
	}()
	return w
}

func (w *wireTap) serve(c net.Conn) {
	w.mu.Lock()
	if w.cut {
		w.mu.Unlock()
		_ = c.Close()
		return
	}
	w.mu.Unlock()
	up, err := net.Dial("tcp", w.upstream)
	if err != nil {
		_ = c.Close()
		return
	}
	w.mu.Lock()
	w.conns = append(w.conns, c, up)
	w.mu.Unlock()
	pipe := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, io.TeeReader(src, w))
		_ = dst.Close()
		_ = src.Close()
	}
	go pipe(up, c)
	pipe(c, up)
}

func (w *wireTap) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.seen.Write(p)
}

func (w *wireTap) captured() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]byte(nil), w.seen.Bytes()...)
}

func (w *wireTap) setCut(cut bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.cut = cut
	if cut {
		for _, c := range w.conns {
			_ = c.Close()
		}
		w.conns = nil
	}
}

func (w *wireTap) url() string { return "redis://" + w.ln.Addr().String() }

// testNode is one full server of a test cluster.
type testNode struct {
	id       string
	tap      *wireTap
	node     *cluster.Node
	handler  *api.Handler
	settings *api.Settings
	hub      *ws.Hub
	member   *clusternode.Member
	engine   calls.Engine
	srv      *httptest.Server
	leading  atomic.Bool
}

type testCluster struct {
	redis *miniredis.Miniredis
	store *store.Store
	kek   []byte
	a, b  *testNode
}

// newTestCluster starts two full servers sharing one miniredis and one database. voiceMode is "webrtc" or "raw_udp".
func newTestCluster(t *testing.T, voiceMode string) *testCluster {
	t.Helper()
	m := miniredis.NewMiniRedis()
	if err := m.StartAddr("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	// miniredis keys only age when told to.
	stopClock, clockStopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(clockStopped)
		const step = 50 * time.Millisecond
		tick := time.NewTicker(step)
		defer tick.Stop()
		for {
			select {
			case <-stopClock:
				return
			case <-tick.C:
				m.FastForward(step)
			}
		}
	}()
	t.Cleanup(func() { close(stopClock); <-clockStopped })
	dir, err := os.MkdirTemp("", "cove-cluster-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	kek := crypto.DeriveKEK("cluster-test-master")
	database := dbtest.Open(t, dir, kek)
	t.Cleanup(func() { _ = database.Close() })
	c := &testCluster{redis: m, store: store.New(database), kek: kek}
	if _, err := c.store.EnsureSystemUser(); err != nil {
		t.Fatal(err)
	}
	start := func(id string) *testNode {
		n := &testNode{id: id, tap: newWireTap(t, m.Addr())}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		node, err := cluster.Connect(ctx, cluster.Options{
			URL: n.tap.url(), NodeID: id, Secret: kek, PingInterval: 50 * time.Millisecond, TTL: clusterTTL,
		})
		if err != nil {
			t.Fatalf("node %s: %v", id, err)
		}
		n.node = node
		sessions := auth.NewSessionStore(time.Hour, database)
		cfgPath := filepath.Join(dir, "config-"+id+".toml")
		if err := os.WriteFile(cfgPath, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		n.settings = api.NewSettings(api.SettingsInit{
			RegistrationMode: config.RegistrationOpen, MaxFileSizeMB: 10, MaxVideoSizeMB: 10, MaxVideoDurationSec: 60,
			Bots: config.DefaultBots(),
		})
		n.hub = ws.NewHub(c.store, sessions, kek, true, "")
		n.handler = &api.Handler{
			Store: c.store, Sessions: sessions, KEK: kek, Hub: n.hub, TokenTTL: time.Hour, IsDev: true,
			Storage:  &storage.FileSystemStorage{BaseDir: filepath.Join(dir, "uploads")},
			Settings: n.settings, ConfigPath: cfgPath,
		}
		dispatcher := bots.NewDispatcher(bots.Config{Store: c.store, KEK: kek,
			Enabled: func() bool { return n.settings.Bots().Enabled }, AllowPrivate: func() bool { return true }})
		n.handler.Bots = dispatcher
		n.hub.SetBotSink(dispatcher)
		n.hub.SetVoiceMode(voiceMode)

		var stopEngine func()
		if voiceMode == "raw_udp" {
			// Not listening: signalling is what is under test.
			r := mediarouter.New(mediarouter.Config{MaxParticipantsPerCall: 8}, c.store, n.hub)
			n.engine, stopEngine = r, r.Stop
		} else {
			manager, err := rtc.NewManager(rtc.Config{Mode: rtc.ModeWebRTC, MaxParticipantsPerCall: 8, LoopbackOnly: true}, c.store, n.hub)
			if err != nil {
				t.Fatal(err)
			}
			n.engine, stopEngine = manager, manager.Stop
		}
		n.member = clusternode.Join(node, clusternode.Parts{
			API: n.handler, Hub: n.hub, Bots: dispatcher, Calls: n.engine, VoiceEnabled: true,
		})

		probes := observe.New(observe.Options{DBCheck: c.store.Ping, ClusterCheck: func() error { return node.Check(context.Background()) }})
		mux := http.NewServeMux()
		probes.Register(mux)
		mux.Handle("/", api.NewRouter(n.handler, 10000, 10000))
		mux.Handle("/ws", n.handler.WrapWS(n.hub))
		mux.Handle("/gateway/bot", n.handler.WrapWS(dispatcher.GatewayHandler()))
		n.srv = httptest.NewServer(mux)

		leadCtx, stopLead := context.WithCancel(context.Background())
		led := make(chan struct{})
		go func() {
			defer close(led)
			n.member.Lead(leadCtx, func(ctx context.Context) {
				n.leading.Store(true)
				<-ctx.Done()
				n.leading.Store(false)
			})
		}()
		t.Cleanup(func() {
			stopLead()
			<-led
			n.member.Close()
			stopEngine()
			n.hub.Close()
			dispatcher.Close()
			n.srv.Close()
			_ = node.Close()
		})
		return n
	}
	c.a = start("node-a")
	c.b = start("node-b")
	return c
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// user registers on one node and signs in on another (or the same), returning the token and user id.
func (c *testCluster) user(t *testing.T, name string, on *testNode) (token, id string) {
	t.Helper()
	token = registerAndLogin(t, on.srv, name, clusterPassword)
	return token, getUser(t, on.srv, token).ID
}

func status(t *testing.T, n *testNode, method, path, token string, body any) int {
	t.Helper()
	var req *http.Request
	if body != nil {
		req = newJSONReq(t, method, n.srv.URL+path, token, jsonBody(t, body))
	} else {
		req = newJSONReq(t, method, n.srv.URL+path, token, nil)
	}
	resp := mustDo(t, req)
	_ = resp.Body.Close()
	return resp.StatusCode
}

// client is a connected socket whose frames are collected in the background, so tests can wait for one without
// closing the connection (a cancelled read closes it).
type client struct {
	t      *testing.T
	conn   *websocket.Conn
	mu     sync.Mutex
	frames []models.WSMessage
	closed atomic.Bool
}

func (n *testNode) connect(t *testing.T, token string) *client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn := wsDial(t, ctx, n.srv, token)
	conn.SetReadLimit(1 << 22)
	cl := &client{t: t, conn: conn}
	go func() {
		for {
			var m models.WSMessage
			if err := wsjson.Read(context.Background(), conn, &m); err != nil {
				cl.closed.Store(true)
				return
			}
			cl.mu.Lock()
			cl.frames = append(cl.frames, m)
			cl.mu.Unlock()
		}
	}()
	cl.waitFor("hello")
	return cl
}

func (c *client) send(typ string, payload any) {
	c.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsSend(c.t, ctx, c.conn, typ, payload)
}

func (c *client) find(typ string, contains ...string) (models.WSMessage, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, m := range c.frames {
		if m.Type != typ {
			continue
		}
		ok := true
		for _, s := range contains {
			ok = ok && bytes.Contains(m.Payload, []byte(s))
		}
		if ok {
			return m, true
		}
	}
	return models.WSMessage{}, false
}

func (c *client) waitFor(typ string, contains ...string) models.WSMessage {
	c.t.Helper()
	var got models.WSMessage
	eventually(c.t, "a "+typ+" frame", func() bool {
		m, ok := c.find(typ, contains...)
		got = m
		return ok
	})
	return got
}

// forget drops the frames received so far.
func (c *client) forget() {
	c.mu.Lock()
	c.frames = nil
	c.mu.Unlock()
}
