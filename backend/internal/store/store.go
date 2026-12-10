package store

import (
	"sort"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
	"github.com/google/uuid"
)

var (
	// ErrUsernameTaken is returned by CreateUser when the name is already registered.
	ErrUsernameTaken = errors.New("store: username already exists")
	// ErrInvalidCredentials is returned by AuthenticateUser for an unknown user or a wrong password. Any other error
	// from it is a real failure (database, hashing), not the caller's mistake.
	ErrInvalidCredentials = errors.New("store: invalid credentials")
	// ErrRule marks a request refused by a business rule (blocked, already friends, ...). Its message is written for
	// the user, unlike other store errors which may carry internals.
	ErrRule = errors.New("store: action not allowed")
)

// ruleError is an error whose text is safe to show to users and which matches ErrRule.
type ruleError string

func (e ruleError) Error() string        { return string(e) }
func (e ruleError) Is(target error) bool { return target == ErrRule }

func rule(msg string) error { return ruleError(msg) }

// Store wraps the DB with all Cove repository logic — users, channels,
// messages, presence, and files.
type Store struct {
	db *db.DB
	// messagesSaved counts messages persisted by SaveMessage since the process started (for /metrics).
	messagesSaved atomic.Uint64
	// prefsNotifier tells the user's devices that their chat preferences changed without them asking (a new message
	// brought an archived chat back). Set by the WebSocket hub.
	prefsNotifier atomic.Pointer[func(uc *models.UserChannel)]
	// mentions is the queue of mention counting jobs (see RecordMentions); workers start with the first job.
	mentions mentionQueue
	// blobs removes the stored bytes of files whose message, channel or owner is deleted; see SetBlobDeleter.
	blobs atomic.Pointer[BlobDeleter]
}

// New creates a Store backed by the given DB.
func New(database *db.DB) *Store {
	return &Store{db: database}
}

// ============================================================
//  Users
// ============================================================

// CreateUser hashes the password and persists a new User record.
// Returns ErrConflict if the user ID already exists.
func (s *Store) CreateUser(username, password, domain string) (*models.User, error) {
	// First check if a user with this username already exists
	if existing, _ := s.GetUserByUsername(username); existing != nil {
		return nil, ErrUsernameTaken
	}
	if taken, err := s.UsernameTaken(username, ""); err != nil {
		return nil, fmt.Errorf("store: username check failed: %w", err)
	} else if taken {
		return nil, ErrUsernameTaken
	}

	id := uuid.New().String()
	pwdHash, err := crypto.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("store: password hashing failed: %w", err)
	}
	u := &models.User{
		ID:        id,
		Username:  username,
		PwdHash:   pwdHash,
		Domain:    domain,
		Status:    "offline",
		CreatedAt: time.Now().UTC(),
	}
	if err := s.db.SetUser(u); err != nil {
		return nil, err
	}
	return u, nil
}

// GetUser retrieves a user by ID.
func (s *Store) GetUser(id string) (*models.User, error) {
	return s.db.GetUser(id)
}

// UpdateUserStatus is a helper to only update the active status in DB.
func (s *Store) UpdateUserStatus(userID, status string) error {
	u, err := s.GetUser(userID)
	if err != nil {
		return err
	}
	u.Status = status
	return s.db.SetUser(u)
}

// GetUserByUsername scans all users to find one with a matching username.
// For production scale, add a username→id secondary index.
func (s *Store) GetUserByUsername(username string) (*models.User, error) {
	users, err := s.db.ListUsers()
	if err != nil {
		return nil, err
	}
	for _, u := range users {
		// A remote account is not a local name: it is addressed as name@domain.
		if u.Username == username && !u.IsRemote() {
			return u, nil
		}
	}
	return nil, db.ErrNotFound
}

// AuthenticateUser looks up u by username and verifies the password.
// Returns the user record on success, or an error.
func (s *Store) AuthenticateUser(username, password string) (*models.User, error) {
	u, err := s.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			// Same Argon2id cost as a wrong password, so response time does not reveal which usernames exist.
			crypto.BurnPasswordVerify(password)
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("store: look up user: %w", err)
	}
	if u.IsRemote() {
		// A user of another server never signs in here.
		crypto.BurnPasswordVerify(password)
		return nil, ErrInvalidCredentials
	}
	if u.IsBot() {
		// Bots have no password; they sign in with a bot token only. Same cost and answer as a wrong password.
		crypto.BurnPasswordVerify(password)
		return nil, ErrInvalidCredentials
	}
	ok, err := crypto.VerifyPassword(password, u.PwdHash)
	if err != nil {
		return nil, fmt.Errorf("store: password verification error: %w", err)
	}
	if !ok {
		return nil, ErrInvalidCredentials
	}
	return u, nil
}

