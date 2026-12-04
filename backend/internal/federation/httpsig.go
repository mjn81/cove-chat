package federation

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Every server-to-server request is signed following RFC 9421 (HTTP Message Signatures) with Ed25519. Cove only talks
// to Cove, so the profile is fixed: exactly these components, in this order, under the label "sig1".
const (
	headerDestination    = "Cove-Destination"
	headerContentDigest  = "Content-Digest"
	headerSignature      = "Signature"
	headerSignatureInput = "Signature-Input"

	coveredComponents = `("@method" "@path" "@query" "date" "content-digest" "cove-destination")`
	signatureTag      = "cove-fed"

	// signatureWindow is how far the creation time of a request may be from this server's clock.
	signatureWindow = 5 * time.Minute
)

var signatureParamsRe = regexp.MustCompile(`^;created=(\d{1,12});keyid="([a-z0-9.-]{3,253}#ed25519:[A-Za-z0-9_-]{16})";nonce="([A-Za-z0-9_-]{16,64})";alg="ed25519";tag="cove-fed"$`)

// Why a signed request is refused. The text is sent to the peer, so it says nothing about this server.
var (
	errSignatureMissing = errors.New("signature_missing")
	errSignatureMalform = errors.New("signature_malformed")
	errSignatureInvalid = errors.New("signature_invalid")
	errSignatureExpired = errors.New("signature_expired")
	errWrongDestination = errors.New("wrong_destination")
	errDigestMismatch   = errors.New("digest_mismatch")
	errReplayed         = errors.New("replayed")
)

func newGCM(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func contentDigest(body []byte) string {
	sum := sha256.Sum256(body)
	return "sha-256=:" + base64.StdEncoding.EncodeToString(sum[:]) + ":"
}

func signatureBase(r *http.Request, params string) []byte {
	var b strings.Builder
	line := func(name, value string) { b.WriteString(`"` + name + `": ` + value + "\n") }
	line("@method", r.Method)
	line("@path", r.URL.EscapedPath())
	line("@query", "?"+r.URL.RawQuery)
	line("date", r.Header.Get("Date"))
	line("content-digest", r.Header.Get(headerContentDigest))
	line("cove-destination", r.Header.Get(headerDestination))
	b.WriteString(`"@signature-params": ` + coveredComponents + params)
	return []byte(b.String())
}

func newNonce() (string, error) {
	b := make([]byte, 18)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// signRequest signs r (whose body is body) from the server origin to the server destination.
func signRequest(r *http.Request, body []byte, origin, destination string, id *identity, now time.Time) error {
	nonce, err := newNonce()
	if err != nil {
		return err
	}
	r.Header.Set("Date", now.UTC().Format(http.TimeFormat))
	r.Header.Set(headerContentDigest, contentDigest(body))
	r.Header.Set(headerDestination, destination)
	params := `;created=` + strconv.FormatInt(now.Unix(), 10) + `;keyid="` + origin + "#" + id.keyID +
		`";nonce="` + nonce + `";alg="ed25519";tag="` + signatureTag + `"`
	sig := ed25519.Sign(id.signing, signatureBase(r, params))
	r.Header.Set(headerSignatureInput, "sig1="+coveredComponents+params)
	r.Header.Set(headerSignature, "sig1=:"+base64.StdEncoding.EncodeToString(sig)+":")
	return nil
}

// signature is what a request claims about itself, before anything is verified.
type signature struct {
	params  string
	origin  string
	keyID   string
	nonce   string
	created time.Time
	value   []byte
}

// parseSignature reads the signature headers and checks everything that needs no key: that the request is addressed
// to this server (destination) and was made within the time window.
func parseSignature(r *http.Request, destination string, now time.Time) (*signature, error) {
	input, sigHeader := r.Header.Get(headerSignatureInput), r.Header.Get(headerSignature)
	if input == "" || sigHeader == "" {
		return nil, errSignatureMissing
	}
	params, ok := strings.CutPrefix(input, "sig1="+coveredComponents)
	if !ok || len(params) > 512 {
		return nil, errSignatureMalform
	}
	m := signatureParamsRe.FindStringSubmatch(params)
	if m == nil {
		return nil, errSignatureMalform
	}
	encoded, ok := strings.CutPrefix(sigHeader, "sig1=:")
	if !ok || !strings.HasSuffix(encoded, ":") {
		return nil, errSignatureMalform
	}
	value, err := base64.StdEncoding.DecodeString(strings.TrimSuffix(encoded, ":"))
	if err != nil || len(value) != ed25519.SignatureSize {
		return nil, errSignatureMalform
	}
	created, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return nil, errSignatureMalform
	}
	origin, kid, _ := strings.Cut(m[2], "#")
	s := &signature{params: params, origin: origin, keyID: kid, nonce: m[3], created: time.Unix(created, 0), value: value}
	if r.Header.Get(headerDestination) != destination {
		return nil, errWrongDestination
	}
	date, err := http.ParseTime(r.Header.Get("Date"))
	if err != nil {
		return nil, errSignatureMalform
	}
	if absDuration(now.Sub(s.created)) > signatureWindow || absDuration(now.Sub(date)) > signatureWindow {
		return nil, errSignatureExpired
	}
	return s, nil
}

// verify checks the signature itself against the peer's public key.
func (s *signature) verify(r *http.Request, key []byte) error {
	if len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, signatureBase(r, s.params), s.value) {
		return errSignatureInvalid
	}
	return nil
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
