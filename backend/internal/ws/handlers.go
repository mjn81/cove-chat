package ws

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/klauspost/compress/zstd"

	"cove/backend/internal/apistd"
	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Size caps for one chat event. The socket itself allows 20 MB frames (encrypted voice and whisper payloads), so
// without these a member could store 20 MB per message at the per-connection event rate.
const (
	maxMessageCiphertextBytes = 1 << 20
	maxMessageNonceBytes      = 64
	// A decompressed file body is metadata (name, size, mime type, file id), never the file itself.
	maxFileBodyPlainBytes = 1 << 20
)

// zstdMagic starts every zstd frame. File metadata is JSON, so it can never begin with these bytes.
var zstdMagic = []byte{0x28, 0xB5, 0x2F, 0xFD}

// fileBodyZstd decompresses client file bodies. DecodeAll is safe for concurrent use; the memory limit bounds how
// much one body may expand to (checked again after decoding).
var fileBodyZstd = func() *zstd.Decoder {
	d, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(maxFileBodyPlainBytes))
	if err != nil {
		panic(fmt.Sprintf("ws: zstd decoder: %v", err))
	}
	return d
}()

// chatMessageBody is the payload of a `message` event from a client. Mentions, MentionEveryone and MentionHere are
// plaintext metadata derived from the composer; the server validates them (store.SanitizeMentions).
type chatMessageBody struct {
	ChannelID       string             `json:"channel_id"`
	Type            models.MessageType `json:"type"`
	Ciphertext      []byte             `json:"ciphertext"`
	Nonce           []byte             `json:"nonce"`
	Compression     string             `json:"compression"`
	ReplyToID       string             `json:"reply_to_id"`
	Mentions        []string           `json:"mentions"`
	MentionEveryone bool               `json:"mention_everyone"`
	MentionHere     bool               `json:"mention_here"`
	// Preview is the encrypted link preview (models.Message.Preview); accepted on text messages only.
	Preview []byte `json:"preview"`
	// Poll carries the settings of a `poll` message (plaintext; question and options are in the ciphertext).
	Poll *models.PollSettings `json:"poll"`
}

// mentionsAllowed reports whether a message of this type may carry mentions: text and the caption of a file.
func mentionsAllowed(t models.MessageType) bool {
	return t == models.MessageTypeText || t == models.MessageTypeFile
}

// handleChatMessage persists and broadcasts an incoming encrypted chat message.
func (c *Client) handleChatMessage(raw *models.WSMessage) error {
	var body chatMessageBody
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid message payload: %w", err)
	}
	_, err := c.hub.sendChat(chatSender{userID: c.UserID, client: c}, body, "")
	return err
}

// chatSender is who a chat message is sent as. client is the connection it came in on, nil when the server sends it
// itself (a scheduled message): refusals then come back as a *rejectionError instead of a message_error event.
type chatSender struct {
	userID string
	client *Client
}

// rejectionError is a refusal of a message sent without a connection to tell.
type rejectionError struct{ rej messageRejection }

func (e *rejectionError) Error() string {
	return fmt.Sprintf("message rejected (%s): %s", e.rej.Code, e.rej.Err)
}

// refuse is a refusal that has no message_error event of its own: a connection gets the plain error it always did,
// the server's own sender a typed one it can tell apart from a failure worth retrying.
func (s chatSender) refuse(code, text string) error {
	if s.client != nil {
		return errors.New(text)
	}
	return &rejectionError{rej: messageRejection{Code: code, Err: text}}
}

func (s chatSender) reject(channelID string, r *messageRejection) error {
	if s.client != nil {
		return s.client.rejectMessage(channelID, r)
	}
	return &rejectionError{rej: *r}
}

