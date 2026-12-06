package db

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"cove/backend/internal/db/engine"
)

// Pins are metadata about a chat, stored unencrypted next to its messages (a pinned message body stays ciphertext).
// All the pins of a chat live in one record,
//
//	pin:{channel_id}   {"p":[{"m":"msg1","by":"user1","at":"2026-01-02T03:04:05Z"}, ...]}
//
// oldest pin first. One record per chat means a pin, an unpin and the message-delete hook are each a single
// read-modify-write of one key: concurrent writers conflict and the engine retries them (Badger on a write conflict,
// PostgreSQL on a serialization failure), so the cap is checked against the state the write is based on and two racing
// pins can never both slip past it.

const prefixPin = "pin:"

// ErrMessagePinLimit means the chat already has the maximum number of pinned messages.
var ErrMessagePinLimit = errors.New("db: too many pinned messages in this chat")

// MessagePin is one pinned message of a chat.
type MessagePin struct {
	MessageID string    `json:"m"`
	PinnedBy  string    `json:"by"`
	PinnedAt  time.Time `json:"at"`
}

type pinRecord struct {
	P []MessagePin `json:"p"`
}

func pinKey(channelID string) string { return prefixPin + channelID }

func readPins(txn engine.Txn, channelID string) (pinRecord, error) {
	var rec pinRecord
	val, err := txn.Get([]byte(pinKey(channelID)))
	switch {
	case errors.Is(err, engine.ErrNotFound):
		return rec, nil
	case err != nil:
		return rec, err
	}
	return rec, json.Unmarshal(val, &rec)
}

func writePins(txn engine.Txn, channelID string, rec pinRecord) error {
	if len(rec.P) == 0 {
		return txn.Delete([]byte(pinKey(channelID)))
	}
	data, err := json.Marshal(&rec)
	if err != nil {
		return err
	}
	return txn.Set([]byte(pinKey(channelID)), data)
}

// MessagePinResult is the outcome of SetPin.
type MessagePinResult struct {
	// Changed is false when the request was already true (pinning a pinned message, unpinning one that is not).
	Changed bool
	// Pin is the pin record as it is now (on unpin: as it was before). Zero when there was none.
	Pin MessagePin
}

// SetPin pins (pin) or unpins a message of a chat, in one transaction. Pinning a message that does not exist is
// ErrNotFound, and pinning the (max+1)th is ErrMessagePinLimit. A request that changes nothing is not an error and reports
// Changed false. Unpinning never needs the message to exist.
func (d *DB) SetPin(channelID, messageID, userID string, pin bool, limit int, now time.Time) (MessagePinResult, error) {
	var res MessagePinResult
	err := d.eng.Update(func(txn engine.Txn) error {
		res = MessagePinResult{}
		if pin {
			// Reading the message in the transaction makes a concurrent delete conflict with this write, so a pin can
			// never outlive its message.
			if _, err := txn.Get([]byte(messageKey(channelID, messageID))); err != nil {
				return err
			}
		}
		rec, err := readPins(txn, channelID)
		if err != nil {
			return err
		}
		idx := slices.IndexFunc(rec.P, func(p MessagePin) bool { return p.MessageID == messageID })
		switch {
		case pin && idx >= 0:
			res.Pin = rec.P[idx]
			return nil
		case !pin && idx < 0:
			return nil
		case pin:
			if len(rec.P) >= limit {
				return ErrMessagePinLimit
			}
			res.Pin = MessagePin{MessageID: messageID, PinnedBy: userID, PinnedAt: now.UTC()}
			rec.P = append(rec.P, res.Pin)
		default:
			res.Pin = rec.P[idx]
			rec.P = slices.Delete(rec.P, idx, idx+1)
		}
		res.Changed = true
		return writePins(txn, channelID, rec)
	})
	if err != nil {
		return MessagePinResult{}, err
	}
	return res, nil
}

// ListPins returns the pins of a chat, newest-pinned first.
func (d *DB) ListPins(channelID string) ([]MessagePin, error) {
	val, err := d.eng.Get([]byte(pinKey(channelID)))
	if errors.Is(err, engine.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec pinRecord
	if err := json.Unmarshal(val, &rec); err != nil {
		return nil, err
	}
	slices.Reverse(rec.P)
	return rec.P, nil
}

// removePinTxn drops a message's pin inside the transaction that deletes the message.
func removePinTxn(txn engine.Txn, channelID, messageID string) error {
	rec, err := readPins(txn, channelID)
	if err != nil {
		return err
	}
	n := len(rec.P)
	rec.P = slices.DeleteFunc(rec.P, func(p MessagePin) bool { return p.MessageID == messageID })
	if len(rec.P) == n {
		return nil
	}
	return writePins(txn, channelID, rec)
}
