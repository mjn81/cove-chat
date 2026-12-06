package federation

import (
	"context"
	"errors"
	"slices"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"cove/backend/internal/retention"
	"cove/backend/internal/store"
)

// Federated group channels. The server whose member created the channel is its **home**: it keeps the membership,
// the roles, the channel key and the retention. A peer holds a **mirror** for each of its members: same visible
// name, its member plus its view of the home side, and no say in anything. Every post travels client → its own
// server → (outbox) → home, which stores it, hands it to its local members and forwards it to each other remote
// member's server. This file is the home side; what arrives is applied in inbound.go.

// maxRosterMembers bounds how many members one channel invite describes.
const maxRosterMembers = 200

// maxChannelDescRunes bounds the description a mirror copies from the home.
const maxChannelDescRunes = 500

// maxMirrorsPerMember bounds how many mirrored channels one member of one peer may hold.
const maxMirrorsPerMember = 50

// InviteToChannel makes a user of another server a member of a channel of this server. This server stays the
// channel's home: the peer is sent an invitation that carries the channel key wrapped for it, and its server
// makes a mirror of the channel for that member. Nothing here waits on the peer: the invitation waits in the
// outbox like everything else.
func (s *Service) InviteToChannel(ctx context.Context, actor *models.User, ch *models.Channel, remote *models.User) error {
	a := s.current()
	if a == nil {
		return ErrDisabled
	}
	if !remote.IsRemote() || remote.IsVouched() || actor == nil || actor.IsRemote() || actor.IsBot() {
		return ErrBadAddress
	}
	if remote.Domain == a.settings.Domain {
		return ErrOwnDomain
	}
	if ch.IsSaved() || ch.IsDM(0) || ch.IsFedMirror() || ch.FedDomain != "" {
		return ErrBadAddress // direct messages and mirrors never take another member
	}
	// A peer that cannot be reached right now is fine as long as its keys are known: the invitation waits.
	if _, err := s.peer(ctx, a, remote.Domain, false); err != nil {
		return err
	}
	uc, err := s.deps.Store.GetUserChannel(actor.ID, ch.ID)
	if err != nil || uc.Status != models.StatusActive || uc.Role < models.RoleAdmin {
		return ErrNotAllowed
	}
	if uc, err := s.deps.Store.GetUserChannel(remote.ID, ch.ID); err == nil && uc.Status == models.StatusActive {
		return nil // already a member (or an invitation that is still on its way)
	}
	if installs, err := s.deps.Store.ListChannelInstalls(ch.ID); err != nil {
		return err
	} else if len(installs) > 0 {
		return ErrChannelHasBots // a bot would read what the people of the other server write
	}
	if err := s.deps.Store.AddMemberToChannel(ch.ID, remote.ID, models.RoleMember); err != nil {
		return err
	}
	// Read the channel again: the membership above may have been the first share.
	ch, err = s.deps.Store.GetChannel(ch.ID)
	if err != nil {
		return err
	}
	first := !ch.IsFedHome()
	ch.AddFedDomain(remote.Domain)
	if err := s.deps.Store.UpdateChannel(ch); err != nil {
		return err
	}
	if err := s.queueControl(store.FedChannelInvite, ch, remote, actor.ID); err != nil {
		return err
	}
	s.audit(actor, "federation.channel_shared", remote.Domain+" channel="+ch.ID)
	// The channel's roster changed: every mirror already out there learns the new member, so their posts are
	// known to be one of the channel's.
	for _, u := range s.remoteMembers(ch, ch.FedDomains...) {
		if u.ID != remote.ID {
			_ = s.queueControl(store.FedChannelInvite, ch, u, actor.ID)
		}
	}
	if first {
		s.deps.Hub.PublishChannelEvent(ch.ID, "channel_update", map[string]any{
			"channel_id": ch.ID, "type": "settings_updated", "shared_with": ch.FedDomains,
		})
	}
	return nil
}

// RemoveRemoteMember takes one member of another server out of a home channel (they left, or were kicked). Their
// server is told to close that member's mirror; when nobody of that server is left, the channel stops being
// shared with it.
func (s *Service) RemoveRemoteMember(ch *models.Channel, remote *models.User) {
	if s.current() == nil || ch == nil || !ch.IsFedHome() || !remote.IsRemote() {
		return
	}
	if err := s.queueControl(store.FedChannelClose, ch, remote, ch.CreatorID); err != nil {
		return
	}
	s.unshareIfGone(ch, remote.Domain)
	s.RefreshChannel(ch) // the other mirrors drop them from their view
}

