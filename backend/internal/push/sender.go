package push

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"

	webpush "github.com/SherClockHolmes/webpush-go"

	"cove/backend/internal/crypto"
	"cove/backend/internal/db"
	"cove/backend/internal/models"
)

// PayloadTypeMessage is the type of the wake-up sent for a new message.
const PayloadTypeMessage = "message"

// Payload is the whole content of a push. It is deliberately minimal: no message text, no sender, no chat name. The
// device wakes up, fetches the message over its normal authenticated API, decrypts it with the channel key it holds
// and shows the notification locally. The push itself is encrypted for the device (RFC 8291) on top of that.
type Payload struct {
	// Type is "message".
	Type string `json:"type"`
	// ChannelID is the chat that has something new.
	ChannelID string `json:"channel_id"`
	// MessageID is the newest message the wake-up covers.
	MessageID string `json:"message_id,omitempty"`
	// Unread is how many new messages this wake-up covers (more than one when several arrived within the
	// coalescing window).
	Unread int `json:"unread,omitempty"`
}

// Sender delivers one payload to one subscription and reports the HTTP status of the push service (0 when it could
// not be reached). The error never contains the endpoint URL.
type Sender interface {
	Send(ctx context.Context, sub *models.PushSubscription, payload []byte) (status int, err error)
}

// sendTTL is how long a push service keeps an undelivered wake-up. A day-old "something happened" is useless.
const sendTTL = 3600

type webSender struct {
	client     *http.Client
	subscriber string
	vapidPub   string
	vapidPriv  string
}

// NewSender builds the production sender: Web Push (RFC 8291 encryption, VAPID RFC 8292) through the guarded HTTP
// client. A UnifiedPush subscription without keys gets the (content-free) JSON unencrypted.
func NewSender(subscriber, vapidPublic, vapidPrivate string, allowPrivate bool) Sender {
	return &webSender{
		client:     newHTTPClient(allowPrivate, nil),
		subscriber: subscriber, vapidPub: vapidPublic, vapidPriv: vapidPrivate,
	}
}

func (s *webSender) Send(ctx context.Context, sub *models.PushSubscription, payload []byte) (int, error) {
	if sub.P256dh == "" || sub.Auth == "" {
		return s.sendPlain(ctx, sub, payload)
	}
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
	}, &webpush.Options{
		HTTPClient:      s.client,
		Subscriber:      s.subscriber,
		TTL:             sendTTL,
		Urgency:         webpush.UrgencyHigh,
		VAPIDPublicKey:  s.vapidPub,
		VAPIDPrivateKey: s.vapidPriv,
	})
	if err != nil {
		return 0, scrub(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponse))
	return resp.StatusCode, nil
}

func (s *webSender) sendPlain(ctx context.Context, sub *models.PushSubscription, payload []byte) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return 0, scrub(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("TTL", "3600")
	req.Header.Set("Urgency", "high")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, scrub(err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxResponse))
	return resp.StatusCode, nil
}

// scrub removes the endpoint URL from a transport error (net/http puts it in the message).
func scrub(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}

// LoadOrCreateVAPID returns the server's VAPID key pair (public, private; both base64url). Keys given in the
// configuration win. Otherwise the pair stored in the database is used, and a fresh one is generated and stored on
// first start (sealed with the server key; a cluster node that loses the race adopts the winner's pair).
func LoadOrCreateVAPID(st interface {
	GetPushVAPID() (*models.PushVAPID, error)
	CreatePushVAPID(*models.PushVAPID) error
}, kek []byte, cfgPublic, cfgPrivate string) (pub, priv string, err error) {
	if cfgPublic != "" && cfgPrivate != "" {
		return cfgPublic, cfgPrivate, nil
	}
	if cfgPublic != "" || cfgPrivate != "" {
		return "", "", errors.New("push: set both vapid_public_key and vapid_private_key, or neither")
	}
	open := func(v *models.PushVAPID) (string, string, error) {
		plain, oerr := crypto.DecryptAES256GCM(kek, v.PrivateSealed)
		if oerr != nil {
			return "", "", errors.New("push: stored VAPID key cannot be opened with the server key")
		}
		return v.Public, string(plain), nil
	}
	v, gerr := st.GetPushVAPID()
	if gerr == nil {
		return open(v)
	}
	if !errors.Is(gerr, db.ErrNotFound) {
		return "", "", gerr
	}
	priv, pub, err = webpush.GenerateVAPIDKeys()
	if err != nil {
		return "", "", err
	}
	sealed, err := crypto.EncryptAES256GCM(kek, []byte(priv))
	if err != nil {
		return "", "", err
	}
	cerr := st.CreatePushVAPID(&models.PushVAPID{Public: pub, PrivateSealed: sealed})
	switch {
	case cerr == nil:
		return pub, priv, nil
	case errors.Is(cerr, db.ErrConflict):
		v, gerr = st.GetPushVAPID()
		if gerr != nil {
			return "", "", gerr
		}
		return open(v)
	default:
		return "", "", cerr
	}
}

// encodePayload renders a payload (kept here so the exact wire shape lives next to the type).
func encodePayload(p Payload) []byte {
	b, _ := json.Marshal(p)
	return b
}
