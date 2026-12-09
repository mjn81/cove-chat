package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/bots"
	"cove/backend/internal/models"
)

func TestEngine_CommandsReplyToTextAndSlashCommands(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)

	// A text command; the replies are answers to the person's message. (The test engine always rolls the highest number.)
	dto := m.send(t, bot, ch, "!roll 20")
	got := m.botMessages(t, ch, bot.BotID)
	if len(got) != 1 || got[0].Text != "🎲 @member rolled 20 on a 20-sided die." || got[0].ReplyTo != dto.ID || got[0].Type != models.MessageTypeText {
		t.Fatalf("roll = %+v", got)
	}
	for _, text := range []string{"/flip", "!choose pizza, tacos, sushi", "!8ball Will it rain?", "!8ball", "!roll"} {
		m.clk.Add(time.Second) // a bot may not post faster than the rate limit allows
		m.send(t, bot, ch, text)
	}
	got = m.botMessages(t, ch, bot.BotID)
	want := []string{
		"🎲 @member rolled 20 on a 20-sided die.",
		"🪙 @member flipped a coin: Tails.",
		"🤔 I pick: sushi",
		"🎱 Will it rain?\nVery doubtful.",
		"🎱 Ask me a yes or no question, for example: /8ball Will it rain tomorrow?",
		"🎲 @member rolled 6 on a 6-sided die.",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d messages: %+v", len(got), got)
	}
	for i := range want {
		if got[i].Text != want[i] {
			t.Errorf("reply %d = %q, want %q", i, got[i].Text, want[i])
		}
	}

	// Things it must ignore: other words, another bot's messages, a plain message, a command with no name.
	before := len(m.botMessages(t, ch, bot.BotID))
	m.send(t, bot, ch, "!unknowncommand")
	m.send(t, bot, ch, "roll without a prefix")
	m.send(t, bot, ch, "!")
	dto = m.textMessage(t, ch, m.userID(t, "admin"), "somebot", "!flip")
	dto.Author.IsBot = true
	m.engine.Handle(bot.BotID, bots.EventMessageCreate, dto)
	m.engine.Flush()
	if after := len(m.botMessages(t, ch, bot.BotID)); after != before {
		t.Fatalf("the bot answered something it should not have: %d -> %d", before, after)
	}
}

func TestEngine_SlashCommandsThroughTheInteractionEndpoint(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)

	resp := m.do(t, "POST", "/api/channels/"+ch+"/interactions", m.member, map[string]any{
		"bot_id": bot.BotID, "type": "command", "command": "roll", "options": map[string]any{"args": "100"},
	})
	wantStatus(t, resp, http.StatusAccepted)
	var out struct {
		Delivered bool `json:"delivered"`
	}
	readJSON(t, resp, &out)
	if !out.Delivered {
		t.Fatal("a marketplace bot has no gateway or webhook, but the server runs it, so it must count as delivered")
	}
	m.engine.Flush()
	got := m.botMessages(t, ch, bot.BotID)
	if len(got) != 1 || got[0].Text != "🎲 @member rolled 100 on a 100-sided die." {
		t.Fatalf("slash reply = %+v", got)
	}
	// An unregistered command is refused before the bot sees it.
	resp = m.do(t, "POST", "/api/channels/"+ch+"/interactions", m.member, map[string]any{"bot_id": bot.BotID, "type": "command", "command": "nope"})
	wantStatus(t, resp, http.StatusBadRequest)
}

func TestEngine_TextMessagesReachTheBotThroughTheDispatcher(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)

	msg := m.userMessage(t, ch, m.userID(t, "member"), "!flip")
	m.disp.EmitMessage(bots.EventMessageCreate, msg)
	mpWaitFor(t, func() bool { m.engine.Flush(); return len(m.botMessages(t, ch, bot.BotID)) == 1 })
}

func mpWaitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition not met in time")
}

func TestEngine_OnlyActsInChannelsItWasAddedTo(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	in := m.channel(t, "in")
	out := m.channel(t, "out")
	m.addToChannel(t, in, bot.BotID)

	m.send(t, bot, out, "!flip")
	if got := m.botMessages(t, out, bot.BotID); len(got) != 0 {
		t.Fatalf("answered in a channel it is not in: %+v", got)
	}
	m.send(t, bot, in, "!flip")
	if got := m.botMessages(t, in, bot.BotID); len(got) != 1 {
		t.Fatalf("did not answer where it is: %+v", got)
	}
	// Removed from the channel, it stops.
	wantStatus(t, m.do(t, "DELETE", "/api/channels/"+in+"/bots/"+bot.BotID, m.owner, nil), http.StatusOK)
	m.send(t, bot, in, "!flip")
	if got := m.botMessages(t, in, bot.BotID); len(got) != 1 {
		t.Fatalf("answered after being removed: %+v", got)
	}
}

