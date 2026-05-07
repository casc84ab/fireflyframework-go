package testkit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignHMAC(t *testing.T) {
	secret := []byte("s")
	body := []byte(`{"x":1}`)
	want := hmac.New(sha256.New, secret)
	want.Write(body)
	expected := "sha256=" + hex.EncodeToString(want.Sum(nil))
	if SignHMAC(secret, body) != expected {
		t.Fatal("sig mismatch")
	}
}

func TestSignStripe(t *testing.T) {
	sig := SignStripe([]byte("s"), []byte("body"), time.Unix(1700000000, 0))
	if !strings.HasPrefix(sig, "t=1700000000,v1=") {
		t.Fatalf("sig: %s", sig)
	}
}

func TestSignTwilio(t *testing.T) {
	form := url.Values{"From": []string{"+1"}, "Body": []string{"hi"}}
	sig := SignTwilio([]byte("tok"), "https://example.com/cb", form)
	if sig == "" {
		t.Fatal("empty sig")
	}
}

func TestSpyBroker(t *testing.T) {
	b := NewSpyBroker()
	b.Record(context.Background(), "orders", "OrderPlaced", []byte(`{"id":1}`))
	b.Record(context.Background(), "orders", "OrderShipped", []byte(`{"id":1}`))
	if b.Len() != 2 {
		t.Fatalf("len: %d", b.Len())
	}
	if got := b.FindByType("OrderPlaced"); len(got) != 1 {
		t.Fatalf("filtered: %v", got)
	}
	b.Reset()
	if b.Len() != 0 {
		t.Fatal("reset")
	}
}

func TestMustEncodeDecode(t *testing.T) {
	type x struct{ A int }
	b := MustEncode(t, x{A: 7})
	var out x
	MustDecode(t, b, &out)
	if out.A != 7 {
		t.Fatalf("roundtrip: %+v", out)
	}
}