// sendChat checks, stores and fans out one chat message from sender s: the path of every message, whether typed
// just now or scheduled earlier. presetID, when not empty, is the id the message gets (a scheduled message fixes it
// when claimed, so sending it again after a crash cannot make a second message).
func (h *Hub) sendChat(s chatSender, body chatMessageBody, presetID string) (*models.Message, error) {
	if body.ChannelID == "" || body.Ciphertext == nil {
		return nil, fmt.Errorf("missing channel_id or ciphertext")
	}
	if len(body.Ciphertext) > maxMessageCiphertextBytes || len(body.Nonce) > maxMessageNonceBytes {
		return nil, fmt.Errorf("message too large")
	}
	if body.Type == "" {
		body.Type = models.MessageTypeText
	}
	if !body.Type.Valid() {
		return nil, fmt.Errorf("unknown message type: %q", body.Type)
	}
	if len(body.Preview) > models.MaxPreviewBytes {
		return nil, fmt.Errorf("message preview too large")
	}
	if body.Compression == "" {
		body.Compression = "none"
	}

	// Membership check
	uc, err := h.store.GetUserChannel(s.userID, body.ChannelID)
	if err != nil || uc.Status != models.StatusActive {
		return nil, s.refuse("not_member", "not an active member of channel: "+body.ChannelID)
	}

	ch, chErr := h.store.GetChannel(body.ChannelID)
	federated := chErr == nil && ch.IsFederated()
	var pollSettings *models.PollSettings
	if body.Type == models.MessageTypePoll {
		// Votes are not relayed to the other server, so a poll there would show different results on each side.
		if federated {
			return nil, s.reject(body.ChannelID, &messageRejection{Code: pollErrUnsupportedFD, Err: "polls are not available in shared channels"})
		}
		var perr error
		if pollSettings, perr = store.ValidatePollSettings(body.Poll, time.Now().UTC()); perr != nil {
			return nil, s.reject(body.ChannelID, &messageRejection{Code: pollErrInvalid, Err: "poll needs 2 to 10 options and a close time in the future"})
		}
	}
	if federated {
		if rej := h.checkFederatedSend(ch, body.Type); rej != nil {
			return nil, s.reject(body.ChannelID, rej)
		}
	}

	if body.Type == models.MessageTypeInvite && s.client != nil {
		if rej := s.client.validateInviteMessage(body.ChannelID, body.Compression, body.Nonce, body.Ciphertext); rej != nil {
			return nil, s.reject(body.ChannelID, rej)
		}
	}

	if body.Type == models.MessageTypeSticker && s.client != nil {
		if rej := s.client.validateStickerMessage(body.ChannelID, body.Compression, body.Nonce, body.Ciphertext); rej != nil {
			return nil, s.reject(body.ChannelID, rej)
		}
	}

	// For DMs, check blocking and DM privacy permission
	if chErr == nil {
		members, merr := h.store.GetChannelMembers(body.ChannelID)
		if merr == nil && ch.IsDM(len(members)) {
			var otherUserID string
			for _, m := range members {
				if m.UserID != s.userID {
					otherUserID = m.UserID
					break
				}
			}
			if otherUserID != "" {
				canSend, reason := h.store.CanSendDM(s.userID, otherUserID)
				if !canSend {
					return nil, s.refuse("dm_not_allowed", "cannot send direct message: "+reason)
				}
			}
		}
	}

	now := time.Now().UTC()
	// The server reads file bodies itself (file-message links, retention, federation: another server rewrites the
	// file id inside the body), so a file, voice or video message is stored as plain "none" whatever the client
	// sent. Text bodies are never read by the server and keep the client's label.
	if store.IsFileMessage(body.Type) && body.Compression == "zstd" && chErr == nil {
		if err := h.normalizeFileBody(ch, &body); err != nil {
			return nil, fmt.Errorf("file body: %w", err)
		}
	}
	msgID := presetID
	if msgID == "" {
		msgID = store.NewMessageID()
	}
	msg := &models.Message{
		ID:          msgID,
		ChannelID:   body.ChannelID,
		SenderID:    s.userID,
		Type:        body.Type,
		Ciphertext:  body.Ciphertext,
		Nonce:       body.Nonce,
		Compression: body.Compression,
		ReplyToID:   body.ReplyToID,
		SentAt:      now,
		Poll:        pollSettings,
	}
	// The preview rides along untouched (and unread) on a text message. It is not forwarded to other servers.
	if body.Type == models.MessageTypeText && !federated {
		msg.Preview = body.Preview
	}
	if mentionsAllowed(body.Type) {
		meta := h.store.SanitizeMessageMentions(body.ChannelID, s.userID, body.Mentions, body.MentionEveryone, body.MentionHere)
		msg.Mentions, msg.MentionEveryone, msg.MentionHere = meta.Mentions, meta.Everyone, meta.Here
	}
	if federated {
		msg.Delivery = models.DeliveryPending
	}
	// Slow mode: a plain member of a group channel in slow mode may send once per interval. The turn is taken in the
	// database (one transaction), so it holds across the servers of a cluster. It is taken only now, after every
	// other check, so a message refused for another reason does not use it up, and given back if the store fails.
	slot, wait, serr := h.store.TakeSlowModeSlot(ch, uc, now)
	if serr != nil {
		return nil, fmt.Errorf("slow mode: %w", serr)
	}
	if wait > 0 {
		return nil, s.reject(body.ChannelID, &messageRejection{
			Code: apistd.CodeSlowMode, Err: "slow mode is on: wait " + wait.Round(time.Second).String() + " before sending again",
			RetryAfterMS: max(wait.Milliseconds(), 1),
		})
	}
	if err := h.store.SaveMessage(msg); err != nil {
		h.store.ReleaseSlowModeSlot(slot)
		return nil, fmt.Errorf("persist message: %w", err)
	}
	if s.client != nil {
		h.clearDraftOnSend(s.userID, body.ChannelID)
	}
	// A file, voice or video message tells its file which message carries it (the Files tab and retention use this).
	if store.IsFileMessage(msg.Type) && chErr == nil {
		if key, kerr := h.store.DecryptChannelKey(ch, h.kek); kerr == nil {
			h.store.LinkMessageFile(key, msg)
		}
	}

	outPayload, _ := json.Marshal(msg)
	outMsg := &models.WSMessage{Type: "message", Payload: outPayload}

	// Enqueued synchronously (not backgrounded) so messages from this client
	// enter the broadcast channel in the order they were sent — a goroutine
	// per send would let scheduling reorder them ahead of an edit/delete
	// for the same channel.
	h.enqueue(&envelope{
		channelID: body.ChannelID,
		senderID:  s.userID,
		msg:       outMsg,
	})
	// Count the mention for each mentioned member (@here: those online now) and sync their devices, after the
	// message is queued, but the two travel on different paths (the broadcast loop and a mention worker), so a client can
	// see the new count before the message it is about and must not rely on the order. Federated messages do
	// not carry mentions to the other servers (see docs/api.md), but local members still get them.
	h.store.RecordMentions(msg, h.IsUserOnline)
	h.notifyPush(msg)
	// After the broadcast, so a delivery update never arrives before the message it is about. Queueing only writes to
	// the database: another server being down never holds up sending.
	if federated {
		h.federation.Queue(store.FedMessageCreate, ch, msg)
	}
	if h.bots != nil {
		h.bots.EmitMessage("message_create", msg)
	}
	return msg, nil
}

