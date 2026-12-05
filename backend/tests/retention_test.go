package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/models"
	"cove/backend/internal/retention"
	"cove/backend/internal/store"
)

// memBlobs is an in-memory blob store; Delete removes the path.
type memBlobs struct {
	mu    sync.Mutex
	blobs map[string]bool
}

func (m *memBlobs) Save(id string, _ io.Reader) (string, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.blobs == nil {
		m.blobs = map[string]bool{}
	}
	m.blobs[id] = true
	return id, 1, nil
}
func (m *memBlobs) Open(string) (io.ReadCloser, error) { return nil, io.EOF }
func (m *memBlobs) Delete(path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.blobs, path)
	return nil
}
func (m *memBlobs) has(path string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.blobs[path]
}

func TestRetentionEffectiveTakesTheStricterValue(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ server, channel, want int }{
		{0, 0, 0}, {0, -1, 0}, {0, 30, 30}, {0, 365, 365},
		{90, 0, 90}, {90, -1, 90}, {90, 30, 30}, {90, 365, 90}, {90, 90, 90},
	} {
		if got := retention.Effective(c.server, c.channel); got != c.want {
			t.Errorf("Effective(server=%d, channel=%d) = %d, want %d", c.server, c.channel, got, c.want)
		}
	}
	for _, d := range []int{0, -1, 30, 90, 180, 365} {
		if !retention.ValidChannelDays(d) {
			t.Errorf("%d should be valid", d)
		}
	}
	for _, d := range []int{-2, 1, 7, 366} {
		if retention.ValidChannelDays(d) {
			t.Errorf("%d should be invalid", d)
		}
	}
}

// sendFile stores a file message sent at `at` with a real upload record and returns the message and the blob path.
func sendFile(t *testing.T, s *store.Store, blobs *memBlobs, ch *models.Channel, key []byte, uid, name string, at time.Time) (*models.Message, string) {
	return sendFileLinked(t, s, blobs, ch, key, uid, name, at, true)
}

func sendFileLinked(t *testing.T, s *store.Store, blobs *memBlobs, ch *models.Channel, key []byte, uid, name string, at time.Time, link bool) (*models.Message, string) {
	t.Helper()
	path, size, _ := blobs.Save("blob-"+name, nil)
	f, err := s.RegisterFile(uid, ch.ID, "image/png", path, size, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	f.UploadedAt = at
	if err := s.UpdateFile(f); err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"file_id": f.ID, "name": name, "mime": "image/png"})
	nonce, ct, err := crypto.SealGCM(key, body)
	if err != nil {
		t.Fatal(err)
	}
	msg := &models.Message{ID: store.NewMessageID(), ChannelID: ch.ID, SenderID: uid, Type: models.MessageTypeFile,
		Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: at}
	if err := s.SaveMessage(msg); err != nil {
		t.Fatal(err)
	}
	if link {
		s.LinkMessageFile(key, msg)
	}
	return msg, path
}

func sendText(t *testing.T, s *store.Store, ch *models.Channel, uid string, at time.Time) *models.Message {
	t.Helper()
	msg := &models.Message{ID: store.NewMessageID(), ChannelID: ch.ID, SenderID: uid, Type: models.MessageTypeText,
		Ciphertext: []byte("x"), Nonce: []byte("n"), Compression: "none", SentAt: at}
	if err := s.SaveMessage(msg); err != nil {
		t.Fatal(err)
	}
	return msg
}

func newRetentionStore(t *testing.T) (*store.Store, *models.User) {
	t.Helper()
	s := store.New(openAuditDB(t))
	u, err := s.CreateUser("alice", testPassword, "chat.test")
	if err != nil {
		t.Fatal(err)
	}
	return s, u
}

