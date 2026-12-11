package ws

import (
	"encoding/json"
	"errors"
	"fmt"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Reaction refusal codes sent in a `reaction_error` event.
const (
	reactionErrInvalid       = "invalid_emoji"
	reactionErrNotFound      = "not_found"
	reactionErrForbidden     = "forbidden"
	reactionErrLimit         = "reaction_limit"
	reactionErrUnsupportedFD = "reaction_unsupported"
)

// handleReaction applies a `reaction_add` / `reaction_remove` event. Reactions are metadata kept next to the
// message, not message content, so nothing here touches the ciphertext. The change is announced to every member of
// the channel (the sender included, whose own chip only changes when the announcement arrives) as `reaction_update`,
// and only when something actually changed. A refusal goes to the sender alone as `reaction_error`.
func (c *Client) handleReaction(raw *models.WSMessage, add bool) error {
	var body struct {
		ChannelID string `json:"channel_id"`
		MessageID string `json:"message_id"`
		Emoji     string `json:"emoji"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid %s payload: %w", raw.Type, err)
	}
	if body.ChannelID == "" || body.MessageID == "" {
		return fmt.Errorf("missing channel_id or message_id")
	}
	// Members only; a user who was kicked, banned or left must not keep reacting.
	if !c.isActiveMember(body.ChannelID) {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}
	refuse := func(code string) error {
		c.sendReactionError(body.ChannelID, body.MessageID, body.Emoji, code)
		return fmt.Errorf("reaction refused (%s) for %s in %s", code, c.UserID, body.ChannelID)
	}
	if !store.ValidReactionEmoji(body.Emoji) {
		return refuse(reactionErrInvalid)
	}

	ch, err := c.hub.store.GetChannel(body.ChannelID)
	if err != nil {
		return refuse(reactionErrNotFound)
	}
	// A shared channel's reactions are not relayed to the other server yet (docs/api-standard.md), so reacting there
	// would make the two servers disagree about the conversation.
	if ch.IsFederated() {
		return refuse(reactionErrUnsupportedFD)
	}
	// Where the user may not write (a direct chat with the system account, or with someone who blocked them) they may
	// not react either.
	if members, merr := c.hub.store.GetChannelMembers(body.ChannelID); merr == nil && ch.IsDM(len(members)) {
		for _, m := range members {
			if m.UserID == c.UserID {
				continue
			}
			if ok, _ := c.hub.store.CanSendDM(c.UserID, m.UserID); !ok {
				return refuse(reactionErrForbidden)
			}
		}
	}
	if name, custom := store.CustomReactionName(body.Emoji); custom && add && !c.hub.store.CustomEmojiExists(name) {
		return refuse(reactionErrInvalid)
	}

	msg, err := c.hub.store.GetMessage(body.ChannelID, body.MessageID)
	if err != nil || msg.ChannelID != body.ChannelID {
		return refuse(reactionErrNotFound)
	}

	res, err := c.hub.store.SetReaction(body.ChannelID, body.MessageID, c.UserID, body.Emoji, add)
	switch {
	case errors.Is(err, db.ErrNotFound):
		return refuse(reactionErrNotFound)
	case errors.Is(err, store.ErrReactionLimit):
		return refuse(reactionErrLimit)
	case err != nil:
		return fmt.Errorf("set reaction: %w", err)
	}
	if !res.Changed {
		return nil
	}
	// Through the broadcast queue like every channel event: delivered in order after the message it is about, and
	// relayed to the other nodes of a cluster by the dispatcher. A user has one reaction per message, so an add that
	// replaced another is announced as the removal of the old one followed by the addition of the new one: the same
	// two events an old client already understands, in an order that never shows the user with both.
	for _, old := range res.Replaced {
		c.hub.PublishChannelEvent(body.ChannelID, "reaction_update", map[string]any{
			"channel_id": body.ChannelID,
			"message_id": body.MessageID,
			"emoji":      old.Emoji,
			"user_id":    c.UserID,
			"added":      false,
			"count":      old.Count,
		})
	}
	c.hub.PublishChannelEvent(body.ChannelID, "reaction_update", map[string]any{
		"channel_id": body.ChannelID,
		"message_id": body.MessageID,
		"emoji":      body.Emoji,
		"user_id":    c.UserID,
		"added":      add,
		"count":      res.Count,
	})
	if c.hub.bots != nil {
		c.hub.bots.EmitReaction(body.ChannelID, body.MessageID, c.UserID, body.Emoji, add)
	}
	return nil
}

// sendReactionError tells this user (on every connection of theirs on this node) why a reaction was refused.
func (c *Client) sendReactionError(channelID, messageID, emoji, code string) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"message_id": messageID,
		"emoji":      emoji,
		"code":       code,
	})
	c.hub.deliverUsers([]string{c.UserID}, &envelope{msg: &models.WSMessage{Type: "reaction_error", Payload: payload}})
}
