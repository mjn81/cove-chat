package store

import (
	"hash/fnv"
	"sort"
	"sync"
	"time"

	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// Mentions. The author's client sends who a message mentions as plaintext metadata next to the ciphertext (the server
// cannot read the text): member ids plus the @everyone / @here flags. This file validates that metadata and turns it
// into the list of members to notify, and keeps the per-member unread mention counter (see db.AddUnreadMentions).

// MentionMeta is the validated mention metadata of one message.
type MentionMeta struct {
	Mentions []string
	Everyone bool
	Here     bool
}

// CanMentionAll reports whether a sender with this role may use @everyone / @here in a chat with memberCount active
// members: anyone in a direct message or a chat of at most models.MentionAllMaxMembers, only admins and the owner in
// a bigger one.
func CanMentionAll(role, memberCount int) bool {
	return memberCount <= models.MentionAllMaxMembers || role >= models.RoleAdmin
}

// SanitizeMentions validates client-supplied mention metadata against the channel's active members. Ids that are not
// members, the sender's own id and duplicates are dropped, and at most models.MaxMentionsPerMessage ids are kept. The
// everyone and here flags are cleared when the sender may not use them (see CanMentionAll). It never fails: a message
// with bad metadata is still delivered, only without the mentions that did not check out.
func SanitizeMentions(members []*models.UserChannel, senderID string, ids []string, everyone, here bool) MentionMeta {
	role := -1
	isMember := make(map[string]bool, len(members))
	for _, m := range members {
		isMember[m.UserID] = true
		if m.UserID == senderID {
			role = m.Role
		}
	}
	var meta MentionMeta
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if len(meta.Mentions) >= models.MaxMentionsPerMessage {
			break
		}
		if id == senderID || seen[id] || !isMember[id] {
			continue
		}
		seen[id] = true
		meta.Mentions = append(meta.Mentions, id)
	}
	if role >= 0 && CanMentionAll(role, len(members)) {
		meta.Everyone, meta.Here = everyone, here
	}
	return meta
}

// MentionRecipients lists the members a message notifies as mentioned: the ones it names, every member for
// @everyone, and the members for whom online reports true for @here. The sender is never included. The result is
// sorted and has no duplicates.
func MentionRecipients(members []*models.UserChannel, msg *models.Message, online func(userID string) bool) []string {
	named := make(map[string]bool, len(msg.Mentions))
	for _, id := range msg.Mentions {
		named[id] = true
	}
	var out []string
	for _, m := range members {
		if m.UserID == msg.SenderID {
			continue
		}
		switch {
		case msg.MentionEveryone, named[m.UserID]:
			out = append(out, m.UserID)
		case msg.MentionHere && online != nil && online(m.UserID):
			out = append(out, m.UserID)
		}
	}
	sort.Strings(out)
	return out
}

// SanitizeMessageMentions validates the mention metadata of a message for its channel (see SanitizeMentions) using
// the channel's current members, and returns it.
func (s *Store) SanitizeMessageMentions(channelID, senderID string, ids []string, everyone, here bool) MentionMeta {
	if len(ids) == 0 && !everyone && !here {
		return MentionMeta{}
	}
	members, err := s.db.ListChannelMembers(channelID)
	if err != nil {
		logger.Warnf("store: mentions in %s: list members: %v", channelID, err)
		return MentionMeta{}
	}
	return SanitizeMentions(members, senderID, ids, everyone, here)
}

// Counting mentions can mean thousands of row updates and as many device notifications (an @everyone in a big
// channel), so it must not run in the sender's WebSocket read loop. RecordMentions hands the work to a few
// background workers through a bounded queue. When the queue is full it counts synchronously instead of dropping:
// a lost count would be a missed mention, and the only cost is back-pressure on a sender while the server is
// already flooded with mention jobs.
const (
	mentionWorkers    = 4
	mentionQueueDepth = 256
)

type mentionJob struct {
	msg    *models.Message
	online func(userID string) bool
}

type mentionQueue struct {
	once sync.Once
	// jobs has one queue per worker; a channel's jobs always go to the same one, so its counts and the
	// notifications that carry them are applied in the order the messages were sent (a badge never goes backwards).
	jobs []chan mentionJob
	wg   sync.WaitGroup
	// gate, when set (tests only), is called by a worker before it runs a job.
	gate func()
}

