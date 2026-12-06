package ws

import (
	"encoding/json"
	"errors"
	"fmt"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Poll refusal codes sent in a `poll_error` event (and, for creating a poll, in a `message_error`).
const (
	pollErrInvalid       = "poll_invalid"
	pollErrNotFound      = "not_found"
	pollErrForbidden     = "forbidden"
	pollErrClosed        = "poll_closed"
	pollErrUnsupportedFD = "poll_unsupported"
)

// handlePollVote applies a `poll_vote` event: the sender's whole selection on the poll (`option_indexes`, empty to
// retract). The votes are metadata kept next to the message; the question and options stay ciphertext the server
// never reads. The result is announced to every member of the channel as `poll_update` (counts only, plus who voted
// for what in a non-anonymous poll) and to the voter's own connections as `poll_me` (their selection). An anonymous
// poll never announces who voted. A refusal goes to the sender alone as `poll_error`.
func (c *Client) handlePollVote(raw *models.WSMessage) error {
	var body struct {
		ChannelID     string `json:"channel_id"`
		MessageID     string `json:"message_id"`
		OptionIndexes []int  `json:"option_indexes"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid poll_vote payload: %w", err)
	}
	if body.ChannelID == "" || body.MessageID == "" {
		return fmt.Errorf("missing channel_id or message_id")
	}
	if !c.isActiveMember(body.ChannelID) {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}
	refuse := func(code string) error {
		c.sendPollError(body.ChannelID, body.MessageID, code)
		return fmt.Errorf("poll vote refused (%s) for %s in %s", code, c.UserID, body.ChannelID)
	}
	if !c.mayUsePolls(body.ChannelID, refuse) {
		return fmt.Errorf("poll refused for %s in %s", c.UserID, body.ChannelID)
	}
	msg, err := c.hub.store.GetMessage(body.ChannelID, body.MessageID)
	if err != nil || msg.ChannelID != body.ChannelID || msg.Type != models.MessageTypePoll {
		return refuse(pollErrNotFound)
	}

	res, err := c.hub.store.SetPollVote(body.ChannelID, body.MessageID, c.UserID, body.OptionIndexes)
	switch {
	case errors.Is(err, db.ErrNotFound), errors.Is(err, store.ErrNotPoll):
		return refuse(pollErrNotFound)
	case errors.Is(err, store.ErrPollClosed):
		return refuse(pollErrClosed)
	case errors.Is(err, store.ErrPollOption):
		return refuse(pollErrInvalid)
	case err != nil:
		return fmt.Errorf("set poll vote: %w", err)
	}
	// The voter's own devices learn their selection (also when nothing changed, so a client that guessed wrong
	// corrects itself); on every node of a cluster.
	mine, _ := json.Marshal(map[string]any{
		"channel_id": body.ChannelID,
		"message_id": body.MessageID,
		"my_votes":   res.MyVotes,
	})
	c.hub.sendUsers([]string{c.UserID}, &models.WSMessage{Type: "poll_me", Payload: mine})
	if !res.Changed {
		return nil
	}
	update := pollUpdatePayload(body.ChannelID, body.MessageID, &res.State)
	if !res.Settings.Anonymous {
		update["voter_id"] = c.UserID
		update["voter_options"] = res.MyVotes
	}
	// Through the broadcast queue like every channel event: delivered in order after the message it is about, and
	// relayed to the other nodes of a cluster.
	c.hub.PublishChannelEvent(body.ChannelID, "poll_update", update)
	return nil
}

// handlePollClose applies a `poll_close` event: the poll's creator or a channel admin closes it early.
func (c *Client) handlePollClose(raw *models.WSMessage) error {
	var body struct {
		ChannelID string `json:"channel_id"`
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid poll_close payload: %w", err)
	}
	if body.ChannelID == "" || body.MessageID == "" {
		return fmt.Errorf("missing channel_id or message_id")
	}
	uc, err := c.hub.store.GetUserChannel(c.UserID, body.ChannelID)
	if err != nil || uc.Status != models.StatusActive {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}
	refuse := func(code string) error {
		c.sendPollError(body.ChannelID, body.MessageID, code)
		return fmt.Errorf("poll close refused (%s) for %s in %s", code, c.UserID, body.ChannelID)
	}
	if !c.mayUsePolls(body.ChannelID, refuse) {
		return fmt.Errorf("poll refused for %s in %s", c.UserID, body.ChannelID)
	}
	msg, err := c.hub.store.GetMessage(body.ChannelID, body.MessageID)
	if err != nil || msg.ChannelID != body.ChannelID || msg.Type != models.MessageTypePoll {
		return refuse(pollErrNotFound)
	}
	res, err := c.hub.store.ClosePoll(body.ChannelID, body.MessageID, c.UserID, uc.Role >= models.RoleAdmin)
	switch {
	case errors.Is(err, db.ErrNotFound), errors.Is(err, store.ErrNotPoll):
		return refuse(pollErrNotFound)
	case errors.Is(err, store.ErrPollForbidden):
		return refuse(pollErrForbidden)
	case err != nil:
		return fmt.Errorf("close poll: %w", err)
	}
	if !res.Changed {
		return nil
	}
	c.hub.PublishChannelEvent(body.ChannelID, "poll_update", pollUpdatePayload(body.ChannelID, body.MessageID, &res.State))
	return nil
}

// mayUsePolls applies the rules shared by voting and closing: shared (federated) channels are refused with
// poll_unsupported, and where the user may not write (a direct chat with the system account or with someone who
// blocked them) they may not vote either. It calls refuse and returns false when refusing.
func (c *Client) mayUsePolls(channelID string, refuse func(string) error) bool {
	ch, err := c.hub.store.GetChannel(channelID)
	if err != nil {
		_ = refuse(pollErrNotFound)
		return false
	}
	if ch.IsFederated() {
		_ = refuse(pollErrUnsupportedFD)
		return false
	}
	if members, merr := c.hub.store.GetChannelMembers(channelID); merr == nil && ch.IsDM(len(members)) {
		for _, m := range members {
			if m.UserID == c.UserID {
				continue
			}
			if ok, _ := c.hub.store.CanSendDM(c.UserID, m.UserID); !ok {
				_ = refuse(pollErrForbidden)
				return false
			}
		}
	}
	return true
}

// pollUpdatePayload is the part of a `poll_update` every member gets: the tally, never a viewer's own votes.
func pollUpdatePayload(channelID, messageID string, st *models.PollState) map[string]any {
	return map[string]any{
		"channel_id":   channelID,
		"message_id":   messageID,
		"counts":       st.Counts,
		"total_voters": st.TotalVoters,
		"closed":       st.Closed,
	}
}

// sendPollError tells this user (on every connection of theirs on this node) why a poll action was refused.
func (c *Client) sendPollError(channelID, messageID, code string) {
	payload, _ := json.Marshal(map[string]any{
		"channel_id": channelID,
		"message_id": messageID,
		"code":       code,
	})
	c.hub.deliverUsers([]string{c.UserID}, &envelope{msg: &models.WSMessage{Type: "poll_error", Payload: payload}})
}
