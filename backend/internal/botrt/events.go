package botrt

import (
	"encoding/json"
	"strings"

	"cove/backend/internal/botpkg"
	"cove/backend/internal/bots"
	"cove/backend/internal/models"
)

// EventSchedule is the dispatcher event name the manager uses for a timer that fired (the bot dispatcher has no
// such event; timers are the runtime's own).
const EventSchedule = "bot_schedule"

// EventStart is sent to a bot when it was just installed, updated, switched on or had its settings changed. It needs
// no permission. A bot that uses timers sets them when it sees it.
const EventStart = "bot_runtime_start"

// Timer is the payload of EventSchedule.
type Timer struct {
	Name    string `json:"name"`
	Payload string `json:"payload"`
}

// The guest sees one JSON object per event. "v" is the ABI version. Which keys are present depends on "type":
//
//	message      channel_id, message{id,text,reply_to,mentioned}, user
//	command      channel_id, command{name,args,options}, message{id,...} (a typed !name), user
//	member_join  channel_id, user
//	reaction     channel_id, reaction{message_id,emoji,added}, user
//	schedule     schedule{name,payload}
type guestEvent struct {
	V         int            `json:"v"`
	Type      string         `json:"type"`
	Bot       guestBot       `json:"bot"`
	ChannelID string         `json:"channel_id,omitempty"`
	User      *bots.Author   `json:"user,omitempty"`
	Message   *guestMessage  `json:"message,omitempty"`
	Command   *guestCommand  `json:"command,omitempty"`
	Reaction  *guestReaction `json:"reaction,omitempty"`
	Schedule  *Timer         `json:"schedule,omitempty"`
}

type guestBot struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type guestMessage struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	ReplyTo   string `json:"reply_to,omitempty"`
	Mentioned bool   `json:"mentioned,omitempty"`
}

type guestCommand struct {
	Name    string         `json:"name"`
	Args    string         `json:"args"`
	Options map[string]any `json:"options,omitempty"`
}

type guestReaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
	Added     bool   `json:"added"`
}

// translator turns dispatcher events into guest events, for the events the bot asked for and the admin approved.
type translator struct {
	bot      guestBot
	events   map[string]bool
	commands map[string]bool
}

func newTranslator(botID, username string, perm models.BotPermissions, m *botpkg.Manifest) *translator {
	t := &translator{bot: guestBot{ID: botID, Username: username}, events: map[string]bool{}, commands: map[string]bool{}}
	for _, e := range perm.Events {
		t.events[e] = true
	}
	if m != nil {
		for _, c := range m.Commands {
			t.commands[c.Name] = true
		}
	}
	return t
}

// translate returns the JSON the guest receives, or false when the bot does not want this event (it did not ask for
// it, it comes from another bot, or it is not about a chat the dispatcher says the bot is in).
func (t *translator) translate(eventType string, payload json.RawMessage) ([]byte, bool) {
	ev := guestEvent{V: ABIVersion, Bot: t.bot}
	switch eventType {
	case bots.EventMessageCreate:
		var m bots.MessageDTO
		if json.Unmarshal(payload, &m) != nil || m.Author.IsBot || m.Type != string(models.MessageTypeText) {
			return nil, false
		}
		ev.ChannelID, ev.User = m.ChannelID, &m.Author
		ev.Message = &guestMessage{ID: m.ID, Text: m.Content, ReplyTo: m.ReplyToID, Mentioned: m.Mentioned}
		if name, args, ok := t.typedCommand(m.Content); ok && t.events[botpkg.EventCommands] {
			ev.Type, ev.Command = "command", &guestCommand{Name: name, Args: args}
			break
		}
		if !t.events[botpkg.EventMessages] && (!t.events[botpkg.EventMentions] || !m.Mentioned) {
			return nil, false
		}
		ev.Type = "message"
	case bots.EventInteractionCreate:
		var in bots.InteractionEvent
		if json.Unmarshal(payload, &in) != nil || in.Type != models.InteractionCommand || !t.events[botpkg.EventCommands] {
			return nil, false
		}
		var d struct {
			Name    string         `json:"name"`
			Options map[string]any `json:"options"`
		}
		if json.Unmarshal(in.Data, &d) != nil || !t.commands[d.Name] {
			return nil, false
		}
		args, _ := d.Options["args"].(string)
		ev.Type, ev.ChannelID, ev.User = "command", in.ChannelID, &in.User
		ev.Command = &guestCommand{Name: d.Name, Args: strings.TrimSpace(args), Options: d.Options}
		if in.InvocationID != "" {
			// Like a typed command: the message that shows it, so the bot can reply to it.
			ev.Message = &guestMessage{ID: in.InvocationID, Text: "/" + d.Name + " " + strings.TrimSpace(args)}
		}
	case bots.EventMemberJoin:
		var m bots.MemberEvent
		if json.Unmarshal(payload, &m) != nil || m.User.IsBot || !t.events[botpkg.EventMemberJoin] {
			return nil, false
		}
		ev.Type, ev.ChannelID, ev.User = "member_join", m.ChannelID, &m.User
	case bots.EventReactionUpdate:
		var r bots.ReactionEvent
		if json.Unmarshal(payload, &r) != nil || r.User.IsBot || !t.events[botpkg.EventReactions] {
			return nil, false
		}
		ev.Type, ev.ChannelID, ev.User = "reaction", r.ChannelID, &r.User
		ev.Reaction = &guestReaction{MessageID: r.MessageID, Emoji: r.Emoji, Added: r.Added}
	case EventStart:
		ev.Type = "start"
	case EventSchedule:
		var tm Timer
		if json.Unmarshal(payload, &tm) != nil || !t.events[botpkg.EventSchedule] {
			return nil, false
		}
		ev.Type, ev.Schedule = "schedule", &tm
	default:
		return nil, false
	}
	out, err := json.Marshal(ev)
	return out, err == nil
}

// typedCommand recognises a message that starts with ! or / and the name of one of the bot's commands.
func (t *translator) typedCommand(text string) (name, args string, ok bool) {
	text = strings.TrimSpace(text)
	if len(text) < 2 || (text[0] != '!' && text[0] != '/') {
		return "", "", false
	}
	name, args, _ = strings.Cut(text[1:], " ")
	if i := strings.IndexAny(name, "\n\r\t"); i >= 0 {
		name, args = name[:i], name[i+1:]+" "+args
	}
	name = strings.ToLower(name)
	if !t.commands[name] {
		return "", "", false
	}
	return name, strings.TrimSpace(args), true
}
