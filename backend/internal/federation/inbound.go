package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/segmentio/ksuid"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/retention"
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

// conversation finds the local channel for a conversation shared with domain: one this server opened (a DM or the
// home of a shared channel, where the conversation ID is the channel ID), or one the peer opened (a DM or a mirror,
// where the channel ID is derived). A channel that is not shared with that very domain is never returned, whatever
// identifier the peer sends — except that the home of a channel is itself a party: its mirrors name the channel by
// the home's own ID.
func (s *Service) conversation(domain, conv string) (*models.Channel, error) {
	for _, id := range []string{conv, store.FederatedID("conv", domain, conv)} {
		ch, err := s.deps.Store.GetChannel(id)
		if errors.Is(err, db.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if ch.IsSaved() {
			continue // a private Saved Messages chat is never reachable from another server
		}
		if (ch.FedDomain == domain && ch.FedConvID == conv) || (ch.ID == conv && (ch.IsFedHome() || ch.SharesWithDomain(domain))) {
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
	// Only the home of a shared channel speaks of people of other servers, and only in a message of that channel
	// (which names no recipient). Everything else is about the peer's own users.
	third := ev.From.Domain != "" && ev.From.Domain != p.Domain
	isMessage := ev.Type == store.FedMessageCreate || ev.Type == store.FedMessageEdit || ev.Type == store.FedMessageDelete
	if third && (ev.To != "" || !isMessage) {
		return rejected(ev, "spoofed_sender")
	}
	if third && validMember(&ev.From) != nil || !third && validProfile(p.Domain, &ev.From) != nil {
		return rejected(ev, "invalid_sender")
	}
	switch ev.Type {
	case store.FedChannelInvite, store.FedChannelClose:
		return s.applyChannelControl(ctx, a, p, ev)
	case store.FedChannelLeave:
		return s.applyLeave(p, ev)
	case store.FedMessageCreate, store.FedMessageEdit, store.FedMessageDelete:
	default:
		return rejected(ev, "unknown_type")
	}
	if _, valid := validMessageID(ev.Message.ID); !valid {
		return rejected(ev, "invalid_message_id")
	}
	if ev.To == "" {
		// A message of a shared channel: to its home from a mirror, or from the home to every member here.
		ch, err := s.conversation(p.Domain, ev.Conversation)
		if err != nil {
			return retry(ev, "unavailable")
		}
		if ch != nil && ch.IsFedMirror() && ch.FedDomain == p.Domain {
			return s.applyMirrorMessage(ctx, a, p, ev, ch)
		}
		if third {
			return rejected(ev, "spoofed_sender")
		}
		return s.applyChannelMessage(ctx, a, p, ev)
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
	// A message addressed to one member is a direct message; a shared channel takes none, on either side.
	if ch != nil && (ch.IsFedHome() || ch.IsFedMirror()) {
		return rejected(ev, "refused")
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
		return s.applyCreate(ctx, a, p, ev, ch, recipient, sender)
	}
}

// applyMirrorMessage applies a message of a mirrored channel as its home passes it on. The home keeps the channel,
// so its word is taken on who wrote what; blocking and direct-message settings do not apply inside a channel.
func (s *Service) applyMirrorMessage(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent, ch *models.Channel) eventResult {
	if ev.Type == store.FedMessageDelete {
		// The home may remove any message of its channel (moderation, retention).
		msg, err := s.deps.Store.GetMessage(ch.ID, ev.Message.ID)
		if errors.Is(err, db.ErrNotFound) {
			return ok(ev)
		}
		if err != nil {
			return retry(ev, "unavailable")
		}
		return s.applyDelete(ev, ch, msg.SenderID)
	}
	if ev.From.Domain == a.settings.Domain {
		return rejected(ev, "spoofed_sender") // what a user of this server wrote starts here
	}
	members, err := s.deps.Store.GetChannelMembers(ch.ID)
	if err != nil {
		return retry(ev, "unavailable")
	}
	here := slices.ContainsFunc(members, func(m *models.UserChannel) bool {
		u, err := s.deps.Store.GetUser(m.UserID)
		return err == nil && !u.IsRemote() && m.Status == models.StatusActive
	})
	if !here {
		return rejected(ev, "refused") // the mirror is closed
	}
	sender := s.channelMemberID(a, p, &ev.From)
	if ev.Type == store.FedMessageEdit {
		return s.applyEdit(ev, p.Domain, ch, sender)
	}
	res := s.applyCreate(ctx, a, p, ev, ch, nil, sender)
	if res.Status == resultOK && !s.activeMembers(ch.ID, sender) {
		// Somebody the roster did not reach yet.
		if err := s.deps.Store.AddMemberToChannel(ch.ID, sender, models.RoleMember); err != nil {
			return retry(ev, "unavailable")
		}
	}
	return res
}

// applyLeave takes a member of the peer out of a channel this server is the home of, at their own request.
func (s *Service) applyLeave(p *store.FederationPeer, ev *wireEvent) eventResult {
	ch, err := s.conversation(p.Domain, ev.Conversation)
	if err != nil {
		return retry(ev, "unavailable")
	}
	sender := store.RemoteUserID(p.Domain, ev.From.ID)
	if ch == nil || !ch.IsFedHome() || !s.activeMembers(ch.ID, sender) {
		return ok(ev) // already out
	}
	u, err := s.deps.Store.GetUser(sender)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if err := s.leave(ch, u); err != nil {
		return retry(ev, "unavailable")
	}
	// Their mirror is told to close too, in case an update sent before they left brought it back.
	s.RemoveRemoteMember(ch, u)
	return ok(ev)
}

// applyChannelControl applies a channel invitation (this server makes a mirror of the peer's channel for one of
// its members) or a close (that member is out, or the channel is gone).
func (s *Service) applyChannelControl(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent) eventResult {
	if ev.To == "" {
		return rejected(ev, "invalid_event")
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
	if ev.Type == store.FedChannelClose {
		return s.applyClose(ev, p, recipient)
	}
	return s.applyInvite(ctx, a, p, ev, recipient, sender)
}

// applyChannelMessage applies one message event of a member of the peer in a channel this server is the home of,
// and forwards it to every other server with a member in the channel.
func (s *Service) applyChannelMessage(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent) eventResult {
	sender := store.RemoteUserID(p.Domain, ev.From.ID)
	ch, err := s.conversation(p.Domain, ev.Conversation)
	if err != nil {
		return retry(ev, "unavailable")
	}
	// Only the home of a channel takes channel messages, and only from one of its members: nothing is created
	// here without an invitation.
	if ch == nil || !ch.IsFedHome() || !s.activeMembers(ch.ID, sender) {
		return rejected(ev, "refused")
	}
	forward := &models.Message{ID: ev.Message.ID, ChannelID: ch.ID, SenderID: sender}
	switch ev.Type {
	case store.FedMessageDelete:
		res := s.applyDelete(ev, ch, sender)
		if res.Status == resultOK {
			s.Queue(store.FedMessageDelete, ch, forward)
		}
		return res
	case store.FedMessageEdit:
		res := s.applyEdit(ev, p.Domain, ch, sender)
		if res.Status == resultOK {
			s.Queue(store.FedMessageEdit, ch, forward)
		}
		return res
	default:
		res := s.applyCreate(ctx, a, p, ev, ch, nil, sender)
		if res.Status == resultOK {
			s.Queue(store.FedMessageCreate, ch, forward)
		}
		return res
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

func (s *Service) applyCreate(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent, ch *models.Channel, recipient *models.User, sender string) eventResult {
	if recipient == nil && ch == nil {
		// Only a direct message may come into being with its first message; a channel is created by invitation.
		return rejected(ev, "refused")
	}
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

	if _, err := s.upsertChannelMember(ctx, a, p, &ev.From); err != nil {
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
	// A message that was on its way while a member read the conversation still counts as unread. In a shared
	// channel that is every member of this server in it.
	if recipient != nil {
		s.markUnread(recipient.ID, ch.ID, msg.SentAt)
	} else if members, err := s.deps.Store.GetChannelMembers(ch.ID); err == nil {
		for _, m := range members {
			if u, err := s.deps.Store.GetUser(m.UserID); err == nil && !u.IsRemote() {
				s.markUnread(m.UserID, ch.ID, msg.SentAt)
			}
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

// markUnread moves a member's read marker back a step, so a message that was on its way while they read the
// conversation still counts as unread.
func (s *Service) markUnread(userID, channelID string, sentAt time.Time) {
	if uc, err := s.deps.Store.GetUserChannel(userID, channelID); err == nil && !uc.LastReadAt.Before(sentAt) {
		if err := s.deps.Store.SetLastRead(userID, channelID, sentAt.Add(-time.Nanosecond)); err != nil {
			logger.Warnf("federation: could not mark a message unread: %v", err)
		}
	}
}

// applyInvite makes (or refreshes) the mirror of the peer's channel for one of this server's members: the same
// visible name, the member plus this server's view of the home side, and the channel key the invitation carries.
// It is written to be idempotent: a home may send it again when its roster or retention changes.
func (s *Service) applyInvite(ctx context.Context, a *active, p *store.FederationPeer, ev *wireEvent, recipient *models.User, inviter string) eventResult {
	roster, err := rosterOf(ev.Channel)
	if err != nil {
		return rejected(ev, "invalid_message")
	}
	if ev.Key == nil {
		return rejected(ev, "missing_key")
	}
	key, err := a.id.unwrapKey(ev.Key, wrapAAD(p.Domain, a.settings.Domain, ev.Conversation))
	if err != nil || len(key) != 32 {
		// Most likely wrapped for an older key of this server; the sender reads the new one and tries again.
		return retry(ev, "bad_key")
	}
	ch, err := s.conversation(p.Domain, ev.Conversation)
	if err != nil {
		return retry(ev, "unavailable")
	}
	// A channel invitation is a way of writing to someone, so the same rules as for a direct message hold: a peer
	// the member refuses cannot invite them, and neither can one they have blocked. An update to a channel they are
	// already in is not an invitation.
	joining := ch == nil || !s.activeMembers(ch.ID, recipient.ID)
	if joining && s.refuses(inviter, recipient.ID) {
		return rejected(ev, "refused")
	}
	n, err := s.deps.Store.CountFedMirrors(p.Domain, recipient.ID)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if joining && n >= maxMirrorsPerMember {
		return rejected(ev, "refused")
	}
	fresh := ch == nil
	if fresh {
		sealed, err := crypto.EncryptAES256GCM(s.deps.KEK, key)
		if err != nil {
			return retry(ev, "unavailable")
		}
		ch = &models.Channel{
			ID: store.FederatedID("conv", p.Domain, ev.Conversation), Name: ev.Channel.Name,
			Description: ev.Channel.Description, IsPrivate: true, CreatorID: inviter, AESKeyEncrypted: sealed,
			CreatedAt: time.Now().UTC(), FedDomain: p.Domain, FedConvID: ev.Conversation,
		}
		ch.RetentionDays = s.mirrorRetention(ch, ev.Channel.RetentionDays)
	}

	// Everyone else in the channel becomes a record here, shown as their own server's. The roster's entries for
	// users of this server are skipped: each of them joins through an invitation of their own.
	memberIDs := []string{recipient.ID}
	for i := range roster {
		wu := &roster[i]
		if wu.Domain == a.settings.Domain {
			continue
		}
		u, err := s.upsertChannelMember(ctx, a, p, wu)
		if errors.Is(err, ErrPeerLimit) && !joining {
			continue // an update never costs a member their place
		}
		if errors.Is(err, ErrPeerLimit) || errors.Is(err, errInvalidProfile) {
			return rejected(ev, "refused")
		}
		if err != nil {
			return retry(ev, "unavailable")
		}
		memberIDs = append(memberIDs, u.ID)
	}

	if fresh { // a fresh mirror: write it with all its members at once
		if err := s.deps.Store.CreateChannelWithMembers(ch, memberIDs); err != nil {
			return retry(ev, "unavailable")
		}
		s.audit(nil, "federation.channel_mirrored", p.Domain+" channel="+ch.ID)
		s.deps.Hub.BroadcastChannelCreated(ch)
		return ok(ev)
	}
	if !ch.IsFedMirror() {
		return rejected(ev, "refused")
	}
	// A mirror that exists already: the home's view of it wins, within this server's own limits.
	changed := false
	if ch.Name != ev.Channel.Name || ch.Description != ev.Channel.Description {
		ch.Name, ch.Description = ev.Channel.Name, ev.Channel.Description
		changed = true
	}
	if capped := s.mirrorRetention(ch, ev.Channel.RetentionDays); capped != ch.RetentionDays {
		ch.RetentionDays = capped
		changed = true
	}
	if open, err := crypto.DecryptAES256GCM(s.deps.KEK, ch.AESKeyEncrypted); err != nil {
		return retry(ev, "unavailable")
	} else if !bytes.Equal(open, key) {
		// The home says the channel key changed. It keeps the channel, so its word is taken: older messages of the
		// mirror can no longer be read, which the home's own retention bounds.
		sealed, err := crypto.EncryptAES256GCM(s.deps.KEK, key)
		if err != nil {
			return retry(ev, "unavailable")
		}
		ch.AESKeyEncrypted = sealed
		changed = true
		s.audit(nil, "federation.channel_key_changed", p.Domain+" channel="+ch.ID)
	}
	for _, uid := range memberIDs {
		if err := s.deps.Store.AddMemberToChannel(ch.ID, uid, models.RoleMember); err != nil {
			return retry(ev, "unavailable")
		}
	}
	// Anyone the home no longer names leaves the mirror's view of the channel too (its member stays, invited or
	// not): their posts could not be applied anyway once the home drops them.
	if members, err := s.deps.Store.GetChannelMembers(ch.ID); err == nil {
		for _, m := range members {
			if m.UserID == recipient.ID || slices.Contains(memberIDs, m.UserID) {
				continue
			}
			if u, err := s.deps.Store.GetUser(m.UserID); err == nil && u.IsRemote() {
				if err := s.deps.Store.RemoveMemberFromChannel(ch.ID, m.UserID, models.StatusLeft); err != nil {
					return retry(ev, "unavailable")
				}
				changed = true
			}
		}
	}
	if changed {
		if err := s.deps.Store.UpdateChannel(ch); err != nil {
			return retry(ev, "unavailable")
		}
	}
	s.audit(nil, "federation.channel_mirrored", p.Domain+" channel="+ch.ID)
	s.deps.Hub.BroadcastChannelCreated(ch)
	return ok(ev)
}

// mirrorRetention applies the home's retention to a mirror: it keeps at most what the home keeps, and never
// longer than this server's own rules allow.
func (s *Service) mirrorRetention(ch *models.Channel, homeDays int) int {
	serverDays := 0
	if s.deps.RetentionDays != nil {
		serverDays = s.deps.RetentionDays()
	}
	effective := retention.Effective(serverDays, ch.RetentionDays)
	if homeDays <= 0 || (effective > 0 && effective <= homeDays) {
		return ch.RetentionDays // this server's own rules are already at least as strict
	}
	return homeDays
}

// applyClose takes the named member out of a mirror: they left or were removed at the home, or the channel is
// gone (then each member is named in turn). Their copy of the messages stays under this server's rules, and the
// other members of this server keep theirs open.
func (s *Service) applyClose(ev *wireEvent, p *store.FederationPeer, recipient *models.User) eventResult {
	ch, err := s.conversation(p.Domain, ev.Conversation)
	if err != nil {
		return retry(ev, "unavailable")
	}
	if ch == nil || !ch.IsFedMirror() || !s.activeMembers(ch.ID, recipient.ID) {
		return ok(ev) // never known here, or already out: nothing to close
	}
	if err := s.deps.Store.RemoveMemberFromChannel(ch.ID, recipient.ID, models.StatusLeft); err != nil {
		return retry(ev, "unavailable")
	}
	s.audit(nil, "federation.channel_closed", p.Domain+" channel="+ch.ID)
	s.deps.Hub.BroadcastChannelDeleted(ch.ID, []string{recipient.ID})
	return ok(ev)
}
