package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"slices"
	"time"

	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

const (
	// maxQueuedPerPeer bounds the outbox of a peer that stays away.
	maxQueuedPerPeer = 10_000
	// maxQueueAge is how long an event is retried before it is given up.
	maxQueueAge = 7 * 24 * time.Hour
	// maxBatchBytes keeps a batch below the receiver's body limit (base64 included).
	maxBatchBytes = 2 << 20
)

// call makes one signed request to a peer. The caller closes the response body.
func (s *Service) call(ctx context.Context, a *active, p *store.FederationPeer, method, pathAndQuery string, body []byte) (*http.Response, error) {
	// The policy is applied here too, so a peer paused a moment ago receives nothing more.
	if _, err := s.permitted(a, p.Domain); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, p.APIURL+pathAndQuery, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "cove-federation")
	if err := signRequest(req, body, a.settings.Domain, p.Domain, a.id, s.deps.Options.Now()); err != nil {
		return nil, err
	}
	res, err := a.client.Do(req)
	if err != nil {
		// The URL can carry a signed file address, so only the cause is kept.
		if u := errors.Unwrap(err); u != nil {
			err = u
		}
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	return res, nil
}

// ---- Queueing ----------------------------------------------------------------- //

// CheckSend says whether a message of this type can be sent in a conversation with another server. A peer that is
// merely paused or unreachable is not a reason to refuse: the message waits.
func (s *Service) CheckSend(ch *models.Channel, t models.MessageType) error {
	a := s.current()
	if a == nil {
		return ErrDisabled
	}
	if !federatedType(t) {
		return errors.New("unsupported_type")
	}
	for _, domain := range ch.FedTargets() {
		if _, err := s.permitted(a, domain); err != nil && !errors.Is(err, ErrPaused) {
			return err
		}
	}
	return nil
}

// Queue puts something a local user did in a channel that crosses to another server on its way. kind is one of the
// store.FedMessage* values. It never blocks on a peer.
//
// A mirror queues one event for its home; a home queues one event for every other server with a member, which
// hands it to all of them. The author's own server is skipped for what they wrote, since it is already there; a
// delete goes everywhere, because the home may have made it (moderation, retention).
func (s *Service) Queue(kind string, ch *models.Channel, msg *models.Message) {
	if s == nil || !ch.IsFederated() {
		return
	}
	a := s.current()
	if a == nil {
		return
	}
	author := a.settings.Domain
	if u, err := s.deps.Store.GetUser(msg.SenderID); err == nil && u.IsRemote() {
		author = u.Domain
	}
	local := author == a.settings.Domain

	for _, domain := range ch.FedTargets() {
		if domain == author && (kind != store.FedMessageDelete || !ch.IsFedHome()) {
			continue
		}
		queued, err := s.deps.Store.FederationOutbox(domain, maxQueuedPerPeer)
		if err == nil && len(queued) >= maxQueuedPerPeer {
			err = errors.New("queue_full")
		}
		if err == nil {
			err = s.deps.Store.EnqueueFederationEvent(&store.FederationOutboxItem{
				Domain: domain, Type: kind, ChannelID: ch.ID, MessageID: msg.ID, SenderID: msg.SenderID,
			})
		}
		if err != nil {
			logger.Warnf("federation: could not queue an event for %s: %v", domain, err)
			// Only the author's own server shows how far their message got.
			if local && kind != store.FedMessageDelete {
				s.setDelivery(ch.ID, msg.ID, models.DeliveryFailed, "queue_full")
			}
			continue
		}
		s.poke(domain)
	}
}

// setDelivery records and announces how far a message got.
func (s *Service) setDelivery(channelID, messageID, state, reason string) {
	changed, err := s.deps.Store.SetMessageDelivery(channelID, messageID, state, reason)
	if err != nil {
		logger.Warnf("federation: could not record delivery state: %v", err)
		return
	}
	if changed {
		s.deps.Hub.PublishChannelEvent(channelID, "message_delivery", map[string]any{
			"channel_id": channelID, "message_id": messageID, "delivery": state, "error": reason,
		})
	}
}