func (s *Store) startMentionWorkers() {
	s.mentions.once.Do(func() {
		s.mentions.jobs = make([]chan mentionJob, mentionWorkers)
		for i := range s.mentions.jobs {
			jobs := make(chan mentionJob, mentionQueueDepth/mentionWorkers)
			s.mentions.jobs[i] = jobs
			go func() {
				for j := range jobs {
					if g := s.mentions.gate; g != nil {
						g()
					}
					s.recordMentionsNow(j.msg, j.online)
					s.mentions.wg.Done()
				}
			}()
		}
	})
}

// WaitMentions blocks until every queued mention job has been counted. The server never needs it; tests do.
func (s *Store) WaitMentions() { s.mentions.wg.Wait() }

// RecordMentions counts the new message as an unread mention for each recipient (see MentionRecipients) and tells
// their devices the new count through the preferences notifier, in the background (see above); call it after the
// message was broadcast. A message that mentions nobody costs nothing. Edits do not call it: an edit that adds a
// mention does not notify again.
func (s *Store) RecordMentions(msg *models.Message, online func(userID string) bool) {
	if len(msg.Mentions) == 0 && !msg.MentionEveryone && !msg.MentionHere {
		return
	}
	s.startMentionWorkers()
	s.mentions.wg.Add(1)
	h := fnv.New32a()
	_, _ = h.Write([]byte(msg.ChannelID))
	select {
	case s.mentions.jobs[h.Sum32()%mentionWorkers] <- mentionJob{msg: msg, online: online}:
	default:
		logger.Warnf("store: mention queue full, counting mentions in %s inline", msg.ChannelID)
		s.recordMentionsNow(msg, online)
		s.mentions.wg.Done()
	}
}

func (s *Store) recordMentionsNow(msg *models.Message, online func(userID string) bool) {
	members, err := s.db.ListChannelMembers(msg.ChannelID)
	if err != nil {
		logger.Warnf("store: mentions in %s: list members: %v", msg.ChannelID, err)
		return
	}
	rows, err := s.db.AddUnreadMentions(msg.ChannelID, MentionRecipients(members, msg, online), msg.SentAt)
	if err != nil {
		logger.Warnf("store: mentions in %s: count: %v", msg.ChannelID, err)
	}
	if notify := s.prefsNotifier.Load(); notify != nil {
		for _, uc := range rows {
			(*notify)(uc)
		}
	}
}

// ListMentions returns the ids of the newest messages in the channel that mention the user, newest first, at most
// limit of them. A client asks for as many as its unread mention counter says, which are exactly the unread ones.
func (s *Store) ListMentions(channelID, userID string, limit int) ([]string, error) {
	return s.db.ListMentions(channelID, userID, limit)
}

// MentionKind says how a message mentions a member.
type MentionKind int

const (
	// MentionNone is a message that does not mention the member.
	MentionNone MentionKind = iota
	// MentionDirect names the member.
	MentionDirect
	// MentionAll reaches the member through @everyone or @here.
	MentionAll
)

// MentionKindFor classifies how msg mentions userID; a direct mention wins over @everyone / @here.
func MentionKindFor(msg *models.Message, userID string) MentionKind {
	for _, id := range msg.Mentions {
		if id == userID {
			return MentionDirect
		}
	}
	if msg.MentionEveryone || msg.MentionHere {
		return MentionAll
	}
	return MentionNone
}

// ShouldNotifyMention reports whether a message that mentions the member as kind should raise a notification. A
// direct mention always does, even in a muted chat. @everyone / @here respect the mute unless the member enabled
// "notify for @everyone in muted chats" (notifyAllInMuted).
func ShouldNotifyMention(uc *models.UserChannel, kind MentionKind, notifyAllInMuted bool, now time.Time) bool {
	switch kind {
	case MentionDirect:
		return true
	case MentionAll:
		return notifyAllInMuted || ShouldNotifyChannel(uc, false, now)
	default:
		return ShouldNotifyChannel(uc, false, now)
	}
}