func TestEngine_RateLimitsWhatABotPosts(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, bot.BotID)
	for i := 0; i < 12; i++ {
		m.send(t, bot, ch, "!flip")
	}
	if got := len(m.botMessages(t, ch, bot.BotID)); got != 5 {
		t.Fatalf("a flood produced %d messages, want the burst of 5", got)
	}
	m.clk.Add(3 * time.Second) // the budget refills with time
	m.send(t, bot, ch, "!flip")
	if got := len(m.botMessages(t, ch, bot.BotID)); got != 6 {
		t.Fatalf("after waiting: %d messages", got)
	}
}

func TestEngine_FAQ(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.faq", map[string]any{
		"entries":   "hours, open | Nine to five, {user}.\nwifi, wi-fi | Ask the desk",
		"not_found": "No idea.",
	})
	ch := m.channel(t, "help")
	m.addToChannel(t, ch, bot.BotID)
	for _, q := range []string{"!faq when are you open", "/faq WIFI", "!faq parking", "!faq"} {
		m.send(t, bot, ch, q)
	}
	got := m.botMessages(t, ch, bot.BotID)
	want := []string{"Nine to five, @member.", "Ask the desk", "No idea.", "Ask with /faq and a topic. Topics: hours, wifi"}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i].Text != want[i] {
			t.Errorf("answer %d = %q, want %q", i, got[i].Text, want[i])
		}
	}
}

func TestEngine_WelcomeGreetsNewMembers(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.welcome", map[string]any{"message": "Hello {user}, welcome to {channel}!"})
	ch := m.channel(t, "lobby")
	m.addToChannel(t, ch, bot.BotID)

	member := m.userID(t, "member")
	m.disp.EmitMember(bots.EventMemberJoin, ch, member)
	mpWaitFor(t, func() bool { m.engine.Flush(); return len(m.botMessages(t, ch, bot.BotID)) == 1 })
	got := m.botMessages(t, ch, bot.BotID)
	if got[0].Text != "Hello @member, welcome to lobby!" {
		t.Fatalf("greeting = %q", got[0].Text)
	}
	// It does not greet bots (itself joining, or another bot), and says nothing for leaves.
	other := m.createBot(t, m.admin, "otherbot", nil)
	m.engine.Handle(bot.BotID, bots.EventMemberJoin, bots.MemberEvent{ChannelID: ch, User: bots.Author{ID: other.ID, Username: "otherbot", IsBot: true}})
	m.engine.Handle(bot.BotID, bots.EventMemberLeave, bots.MemberEvent{ChannelID: ch, User: bots.Author{ID: member, Username: "member"}})
	m.engine.Flush()
	if len(m.botMessages(t, ch, bot.BotID)) != 1 {
		t.Fatal("greeted a bot or a leaver")
	}
}