// normalizeFileBody makes a file, voice or video body labelled "zstd" readable. The web and Android clients put that
// label on bodies they never compress, so those are only relabelled. A body that really is compressed is
// decompressed and re-encrypted with a fresh nonce; it is file metadata (name, size, mime type, file id), so the
// decompressed size is bounded tightly. A body the channel key does not open is left as sent.
func (h *Hub) normalizeFileBody(ch *models.Channel, body *chatMessageBody) error {
	key, err := h.store.DecryptChannelKey(ch, h.kek)
	if err != nil {
		return err
	}
	plain, err := crypto.OpenGCM(key, body.Nonce, body.Ciphertext)
	if err != nil {
		return nil
	}
	if !bytes.HasPrefix(plain, zstdMagic) {
		body.Compression = "none"
		return nil
	}
	dec, err := fileBodyZstd.DecodeAll(plain, nil)
	if err != nil {
		return err
	}
	if len(dec) == 0 || len(dec) > maxFileBodyPlainBytes {
		return fmt.Errorf("decompressed file body of %d bytes out of range", len(dec))
	}
	nonce, ciphertext, err := crypto.SealGCM(key, dec)
	if err != nil {
		return err
	}
	body.Nonce, body.Ciphertext, body.Compression = nonce, ciphertext, "none"
	return nil
}

