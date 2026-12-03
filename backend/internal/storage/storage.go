// Package storage keeps uploaded files. Cove stores only client-encrypted bytes here (the server never sees file
// contents in the clear), on the local disk by default or in any S3-compatible object store.
package storage

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ErrNotExist is what Open, Stat and OpenSeeker return (wrapped) for a blob that is not there.
var ErrNotExist = fs.ErrNotExist

// Info describes one stored blob.
type Info struct {
	Size    int64
	ModTime time.Time
	// ETag identifies this version of the blob when the backend knows it (S3); empty otherwise.
	ETag string
}

// ReadSeekCloser is a blob opened for random access, so HTTP Range requests work.
type ReadSeekCloser interface {
	io.Reader
	io.Seeker
	io.Closer
}

// BlobStorage defines how binary assets (files, voice notes, sticker images) are persisted.
//
// The "path" a blob is known by is whatever Save returned and the database stored. Backends resolve a path to a blob by
// its last element only (the blob's ID), so records stay valid when the upload directory moves or when the files are
// copied between backends with "cove-server migrate-files": the ID is the same everywhere.
type BlobStorage interface {
	Save(id string, r io.Reader) (string, int64, error) // Returns relative storage path, size, and error
	Open(path string) (io.ReadCloser, error)
	// OpenSeeker opens a blob for random access and says how big it is and when it changed.
	OpenSeeker(path string) (ReadSeekCloser, Info, error)
	Stat(path string) (Info, error)
	Delete(path string) error
	// Wipe removes every stored blob. Used by the admin "reset server" action.
	Wipe() error
	// Check says whether the backend is usable right now, for the readiness probe.
	Check() error
	// Kind is the backend's name in the configuration: "local" or "s3".
	Kind() string
	// List calls fn for every stored blob (by ID), for migration between backends.
	List(fn func(id string, size int64) error) error
}

// Presigner is implemented by backends that can hand out a short-lived direct download link, so the bytes do not have
// to flow through the Cove server. headers are response headers the link forces (Content-Type, Content-Disposition).
type Presigner interface {
	PresignGet(path string, ttl time.Duration, headers url.Values) (string, error)
}

// LocalFiler is implemented by backends whose blobs are ordinary files, so tools such as ffmpeg can read them in
// place instead of from a temporary copy.
type LocalFiler interface {
	LocalPath(path string) (string, bool)
}

// IDOf returns the blob ID a stored path refers to: its last element, whatever separator the path uses.
func IDOf(path string) string {
	path = strings.TrimRight(path, `/\`)
	if i := strings.LastIndexAny(path, `/\`); i >= 0 {
		path = path[i+1:]
	}
	return path
}

// validID rejects IDs that could escape the storage directory or prefix.
func validID(id string) error {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, `/\`) || strings.ContainsRune(id, 0) {
		return fmt.Errorf("storage: invalid blob id %q", id)
	}
	return nil
}

// FileSystemStorage implements BlobStorage using the local disk.
type FileSystemStorage struct {
	BaseDir string
}

var (
	_ BlobStorage = (*FileSystemStorage)(nil)
	_ LocalFiler  = (*FileSystemStorage)(nil)
)

// Kind implements BlobStorage.
func (s *FileSystemStorage) Kind() string { return "local" }

// resolve maps a stored path to the file in BaseDir.
func (s *FileSystemStorage) resolve(path string) (string, error) {
	id := IDOf(path)
	if err := validID(id); err != nil {
		return "", err
	}
	return filepath.Join(s.BaseDir, id), nil
}

// LocalPath implements LocalFiler.
func (s *FileSystemStorage) LocalPath(path string) (string, bool) {
	p, err := s.resolve(path)
	return p, err == nil
}

func (s *FileSystemStorage) Save(id string, r io.Reader) (string, int64, error) {
	if err := validID(id); err != nil {
		return "", 0, err
	}
	if err := os.MkdirAll(s.BaseDir, 0o700); err != nil {
		return "", 0, fmt.Errorf("storage: failed to create base dir: %w", err)
	}

	path := filepath.Join(s.BaseDir, id)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", 0, fmt.Errorf("storage: failed to create file: %w", err)
	}
	defer f.Close()

	n, err := io.Copy(f, r)
	if err != nil {
		f.Close()
		_ = os.Remove(path)
		return "", 0, fmt.Errorf("storage: failed to write data: %w", err)
	}

	return path, n, nil
}

func (s *FileSystemStorage) Open(path string) (io.ReadCloser, error) {
	p, err := s.resolve(path)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// OpenSeeker implements BlobStorage.
func (s *FileSystemStorage) OpenSeeker(path string) (ReadSeekCloser, Info, error) {
	p, err := s.resolve(path)
	if err != nil {
		return nil, Info{}, err
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, Info{}, err
	}
	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, Info{}, err
	}
	return f, Info{Size: fi.Size(), ModTime: fi.ModTime()}, nil
}

// Stat implements BlobStorage.
func (s *FileSystemStorage) Stat(path string) (Info, error) {
	p, err := s.resolve(path)
	if err != nil {
		return Info{}, err
	}
	fi, err := os.Stat(p)
	if err != nil {
		return Info{}, err
	}
	return Info{Size: fi.Size(), ModTime: fi.ModTime()}, nil
}

func (s *FileSystemStorage) Delete(path string) error {
	p, err := s.resolve(path)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

// Wipe removes every stored blob. Used by the admin "reset server" action.
func (s *FileSystemStorage) Wipe() error {
	entries, err := os.ReadDir(s.BaseDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("storage: list %s: %w", s.BaseDir, err)
	}
	for _, e := range entries {
		if err := os.RemoveAll(filepath.Join(s.BaseDir, e.Name())); err != nil {
			return fmt.Errorf("storage: remove %s: %w", e.Name(), err)
		}
	}
	return nil
}

// Check creates the directory when needed (the first upload would) and makes sure it is one.
func (s *FileSystemStorage) Check() error {
	if err := os.MkdirAll(s.BaseDir, 0o755); err != nil {
		return err
	}
	info, err := os.Stat(s.BaseDir)
	if err == nil && !info.IsDir() {
		err = fmt.Errorf("%s is not a directory", s.BaseDir)
	}
	return err
}

// List implements BlobStorage.
func (s *FileSystemStorage) List(fn func(id string, size int64) error) error {
	entries, err := os.ReadDir(s.BaseDir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		if err := fn(e.Name(), fi.Size()); err != nil {
			return err
		}
	}
	return nil
}
