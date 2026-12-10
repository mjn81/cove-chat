package tests

import (
	"testing"
	"time"

	"cove/backend/internal/store"
)

// Deleting a message deletes the file it carried (the bytes in storage and the record); other files stay.
func TestDeleteMessageDeletesItsStoredFile(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	s.SetBlobDeleter(blobs)
	ch, key := newChannel(t, s, u, "general")
	now := time.Now().UTC()

	gone, goneBlob := sendFile(t, s, blobs, ch, key, u.ID, "gone.png", now.Add(-2*time.Hour))
	kept, keptBlob := sendFile(t, s, blobs, ch, key, u.ID, "kept.png", now.Add(-time.Hour))

	if err := s.DeleteMessage(ch.ID, gone.ID); err != nil {
		t.Fatal(err)
	}
	if blobs.has(goneBlob) {
		t.Error("the deleted message's file is still in storage")
	}
	if !blobs.has(keptBlob) {
		t.Error("another message's file was deleted")
	}
	page, err := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{}, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Files) != 1 || page.Files[0].MessageID != kept.ID {
		t.Errorf("files left: %+v", page.Files)
	}
}

// Deleting a channel deletes every file uploaded to it, including uploads that were never sent.
func TestDeleteChannelDeletesAllItsStoredFiles(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	s.SetBlobDeleter(blobs)
	ch, key := newChannel(t, s, u, "general")
	other, otherKey := newChannel(t, s, u, "other")
	now := time.Now().UTC()

	_, a := sendFile(t, s, blobs, ch, key, u.ID, "a.png", now.Add(-3*time.Hour))
	_, b := sendFileLinked(t, s, blobs, ch, key, u.ID, "b.png", now.Add(-2*time.Hour), false) // never sent
	_, c := sendFile(t, s, blobs, other, otherKey, u.ID, "c.png", now.Add(-time.Hour))

	if err := s.DeleteChannel(ch.ID); err != nil {
		t.Fatal(err)
	}
	if blobs.has(a) || blobs.has(b) {
		t.Errorf("channel files left in storage: a=%v b=%v", blobs.has(a), blobs.has(b))
	}
	if !blobs.has(c) {
		t.Error("a file of another channel was deleted")
	}
}
