// Package covebot is the Go SDK for Cove bot packages (.covebot).
//
// A code bot is a WebAssembly module the server runs in a sandbox. It is event driven: the server calls the bot with
// one event at a time, and the bot acts through the host API (send a message, store a value, fetch an address, set a
// timer). Build it with the standard Go toolchain, no TinyGo needed:
//
//	GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o bot.wasm .
//
// A bot registers its handler in init(), because a reactor module runs init() but never main():
//
//	func init() { covebot.OnEvent(handle) }
//	func main() {}
//
// Keep state in the key-value store (KVSet, KVGet), not in variables: the server may restart the module at any time.
// The full reference is docs/design/bot-packages.md in the Cove repository.
package covebot

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ABIVersion is the host API version this SDK speaks (the import module is named cove_v1).
const ABIVersion = 1

// Event is what the server delivers to the bot. Type is "message", "command", "member_join", "reaction" or
// "schedule"; the fields that go with the type are set, the others are nil.
type Event struct {
	V         int       `json:"v"`
	Type      string    `json:"type"`
	Bot       BotRef    `json:"bot"`
	ChannelID string    `json:"channel_id"`
	User      *User     `json:"user"`
	Message   *Message  `json:"message"`
	Command   *Command  `json:"command"`
	Reaction  *Reaction `json:"reaction"`
	Schedule  *Schedule `json:"schedule"`
}

// BotRef is the bot's own account.
type BotRef struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// User is the person (or other account) an event is about.
type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	IsBot    bool   `json:"is_bot"`
}

// Message is a chat message as the bot sees it.
type Message struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	ReplyTo   string `json:"reply_to"`
	Mentioned bool   `json:"mentioned"`
}

// Command is a slash command (or a typed !name) addressed to the bot.
type Command struct {
	Name    string         `json:"name"`
	Args    string         `json:"args"`
	Options map[string]any `json:"options"`
}

// Reaction says someone added or removed a reaction.
type Reaction struct {
	MessageID string `json:"message_id"`
	Emoji     string `json:"emoji"`
	Added     bool   `json:"added"`
}

// Schedule is a timer of the bot that fired.
type Schedule struct {
	Name    string `json:"name"`
	Payload string `json:"payload"`
}

// Error is a refusal from the host: Code is one of invalid_request, permission_denied, not_found, rate_limited,
// quota_exceeded, forbidden_host, network_error, not_in_channel, internal.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// IsCode reports whether err is a host Error with this code.
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

var (
	handler func(*Event) error
	initFn  func() error
)

// OnEvent sets the function the server calls for every event. If it returns an error the call counts as a failure of
// the bot (shown in its log); a panic is a crash.
func OnEvent(fn func(ev *Event) error) { handler = fn }

// OnInit sets a function that runs once when the module starts (after init(), before the first event).
func OnInit(fn func() error) { initFn = fn }

// dispatch runs the handler for one raw event. The wasm export and the tests both call it.
func dispatch(raw []byte) int32 {
	if handler == nil {
		return 2
	}
	var ev Event
	if err := json.Unmarshal(raw, &ev); err != nil {
		Logf("error", "bad event: %v", err)
		return 3
	}
	if err := handler(&ev); err != nil {
		Logf("error", "%v", err)
		return 1
	}
	return 0
}

func runInit() int32 {
	if initFn == nil {
		return 0
	}
	if err := initFn(); err != nil {
		Logf("error", "init: %v", err)
		return 1
	}
	return 0
}