// SearchUsers performs a prefix or contains match on Usernames.
// Returns an array of safe user records (passwords stripped).
func (s *Store) SearchUsers(query string) ([]*models.User, error) {
	users, err := s.db.ListUsers()
	if err != nil {
		return nil, err
	}
	var matched []*models.User
	q := FoldSearch(query)
	for _, u := range users {
		if u.Status != "deleted" && !u.IsSystem && !u.IsRemote() && strings.Contains(FoldSearch(u.Username), q) {
			safeUser := &models.User{
				ID:        u.ID,
				Username:  u.Username,
				Domain:    u.Domain,
				Status:    u.Status,
				AvatarID:  u.AvatarID,
				CustomMsg: u.CustomMsg,
				Kind:      u.Kind,
			}
			matched = append(matched, safeUser)
		}
	}
	return matched, nil
}

// DeleteUser fully anonymizes a user. We remove them from group channels
// so they don't clutter member lists, but we keep them in DMs so that
// the other participant can still see the conversation history.
func (s *Store) DeleteUser(userID string) error {
	// 1. Remove from Group Channels (keep DMs)
	channels, err := s.ListUserChannels(userID)
	if err != nil {
		logger.Warnf("store: DeleteUser(%s): failed to list channels, group memberships may be left behind: %v", userID, err)
	} else {
		for _, ch := range channels {
			members, merr := s.GetChannelMembers(ch.ID)
			if merr != nil {
				logger.Warnf("store: DeleteUser(%s): failed to load members of channel %s: %v", userID, ch.ID, merr)
				continue
			}
			if ch.IsSaved() {
				// Private to the deleted account: nobody else can ever read it.
				if derr := s.DeleteChannel(ch.ID); derr != nil {
					logger.Warnf("store: DeleteUser(%s): failed to delete saved messages %s: %v", userID, ch.ID, derr)
				}
				continue
			}
			if !ch.IsDM(len(members)) {
				if rerr := s.RemoveMemberFromChannel(ch.ID, userID, models.StatusLeft); rerr != nil {
					logger.Warnf("store: DeleteUser(%s): failed to remove membership in channel %s: %v", userID, ch.ID, rerr)
				}
			}
		}
	}

	// 1b. Messages they scheduled must not be sent from a deleted account
	if err := s.db.DeleteUserScheduled(userID); err != nil {
		logger.Warnf("store: DeleteUser(%s): failed to remove scheduled messages: %v", userID, err)
	}

	// 1c. Their saved drafts
	if err := s.db.DeleteUserDrafts(userID); err != nil {
		logger.Warnf("store: DeleteUser(%s): failed to remove drafts: %v", userID, err)
	}

	// 2. Clear presence
	if err := s.db.DeletePresence(userID); err != nil {
		logger.Warnf("store: DeleteUser(%s): failed to clear presence: %v", userID, err)
	}

	// 3. Anonymize user record
	u, err := s.db.GetUser(userID)
	if err != nil {
		return fmt.Errorf("store: DeleteUser(%s): failed to load user record for anonymization: %w", userID, err)
	}
	for _, id := range append([]string{u.AvatarID}, u.AvatarIDs...) {
		if f, err := s.db.GetFile(id); err == nil && f.OwnerID == userID && f.ChannelID == "" {
			s.dropFile(f) // a profile picture is nobody else's file
		}
	}
	u.AvatarIDs = nil
	u.Username = "Deleted Account"
	u.Status = "deleted"
	u.PwdHash = nil
	u.AvatarID = ""
	u.CustomMsg = ""
	u.PublicKey = nil
	if err := s.db.SetUser(u); err != nil {
		return fmt.Errorf("store: DeleteUser(%s): failed to persist anonymized user record: %w", userID, err)
	}
	return nil
}

// UpdateUser updates a user record in the DB.
func (s *Store) UpdateUser(u *models.User) error {
	return s.db.SetUser(u)
}

// ============================================================
//  Channels
// ============================================================

