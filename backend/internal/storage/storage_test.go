package storage_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"cove/backend/internal/storage"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

// newFakeS3 starts an in-process S3 on 127.0.0.1 (httptest) with one bucket.
func newFakeS3(t *testing.T, bucket string) (endpoint string, backend *s3mem.Backend) {
	t.Helper()
	backend = s3mem.New()
	if err := backend.CreateBucket(bucket); err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(gofakes3.New(backend).Server())
	t.Cleanup(ts.Close)
	return strings.TrimPrefix(ts.URL, "http://"), backend
}

func newS3(t *testing.T, prefix string) *storage.S3Storage {
	t.Helper()
	endpoint, _ := newFakeS3(t, "cove-test")
	s, err := storage.NewS3(storage.S3Config{
		Endpoint: endpoint, Bucket: "cove-test", Region: "us-east-1",
		AccessKey: "test-access", SecretKey: "test-secret", UseSSL: false, Prefix: prefix,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFileSystemBlobStorage(t *testing.T) {
	runBlobSuite(t, func(t *testing.T) storage.BlobStorage {
		return &storage.FileSystemStorage{BaseDir: t.TempDir() + "/uploads"}
	})
}

func TestS3BlobStorage(t *testing.T) {
	runBlobSuite(t, func(t *testing.T) storage.BlobStorage { return newS3(t, "cove/") })
}

func TestS3BlobStorageWithoutPrefix(t *testing.T) {
	runBlobSuite(t, func(t *testing.T) storage.BlobStorage { return newS3(t, "") })
}

func read(t *testing.T, rc io.ReadCloser, err error) []byte {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// runBlobSuite is the contract every BlobStorage backend must meet.
func runBlobSuite(t *testing.T, factory func(t *testing.T) storage.BlobStorage) {
	t.Run("SaveOpenStat", func(t *testing.T) {
		s := factory(t)
		data := []byte("client-encrypted bytes")
		path, n, err := s.Save("11111111-1111-4111-8111-111111111111", bytes.NewReader(data))
		if err != nil || n != int64(len(data)) {
			t.Fatalf("Save: %q %d %v", path, n, err)
		}
		rc, err := s.Open(path)
		if got := read(t, rc, err); !bytes.Equal(got, data) {
			t.Fatalf("read back %q", got)
		}
		info, err := s.Stat(path)
		if err != nil || info.Size != int64(len(data)) {
			t.Fatalf("Stat: %+v %v", info, err)
		}
		if info.ModTime.IsZero() {
			t.Fatal("Stat gave no modification time")
		}
	})

	t.Run("RangeReads", func(t *testing.T) {
		s := factory(t)
		data := make([]byte, 300_000)
		_, _ = rand.Read(data)
		path, _, err := s.Save("22222222-2222-4222-8222-222222222222", bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		rs, info, err := s.OpenSeeker(path)
		if err != nil {
			t.Fatal(err)
		}
		defer rs.Close()
		if info.Size != int64(len(data)) {
			t.Fatalf("size %d", info.Size)
		}
		if _, err := rs.Seek(123_456, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 1000)
		if _, err := io.ReadFull(rs, buf); err != nil || !bytes.Equal(buf, data[123_456:124_456]) {
			t.Fatalf("range read wrong: %v", err)
		}
		if pos, err := rs.Seek(-10, io.SeekEnd); err != nil || pos != int64(len(data))-10 {
			t.Fatalf("Seek from end: %d %v", pos, err)
		}
		tail, _ := io.ReadAll(rs)
		if !bytes.Equal(tail, data[len(data)-10:]) {
			t.Fatal("tail read wrong")
		}
		// http.ServeContent depends on exactly this: serving a Range request.
		rr := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/x", nil)
		req.Header.Set("Range", "bytes=1000-1999")
		rs2, info2, _ := s.OpenSeeker(path)
		defer rs2.Close()
		http.ServeContent(rr, req, "", info2.ModTime, rs2)
		if rr.Code != http.StatusPartialContent || !bytes.Equal(rr.Body.Bytes(), data[1000:2000]) {
			t.Fatalf("ServeContent range: %d, %d bytes", rr.Code, rr.Body.Len())
		}
	})

	t.Run("LargeUploadOfUnknownLength", func(t *testing.T) {
		s := factory(t)
		data := make([]byte, 20<<20) // more than one 16 MiB part
		_, _ = rand.Read(data)
		path, n, err := s.Save("33333333-3333-4333-8333-333333333333", io.MultiReader(bytes.NewReader(data)))
		if err != nil || n != int64(len(data)) {
			t.Fatalf("Save: %d %v", n, err)
		}
		rc, err := s.Open(path)
		if got := read(t, rc, err); !bytes.Equal(got, data) {
			t.Fatal("a 20 MB blob came back different")
		}
	})

	t.Run("MissingBlob", func(t *testing.T) {
		s := factory(t)
		if _, err := s.Open("cove/44444444-4444-4444-8444-444444444444"); !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("Open of a missing blob: %v, want ErrNotExist", err)
		}
		if _, _, err := s.OpenSeeker("44444444-4444-4444-8444-444444444444"); !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("OpenSeeker of a missing blob: %v", err)
		}
		if _, err := s.Stat("44444444-4444-4444-8444-444444444444"); !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("Stat of a missing blob: %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		s := factory(t)
		path, _, _ := s.Save("55555555-5555-4555-8555-555555555555", strings.NewReader("x"))
		if err := s.Delete(path); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Open(path); !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("a deleted blob can still be opened: %v", err)
		}
		if err := s.Delete(path); err != nil && !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("deleting twice: %v", err)
		}
	})

	t.Run("IDsCannotEscape", func(t *testing.T) {
		s := factory(t)
		for _, id := range []string{"", ".", "..", "../x", "a/b", `a\b`} {
			if _, _, err := s.Save(id, strings.NewReader("x")); err == nil {
				t.Errorf("Save accepted the id %q", id)
			}
		}
		if _, err := s.Open("../../etc/passwd"); err == nil || errors.Is(err, nil) {
			// resolves to the blob named "passwd", which does not exist
			if !errors.Is(err, storage.ErrNotExist) {
				t.Errorf("Open of a traversal path: %v", err)
			}
		}
	})

	t.Run("PathsResolveByID", func(t *testing.T) {
		s := factory(t)
		id := "66666666-6666-4666-8666-666666666666"
		_, _, _ = s.Save(id, strings.NewReader("by id"))
		// A path stored by another backend or another directory still finds the blob: only the last element counts.
		for _, p := range []string{id, "some/old/dir/" + id, `C:\old\uploads\` + id, "./data/uploads/" + id} {
			rc, err := s.Open(p)
			if got := read(t, rc, err); string(got) != "by id" {
				t.Fatalf("path %q gave %q", p, got)
			}
		}
	})

	t.Run("ListAndWipe", func(t *testing.T) {
		s := factory(t)
		ids := []string{"77777777-7777-4777-8777-777777777777", "88888888-8888-4888-8888-888888888888"}
		for _, id := range ids {
			if _, _, err := s.Save(id, strings.NewReader("data-"+id)); err != nil {
				t.Fatal(err)
			}
		}
		var got []string
		sizes := map[string]int64{}
		if err := s.List(func(id string, size int64) error { got = append(got, id); sizes[id] = size; return nil }); err != nil {
			t.Fatal(err)
		}
		sort.Strings(got)
		if strings.Join(got, ",") != strings.Join(ids, ",") || sizes[ids[0]] != int64(len("data-"+ids[0])) {
			t.Fatalf("List returned %v %v", got, sizes)
		}
		if err := s.Wipe(); err != nil {
			t.Fatal(err)
		}
		got = nil
		_ = s.List(func(id string, _ int64) error { got = append(got, id); return nil })
		if len(got) != 0 {
			t.Fatalf("Wipe left %v", got)
		}
		if _, err := s.Stat(ids[0]); !errors.Is(err, storage.ErrNotExist) {
			t.Fatalf("blob survived Wipe: %v", err)
		}
	})

	t.Run("Check", func(t *testing.T) {
		if err := factory(t).Check(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestS3ObjectKeysAreStablePrefixPlusID(t *testing.T) {
	endpoint, backend := newFakeS3(t, "cove-test")
	s, _ := storage.NewS3(storage.S3Config{Endpoint: endpoint, Bucket: "cove-test", AccessKey: "a", SecretKey: "b", Prefix: "cove/"})
	id := "99999999-9999-4999-8999-999999999999"
	path, _, err := s.Save(id, strings.NewReader("x"))
	if err != nil || path != "cove/"+id {
		t.Fatalf("Save returned %q, %v: the stored path must be the object key", path, err)
	}
	if _, err := backend.HeadObject("cove-test", "cove/"+id); err != nil {
		t.Fatalf("the object is not stored under <prefix><id>: %v", err)
	}
}

func TestS3WipeWithoutPrefixTouchesOnlyCoveBlobs(t *testing.T) {
	endpoint, backend := newFakeS3(t, "cove-test")
	s, _ := storage.NewS3(storage.S3Config{Endpoint: endpoint, Bucket: "cove-test", AccessKey: "a", SecretKey: "b"})
	_, _, _ = s.Save("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa", strings.NewReader("ours"))
	if _, err := backend.PutObject("cove-test", "someone-elses-file.txt", nil, bytes.NewReader([]byte("theirs")), 6, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Wipe(); err != nil {
		t.Fatal(err)
	}
	if _, err := backend.HeadObject("cove-test", "someone-elses-file.txt"); err != nil {
		t.Fatalf("Wipe removed an object that is not a Cove blob: %v", err)
	}
	if _, err := s.Stat("aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"); !errors.Is(err, storage.ErrNotExist) {
		t.Fatalf("the Cove blob was not wiped: %v", err)
	}
}

func TestS3CheckReportsMissingBucket(t *testing.T) {
	endpoint, _ := newFakeS3(t, "other")
	s, _ := storage.NewS3(storage.S3Config{Endpoint: endpoint, Bucket: "missing", AccessKey: "a", SecretKey: "b"})
	err := s.Check()
	if err == nil || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("Check on a missing bucket: %v", err)
	}
}

func TestS3PresignGet(t *testing.T) {
	s := newS3(t, "cove/")
	path, _, _ := s.Save("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", strings.NewReader("presigned bytes"))
	link, err := s.PresignGet(path, 5*time.Minute, url.Values{"Content-Type": {"application/pdf"}, "Content-Disposition": {"attachment"}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(link)
	q := u.Query()
	if q.Get("X-Amz-Expires") != "300" || q.Get("response-content-disposition") != "attachment" || q.Get("response-content-type") != "application/pdf" {
		t.Fatalf("unexpected presigned query: %v", q)
	}
	resp, err := http.Get(link)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 || string(body) != "presigned bytes" {
		t.Fatalf("presigned GET: %d %q", resp.StatusCode, body)
	}
}

func TestValidateS3Config(t *testing.T) {
	ok := storage.S3Config{Bucket: "b", AccessKey: "a", SecretKey: "s"}
	if err := storage.ValidateS3Config(ok); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*storage.S3Config){
		"no bucket":  func(c *storage.S3Config) { c.Bucket = "" },
		"no keys":    func(c *storage.S3Config) { c.AccessKey = "" },
		"bad sse":    func(c *storage.S3Config) { c.SSE = "aws:kms" },
		"bad scheme": func(c *storage.S3Config) { c.Endpoint = "ftp://x" },
		"bad host":   func(c *storage.S3Config) { c.Endpoint = "http://" },
	} {
		c := ok
		mut(&c)
		if storage.ValidateS3Config(c) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestIDOf(t *testing.T) {
	for in, want := range map[string]string{
		"abc": "abc", "cove/abc": "cove/abc"[5:], "./data/uploads/abc": "abc", `C:\x\abc`: "abc", "dir/abc/": "abc",
	} {
		if got := storage.IDOf(in); got != want {
			t.Errorf("IDOf(%q) = %q, want %q", in, got, want)
		}
	}
}
