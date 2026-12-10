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
	// Addressing says how the bucket goes into the URL: "auto" (or empty: virtual-hosted style for AWS, path style for
	// every other endpoint), "path" (https://host/bucket/key) or "virtual" (https://bucket.host/key).
	Addressing string
	// PublicEndpoint is the address browsers use to reach the service, when it differs from Endpoint (Cove talks to
	// "minio:9000" inside a Docker network, browsers to "https://files.example.com"). Only presigned download links
	// use it; it needs Region to be set, because nothing is sent to it from the server.
	PublicEndpoint string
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
	switch c.Addressing {
	case "", "auto", "path", "virtual":
	default:
		return fmt.Errorf("storage.s3.addressing must be \"auto\", \"path\" or \"virtual\", got %q", c.Addressing)
	}
	if _, _, err := splitEndpoint(c.Endpoint, c.UseSSL); err != nil {
		return err
	}
	if strings.TrimSpace(c.PublicEndpoint) != "" {
		if c.Region == "" {
			return errors.New("storage.s3.public_endpoint needs storage.s3.region (links for it are signed without asking the service)")
		}
		if _, _, err := splitEndpoint(c.PublicEndpoint, c.UseSSL); err != nil {
			return fmt.Errorf("public_endpoint: %w", err)
		}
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
		host = strings.TrimRight(endpoint, "/")
		if host == "" || strings.ContainsAny(host, "/?# ") {
			return "", false, fmt.Errorf("storage.s3.endpoint %q must be a host or host:port without a path", endpoint)
		}
		return host, useSSL, nil
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return "", false, fmt.Errorf("storage.s3.endpoint %q is not a valid host or URL", endpoint)
	}
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return "", false, fmt.Errorf("storage.s3.endpoint %q must not have a path or query: use just the scheme and host, for example https://s3.example.com", endpoint)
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
	signer *minio.Client // signs download links for PublicEndpoint; the same as client when there is none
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
	lookup := minio.BucketLookupAuto
	switch c.Addressing {
	case "path":
		lookup = minio.BucketLookupPath
	case "virtual":
		lookup = minio.BucketLookupDNS
	}
	cl, err := minio.New(host, &minio.Options{
		Creds:        credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""),
		Secure:       secure,
		Region:       c.Region,
		BucketLookup: lookup,
	})
	if err != nil {
		return nil, fmt.Errorf("storage: s3 client: %w", err)
	}
	s := &S3Storage{client: cl, signer: cl, bucket: c.Bucket, prefix: c.Prefix}
	if strings.TrimSpace(c.PublicEndpoint) != "" {
		phost, psecure, _ := splitEndpoint(c.PublicEndpoint, c.UseSSL)
		if s.signer, err = minio.New(phost, &minio.Options{
			Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: psecure, Region: c.Region, BucketLookup: lookup,
		}); err != nil {
			return nil, fmt.Errorf("storage: s3 public client: %w", err)
		}
	}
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
	// The context lives as long as the reader does: closing the reader cancels any request still in flight.
	ctx, cancel := context.WithCancel(context.Background())
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		cancel()
		return nil, Info{}, notExist(err)
	}
	st, err := obj.Stat() // GetObject is lazy: this is the request that finds out whether the object exists
	if err != nil {
		_ = obj.Close()
		cancel()
		return nil, Info{}, notExist(err)
	}
	return &s3Reader{Object: obj, cancel: cancel}, infoOf(st), nil
}

// s3Reader is an open object whose Close also releases its request context.
type s3Reader struct {
	*minio.Object
	cancel context.CancelFunc
}

func (r *s3Reader) Close() error {
	err := r.Object.Close()
	r.cancel()
	return err
}

// infoOf converts object metadata. minio-go strips the quotes from the ETag; HTTP wants them (http.ServeContent only
// recognises a quoted entity tag when it checks If-None-Match and If-Range).
func infoOf(st minio.ObjectInfo) Info {
	etag := st.ETag
	if etag != "" && !strings.HasPrefix(etag, `"`) && !strings.HasPrefix(etag, `W/"`) {
		etag = `"` + etag + `"`
	}
	return Info{Size: st.Size, ModTime: st.LastModified, ETag: etag}
}

// metaTimeout bounds the small requests (stat, delete, probe). Uploads and downloads of file bytes have no overall
// deadline: they end when the transfer ends or the connection stalls (the HTTP client times out waiting for headers).
const metaTimeout = 30 * time.Second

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
	ctx, cancel := context.WithTimeout(context.Background(), metaTimeout)
	defer cancel()
	st, err := s.client.StatObject(ctx, s.bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return Info{}, notExist(err)
	}
	return infoOf(st), nil
}

// Delete implements BlobStorage. Deleting a blob that is already gone succeeds, as S3 itself does.
func (s *S3Storage) Delete(path string) error {
	key, err := s.key(path)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), metaTimeout)
	defer cancel()
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("storage: delete from s3 failed: %w", err)
	}
	return nil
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
	u, err := s.signer.PresignedGetObject(context.Background(), s.bucket, key, ttl, params)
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

// CheckWritable proves the credentials can write and delete in the bucket, so a read-only key is reported at start-up
// and not on the first upload. It leaves nothing behind.
func (s *S3Storage) CheckWritable() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*metaTimeout)
	defer cancel()
	key := s.prefix + ".cove-write-test"
	body := strings.NewReader("ok")
	if _, err := s.client.PutObject(ctx, s.bucket, key, body, body.Size(), minio.PutObjectOptions{ServerSideEncryption: s.sse}); err != nil {
		return fmt.Errorf("s3 bucket %q is reachable but cannot be written to (does the access key have write permission?): %s", s.bucket, redact(err))
	}
	if err := s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("s3 bucket %q accepts uploads but not deletes (does the access key have delete permission?): %s", s.bucket, redact(err))
	}
	return nil
}

// redact keeps the access key out of messages: minio errors do not carry credentials, but a signed URL in one would.
func redact(err error) string {
	msg := err.Error()
	if i := strings.Index(msg, "X-Amz-Signature="); i >= 0 {
		msg = msg[:i] + "X-Amz-Signature=<redacted>"
	}
	return msg
}