func TestEngine_PollCreatesAPollWithTheExistingPollsFeature(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	m.clk.Set(time.Now().UTC().Truncate(time.Second)) // the polls feature judges "closed" by the real clock
	bot := m.installBot(t, "dev.covechat.quickpoll", map[string]any{"anonymous": true, "multiple": true, "hours": 2})
	ch := m.channel(t, "lunch")
	m.addToChannel(t, ch, bot.BotID)

	m.send(t, bot, ch, "!poll Where shall we eat? | Pizza | Tacos | Sushi")
	got := m.botMessages(t, ch, bot.BotID)
	if len(got) != 1 || got[0].Type != models.MessageTypePoll {
		t.Fatalf("poll = %+v", got)
	}
	var body struct {
		Q string   `json:"q"`
		O []string `json:"o"`
	}
	if err := json.Unmarshal([]byte(got[0].Text), &body); err != nil || body.Q != "Where shall we eat?" || strings.Join(body.O, ",") != "Pizza,Tacos,Sushi" {
		t.Fatalf("poll body = %q (%v)", got[0].Text, err)
	}
	p := got[0].Poll
	if p == nil || p.Options != 3 || !p.Anonymous || !p.Multiple || p.ClosesAt == nil || !p.ClosesAt.Equal(m.clk.Now().Add(2*time.Hour)) {
		t.Fatalf("poll settings = %+v", p)
	}
	// People can vote in it like in any poll.
	msgs, _ := m.store.ListMessages(ch, "", 10)
	res, err := m.store.SetPollVote(ch, msgs[0].ID, m.userID(t, "member"), []int{0, 2})
	if err != nil || res.State.TotalVoters != 1 {
		t.Fatalf("vote: %+v %v", res, err)
	}

	// Wrong use answers with the usage text and creates nothing.
	for _, bad := range []string{"!poll", "!poll Just a question", "!poll Q | only one option", "!poll Q | " + strings.Repeat("a | ", 10) + "k"} {
		before := len(m.botMessages(t, ch, bot.BotID))
		m.send(t, bot, ch, bad)
		after := m.botMessages(t, ch, bot.BotID)
		if len(after) != before+1 || after[len(after)-1].Type != models.MessageTypeText || !strings.HasPrefix(after[len(after)-1].Text, "Start a poll like this") {
			t.Errorf("%q -> %+v", bad, after[before:])
		}
		m.clk.Add(time.Minute)
	}
}