func newChannel(t *testing.T, s *store.Store, u *models.User, name string) (*models.Channel, []byte) {
	t.Helper()
	kek := make([]byte, 32)
	ch, err := s.CreateChannel(name, u.ID, false, []string{u.ID}, kek)
	if err != nil {
		t.Fatal(err)
	}
	key, err := s.DecryptChannelKey(ch, kek)
	if err != nil {
		t.Fatal(err)
	}
	return ch, key
}

func TestRetentionPurgeDeletesOldMessagesAndFilesKeepsNewOnes(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	ch, key := newChannel(t, s, u, "general")

	oldText := sendText(t, s, ch, u.ID, now.AddDate(0, 0, -120))
	oldFile, oldBlob := sendFile(t, s, blobs, ch, key, u.ID, "old.png", now.AddDate(0, 0, -100))
	newText := sendText(t, s, ch, u.ID, now.AddDate(0, 0, -10))
	newFile, newBlob := sendFile(t, s, blobs, ch, key, u.ID, "new.png", now.AddDate(0, 0, -5))

	var audits []string
	p := &retention.Purger{Store: s, Storage: blobs, ServerDays: func() int { return 90 }, Now: func() time.Time { return now },
		BatchSize: 1, // tiny batches prove the loop keeps going
		Audit:     func(action, target string) { audits = append(audits, action+" "+target) }}
	res, err := p.RunOnce(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if res.Messages != 2 || res.Files != 1 {
		t.Fatalf("result = %+v, want 2 messages and 1 file", res)
	}
	for _, m := range []*models.Message{oldText, oldFile} {
		if _, err := s.GetMessage(ch.ID, m.ID); err == nil {
			t.Errorf("old message %s was kept", m.ID)
		}
	}
	for _, m := range []*models.Message{newText, newFile} {
		if _, err := s.GetMessage(ch.ID, m.ID); err != nil {
			t.Errorf("new message %s was deleted", m.ID)
		}
	}
	if blobs.has(oldBlob) || !blobs.has(newBlob) {
		t.Errorf("blobs: old kept=%v new kept=%v", blobs.has(oldBlob), blobs.has(newBlob))
	}
	files, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{}, "", 10)
	if len(files.Files) != 1 || files.Files[0].MessageID != newFile.ID {
		t.Errorf("listing after purge: %+v", files.Files)
	}
	if len(audits) != 1 || !strings.HasPrefix(audits[0], "retention.purge ") || strings.Contains(audits[0], "old.png") {
		t.Errorf("audit = %v", audits)
	}

	// A second run finds nothing and writes no audit entry.
	audits = nil
	if res, _ := p.RunOnce(context.Background()); res.Messages != 0 || len(audits) != 0 {
		t.Errorf("second run = %+v, audits %v", res, audits)
	}
}

func TestRetentionOverrideAndStricterWins(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	short, _ := newChannel(t, s, u, "short")  // 30 days of its own
	forever, _ := newChannel(t, s, u, "keep") // -1 cannot beat the server default of 90
	short.RetentionDays, forever.RetentionDays = 30, -1
	for _, ch := range []*models.Channel{short, forever} {
		if err := s.UpdateChannel(ch); err != nil {
			t.Fatal(err)
		}
	}
	mid := now.AddDate(0, 0, -60) // older than 30 days, newer than 90
	m1 := sendText(t, s, short, u.ID, mid)
	old := sendText(t, s, forever, u.ID, now.AddDate(0, 0, -100)) // message ids ascend with send time
	m2 := sendText(t, s, forever, u.ID, mid)

	p := &retention.Purger{Store: s, ServerDays: func() int { return 90 }, Now: func() time.Time { return now }}
	if _, err := p.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetMessage(short.ID, m1.ID); err == nil {
		t.Error("channel override of 30 days did not delete a 60-day-old message")
	}
	if _, err := s.GetMessage(forever.ID, m2.ID); err != nil {
		t.Error("a 60-day-old message was deleted although the server default is 90")
	}
	if _, err := s.GetMessage(forever.ID, old.ID); err == nil {
		t.Error("channel \"forever\" kept a message past the stricter server default")
	}
}

