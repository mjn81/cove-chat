package engine

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
)

// PortableMagic starts every portable backup. The Badger stream format never starts with it (it starts with a length
// varint of a protobuf), so a reader can tell the two apart from the first bytes.
const PortableMagic = "COVEKV1\n"

// The portable backup format, used by engines whose database has no stream format of its own:
//
//	"COVEKV1\n"
//	repeated: uvarint(len(key)+1) key uvarint(len(value)) value
//	uvarint(0)                                   end of records
//	uint64 big-endian record count
//	32 bytes SHA-256 over everything before the count (magic, records and the end marker)
//
// Everything is plaintext JSON values under their keys; the backup file itself is encrypted by the admin panel
// before it leaves the server, exactly like a Badger backup.

// WritePortable writes every key of r (normally a View snapshot) in the portable format.
func WritePortable(w io.Writer, r Reader) error {
	h := sha256.New()
	bw := bufio.NewWriterSize(io.MultiWriter(w, h), 1<<20)
	if _, err := bw.WriteString(PortableMagic); err != nil {
		return err
	}
	var count uint64
	var lenBuf [binary.MaxVarintLen64]byte
	putLen := func(n uint64) error {
		_, err := bw.Write(lenBuf[:binary.PutUvarint(lenBuf[:], n)])
		return err
	}
	err := r.Scan(nil, ScanOpts{}, func(k, v []byte) error {
		if err := putLen(uint64(len(k)) + 1); err != nil {
			return err
		}
		if _, err := bw.Write(k); err != nil {
			return err
		}
		if err := putLen(uint64(len(v))); err != nil {
			return err
		}
		if _, err := bw.Write(v); err != nil {
			return err
		}
		count++
		return nil
	})
	if err != nil {
		return err
	}
	if err := putLen(0); err != nil {
		return err
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	var trailer [8 + sha256.Size]byte
	binary.BigEndian.PutUint64(trailer[:8], count)
	copy(trailer[8:], h.Sum(nil))
	_, err = w.Write(trailer[:])
	return err
}

// ReadPortable reads a portable backup and calls apply with batches of pairs, in file order. It returns an error when
// the stream is damaged or its count or SHA-256 does not match, but apply has already seen the pairs by then, so the
// caller should run it inside a transaction it can roll back, or into an empty database.
func ReadPortable(r io.Reader, apply func(batch []KV) error) error {
	h := sha256.New()
	raw := bufio.NewReaderSize(r, 1<<20)
	br := &hashingReader{r: raw, h: h}
	magic := make([]byte, len(PortableMagic))
	if _, err := io.ReadFull(br, magic); err != nil || string(magic) != PortableMagic {
		return errors.New("engine: not a Cove portable backup (missing COVEKV1 header)")
	}
	const batchSize = 500
	batch := make([]KV, 0, batchSize)
	var count uint64
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		err := apply(batch)
		batch = batch[:0]
		return err
	}
	for {
		kl, err := binary.ReadUvarint(br)
		if err != nil {
			return fmt.Errorf("engine: backup is truncated: %w", err)
		}
		if kl == 0 {
			break
		}
		key := make([]byte, kl-1)
		if _, err := io.ReadFull(br, key); err != nil {
			return fmt.Errorf("engine: backup is truncated: %w", err)
		}
		vl, err := binary.ReadUvarint(br)
		if err != nil {
			return fmt.Errorf("engine: backup is truncated: %w", err)
		}
		if vl > 1<<31 {
			return errors.New("engine: backup is damaged (implausible value size)")
		}
		val := make([]byte, vl)
		if _, err := io.ReadFull(br, val); err != nil {
			return fmt.Errorf("engine: backup is truncated: %w", err)
		}
		batch = append(batch, KV{Key: key, Value: val})
		count++
		if len(batch) == batchSize {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	sum := h.Sum(nil) // everything up to and including the end marker has been read, and nothing after it
	var trailer [8 + sha256.Size]byte
	if _, err := io.ReadFull(raw, trailer[:]); err != nil {
		return fmt.Errorf("engine: backup has no trailer: %w", err)
	}
	if binary.BigEndian.Uint64(trailer[:8]) != count || !bytes.Equal(trailer[8:], sum) {
		return errors.New("engine: backup checksum mismatch, the file is damaged")
	}
	return nil
}

// hashingReader hashes exactly the bytes the caller consumes (not the read-ahead of the buffer underneath), so the
// trailer that follows the records is not part of the sum.
type hashingReader struct {
	r *bufio.Reader
	h hash.Hash
}

func (x *hashingReader) Read(p []byte) (int, error) {
	n, err := x.r.Read(p)
	x.h.Write(p[:n])
	return n, err
}

func (x *hashingReader) ReadByte() (byte, error) {
	b, err := x.r.ReadByte()
	if err == nil {
		x.h.Write([]byte{b})
	}
	return b, err
}

// KV is one key and value.
type KV struct{ Key, Value []byte }

// Digest is a fingerprint of a whole database: how many pairs it holds and a SHA-256 over them in key order. Two
// databases with equal digests hold the same data, whatever engine they run on.
type Digest struct {
	Count uint64
	Sum   [sha256.Size]byte
}

func (d Digest) String() string { return fmt.Sprintf("%d keys, sha256 %x", d.Count, d.Sum) }

// DigestOf scans r (a View snapshot) and fingerprints it. Each key and value is length-prefixed so that moving a
// byte between them changes the sum.
func DigestOf(r Reader) (Digest, error) {
	var d Digest
	h := sha256.New()
	err := r.Scan(nil, ScanOpts{}, func(k, v []byte) error {
		writeDigestPair(h, k, v)
		d.Count++
		return nil
	})
	copy(d.Sum[:], h.Sum(nil))
	return d, err
}

func writeDigestPair(h hash.Hash, k, v []byte) {
	var b [8]byte
	binary.BigEndian.PutUint32(b[:4], uint32(len(k)))
	binary.BigEndian.PutUint32(b[4:], uint32(len(v)))
	h.Write(b[:])
	h.Write(k)
	h.Write(v)
}

// IsEmpty reports whether the engine holds no keys.
func IsEmpty(r Reader) (bool, error) {
	empty := true
	err := r.Scan(nil, ScanOpts{Limit: 1, KeysOnly: true}, func(_, _ []byte) error {
		empty = false
		return nil
	})
	return empty, err
}
