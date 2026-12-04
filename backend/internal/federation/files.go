package federation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cove/backend/internal/models"
	"cove/backend/internal/store"
)

const (
	// fileURLTTL is how long a file address stays good.
	fileURLTTL = 15 * time.Minute
	filePrefix = "/fed/v1/files/"
	// fileSlack allows for the encryption overhead on top of the plain size limit.
	fileSlack = 64 << 10
)

var (
	errFileTooLarge = errors.New("file_too_large")
	errFileInvalid  = errors.New("file_invalid")
)

func (i *identity) fileMAC(fileID, conversation, domain string, expires int64) []byte {
	mac := hmac.New(sha256.New, i.fileURLKey)
	_, _ = fmt.Fprintf(mac, "%s\n%s\n%s\n%d", fileID, conversation, domain, expires)
	return mac.Sum(nil)
}

// fileURL is the address at which the peer domain may fetch one file of one conversation, for a short while. The
// request must also be signed by that peer.
func (a *active) fileURL(fileID, conversation, domain string, now time.Time) string {
	expires := now.Add(fileURLTTL).Unix()
	return filePrefix + url.PathEscape(fileID) + "?" + url.Values{
		"c":   {conversation},
		"exp": {strconv.FormatInt(expires, 10)},
		"sig": {base64.RawURLEncoding.EncodeToString(a.id.fileMAC(fileID, conversation, domain, expires))},
	}.Encode()
}

// handleFile serves one file to the one peer it was offered to, while the message that carries it still exists.
func (s *Service) handleFile(w http.ResponseWriter, r *http.Request, a *active, p *store.FederationPeer, _ []byte) {
	fileID, q := r.PathValue("id"), r.URL.Query()
	conv := q.Get("c")
	expires, err := strconv.ParseInt(q.Get("exp"), 10, 64)
	mac, merr := base64.RawURLEncoding.DecodeString(q.Get("sig"))
	now := s.deps.Options.Now()
	if err != nil || merr != nil || !hmac.Equal(mac, a.id.fileMAC(fileID, conv, p.Domain, expires)) {
		writeError(w, http.StatusForbidden, "bad_file_url")
		return
	}
	if now.Unix() > expires || expires > now.Add(fileURLTTL+time.Minute).Unix() {
		writeError(w, http.StatusForbidden, "file_url_expired")
		return
	}
	ch, err := s.conversation(p.Domain, conv)
	if err != nil || ch == nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	f, err := s.deps.Store.GetFile(fileID)
	if err != nil || f.ChannelID != ch.ID || f.MessageID == "" {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if _, err := s.deps.Store.GetMessage(ch.ID, f.MessageID); err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	info, err := s.deps.Storage.Stat(f.StoragePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	rc, err := s.deps.Storage.Open(f.StoragePath)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	defer func() { _ = rc.Close() }()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, rc)
}

// countingReader fails once more than max bytes were read.
type countingReader struct {
	r        io.Reader
	n, max   int64
	exceeded bool
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	if c.n > c.max {
		c.exceeded = true
		return 0, errFileTooLarge
	}
	return n, err
}

// fetchFile copies a message's file from the sending peer into local storage. The address must be a file path on that
// peer, the size is bounded by this server's own limit and the type is decided from the bytes, not from the peer.
func (s *Service) fetchFile(ctx context.Context, a *active, p *store.FederationPeer, wf *wireFile, channelID, ownerID string) (*models.File, error) {
	id := localFileID(p.Domain, channelID, wf.ID)
	if existing, err := s.deps.Store.GetFile(id); err == nil {
		if existing.OwnerID != ownerID || existing.ChannelID != channelID {
			return nil, errFileInvalid
		}
		return existing, nil
	}
	limit := s.deps.MaxFileBytes() + fileSlack
	if wf.Size > limit {
		return nil, errFileTooLarge
	}
	u, err := url.Parse(wf.URL)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, filePrefix) || strings.Contains(u.Path, "..") || len(wf.URL) > 512 {
		return nil, errFileInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	res, err := s.call(ctx, a, p, http.MethodGet, u.EscapedPath()+"?"+u.RawQuery, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	// A file the sender no longer has must not hold up everything queued behind its message.
	if res.StatusCode == http.StatusNotFound {
		return nil, errFileInvalid
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("federation: file fetch answered %d", res.StatusCode)
	}
	if res.ContentLength > limit {
		return nil, errFileTooLarge
	}
	counted := &countingReader{r: res.Body, max: limit}
	mime, body, err := sniff(counted)
	if err != nil {
		return nil, err
	}
	path, size, err := s.deps.Storage.Save(id, body)
	if counted.exceeded {
		if path != "" {
			_ = s.deps.Storage.Delete(path)
		}
		return nil, errFileTooLarge
	}
	if err != nil {
		return nil, err
	}
	f := &models.File{
		ID: id, OwnerID: ownerID, ChannelID: channelID, SizeBytes: size, MIMEType: mime, StoragePath: path,
		UploadedAt: time.Now().UTC(), ProcessingStatus: "ready",
	}
	if len(wf.ThumbCipher) <= maxThumbBytes && len(wf.ThumbNonce) <= maxNonceBytes {
		f.ThumbCipher, f.ThumbNonce = wf.ThumbCipher, wf.ThumbNonce
	}
	if wf.DurationSec > 0 && wf.DurationSec < 24*3600 {
		f.DurationSec = wf.DurationSec
	}
	if err := s.deps.Store.SaveFederatedFile(f); err != nil {
		_ = s.deps.Storage.Delete(path)
		return nil, err
	}
	return f, nil
}

// peerMIMETypes are the content types a copied file may be served with; anything else is a plain download. It is the
// upload allow-list: channel files are encrypted by clients, so most are application/octet-stream anyway.
var peerMIMETypes = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true,
	"video/mp4": true, "video/webm": true, "video/quicktime": true,
	"audio/mpeg": true, "audio/ogg": true, "audio/wav": true, "audio/webm": true,
	"application/pdf": true,
}

func sniff(r io.Reader) (string, io.Reader, error) {
	head := make([]byte, 512)
	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", nil, err
	}
	head = head[:n]
	mime, _, _ := strings.Cut(http.DetectContentType(head), ";")
	if !peerMIMETypes[mime] {
		mime = "application/octet-stream"
	}
	return mime, io.MultiReader(strings.NewReader(string(head)), r), nil
}
