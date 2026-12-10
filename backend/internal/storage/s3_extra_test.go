package storage_test

import (
	"strings"
	"testing"
	"time"

	"cove/backend/internal/storage"
)

func TestValidateS3ConfigEndpointsAndOptions(t *testing.T) {
	ok := storage.S3Config{Bucket: "b", AccessKey: "a", SecretKey: "s"}
	bad := map[string]func(*storage.S3Config){
		"url with a path":                  func(c *storage.S3Config) { c.Endpoint = "https://s3.example.com/bucket" },
		"host with a path":                 func(c *storage.S3Config) { c.Endpoint = "s3.example.com/bucket" },
		"bad addressing":                   func(c *storage.S3Config) { c.Addressing = "dns" },
		"public endpoint without a region": func(c *storage.S3Config) { c.PublicEndpoint = "files.example.com" },
	}
	for name, mut := range bad {
		c := ok
		mut(&c)
		if storage.ValidateS3Config(c) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	good := map[string]func(*storage.S3Config){
		"host:port":       func(c *storage.S3Config) { c.Endpoint = "minio:9000" },
		"url with slash":  func(c *storage.S3Config) { c.Endpoint = "https://acct.r2.cloudflarestorage.com/" },
		"path addressing": func(c *storage.S3Config) { c.Addressing = "path" },
		"public endpoint": func(c *storage.S3Config) { c.PublicEndpoint = "https://files.example.com"; c.Region = "auto" },
	}
	for name, mut := range good {
		c := ok
		mut(&c)
		if err := storage.ValidateS3Config(c); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestS3ETagIsQuotedForHTTP(t *testing.T) {
	s := newS3(t, "cove/")
	path, _, _ := s.Save("cccccccc-cccc-4ccc-8ccc-cccccccccccc", strings.NewReader("etag"))
	info, err := s.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(info.ETag) < 3 || !strings.HasPrefix(info.ETag, `"`) || !strings.HasSuffix(info.ETag, `"`) {
		t.Fatalf("ETag %q is not a quoted entity tag", info.ETag)
	}
	rs, oinfo, err := s.OpenSeeker(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rs.Close() }()
	if oinfo.ETag != info.ETag {
		t.Fatalf("OpenSeeker ETag %q, Stat ETag %q", oinfo.ETag, info.ETag)
	}
}

func TestS3CheckWritable(t *testing.T) {
	s := newS3(t, "cove/")
	if err := s.CheckWritable(); err != nil {
		t.Fatal(err)
	}
	n := 0
	_ = s.List(func(string, int64) error { n++; return nil })
	if n != 0 {
		t.Fatalf("the write test left %d objects behind", n)
	}
	endpoint, _ := newFakeS3(t, "other")
	missing, _ := storage.NewS3(storage.S3Config{Endpoint: endpoint, Bucket: "missing", AccessKey: "a", SecretKey: "b"})
	if err := missing.CheckWritable(); err == nil || !strings.Contains(err.Error(), "cannot be written") {
		t.Fatalf("CheckWritable on a missing bucket: %v", err)
	}
}

func TestS3PresignUsesPublicEndpoint(t *testing.T) {
	endpoint, _ := newFakeS3(t, "cove-test")
	s, err := storage.NewS3(storage.S3Config{
		Endpoint: endpoint, Bucket: "cove-test", Region: "us-east-1", AccessKey: "a", SecretKey: "b",
		PublicEndpoint: "https://files.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	link, err := s.PresignGet("dddddddd-dddd-4ddd-8ddd-dddddddddddd", time.Minute, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(link, "https://files.example.com/cove-test/") {
		t.Fatalf("link %q does not point at the public endpoint", link)
	}
	// Uploads and everything else still go to the private endpoint.
	if _, _, err := s.Save("dddddddd-dddd-4ddd-8ddd-dddddddddddd", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
}

func TestS3PathStyleAddressing(t *testing.T) {
	endpoint, _ := newFakeS3(t, "cove-test")
	s, err := storage.NewS3(storage.S3Config{Endpoint: endpoint, Bucket: "cove-test", AccessKey: "a", SecretKey: "b", Addressing: "path"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check(); err != nil {
		t.Fatal(err)
	}
}
