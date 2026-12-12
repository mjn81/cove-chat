package marketplace

import (
	"context"
	"encoding/json"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"time"

	"cove/backend/internal/bots"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Publisher broadcasts a stored message to the people in its chat (the WebSocket hub).
type Publisher interface {
	PublishMessage(eventType string, msg *models.Message)
}

// Emitter tells the bots of a chat about a message (the bot dispatcher).
type Emitter interface {
	EmitMessage(eventType string, msg *models.Message)
}

// Deps wires an Engine. Store and KEK are required.
type Deps struct {
	Store *store.Store
	KEK   []byte
	Hub   Publisher
	Bots  Emitter
	// Client fetches RSS feeds. It must be the SSRF-guarded client (bots.NewFeedClient) so a feed address cannot point
	// into the server's own network unless the admin allowed private networks. Nil disables rss bots.
	Client *http.Client
	// Now is the clock; nil uses time.Now.
	Now func() time.Time
	// Rand returns a number in [0, n); nil uses math/rand.
	Rand func(n int) int
	// Enabled is the marketplace switch (marketplace.enabled), read live. Nil means enabled.
	Enabled func() bool
	// PackagesEnabled is the switch for uploaded packages' rules (bots.uploads.enabled), read live. Their rules run in
	// this engine too, but the marketplace switch does not apply to them. Nil means enabled.
	PackagesEnabled func() bool
}

// Engine runs installed marketplace bots. Event-driven kinds (commands, welcome, poll) react to chat events handed to
// Handle; time-driven kinds (scheduled, rss) run from Run, which belongs on one node of a cluster at a time (the
// cluster leader jobs), exactly like scheduled messages. A bot only ever acts in a channel it is installed in.
type Engine struct {
	Deps

	queue chan job
	wg    sync.WaitGroup
	done  chan struct{}

	mu      sync.Mutex
	buckets map[string]*bucket
}

type job struct {
	botID   string
	event   string
	payload any
}

type bucket struct {
	tokens float64
	at     time.Time
}

const (
	queueSize = 512
	// Per bot and channel: a burst of 5 messages, then one every half second.
	burstMessages = 5
	refillPerSec  = 2.0
	// lateWindow is how long after its time a scheduled message is still sent (a server that was down at 09:00 posts at 09:05).
	lateWindow = 6 * time.Hour
)

// NewEngine starts the engine's worker. Call Close to stop it.
func NewEngine(d Deps) *Engine {
	e := &Engine{Deps: d, queue: make(chan job, queueSize), done: make(chan struct{}), buckets: map[string]*bucket{}}
	go e.worker()
	return e
}

// Close stops the worker. Work already queued is dropped.
func (e *Engine) Close() { close(e.done) }

func (e *Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e *Engine) rnd(n int) int {
	if n <= 1 {
		return 0
	}
	if e.Rand != nil {
		return e.Rand(n)
	}
	return rand.IntN(n)
}

func (e *Engine) enabled() bool { return e.Enabled == nil || e.Enabled() }

// enabledFor applies the switch that governs the bot: the marketplace's for a catalog bot, the uploads' for a package.
func (e *Engine) enabledFor(marketplaceID string) bool {
	if strings.HasPrefix(marketplaceID, PackagePrefix) {
		return e.PackagesEnabled == nil || e.PackagesEnabled()
	}
	return e.enabled()
}

// ScopesFor returns the install scopes a marketplace bot of this kind gets in a channel. They are fixed by the kind,
// not chosen by whoever adds the bot to a channel: the least the kind needs.
func ScopesFor(kind string) []string {
	switch kind {
	case KindCommands, KindPoll:
		return []string{models.ScopeMessagesRead, models.ScopeMessagesSend}
	case KindWelcome:
		return []string{models.ScopeMessagesSend, models.ScopeMembersRead}
	default:
		return []string{models.ScopeMessagesSend}
	}
}

// Flush waits until every queued event has been handled (tests).
func (e *Engine) Flush() { e.wg.Wait() }

// Handle takes a bot event from the dispatcher. It reports whether the bot is a marketplace bot, in which case the
// engine handled (or deliberately ignored) the event and nothing goes to a gateway or webhook.
func (e *Engine) Handle(botID, eventType string, payload any) bool {
	b, err := e.Store.GetBot(botID)
	if err != nil || b.MarketplaceID == "" {
		return false
	}
	if !e.enabledFor(b.MarketplaceID) || b.Disabled {
		return true
	}
	switch eventType {
	case bots.EventMessageCreate, bots.EventInteractionCreate, bots.EventMemberJoin:
	default:
		return true
	}
	e.wg.Add(1)
	select {
	case e.queue <- job{botID: botID, event: eventType, payload: payload}:
	default:
		e.wg.Done()
		logger.Warnf("marketplace: event queue full, dropping %s for bot %s", eventType, botID)
	}
	return true
}

func (e *Engine) worker() {
	for {
		select {
		case <-e.done:
			return
		case j := <-e.queue:
			e.process(j)
			e.wg.Done()
		}
	}
}

func loadDefinition(in *models.MarketplaceInstall) (*Definition, error) {
	var def Definition
	if err := json.Unmarshal(in.Definition, &def); err != nil {
		return nil, err
	}
	return &def, nil
}

func (e *Engine) process(j job) {
	defer func() {
		if r := recover(); r != nil {
			logger.Errorf("marketplace: bot %s crashed on %s: %v", j.botID, j.event, r)
		}
	}()
	in, err := e.Store.GetMarketplaceInstall(j.botID)
	if err != nil {
		return
	}
	def, err := loadDefinition(in)
	if err != nil {
		logger.Warnf("marketplace: bot %s has an unreadable definition: %v", j.botID, err)
		return
	}
	switch p := j.payload.(type) {
	case bots.MessageDTO:
		e.onMessage(in, def, p)
	case bots.InteractionEvent:
		e.onInteraction(in, def, p)
	case bots.MemberEvent:
		e.onMemberJoin(in, def, p)
	}
}

func (e *Engine) channelName(channelID string) string {
	if ch, err := e.Store.GetChannel(channelID); err == nil {
		return ch.Name
	}
	return ""
}

func (e *Engine) context(in *models.MarketplaceInstall, channelID, username, args string) Context {
	return Context{Username: username, Channel: e.channelName(channelID), Args: args, Config: in.Config, Date: e.now().UTC().Format("2006-01-02")}
}

// onMessage reacts to a message that starts with ! or / and a command name.
func (e *Engine) onMessage(in *models.MarketplaceInstall, def *Definition, m bots.MessageDTO) {
	if (in.Kind != KindCommands && in.Kind != KindPoll) || m.Author.IsBot || m.Type != string(models.MessageTypeText) {
		return
	}
	text := strings.TrimSpace(m.Content)
	if len(text) < 2 || (text[0] != '!' && text[0] != '/') {
		return
	}
	name, args, _ := strings.Cut(text[1:], " ")
	if i := strings.IndexAny(name, "\n\r\t"); i >= 0 { // "/roll\n20"
		name, args = name[:i], name[i+1:]+" "+args
	}
	for i := range def.Commands {
		if def.Commands[i].Name == strings.ToLower(name) {
			e.runCommand(in, def, &def.Commands[i], m.ChannelID, m.Author.Username, strings.TrimSpace(args), m.ID)
			return
		}
	}
}

// onInteraction answers a slash command. Its only option is `args`, the text after the command name.
func (e *Engine) onInteraction(in *models.MarketplaceInstall, def *Definition, ev bots.InteractionEvent) {
	if ev.Type != models.InteractionCommand {
		return
	}
	var data struct {
		Name    string         `json:"name"`
		Options map[string]any `json:"options"`
	}
	if json.Unmarshal(ev.Data, &data) != nil {
		return
	}
	args, _ := data.Options["args"].(string)
	for i := range def.Commands {
		if def.Commands[i].Name == data.Name {
			e.runCommand(in, def, &def.Commands[i], ev.ChannelID, ev.User.Username, strings.TrimSpace(args), ev.InvocationID)
			return
		}
	}
}

// onMemberJoin greets someone who joined a chat the welcome bot is in.
func (e *Engine) onMemberJoin(in *models.MarketplaceInstall, def *Definition, ev bots.MemberEvent) {
	if in.Kind != KindWelcome || ev.User.IsBot {
		return
	}
	c := e.context(in, ev.ChannelID, ev.User.Username, "")
	e.say(in.BotID, ev.ChannelID, Expand(def.Template, c, e.rnd), "")
}

// runCommand answers one use of a command.
func (e *Engine) runCommand(in *models.MarketplaceInstall, def *Definition, cmd *Command, channelID, username, args, replyTo string) {
	c := e.context(in, channelID, username, args)
	switch {
	case in.Kind == KindPoll:
		e.runPoll(in, cmd, channelID, c, replyTo)
	case cmd.RequireArgs && args == "":
		e.say(in.BotID, channelID, Expand(cmd.Usage, c, e.rnd), replyTo)
	case cmd.Lookup != "":
		e.say(in.BotID, channelID, e.lookup(cmd, c), replyTo)
	default:
		tpl := cmd.Reply
		if len(cmd.Replies) > 0 {
			tpl = cmd.Replies[e.rnd(len(cmd.Replies))]
		}
		e.say(in.BotID, channelID, Expand(tpl, c, e.rnd), replyTo)
	}
}

// lookup answers an FAQ command: the best matching line of the command's text setting, or the topics, or NotFound.
func (e *Engine) lookup(cmd *Command, c Context) string {
	entries := parseFAQ(configString(c.Config[cmd.Lookup]))
	if strings.TrimSpace(c.Args) == "" {
		var topics []string
		for _, f := range entries {
			topics = append(topics, f.keywords[0])
		}
		if len(topics) == 0 {
			return Expand(cmd.NotFound, c, e.rnd)
		}
		return "Ask with /" + cmd.Name + " and a topic. Topics: " + strings.Join(topics, ", ")
	}
	if best := bestFAQ(entries, c.Args); best != nil {
		return Expand(best.answer, c, e.rnd)
	}
	return Expand(cmd.NotFound, c, e.rnd)
}

type faqEntry struct {
	keywords []string
	answer   string
}

func parseFAQ(text string) []faqEntry {
	var out []faqEntry
	for _, line := range strings.Split(text, "\n") {
		kw, ans, ok := strings.Cut(line, "|")
		ans = strings.TrimSpace(ans)
		if !ok || ans == "" {
			continue
		}
		var words []string
		for _, w := range strings.Split(kw, ",") {
			if w = strings.ToLower(strings.TrimSpace(w)); w != "" {
				words = append(words, w)
			}
		}
		if len(words) > 0 {
			out = append(out, faqEntry{keywords: words, answer: ans})
		}
	}
	return out
}

// bestFAQ picks the entry whose keywords occur most often in the question; a question that is only a keyword (or part
// of one) also matches.
func bestFAQ(entries []faqEntry, question string) *faqEntry {
	q := strings.ToLower(question)
	bestScore, bestIdx := 0, -1
	for i, f := range entries {
		score := 0
		for _, k := range f.keywords {
			switch {
			case strings.Contains(q, k):
				score += 2 + len(strings.Fields(k))
			case len(q) >= 3 && strings.Contains(k, q):
				score++
			}
		}
		if score > bestScore {
			bestScore, bestIdx = score, i
		}
	}
	if bestIdx < 0 {
		return nil
	}
	return &entries[bestIdx]
}

// ---- Posting ------------------------------------------------------------------------------------------------------ //

// allow spends one token of the bot's budget in the channel.
func (e *Engine) allow(botID, channelID string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	key := botID + ":" + channelID
	now := e.now()
	b := e.buckets[key]
	if b == nil {
		b = &bucket{tokens: burstMessages, at: now}
		e.buckets[key] = b
	}
	b.tokens = min(burstMessages, b.tokens+now.Sub(b.at).Seconds()*refillPerSec)
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// canSpeak checks that the bot is installed in the channel with the right to send.
func (e *Engine) canSpeak(botID, channelID string) bool {
	scopes, ok := e.Store.BotChannelScopes(channelID, botID)
	return ok && store.HasScope(scopes, models.ScopeMessagesSend)
}

// say posts a text message as the bot. Anything refused (not installed there, too fast) is dropped quietly.
func (e *Engine) say(botID, channelID, text, replyTo string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	text = truncateRunes(text, bots.MaxTextRunes)
	e.post(botID, channelID, models.MessageTypeText, []byte(text), nil, replyTo)
}

// post seals and stores a message from the bot and tells the chat and the other bots.
func (e *Engine) post(botID, channelID string, typ models.MessageType, plain []byte, poll *models.PollSettings, replyTo string) {
	if !e.canSpeak(botID, channelID) || !e.allow(botID, channelID) {
		return
	}
	nonce, ct, err := bots.Seal(e.Store, e.KEK, channelID, plain)
	if err != nil {
		logger.Warnf("marketplace: could not seal a message of bot %s: %v", botID, err)
		return
	}
	msg := &models.Message{
		ID: store.NewMessageID(), ChannelID: channelID, SenderID: botID, Type: typ, Ciphertext: ct, Nonce: nonce,
		Compression: "none", ReplyToID: replyTo, SentAt: e.now().UTC(), Poll: poll,
	}
	if replyTo != "" {
		if m, err := e.Store.GetMessage(channelID, replyTo); err != nil || m.ChannelID != channelID {
			msg.ReplyToID = ""
		}
	}
	if err := e.Store.SaveMessage(msg); err != nil {
		logger.Warnf("marketplace: could not save a message of bot %s: %v", botID, err)
		return
	}
	if e.Hub != nil {
		e.Hub.PublishMessage("message", msg)
	}
	if e.Bots != nil {
		e.Bots.EmitMessage(bots.EventMessageCreate, msg)
	}
}

// ---- Poll --------------------------------------------------------------------------------------------------------- //

const (
	maxPollQuestion = 300
	maxPollOption   = 100
)

func (e *Engine) runPoll(in *models.MarketplaceInstall, cmd *Command, channelID string, c Context, replyTo string) {
	parts := strings.Split(c.Args, "|")
	var clean []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			clean = append(clean, p)
		}
	}
	usage := func() { e.say(in.BotID, channelID, Expand(cmd.Usage, c, e.rnd), replyTo) }
	if len(clean) < 1+models.MinPollOptions || len(clean) > 1+models.MaxPollOptions {
		usage()
		return
	}
	q, opts := clean[0], clean[1:]
	if runes(q) > maxPollQuestion {
		usage()
		return
	}
	for _, o := range opts {
		if runes(o) > maxPollOption {
			usage()
			return
		}
	}
	body, _ := json.Marshal(struct {
		Q string   `json:"q"`
		O []string `json:"o"`
	}{q, opts})
	settings := &models.PollSettings{Options: len(opts)}
	settings.Multiple, _ = in.Config["multiple"].(bool)
	settings.Anonymous, _ = in.Config["anonymous"].(bool)
	if hours, _ := in.Config["hours"].(float64); hours > 0 {
		t := e.now().UTC().Add(time.Duration(hours * float64(time.Hour)))
		settings.ClosesAt = &t
	}
	e.post(in.BotID, channelID, models.MessageTypePoll, body, settings, replyTo)
}