func TestEngine_ScheduledPostsOncePerSlot(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	bot := m.installBot(t, "dev.covechat.standup", map[string]any{"message": "Standup in {channel}!"})
	ch := m.channel(t, "team")
	other := m.channel(t, "second")
	m.addToChannel(t, ch, bot.BotID)
	m.addToChannel(t, other, bot.BotID) // no chat chosen: it posts in every chat it is in
	ctx := context.Background()
	count := func() int { return len(m.botMessages(t, ch, bot.BotID)) }

	m.engine.RunOnce(ctx) // Monday 09:29, not yet
	if count() != 0 {
		t.Fatal("posted before its time")
	}
	m.clk.Set(time.Date(2026, 12, 7, 9, 31, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if got := m.botMessages(t, ch, bot.BotID); len(got) != 1 || got[0].Text != "Standup in team!" {
		t.Fatalf("monday = %+v", got)
	}
	if got := m.botMessages(t, other, bot.BotID); len(got) != 1 || got[0].Text != "Standup in second!" {
		t.Fatalf("second chat = %+v", got)
	}

	// The same slot never posts twice, however often the job runs (a second engine stands for a second node).
	second := m.newEngine(false)
	defer second.Close()
	m.engine.RunOnce(ctx)
	second.RunOnce(ctx)
	m.clk.Add(time.Hour)
	second.RunOnce(ctx)
	if count() != 1 {
		t.Fatalf("posted %d times for one slot", count())
	}

	// Tuesday posts again; Saturday and Sunday are skipped (weekdays); the late window is respected.
	m.clk.Set(time.Date(2026, 12, 8, 9, 30, 0, 0, time.UTC))
	second.RunOnce(ctx)
	if count() != 2 {
		t.Fatalf("tuesday: %d", count())
	}
	m.clk.Set(time.Date(2026, 12, 12, 9, 40, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	m.clk.Set(time.Date(2026, 12, 13, 9, 40, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if count() != 2 {
		t.Fatalf("posted on a weekend: %d", count())
	}
	m.clk.Set(time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)) // Monday evening: the 09:30 slot is long past
	m.engine.RunOnce(ctx)
	if count() != 2 {
		t.Fatalf("posted far too late: %d", count())
	}
	// A server that was down at 09:30 still posts at 09:50.
	m.clk.Set(time.Date(2026, 12, 15, 9, 50, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if count() != 3 {
		t.Fatalf("catch-up: %d", count())
	}
}

func TestEngine_ScheduledHonoursTimezoneChatAndDays(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	ch := m.channel(t, "team")
	other := m.channel(t, "other")
	bot := m.installBot(t, "dev.covechat.standup", map[string]any{"channel": ch, "time": "09:30", "timezone": "Asia/Tehran", "days": "tue"})
	m.addToChannel(t, ch, bot.BotID)
	m.addToChannel(t, other, bot.BotID)
	ctx := context.Background()

	// 09:30 in Tehran is 06:00 UTC. Monday is the wrong day; Tuesday is right.
	m.clk.Set(time.Date(2026, 12, 7, 6, 5, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	m.clk.Set(time.Date(2026, 12, 8, 5, 55, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if len(m.botMessages(t, ch, bot.BotID)) != 0 {
		t.Fatal("posted on the wrong day or before the local time")
	}
	m.clk.Set(time.Date(2026, 12, 8, 6, 5, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if len(m.botMessages(t, ch, bot.BotID)) != 1 {
		t.Fatal("did not post at the local time")
	}
	if len(m.botMessages(t, other, bot.BotID)) != 0 {
		t.Fatal("posted in a chat it was not pointed at")
	}
}

func TestEngine_BirthdaysPostOnTheListedDates(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	ch := m.channel(t, "team")
	bot := m.installBot(t, "dev.covechat.birthdays", map[string]any{
		"dates": "12-09 | Sam | 5 years with us\n12-09 | Robin |\n03-14 | Alex\n\n",
	})
	m.addToChannel(t, ch, bot.BotID)
	ctx := context.Background()

	m.clk.Set(time.Date(2026, 12, 8, 9, 5, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	if len(m.botMessages(t, ch, bot.BotID)) != 0 {
		t.Fatal("posted on a day nobody is listed")
	}
	m.clk.Set(time.Date(2026, 12, 9, 9, 5, 0, 0, time.UTC))
	m.engine.RunOnce(ctx)
	m.engine.RunOnce(ctx)
	got := m.botMessages(t, ch, bot.BotID)
	if len(got) != 2 || got[0].Text != "🎉 Today we celebrate Sam! 5 years with us" || got[1].Text != "🎉 Today we celebrate Robin!" {
		t.Fatalf("birthdays = %+v", got)
	}
}

// feedServer serves an RSS feed whose items a test can change, and counts requests.
type feedServer struct {
	*httptest.Server
	mu     sync.Mutex
	items  []string // newest first
	status int
	hits   int
}

func newFeedServer(t *testing.T, items ...string) *feedServer {
	t.Helper()
	f := &feedServer{items: items, status: http.StatusOK}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.hits++
		if f.status != http.StatusOK {
			http.Error(w, "down", f.status)
			return
		}
		var b strings.Builder
		b.WriteString(`<?xml version="1.0"?><rss version="2.0"><channel><title>News</title>`)
		for _, it := range f.items {
			fmt.Fprintf(&b, `<item><title>%s</title><link>https://news.example/%s</link><guid>%s</guid></item>`, it, strings.ReplaceAll(it, " ", "-"), it)
		}
		b.WriteString(`</channel></rss>`)
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(f.Close)
	return f
}

func (f *feedServer) set(fn func(f *feedServer)) { f.mu.Lock(); defer f.mu.Unlock(); fn(f) }
func (f *feedServer) hitCount() int              { f.mu.Lock(); defer f.mu.Unlock(); return f.hits }

func TestEngine_RSSPostsNewItemsWithoutFlooding(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	feed := newFeedServer(t, "Item 5", "Item 4", "Item 3", "Item 2", "Item 1")
	ch := m.channel(t, "news")
	bot := m.installBot(t, "dev.covechat.news", map[string]any{"feed_url": feed.URL + "/feed.xml", "interval_minutes": 15, "max_items": 2})
	m.addToChannel(t, ch, bot.BotID)
	ctx := context.Background()
	texts := func() []string {
		var out []string
		for _, s := range m.botMessages(t, ch, bot.BotID) {
			out = append(out, s.Text)
		}
		return out
	}

	// The first poll posts only the newest two (oldest of them first), and remembers all five.
	m.engine.RunOnce(ctx)
	want := []string{"📰 Item 4\nhttps://news.example/Item-4", "📰 Item 5\nhttps://news.example/Item-5"}
	if got := texts(); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("first poll = %q", got)
	}
	// Not again before the interval (the feed is not even fetched).
	m.clk.Add(10 * time.Minute)
	m.engine.RunOnce(ctx)
	if feed.hitCount() != 1 || len(texts()) != 2 {
		t.Fatalf("polled too soon: hits=%d posts=%d", feed.hitCount(), len(texts()))
	}
	// Nothing new: no posts. Three new: only the max (the oldest two, in order); the rest are marked seen, not queued.
	m.clk.Add(10 * time.Minute)
	m.engine.RunOnce(ctx)
	if len(texts()) != 2 {
		t.Fatal("posted with nothing new")
	}
	feed.set(func(f *feedServer) { f.items = append([]string{"Item 8", "Item 7", "Item 6"}, f.items...) })
	m.clk.Add(16 * time.Minute)
	m.engine.RunOnce(ctx)
	got := texts()
	if len(got) != 4 || got[2] != "📰 Item 6\nhttps://news.example/Item-6" || got[3] != "📰 Item 7\nhttps://news.example/Item-7" {
		t.Fatalf("second batch = %q", got)
	}
	m.clk.Add(16 * time.Minute)
	m.engine.RunOnce(ctx)
	if len(texts()) != 4 {
		t.Fatal("an item that was skipped for the limit was posted later")
	}
}

func TestEngine_RSSSurvivesABrokenFeedAndWaitsBeforeRetrying(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	feed := newFeedServer(t, "Only")
	feed.set(func(f *feedServer) { f.status = http.StatusInternalServerError })
	ch := m.channel(t, "news")
	bot := m.installBot(t, "dev.covechat.news", map[string]any{"feed_url": feed.URL + "/f.xml", "interval_minutes": 30})
	m.addToChannel(t, ch, bot.BotID)
	ctx := context.Background()

	m.engine.RunOnce(ctx)
	m.clk.Add(time.Minute)
	m.engine.RunOnce(ctx)
	if feed.hitCount() != 1 || len(m.botMessages(t, ch, bot.BotID)) != 0 {
		t.Fatalf("hits=%d", feed.hitCount())
	}
	feed.set(func(f *feedServer) { f.status = http.StatusOK })
	m.clk.Add(31 * time.Minute)
	m.engine.RunOnce(ctx)
	if len(m.botMessages(t, ch, bot.BotID)) != 1 {
		t.Fatal("did not recover when the feed came back")
	}
}

func TestEngine_RSSRespectsThePrivateNetworkGuard(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	feed := newFeedServer(t, "Secret")
	ch := m.channel(t, "news")
	bot := m.installBot(t, "dev.covechat.news", map[string]any{"feed_url": feed.URL + "/f.xml"})
	m.addToChannel(t, ch, bot.BotID)

	// With "allow webhooks to private networks" off, the feed on the loopback address is never contacted.
	guarded := m.newEngine(false)
	defer guarded.Close()
	guarded.RunOnce(context.Background())
	if feed.hitCount() != 0 || len(m.botMessages(t, ch, bot.BotID)) != 0 {
		t.Fatalf("the private address guard was bypassed: hits=%d", feed.hitCount())
	}
	// With it on (an owner decision) the same feed works (once the retry interval has passed).
	m.clk.Add(2 * time.Hour)
	m.engine.RunOnce(context.Background())
	if feed.hitCount() != 1 || len(m.botMessages(t, ch, bot.BotID)) != 1 {
		t.Fatalf("hits=%d", feed.hitCount())
	}
}

func TestEngine_RSSDoesNothingUntilTheBotIsInAChat(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	feed := newFeedServer(t, "A")
	bot := m.installBot(t, "dev.covechat.news", map[string]any{"feed_url": feed.URL + "/f.xml"})
	m.engine.RunOnce(context.Background())
	if feed.hitCount() != 0 {
		t.Fatal("fetched a feed with nowhere to post it")
	}
	ch := m.channel(t, "news")
	m.addToChannel(t, ch, bot.BotID)
	m.engine.RunOnce(context.Background())
	if len(m.botMessages(t, ch, bot.BotID)) != 1 {
		t.Fatal("did not post once it was added")
	}
}

func TestEngine_BotsDoNotAnswerEachOther(t *testing.T) {
	t.Parallel()
	m := newMPEnv(t)
	a := m.installBot(t, "dev.covechat.dice", nil)
	b := m.installBot(t, "dev.covechat.dice", nil)
	ch := m.channel(t, "games")
	m.addToChannel(t, ch, a.BotID)
	m.addToChannel(t, ch, b.BotID)
	// A message from bot a that looks like a command is not acted on by bot b.
	msg := m.textMessage(t, ch, a.BotID, a.Username, "!flip")
	msg.Author.IsBot = true
	m.engine.Handle(b.BotID, bots.EventMessageCreate, msg)
	m.engine.Flush()
	if len(m.botMessages(t, ch, b.BotID)) != 0 {
		t.Fatal("bots answered each other")
	}
}
