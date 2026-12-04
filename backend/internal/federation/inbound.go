package federation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/segmentio/ksuid"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

// Everything in this file handles input from another server. The one rule everything follows: the sender is the server
// that signed the request, never anything the event says.

const (
	// maxClockSkew is how far in the future a message may claim to have been sent.
	maxClockSkew = 5 * time.Minute
	// maxConversationsPerPair bounds the conversations a peer may open between the same two people. One is usual; a
	// few more cover both sides starting at once.
	maxConversationsPerPair = 4
)

var conversationIDRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,64}$`)

func ok(ev *wireEvent) eventResult { return eventResult{ID: ev.ID, Status: resultOK} }

func rejected(ev *wireEvent, reason string) eventResult {
	return eventResult{ID: ev.ID, Status: resultRejected, Reason: reason}
}

func retry(ev *wireEvent, reason string) eventResult {
	return eventResult{ID: ev.ID, Status: resultRetry, Reason: reason}
}

func (s *Service) handleEvents(w http.ResponseWriter, r *http.Request, a *active, p *store.FederationPeer, body []byte) {
	var req eventsRequest
	if err := json.Unmarshal(body, &req); err != nil || len(req.Events) == 0 || len(req.Events) > maxBatchEvents {
		writeError(w, http.StatusBadRequest, "invalid_batch")
		return
	}
	// One batch of a peer at a time, so two deliveries cannot interleave.
	lock, _ := s.peerLocks.LoadOrStore(p.Domain, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	out := eventsResponse{Results: make([]eventResult, 0, len(req.Events))}
	blocked := false
	for i := range req.Events {
		ev := &req.Events[i]
		if blocked {
			out.Results = append(out.Results, retry(ev, "order"))
			continue
		}
		res := s.applyEvent(r.Context(), a, p, ev)
		switch res.Status {
		case resultRetry:
			blocked = true
		case resultRejected:
			if s.rejectAudit.allow(p.Domain + "|event|" + res.Reason) {
				s.audit(nil, "federation.event_rejected", p.Domain+" "+res.Reason)
			}
		}
		out.Results = append(out.Results, res)
	}
	writeJSON(w, out)
}

// conversation finds the local channel for a conversation shared with domain: one this server opened (the
// conversation ID is its channel ID) or one the peer opened (the channel ID is derived). A channel that is not shared
// with that very domain is never returned, whatever identifier the peer sends.
func (s *Service) conversation(domain, conv string) (*models.Channel, error) {
	for _, id := range []string{conv, store.FederatedID("conv", domain, conv)} {
		ch, err := s.deps.Store.GetChannel(id)
		if errors.Is(err, db.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if ch.FedDomain == domain && ch.FedConvID == conv {
			return ch, nil
		}
	}
	return nil, nil
}

// activeMembers reports whether every user is an active member of the channel.
func (s *Service) activeMembers(channelID string, userIDs ...string) bool {
	for _, id := range userIDs {
		uc, err := s.deps.Store.GetUserChannel(id, channelID)
		if err != nil || uc.Status != models.StatusActive {
			return false
		}
	}
	return true
}

func validMessageID(id string) (ksuid.KSUID, bool) {
	if len(id) != 27 {
		return ksuid.Nil, false
	}
	k, err := ksuid.Parse(id)
	return k, err == nil
}

// validContent checks the encrypted part of a message.
func validContent(m *wireMessage) bool {
	switch m.Compression {
	case "", "none", "zstd", "gzip":
	default:
		return false
	}
	return len(m.Ciphertext) > 0 && len(m.Ciphertext) <= maxCiphertextBytes && len(m.Nonce) > 0 && len(m.Nonce) <= maxNonceBytes
}

// federatedType lists the message types that cross servers. Invitations and stickers point at records of one server.
func federatedType(t models.MessageType) bool {
	return t == models.MessageTypeText || store.IsFileMessage(t)
}

// localFileID is the identifier a copied file gets: tied to the peer, the conversation and the peer's own ID.
func localFileID(domain, channelID, remoteID string) string {
	return store.FederatedID("file", domain, channelID, remoteID)
}

// rewriteFileID makes a file message point at this server's copy of the file. The body is the peer's, so its file_id
// is replaced whatever it says: it can never name a file of this server.
func rewriteFileID(key []byte, domain, channelID string, nonce, ciphertext []byte) (newNonce, newCiphertext []byte, remoteID string, err error) {
	plain, err := crypto.OpenGCM(key, nonce, ciphertext)
	if err != nil {
		return nil, nil, "", err
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(plain, &body); err != nil {
		return nil, nil, "", err
	}
	if err := json.Unmarshal(body["file_id"], &remoteID); err != nil || !remoteIDRe.MatchString(remoteID) {
		return nil, nil, "", errors.New("no file id")
	}
	body["file_id"], _ = json.Marshal(localFileID(domain, channelID, remoteID))
	rewritten, err := json.Marshal(body)
	if err != nil {
		return nil, nil, "", err
	}
	newNonce, newCiphertext, err = crypto.SealGCM(key, rewritten)
	return newNonce, newCiphertext, remoteID, err
}

// refuses reports whether the recipient accepts nothing from the sender: blocked, or their direct-message setting.
func (s *Service) refuses(senderID, recipientID string) bool {
	allowed, _ := s.deps.Store.CanSendDM(senderID, recipientID)
	return !allowed
}

// applyEvent applies one event of the peer p.
func (s *Service) applyEvent(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent) eventResult {
	if len(ev.ID) == 0 || len(ev.ID) > 64 || !conversationIDRe.MatchString(ev.Conversation) || len(ev.To) > 64 {
		return rejected(ev, "invalid_event")
	}
	if ev.From.Domain != "" && ev.From.Domain != p.Domain {
		return rejected(ev, "spoofed_sender")
	}
	if err := validProfile(p.Domain, &ev.From); err != nil {
		return rejected(ev, "invalid_sender")
	}
	if _, valid := validMessageID(ev.Message.ID); !valid {
		return rejected(ev, "invalid_message_id")
	}
	switch ev.Type {
	case store.FedMessageCreate, store.FedMessageEdit, store.FedMessageDelete:
	default:
		return rejected(ev, "unknown_type")
	}
	recipient, err := s.deps.Store.GetUser(ev.To)
	if errors.Is(err, db.ErrNotFound) {
		return rejected(ev, "refused")
	}
	if err != nil {
		return retry(ev, "unavailable")
	}
	if recipient.IsRemote() || recipient.IsBot() || recipient.IsSystem || recipient.Status == "deleted" {
		return rejected(ev, "refused")
	}
	sender := store.RemoteUserID(p.Domain, ev.From.ID)
	ch, err := s.conversation(p.Domain, ev.Conversation)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if ch != nil && !s.activeMembers(ch.ID, sender, recipient.ID) {
		return rejected(ev, "refused")
	}
	switch ev.Type {
	case store.FedMessageDelete:
		return s.applyDelete(ev, ch, sender)
	case store.FedMessageEdit:
		if s.refuses(sender, recipient.ID) {
			return rejected(ev, "refused")
		}
		return s.applyEdit(ev, p.Domain, ch, sender)
	default:
		if s.refuses(sender, recipient.ID) {
			return rejected(ev, "refused")
		}
		return s.applyCreate(ctx, a, p, ev, ch, recipient)
	}
}

// tooManyConversations reports whether sender has already opened as many conversations with recipient as one peer may.
func (s *Service) tooManyConversations(sender, recipient string) (bool, error) {
	channels, err := s.deps.Store.ListUserChannels(recipient)
	if err != nil {
		return false, err
	}
	n := 0
	for _, ch := range channels {
		if ch.FedDomain != "" && ch.CreatorID == sender {
			n++
		}
	}
	return n >= maxConversationsPerPair, nil
}

// ownMessage loads a message of the channel. mine is false when somebody else than sender sent it.
func (s *Service) ownMessage(ch *models.Channel, id, sender string) (msg *models.Message, mine bool, err error) {
	msg, err = s.deps.Store.GetMessage(ch.ID, id)
	if errors.Is(err, db.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return msg, msg.SenderID == sender, nil
}

func (s *Service) applyDelete(ev *wireEvent, ch *models.Channel, sender string) eventResult {
	if ch == nil {
		return ok(ev)
	}
	msg, mine, err := s.ownMessage(ch, ev.Message.ID, sender)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if msg == nil {
		return ok(ev)
	}
	if !mine {
		return rejected(ev, "not_your_message")
	}
	fileID := ""
	if key, err := s.deps.Store.DecryptChannelKey(ch, s.deps.KEK); err == nil {
		fileID = s.deps.Store.MessageFileID(key, msg)
	}
	if err := s.deps.Store.DeleteMessage(ch.ID, msg.ID); err != nil {
		return retry(ev, "unavailable")
	}
	// The copy of the sender's file goes with the message.
	if fileID != "" {
		if f, err := s.deps.Store.GetFile(fileID); err == nil && f.OwnerID == sender && f.ChannelID == ch.ID && f.MessageID == msg.ID {
			s.removeFile(fileID)
		}
	}
	s.deps.Hub.PublishChannelEvent(ch.ID, "message_delete", map[string]any{"channel_id": ch.ID, "message_id": msg.ID})
	return ok(ev)
}

func (s *Service) applyEdit(ev *wireEvent, domain string, ch *models.Channel, sender string) eventResult {
	if ev.Message.EditedAt == nil || !validContent(&ev.Message) || ev.Message.EditedAt.After(time.Now().Add(maxClockSkew)) {
		return rejected(ev, "invalid_message")
	}
	if ch == nil {
		return ok(ev)
	}
	msg, mine, err := s.ownMessage(ch, ev.Message.ID, sender)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if msg == nil {
		return ok(ev)
	}
	if !mine {
		return rejected(ev, "not_your_message")
	}
	edited := ev.Message.EditedAt.UTC()
	if msg.EditedAt != nil && !edited.After(*msg.EditedAt) {
		return ok(ev) // already applied
	}
	nonce, ciphertext, compression := ev.Message.Nonce, ev.Message.Ciphertext, msg.Compression
	if store.IsFileMessage(msg.Type) {
		key, err := s.deps.Store.DecryptChannelKey(ch, s.deps.KEK)
		if err != nil {
			return retry(ev, "unavailable")
		}
		if nonce, ciphertext, _, err = rewriteFileID(key, domain, ch.ID, nonce, ciphertext); err != nil {
			return rejected(ev, "invalid_message")
		}
	} else if ev.Message.Compression != "" {
		compression = ev.Message.Compression
	}
	msg.Nonce, msg.Ciphertext, msg.Compression, msg.EditedAt = nonce, ciphertext, compression, &edited
	if err := s.deps.Store.UpdateMessage(msg); err != nil {
		return retry(ev, "unavailable")
	}
	s.deps.Hub.PublishMessage("message_update", msg)
	return ok(ev)
}

func (s *Service) applyCreate(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent, ch *models.Channel, recipient *models.User) eventResult {
	m := &ev.Message
	id, _ := validMessageID(m.ID)
	if m.Type == "" {
		m.Type = models.MessageTypeText
	}
	if m.Compression == "" {
		m.Compression = "none"
	}
	switch {
	case !federatedType(m.Type), !validContent(m):
		return rejected(ev, "invalid_message")
	case store.IsFileMessage(m.Type) && m.Compression != "none":
		return rejected(ev, "invalid_message")
	case m.SentAt.IsZero() || m.SentAt.After(time.Now().Add(maxClockSkew)):
		return rejected(ev, "invalid_time")
	// The ID orders the conversation, so it must agree with the time of sending.
	case absDuration(id.Time().Sub(m.SentAt)) > 2*time.Minute:
		return rejected(ev, "invalid_message_id")
	case m.ReplyToID != "":
		if _, valid := validMessageID(m.ReplyToID); !valid {
			return rejected(ev, "invalid_message")
		}
	}
	sender := store.RemoteUserID(p.Domain, ev.From.ID)

	var key []byte
	var err error
	if ch != nil {
		if key, err = s.deps.Store.DecryptChannelKey(ch, s.deps.KEK); err != nil {
			return retry(ev, "unavailable")
		}
		existing, mine, err := s.ownMessage(ch, m.ID, sender)
		if err != nil {
			return retry(ev, "unavailable")
		}
		if existing != nil {
			if mine {
				return ok(ev) // delivered before
			}
			return rejected(ev, "id_conflict")
		}
	} else {
		if ev.Key == nil {
			return rejected(ev, "missing_key")
		}
		full, err := s.tooManyConversations(sender, recipient.ID)
		if err != nil {
			return retry(ev, "unavailable")
		}
		if full {
			return rejected(ev, "refused")
		}
		key, err = a.id.unwrapKey(ev.Key, wrapAAD(p.Domain, a.settings.Domain, ev.Conversation))
		if err != nil || len(key) != 32 {
			// Most likely wrapped for an older key of this server; the sender reads the new one and tries again.
			return retry(ev, "bad_key")
		}
	}

	nonce, ciphertext := m.Nonce, m.Ciphertext
	remoteFile := ""
	if store.IsFileMessage(m.Type) {
		if nonce, ciphertext, remoteFile, err = rewriteFileID(key, p.Domain, channelIDFor(ch, p.Domain, ev.Conversation), nonce, ciphertext); err != nil {
			return rejected(ev, "invalid_message")
		}
	}

	if _, err := s.upsertRemoteUser(ctx, a, p, &ev.From); err != nil {
		if errors.Is(err, ErrPeerLimit) || errors.Is(err, errInvalidProfile) {
			return rejected(ev, "refused")
		}
		return retry(ev, "unavailable")
	}

	// The file is copied before anything is shown, so a message never points at a file that is not here yet.
	var file *models.File
	if store.IsFileMessage(m.Type) && ev.File != nil && ev.File.ID == remoteFile {
		channelID := channelIDFor(ch, p.Domain, ev.Conversation)
		file, err = s.fetchFile(ctx, a, p, ev.File, channelID, sender)
		if errors.Is(err, errFileTooLarge) || errors.Is(err, errFileInvalid) {
			return rejected(ev, err.Error())
		}
		if err != nil {
			logger.Debugf("federation: file from %s: %v", p.Domain, err)
			return retry(ev, "file_unavailable")
		}
	}

	created := false
	if ch == nil {
		sealed, err := crypto.EncryptAES256GCM(s.deps.KEK, key)
		if err != nil {
			return retry(ev, "unavailable")
		}
		ch = &models.Channel{
			ID: store.FederatedID("conv", p.Domain, ev.Conversation), IsPrivate: true, CreatorID: sender,
			AESKeyEncrypted: sealed, CreatedAt: time.Now().UTC(), FedDomain: p.Domain, FedConvID: ev.Conversation,
		}
		if err := s.deps.Store.CreateChannelWithMembers(ch, []string{sender, recipient.ID}); err != nil {
			return retry(ev, "unavailable")
		}
		created = true
		s.audit(nil, "federation.dm_received", p.Domain+" channel="+ch.ID)
	}

	msg := &models.Message{
		ID: m.ID, ChannelID: ch.ID, SenderID: sender, Type: m.Type, Ciphertext: ciphertext, Nonce: nonce,
		Compression: m.Compression, ReplyToID: m.ReplyToID, SentAt: m.SentAt.UTC(),
	}
	if m.EditedAt != nil && !m.EditedAt.After(time.Now().Add(maxClockSkew)) {
		edited := m.EditedAt.UTC()
		msg.EditedAt = &edited
	}
	if err := s.deps.Store.SaveMessage(msg); err != nil {
		return retry(ev, "unavailable")
	}
	if file != nil {
		s.deps.Store.LinkMessageFile(key, msg)
	}
	// A message that was on its way while the recipient read the conversation still counts as unread.
	if uc, err := s.deps.Store.GetUserChannel(recipient.ID, ch.ID); err == nil && !uc.LastReadAt.Before(msg.SentAt) {
		if err := s.deps.Store.SetLastRead(recipient.ID, ch.ID, msg.SentAt.Add(-time.Nanosecond)); err != nil {
			logger.Warnf("federation: could not mark a message unread: %v", err)
		}
	}
	if created {
		s.deps.Hub.BroadcastChannelCreated(ch)
	}
	s.deps.Hub.PublishMessage("message", msg)
	return ok(ev)
}

func channelIDFor(ch *models.Channel, domain, conv string) string {
	if ch != nil {
		return ch.ID
	}
	return store.FederatedID("conv", domain, conv)
}