// leave takes a member of another server out of a home channel at their own request, or because their server
// refused the invitation, and tells everyone concerned.
func (s *Service) leave(ch *models.Channel, remote *models.User) error {
	if err := s.deps.Store.RemoveMemberFromChannel(ch.ID, remote.ID, models.StatusLeft); err != nil {
		return err
	}
	s.deps.Hub.PublishChannelEvent(ch.ID, "channel_update", map[string]any{
		"channel_id": ch.ID, "user_id": remote.ID, "type": "member_left",
	})
	return nil
}

// invitationRefused undoes a membership the other server would not accept.
func (s *Service) invitationRefused(it *store.FederationOutboxItem, reason string) {
	ch, err := s.deps.Store.GetChannel(it.ChannelID)
	if err != nil || !ch.IsFedHome() || !s.activeMembers(ch.ID, it.RecipientID) {
		return
	}
	remote, err := s.deps.Store.GetUser(it.RecipientID)
	if err != nil || !remote.IsRemote() {
		return
	}
	if err := s.leave(ch, remote); err != nil {
		logger.Warnf("federation: could not remove a refused member from %s: %v", ch.ID, err)
		return
	}
	s.audit(nil, "federation.invite_refused", remote.Domain+" channel="+ch.ID+" "+reason)
	// Whoever manages the channel is told, so the invitation does not just disappear.
	s.deps.Hub.PublishChannelEvent(ch.ID, "channel_update", map[string]any{
		"channel_id": ch.ID, "type": "invite_refused", "address": remote.Username + "@" + remote.Domain,
	})
	s.unshareIfGone(ch, remote.Domain)
	s.RefreshChannel(ch)
}

// unshareIfGone stops treating ch as shared with domain once nobody of that server is in it.
func (s *Service) unshareIfGone(ch *models.Channel, domain string) {
	if s.stillShared(ch, domain) {
		return
	}
	ch.DropFedDomain(domain)
	if err := s.deps.Store.UpdateChannel(ch); err != nil {
		logger.Warnf("federation: could not update channel %s: %v", ch.ID, err)
		return
	}
	s.audit(nil, "federation.channel_unshared", domain+" channel="+ch.ID)
}

// LeaveMirror tells the home of a mirrored channel that a member of this server left it. The caller removes the
// membership here; the notice waits in the outbox like everything else.
func (s *Service) LeaveMirror(ch *models.Channel, userID string) {
	if s == nil || s.current() == nil || !ch.IsFedMirror() {
		return
	}
	if err := s.deps.Store.EnqueueFederationEvent(&store.FederationOutboxItem{
		Domain: ch.FedDomain, Type: store.FedChannelLeave, ChannelID: ch.ID, SenderID: userID,
	}); err != nil {
		logger.Warnf("federation: could not queue a leave for %s: %v", ch.FedDomain, err)
		return
	}
	s.poke(ch.FedDomain)
}

// CloseChannel tells every peer with a member in ch that the channel is over, before the home deletes it. The
// mirrors become the members' own copies, kept or removed as their server's "delete for you" rules say.
func (s *Service) CloseChannel(ch *models.Channel) {
	if s.current() == nil || ch == nil || !ch.IsFedHome() {
		return
	}
	for _, u := range s.remoteMembers(ch, ch.FedDomains...) {
		_ = s.queueControl(store.FedChannelClose, ch, u, ch.CreatorID)
	}
}

// RefreshChannel sends the channel's details and roster to every remote member again, after a change the mirrors
// should copy: its name, its description or how long it keeps its messages. An invitation applied again is
// harmless, so this is all it takes.
func (s *Service) RefreshChannel(ch *models.Channel) {
	if s.current() == nil || ch == nil || !ch.IsFedHome() {
		return
	}
	for _, u := range s.remoteMembers(ch, ch.FedDomains...) {
		_ = s.queueControl(store.FedChannelInvite, ch, u, ch.CreatorID)
	}
}

// PurgeDeleted passes the messages the retention purger removed from a home channel on to every other server
// that holds a mirror of it, whoever wrote them.
func (s *Service) PurgeDeleted(ch *models.Channel, deleted []*models.Message) {
	if s.current() == nil || ch == nil || !ch.IsFedHome() {
		return
	}
	for _, m := range deleted {
		s.Queue(store.FedMessageDelete, ch, m)
	}
}

