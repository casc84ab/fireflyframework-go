package webhookscore

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
)

// ErrSignatureMismatch is the canonical signature-verification error.
var ErrSignatureMismatch = errors.New("firefly/webhooks: signature mismatch")

// HMACValidator is the generic HMAC-SHA256 hex-encoded validator. It
// reads the signature from a configurable header (default "X-Signature")
// and accepts an optional "sha256=" prefix.
type HMACValidator struct {
	ProviderName string
	Secret       []byte
	Header       string
	HexEncoded   bool
}

// NewHMACValidator returns a generic HMAC validator for provider.
func NewHMACValidator(provider string, secret []byte) *HMACValidator {
	return &HMACValidator{ProviderName: provider, Secret: secret, Header: "X-Signature", HexEncoded: true}
}

// Provider implements [whi.Validator].
func (v *HMACValidator) Provider() string { return v.ProviderName }

// Verify implements [whi.Validator].
func (v *HMACValidator) Verify(req *http.Request, body []byte) error {
	got := strings.TrimPrefix(req.Header.Get(v.Header), "sha256=")
	if got == "" {
		return ErrSignatureMismatch
	}
	mac := hmac.New(sha256.New, v.Secret)
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if !v.HexEncoded {
		want = base64.StdEncoding.EncodeToString(mac.Sum(nil))
	}
	if !hmac.Equal([]byte(got), []byte(want)) {
		return ErrSignatureMismatch
	}
	return nil
}

// StripeValidator implements Stripe's t=… ,v1=… signature scheme.
type StripeValidator struct {
	Secret    []byte
	Tolerance time.Duration
	Now       func() time.Time
}

// NewStripeValidator returns a Stripe validator with the canonical
// 5-minute tolerance.
func NewStripeValidator(secret []byte) *StripeValidator {
	return &StripeValidator{Secret: secret, Tolerance: 5 * time.Minute, Now: time.Now}
}

// Provider implements [whi.Validator].
func (v *StripeValidator) Provider() string { return "stripe" }

// Verify implements [whi.Validator].
func (v *StripeValidator) Verify(req *http.Request, body []byte) error {
	header := req.Header.Get("Stripe-Signature")
	if header == "" {
		return ErrSignatureMismatch
	}
	var ts int64
	var sigs []string
	for _, part := range strings.Split(header, ",") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts, _ = strconv.ParseInt(kv[1], 10, 64)
		case "v1":
			sigs = append(sigs, kv[1])
		}
	}
	if ts == 0 || len(sigs) == 0 {
		return ErrSignatureMismatch
	}
	if v.Tolerance > 0 {
		if abs(v.Now().Unix()-ts) > int64(v.Tolerance.Seconds()) {
			return fmt.Errorf("%w: stale", ErrSignatureMismatch)
		}
	}
	signed := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, v.Secret)
	mac.Write([]byte(signed))
	want := hex.EncodeToString(mac.Sum(nil))
	for _, sig := range sigs {
		if hmac.Equal([]byte(sig), []byte(want)) {
			return nil
		}
	}
	return ErrSignatureMismatch
}

// GitHubValidator implements GitHub's X-Hub-Signature-256 scheme.
type GitHubValidator struct{ Secret []byte }

// NewGitHubValidator returns a GitHub validator.
func NewGitHubValidator(secret []byte) *GitHubValidator { return &GitHubValidator{Secret: secret} }

// Provider implements [whi.Validator].
func (v *GitHubValidator) Provider() string { return "github" }

// Verify implements [whi.Validator].
func (v *GitHubValidator) Verify(req *http.Request, body []byte) error {
	got := strings.TrimPrefix(req.Header.Get("X-Hub-Signature-256"), "sha256=")
	if got == "" {
		return ErrSignatureMismatch
	}
	mac := hmac.New(sha256.New, v.Secret)
	mac.Write(body)
	want := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(got), []byte(want)) {
		return ErrSignatureMismatch
	}
	return nil
}

// TwilioValidator implements Twilio's X-Twilio-Signature scheme: HMAC-SHA1
// of (URL + sorted-form-params), base64-encoded.
type TwilioValidator struct {
	AuthToken []byte
	URL       string
}

// NewTwilioValidator returns a Twilio validator. The URL must match the
// public endpoint Twilio is hitting (including scheme and query string).
func NewTwilioValidator(authToken []byte, url string) *TwilioValidator {
	return &TwilioValidator{AuthToken: authToken, URL: url}
}

// Provider implements [whi.Validator].
func (v *TwilioValidator) Provider() string { return "twilio" }

// Verify implements [whi.Validator].
func (v *TwilioValidator) Verify(req *http.Request, _ []byte) error {
	got := req.Header.Get("X-Twilio-Signature")
	if got == "" {
		return ErrSignatureMismatch
	}
	if err := req.ParseForm(); err != nil {
		return ErrSignatureMismatch
	}
	keys := make([]string, 0, len(req.PostForm))
	for k := range req.PostForm {
		keys = append(keys, k)
	}
	sortStrings(keys)
	signed := v.URL
	for _, k := range keys {
		signed += k + req.PostForm.Get(k)
	}
	mac := hmac.New(sha1.New, v.AuthToken)
	mac.Write([]byte(signed))
	want := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(got), []byte(want)) {
		return ErrSignatureMismatch
	}
	return nil
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}

func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j-1] > s[j]; j-- {
			s[j-1], s[j] = s[j], s[j-1]
		}
	}
}

// Compile-time port assertions.
var (
	_ whi.Validator = (*HMACValidator)(nil)
	_ whi.Validator = (*StripeValidator)(nil)
	_ whi.Validator = (*GitHubValidator)(nil)
	_ whi.Validator = (*TwilioValidator)(nil)
)
