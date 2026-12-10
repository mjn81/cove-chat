package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/logger"
	"cove/backend/internal/models"
)

// keyFilesBackfilled marks that the one-time file/message backfill has run. v2 runs it again to link the messages
// that were stored with the "zstd" label clients put on uncompressed bodies.
const keyFilesBackfilled = "srv:files_backfilled_v2"

// IsFileMessage reports whether t is a message type that carries an uploaded file.
func IsFileMessage(t models.MessageType) bool {
	return t == models.MessageTypeFile || t == models.MessageTypeVoice || t == models.MessageTypeVideo
}

// fileIDOf reads the file id out of a file, voice or video message. The body is encrypted with the channel key, which
// the server holds, so it can be opened here. The compression label is ignored: clients have labelled uncompressed
// bodies "zstd". It returns "" for anything that is not readable metadata (really compressed or malformed bodies);
// the message then simply has no file link.
func fileIDOf(key []byte, m *models.Message) string {
	if !IsFileMessage(m.Type) {
		return ""
	}
	plain, err := crypto.OpenGCM(key, m.Nonce, m.Ciphertext)
	if err != nil {
		return ""
	}
	var body struct {
		FileID string `json:"file_id"`
	}
	if json.Unmarshal(plain, &body) != nil {
		return ""
	}
	return body.FileID
}

// LinkMessageFile records, on the file a file, voice or video message refers to, which message carries it. It does
// nothing for other message types, bodies it cannot read, files of another channel or files somebody else uploaded.
// It never fails the send: the message is already stored, so problems are logged and the link is left for the
// backfill. key is the channel's raw AES key.
func (s *Store) LinkMessageFile(key []byte, m *models.Message) {
	id := fileIDOf(key, m)
	if id == "" {
		return
	}
	f, err := s.db.GetFile(id)
	if err != nil || f.ChannelID != m.ChannelID || f.OwnerID != m.SenderID || f.MessageID != "" {
		return
	}
	f.MessageID = m.ID
	if err := s.db.SetFile(f); err != nil {
		logger.Warnf("store: could not link file %s to message %s: %v", id, m.ID, err)
	}
}

// BackfillFileMessages runs once, at start-up, for databases that predate File.MessageID: it adds every channel file
// to the channel index and links each file to the message that carries it. It is safe to run again (a marker key
// records completion). It returns how many files it linked.
func (s *Store) BackfillFileMessages(kek []byte) (int, error) {
	var done bool
	if err := s.db.GetKey(keyFilesBackfilled, &done); err == nil && done {
		return 0, nil
	} else if err != nil && !errors.Is(err, db.ErrNotFound) {
		return 0, err
	}
	// Index every channel file (SetFile writes the index entry).
	all, err := s.db.ScanJSON("f:", func() any { return &models.File{} })
	if err != nil {
		return 0, err
	}
	for _, it := range all {
		if f := it.(*models.File); f.ChannelID != "" {
			if err := s.db.SetFile(f); err != nil {
				return 0, err
			}
		}
	}
	chans, err := s.db.ListAllChannels()
	if err != nil {
		return 0, err
	}
	linked := 0
	for _, ch := range chans {
		key, err := s.DecryptChannelKey(ch, kek)
		if err != nil {
			logger.Warnf("store: backfill: cannot read the key of channel %s: %v", ch.ID, err)
			continue
		}
		for before := ""; ; {
			msgs, err := s.db.ListMessages(ch.ID, before, 500)
			if err != nil {
				return linked, err
			}
			for _, m := range msgs {
				if !IsFileMessage(m.Type) {
					continue
				}
				if id := fileIDOf(key, m); id != "" {
					if f, err := s.db.GetFile(id); err == nil && f.ChannelID == ch.ID && f.MessageID == "" {
						f.MessageID = m.ID
						if err := s.db.SetFile(f); err != nil {
							return linked, err
						}
						linked++
					}
				}
			}
			if len(msgs) < 500 {
				break
			}
			before = msgs[len(msgs)-1].ID
		}
	}
	return linked, s.db.SetKey(keyFilesBackfilled, true)
}

// BlobDeleter removes the stored bytes of a file. The file storage backends implement it.
type BlobDeleter interface {
	Delete(path string) error
}

// SetBlobDeleter makes the store remove a file's stored bytes together with its record whenever it deletes the
// message, channel or account that owned the file. Without it only the records go.
func (s *Store) SetBlobDeleter(d BlobDeleter) { s.blobs.Store(&d) }

// dropFile removes one file: the stored bytes first (a missing blob is fine), then the record, so a failure leaves
// the record to retry from. Problems are logged: cleanup must never fail the delete that triggered it.
func (s *Store) dropFile(f *models.File) {
	if p := s.blobs.Load(); p != nil && f.StoragePath != "" {
		if err := (*p).Delete(f.StoragePath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			logger.Warnf("store: could not delete the stored bytes of file %s: %v (left in place)", f.ID, err)
			return
		}
	}
	if err := s.db.DeleteFile(f.ID); err != nil {
		logger.Warnf("store: could not delete the record of file %s: %v", f.ID, err)
	}
}

