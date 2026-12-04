package federation

import (
	"time"

	"cove/backend/internal/models"
)

type (
	userModel = models.User
	fileModel = models.File
)

// Bounds on what a peer may send in one event.
const (
	maxCiphertextBytes = 1 << 20 // as for a message sent by a client
	maxNonceBytes      = 64
	maxThumbBytes      = 64 << 10
)

// wireMessage is a message envelope: the server it comes from sends the same ciphertext it stores.
type wireMessage struct {
	ID          string             `json:"id"`
	Type        models.MessageType `json:"type,omitempty"`
	Ciphertext  []byte             `json:"ciphertext,omitempty"`
	Nonce       []byte             `json:"nonce,omitempty"`
	Compression string             `json:"compression,omitempty"`
	ReplyToID   string             `json:"reply_to_id,omitempty"`
	SentAt      time.Time          `json:"sent_at,omitzero"`
	EditedAt    *time.Time         `json:"edited_at,omitempty"`
}

// wireFile describes the file a message carries and where to fetch it.
type wireFile struct {
	ID   string `json:"id"`
	Size int64  `json:"size"`
	// URL is a path on the sending server, signed, expiring and good for this one file and peer.
	URL         string  `json:"url"`
	ThumbCipher []byte  `json:"thumb_ciphertext,omitempty"`
	ThumbNonce  []byte  `json:"thumb_nonce,omitempty"`
	DurationSec float64 `json:"duration_sec,omitempty"`
}

// wireEvent is one thing that happened in a conversation both servers take part in.
type wireEvent struct {
	ID   string `json:"id"`
	Type string `json:"type"` // store.FedMessage*
	// Conversation is the identifier both servers use: the channel ID on the server that opened it.
	Conversation string   `json:"conversation"`
	From         wireUser `json:"from"`
	// To is the receiving server's user ID.
	To      string      `json:"to"`
	Key     *wrappedKey `json:"key,omitempty"`
	Message wireMessage `json:"message"`
	File    *wireFile   `json:"file,omitempty"`
}

type eventsRequest struct {
	Events []wireEvent `json:"events"`
}

// Results of one event.
const (
	resultOK       = "ok"
	resultRejected = "rejected" // will never be accepted
	resultRetry    = "retry"    // try again later; later events wait behind it
)

type eventResult struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type eventsResponse struct {
	Results []eventResult `json:"results"`
}