// isActiveMember reports whether this connection's user is an active member of the channel. WebSocket events apply
// the same membership rule as their REST equivalents.
func (c *Client) isActiveMember(channelID string) bool {
	uc, err := c.hub.store.GetUserChannel(c.UserID, channelID)
	return err == nil && uc.Status == models.StatusActive
}

// handleEditMessage updates an existing message's ciphertext.
func (c *Client) handleEditMessage(raw *models.WSMessage) error {
	var body struct {
		ChannelID  string `json:"channel_id"`
		MessageID  string `json:"message_id"`
		Ciphertext []byte `json:"ciphertext"`
		Nonce      []byte `json:"nonce"`
		// Mentions replace the message's mention metadata. An edit that adds a mention does not notify again.
		Mentions        []string `json:"mentions"`
		MentionEveryone bool     `json:"mention_everyone"`
		MentionHere     bool     `json:"mention_here"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid message_edit payload: %w", err)
	}

	if body.ChannelID == "" || body.MessageID == "" {
		return fmt.Errorf("missing channel_id or message_id")
	}
	if len(body.Ciphertext) > maxMessageCiphertextBytes || len(body.Nonce) > maxMessageNonceBytes {
		return fmt.Errorf("message too large")
	}
	// A sender who was kicked, banned or left must not keep editing (and broadcasting into) the channel.
	if !c.isActiveMember(body.ChannelID) {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}

	msg, err := c.hub.store.GetMessage(body.ChannelID, body.MessageID)
	if err != nil || msg.ChannelID != body.ChannelID {
		return fmt.Errorf("message not found")
	}

	if msg.SenderID != c.UserID {
		return fmt.Errorf("permission denied: cannot edit someone else's message")
	}
	if msg.Type == models.MessageTypeInvite {
		return fmt.Errorf("invite messages cannot be edited")
	}
	if msg.Type == models.MessageTypeSticker {
		return fmt.Errorf("sticker messages cannot be edited")
	}
	if msg.Type == models.MessageTypePoll {
		return fmt.Errorf("poll messages cannot be edited")
	}

	ch, err := c.hub.store.GetChannel(body.ChannelID)
	if err != nil {
		return fmt.Errorf("channel not found")
	}
	if ch.IsFederated() {
		if rej := c.hub.checkFederatedSend(ch, msg.Type); rej != nil {
			return c.rejectMessage(body.ChannelID, rej)
		}
		msg.Delivery, msg.DeliveryError = models.DeliveryPending, ""
	}

	now := time.Now().UTC()
	msg.Ciphertext = body.Ciphertext
	msg.Nonce = body.Nonce
	msg.EditedAt = &now
	if mentionsAllowed(msg.Type) {
		meta := c.hub.store.SanitizeMessageMentions(body.ChannelID, c.UserID, body.Mentions, body.MentionEveryone, body.MentionHere)
		msg.Mentions, msg.MentionEveryone, msg.MentionHere = meta.Mentions, meta.Everyone, meta.Here
	}

	if err := c.hub.store.UpdateMessage(msg); err != nil {
		return fmt.Errorf("update message: %w", err)
	}

	outPayload, _ := json.Marshal(msg)
	outMsg := &models.WSMessage{Type: "message_update", Payload: outPayload}

	c.hub.enqueue(&envelope{
		channelID: body.ChannelID,
		senderID:  c.UserID,
		msg:       outMsg,
	})
	if ch.IsFederated() {
		c.hub.federation.Queue(store.FedMessageEdit, ch, msg)
	}
	if c.hub.bots != nil {
		c.hub.bots.EmitMessage("message_update", msg)
	}
	return nil
}

// handleDeleteMessage removes a message from the DB and notifies clients.
func (c *Client) handleDeleteMessage(raw *models.WSMessage) error {
	var body struct {
		ChannelID string `json:"channel_id"`
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid message_delete payload: %w", err)
	}

	if body.ChannelID == "" || body.MessageID == "" {
		return fmt.Errorf("missing channel_id or message_id")
	}
	if !c.isActiveMember(body.ChannelID) {
		return fmt.Errorf("not an active member of channel: %s", body.ChannelID)
	}

	msg, err := c.hub.store.GetMessage(body.ChannelID, body.MessageID)
	if err != nil || msg.ChannelID != body.ChannelID {
		return fmt.Errorf("message not found")
	}

	if msg.SenderID != c.UserID {
		return fmt.Errorf("permission denied: cannot delete someone else's message")
	}

	if err := c.hub.store.DeleteMessage(body.ChannelID, body.MessageID); err != nil {
		return fmt.Errorf("delete message: %w", err)
	}

	outPayload, _ := json.Marshal(map[string]any{
		"channel_id": body.ChannelID,
		"message_id": body.MessageID,
	})
	outMsg := &models.WSMessage{Type: "message_delete", Payload: outPayload}

	c.hub.enqueue(&envelope{
		channelID: body.ChannelID,
		senderID:  c.UserID,
		msg:       outMsg,
	})
	if c.hub.federation != nil {
		if ch, err := c.hub.store.GetChannel(body.ChannelID); err == nil && ch.IsFederated() {
			c.hub.federation.Queue(store.FedMessageDelete, ch, msg)
		}
	}
	if c.hub.bots != nil {
		c.hub.bots.EmitMessageDelete(body.ChannelID, body.MessageID, c.UserID)
	}
	return nil
}

// handleReadReceipt updates the last read timestamp for the channel.
func (c *Client) handleReadReceipt(raw *models.WSMessage) error {
	var body struct {
		ChannelID string `json:"channel_id"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid read_receipt payload: %w", err)
	}
	if body.ChannelID == "" {
		return fmt.Errorf("missing channel_id")
	}
	// Requires an existing active membership; the read path must never create one.
	at, err := c.hub.store.MarkChannelRead(c.UserID, body.ChannelID)
	if err != nil {
		return err
	}
	// Tell the other members of a direct message or small group (coalesced, privacy rules applied there).
	c.hub.shareRead(c.UserID, body.ChannelID, at)
	return nil
}