func TestRetentionZeroKeepsEverything(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	ch, key := newChannel(t, s, u, "general")
	m := sendText(t, s, ch, u.ID, now.AddDate(-5, 0, 0))
	_, blob := sendFile(t, s, blobs, ch, key, u.ID, "ancient.png", now.AddDate(-5, 0, 0))
	called := false
	p := &retention.Purger{Store: s, Storage: blobs, ServerDays: func() int { return 0 }, Now: func() time.Time { return now },
		Audit: func(string, string) { called = true }}
	if res, err := p.RunOnce(context.Background()); err != nil || res.Messages != 0 || res.Files != 0 {
		t.Fatalf("RunOnce = %+v, %v", res, err)
	}
	if _, err := s.GetMessage(ch.ID, m.ID); err != nil || !blobs.has(blob) || called {
		t.Error("retention 0 must leave messages, files and the audit log alone")
	}
}

func TestChannelFilesListingFiltersPagesAndSkipsDeletedMessages(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	base := time.Now().UTC().Add(-time.Hour)
	ch, key := newChannel(t, s, u, "general")
	var msgs []*models.Message
	for i := 0; i < 5; i++ {
		m, _ := sendFile(t, s, blobs, ch, key, u.ID, fmt.Sprintf("f%d.png", i), base.Add(time.Duration(i)*time.Minute))
		msgs = append(msgs, m)
	}
	// an upload that was never sent has no message and is not listed
	if _, err := s.RegisterFile(u.ID, ch.ID, "image/png", "x", 1, nil, nil); err != nil {
		t.Fatal(err)
	}
	// a document and an audio file
	for _, mime := range []string{"application/pdf", "audio/webm"} {
		f, _ := s.RegisterFile(u.ID, ch.ID, mime, "x", 1, nil, nil)
		body, _ := json.Marshal(map[string]any{"file_id": f.ID})
		nonce, ct, _ := crypto.SealGCM(key, body)
		m := &models.Message{ID: store.NewMessageID(), ChannelID: ch.ID, SenderID: u.ID, Type: models.MessageTypeFile, Ciphertext: ct, Nonce: nonce, Compression: "none", SentAt: time.Now().UTC()}
		_ = s.SaveMessage(m)
		s.LinkMessageFile(key, m)
	}

	page1, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{Kind: "image"}, "", 3)
	if len(page1.Files) != 3 || page1.Next == "" {
		t.Fatalf("page 1 = %d files, next %q", len(page1.Files), page1.Next)
	}
	page2, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{Kind: "image"}, page1.Next, 3)
	if len(page2.Files) != 2 || page2.Next != "" {
		t.Fatalf("page 2 = %d files, next %q", len(page2.Files), page2.Next)
	}
	if page1.Files[0].MessageID != msgs[4].ID || page2.Files[1].MessageID != msgs[0].ID {
		t.Error("files are not newest first")
	}
	if docs, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{Kind: "document"}, "", 10); len(docs.Files) != 1 {
		t.Errorf("documents = %d", len(docs.Files))
	}
	if aud, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{Kind: "audio"}, "", 10); len(aud.Files) != 1 {
		t.Errorf("audio = %d", len(aud.Files))
	}
	if other, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{UploaderID: "someone-else"}, "", 10); len(other.Files) != 0 {
		t.Errorf("uploader filter returned %d files", len(other.Files))
	}

	if err := s.DeleteMessage(ch.ID, msgs[4].ID); err != nil {
		t.Fatal(err)
	}
	all, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{Kind: "image"}, "", 10)
	if len(all.Files) != 4 {
		t.Errorf("after deleting a message the listing has %d images, want 4", len(all.Files))
	}
}

