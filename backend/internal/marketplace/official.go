package marketplace

import (
	"crypto/ed25519"
	"crypto/subtle"
	"sync"
)

// OfficialPublicKeys are the ed25519 public keys (raw, base64, as marketplace.public_key takes them) that Cove itself
// signs with. A catalog or an uploaded .covebot whose signature verifies against one of them is official, and the bots
// installed from it get the verified badge (docs/verified-bots.md).
//
// The list is empty until the project generates its publisher key: run `node scripts/sign-marketplace.mjs --generate`
// (or `covebot keygen`), keep the private key offline, and add the printed public key here. A server never reads this
// list from its config file, so an admin cannot add a key of their own and mint "official" bots.
var OfficialPublicKeys = []string{}

var officialMu sync.RWMutex

// SetOfficialPublicKeysForTest swaps the official key list and returns a function that puts the old one back. Tests
// only: the running server never changes the list.
func SetOfficialPublicKeysForTest(keys []string) (restore func()) {
	officialMu.Lock()
	old := OfficialPublicKeys
	OfficialPublicKeys = keys
	officialMu.Unlock()
	return func() {
		officialMu.Lock()
		OfficialPublicKeys = old
		officialMu.Unlock()
	}
}

// officialKeys parses OfficialPublicKeys, skipping an entry that is not a valid key.
func officialKeys() []ed25519.PublicKey {
	officialMu.RLock()
	defer officialMu.RUnlock()
	keys := make([]ed25519.PublicKey, 0, len(OfficialPublicKeys))
	for _, s := range OfficialPublicKeys {
		if k, err := ParsePublicKey(s); err == nil {
			keys = append(keys, k)
		}
	}
	return keys
}

// IsOfficialKey reports whether the base64 public key is one of OfficialPublicKeys.
func IsOfficialKey(b64 string) bool {
	k, err := ParsePublicKey(b64)
	if err != nil {
		return false
	}
	for _, o := range officialKeys() {
		if subtle.ConstantTimeCompare(o, k) == 1 {
			return true
		}
	}
	return false
}

// VerifyOfficial reports whether sig (base64, the scheme of Verify) is a valid signature of data by an official key.
func VerifyOfficial(data, sig []byte) bool {
	for _, k := range officialKeys() {
		if Verify(k, data, sig) == nil {
			return true
		}
	}
	return false
}
