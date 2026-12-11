package botrt

import (
	"errors"
	"strings"
	"sync"
	"time"

	"cove/backend/internal/bots"
	"cove/backend/internal/config"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Publisher broadcasts changes to the people in a chat (the WebSocket hub).
type Publisher interface {
	PublishMessage(eventType string, msg *models.Message)
	PublishChannelEvent(channelID, eventType string, payload any)
}

// Emitter tells the other bots of a chat what happened (the bot dispatcher).
type Emitter interface {
	EmitMessage(eventType string, msg *models.Message)
	EmitMessageDelete(channelID, messageID, senderID string)
}

// Actions is the production Services: what a code bot does reaches the chat through the same store, the same sealing
// of messages and the same broadcasts as a bot using the Bot API, and a bot can only touch a channel it is installed in.
type Actions struct {
	Store *store.Store
	KEK   []byte
	Hub   Publisher
	Bots  Emitter
	// Policy is the live Bot API policy (sub-bot limits). Nil means the defaults.
	Policy func() config.BotsConfig
	// Now is the clock; nil uses time.Now.
	Now func() time.Time

	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

const (
	// Per bot and channel: a burst of 5 messages, then one every half second. The same as marketplace bots.
	burstMessages = 5
	refillPerSec  = 2.0
)

func (a *Actions) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *Actions) allow(botID, channelID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.buckets == nil {
		a.buckets = map[string]*bucket{}
	}
	key := botID + ":" + channelID
	now := a.now()
	b := a.buckets[key]
	if b == nil {
		b = &bucket{tokens: burstMessages, at: now}
		a.buckets[key] = b
	}
	b.tokens = min(burstMessages, b.tokens+now.Sub(b.at).Seconds()*refillPerSec)
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// channelFor checks the bot is an active member of the channel with the messages.send scope and returns the channel.
// A channel the bot is not in is answered like one that does not exist, so a bot cannot probe for channels.
func (a *Actions) channelFor(botID, channelID string) (*models.Channel, error) {
	if channelID == "" {
		return nil, herr(ErrInvalid, "channel_id is missing")
	}
	scopes, ok := a.Store.BotChannelScopes(channelID, botID)
	if !ok || !store.HasScope(scopes, models.ScopeMessagesSend) {
		return nil, herr(ErrNotInChat, "the bot is not in that channel")
	}
	ch, err := a.Store.GetChannel(channelID)
	if err != nil {
		return nil, herr(ErrNotInChat, "the bot is not in that channel")
	}
	if ch.IsFederated() {
		return nil, herr(ErrDenied, "bots cannot act in shared channels")
	}
	return ch, nil
}

// dmAllowed applies the DM rules of the Bot API: in a direct chat the bot may only write to a person who interacted
// with it and who has not blocked it or closed DMs.
func (a *Actions) dmAllowed(ch *models.Channel, botID string) error {
	members, err := a.Store.GetChannelMembers(ch.ID)
	if err != nil || !ch.IsDM(len(members)) {
		return nil
	}
	for _, m := range members {
		if m.UserID == botID {
			continue
		}
		if !a.Store.HasBotContact(botID, m.UserID) {
			return herr(ErrDenied, "that person has not started a chat with the bot")
		}
		if ok, _ := a.Store.CanSendDM(botID, m.UserID); !ok {
			return herr(ErrDenied, "direct messages are not allowed here")
		}
	}
	return nil
}

func checkText(text string) (models.MessageType, []byte, error) {
	if strings.TrimSpace(text) == "" {
		return "", nil, herr(ErrInvalid, "the text is empty")
	}
	if _, err := bots.ValidateMessage(text, nil); err != nil {
		return "", nil, herr(ErrInvalid, "%s", bots.Reason(err))
	}
	return models.MessageTypeText, []byte(text), nil
}

// Send posts a text message as the bot.
func (a *Actions) Send(botID, channelID, text, replyTo string) (string, error) {
	typ, plain, err := checkText(text)
	if err != nil {
		return "", err
	}
	ch, err := a.channelFor(botID, channelID)
	if err != nil {
		return "", err
	}
	if err := a.dmAllowed(ch, botID); err != nil {
		return "", err
	}
	if replyTo != "" {
		if m, err := a.Store.GetMessage(channelID, replyTo); err != nil || m.ChannelID != channelID {
			return "", herr(ErrInvalid, "reply_to is not a message of this channel")
		}
	}
	if !a.allow(botID, channelID) {
		return "", herr(ErrRateLimit, "the bot is sending too fast in this channel")
	}
	nonce, ct, err := bots.Seal(a.Store, a.KEK, channelID, plain)
	if err != nil {
		logger.Warnf("botrt: could not seal a message of bot %s: %v", botID, err)
		return "", herr(ErrInternal, "something went wrong on the server")
	}
	msg := &models.Message{
		ID: store.NewMessageID(), ChannelID: channelID, SenderID: botID, Type: typ, Ciphertext: ct, Nonce: nonce,
		Compression: "none", ReplyToID: replyTo, SentAt: a.now().UTC(),
	}
	if err := a.Store.SaveMessage(msg); err != nil {
		logger.Warnf("botrt: could not save a message of bot %s: %v", botID, err)
		return "", herr(ErrInternal, "something went wrong on the server")
	}
	if a.Hub != nil {
		a.Hub.PublishMessage("message", msg)
	}
	if a.Bots != nil {
		a.Bots.EmitMessage(bots.EventMessageCreate, msg)
	}
	return msg.ID, nil
}

// ownMessage loads a message of the channel that the bot wrote.
func (a *Actions) ownMessage(botID, channelID, messageID string) (*models.Channel, *models.Message, error) {
	ch, err := a.channelFor(botID, channelID)
	if err != nil {
		return nil, nil, err
	}
	msg, err := a.Store.GetMessage(channelID, messageID)
	if err != nil || msg.ChannelID != channelID {
		return nil, nil, herr(ErrNotFound, "no such message")
	}
	if msg.SenderID != botID {
		return nil, nil, herr(ErrDenied, "a bot can only change its own messages")
	}
	return ch, msg, nil
}

// Edit replaces the text of one of the bot's own messages.
func (a *Actions) Edit(botID, channelID, messageID, text string) error {
	typ, plain, err := checkText(text)
	if err != nil {
		return err
	}
	_, msg, err := a.ownMessage(botID, channelID, messageID)
	if err != nil {
		return err
	}
	nonce, ct, err := bots.Seal(a.Store, a.KEK, channelID, plain)
	if err != nil {
		return herr(ErrInternal, "something went wrong on the server")
	}
	now := a.now().UTC()
	msg.Type, msg.Ciphertext, msg.Nonce, msg.Compression, msg.EditedAt = typ, ct, nonce, "none", &now
	if err := a.Store.UpdateMessage(msg); err != nil {
		return herr(ErrInternal, "something went wrong on the server")
	}
	if a.Hub != nil {
		a.Hub.PublishMessage("message_update", msg)
	}
	if a.Bots != nil {
		a.Bots.EmitMessage(bots.EventMessageUpdate, msg)
	}
	return nil
}

// Delete removes one of the bot's own messages.
func (a *Actions) Delete(botID, channelID, messageID string) error {
	_, msg, err := a.ownMessage(botID, channelID, messageID)
	if err != nil {
		return err
	}
	if err := a.Store.DeleteMessage(channelID, msg.ID); err != nil {
		return herr(ErrInternal, "something went wrong on the server")
	}
	if a.Hub != nil {
		a.Hub.PublishChannelEvent(channelID, "message_delete", map[string]string{"channel_id": channelID, "message_id": msg.ID})
	}
	if a.Bots != nil {
		a.Bots.EmitMessageDelete(channelID, msg.ID, botID)
	}
	return nil
}

// React adds or removes the bot's reaction on a message of the channel.
func (a *Actions) React(botID, channelID, messageID, emoji string, add bool) error {
	ch, err := a.channelFor(botID, channelID)
	if err != nil {
		return err
	}
	if !store.ValidReactionEmoji(emoji) {
		return herr(ErrInvalid, "that is not an emoji the server accepts")
	}
	if err := a.dmAllowed(ch, botID); err != nil {
		return err
	}
	if name, custom := store.CustomReactionName(emoji); custom && add && !a.Store.CustomEmojiExists(name) {
		return herr(ErrInvalid, "that custom emoji does not exist")
	}
	if m, err := a.Store.GetMessage(channelID, messageID); err != nil || m.ChannelID != channelID {
		return herr(ErrNotFound, "no such message")
	}
	res, err := a.Store.SetReaction(channelID, messageID, botID, emoji, add)
	switch {
	case errors.Is(err, db.ErrNotFound):
		return herr(ErrNotFound, "no such message")
	case errors.Is(err, store.ErrReactionLimit):
		return herr(ErrQuota, "that message has as many different reactions as it can hold")
	case err != nil:
		return herr(ErrInternal, "something went wrong on the server")
	}
	if !res.Changed || a.Hub == nil {
		return nil
	}
	for _, old := range res.Replaced {
		a.Hub.PublishChannelEvent(channelID, "reaction_update", map[string]any{
			"channel_id": channelID, "message_id": messageID, "emoji": old.Emoji, "user_id": botID, "added": false, "count": old.Count,
		})
	}
	a.Hub.PublishChannelEvent(channelID, "reaction_update", map[string]any{
		"channel_id": channelID, "message_id": messageID, "emoji": emoji, "user_id": botID, "added": add, "count": res.Count,
	})
	return nil
}

// Pin pins or unpins a message. The admin approved the manage_pins permission when installing the bot, which stands
// in for the channel role a person needs.
func (a *Actions) Pin(botID, channelID, messageID string, pin bool) error {
	if _, err := a.channelFor(botID, channelID); err != nil {
		return err
	}
	if pin {
		if m, err := a.Store.GetMessage(channelID, messageID); err != nil || m.ChannelID != channelID {
			return herr(ErrNotFound, "no such message")
		}
	}
	res, err := a.Store.SetPin(channelID, messageID, botID, pin)
	switch {
	case errors.Is(err, db.ErrNotFound):
		return herr(ErrNotFound, "no such message")
	case errors.Is(err, store.ErrMessagePinLimit):
		return herr(ErrQuota, "the chat already has as many pins as it can hold")
	case err != nil:
		return herr(ErrInternal, "something went wrong on the server")
	}
	if res.Changed && a.Hub != nil {
		a.Hub.PublishChannelEvent(channelID, "pins_update", map[string]any{
			"channel_id": channelID, "message_id": messageID, "pinned": pin,
			"pinned_by": res.Pin.PinnedBy, "pinned_at": res.Pin.PinnedAt, "actor_id": botID,
		})
	}
	return nil
}

// CreateSubBot creates a sub-bot of the bot, under the same rules as the Bot API (docs/bots-api.md): sub-bots must
// be switched on (bots.max_sub_bots_per_bot above 0), the bot's cap applies, and a sub-bot cannot create bots.
func (a *Actions) CreateSubBot(botID, username, description string) (SubBot, error) {
	cfg := config.DefaultBots()
	if a.Policy != nil {
		cfg = a.Policy()
	}
	parent, err := a.Store.GetBot(botID)
	if err != nil {
		return SubBot{}, herr(ErrNotFound, "the bot no longer exists")
	}
	if parent.ParentBotID != "" || cfg.Creation == config.BotCreationDisabled || cfg.MaxSubBotsPerBot <= 0 {
		return SubBot{}, herr(ErrDenied, "this server does not allow this bot to create sub-bots")
	}
	username = strings.TrimSpace(username)
	if !bots.ValidBotName(username) {
		return SubBot{}, herr(ErrInvalid, "the username must be 3-32 letters, digits or _")
	}
	if err := bots.ValidateDescription(description); err != nil {
		return SubBot{}, herr(ErrInvalid, "the description is too long")
	}
	domain := ""
	if owner, err := a.Store.GetUser(parent.OwnerID); err == nil {
		domain = owner.Domain
	}
	u, _, token, err := a.Store.CreateSubBot(parent, username, description, domain, cfg.MaxSubBotsPerBot)
	switch {
	case errors.Is(err, store.ErrSubBotLimit):
		return SubBot{}, herr(ErrQuota, "the bot already has as many sub-bots as it may")
	case errors.Is(err, store.ErrUsernameTaken):
		return SubBot{}, herr(ErrInvalid, "that username is taken")
	case err != nil:
		return SubBot{}, herr(ErrInternal, "something went wrong on the server")
	}
	return SubBot{ID: u.ID, Username: u.Username, Token: token}, nil
}