// finish takes an event off the queue and updates its message.
func (s *Service) finish(it *store.FederationOutboxItem, failure string) error {
	if err := s.deps.Store.DeleteFederationEvent(it.Domain, it.ID); err != nil {
		return err
	}
	if failure != "" {
		if s.rejectAudit.allow(it.Domain + "|delivery|" + failure) {
			s.audit(nil, "federation.delivery_failed", it.Domain+" "+failure)
		}
		// An invitation that can no longer be delivered, whatever the reason, must not leave a member at the home
		// that nobody has told the channel's admins about.
		if it.Type == store.FedChannelInvite {
			s.invitationRefused(it, safeReason(failure))
		}
	}
	if it.Type != store.FedMessageCreate && it.Type != store.FedMessageEdit {
		return nil
	}
	// Only a message of this server's own user carries a delivery state; what this server merely forwards does not.
	sender, err := s.deps.Store.GetUser(it.SenderID)
	if err != nil || sender.IsRemote() {
		return nil
	}
	if failure != "" {
		s.setDelivery(it.ChannelID, it.MessageID, models.DeliveryFailed, failure)
		return nil
	}
	// Delivered only when no server that should have it is still waiting for it.
	rest := false
	if ch, err := s.deps.Store.GetChannel(it.ChannelID); err == nil {
		for _, domain := range ch.FedTargets() {
			queued, err := s.deps.Store.FederationOutbox(domain, 0)
			if err != nil {
				return err
			}
			if slices.ContainsFunc(queued, func(o *store.FederationOutboxItem) bool {
				return o.MessageID == it.MessageID && o.Type != store.FedMessageDelete
			}) {
				rest = true
				break
			}
		}
	}
	if rest {
		return nil
	}
	// A failure of the message itself is not undone by a later event about it getting through.
	if m, err := s.deps.Store.GetMessage(it.ChannelID, it.MessageID); err == nil && m.Delivery != models.DeliveryFailed {
		s.setDelivery(it.ChannelID, it.MessageID, models.DeliveryDelivered, "")
	}
	return nil
}

// failQueue gives up on everything queued for a peer.
func (s *Service) failQueue(domain, reason string) {
	items, err := s.deps.Store.FederationOutbox(domain, 0)
	if err != nil {
		logger.Warnf("federation: could not read the queue of %s: %v", domain, err)
		return
	}
	for _, it := range items {
		if err := s.finish(it, reason); err != nil {
			logger.Warnf("federation: could not drop a queued event: %v", err)
		}
	}
}

// ---- Back-off ----------------------------------------------------------------- //

type retryState struct {
	delay time.Duration
	next  time.Time
	busy  bool
}

func (s *Service) state(domain string) *retryState {
	st := s.retry[domain]
	if st == nil {
		st = &retryState{}
		s.retry[domain] = st
	}
	return st
}

// claim reports whether domain's queue may be delivered now, and marks it as being delivered.
func (s *Service) claim(domain string) bool {
	s.retryMu.Lock()
	defer s.retryMu.Unlock()
	st := s.state(domain)
	if st.busy || time.Now().Before(st.next) {
		return false
	}
	st.busy = true
	return true
}

// postpone ends a delivery run that waits for something local, without growing the back-off.
func (s *Service) postpone(domain string, d time.Duration) {
	s.retryMu.Lock()
	defer s.retryMu.Unlock()
	st := s.state(domain)
	st.busy, st.next = false, time.Now().Add(d)
}

