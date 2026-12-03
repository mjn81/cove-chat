package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/encrypt"
)

// S3Config configures S3Storage. It works with AWS S3 and with any S3-compatible service (MinIO, Ceph RGW,
// Cloudflare R2, Garage, ...).
type S3Config struct {
	// Endpoint is the service host, "host" or "host:port", or a URL whose scheme overrides UseSSL. Empty means AWS
	// ("s3.amazonaws.com").
	Endpoint string
	Bucket   string
	Region   string
	// AccessKey and SecretKey are never logged.
	AccessKey string
	SecretKey string
	UseSSL    bool
	// Prefix is put in front of every object key; objects are named "<Prefix><id>".
	Prefix string
	// SSE asks the service to encrypt objects at rest: "" (the service default) or "AES256" (SSE-S3).
	SSE string
}

// ValidateS3Config checks what can be checked without connecting.
func ValidateS3Config(c S3Config) error {
	if strings.TrimSpace(c.Bucket) == "" {
		return errors.New("storage.s3.bucket is empty")
	}
	if c.AccessKey == "" || c.SecretKey == "" {
		return errors.New("storage.s3 needs an access key and a secret key: set access_key and secret_key in config.toml, or COVE_S3_ACCESS_KEY and COVE_S3_SECRET_KEY")
	}
	switch c.SSE {
	case "", "AES256":
	default:
		return fmt.Errorf("storage.s3.sse must be empty or \"AES256\", got %q", c.SSE)
	}
	if _, _, err := splitEndpoint(c.Endpoint, c.UseSSL); err != nil {
		return err
	}
	return nil
}

// splitEndpoint turns the configured endpoint into the "host[:port]" minio wants and whether to use TLS.
func splitEndpoint(endpoint string, useSSL bool) (host string, secure bool, err error) {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return "s3.amazonaws.com", true, nil
	}
	if !strings.Contains(endpoint, "://") {
		return strings.TrimRight(endpoint, "/"), useSSL, nil
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return "", false, fmt.Errorf("storage.s3.endpoint %q is not a valid host or URL", endpoint)
	}
	switch u.Scheme {
	case "http":
		return u.Host, false, nil
	case "https":
		return u.Host, true, nil
	}
	return "", false, fmt.Errorf("storage.s3.endpoint must start with http:// or https://, got %q", u.Scheme)
}

// S3Storage implements BlobStorage on an S3-compatible bucket.
type S3Storage struct {
	client *minio.Client
	bucket string
	prefix string
	sse    encrypt.ServerSide

	checkMu   sync.Mutex
	checkedAt time.Time
	checkErr  error
}

var (
	_ BlobStorage = (*S3Storage)(nil)
	_ Presigner   = (*S3Storage)(nil)
)

// NewS3 builds the client. It does not contact the service; call Check to find out whether the bucket is reachable.
func NewS3(c S3Config) (*S3Storage, error) {
	if err := ValidateS3Config(c); err != nil {
		return nil, err
	}
	host, secure, _ := splitEndpoint(c.Endpoint, c.UseSSL)
	cl, err := minio.New(host, &minio.Options{
		Creds:  credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""),
		Secure: secure,
		Region: c.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: s3 client: %w", err)
	}
	s := &S3Storage{client: cl, bucket: c.Bucket, prefix: c.Prefix}
	if c.SSE == "AES256" {
		s.sse = encrypt.NewSSE()
	}
	return s, nil
}

// Kind implements BlobStorage.
func (s *S3Storage) Kind() string { return "s3" }

// key is the object key of the blob a stored path refers to: "<prefix><id>".
func (s *S3Storage) key(path string) (string, error) {
	id := IDOf(path)
	if err := validID(id); err != nil {
		return "", err
	}
	return s.prefix + id, nil
}

func notExist(err error) error {
	if err == nil {
		return nil
	}
	switch minio.ToErrorResponse(err).Code {
	case "NoSuchKey", "NotFound", "NoSuchObject":
		return fmt.Errorf("storage: %w", ErrNotExist)
	}
	return err
}

// Save implements BlobStorage. The returned path is the object key.
func (s *S3Storage) Save(id string, r io.Reader) (string, int64, error) {
	if err := validID(id); err != nil {
		return "", 0, err
	}
	key := s.prefix + id
	info, err := s.client.PutObject(context.Background(), s.bucket, key, r, -1, minio.PutObjectOptions{
		ContentType:          "application/octet-stream",
		ServerSideEncryption: s.sse,
		PartSize:             16 << 20,
	})
	if err != nil {
		return "", 0, fmt.Errorf("storage: upload to s3 failed: %w", err)
	}
	return key, info.Size, nil
}

