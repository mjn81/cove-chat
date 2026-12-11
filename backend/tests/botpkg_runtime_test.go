package tests

import (
	"context"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/botrt"
	"cove/backend/internal/bots"
	"cove/backend/internal/cluster"
	"cove/backend/internal/config"
)

func (e *pkgEnv) newManager(bus botrt.Bus, mut func(*botrt.Deps)) *botrt.Manager {
	d := botrt.Deps{
		Store: e.store, KEK: e.handler.KEK, Storage: e.handler.Storage, Bus: bus,
		Services: &botrt.Actions{Store: e.store, KEK: e.handler.KEK, Bots: e.disp, Policy: e.settings.Bots},
		Policy:   func() config.BotUploadsConfig { return e.settings.Bots().Uploads },
		Enabled:  func() bool { return e.settings.Bots().Enabled },
	}
	if mut != nil {
		mut(&d)
	}
	return botrt.NewManager(d)
}

func (e *pkgEnv) botReplies(t *testing.T, channelID string) int {
	t.Helper()
	msgs, err := e.store.ListMessages(channelID, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, m := range msgs {
		switch m.SenderID {
		case e.userID(t, "owner"), e.userID(t, "member"), e.userID(t, "admin"):
		default:
			n++
		}
	}
	return n
}

func (e *pkgEnv) say(t *testing.T, ch, text string) {
	t.Helper()
	e.userMessage(t, ch, e.userID(t, "member"), text)
	msgs, _ := e.store.ListMessages(ch, "", 1)
	e.disp.EmitMessage(bots.EventMessageCreate, msgs[0])
}

// In a cluster a code bot runs on exactly one node: an event that happens on another node is forwarded to it, and the
// node that is not the runner never runs the bot itself.
func TestBotPackage_ClusterRunsEachBotOnOneNode(t *testing.T) {
	e := newPkgEnv(t)
	net := cluster.NewNetwork()
	leader, follower := e.newManager(net.Join("a"), nil), e.newManager(net.Join("b"), nil)
	t.Cleanup(leader.Close)
	t.Cleanup(follower.Close)
	leader.SetActive(true)
	follower.SetActive(false)
	e.handler.BotRT = leader
	ch := e.channel(t, "cluster")
	file := echoPackage(t)
	resp := e.installPkg(t, e.owner, file, e.inspect(t, e.owner, file), ch)
	wantStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()

	// The message happened on the follower's node.
	e.disp.SetInternal(follower.Handle)
	e.say(t, ch, "/echo once")

	if got, ok := e.lastText(t, ch, 15*time.Second); !ok || got != "once" {
		t.Fatalf("the leader did not answer: %q %v", got, ok)
	}
	time.Sleep(1500 * time.Millisecond)
	if n := e.botReplies(t, ch); n != 1 {
		t.Fatalf("the bot replied %d times, want exactly once", n)
	}
	if calls := follower.Usage(e.userID(t, "echo_bot")).Calls; calls != 0 {
		t.Fatalf("the follower ran the bot %d times", calls)
	}
}

// A bot that keeps crashing is switched off by the server, with a reason, and an admin is told.
func TestBotPackage_CrashingBotIsSwitchedOff(t *testing.T) {
	e := newPkgEnv(t)
	var told []string
	var mu sync.Mutex
	e.rt.Close()
	e.rt = e.newManager(nil, func(d *botrt.Deps) {
		d.FailureLimit = 3
		d.Notify = func(s string) { mu.Lock(); told = append(told, s); mu.Unlock() }
	})
	e.rt.SetActive(true)
	t.Cleanup(e.rt.Close)
	e.handler.BotRT = e.rt
	e.disp.SetInternal(e.rt.Handle)

	ch := e.channel(t, "crashy")
	dir, _ := filepath.Abs("../internal/botrt/testdata/guest")
	manifest := `{"schema":1,"id":"test.crashy","name":"Crashy","version":"1.0.0","description":"Crashes.","author":"Test","kind":"wasm","username":"crashy_bot",` +
		`"permissions":{"events":["commands"],"actions":["send_message"]},"commands":[{"name":"crash","description":"Crash"}]}`
	wasm, err := botpkg.BuildWasm(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	file, err := botpkg.Pack(map[string][]byte{botpkg.FileManifest: []byte(manifest), botpkg.FileWasm: wasm}, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp := e.installPkg(t, e.owner, file, e.inspect(t, e.owner, file), ch)
	wantStatus(t, resp, http.StatusCreated)
	var item struct {
		BotID string `json:"bot_id"`
	}
	readJSON(t, resp, &item)

	for i := 0; i < 3; i++ {
		e.say(t, ch, "/crash")
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if b, err := e.store.GetBot(item.BotID); err == nil && b.Disabled {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	b, _ := e.store.GetBot(item.BotID)
	rec, _ := e.store.GetBotPackage(item.BotID)
	if !b.Disabled || rec.DisabledReason != "crashes" {
		t.Fatalf("disabled=%v reason=%q", b.Disabled, rec.DisabledReason)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(told) == 0 {
		t.Fatal("the admins were not told")
	}
}