// release ends a delivery run. After a failure the next one waits, twice as long each time, with some jitter.
func (s *Service) release(domain string, failed bool) {
	s.retryMu.Lock()
	defer s.retryMu.Unlock()
	st := s.state(domain)
	st.busy = false
	if !failed {
		st.delay, st.next = 0, time.Time{}
		return
	}
	lo, hi := s.deps.Options.RetryMin, s.deps.Options.RetryMax
	st.delay = min(max(st.delay*2, lo), hi)
	jitter := time.Duration(float64(st.delay) * (0.8 + 0.4*rand.Float64()))
	st.next = time.Now().Add(jitter)
}

// clearBackoff makes domain's queue due at once; it reports whether it was waiting.
func (s *Service) clearBackoff(domain string) bool {
	s.retryMu.Lock()
	defer s.retryMu.Unlock()
	st := s.retry[domain]
	if st == nil || st.next.IsZero() {
		return false
	}
	st.delay, st.next = 0, time.Time{}
	return true
}

// ---- Delivery ----------------------------------------------------------------- //

// dispatch starts a delivery run for every peer that has something queued and is due. It stops with a.ctx.
func (s *Service) dispatch(a *active) {
	defer a.wg.Done()
	tick := time.NewTicker(min(s.deps.Options.RetryMin, time.Second))
	defer tick.Stop()
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-s.wake:
		case <-tick.C:
		}
		cur := s.current()
		if cur == nil || cur.ctx != a.ctx || !s.isLeader() {
			continue
		}
		domains, err := s.deps.Store.FederationOutboxDomains()
		if err != nil {
			logger.Warnf("federation: could not read the outbox: %v", err)
			continue
		}
		for _, domain := range domains {
			if !s.claim(domain) {
				continue
			}
			a.wg.Add(1)
			go func() {
				defer a.wg.Done()
				err := s.deliver(cur, domain)
				if errors.Is(err, errDeferred) {
					s.postpone(domain, 5*s.deps.Options.RetryMin)
					return
				}
				s.release(domain, err != nil)
				if err != nil && a.ctx.Err() == nil {
					logger.Debugf("federation: delivery to %s waits: %v", domain, err)
					s.noteError(domain, err, true)
				}
			}()
		}
	}
}

var errDeferred = errors.New("waiting for a file to be processed")

// deliver sends domain's queue in order until it is empty or something has to wait.
func (s *Service) deliver(a *active, domain string) error {
	for a.ctx.Err() == nil && s.isLeader() {
		cur := s.current()
		if cur == nil {
			return nil
		}
		items, err := s.deps.Store.FederationOutbox(domain, maxBatchEvents)
		if err != nil || len(items) == 0 {
			return err
		}
		if _, err := s.permitted(cur, domain); err != nil {
			if errors.Is(err, ErrPaused) {
				return err // waits until resumed
			}
			s.failQueue(domain, err.Error())
			return nil
		}
		if time.Since(items[0].QueuedAt) > maxQueueAge {
			if err := s.finish(items[0], "expired"); err != nil {
				return err
			}
			continue
		}
		p, err := s.peer(a.ctx, cur, domain, false)
		if errors.Is(err, errPeerDisabled) {
			// First contact: the peer has federation off. Final, like a 403 not_allowed.
			s.failQueue(domain, errPeerDisabled.Error())
			return nil
		}
		if err != nil {
			return err
		}
		batch, sent, err := s.buildBatch(cur, p, items)
		if err != nil {
			return err
		}
		if len(batch.Events) == 0 {
			continue
		}
		if err := s.send(a.ctx, cur, p, batch, sent); err != nil {
			return err
		}
	}
	return nil
}