// ---- Whisper (Zero-Persistence E2EE Relay) -------------------------------- //

// sendWhisperError sends a whisper_error event back to this client.
func (c *Client) sendWhisperError(sessionID, errMsg string) {
	payload, _ := json.Marshal(map[string]any{
		"session_id": sessionID,
		"error":      errMsg,
	})
	msg := &models.WSMessage{Type: "whisper_error", Payload: payload}
	select {
	case c.send <- &envelope{msg: msg}:
	default:
	}
}

// WhisperDisabledMessage is the error text clients get for a whisper request while the admin has Whisper switched off.
const WhisperDisabledMessage = "whisper disabled on this server"

// sendWhisperDisabled answers a whisper request with a whisper_error carrying code "whisper_disabled" (the WebSocket
// counterpart of an HTTP 403: the event has no status line, so the code is the machine-readable part).
func (c *Client) sendWhisperDisabled(sessionID string) {
	payload, _ := json.Marshal(map[string]any{
		"session_id": sessionID,
		"error":      WhisperDisabledMessage,
		"code":       "whisper_disabled",
		"status":     403,
	})
	select {
	case c.send <- &envelope{msg: &models.WSMessage{Type: "whisper_error", Payload: payload}}:
	default:
	}
}

// handleWhisperInit handles an initiation request for an E2EE session.
// Validates friendship, checks that the target user is online,
// registers the session in Hub RAM, and blindly relays the public key.
func (c *Client) handleWhisperInit(raw *models.WSMessage) error {
	var body struct {
		SessionID    string `json:"session_id"`
		TargetUserID string `json:"target_user_id"`
		PubKey       string `json:"pub_key"`     // base64 encoded ephemeral public key
		ExpiryMode   string `json:"expiry_mode"` // "persistent", "5m", "1h", "24h", "session_only"
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid whisper_init payload: %w", err)
	}
	if body.SessionID == "" || body.TargetUserID == "" || body.PubKey == "" {
		c.sendWhisperError(body.SessionID, "Missing required fields in whisper_init")
		return nil
	}
	if body.TargetUserID == c.UserID {
		c.sendWhisperError(body.SessionID, "Cannot start a Whisper session with yourself")
		return nil
	}
	if body.ExpiryMode == "" {
		body.ExpiryMode = "persistent"
	}

	// 1. Enforce friends-only requirement
	if !c.hub.store.AreFriends(c.UserID, body.TargetUserID) {
		c.sendWhisperError(body.SessionID, "Whisper sessions can only be initiated with friends")
		return nil
	}

	// 2. Register session in Hub (pure RAM, zero DB) as pending
	sess := &WhisperSession{
		ID:                body.SessionID,
		InitiatorID:       c.UserID,
		InitiatorUsername: c.Username,
		TargetID:          body.TargetUserID,
		PubKey:            body.PubKey,
		ExpiryMode:        body.ExpiryMode,
		CreatedAt:         time.Now().UTC(),
		Pending:           true,
	}
	if err := c.hub.RegisterWhisperSession(sess); err != nil {
		// Same wording for both causes: the id is client-chosen and must not reveal other users' session ids.
		c.sendWhisperError(body.SessionID, "Whisper session could not be created")
		return nil
	}

	// 3. Relay whisper_init to target user if online (server NEVER derives keys).
	// If the target is offline, the pending invite is held in Hub RAM and automatically
	// replayed when the target logs in / connects.
	if c.hub.IsUserOnline(body.TargetUserID) {
		relayedPayload, _ := json.Marshal(map[string]any{
			"session_id":         body.SessionID,
			"initiator_id":       c.UserID,
			"initiator_username": c.Username,
			"pub_key":            body.PubKey,
			"expiry_mode":        body.ExpiryMode,
		})
		relayedMsg := &models.WSMessage{
			Type:    "whisper_init",
			Payload: relayedPayload,
		}
		c.hub.SendToUser(body.TargetUserID, relayedMsg)
	}
	return nil
}