// stillShared reports whether anyone of domain is still an active member of ch.
func (s *Service) stillShared(ch *models.Channel, domain string) bool {
	members, err := s.deps.Store.GetChannelMembers(ch.ID)
	if err != nil {
		return true // when in doubt, keep talking to the peer
	}
	for _, m := range members {
		if u, err := s.deps.Store.GetUser(m.UserID); err == nil && m.Status == models.StatusActive && u.IsRemote() && u.Domain == domain {
			return true
		}
	}
	return false
}

// queueControl puts a channel.invite or channel.close on its way to one member's server.
func (s *Service) queueControl(kind string, ch *models.Channel, recipient *models.User, actorID string) error {
	if _, err := s.permitted(s.current(), recipient.Domain); err != nil && !errors.Is(err, ErrPaused) {
		return err
	}
	if err := s.deps.Store.EnqueueFederationEvent(&store.FederationOutboxItem{
		Domain: recipient.Domain, Type: kind, ChannelID: ch.ID, SenderID: actorID, RecipientID: recipient.ID,
	}); err != nil {
		logger.Warnf("federation: could not queue a channel event for %s: %v", recipient.Domain, err)
		return err
	}
	s.poke(recipient.Domain)
	return nil
}

// remoteMembers returns the local record of every active member of another server, for the given domains.
func (s *Service) remoteMembers(ch *models.Channel, domains ...string) []*models.User {
	members, err := s.deps.Store.GetChannelMembers(ch.ID)
	if err != nil {
		return nil
	}
	var out []*models.User
	for _, m := range members {
		u, err := s.deps.Store.GetUser(m.UserID)
		if err != nil || !u.IsRemote() || m.Status != models.StatusActive {
			continue
		}
		if slices.Contains(domains, u.Domain) {
			out = append(out, u)
		}
	}
	return out
}

// profileOf is what this server tells a peer about a member: its own users as themselves, the members it holds
// records for as their server named them. A profile the receiver cannot fetch the picture for simply has none.
func (s *Service) profileOf(u *models.User) wireUser {
	if !u.IsRemote() {
		return s.localProfile(u)
	}
	return wireUser{ID: u.RemoteID, Username: u.Username, Domain: u.ShownDomain(), BannerColor: u.BannerColor, CustomMsg: u.CustomMsg}
}

// wireChannel describes a home channel to the peer: its name, who shared it, the home's view of its members and
// how long the home keeps its messages.
func (s *Service) wireChannel(a *active, ch *models.Channel, inviterID string) (*wireChannel, error) {
	members, err := s.deps.Store.GetChannelMembers(ch.ID)
	if err != nil {
		return nil, err
	}
	if len(members) > maxRosterMembers {
		members = members[:maxRosterMembers]
	}
	serverDays := 0
	if s.deps.RetentionDays != nil {
		serverDays = s.deps.RetentionDays()
	}
	wc := &wireChannel{
		Name: ch.Name, Description: ch.Description,
		RetentionDays: retention.Effective(serverDays, ch.RetentionDays),
		Roster:        make([]wireUser, 0, len(members)),
	}
	for _, m := range members {
		u, err := s.deps.Store.GetUser(m.UserID)
		if err != nil || m.Status != models.StatusActive || u.IsBot() || u.IsSystem {
			continue
		}
		if u.ID == inviterID {
			w := s.profileOf(u)
			wc.Inviter = &w
		}
		wc.Roster = append(wc.Roster, s.profileOf(u))
	}
	return wc, nil
}

// rosterOf checks the member list a peer sent with a channel invitation.
func rosterOf(wc *wireChannel) ([]wireUser, error) {
	if wc == nil || wc.Name == "" || len(wc.Name) > 300 || len(wc.Roster) > maxRosterMembers {
		return nil, errInvalidProfile
	}
	wc.Description = cleanText(wc.Description, maxChannelDescRunes)
	seen := make(map[string]bool, len(wc.Roster))
	for i := range wc.Roster {
		if err := validMember(&wc.Roster[i]); err != nil {
			return nil, err
		}
		who := wc.Roster[i].Domain + "\x00" + wc.Roster[i].ID
		if seen[who] {
			return nil, errInvalidProfile
		}
		seen[who] = true
	}
	if wc.Inviter != nil {
		if err := validProfile("", wc.Inviter); err != nil {
			return nil, err
		}
	}
	return wc.Roster, nil
}
