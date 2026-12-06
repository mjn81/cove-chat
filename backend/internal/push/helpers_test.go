package push

import webpush "github.com/SherClockHolmes/webpush-go"

// generateForTest makes a VAPID key pair (public, private) for a test.
func generateForTest() (pub, priv string, err error) {
	priv, pub, err = webpush.GenerateVAPIDKeys()
	return pub, priv, err
}
