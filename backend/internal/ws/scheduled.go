package ws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"cove/backend/internal/apistd"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Scheduled messages. The author's client encrypts the message with the channel key when it schedules it, the server
// keeps the ciphertext (internal/db/scheduled.go) and, at the due time, sends it through the same sendChat path as a
// message typed at that moment: mentions, unread counts, push, bots and link-preview blobs behave as for any message.
// The sending runs as a leader job (one node of a cluster at a time) and is safe even if two nodes ever ran it:
// a message is claimed in one database transaction and its id is fixed at the claim.

// Reasons a scheduled message is dropped instead of sent, sent to the author in `scheduled_update` (action
// "dropped") and in a message from the Cove account.
const (
	ScheduledDropNotMember      = "not_member"
	ScheduledDropChannelDeleted = "channel_deleted"
	ScheduledDropKeyChanged     = "key_changed"
	ScheduledDropFederated      = "federated"
	ScheduledDropNotAllowed     = "not_allowed"
	ScheduledDropFailed         = "failed"
	// ScheduledDropSlowMode: the chat is in slow mode and the author sent a message too recently when it was due.
	ScheduledDropSlowMode = "slow_mode"
)

const (
	// scheduledMaxAttempts is how many times a message that keeps failing to store is tried before it is dropped.
	scheduledMaxAttempts = 5
	// scheduledBatch is how many due messages one pass picks up before looking again.
	scheduledBatch = 50
)

