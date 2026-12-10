package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cove/backend/internal/api"
	"cove/backend/internal/storage"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

func TestS3Files_ConditionalRequestsAndMissingObject(t *testing.T) {
	t.Parallel()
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
	srv := testServerWith(t, func(h *api.Handler) { h.Storage = s3 })
	defer srv.Close()
	owner := registerAndLogin(t, srv, "s3c_owner", "password123!")
	ch := createPublicChannel(t, srv, owner, "Conditional")
	fileID := uploadFile(t, srv, owner, ch, "video-ish bytes")

	resp := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, owner, nil))
	resp.Body.Close()
	etag := resp.Header.Get("ETag")
	if !strings.HasPrefix(etag, `"`) || resp.Header.Get("Accept-Ranges") != "bytes" || resp.Header.Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("playback headers: ETag=%q Accept-Ranges=%q Cache-Control=%q", etag, resp.Header.Get("Accept-Ranges"), resp.Header.Get("Cache-Control"))
	}

	req := newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, owner, nil)
	req.Header.Set("If-None-Match", etag)
	cond := mustDo(t, req)
	cond.Body.Close()
	if cond.StatusCode != http.StatusNotModified {
		t.Fatalf("If-None-Match with the current ETag: %d, want 304", cond.StatusCode)
	}

	// The object disappears from the bucket (someone cleaned it by hand): the file is "not found", not a server error.
	keys, err := backend.ListBucket("cove-test", nil, gofakes3Page())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range keys.Contents {
		if _, err := backend.DeleteObject("cove-test", c.Key); err != nil {
			t.Fatal(err)
		}
	}
	gone := mustDo(t, newJSONReq(t, http.MethodGet, srv.URL+"/api/files/"+fileID, owner, nil))
	gone.Body.Close()
	if gone.StatusCode != http.StatusNotFound {
		t.Fatalf("download of a missing object: %d, want 404", gone.StatusCode)
	}
}

func gofakes3Page() gofakes3.ListBucketPage { return gofakes3.ListBucketPage{} }
