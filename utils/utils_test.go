package utils

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTry(t *testing.T) {
	if err := Try(func() error { return nil }); err != nil {
		t.Fatalf("normal: %v", err)
	}
	err := Try(func() error { panic("bad") })
	if err == nil || !strings.Contains(err.Error(), "panic") {
		t.Fatalf("expected panic-as-error, got %v", err)
	}
	v, err := TryOf(func() (int, error) { return 5, nil })
	if v != 5 || err != nil {
		t.Fatalf("typed try: %v %v", v, err)
	}
	v, err = TryOf(func() (int, error) { panic("nope") })
	if v != 0 || err == nil {
		t.Fatalf("typed try panic: %v %v", v, err)
	}
}

func TestRetry(t *testing.T) {
	cfg := DefaultRetry()
	cfg.MaxAttempts = 4
	cfg.InitialDelay = time.Millisecond
	cfg.MaxDelay = 5 * time.Millisecond
	cfg.JitterRatio = 0

	attempts := 0
	err := Do(context.Background(), cfg, func(ctx context.Context) error {
		attempts++
		if attempts < 3 {
			return errors.New("transient")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts: %d", attempts)
	}

	// Non-retryable short-circuits.
	stop := errors.New("stop")
	cfg.RetryableErr = func(e error) bool { return !errors.Is(e, stop) }
	calls := 0
	err = Do(context.Background(), cfg, func(ctx context.Context) error {
		calls++
		return stop
	})
	if calls != 1 || !errors.Is(err, stop) {
		t.Fatalf("expected single call: calls=%d err=%v", calls, err)
	}
}

func TestRetryValue(t *testing.T) {
	cfg := DefaultRetry()
	cfg.InitialDelay = time.Millisecond
	cfg.JitterRatio = 0
	cfg.MaxAttempts = 2

	v, err := DoValue(context.Background(), cfg, func(ctx context.Context) (string, error) {
		return "ok", nil
	})
	if err != nil || v != "ok" {
		t.Fatalf("DoValue: %v %v", v, err)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World":               "hello-world",
		"Cañón del Río":             "canon-del-rio",
		"   spaces   everywhere   ": "spaces-everywhere",
		"!!!@@@###":                 "",
		"Already-Slug":              "already-slug",
		"números 42":                "numeros-42",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q want %q", in, got, want)
		}
	}
}

func TestCryptoRoundTrip(t *testing.T) {
	key := DeriveKey256("super-secret")
	ct, err := EncryptAESGCM(key, []byte("hello, firefly"))
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	pt, err := DecryptAESGCM(key, ct)
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}
	if string(pt) != "hello, firefly" {
		t.Fatalf("round trip: %q", pt)
	}
	// Tamper.
	ct[len(ct)-1] ^= 0xff
	if _, err := DecryptAESGCM(key, ct); !errors.Is(err, ErrCipherText) {
		t.Fatalf("tamper: expected ErrCipherText, got %v", err)
	}
}

func TestRender(t *testing.T) {
	got, err := RenderText("greet", "hello {{.Name}}", map[string]string{"Name": "world"})
	if err != nil || got != "hello world" {
		t.Fatalf("text: %q %v", got, err)
	}
	got, err = RenderHTML("greet", "<p>hi {{.Name}}</p>", map[string]string{"Name": "<bob>"})
	if err != nil {
		t.Fatalf("html: %v", err)
	}
	if !strings.Contains(got, "&lt;bob&gt;") {
		t.Fatalf("html escaping lost: %q", got)
	}
}

func TestBase64(t *testing.T) {
	in := []byte{0xff, 0x00, 0xab, 0xcd}
	enc := EncodeBase64(in)
	out, err := DecodeBase64(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(out) != string(in) {
		t.Fatalf("round trip")
	}
}
