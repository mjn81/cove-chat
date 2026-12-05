package tests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/storage"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

// s3Server is a Cove API server whose files live in an in-process fake S3 (127.0.0.1 only).
func s3Server(t *testing.T, presign bool) *httptest.Server {
	t.Helper()
	backend := s3mem.New()
	if err := backend.CreateBucket("cove-test"); err != nil {
		t.Fatal(err)
	}
	fake := httptest.NewServer(gofakes3.New(backend).Server())
	t.Cleanup(fake.Close)
	s3, err := storage.NewS3(storage.S3Config{
		Endpoint: strings.TrimPrefix(fake.URL, "http://"), Bucket: "cove-test", Region: "us-east-1",
		AccessKey: "ak", SecretKey: "sk", Prefix: "cove/",
	})
	if err != nil {
		t.Fatal(err)
	}
	return testServerWith(t, func(h *api.Handler) {
		h.Storage = s3
		h.PresignDownloads = presign
	})
}

func TestS3Files_UploadDownloadAndRange(t *testing.T) {
	t.Parallel()
	srv := s3Server(t, false)
	defer srv.Close()
	owner := registerAndLogin(t, srv, "s3_owner", "password123!")
	ch := createPublicChannel(t, srv, owner, "S3 files")
	content := strings.Repeat("0123456789", 100)
	fileID := uploadFile(t, srv, owner, ch, content)

	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, owner, nil))
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != content {
		t.Fatalf("full download: %d, %d bytes", resp.StatusCode, len(body))
	}
	if resp.Header.Get("Content-Disposition") != "attachment" || resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("download safety headers missing: %v", resp.Header)
	}

	req := newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, owner, nil)
	req.Header.Set("Range", "bytes=10-19")
	rr := mustDo(t, req)
	part, _ := io.ReadAll(rr.Body)
	rr.Body.Close()
	if rr.StatusCode != http.StatusPartialContent || string(part) != content[10:20] {
		t.Fatalf("range download: %d %q", rr.StatusCode, part)
	}
}

func TestS3Files_PresignRedirectOnlyAfterTheAccessChecks(t *testing.T) {
	t.Parallel()
	srv := s3Server(t, true)
	defer srv.Close()
	owner := registerAndLogin(t, srv, "s3p_owner", "password123!")
	outsider := registerAndLogin(t, srv, "s3p_outsider", "password123!")
	ch := createPublicChannel(t, srv, owner, "Presigned")
	fileID := uploadFile(t, srv, owner, ch, "secret attachment")

	noFollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(token string) *http.Response {
		req := newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, token, nil)
		resp, err := noFollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}

	resp := get(owner)
	loc := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusFound || !strings.Contains(loc, "X-Amz-Signature=") || !strings.Contains(loc, "X-Amz-Expires=300") {
		t.Fatalf("member: %d Location=%q, want a 302 to a presigned URL valid for 5 minutes", resp.StatusCode, loc)
	}
	if !strings.Contains(resp.Header.Get("Cache-Control"), "no-store") {
		t.Fatalf("the redirect must not be cacheable: Cache-Control=%q", resp.Header.Get("Cache-Control"))
	}
	if out := get(outsider); out.StatusCode != http.StatusForbidden || out.Header.Get("Location") != "" {
		t.Fatalf("non-member: %d, Location=%q: no link may be handed out", out.StatusCode, out.Header.Get("Location"))
	}
	if anon := get(""); anon.StatusCode != http.StatusUnauthorized || anon.Header.Get("Location") != "" {
		t.Fatalf("anonymous: %d", anon.StatusCode)
	}

	// The link itself serves the bytes.
	direct, err := http.Get(loc)
	if err != nil {
		t.Fatal(err)
	}
	defer direct.Body.Close()
	if b, _ := io.ReadAll(direct.Body); string(b) != "secret attachment" {
		t.Fatalf("presigned link returned %q", b)
	}
}

// createPublicChannel makes a channel owned by token and returns its ID.
func createPublicChannel(t *testing.T, srv *httptest.Server, token, name string) string {
	t.Helper()
	resp := mustDo(t, newJSONReq(t, http.MethodPost, srv.URL+"/api/channels", token, jsonBody(t, api.CreateChannelRequest{Name: name, IsPrivate: false})))
	var ch map[string]any
	decodeJSON(t, resp, &ch)
	return ch["id"].(string)
}