// buildBatch turns the head of the queue into events. Events are built now, from what the database says now: a
// message deleted since it was queued is never sent. A message with a file travels alone.
func (s *Service) buildBatch(a *active, p *store.FederationPeer, items []*store.FederationOutboxItem) (eventsRequest, []*store.FederationOutboxItem, error) {
	var req eventsRequest
	var sent []*store.FederationOutboxItem
	size := 0
	for _, it := range items {
		ev, failure, err := s.buildEvent(a, p, it)
		switch {
		case errors.Is(err, errDeferred) && len(sent) > 0:
			return req, sent, nil
		case err != nil:
			return req, nil, err
		case ev == nil:
			// Events ahead of this one go first, so that results stay in order.
			if len(sent) > 0 {
				return req, sent, nil
			}
			if err := s.finish(it, failure); err != nil {
				return req, nil, err
			}
			continue
		}
		n := len(ev.Message.Ciphertext)
		if ev.File != nil {
			n += len(ev.File.ThumbCipher)
		}
		if len(sent) > 0 && (ev.File != nil || size+n > maxBatchBytes) {
			return req, sent, nil
		}
		req.Events = append(req.Events, *ev)
		sent = append(sent, it)
		size += n
		if ev.File != nil {
			break
		}
	}
	return req, sent, nil
}

