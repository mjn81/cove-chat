package models

import "time"

// Draft limits, enforced by the server.
const (
	// MaxDraftsPerUser is how many chats can have a saved draft for one user at once.
	MaxDraftsPerUser = 200
	// MaxDraftCiphertextBytes is the size cap of a draft body: the same as for a message.
	MaxDraftCiphertextBytes = 1 << 20
	// MaxDraftNonceBytes is the size cap of a draft nonce: the same as for a message.
	MaxDraftNonceBytes = 64
)

// Draft is text a user typed in one chat but has not sent. It is saved so it comes back when they return to the chat,
// on any of their devices. The body is encrypted by the client with the chat's key, like a message, so the server
// only ever holds ciphertext. One draft per (user, chat); only its owner can read or change it.
type Draft struct {
	UserID     string `json:"user_id,omitempty"`
	ChannelID  string `json:"channel_id"`
	Ciphertext []byte `json:"ciphertext"`
	Nonce      []byte `json:"nonce"`
	ReplyToID  string `json:"reply_to_id,omitempty"`
	// UpdatedAt is set by the client (when the text was last changed on that device): the newest write wins.
	UpdatedAt time.Time `json:"updated_at"`
}
