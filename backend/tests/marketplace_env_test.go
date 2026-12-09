package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/bots"
	"cove/backend/internal/config"
	"cove/backend/internal/marketplace"
	"cove/backend/internal/models"
)

const shippedCatalogPath = "../../website/public/marketplace/v1/catalog.json"

// mpEnv is a bot environment with the Bot Marketplace wired in: a catalog server serving the shipped catalog (which a
// test may change), a catalog source and an engine on a clock the test controls.
type mpEnv struct {
	*botEnv
	engine *marketplace.Engine
	clk    *testClock

	catMu   sync.Mutex
	catalog marketplace.Catalog
	catSrv  *httptest.Server
	catDown bool
}

type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time      { c.mu.Lock(); defer c.mu.Unlock(); return c.t }
func (c *testClock) Set(t time.Time)     { c.mu.Lock(); c.t = t; c.mu.Unlock() }
func (c *testClock) Add(d time.Duration) { c.mu.Lock(); c.t = c.t.Add(d); c.mu.Unlock() }

// monday0929 is a Monday, one minute before the standup bot's default time of 09:30 (UTC).
var monday0929 = time.Date(2026, 12, 7, 9, 29, 0, 0, time.UTC)

func newMPEnv(t *testing.T) *mpEnv {
	t.Helper()
	raw, err := os.ReadFile(shippedCatalogPath)
	if err != nil {
		t.Fatalf("shipped catalog: %v", err)
	}
	m := &mpEnv{botEnv: newBotEnv(t), clk: &testClock{t: monday0929}}
	if err := json.Unmarshal(raw, &m.catalog); err != nil {
		t.Fatal(err)
	}
	m.catSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.catMu.Lock()
		defer m.catMu.Unlock()
		if m.catDown {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		if strings.HasSuffix(r.URL.Path, ".png") { // the avatars next to the catalog
			img, err := os.ReadFile(filepath.Join(filepath.Dir(shippedCatalogPath), path.Base(r.URL.Path)))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(img)
			return
		}
		if !strings.HasSuffix(r.URL.Path, "catalog.json") {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(m.catalog)
	}))
	t.Cleanup(m.catSrv.Close)

	m.handler.IsDev = false // so the minimum server version is enforced
	m.handler.ServerVersion = "0.12.0"
	m.settings.SetMarketplace(config.MarketplaceConfig{Enabled: true, URL: m.catSrv.URL + "/marketplace/v1/catalog.json"})
	m.handler.Marketplace = &marketplace.Source{
		Settings: func() marketplace.Settings {
			c := m.settings.Marketplace()
			return marketplace.Settings{Enabled: c.Enabled, URL: c.URL, RequireSignature: c.RequireSignature, PublicKey: c.PublicKey}
		},
		Now: m.clk.Now,
	}
	m.engine = m.newEngine(true)
	t.Cleanup(m.engine.Close)
	m.disp.SetInternal(m.engine.Handle)
	return m
}

// newEngine builds an engine on the test clock; allowPrivate lets feeds reach the loopback test servers.
func (m *mpEnv) newEngine(allowPrivate bool) *marketplace.Engine {
	return marketplace.NewEngine(marketplace.Deps{
		Store: m.store, KEK: m.handler.KEK,
		Client:  bots.NewFeedClient(func() bool { return allowPrivate }),
		Now:     m.clk.Now,
		Rand:    func(n int) int { return n - 1 }, // always the last choice, so replies are predictable
		Enabled: func() bool { return m.settings.Marketplace().Enabled },
	})
}

func (m *mpEnv) editCatalog(fn func(c *marketplace.Catalog)) {
	m.catMu.Lock()
	defer m.catMu.Unlock()
	fn(&m.catalog)
}

func (m *mpEnv) setCatalogDown(down bool) {
	m.catMu.Lock()
	m.catDown = down
	m.catMu.Unlock()
}

