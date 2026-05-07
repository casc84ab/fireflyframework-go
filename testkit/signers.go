package testkit

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"time"
)

// SignHMAC returns the canonical "sha256=<hex>" signature.
func SignHMAC(secret, body []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// SignStripe builds a `t=<unix>,v1=<hex>` Stripe-Signature header value.
func SignStripe(secret, body []byte, ts time.Time) string {
	signed := fmt.Sprintf("%d.%s", ts.Unix(), body)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(signed))
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), hex.EncodeToString(mac.Sum(nil)))
}

// SignGitHub builds a `sha256=<hex>` X-Hub-Signature-256 header value
// using the same scheme as [SignHMAC].
func SignGitHub(secret, body []byte) string { return SignHMAC(secret, body) }

// SignTwilio builds the X-Twilio-Signature header value: HMAC-SHA1 of
// `URL + sorted(form key+value)` with the auth token, base64-encoded.
func SignTwilio(authToken []byte, postURL string, form url.Values) string {
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	signed := postURL
	for _, k := range keys {
		signed += k + form.Get(k)
	}
	mac := hmac.New(sha1.New, authToken)
	mac.Write([]byte(signed))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