// buildEvent builds the event for one queued item. A nil event with no error means there is nothing to send: the item
// is finished, with failure saying why it could not be sent (empty when it simply no longer applies).
func (s *Service) buildEvent(a *active, p *store.FederationPeer, it *store.FederationOutboxItem) (*wireEvent, string, error) {
	// A close travels by the item alone: the home may have dropped the peer, or deleted the channel, by the time
	// the event is delivered, and the peer must still hear that its mirror is over.
	if it.Type == store.FedChannelClose {
		recipient := s.recipientOf(p, it)
		if recipient == nil {
			return nil, "unknown_recipient", nil
		}
		from := wireUser{ID: "closed", Username: "closed"}
		if u, err := s.deps.Store.GetUser(it.SenderID); err == nil && !u.IsRemote() && ValidAddressName(u.Username) {
			from = s.localProfile(u)
		}
		return &wireEvent{ID: it.ID, Type: it.Type, Conversation: it.ChannelID, From: from, To: recipient.RemoteID}, "", nil
	}

	ch, err := s.deps.Store.GetChannel(it.ChannelID)
	if errors.Is(err, db.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	if it.Type == store.FedChannelLeave {
		u, err := s.deps.Store.GetUser(it.SenderID)
		if err != nil || u.IsRemote() || !ValidAddressName(u.Username) || ch.FedDomain != p.Domain {
			return nil, "", nil
		}
		return &wireEvent{ID: it.ID, Type: it.Type, Conversation: ch.FedConv(), From: s.localProfile(u)}, "", nil
	}
	// A delete by the home of a channel stands by itself: the message is gone and its author may be too.
	if it.Type == store.FedMessageDelete && ch.IsFedHome() {
		if !slices.Contains(ch.FedTargets(), p.Domain) {
			return nil, "", nil
		}
		return &wireEvent{ID: it.ID, Type: it.Type, Conversation: ch.FedConv(),
			From: wireUser{ID: "home", Username: "home"}, Message: wireMessage{ID: it.MessageID}}, "", nil
	}
	if !ch.IsFederated() || !slices.Contains(ch.FedTargets(), p.Domain) {
		return nil, "", nil
	}
	sender, err := s.deps.Store.GetUser(it.SenderID)
	if err != nil || sender.IsSystem || sender.IsBot() || sender.Status == "deleted" {
		return nil, "unknown_sender", nil
	}
	from := s.profileOf(sender)
	if !sender.IsRemote() && !ValidAddressName(from.Username) {
		if sender.Status != "deleted" {
			return nil, "unsupported_username", nil
		}
		from.Username = "deleted account"
	}
	ev := &wireEvent{ID: it.ID, Type: it.Type, Conversation: ch.FedConv(), From: from, Message: wireMessage{ID: it.MessageID}}

	// The one member the event is for: named on the item for a shared channel, or simply the other side of a DM.
	recipient := s.recipientOf(p, it)
	if it.Type == store.FedChannelInvite {
		if recipient == nil || !s.activeMembers(ch.ID, recipient.ID) {
			return nil, "unknown_recipient", nil
		}
		if ev.Channel, err = s.wireChannel(a, ch, it.SenderID); err != nil {
			return nil, "", err
		}
		key, kerr := s.deps.Store.DecryptChannelKey(ch, s.deps.KEK)
		if kerr != nil {
			return nil, "", kerr
		}
		if ev.Key, err = wrapKey(p.BoxKey, key, wrapAAD(a.settings.Domain, p.Domain, ch.FedConv())); err != nil {
			return nil, "", err
		}
		ev.To = recipient.RemoteID
		return ev, "", nil
	}

	members, err := s.deps.Store.GetChannelMembers(ch.ID)
	if err != nil {
		return nil, "", err
	}
	isMember := func(id string) bool {
		return slices.ContainsFunc(members, func(m *models.UserChannel) bool {
			return m.UserID == id && m.Status == models.StatusActive
		})
	}
	// Only what a current member wrote crosses.
	if !isMember(sender.ID) {
		return nil, "unknown_recipient", nil
	}
	// A shared channel's messages are for the server as a whole, so they name no one. A direct message names the
	// other side.
	if !ch.IsFedHome() && !ch.IsFedMirror() {
		if recipient == nil {
			// Older direct-message items name no one: the conversation's other side is the recipient.
			for _, m := range members {
				u, err := s.deps.Store.GetUser(m.UserID)
				if err == nil && u.IsRemote() && u.Domain == p.Domain {
					recipient = u
					break
				}
			}
		}
		if recipient == nil || !isMember(recipient.ID) {
			return nil, "unknown_recipient", nil
		}
		ev.To = recipient.RemoteID
	}
	if it.Type == store.FedMessageDelete {
		return ev, "", nil
	}
	msg, err := s.deps.Store.GetMessage(ch.ID, it.MessageID)
	if errors.Is(err, db.ErrNotFound) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", err
	}
	if msg.SenderID != sender.ID {
		return nil, "unknown_sender", nil
	}
	ev.Message = wireMessage{
		ID: msg.ID, Type: msg.Type, Ciphertext: msg.Ciphertext, Nonce: msg.Nonce, Compression: msg.Compression,
		ReplyToID: msg.ReplyToID, SentAt: msg.SentAt, EditedAt: msg.EditedAt,
	}
	key, err := s.deps.Store.DecryptChannelKey(ch, s.deps.KEK)
	if err != nil {
		return nil, "", err
	}
	if it.Type == store.FedMessageCreate {
		// Every message carries the key, so whichever one arrives first opens the conversation. It is wrapped now,
		// for the key pinned now.
		if ev.Key, err = wrapKey(p.BoxKey, key, wrapAAD(a.settings.Domain, p.Domain, ch.FedConv())); err != nil {
			return nil, "", err
		}
		if id := s.deps.Store.MessageFileID(key, msg); id != "" {
			f, err := s.deps.Store.GetFile(id)
			if err == nil && f.ChannelID == ch.ID && f.OwnerID == sender.ID {
				if f.ProcessingStatus == "processing" {
					return nil, "", errDeferred
				}
				// The file is only served once its message is known to carry it.
				if f.MessageID == "" {
					s.deps.Store.LinkMessageFile(key, msg)
				}
				ev.File = &wireFile{ID: f.ID, Size: f.SizeBytes, URL: a.fileURL(f.ID, ch.FedConv(), p.Domain, s.deps.Options.Now()), DurationSec: f.DurationSec}
				if len(f.ThumbCipher) <= maxThumbBytes {
					ev.File.ThumbCipher, ev.File.ThumbNonce = f.ThumbCipher, f.ThumbNonce
				}
			}
		}
	}
	return ev, "", nil
}

// recipientOf resolves the member an outbox item is for: the one named on the item, or (older direct-message
// items) the peer's one member of the conversation, resolved by the caller's member scan.
func (s *Service) recipientOf(p *store.FederationPeer, it *store.FederationOutboxItem) *models.User {
	if it.RecipientID == "" {
		return nil
	}
	u, err := s.deps.Store.GetUser(it.RecipientID)
	if err != nil || !u.IsRemote() || u.Domain != p.Domain {
		return nil
	}
	return u
}

