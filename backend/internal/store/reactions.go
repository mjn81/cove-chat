package store

import (
	"errors"
	"regexp"
	"unicode/utf8"

	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

var (
	// ErrReactionEmoji means the reaction key is neither a unicode emoji nor a known custom emoji.
	ErrReactionEmoji = errors.New("store: invalid reaction emoji")
	// ErrReactionLimit is the database's limit error, re-exported for callers.
	ErrReactionLimit = db.ErrReactionLimit
)

const (
	maxReactionEmojiBytes = 64
	maxReactionEmojiRunes = 16
)

var customReactionRe = regexp.MustCompile(`^:([a-z0-9_]{2,32}):$`)

// ValidReactionEmoji checks the shape of a reaction key: a custom emoji written :name:, or a unicode emoji (one
// symbol, possibly several code points joined as a flag, skin-toned or family emoji, or a keycap). Letters, digits,
// punctuation, spaces and control characters are refused, so a reaction can never be arbitrary text.
func ValidReactionEmoji(emoji string) bool {
	if emoji == "" || len(emoji) > maxReactionEmojiBytes || !utf8.ValidString(emoji) {
		return false
	}
	if customReactionRe.MatchString(emoji) {
		return true
	}
	runes := []rune(emoji)
	if len(runes) > maxReactionEmojiRunes {
		return false
	}
	base := false
	for i, r := range runes {
		switch {
		case r == 0x200D || r == 0xFE0F || r == 0x20E3 || (r >= 0xE0020 && r <= 0xE007F):
			// joiner, variation selector, keycap, tag characters (subdivision flags)
		case isEmojiBase(r):
			base = true
		case i == 0 && (r >= '0' && r <= '9' || r == '#' || r == '*') && len(runes) > 1 && runes[len(runes)-1] == 0x20E3:
			base = true // keycap
		default:
			return false
		}
	}
	return base
}

// isEmojiBase reports whether r is a symbol that emoji are drawn from (pictographs, arrows, dingbats, regional
// indicators for flags, skin tone modifiers) or one of the few older symbols that are emoji.
func isEmojiBase(r rune) bool {
	switch {
	case r >= 0x1F000 && r <= 0x1FAFF, r >= 0x2190 && r <= 0x21FF, r >= 0x2300 && r <= 0x23FF,
		r == 0x24C2, r >= 0x25A0 && r <= 0x27BF, r >= 0x2900 && r <= 0x297F, r >= 0x2B00 && r <= 0x2BFF:
		return true
	}
	switch r {
	case 0xA9, 0xAE, 0x203C, 0x2049, 0x2122, 0x2139, 0x3030, 0x303D, 0x3297, 0x3299:
		return true
	}
	return false
}

// CustomEmojiExists reports whether a custom emoji with this shortcode exists on this server.
func (s *Store) CustomEmojiExists(name string) bool {
	_, err := s.GetCustomEmojiByName(name)
	return err == nil
}

// CustomReactionName returns the shortcode of a `:name:` reaction key.
func CustomReactionName(emoji string) (string, bool) {
	m := customReactionRe.FindStringSubmatch(emoji)
	if m == nil {
		return "", false
	}
	return m[1], true
}

// MigrateReactionsOnePerUser reduces every user to one reaction per message, once (see db.MigrateReactionsOnePerUser).
func (s *Store) MigrateReactionsOnePerUser() (int, error) { return s.db.MigrateReactionsOnePerUser() }

// SetReaction sets or removes userID's reaction on a message (a user has one per message, so adding replaces) with the
// standard limits and reports what changed.
// The caller has already checked that the user may react in the channel and that the emoji is valid.
func (s *Store) SetReaction(channelID, messageID, userID, emoji string, add bool) (db.ReactionResult, error) {
	return s.db.SetReaction(channelID, messageID, userID, emoji, add, models.MaxReactionsPerMessage)
}

// AttachReactions fills in the reactions of msgs (all of one channel) as seen by viewerID.
func (s *Store) AttachReactions(channelID, viewerID string, msgs []*models.Message) error {
	if len(msgs) == 0 {
		return nil
	}
	oldest, newest := msgs[0].ID, msgs[0].ID
	for _, m := range msgs {
		oldest, newest = min(oldest, m.ID), max(newest, m.ID)
	}
	byMsg, err := s.db.ListReactions(channelID, oldest, newest, viewerID, models.ReactionUserIDsShown)
	if err != nil {
		return err
	}
	for _, m := range msgs {
		m.Reactions = byMsg[m.ID]
	}
	return nil
}

// GetReactions returns the reactions of one message as seen by viewerID.
func (s *Store) GetReactions(channelID, messageID, viewerID string) ([]models.ReactionSummary, error) {
	return s.db.GetReactions(channelID, messageID, viewerID, models.ReactionUserIDsShown)
}