// CreateChannel creates a new channel (DM or group), generates its AES-256
// channel key, and writes the junction index entries for all initial members.
func (s *Store) CreateChannel(name, creatorID string, isPrivate bool, memberIDs []string, kek []byte) (*models.Channel, error) {
	// Generate a fresh AES-256 key for this channel.
	rawKey, err := crypto.GenerateAES256Key()
	if err != nil {
		return nil, fmt.Errorf("store: channel key generation failed: %w", err)
	}
	encKey, err := crypto.EncryptAES256GCM(kek, rawKey)
	if err != nil {
		return nil, fmt.Errorf("store: channel key encryption failed: %w", err)
	}

	ch := &models.Channel{
		ID:              uuid.New().String(),
		Name:            name,
		IsPrivate:       isPrivate,
		InviteLink:      newInviteLink(),
		CreatorID:       creatorID,
		AESKeyEncrypted: encKey,
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.db.SetChannel(ch); err != nil {
		return nil, err
	}

	// Create UserChannel associations
	for _, uid := range memberIDs {
		role := models.RoleMember
		if uid == creatorID {
			role = models.RoleOwner
		}

		uc := &models.UserChannel{
			UserID:    uid,
			ChannelID: ch.ID,
			Role:      role,
			Status:    models.StatusActive,
			JoinedAt:  time.Now().UTC(),
		}
		if err := s.db.SetUserChannel(uc); err != nil {
			return nil, fmt.Errorf("store: failed to index member %s: %w", uid, err)
		}
	}
	return ch, nil
}

// savedChannelNS namespaces the deterministic IDs of the "Saved Messages" chats.
var savedChannelNS = uuid.MustParse("5a6e6d65-7373-4361-9665-436f76650001")

// SavedChannelID is the ID of the user's "Saved Messages" chat. It is derived from the user ID, so a user has one
// such chat however many requests or servers race to create it.
func SavedChannelID(userID string) string {
	return uuid.NewSHA1(savedChannelNS, []byte("saved:"+userID)).String()
}

// GetOrCreateSavedChannel returns the user's private "Saved Messages" chat, creating it (with its own channel key,
// the user as its only member and owner, pinned to the top of their list) on first use. created reports whether this
// call made it. It is idempotent and safe to call concurrently.
func (s *Store) GetOrCreateSavedChannel(userID string, kek []byte) (ch *models.Channel, prefs []*models.UserChannel, created bool, err error) {
	// The common case (the chat exists) costs two reads and generates no key.
	if existing, gerr := s.db.GetChannel(SavedChannelID(userID)); gerr == nil && existing.IsSaved() {
		if _, uerr := s.db.GetUserChannel(userID, existing.ID); uerr == nil {
			return existing, nil, false, nil
		}
	}
	rawKey, err := crypto.GenerateAES256Key()
	if err != nil {
		return nil, nil, false, fmt.Errorf("store: channel key generation failed: %w", err)
	}
	encKey, err := crypto.EncryptAES256GCM(kek, rawKey)
	if err != nil {
		return nil, nil, false, fmt.Errorf("store: channel key encryption failed: %w", err)
	}
	now := time.Now().UTC()
	return s.db.EnsureSavedChannel(&models.Channel{
		ID:              SavedChannelID(userID),
		Kind:            models.ChannelKindSaved,
		IsPrivate:       true,
		InviteLink:      "", // a saved chat has no invite link
		CreatorID:       userID,
		AESKeyEncrypted: encKey,
		CreatedAt:       now,
	}, now)
}

// GetChannelMembers returns all active members in a channel.
func (s *Store) GetChannelMembers(channelID string) ([]*models.UserChannel, error) {
	return s.db.ListChannelMembers(channelID)
}

// GetUserChannel retrieves the role/status of a user in a channel.
func (s *Store) GetUserChannel(userID, channelID string) (*models.UserChannel, error) {
	return s.db.GetUserChannel(userID, channelID)
}

// GetChannel retrieves a channel by ID.
func (s *Store) GetChannel(id string) (*models.Channel, error) {
	return s.db.GetChannel(id)
}

// newInviteLink returns a fresh unguessable, shortish invite code.
func newInviteLink() string {
	return uuid.New().String()[:12] + uuid.New().String()[24:]
}

// RegenerateInviteLink replaces the channel's invite link with a new random one and persists it,
// so the previous link stops resolving.
func (s *Store) RegenerateInviteLink(ch *models.Channel) error {
	if ch.IsSaved() {
		return rule("store: a saved-messages chat has no invite link")
	}
	ch.InviteLink = newInviteLink()
	return s.db.SetChannel(ch)
}

// GetChannelByInviteLink searches for a channel by its unique invite link.
func (s *Store) GetChannelByInviteLink(link string) (*models.Channel, error) {
	if link == "" {
		return nil, db.ErrNotFound
	}
	channels, err := s.db.ListAllChannels()
	if err != nil {
		return nil, err
	}
	for _, ch := range channels {
		if ch.InviteLink == link && !ch.IsSaved() {
			return ch, nil
		}
	}
	return nil, db.ErrNotFound
}

// AddMemberToChannel adds or reactivates a user in a channel.
func (s *Store) AddMemberToChannel(channelID, userID string, role int) error {
	// Defence in depth: whatever path asks, nobody but its owner is ever a member of a saved-messages chat.
	if ch, cerr := s.db.GetChannel(channelID); cerr == nil && ch.IsSaved() && ch.CreatorID != userID {
		return rule("store: a saved-messages chat has no other members")
	}
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err == nil {
		// Existing record, update status to active
		uc.Status = models.StatusActive
		uc.Role = role
		return s.db.SetUserChannel(uc)
	}

	// New record
	return s.db.SetUserChannel(&models.UserChannel{
		UserID:    userID,
		ChannelID: channelID,
		Role:      role,
		Status:    models.StatusActive,
		JoinedAt:  time.Now().UTC(),
	})
}

// ListUserChannels returns all channels a user belongs to, calculating unread counts for each.
func (s *Store) ListUserChannels(userID string) ([]*models.Channel, error) {
	channels, err := s.db.ListUserChannels(userID)
	if err != nil {
		return nil, err
	}
	var visible []*models.Channel
	for _, ch := range channels {
		uc, _ := s.db.GetUserChannel(userID, ch.ID)

		ch.LastMessageAt = ch.CreatedAt
		if latest, err := s.db.ListMessages(ch.ID, "", 1); err == nil && len(latest) > 0 {
			ch.LastMessageAt = latest[0].SentAt
			ch.LastMessageCiphertext = latest[0].Ciphertext
			ch.LastMessageNonce = latest[0].Nonce
			ch.LastMessageType = latest[0].Type
			ch.LastMessageSenderID = latest[0].SenderID
			ch.LastMessageID = latest[0].ID
		}
		hideClearedLastMessage(ch, uc)

		// If user cleared/deleted this channel (e.g. DM "delete for me"), hide it unless a message arrived after ClearedAt
		if uc != nil && !uc.ClearedAt.IsZero() && !uc.KeepListed {
			if !ch.LastMessageAt.After(uc.ClearedAt) {
				continue
			}
		}

		if count, err := s.db.CountUnreadMessages(userID, ch.ID); err == nil {
			ch.UnreadCount = count
		}

		visible = append(visible, ch)
	}
	return visible, nil
}

// ListUserChannelsPage returns one page of the user's visible channels ordered by channel id, starting after the
// channel id `after` ("" = first page), plus whether more exist. Only the channels of the page are enriched with the
// last message and unread count, so a user with many channels no longer pays for all of them on every request.
func (s *Store) ListUserChannelsPage(userID, after string, limit int) (page []*models.Channel, hasMore bool, err error) {
	listed, hasMore, err := s.ListUserChannelsPageWithMemberships(userID, after, limit)
	for _, l := range listed {
		page = append(page, l.Channel)
	}
	return page, hasMore, err
}

// ListedChannel is a channel of a user's list with the user's own membership in it, which the list already read.
type ListedChannel struct {
	Channel    *models.Channel
	Membership *models.UserChannel
}

// ListUserChannelsPageWithMemberships is ListUserChannelsPage that also hands back each membership, so a caller that
// needs the member's role or preferences does not read the same row again for every channel.
func (s *Store) ListUserChannelsPageWithMemberships(userID, after string, limit int) (page []ListedChannel, hasMore bool, err error) {
	ucs, err := s.db.ListActiveMemberships(userID)
	if err != nil {
		return nil, false, err
	}
	sort.Slice(ucs, func(i, j int) bool { return ucs[i].ChannelID < ucs[j].ChannelID })
	for _, uc := range ucs {
		if uc.ChannelID <= after {
			continue
		}
		ch, gerr := s.db.GetChannel(uc.ChannelID)
		if gerr != nil {
			continue // orphan membership index entry
		}
		s.enrichChannelForUser(ch, uc)
		if !uc.ClearedAt.IsZero() && !uc.KeepListed && !ch.LastMessageAt.After(uc.ClearedAt) {
			continue // cleared DM with nothing newer
		}
		if len(page) == limit {
			return page, true, nil
		}
		page = append(page, ListedChannel{Channel: ch, Membership: uc})
	}
	return page, false, nil
}

// hideClearedLastMessage drops the last-message summary when the user cleared the history after that message, so
// the list does not keep showing a message the chat itself no longer holds. LastMessageAt stays (it decides whether
// a cleared direct message reappears).
func hideClearedLastMessage(ch *models.Channel, uc *models.UserChannel) {
	if uc == nil || uc.ClearedAt.IsZero() || ch.LastMessageAt.After(uc.ClearedAt) {
		return
	}
	ch.LastMessageCiphertext = nil
	ch.LastMessageNonce = nil
	ch.LastMessageType = ""
	ch.LastMessageSenderID = ""
	ch.LastMessageID = ""
}

// enrichChannelForUser fills the per-user derived fields (last message summary, unread count).
func (s *Store) enrichChannelForUser(ch *models.Channel, uc *models.UserChannel) {
	ch.LastMessageAt = ch.CreatedAt
	if latest, err := s.db.ListMessages(ch.ID, "", 1); err == nil && len(latest) > 0 {
		ch.LastMessageAt = latest[0].SentAt
		ch.LastMessageCiphertext = latest[0].Ciphertext
		ch.LastMessageNonce = latest[0].Nonce
		ch.LastMessageType = latest[0].Type
		ch.LastMessageSenderID = latest[0].SenderID
		ch.LastMessageID = latest[0].ID
	}
	hideClearedLastMessage(ch, uc)
	if uc.ClearedAt.IsZero() || ch.LastMessageAt.After(uc.ClearedAt) {
		if count, err := s.db.CountUnreadSince(uc.UserID, ch.ID, uc.LastReadAt); err == nil {
			ch.UnreadCount = count
		}
	}
}

// CountMembersByChannel returns the active member count of every channel in a single index scan.
func (s *Store) CountMembersByChannel() (map[string]int, error) {
	return s.db.CountActiveMembersByChannel()
}

// ClearChannelForUser updates ClearedAt and LastReadAt timestamps for a user's channel membership.
func (s *Store) ClearChannelForUser(userID, channelID string, clearedAt time.Time) error {
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err != nil {
		return err
	}
	uc.ClearedAt = clearedAt
	uc.LastReadAt = clearedAt
	uc.UnreadMentions = 0
	uc.KeepListed = false
	return s.db.SetUserChannel(uc)
}

// ClearHistoryForUser hides the messages before clearedAt for this user only and keeps the conversation in their list.
func (s *Store) ClearHistoryForUser(userID, channelID string, clearedAt time.Time) error {
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err != nil {
		return err
	}
	uc.ClearedAt = clearedAt
	uc.LastReadAt = clearedAt
	uc.UnreadMentions = 0
	uc.KeepListed = true
	return s.db.SetUserChannel(uc)
}

// RelistChannel puts a DM the user removed back into their list (old messages stay hidden by ClearedAt).
func (s *Store) RelistChannel(userID, channelID string) error {
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err != nil {
		return err
	}
	if uc.KeepListed {
		return nil
	}
	uc.KeepListed = true
	return s.db.SetUserChannel(uc)
}

// UpdateChannelRead sets the LastReadAt timestamp to now for this user/channel.
// It also resets the member's unread mention counter and, when that changed it, tells their devices.
func (s *Store) UpdateChannelRead(userID, channelID string) error {
	_, err := s.MarkChannelRead(userID, channelID)
	return err
}

// MarkChannelRead is UpdateChannelRead that also returns the new LastReadAt.
func (s *Store) MarkChannelRead(userID, channelID string) (time.Time, error) {
	at := time.Now().UTC()
	// The reset count comes from the same transaction as the reset: a mention counted between a separate read and
	// the reset would otherwise be wiped without the other devices ever hearing the badge went to zero.
	reset, err := s.db.MarkUserChannelRead(userID, channelID, at)
	if err != nil {
		return time.Time{}, err
	}
	if reset > 0 {
		if notify := s.prefsNotifier.Load(); notify != nil {
			if uc, err := s.db.GetUserChannel(userID, channelID); err == nil {
				(*notify)(uc)
			}
		}
	}
	return at, nil
}

// SeenAudience returns the active members of a chat in which "Seen" receipts are shared (a direct message or a small
// group on this server), or ok=false when the chat has none.
func (s *Store) SeenAudience(channelID string) (members []*models.UserChannel, ok bool) {
	ch, err := s.db.GetChannel(channelID)
	if err != nil {
		return nil, false
	}
	members, err = s.db.ListChannelMembers(channelID)
	if err != nil || !ch.SeenEligible(len(members)) {
		return nil, false
	}
	return members, true
}

// ListAllChannels scans and returns all channels in the DB.
func (s *Store) ListAllChannels() ([]*models.Channel, error) {
	return s.db.ListAllChannels()
}

// UpdateChannel persists changes to a Channel record.
func (s *Store) UpdateChannel(ch *models.Channel) error {
	return s.db.SetChannel(ch)
}

// DeleteChannel removes the channel and all its member associations.
func (s *Store) DeleteChannel(id string) error {
	// 1. Remove all UserChannel associations
	members, err := s.GetChannelMembers(id)
	if err != nil {
		logger.Warnf("store: DeleteChannel(%s): failed to list members, some UserChannel records may be left behind: %v", id, err)
	} else {
		for _, m := range members {
			if derr := s.db.DeleteUserChannel(m.UserID, id); derr != nil {
				logger.Warnf("store: DeleteChannel(%s): failed to remove membership for user %s: %v", id, m.UserID, derr)
			}
			if _, derr := s.db.DeleteDraft(m.UserID, id); derr != nil {
				logger.Warnf("store: DeleteChannel(%s): failed to remove draft of user %s: %v", id, m.UserID, derr)
			}
		}
	}

	// 1b. Bot installs, channel commands and keyboards of the channel
	if installs, ierr := s.ListChannelInstalls(id); ierr == nil {
		for _, in := range installs {
			if rerr := s.RemoveBotFromChannel(id, in.BotID); rerr != nil {
				logger.Warnf("store: DeleteChannel(%s): failed to remove bot install of %s: %v", id, in.BotID, rerr)
			}
		}
	}

	// 2. Delete all messages, and the files they carried
	s.dropChannelFiles(id)
	if err := s.db.DeleteChannelMessages(id); err != nil {
		logger.Warnf("store: DeleteChannel(%s): failed to delete messages: %v", id, err)
	}

	// 3. Delete the channel record
	return s.db.DeleteChannel(id)
}

// RemoveMemberFromChannel updates a user's status to kicked, left, or banned.
func (s *Store) RemoveMemberFromChannel(channelID, userID, status string) error {
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err != nil {
		return err
	}
	uc.Status = status
	if err := s.db.SetUserChannel(uc); err != nil {
		return err
	}
	// A draft is for a chat the user can write in: it goes with their membership.
	if _, err := s.db.DeleteDraft(userID, channelID); err != nil {
		logger.Warnf("store: RemoveMemberFromChannel(%s, %s): failed to remove draft: %v", channelID, userID, err)
	}
	return nil
}

// UpdateMemberRole changes a user's role in a channel.
func (s *Store) UpdateMemberRole(channelID, userID string, role int) error {
	uc, err := s.db.GetUserChannel(userID, channelID)
	if err != nil {
		return err
	}
	uc.Role = role
	return s.db.SetUserChannel(uc)
}

// DecryptChannelKey decrypts and returns the raw AES key for a channel.
func (s *Store) DecryptChannelKey(ch *models.Channel, kek []byte) ([]byte, error) {
	return crypto.DecryptAES256GCM(kek, ch.AESKeyEncrypted)
}

// ============================================================
//  Messages
// ============================================================

// SaveMessage persists an encrypted message to BadgerDB.
func (s *Store) SaveMessage(msg *models.Message) error {
	if err := s.db.SetMessage(msg); err != nil {
		return err
	}
	s.messagesSaved.Add(1)
	s.unarchiveOnMessage(msg)
	return nil
}

// MessagesSaved returns how many messages SaveMessage has stored since the process started.
func (s *Store) MessagesSaved() uint64 { return s.messagesSaved.Load() }

// Ping runs a trivial database read, for the readiness probe. A missing key counts as success.
func (s *Store) Ping() error { return s.db.Ping() }

// Driver names the database engine in use: "badger" or "postgres".
func (s *Store) Driver() string { return s.db.Driver() }

// GetMessage retrieves a specific message.
func (s *Store) GetMessage(channelID string, messageID string) (*models.Message, error) {
	return s.db.GetMessage(channelID, messageID)
}

// UpdateMessage persists an existing message with its updated timestamp.
func (s *Store) UpdateMessage(msg *models.Message) error {
	return s.db.SetMessage(msg)
}

// DeleteMessage removes a message from the DB, and the stored file a file, voice or video message carries.
func (s *Store) DeleteMessage(channelID string, messageID string) error {
	s.dropMessageFiles(channelID, messageID)
	return s.db.DeleteMessage(channelID, messageID)
}

// DeleteMessageRecord removes only the message. The retention job uses it: it removes the files itself and counts them.
func (s *Store) DeleteMessageRecord(channelID string, messageID string) error {
	return s.db.DeleteMessage(channelID, messageID)
}

// ListMessages returns recent messages for a channel, newest-first, up to limit.
// If before is provided, it returns messages older than that ID.
func (s *Store) ListMessages(channelID string, before string, limit int) ([]*models.Message, error) {
	return s.db.ListMessages(channelID, before, limit)
}

// ============================================================
//  Presence
// ============================================================

// SetPresence upserts a presence record for a user.
func (s *Store) SetPresence(userID, status string) error {
	return s.db.SetPresence(userID, &models.Presence{
		LastSeen:      time.Now().UTC(),
		CurrentStatus: status,
	})
}

// GetPresence returns the current presence for a user.
func (s *Store) GetPresence(userID string) (*models.Presence, error) {
	return s.db.GetPresence(userID)
}

// ============================================================
//  Files
// ============================================================

// RegisterFile persists file metadata after a successful upload.
func (s *Store) RegisterFile(ownerID, channelID, mime, storagePath string, size int64, thumbCipher, thumbNonce []byte) (*models.File, error) {
	f := &models.File{
		ID:          uuid.New().String(),
		OwnerID:     ownerID,
		ChannelID:   channelID,
		SizeBytes:   size,
		MIMEType:    mime,
		StoragePath: storagePath,
		ThumbCipher: thumbCipher,
		ThumbNonce:  thumbNonce,
		UploadedAt:  time.Now().UTC(),
	}
	if err := s.db.SetFile(f); err != nil {
		return nil, err
	}
	return f, nil
}

// ============================================================
//  Relationships (Friend / Block / Request)
// ============================================================

// GetRelationship returns the relationship from fromID to toID.
func (s *Store) GetRelationship(fromID, toID string) (*models.Relationship, error) {
	rel, err := s.db.GetRelationship(fromID, toID)
	if err != nil {
		return &models.Relationship{
			FromUserID: fromID,
			ToUserID:   toID,
			Type:       models.RelNone,
		}, nil
	}
	return rel, nil
}

// BlockUser blocks targetID for actorID. Removes mutual friendships and pending requests.
func (s *Store) BlockUser(actorID, targetID string) error {
	if actorID == targetID {
		return rule("cannot block yourself")
	}
	now := time.Now().UTC()

	// Clean up any existing friendship or pending request between the two
	_ = s.db.DeleteRelationship(targetID, actorID)
	_ = s.db.DeleteRelationshipInbox(actorID, targetID)
	_ = s.db.DeleteRelationshipInbox(targetID, actorID)

	rel := &models.Relationship{
		FromUserID: actorID,
		ToUserID:   targetID,
		Type:       models.RelBlocked,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	return s.db.SetRelationship(rel)
}

// UnblockUser removes the block record.
func (s *Store) UnblockUser(actorID, targetID string) error {
	rel, err := s.db.GetRelationship(actorID, targetID)
	if err != nil || rel.Type != models.RelBlocked {
		return rule("user is not blocked")
	}
	return s.db.DeleteRelationship(actorID, targetID)
}

// SendFriendRequest sends a friend request from actorID to targetID.
// If targetID already sent a request to actorID, auto-accepts and establishes friendship.
func (s *Store) SendFriendRequest(actorID, targetID string) error {
	if actorID == targetID {
		return rule("cannot friend yourself")
	}
	target, err := s.GetUser(targetID)
	if err != nil {
		return rule("target user not found")
	}
	if target.IsSystem {
		return rule("this account does not accept friend requests")
	}
	if target.FriendRequestPermission == "nobody" {
		return rule("user does not accept friend requests")
	}
	if s.IsBlocked(targetID, actorID) {
		return rule("cannot send friend request to this user")
	}

	existing, err := s.db.GetRelationship(actorID, targetID)
	if err == nil {
		if existing.Type == models.RelFriend {
			return rule("already friends")
		}
		if existing.Type == models.RelRequested {
			return rule("friend request already sent")
		}
		if existing.Type == models.RelBlocked {
			return rule("you have blocked this user")
		}
	}

	// Check if target already sent a request to actor
	reverse, err := s.db.GetRelationship(targetID, actorID)
	if err == nil && reverse.Type == models.RelRequested {
		return s.AcceptFriendRequest(actorID, targetID)
	}

	now := time.Now().UTC()
	rel := &models.Relationship{
		FromUserID: actorID,
		ToUserID:   targetID,
		Type:       models.RelRequested,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.db.SetRelationship(rel); err != nil {
		return err
	}
	return s.db.SetRelationshipInbox(rel)
}

// AcceptFriendRequest accepts an incoming friend request from targetID.
func (s *Store) AcceptFriendRequest(actorID, targetID string) error {
	req, err := s.db.GetRelationship(targetID, actorID)
	if err != nil || req.Type != models.RelRequested {
		return rule("no pending friend request from this user")
	}
	now := time.Now().UTC()
	rel1 := &models.Relationship{
		FromUserID: targetID,
		ToUserID:   actorID,
		Type:       models.RelFriend,
		CreatedAt:  req.CreatedAt,
		UpdatedAt:  now,
	}
	rel2 := &models.Relationship{
		FromUserID: actorID,
		ToUserID:   targetID,
		Type:       models.RelFriend,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.db.SetRelationship(rel1); err != nil {
		return err
	}
	if err := s.db.SetRelationship(rel2); err != nil {
		return err
	}
	return s.db.DeleteRelationshipInbox(actorID, targetID)
}

// DeclineFriendRequest declines an incoming friend request from targetID.
func (s *Store) DeclineFriendRequest(actorID, targetID string) error {
	_ = s.db.DeleteRelationship(targetID, actorID)
	return s.db.DeleteRelationshipInbox(actorID, targetID)
}

// CancelFriendRequest cancels an outgoing friend request to targetID.
func (s *Store) CancelFriendRequest(actorID, targetID string) error {
	_ = s.db.DeleteRelationship(actorID, targetID)
	return s.db.DeleteRelationshipInbox(targetID, actorID)
}

// RemoveFriend unfriends targetID for actorID bidirectionally.
func (s *Store) RemoveFriend(actorID, targetID string) error {
	_ = s.db.DeleteRelationship(actorID, targetID)
	return s.db.DeleteRelationship(targetID, actorID)
}

// ListRelationships returns all outgoing relationships for a user.
func (s *Store) ListRelationships(userID string) ([]*models.Relationship, error) {
	return s.db.ListRelationshipsByUser(userID)
}

// ListIncomingRequests returns all pending incoming requests for a user.
func (s *Store) ListIncomingRequests(userID string) ([]*models.Relationship, error) {
	return s.db.ListIncomingRequests(userID)
}

// IsBlocked checks if targetUserID is blocked by byUserID.
func (s *Store) IsBlocked(byUserID, targetUserID string) bool {
	rel, err := s.db.GetRelationship(byUserID, targetUserID)
	return err == nil && rel.Type == models.RelBlocked
}

// AreFriends checks if two users are friends.
func (s *Store) AreFriends(userA, userB string) bool {
	rel, err := s.db.GetRelationship(userA, userB)
	return err == nil && rel.Type == models.RelFriend
}

// CanAddToChannel validates if actorID can add targetID to a channel.
func (s *Store) CanAddToChannel(actorID, targetID string) (bool, string) {
	if actorID == targetID {
		return true, ""
	}
	if targetID == models.SystemUserID {
		return false, "This account cannot be added to chats"
	}
	if s.IsBlocked(targetID, actorID) {
		return false, "User has blocked you"
	}
	target, err := s.GetUser(targetID)
	if err != nil {
		return false, "User not found"
	}
	if target.IsRemote() {
		return false, "Users of other servers cannot be added to channels"
	}
	pref := target.AllowChannelAdds
	if pref == "" {
		pref = "everyone"
	}
	switch pref {
	case "nobody":
		return false, "User privacy settings prevent being added to channels"
	case "friends":
		if !s.AreFriends(actorID, targetID) {
			return false, "Only friends can add this user to channels"
		}
	}
	return true, ""
}

// CanSendDM validates if senderID can send a direct message to recipientID.
func (s *Store) CanSendDM(senderID, recipientID string) (bool, string) {
	if senderID == recipientID {
		return true, ""
	}
	if recipientID == models.SystemUserID {
		return false, "This account does not accept replies"
	}
	if s.IsBlocked(recipientID, senderID) {
		return false, "User has blocked you"
	}
	recipient, err := s.GetUser(recipientID)
	if err != nil {
		return false, "User not found"
	}
	pref := recipient.DMPermission
	if pref == "" {
		pref = "everyone"
	}
	switch pref {
	case "nobody":
		return false, "User privacy settings do not allow direct messages"
	case "friends":
		if !s.AreFriends(senderID, recipientID) {
			return false, "Only friends can direct message this user"
		}
	}
	return true, ""
}

// ============================================================
//  Per-user chat preferences (mute, pin, archive)
// ============================================================

// SetChannelPrefsNotifier registers the function that is told when a user's chat preferences change on their own
// (see SaveMessage). A nil fn removes it.
func (s *Store) SetChannelPrefsNotifier(fn func(uc *models.UserChannel)) {
	if fn == nil {
		s.prefsNotifier.Store(nil)
		return
	}
	s.prefsNotifier.Store(&fn)
}

// ChannelPrefsPatch is a partial change of one user's preferences for a channel (see db.PrefsPatch).
type ChannelPrefsPatch = db.PrefsPatch

// UpdateChannelPrefs applies a partial change of the user's mute, pin and archive state for a channel and returns
// the resulting membership row. Errors: db.ErrNotFound (not an active member), db.ErrPinLimit, db.ErrPinInvalid.
func (s *Store) UpdateChannelPrefs(userID, channelID string, p ChannelPrefsPatch) (*models.UserChannel, error) {
	return s.db.ApplyChannelPrefs(userID, channelID, p)
}

// ReorderPinnedChats sets the order of the user's pinned chats and returns the rows that changed.
func (s *Store) ReorderPinnedChats(userID string, channelIDs []string) ([]*models.UserChannel, error) {
	return s.db.ReorderPins(userID, channelIDs)
}

// ShouldNotifyChannel reports whether a new message in the channel should raise a notification (desktop popup,
// sound) for the member: not while the chat is muted, unless the message mentions the member by name (pass
// mentionsUser; see ShouldNotifyMention for the @everyone / @here rule). It is the single place the mute rule lives.
func ShouldNotifyChannel(uc *models.UserChannel, mentionsUser bool, now time.Time) bool {
	if uc == nil {
		return true
	}
	if mentionsUser { // a mention by name notifies even in a muted chat
		return true
	}
	return !uc.IsMuted(now)
}

// unarchiveOnMessage brings archived chats back for the members who have not muted the channel (Telegram's
// behaviour) and tells their devices. It never fails the save: the preference is best effort.
func (s *Store) unarchiveOnMessage(msg *models.Message) {
	users, err := s.db.UnarchiveOnMessage(msg.ChannelID, time.Now().UTC())
	if err != nil {
		logger.Warnf("store: unarchive on message in %s: %v", msg.ChannelID, err)
	}
	notify := s.prefsNotifier.Load()
	if notify == nil {
		return
	}
	for _, uid := range users {
		if uc, gerr := s.db.GetUserChannel(uid, msg.ChannelID); gerr == nil {
			(*notify)(uc)
		}
	}
}
