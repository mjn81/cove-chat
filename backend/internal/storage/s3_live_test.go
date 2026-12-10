package storage_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/storage"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// liveS3 returns S3 settings for a real S3-compatible server (MinIO, SeaweedFS, Garage, AWS...) taken from
// COVE_TEST_S3_ENDPOINT, COVE_TEST_S3_ACCESS_KEY and COVE_TEST_S3_SECRET_KEY, or skips the test when they are unset.
// The in-process fake does not check signatures or response overrides; this does. The bucket is created when
// missing and every test uses its own prefix.
func liveS3(t *testing.T) storage.S3Config {
	t.Helper()
	endpoint := os.Getenv("COVE_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("set COVE_TEST_S3_ENDPOINT, COVE_TEST_S3_ACCESS_KEY and COVE_TEST_S3_SECRET_KEY to test a real S3 server")
	}
	cfg := storage.S3Config{
		Endpoint:  endpoint,
		Bucket:    "cove-live-test",
		Region:    "us-east-1",
		AccessKey: os.Getenv("COVE_TEST_S3_ACCESS_KEY"),
		SecretKey: os.Getenv("COVE_TEST_S3_SECRET_KEY"),
		UseSSL:    os.Getenv("COVE_TEST_S3_SSL") == "1",
		Prefix:    "t" + strings.ReplaceAll(t.Name(), "/", "-") + "-" + time.Now().Format("150405.000000") + "/",
	}
	c, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""), Secure: cfg.UseSSL, Region: cfg.Region})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if ok, err := c.BucketExists(ctx, cfg.Bucket); err != nil {
		t.Fatalf("reach S3 server: %v", err)
	} else if !ok {
		if err := c.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{Region: cfg.Region}); err != nil {
			t.Fatalf("create bucket: %v", err)
		}
	}
	return cfg
}

func TestS3LiveBlobStorage(t *testing.T) {
	runBlobSuite(t, func(t *testing.T) storage.BlobStorage {
		s, err := storage.NewS3(liveS3(t))
		if err != nil {
			t.Fatal(err)
		}
		return s
	})
}

// TestS3LivePresignGet checks what the fake cannot: the server accepts the signature, honours the forced
// attachment and content type, and refuses a tampered link.
func TestS3LivePresignGet(t *testing.T) {
	s, err := storage.NewS3(liveS3(t))
	if err != nil {
		t.Fatal(err)
	}
	path, _, err := s.Save("cccccccc-cccc-4ccc-8ccc-cccccccccccc", strings.NewReader("live presigned bytes"))
	if err != nil {
		t.Fatal(err)
	}
	link, err := s.PresignGet(path, 5*time.Minute, url.Values{"Content-Type": {"application/pdf"}, "Content-Disposition": {"attachment"}})
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || string(body) != "live presigned bytes" {
		t.Fatalf("presigned GET: %d %q", resp.StatusCode, body)
	}
	if got := resp.Header.Get("Content-Disposition"); got != "attachment" {
		t.Errorf("Content-Disposition = %q, want attachment", got)
	}
	if got := resp.Header.Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q, want application/pdf", got)
	}

	u, _ := url.Parse(link)
	q := u.Query()
	q.Set("response-content-type", "text/html")
	u.RawQuery = q.Encode()
	tampered, err := http.Get(u.String())
	if err != nil {
		t.Fatal(err)
	}
	tampered.Body.Close()
	if tampered.StatusCode == http.StatusOK {
		t.Fatal("a presigned link with a changed content type must be refused")
	}
	if err := s.Wipe(); err != nil {
		t.Fatal(err)
	}
}

// TestS3LiveCheckWritableAndETag covers the start-up write probe and the quoted ETag against a real server.
func TestS3LiveCheckWritableAndETag(t *testing.T) {
	s, err := storage.NewS3(liveS3(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckWritable(); err != nil {
		t.Fatal(err)
	}
	path, _, err := s.Save("eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee", strings.NewReader("etag bytes"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := s.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(info.ETag, `"`) || !strings.HasSuffix(info.ETag, `"`) {
		t.Errorf("ETag %q is not quoted", info.ETag)
	}
	n := 0
	_ = s.List(func(string, int64) error { n++; return nil })
	if n != 1 {
		t.Errorf("%d objects under the prefix, want only the one saved (the write probe must clean up)", n)
	}
	if err := s.Wipe(); err != nil {
		t.Fatal(err)
	}
}