// handleWhisperAccept relays the responder's public key back to the initiator.
func (c *Client) handleWhisperAccept(raw *models.WSMessage) error {
	var body struct {
		SessionID string `json:"session_id"`
		PubKey    string `json:"pub_key"` // base64 encoded ephemeral public key
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid whisper_accept payload: %w", err)
	}

	sess, ok := c.hub.GetWhisperSession(body.SessionID)
	if !ok {
		c.sendWhisperError(body.SessionID, "Whisper session expired or not found")
		return nil
	}
	if sess.TargetID != c.UserID {
		c.sendWhisperError(body.SessionID, "Unauthorized accept attempt")
		return nil
	}
	// Flip Pending under the hub lock (the session map is shared with cleanup/replay on other goroutines).
	if _, ok := c.hub.AcceptWhisperSession(body.SessionID, c.UserID); !ok {
		c.sendWhisperError(body.SessionID, "Whisper session expired or not found")
		return nil
	}

	relayedPayload, _ := json.Marshal(map[string]any{
		"session_id":      sess.ID,
		"target_id":       c.UserID,
		"target_username": c.Username,
		"pub_key":         body.PubKey,
		"expiry_mode":     sess.ExpiryMode,
	})
	relayedMsg := &models.WSMessage{
		Type:    "whisper_accept",
		Payload: relayedPayload,
	}

	if !c.hub.SendToUser(sess.InitiatorID, relayedMsg) {
		c.hub.RemoveWhisperSession(body.SessionID)
		c.sendWhisperError(body.SessionID, "Initiator is no longer online")
	}
	return nil
}