// call performs one host call: request JSON in, the {"ok":...} envelope out.
func call(name string, req, result any) error {
	var body []byte
	if req != nil {
		var err error
		if body, err = json.Marshal(req); err != nil {
			return err
		}
	}
	raw, err := hostCall(name, body)
	if err != nil {
		return err
	}
	var env struct {
		OK     bool            `json:"ok"`
		Result json.RawMessage `json:"result"`
		Error  *Error          `json:"error"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("bad reply from the host: %w", err)
	}
	if !env.OK {
		if env.Error == nil {
			return errors.New("the host refused the call")
		}
		return env.Error
	}
	if result != nil && len(env.Result) > 0 {
		return json.Unmarshal(env.Result, result)
	}
	return nil
}

// ---- Chat ---------------------------------------------------------------------------------------------------------- //

// SendMessage posts text in a channel the bot is in and returns the new message's id.
func SendMessage(channelID, text string) (string, error) { return send(channelID, text, "") }

// Reply posts text in the event's channel as a reply to the event's message (when it has one).
func Reply(ev *Event, text string) (string, error) {
	to := ""
	if ev.Message != nil {
		to = ev.Message.ID
	}
	return send(ev.ChannelID, text, to)
}

func send(channelID, text, replyTo string) (string, error) {
	var out struct {
		MessageID string `json:"message_id"`
	}
	err := call("send_message", map[string]string{"channel_id": channelID, "text": text, "reply_to": replyTo}, &out)
	return out.MessageID, err
}

// EditMessage changes the text of one of the bot's own messages.
func EditMessage(channelID, messageID, text string) error {
	return call("edit_message", map[string]string{"channel_id": channelID, "message_id": messageID, "text": text}, nil)
}

// DeleteMessage removes one of the bot's own messages.
func DeleteMessage(channelID, messageID string) error {
	return call("delete_message", map[string]string{"channel_id": channelID, "message_id": messageID}, nil)
}

// React adds the bot's reaction (an emoji) to a message.
func React(channelID, messageID, emoji string) error {
	return call("react", map[string]any{"channel_id": channelID, "message_id": messageID, "emoji": emoji}, nil)
}

// Unreact removes the bot's reaction.
func Unreact(channelID, messageID, emoji string) error {
	return call("react", map[string]any{"channel_id": channelID, "message_id": messageID, "emoji": emoji, "remove": true}, nil)
}

// Pin pins a message; Unpin removes the pin.
func Pin(channelID, messageID string) error {
	return call("pin_message", map[string]any{"channel_id": channelID, "message_id": messageID}, nil)
}

// Unpin removes a pin.
func Unpin(channelID, messageID string) error {
	return call("pin_message", map[string]any{"channel_id": channelID, "message_id": messageID, "unpin": true}, nil)
}

// SubBot is a bot account created by CreateSubBot. Token is shown only here.
type SubBot struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Token    string `json:"token"`
}

// CreateSubBot creates a sub-bot account (needs the create_sub_bots permission and bots.max_sub_bots_per_bot > 0).
func CreateSubBot(username, description string) (*SubBot, error) {
	var sb SubBot
	if err := call("create_sub_bot", map[string]string{"username": username, "description": description}, &sb); err != nil {
		return nil, err
	}
	return &sb, nil
}

// ---- Storage ------------------------------------------------------------------------------------------------------- //

// KVGet returns the value stored under key and whether the key exists.
func KVGet(key string) (string, bool, error) {
	var out struct {
		Found bool   `json:"found"`
		Value string `json:"value"`
	}
	err := call("kv_get", map[string]string{"key": key}, &out)
	return out.Value, out.Found, err
}

// KVSet stores a value (up to 64 KB) under key, within the bot's storage quota.
func KVSet(key, value string) error {
	return call("kv_set", map[string]string{"key": key, "value": value}, nil)
}

// KVDelete removes a key.
func KVDelete(key string) error { return call("kv_delete", map[string]string{"key": key}, nil) }

// KVList lists up to 100 keys that start with prefix, in order.
func KVList(prefix string) ([]string, error) {
	var out struct {
		Keys []string `json:"keys"`
	}
	err := call("kv_list", map[string]any{"prefix": prefix}, &out)
	return out.Keys, err
}

// ---- Network ------------------------------------------------------------------------------------------------------- //

// FetchRequest is a call to a host listed in the manifest's network.allow (https only).
type FetchRequest struct {
	URL       string            `json:"url"`
	Method    string            `json:"method,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Body      string            `json:"body,omitempty"`
	TimeoutMS int               `json:"timeout_ms,omitempty"`
	// MaxBytes caps the answer below the server limit. Use it with a Range header to read a big file in parts.
	MaxBytes int `json:"max_bytes,omitempty"`
}

// FetchResponse is the answer. Body is the text of the response (up to the server limit, 25 MB by default, and what the
// bot's memory can hold); BodyBase64 is set instead when it is not text. Truncated is true when there was more.
type FetchResponse struct {
	Status     int               `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	BodyBase64 string            `json:"body_base64"`
	Truncated  bool              `json:"truncated"`
	URL        string            `json:"url"`
}

// Fetch performs an HTTPS request through the server.
func Fetch(req FetchRequest) (*FetchResponse, error) {
	var out FetchResponse
	if err := call("http_fetch", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ---- Timers, settings, log ----------------------------------------------------------------------------------------- //

// SetTimer schedules a "schedule" event named name after delay (at least one second). With every > 0 it repeats (at
// least every ten seconds). Setting a timer with an existing name replaces it. Needs the schedule event.
func SetTimer(name string, delay, every time.Duration, payload string) error {
	return call("set_timer", map[string]any{"name": name, "delay_ms": delay.Milliseconds(), "every_ms": every.Milliseconds(), "payload": payload}, nil)
}

// CancelTimer removes a timer.
func CancelTimer(name string) error {
	return call("cancel_timer", map[string]string{"name": name}, nil)
}

// Settings returns the values the admin entered at install (secret settings included).
func Settings() (map[string]any, error) {
	out := map[string]any{}
	err := call("get_settings", nil, &out)
	return out, err
}

// Setting returns one setting as text ("" when unset).
func Setting(key string) string {
	s, err := Settings()
	if err != nil {
		return ""
	}
	switch v := s[key].(type) {
	case string:
		return v
	case nil:
		return ""
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

// Log writes a line to the bot's log, which the admin can read. Level is debug, info, warn or error. Lines are rate
// limited and cut at 500 characters.
func Log(level, message string) {
	_ = call("log", map[string]string{"level": level, "message": message}, nil)
}

// Logf is Log with a format.
func Logf(level, format string, args ...any) { Log(level, fmt.Sprintf(format, args...)) }
