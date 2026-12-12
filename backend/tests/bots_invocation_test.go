package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"cove/backend/internal/bots"
	"cove/backend/internal/models"
)

// A used slash command is stored as a normal message from the person, the bot's answer replies to it, and a value of
// a sensitive option is masked in that message (the bot still gets the real value).
func TestBotInteractions_CommandIsShownInChat(t *testing.T) {
	t.Parallel()
	e := newBotEnv(t)
	hook := newHookServer(t)
	b, ch := e.webhookBot(t, "askbot", hook, models.ScopeMessagesSend)
	hook.next(t, bots.EventBotInstall)
	wantStatus(t, e.asBot(t, "PUT", "/api/bots/me/commands", b.Token, map[string]any{"commands": []map[string]any{
		{"name": "ask", "description": "Ask", "options": []map[string]any{{"name": "args", "description": "q", "type": "string", "required": true}}},
		{"name": "login", "description": "Log in", "options": []map[string]any{
			{"name": "user", "description": "u", "type": "string", "required": true},
			{"name": "key", "description": "k", "type": "string", "required": true, "sensitive": true}}},
	}}), http.StatusOK)

	use := func(body map[string]any) (invocation string) {
		resp := e.do(t, "POST", "/api/channels/"+ch+"/interactions", e.member, body)
		wantStatus(t, resp, http.StatusAccepted)
		ev := hook.next(t, bots.EventInteractionCreate)
		var ie struct {
			ID, Token    string
			InvocationID string `json:"invocation_id"`
			Data         struct{ Options map[string]any }
		}
		if err := json.Unmarshal(ev.Payload, &ie); err != nil {
			t.Fatal(err)
		}
		if ie.InvocationID == "" {
			t.Fatal("the bot must be told which message shows the command")
		}
		m, err := e.store.GetMessage(ch, ie.InvocationID)
		if err != nil || m.SenderID != e.userID(t, "member") || m.Type != models.MessageTypeText {
			t.Fatalf("the command must be a text message from the person: %+v %v", m, err)
		}
		// The answer replies to the command line.
		resp = e.asBot(t, "POST", "/api/interactions/"+ie.ID+"/"+ie.Token+"/callback", b.Token, map[string]any{"type": "message", "text": "ok"})
		wantStatus(t, resp, http.StatusOK)
		var sent struct{ ID string }
		readJSON(t, resp, &sent)
		if a, err := e.store.GetMessage(ch, sent.ID); err != nil || a.ReplyToID != ie.InvocationID {
			t.Fatalf("the answer must reply to the command line: %+v %v", a, err)
		}
		if key, ok := ie.Data.Options["key"]; ok && key != "hunter2" {
			t.Fatalf("the bot must get the real value, got %v", key)
		}
		return ie.InvocationID
	}
	text := func(id string) string {
		m, _ := e.store.GetMessage(ch, id)
		got, _ := bots.Open(e.store, e.handler.KEK, m)
		return got
	}

	if got := text(use(map[string]any{"type": "command", "bot_id": b.ID, "command": "ask", "options": map[string]any{"args": "what is backprop"}})); got != "/ask what is backprop" {
		t.Fatalf("command line = %q", got)
	}
	got := text(use(map[string]any{"type": "command", "bot_id": b.ID, "command": "login", "options": map[string]any{"user": "ada lovelace", "key": "hunter2"}}))
	if got != `/login user:"ada lovelace" key:•••` {
		t.Fatalf("a sensitive value must be masked, command line = %q", got)
	}
	// A refused command stores nothing.
	before, _ := e.store.ListMessages(ch, "", 100)
	wantStatus(t, e.do(t, "POST", "/api/channels/"+ch+"/interactions", e.member, map[string]any{"type": "command", "bot_id": b.ID, "command": "ask"}), http.StatusBadRequest)
	after, _ := e.store.ListMessages(ch, "", 100)
	if len(after) != len(before) {
		t.Fatalf("an invalid command must not leave a message (%d -> %d)", len(before), len(after))
	}
}