func TestChannelFilesEndpointAndRetentionSetting(t *testing.T) {
	t.Parallel()
	e := newAdminEnv(t, "open")
	owner, _, member := e.seedRoles(t)
	e.settings.SetRetentionDays(90) // the live server default (admin panel setting)
	ownerID := e.userID(t, "owner")
	ch, err := e.store.CreateChannel("room", ownerID, false, []string{ownerID}, make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}

	// Members only: the other account is not in the channel.
	if resp := e.do(t, "GET", "/api/channels/"+ch.ID+"/files", member, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("non-member files = %d, want 404", resp.StatusCode)
	}
	var page struct {
		Items      []any  `json:"items"`
		NextCursor string `json:"next_cursor"`
	}
	resp := e.do(t, "GET", "/api/channels/"+ch.ID+"/files?kind=image&limit=5", owner, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("member files = %d", resp.StatusCode)
	}
	readJSON(t, resp, &page)
	if page.Items == nil {
		t.Error("items must be an empty array, not null")
	}
	if resp := e.do(t, "GET", "/api/channels/"+ch.ID+"/files?kind=bogus", owner, nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad kind = %d, want 400", resp.StatusCode)
	}
	if resp := e.do(t, "GET", "/api/channels/"+ch.ID+"/files?limit=0", owner, nil); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("bad limit = %d, want 400", resp.StatusCode)
	}

	// Retention setting: invalid values are refused, a valid one is saved, reported and audited.
	if resp := e.do(t, "PATCH", "/api/channels/"+ch.ID, owner, map[string]any{"retention_days": 7}); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("retention 7 = %d, want 400", resp.StatusCode)
	}
	var got struct {
		RetentionDays          int `json:"retention_days"`
		EffectiveRetentionDays int `json:"effective_retention_days"`
	}
	resp = e.do(t, "PATCH", "/api/channels/"+ch.ID, owner, map[string]any{"retention_days": 30})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("retention 30 = %d", resp.StatusCode)
	}
	readJSON(t, resp, &got)
	if got.RetentionDays != 30 || got.EffectiveRetentionDays != 30 {
		t.Errorf("response = %+v", got)
	}
	resp = e.do(t, "PATCH", "/api/channels/"+ch.ID, owner, map[string]any{"retention_days": -1})
	readJSON(t, resp, &got)
	if got.RetentionDays != -1 || got.EffectiveRetentionDays != 90 {
		t.Errorf("forever under a 90-day server default = %+v, want effective 90", got)
	}
	var audit struct {
		Items []struct{ Action, Target string } `json:"items"`
	}
	readJSON(t, e.do(t, "GET", "/api/admin/audit?limit=20", owner, nil), &audit)
	found := false
	for _, a := range audit.Items {
		if strings.EqualFold(a.Action, "channel.retention") && strings.Contains(a.Target, ch.ID) {
			found = true
		}
	}
	if !found {
		t.Errorf("retention change was not audited: %+v", audit.Items)
	}
}

func TestBackfillLinksOldFilesToTheirMessages(t *testing.T) {
	t.Parallel()
	s, u := newRetentionStore(t)
	blobs := &memBlobs{}
	kek := make([]byte, 32)
	ch, key := newChannel(t, s, u, "general")
	m, _ := sendFileLinked(t, s, blobs, ch, key, u.ID, "old.png", time.Now().UTC().Add(-time.Hour), false)
	if page, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{}, "", 10); len(page.Files) != 0 {
		t.Fatal("an unlinked file must not be listed")
	}
	n, err := s.BackfillFileMessages(kek)
	if err != nil || n != 1 {
		t.Fatalf("backfill = %d, %v", n, err)
	}
	page, _ := s.ListChannelFiles(ch.ID, store.ChannelFileFilter{}, "", 10)
	if len(page.Files) != 1 || page.Files[0].MessageID != m.ID {
		t.Fatalf("listing after backfill: %+v", page.Files)
	}
	if n, err := s.BackfillFileMessages(kek); err != nil || n != 0 {
		t.Fatalf("second backfill = %d, %v (must be idempotent)", n, err)
	}
}
