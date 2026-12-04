package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"cove/backend/internal/auth"
	"cove/backend/internal/cluster"
	"cove/backend/internal/config"
	"cove/backend/internal/logger"
	"cove/backend/internal/middleware"
)

// What the REST API shares when several servers run behind one address: sessions, the throttles, used captcha
// challenges and the settings changed from the admin panel. Everything here is inert on a single server.

const (
	sessionsTopic = "sessions"
	settingsTopic = "settings"
	// settingsReloadEvery re-reads the shared settings even without an announcement, in case one was lost.
	settingsReloadEvery = 30 * time.Second
)

// sharedFailures counts events of one kind per name (account, client address) across servers, within a window that
// starts with the first. Names are hashed in the key. A nil value, and every call while Redis is unreachable, counts
// nothing: the caller's own count still applies.
type sharedFailures struct {
	node   *cluster.Node
	kind   string
	window time.Duration
}

func (s *sharedFailures) key(name string) string {
	return "count:" + s.kind + ":" + s.node.HashName(name)
}

func (s *sharedFailures) count(name string) int64 {
	if s == nil {
		return 0
	}
	n, err := s.node.Count(context.Background(), s.key(name))
	if err != nil {
		return 0
	}
	return n
}

func (s *sharedFailures) fail(name string) (int64, bool) {
	if s == nil {
		return 0, false
	}
	n, err := s.node.Incr(context.Background(), s.key(name), s.window)
	return n, err == nil
}

func (s *sharedFailures) reset(name string) {
	if s != nil {
		_ = s.node.Delete(context.Background(), s.key(name))
	}
}

// JoinCluster connects the API to the other servers and returns a function that stops its background work. Call it
// after the Handler is fully configured and before NewRouter.
func (h *Handler) JoinCluster(n *cluster.Node) (stop func()) {
	h.cluster = n

	h.Sessions.Share(h.Store.SharedSessions(), n.Healthy, func(c auth.SessionChange) {
		if body, err := json.Marshal(c); err == nil {
			n.Publish(sessionsTopic, body)
		}
	})
	n.Subscribe(sessionsTopic, func(m cluster.Message) {
		var c auth.SessionChange
		if err := json.Unmarshal(m.Data, &c); err != nil {
			logger.Warnf("api: malformed session announcement from node %s", m.From)
			return
		}
		h.Sessions.Apply(c)
	})

	h.logins.shared = &sharedFailures{node: n, kind: "login", window: loginWindow}
	h.stepUp.shared = &sharedFailures{node: n, kind: "stepup", window: stepUpWindow}
	h.signups.shared = &sharedFailures{node: n, kind: "signup", window: signupWindow}
	if h.Captcha != nil {
		h.Captcha.ShareReplays(func(signature string, ttl time.Duration) (bool, error) {
			return n.SetNX(context.Background(), "captcha:"+signature, "1", ttl)
		})
	}

	n.Subscribe(settingsTopic, func(cluster.Message) { h.applyLiveSettings() })
	n.OnReconnect(func() {
		h.Sessions.Invalidate()
		h.applyLiveSettings()
	})
	h.applyLiveSettings()

	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(settingsReloadEvery)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				h.applyLiveSettings()
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(done) })
		wg.Wait()
	}
}

// shareLimiter makes a per-address rate limit hold across servers.
func (h *Handler) shareLimiter(l *middleware.RateLimiter, name string, rps float64, burst int) {
	if h.cluster == nil {
		return
	}
	n := h.cluster
	l.Share(func(ctx context.Context, ip string) (bool, error) {
		return n.Take(ctx, "rate:"+name+":"+n.HashName(ip), rps, burst)
	})
}

// allowRate takes one token from the bucket named key: this server's, and with several servers the shared one too.
func (h *Handler) allowRate(ctx context.Context, key string, rps float64, burst int) bool {
	if !h.limiterFor(key, rps, burst).Allow() {
		return false
	}
	if h.cluster != nil {
		if ok, err := h.cluster.Take(ctx, "rate:"+key+":"+strconv.Itoa(burst), rps, burst); err == nil {
			return ok
		}
	}
	return true
}

// readConfig returns the settings in force: config.toml, and with several servers the changes made from the admin
// panel, which are stored in the database and take precedence over every server's file.
func (h *Handler) readConfig() (*config.Config, error) {
	if h.cluster == nil {
		return config.Read(h.ConfigPath)
	}
	saved, err := h.Store.ClusterSettings()
	if err != nil {
		return nil, err
	}
	changes := make([]config.ValidatedChange, 0, len(saved))
	for key, value := range saved {
		// One at a time: a setting an older or newer version no longer accepts must not discard the rest.
		c, err := config.ValidateChanges(map[string]any{key: value})
		if err != nil {
			logger.Warnf("api: ignoring the stored cluster setting %q: %v", key, err)
			continue
		}
		changes = append(changes, c...)
	}
	return config.ReadWith(h.ConfigPath, changes)
}

// saveClusterSettings stores live settings for all servers and tells them to reload.
func (h *Handler) saveClusterSettings(changes []config.ValidatedChange) error {
	values := make(map[string]any, len(changes))
	for _, c := range changes {
		values[c.Setting.Key] = c.Value
	}
	if err := h.Store.MergeClusterSettings(values); err != nil {
		return err
	}
	h.cluster.Publish(settingsTopic, nil)
	return nil
}

// singleNodeOnly refuses, with several servers, an action that works on one server's files or process, or rewrites
// the shared database underneath the others: restore, reset, deleting the server, self-update and restart.
func (h *Handler) singleNodeOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.cluster != nil {
			writeError(w, http.StatusConflict, "admin.errors.cluster_unsupported")
			return
		}
		next(w, r)
	}
}
