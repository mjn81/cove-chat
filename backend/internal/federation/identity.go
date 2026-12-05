package federation

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/store"
)

const (
	keyInfoWrap    = "cove-federation-dm-key"
	keyInfoFileURL = "cove-federation-file-url"
)

// identity is this server's key pair, opened from its sealed record.
type identity struct {
	signing    ed25519.PrivateKey
	box        *ecdh.PrivateKey
	keyID      string
	fileURLKey []byte
}

func (i *identity) signingPublic() ed25519.PublicKey { return i.signing.Public().(ed25519.PublicKey) }

// keyID names a signing key by a digest of its public half.
func keyID(pub []byte) string {
	sum := sha256.Sum256(pub)
	return "ed25519:" + base64.RawURLEncoding.EncodeToString(sum[:])[:16]
}

// loadIdentity opens the stored identity, generating and storing one first if the server never had one.
func loadIdentity(s *store.Store, kek []byte) (*identity, error) {
	rec, err := s.FederationIdentity()
	if errors.Is(err, db.ErrNotFound) {
		rec, err = newIdentityRecord(kek)
		if err != nil {
			return nil, err
		}
		rec, err = s.CreateFederationIdentity(rec)
	}
	if err != nil {
		return nil, fmt.Errorf("federation: identity: %w", err)
	}
	seed, err := crypto.DecryptAES256GCM(kek, rec.SigningSealed)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("federation: cannot open the stored signing key (wrong master password?)")
	}
	boxRaw, err := crypto.DecryptAES256GCM(kek, rec.BoxSealed)
	if err != nil {
		return nil, errors.New("federation: cannot open the stored encryption key (wrong master password?)")
	}
	box, err := ecdh.X25519().NewPrivateKey(boxRaw)
	if err != nil {
		return nil, fmt.Errorf("federation: stored encryption key: %w", err)
	}
	signing := ed25519.NewKeyFromSeed(seed)
	fileKey, err := hkdf.Key(sha256.New, seed, nil, keyInfoFileURL, 32)
	if err != nil {
		return nil, err
	}
	id := &identity{signing: signing, box: box, fileURLKey: fileKey}
	id.keyID = keyID(id.signingPublic())
	return id, nil
}

func newIdentityRecord(kek []byte) (*store.FederationIdentity, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	box, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	signingSealed, err := crypto.EncryptAES256GCM(kek, priv.Seed())
	if err != nil {
		return nil, err
	}
	boxSealed, err := crypto.EncryptAES256GCM(kek, box.Bytes())
	if err != nil {
		return nil, err
	}
	return &store.FederationIdentity{
		SigningPublic: pub, SigningSealed: signingSealed,
		BoxPublic: box.PublicKey().Bytes(), BoxSealed: boxSealed,
		CreatedAt: time.Now().UTC(),
	}, nil
}

// ---- Wrapping a conversation key ---------------------------------------------- //

// wrappedKey is a channel key sealed for one peer's X25519 key.
type wrappedKey struct {
	Ephemeral  []byte `json:"ephemeral"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

// wrapAAD ties a wrapped key to who sent it, who it is for and which conversation it opens.
func wrapAAD(origin, destination, conversation string) []byte {
	return []byte(origin + "|" + destination + "|" + conversation)
}

func wrapSecret(shared, ephemeral, recipient []byte) ([]byte, error) {
	salt := append(append([]byte(nil), ephemeral...), recipient...)
	return hkdf.Key(sha256.New, shared, salt, keyInfoWrap, 32)
}

// wrapKey seals key so that only the holder of the private half of peerBox can read it.
func wrapKey(peerBox, key, aad []byte) (*wrappedKey, error) {
	pub, err := ecdh.X25519().NewPublicKey(peerBox)
	if err != nil {
		return nil, fmt.Errorf("federation: peer encryption key: %w", err)
	}
	eph, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	shared, err := eph.ECDH(pub)
	if err != nil {
		return nil, err
	}
	secret, err := wrapSecret(shared, eph.PublicKey().Bytes(), peerBox)
	if err != nil {
		return nil, err
	}
	aead, err := newGCM(secret)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return &wrappedKey{Ephemeral: eph.PublicKey().Bytes(), Nonce: nonce, Ciphertext: aead.Seal(nil, nonce, key, aad)}, nil
}

// unwrapKey opens a key wrapped for this server.
func (i *identity) unwrapKey(w *wrappedKey, aad []byte) ([]byte, error) {
	eph, err := ecdh.X25519().NewPublicKey(w.Ephemeral)
	if err != nil {
		return nil, err
	}
	shared, err := i.box.ECDH(eph)
	if err != nil {
		return nil, err
	}
	secret, err := wrapSecret(shared, w.Ephemeral, i.box.PublicKey().Bytes())
	if err != nil {
		return nil, err
	}
	aead, err := newGCM(secret)
	if err != nil {
		return nil, err
	}
	if len(w.Nonce) != aead.NonceSize() {
		return nil, errors.New("federation: bad wrapped key nonce")
	}
	return aead.Open(nil, w.Nonce, w.Ciphertext, aad)
}
