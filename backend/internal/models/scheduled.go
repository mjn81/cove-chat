package models

import "time"

// Scheduled message limits, enforced by the server.
const (
	// MaxScheduledPerUser is how many scheduled messages one user can have pending at once.
	MaxScheduledPerUser = 100
	// MinScheduleDelay is the soonest a message can be scheduled, from now.
	MinScheduleDelay = time.Minute
	// MaxScheduleAhead is the furthest ahead a message can be scheduled.
	MaxScheduleAhead = 365 * 24 * time.Hour
)

// ScheduledMessage is a message its author wrote now and asked the server to send later. The body is encrypted by
// the author's client with the channel key at the time of scheduling, exactly like a message sent at once, so the
// server only ever holds ciphertext. When SendAt comes the server turns it into an ordinary message (see
// internal/ws/scheduled.go). Only the author can see, change or delete it.
type ScheduledMessage struct {
	ID        string      `json:"id"`
	ChannelID string      `json:"channel_id"`
	UserID    string      `json:"user_id"`
	Type      MessageType `json:"type"`
	// Ciphertext, Nonce, Compression, ReplyToID, the mention fields and Preview mean what they do on Message.
	Ciphertext      []byte    `json:"ciphertext"`
	Nonce           []byte    `json:"nonce"`
	Compression     string    `json:"compression"`
	ReplyToID       string    `json:"reply_to_id,omitempty"`
	Mentions        []string  `json:"mentions,omitempty"`
	MentionEveryone bool      `json:"mention_everyone,omitempty"`
	MentionHere     bool      `json:"mention_here,omitempty"`
	Preview         []byte    `json:"preview,omitempty"`
	SendAt          time.Time `json:"send_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	// KeyID identifies the channel key the body was encrypted with (a short fingerprint, never the key). A message
	// whose channel key changed before it was due can no longer be read by the channel, so it is dropped instead.
	// Never sent to clients.
	KeyID string `json:"key_id,omitempty"`
	// MessageID, ClaimedAt and Attempts belong to the sender: the id the message will have once sent (fixed at the
	// first claim, so a retry after a crash cannot post it twice), when a sender took it, and how many times.
	MessageID string    `json:"message_id,omitempty"`
	ClaimedAt time.Time `json:"claimed_at,omitzero"`
	Attempts  int       `json:"attempts,omitempty"`
}
