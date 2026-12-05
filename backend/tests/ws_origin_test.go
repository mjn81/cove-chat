package tests

import (
	"fmt"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"cove/backend/internal/auth"
	"cove/backend/internal/crypto"
	"cove/backend/internal/db/dbtest"
	"cove/backend/internal/store"
	"cove/backend/internal/ws"
)

// prodHub is a production-mode hub (no dev origin bypass) that only lists a web origin, like a real deployment.
func prodHub(t *testing.T) (srv *httptest.Server, token string) {
	t.Helper()
	srv, token, shutdown := prodHubManual(t)
	t.Cleanup(shutdown)
	return srv, token
}

// prodHubManual is prodHub with an explicit shutdown, which closes the server, the hub and then the database in
// the same order the real server does. shutdown is safe to call more than once.
func prodHubManual(t *testing.T) (srv *httptest.Server, token string, shutdown func()) {
	t.Helper()
	dir := t.TempDir()
	kek := crypto.DeriveKEK("ws-origin-test")
	database := dbtest.Open(t, dir, kek)
	dataStore := store.New(database)
	sessions := auth.NewSessionStore(time.Hour)
	hub := ws.NewHub(dataStore, sessions, kek, false, "https://chat.example.test")

	u, err := dataStore.CreateUser("origin_user", "password-123", "localhost")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	token, err = sessions.Create(u.ID, u.Username)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/ws", hub)
	srv = httptest.NewServer(mux)
	var once sync.Once
	shutdown = func() {
		once.Do(func() {
			srv.Close()
			hub.Close()
			_ = database.Close()
		})
	}
	return srv, token, shutdown
}

func dialWithOrigin(t *testing.T, srv *httptest.Server, token, origin string) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	h := http.Header{"Authorization": []string{"Bearer " + token}}
	if origin != "" {
		h.Set("Origin", origin)
	}
	conn, _, err := websocket.Dial(ctx, "ws"+srv.URL[4:]+"/ws", &websocket.DialOptions{HTTPHeader: h})
	if err == nil {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}
	return err
}

// The desktop shell connects with its own origin, which is never the server's frontend_origin. REST already
// allows it (CORS); the WebSocket must too, or the desktop app logs in but stays offline and cannot decrypt.
func TestWS_ProductionAcceptsDesktopOriginsAndConfiguredWebOrigin(t *testing.T) {
	t.Parallel()
	srv, token := prodHub(t)
	for _, origin := range []string{
		"https://chat.example.test", // the configured web origin
		"http://wails.localhost",    // desktop on Windows
		"https://wails.localhost",   // desktop on newer WebView2 setups
		"wails://wails", // desktop on macOS and Linux (the real Wails origin)
		"",                          // native clients (Android) send no Origin
	} {
		if err := dialWithOrigin(t, srv, token, origin); err != nil {
			t.Errorf("origin %q should be accepted: %v", origin, err)
		}
	}
}

func TestWS_ProductionStillRejectsForeignOrigins(t *testing.T) {
	t.Parallel()
	srv, token := prodHub(t)
	for _, origin := range []string{"https://evil.example", "http://localhost:34115", "http://wails.localhost.evil.example"} {
		if err := dialWithOrigin(t, srv, token, origin); err == nil {
			t.Errorf("origin %q must be rejected", origin)
		}
	}
}

// A connection starts a background push of channel keys that reads the database. Shutting down right after a
// client connects used to close the database underneath it and panic ("DB Closed"), crashing the process.
func TestWS_ShutdownWaitsForConnectionWork(t *testing.T) {
	t.Parallel()
	// The rounds are independent (each has its own server and database), so they run side by side; that also
	// makes the shutdown races more likely, not less.
	for i := 0; i < 60; i++ {
		t.Run(fmt.Sprintf("round-%d", i), func(t *testing.T) {
			t.Parallel()
			shutdownRound(t, i)
		})
	}
}

func shutdownRound(t *testing.T, i int) {
	srv, token, shutdown := prodHubManual(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	conn, _, err := websocket.Dial(ctx, "ws"+srv.URL[4:]+"/ws", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": []string{"Bearer " + token}},
	})
	cancel()
	if err != nil {
		t.Fatalf("round %d: dial: %v", i, err)
	}
	// The client leaves first (as in the CI crash), so the server closes immediately and the database is
	// shut while the key push may still be running.
	_ = conn.CloseNow()
	shutdown() // must not panic or leave goroutines touching a closed database
}