// send delivers one batch and records what the peer said about each event. Events it did not accept for good stay
// queued, in order.
func (s *Service) send(ctx context.Context, a *active, p *store.FederationPeer, batch eventsRequest, items []*store.FederationOutboxItem) error {
	body, err := json.Marshal(batch)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 6*time.Minute) // the receiver fetches files before it answers
	defer cancel()
	res, err := s.call(ctx, a, p, http.MethodPost, "/fed/v1/events", body)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge:
		// The peer will never take this batch; keeping it would block everything behind it.
		for _, it := range items {
			if err := s.finish(it, "refused"); err != nil {
				return err
			}
		}
		return nil
	case http.StatusForbidden, http.StatusNotFound:
		// The peer's own words decide: an explicit "this server does not allow you" is final, anything else
		// (paused, key change pending) may pass, so it is retried like any other failure.
		reason := peerReason(res.Body)
		if permanentAnswer(res.StatusCode, reason) {
			s.failQueue(p.Domain, "peer_"+reason)
			return nil
		}
		return fmt.Errorf("the peer answered %d", res.StatusCode)
	case http.StatusUnauthorized:
		// Perhaps the peer changed its key: read its document again before the next try.
		if _, err := s.peer(ctx, a, p.Domain, true); err != nil {
			return err
		}
		return fmt.Errorf("the peer answered %d", res.StatusCode)
	default:
		return fmt.Errorf("the peer answered %d", res.StatusCode)
	}
	var out eventsResponse
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out); err != nil {
		return fmt.Errorf("unreadable answer from the peer: %w", err)
	}
	s.contacted(p)
	for i, it := range items {
		if i >= len(out.Results) || out.Results[i].ID != it.ID {
			return errors.New("the peer's answer does not match the batch")
		}
		switch r := out.Results[i]; r.Status {
		case resultOK:
			err = s.finish(it, "")
		case resultRejected:
			if it.Type == store.FedChannelInvite {
				s.invitationRefused(it, safeReason(r.Reason))
			}
			err = s.finish(it, safeReason(r.Reason))
		default:
			if r.Reason == "bad_key" {
				// The key was wrapped for an old key of the peer.
				if _, perr := s.peer(ctx, a, p.Domain, true); perr != nil {
					return perr
				}
			}
			return fmt.Errorf("the peer asked to retry (%s)", safeReason(r.Reason))
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// peerReason reads the short reason code of a peer's error answer; it is empty when there is none.
func peerReason(body io.Reader) string {
	var e struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 4<<10)).Decode(&e); err != nil {
		return ""
	}
	if r := safeReason(e.Error); r != "refused" || e.Error == "refused" {
		return r
	}
	return ""
}

// permanentAnswer reports whether an answer means the peer will not take events from this server at all: a 403 that
// says it does not allow this domain (not_allowed) or has dropped it (peer_removed), or a 404 that says its federation
// is off (federation_disabled). Nothing else is final: a paused peer or a pending key change can be resolved by an
// administrator, and a bare 404 (a proxy's, or an older server's) carries no reason, so it keeps being retried.
func permanentAnswer(status int, reason string) bool {
	switch status {
	case http.StatusForbidden:
		return reason == ErrNotAllowed.Error() || reason == ErrRemoved.Error()
	case http.StatusNotFound:
		return reason == ErrDisabled.Error()
	}
	return false
}

// safeReason keeps only a short code from what a peer answered.
func safeReason(s string) string {
	if len(s) == 0 || len(s) > 32 {
		return "refused"
	}
	for _, r := range s {
		if (r < 'a' || r > 'z') && r != '_' {
			return "refused"
		}
	}
	return s
}
