package cluster

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
)

// Everything a node puts on the bus is sealed, so whoever can read Redis sees no message content, tokens or event
// data. Each process seals with its own key, derived (HKDF-SHA256) from the secret all nodes share and a random salt
// it picks at start; random nonces therefore never accumulate under one long-lived key. A sealed message is
// salt || nonce || ciphertext, with the Redis channel name as associated data, so a message cannot be replayed on
// another channel.

const (
	busInfo       = "cove cluster bus v1"
	keysInfo      = "cove cluster key names v1"
	namespaceInfo = "cove cluster namespace v1"
	saltLen       = 16
	maxPeerKeys   = 1024
)

var errSealed = errors.New("cluster: message cannot be opened")

type sealer struct {
	secret []byte
	salt   []byte
	own    cipher.AEAD

	mu    sync.Mutex
	peers map[string]cipher.AEAD
}

// derive returns a 32-byte key for one purpose from the shared secret.
func derive(secret, salt []byte, info string) ([]byte, error) {
	return hkdf.Key(sha256.New, secret, salt, info, 32)
}

func newAEAD(secret, salt []byte) (cipher.AEAD, error) {
	key, err := derive(secret, salt, busInfo)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func newSealer(secret []byte) (*sealer, error) {
	if len(secret) < 16 {
		return nil, errors.New("cluster: the shared secret is too short")
	}
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("cluster: salt: %w", err)
	}
	own, err := newAEAD(secret, salt)
	if err != nil {
		return nil, fmt.Errorf("cluster: bus key: %w", err)
	}
	return &sealer{secret: append([]byte(nil), secret...), salt: salt, own: own, peers: map[string]cipher.AEAD{}}, nil
}

func (s *sealer) seal(channel string, plain []byte) ([]byte, error) {
	out := make([]byte, saltLen+s.own.NonceSize(), saltLen+s.own.NonceSize()+len(plain)+s.own.Overhead())
	copy(out, s.salt)
	nonce := out[saltLen:]
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("cluster: nonce: %w", err)
	}
	return s.own.Seal(out, nonce, plain, []byte(channel)), nil
}

func (s *sealer) open(channel string, sealed []byte) ([]byte, error) {
	n := s.own.NonceSize()
	if len(sealed) < saltLen+n+s.own.Overhead() {
		return nil, errSealed
	}
	salt := string(sealed[:saltLen])
	s.mu.Lock()
	aead := s.peers[salt]
	s.mu.Unlock()
	known := aead != nil
	if !known {
		var err error
		if aead, err = newAEAD(s.secret, sealed[:saltLen]); err != nil {
			return nil, errSealed
		}
	}
	plain, err := aead.Open(nil, sealed[saltLen:saltLen+n], sealed[saltLen+n:], []byte(channel))
	if err != nil {
		return nil, errSealed
	}
	if !known {
		// Remembered only once it opened something, so junk cannot fill the cache.
		s.mu.Lock()
		if len(s.peers) >= maxPeerKeys {
			s.peers = map[string]cipher.AEAD{}
		}
		s.peers[salt] = aead
		s.mu.Unlock()
	}
	return plain, nil
}

// keyedHash hides a value used in a Redis key name (a user name, a client address) from whoever can list the keys.
func keyedHash(key []byte, value string) string {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(value))
	return hex.EncodeToString(m.Sum(nil)[:16])
}