// uploadLead is how long before its message was sent a file can have been uploaded: the longest an upload plus the
// send can plausibly take. It bounds the search for a message's file.
const uploadLead = 24 * time.Hour

// dropMessageFiles deletes the file a file, voice or video message carries.
func (s *Store) dropMessageFiles(channelID, messageID string) {
	if s.blobs.Load() == nil {
		return
	}
	msg, err := s.db.GetMessage(channelID, messageID)
	if err != nil || !IsFileMessage(msg.Type) {
		return
	}
	var found []*models.File
	err = s.db.ScanChannelFiles(channelID, true, "", func(_ string, f *models.File) (bool, error) {
		if f.MessageID == messageID {
			found = append(found, f)
			return false, nil
		}
		return f.UploadedAt.Before(msg.SentAt.Add(-uploadLead)), nil // newest first: nothing older can be this one's
	})
	if err != nil {
		logger.Warnf("store: could not look up the files of message %s: %v", messageID, err)
	}
	for _, f := range found {
		s.dropFile(f)
	}
}

// dropChannelFiles deletes every file uploaded to a channel, sent or not.
func (s *Store) dropChannelFiles(channelID string) {
	if s.blobs.Load() == nil {
		return
	}
	var all []*models.File
	if err := s.db.ScanChannelFiles(channelID, false, "", func(_ string, f *models.File) (bool, error) {
		all = append(all, f)
		return false, nil
	}); err != nil {
		logger.Warnf("store: could not list the files of channel %s: %v", channelID, err)
	}
	for _, f := range all {
		s.dropFile(f)
	}
}

// ChannelFilePage is one page of a channel's files.
type ChannelFilePage struct {
	Files []*models.File
	// Messages holds the message of each file, in the same order (the encrypted body carries name and caption).
	Messages []*models.Message
	// Next is the key to pass as `after` for the following page; empty when this was the last page.
	Next string
}

// ChannelFileFilter narrows a channel's file listing.
type ChannelFileFilter struct {
	// Kind is "image", "video", "media" (image or video), "audio" or "document"; empty means every kind.
	Kind string
	// UploaderID, when set, keeps only that user's files.
	UploaderID string
	// After hides messages the viewer cleared (direct messages); the zero value shows everything.
	ClearedAt time.Time
}

// FileKind classifies a stored MIME type as "image", "video", "audio" or "document".
func FileKind(mime string) string {
	switch {
	case strings.HasPrefix(mime, "image/"):
		return "image"
	case strings.HasPrefix(mime, "video/"):
		return "video"
	case strings.HasPrefix(mime, "audio/"):
		return "audio"
	}
	return "document"
}

func kindMatches(want, mime string) bool {
	k := FileKind(mime)
	return k == want || (want == "media" && (k == "image" || k == "video"))
}

// ListChannelFiles returns up to limit files of a channel, newest first, that match the filter and whose message
// still exists. A file with no message (an upload that was never sent, or a message that was deleted or purged) is
// not listed. after is the Next value of the previous page.
func (s *Store) ListChannelFiles(channelID string, f ChannelFileFilter, after string, limit int) (ChannelFilePage, error) {
	var page ChannelFilePage
	lastKey := ""
	err := s.db.ScanChannelFiles(channelID, true, after, func(key string, file *models.File) (bool, error) {
		if len(page.Files) == limit {
			page.Next = lastKey // another file follows, so this page is not the last
			return true, nil
		}
		lastKey = key
		if file.MessageID == "" || (f.Kind != "" && !kindMatches(f.Kind, file.MIMEType)) || (f.UploaderID != "" && file.OwnerID != f.UploaderID) {
			return false, nil
		}
		msg, err := s.db.GetMessage(channelID, file.MessageID)
		if err != nil {
			return false, nil // the message is gone
		}
		if !f.ClearedAt.IsZero() && !msg.SentAt.After(f.ClearedAt) {
			return false, nil
		}
		page.Files = append(page.Files, file)
		page.Messages = append(page.Messages, msg)
		return false, nil
	})
	if err != nil {
		return page, fmt.Errorf("store: list channel files: %w", err)
	}
	return page, nil
}

// ExpiredMessages returns up to limit messages of a channel sent before cutoff, oldest first.
func (s *Store) ExpiredMessages(channelID string, cutoff time.Time, limit int) ([]*models.Message, error) {
	return s.db.ExpiredMessages(channelID, cutoff, limit)
}

// ExpiredFiles returns up to limit files of a channel uploaded before cutoff that no longer belong to a message: the
// upload was never sent, or its message was deleted or purged. Oldest first.
func (s *Store) ExpiredFiles(channelID string, cutoff time.Time, limit int) ([]*models.File, error) {
	var out []*models.File
	err := s.db.ScanChannelFiles(channelID, false, "", func(_ string, f *models.File) (bool, error) {
		if !f.UploadedAt.Before(cutoff) || len(out) >= limit {
			return true, nil
		}
		if f.MessageID != "" {
			if _, err := s.db.GetMessage(channelID, f.MessageID); err == nil {
				return false, nil
			}
		}
		out = append(out, f)
		return false, nil
	})
	return out, err
}