// ---- Registration ------------------------------------------------------------------------------------------------- //

// CommandsFor returns the slash commands to register for a bot with this definition: each command takes one optional
// text option, `args`.
func CommandsFor(botID string, def *Definition) []*models.BotCommand {
	var out []*models.BotCommand
	for _, c := range def.Commands {
		out = append(out, &models.BotCommand{
			BotID: botID, Name: c.Name, Description: c.Description,
			Options: []models.CommandOption{{Name: "args", Description: "Text after the command", Type: models.OptionString}},
		})
	}
	return out
}

// Run runs the time-driven kinds every interval until ctx ends. Start it from the cluster leader's jobs so a cluster
// runs it on one node at a time.
func (e *Engine) Run(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		e.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunOnce looks at every scheduled and rss bot once.
func (e *Engine) RunOnce(ctx context.Context) {
	list, err := e.Store.ListMarketplaceInstalls()
	if err != nil {
		logger.Warnf("marketplace: could not list installs: %v", err)
		return
	}
	now := e.now()
	for _, in := range list {
		if ctx.Err() != nil {
			return
		}
		if (in.Kind != KindScheduled && in.Kind != KindRSS) || !e.enabledFor(in.MarketplaceID) {
			continue
		}
		if b, err := e.Store.GetBot(in.BotID); err != nil || b.Disabled {
			continue
		}
		def, err := loadDefinition(in)
		if err != nil {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					logger.Errorf("marketplace: bot %s crashed: %v", in.BotID, r)
				}
			}()
			if in.Kind == KindScheduled {
				e.runScheduled(in, def, now)
			} else {
				e.runRSS(ctx, in, def, now)
			}
		}()
	}
}

// targets lists the channels a time-driven bot posts to: the one the admin chose, or every channel it is installed in.
func (e *Engine) targets(in *models.MarketplaceInstall) []string {
	if ch, _ := in.Config["channel"].(string); ch != "" {
		if e.canSpeak(in.BotID, ch) {
			return []string{ch}
		}
		return nil
	}
	installs, err := e.Store.ListBotInstalls(in.BotID)
	if err != nil {
		return nil
	}
	var out []string
	for _, i := range installs {
		if i.HasScope(models.ScopeMessagesSend) {
			out = append(out, i.ChannelID)
		}
	}
	return out
}