// OpenSeeker implements BlobStorage. The returned object reads lazily with HTTP range requests.
func (s *S3Storage) OpenSeeker(path string) (ReadSeekCloser, Info, error) {
	key, err := s.key(path)
	if err != nil {
		return nil, Info{}, err
	}
	obj, err := s.client.GetObject(context.Background(), s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, Info{}, notExist(err)
	}
	st, err := obj.Stat() // GetObject is lazy: this is the request that finds out whether the object exists
	if err != nil {
		_ = obj.Close()
		return nil, Info{}, notExist(err)
	}
	return obj, Info{Size: st.Size, ModTime: st.LastModified, ETag: st.ETag}, nil
}

// Open implements BlobStorage.
func (s *S3Storage) Open(path string) (io.ReadCloser, error) {
	rs, _, err := s.OpenSeeker(path)
	if err != nil {
		return nil, err
	}
	return rs, nil
}

// Stat implements BlobStorage.
func (s *S3Storage) Stat(path string) (Info, error) {
	key, err := s.key(path)
	if err != nil {
		return Info{}, err
	}
	st, err := s.client.StatObject(context.Background(), s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return Info{}, notExist(err)
	}
	return Info{Size: st.Size, ModTime: st.LastModified, ETag: st.ETag}, nil
}

// Delete implements BlobStorage. Deleting a blob that is already gone succeeds, as S3 itself does.
func (s *S3Storage) Delete(path string) error {
	key, err := s.key(path)
	if err != nil {
		return err
	}
	return s.client.RemoveObject(context.Background(), s.bucket, key, minio.RemoveObjectOptions{})
}

// PresignGet implements Presigner. headers become response-content-* parameters, so the service answers with the
// same Content-Type and Content-Disposition the server would have set itself.
func (s *S3Storage) PresignGet(path string, ttl time.Duration, headers url.Values) (string, error) {
	key, err := s.key(path)
	if err != nil {
		return "", err
	}
	params := url.Values{}
	if v := headers.Get("Content-Type"); v != "" {
		params.Set("response-content-type", v)
	}
	if v := headers.Get("Content-Disposition"); v != "" {
		params.Set("response-content-disposition", v)
	}
	u, err := s.client.PresignedGetObject(context.Background(), s.bucket, key, ttl, params)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

// uuidName matches the IDs Cove gives blobs; Wipe on an unprefixed bucket touches nothing else.
var uuidName = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Wipe removes every blob under the prefix. On a bucket used without a prefix it removes only objects named like Cove
// blobs, so a shared bucket's other content is never touched.
func (s *S3Storage) Wipe() error {
	ctx := context.Background()
	keys := make(chan minio.ObjectInfo)
	var listErr error
	go func() {
		defer close(keys)
		for o := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: s.prefix, Recursive: true}) {
			if o.Err != nil {
				listErr = o.Err
				return
			}
			if s.prefix == "" && !uuidName.MatchString(strings.TrimSuffix(o.Key, ".transcoded.mp4")) {
				continue
			}
			keys <- o
		}
	}()
	var firstErr error
	for e := range s.client.RemoveObjects(ctx, s.bucket, keys, minio.RemoveObjectsOptions{}) {
		if firstErr == nil && e.Err != nil {
			firstErr = fmt.Errorf("storage: remove %s: %w", e.ObjectName, e.Err)
		}
	}
	if listErr != nil {
		return fmt.Errorf("storage: list s3 objects: %w", listErr)
	}
	return firstErr
}

// List implements BlobStorage.
func (s *S3Storage) List(fn func(id string, size int64) error) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for o := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Prefix: s.prefix, Recursive: true}) {
		if o.Err != nil {
			return fmt.Errorf("storage: list s3 objects: %w", o.Err)
		}
		id := strings.TrimPrefix(o.Key, s.prefix)
		if validID(id) != nil {
			continue // a key in a sub-folder is not one of ours
		}
		if err := fn(id, o.Size); err != nil {
			return err
		}
	}
	return nil
}

// Check says whether the bucket exists and answers. The answer is cached for ten seconds, because the readiness probe
// is polled often.
func (s *S3Storage) Check() error {
	s.checkMu.Lock()
	defer s.checkMu.Unlock()
	if !s.checkedAt.IsZero() && time.Since(s.checkedAt) < 10*time.Second {
		return s.checkErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ok, err := s.client.BucketExists(ctx, s.bucket)
	switch {
	case err != nil:
		s.checkErr = fmt.Errorf("s3 bucket %q is not reachable: %s", s.bucket, redact(err))
	case !ok:
		s.checkErr = fmt.Errorf("s3 bucket %q does not exist (Cove never creates it: create it first)", s.bucket)
	default:
		s.checkErr = nil
	}
	s.checkedAt = time.Now()
	return s.checkErr
}

// redact keeps the access key out of messages: minio errors do not carry credentials, but a signed URL in one would.
func redact(err error) string {
	msg := err.Error()
	if i := strings.Index(msg, "X-Amz-Signature="); i >= 0 {
		msg = msg[:i] + "X-Amz-Signature=<redacted>"
	}
	return msg
}