// handleWhisperReject notifies the initiator that the session was declined.
func (c *Client) handleWhisperReject(raw *models.WSMessage) error {
	var body struct {
		SessionID string `json:"session_id"`
		Reason    string `json:"reason,omitempty"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid whisper_reject payload: %w", err)
	}

	sess := c.hub.RemoveWhisperSessionBy(body.SessionID, c.UserID)
	if sess == nil {
		return nil
	}

	otherID := sess.InitiatorID
	if c.UserID == sess.InitiatorID {
		otherID = sess.TargetID
	}

	relayedPayload, _ := json.Marshal(map[string]any{
		"session_id":  sess.ID,
		"rejecter_id": c.UserID,
		"reason":      body.Reason,
	})
	relayedMsg := &models.WSMessage{
		Type:    "whisper_reject",
		Payload: relayedPayload,
	}
	c.hub.SendToUser(otherID, relayedMsg)
	return nil
}

// handleWhisperMsg blindly relays an encrypted message to the other participant.
// Server does NOT store, decrypt, or log the ciphertext.
func (c *Client) handleWhisperMsg(raw *models.WSMessage) error {
	var body struct {
		SessionID  string `json:"session_id"`
		Ciphertext string `json:"ciphertext"` // base64
		Nonce      string `json:"nonce"`      // base64
		ExpiresAt  *int64 `json:"expires_at,omitempty"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid whisper_msg payload: %w", err)
	}
	if body.SessionID == "" || body.Ciphertext == "" || body.Nonce == "" {
		return fmt.Errorf("missing required fields in whisper_msg")
	}

	sess, ok := c.hub.GetWhisperSession(body.SessionID)
	if !ok {
		c.sendWhisperError(body.SessionID, "Whisper session not active or has ended")
		return nil
	}
	if c.UserID != sess.InitiatorID && c.UserID != sess.TargetID {
		c.sendWhisperError(body.SessionID, "Not a participant in this whisper session")
		return nil
	}

	recipientID := sess.TargetID
	if c.UserID == sess.TargetID {
		recipientID = sess.InitiatorID
	}

	relayedPayload, _ := json.Marshal(map[string]any{
		"session_id": sess.ID,
		"sender_id":  c.UserID,
		"ciphertext": body.Ciphertext,
		"nonce":      body.Nonce,
		"sent_at":    time.Now().UTC().UnixMilli(),
		"expires_at": body.ExpiresAt,
	})
	relayedMsg := &models.WSMessage{
		Type:    "whisper_msg",
		Payload: relayedPayload,
	}

	if !c.hub.SendToUser(recipientID, relayedMsg) {
		c.sendWhisperError(body.SessionID, "Peer is currently disconnected")
	}
	return nil
}

// handleWhisperClose ends the whisper session and notifies the peer.
func (c *Client) handleWhisperClose(raw *models.WSMessage) error {
	var body struct {
		SessionID string `json:"session_id"`
		Reason    string `json:"reason,omitempty"`
	}
	if err := json.Unmarshal(raw.Payload, &body); err != nil {
		return fmt.Errorf("invalid whisper_close payload: %w", err)
	}

	sess := c.hub.RemoveWhisperSessionBy(body.SessionID, c.UserID)
	if sess == nil {
		return nil
	}

	otherID := sess.TargetID
	if c.UserID == sess.TargetID {
		otherID = sess.InitiatorID
	}

	relayedPayload, _ := json.Marshal(map[string]any{
		"session_id": sess.ID,
		"closer_id":  c.UserID,
		"reason":     body.Reason,
	})
	relayedMsg := &models.WSMessage{
		Type:    "whisper_close",
		Payload: relayedPayload,
	}
	c.hub.SendToUser(otherID, relayedMsg)
	return nil
}
