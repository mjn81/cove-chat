package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/bots"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// maskedOption is what a sensitive option's value shows as in the chat.
const maskedOption = "•••"

// invocationText is the chat line for a used slash command: `/ask what is backprop`. A command with one option shows
// just its value; with several, each as `name:value` (quoted when it has spaces), in definition order. A value of an
// option marked sensitive is replaced by "•••", and a `user` option shows @username. The bot still receives the real
// value in the interaction.
func (h *Handler) invocationText(cmd *models.BotCommand, opts map[string]any) string {
	parts := []string{"/" + cmd.Name}
	single := len(cmd.Options) == 1
	for _, o := range cmd.Options {
		v, ok := opts[o.Name]
		if !ok {
			continue
		}
		val := fmt.Sprint(v)
		switch {
		case o.Sensitive:
			val = maskedOption
		case o.Type == models.OptionUser:
			if u, err := h.Store.GetUser(val); err == nil {
				val = "@" + u.Username
			}
		}
		if strings.ContainsAny(val, " \t\r\n") && !single {
			val = `"` + strings.ReplaceAll(val, `"`, `'`) + `"`
		}
		if single {
			parts = append(parts, val)
		} else {
			parts = append(parts, o.Name+":"+val)
		}
	}
	return strings.Join(parts, " ")
}

// postInvocation stores the person's use of a slash command as an ordinary text message from them and shows it to the
// channel, so everyone sees what was asked above the bot's answer (the interaction itself is not a message). Bots are
// not told about this message: they get the interaction, and a second event would run the command twice. It follows
// slow mode like a typed message: when the member has to wait, wait is that long and nothing is stored. An empty id
// without a wait means the line could not be stored; the command still runs.
func (h *Handler) postInvocation(ch *models.Channel, userID string, cmd *models.BotCommand, opts map[string]any) (id string, wait time.Duration) {
	if ch.IsFederated() {
		return "", 0
	}
	uc, err := h.Store.GetUserChannel(userID, ch.ID)
	if err != nil {
		return "", 0
	}
	now := time.Now().UTC()
	slot, wait, err := h.Store.TakeSlowModeSlot(ch, uc, now)
	if err != nil {
		logger.Warnf("api: slow mode check for a command line in %s: %v", ch.ID, err)
		return "", 0
	}
	if wait > 0 {
		return "", wait
	}
	nonce, ct, err := bots.Seal(h.Store, h.KEK, ch.ID, []byte(h.invocationText(cmd, opts)))
	if err != nil {
		h.Store.ReleaseSlowModeSlot(slot)
		logger.Warnf("api: seal command line in %s: %v", ch.ID, err)
		return "", 0
	}
	msg := &models.Message{
		ID: store.NewMessageID(), ChannelID: ch.ID, SenderID: userID, Type: models.MessageTypeText,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: now,
	}
	if err := h.Store.SaveMessage(msg); err != nil {
		h.Store.ReleaseSlowModeSlot(slot)
		logger.Warnf("api: save command line in %s: %v", ch.ID, err)
		return "", 0
	}
	if h.Hub != nil {
		h.Hub.PublishMessage("message", msg)
	}
	return msg.ID, 0
}

// writeSlowMode answers a command refused because the chat is in slow mode and the member has to wait.
func writeSlowMode(w http.ResponseWriter, wait time.Duration) {
	apistd.WriteError(w, http.StatusTooManyRequests, apistd.CodeSlowMode, "apiErrors.slow_mode",
		map[string]string{"retry_after_ms": strconv.FormatInt(max(wait.Milliseconds(), 1), 10)})
}