// entry returns a copy of the catalog entry with the id.
func (m *mpEnv) entry(t *testing.T, id string) marketplace.Entry {
	t.Helper()
	m.catMu.Lock()
	defer m.catMu.Unlock()
	for _, e := range m.catalog.Bots {
		if e.ID == id {
			return e
		}
	}
	t.Fatalf("no catalog entry %s", id)
	return marketplace.Entry{}
}

type installedBot struct {
	BotID           string         `json:"bot_id"`
	Username        string         `json:"username"`
	MarketplaceID   string         `json:"marketplace_id"`
	Name            string         `json:"name"`
	Version         string         `json:"version"`
	Kind            string         `json:"kind"`
	Config          map[string]any `json:"config"`
	Channels        []string       `json:"channels"`
	LatestVersion   string         `json:"latest_version"`
	UpdateAvailable bool           `json:"update_available"`
}

// installBot installs a catalog bot as the admin and returns it; it fails the test unless the install succeeds.
func (m *mpEnv) installBot(t *testing.T, id string, cfg map[string]any) installedBot {
	t.Helper()
	resp := m.do(t, "POST", "/api/admin/marketplace/install", m.admin, map[string]any{"id": id, "config": cfg})
	wantStatus(t, resp, http.StatusCreated)
	var out installedBot
	readJSON(t, resp, &out)
	return out
}

// addToChannel adds the installed bot to the channel the way an admin does (the scopes are chosen by the server).
func (m *mpEnv) addToChannel(t *testing.T, channelID, botID string) {
	t.Helper()
	resp := m.do(t, "PUT", "/api/channels/"+channelID+"/bots/"+botID, m.owner, nil)
	wantStatus(t, resp, http.StatusOK)
}

// say is one message in a channel as the tests read it.
type said struct {
	Sender  string
	Type    models.MessageType
	Text    string
	ReplyTo string
	Poll    *models.PollSettings
}

// messages returns the channel's messages, oldest first, with their plaintext.
func (m *mpEnv) messages(t *testing.T, channelID string) []said {
	t.Helper()
	list, err := m.store.ListMessages(channelID, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	var out []said
	for i := len(list) - 1; i >= 0; i-- {
		msg := list[i]
		text, _ := bots.Open(m.store, m.handler.KEK, msg)
		out = append(out, said{Sender: msg.SenderID, Type: msg.Type, Text: text, ReplyTo: msg.ReplyToID, Poll: msg.Poll})
	}
	return out
}

// botMessages returns the plaintext of what the bot said in the channel.
func (m *mpEnv) botMessages(t *testing.T, channelID, botID string) []said {
	t.Helper()
	var out []said
	for _, s := range m.messages(t, channelID) {
		if s.Sender == botID {
			out = append(out, s)
		}
	}
	return out
}

// textMessage is what the engine receives for a person's text message.
func (m *mpEnv) textMessage(t *testing.T, channelID, userID, username, text string) bots.MessageDTO {
	t.Helper()
	msg := m.userMessage(t, channelID, userID, text)
	return bots.MessageDTO{
		ID: msg.ID, ChannelID: channelID, Author: bots.Author{ID: userID, Username: username}, Type: string(models.MessageTypeText),
		Content: text, SentAt: msg.SentAt,
	}
}

// send hands the engine a person's message and waits for it to be handled.
func (m *mpEnv) send(t *testing.T, bot installedBot, channelID, text string) bots.MessageDTO {
	t.Helper()
	dto := m.textMessage(t, channelID, m.userID(t, "member"), "member", text)
	m.engine.Handle(bot.BotID, bots.EventMessageCreate, dto)
	m.engine.Flush()
	return dto
}

// uploadAvatar registers an avatar file owned by the named user and returns its id.
func (m *mpEnv) uploadAvatar(t *testing.T, username string) string {
	t.Helper()
	f, err := m.store.RegisterFile(m.userID(t, username), "", "image/png", "own-avatar", 1, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return f.ID
}