// PublishScheduled tells all the devices of a user that one of their scheduled messages changed, as
// `scheduled_update`. action is created, updated, deleted, sent or dropped; sm is the message as it is now (for
// updated and created the full item, for the others only ids are used); reason says why a message was dropped.
// messageID is the id of the sent message.
func (h *Hub) PublishScheduled(userID, action string, sm *models.ScheduledMessage, reason, messageID string) {
	payload := map[string]any{"action": action, "id": sm.ID, "channel_id": sm.ChannelID}
	if action == "created" || action == "updated" {
		payload["item"] = sm
	}
	if reason != "" {
		payload["reason"] = reason
	}
	if messageID != "" {
		payload["message_id"] = messageID
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	h.SendToUser(userID, &models.WSMessage{Type: "scheduled_update", Payload: raw})
}

// RunScheduledSender sends scheduled messages when they are due until ctx ends. Run it on one node only (the cluster
// leader). A pass at start-up sends what came due while the server was down.
func (h *Hub) RunScheduledSender(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		h.SendDueScheduled(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// SendDueScheduled sends every scheduled message due at now and returns how many it handled (sent or dropped).
func (h *Hub) SendDueScheduled(ctx context.Context, now time.Time) int {
	handled := 0
	for ctx.Err() == nil {
		due, err := h.store.DueScheduled(now, scheduledBatch)
		if err != nil {
			logger.Warnf("scheduled: list due messages: %v", err)
			return handled
		}
		progress := 0
		for _, d := range due {
			if ctx.Err() != nil {
				return handled
			}
			sm, err := h.store.ClaimScheduled(d[0], d[1], now, true)
			if err != nil {
				if !errors.Is(err, db.ErrNotFound) && !errors.Is(err, store.ErrScheduledBusy) {
					logger.Warnf("scheduled: claim %s: %v", d[1], err)
				}
				continue
			}
			if h.fireScheduled(sm, true).done {
				handled++
				progress++
			}
		}
		if len(due) < scheduledBatch || progress == 0 {
			return handled
		}
	}
	return handled
}

// ScheduledOutcome is what happened to a claimed scheduled message.
type ScheduledOutcome struct {
	// Message is the message that was sent; nil when it was dropped or could not be stored yet.
	Message *models.Message
	// Dropped is the reason (ScheduledDrop*) the message was discarded without being sent; empty otherwise.
	Dropped string
	// Err is a failure that left the message pending to be tried again.
	Err  error
	done bool
}

// SendScheduledNow sends one of the user's scheduled messages immediately ("send now"). It returns
// store.ErrScheduledBusy when the sender is already sending it and db.ErrNotFound when there is no such message.
func (h *Hub) SendScheduledNow(userID, id string) (ScheduledOutcome, error) {
	sm, err := h.store.ClaimScheduled(userID, id, time.Now(), false)
	if err != nil {
		return ScheduledOutcome{}, err
	}
	// The author is told by the answer to the request, so no Cove message on a refusal.
	return h.fireScheduled(sm, false), nil
}

// fireScheduled sends a claimed scheduled message, or drops it when it can no longer be sent as it was written.
// notify is whether a drop is also announced in a message from the Cove account (an offline author must learn of it).
func (h *Hub) fireScheduled(sm *models.ScheduledMessage, notify bool) ScheduledOutcome {
	drop := func(reason string) ScheduledOutcome {
		if err := h.store.FinishScheduled(sm.UserID, sm.ID); err != nil {
			return ScheduledOutcome{Err: err}
		}
		logger.Infof("scheduled: dropped %s of %s: %s", sm.ID, sm.UserID, reason)
		h.PublishScheduled(sm.UserID, "dropped", sm, reason, "")
		if notify {
			h.notifyScheduledDropped(sm, reason)
		}
		return ScheduledOutcome{Dropped: reason, done: true}
	}
	if sm.Attempts > scheduledMaxAttempts {
		return drop(ScheduledDropFailed)
	}
	// A crash after the message was stored but before the record was removed: it is already out, just tidy up.
	if m, err := h.store.GetMessage(sm.ChannelID, sm.MessageID); err == nil && m.ChannelID == sm.ChannelID {
		return h.finishScheduled(sm, m)
	}
	// The account was deleted: nothing is sent in its name and nobody is told.
	if u, err := h.store.GetUser(sm.UserID); err != nil || u.Status == "deleted" {
		if err != nil && !errors.Is(err, db.ErrNotFound) {
			return ScheduledOutcome{Err: err}
		}
		_ = h.store.FinishScheduled(sm.UserID, sm.ID)
		return ScheduledOutcome{Dropped: ScheduledDropNotMember, done: true}
	}
	ch, err := h.store.GetChannel(sm.ChannelID)
	if errors.Is(err, db.ErrNotFound) {
		return drop(ScheduledDropChannelDeleted)
	}
	if err != nil {
		return ScheduledOutcome{Err: err}
	}
	if uc, err := h.store.GetUserChannel(sm.UserID, sm.ChannelID); err != nil || uc.Status != models.StatusActive {
		if err != nil && !errors.Is(err, db.ErrNotFound) {
			return ScheduledOutcome{Err: err}
		}
		return drop(ScheduledDropNotMember)
	}
	if ch.IsFederated() {
		return drop(ScheduledDropFederated)
	}
	// The body was encrypted with the key of the time of scheduling; if the channel has another key now, the members
	// could not read it.
	if sm.KeyID != "" {
		if id, err := h.store.ChannelKeyID(ch, h.kek); err != nil || id != sm.KeyID {
			return drop(ScheduledDropKeyChanged)
		}
	}
	body := chatMessageBody{
		ChannelID: sm.ChannelID, Type: sm.Type, Ciphertext: sm.Ciphertext, Nonce: sm.Nonce, Compression: sm.Compression,
		ReplyToID: sm.ReplyToID, Mentions: sm.Mentions, MentionEveryone: sm.MentionEveryone, MentionHere: sm.MentionHere,
		Preview: sm.Preview,
	}
	msg, err := h.sendChat(chatSender{userID: sm.UserID}, body, sm.MessageID)
	var rej *rejectionError
	switch {
	case errors.As(err, &rej):
		if rej.rej.Code == "not_member" {
			return drop(ScheduledDropNotMember)
		}
		if rej.rej.Code == apistd.CodeSlowMode {
			return drop(ScheduledDropSlowMode)
		}
		return drop(ScheduledDropNotAllowed)
	case err != nil:
		logger.Warnf("scheduled: send %s of %s: %v (attempt %d)", sm.ID, sm.UserID, err, sm.Attempts)
		return ScheduledOutcome{Err: err}
	}
	return h.finishScheduled(sm, msg)
}

func (h *Hub) finishScheduled(sm *models.ScheduledMessage, msg *models.Message) ScheduledOutcome {
	if err := h.store.FinishScheduled(sm.UserID, sm.ID); err != nil {
		// The message is out; the claim expires and the next pass finds it already stored and removes the record.
		return ScheduledOutcome{Message: msg, Err: err}
	}
	h.PublishScheduled(sm.UserID, "sent", sm, "", msg.ID)
	return ScheduledOutcome{Message: msg, done: true}
}

// notifyScheduledDropped tells the author, in their chat with the Cove account, that a message they scheduled was not
// sent. The server cannot read the message, so the note says only where and when it was meant to go.
func (h *Hub) notifyScheduledDropped(sm *models.ScheduledMessage, reason string) {
	where := "a chat"
	if ch, err := h.store.GetChannel(sm.ChannelID); err == nil && ch.Name != "" {
		where = "\"" + ch.Name + "\""
	}
	why := "it could not be sent."
	switch reason {
	case ScheduledDropNotMember:
		why = "you are no longer a member of it."
	case ScheduledDropChannelDeleted:
		why = "the chat no longer exists."
	case ScheduledDropKeyChanged:
		why = "the chat's encryption key changed after you scheduled it, so the members could not have read it."
	case ScheduledDropFederated:
		why = "the chat is now shared with another server, which does not support scheduled messages."
	case ScheduledDropNotAllowed:
		why = "you are no longer allowed to write there."
	case ScheduledDropSlowMode:
		why = "the chat is in slow mode and you had sent a message there too recently."
	}
	text := fmt.Sprintf("Your message scheduled for %s in %s was not sent because %s", sm.SendAt.UTC().Format("2006-01-02 15:04 UTC"), where, why)
	msg, ch, created, err := h.store.PostSystemMessage(sm.UserID, text, h.kek)
	if err != nil {
		logger.Warnf("scheduled: notify %s: %v", sm.UserID, err)
		return
	}
	if created {
		h.BroadcastChannelCreated(ch)
	}
	h.BroadcastMessage(msg)
}
