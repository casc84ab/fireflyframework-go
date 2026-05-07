package i18n

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTranslateAndFallback(t *testing.T) {
	b := NewBundle("en")
	b.Load("en", map[string]string{"hello": "Hello, {name}!"})
	b.Load("es", map[string]string{"hello": "¡Hola, {name}!"})

	if got := b.T("es", "hello", map[string]string{"name": "alice"}); got != "¡Hola, alice!" {
		t.Fatalf("es: %s", got)
	}
	if got := b.T("fr", "hello", map[string]string{"name": "bob"}); got != "Hello, bob!" {
		t.Fatalf("fallback: %s", got)
	}
	if got := b.T("en", "missing", nil); got != "missing" {
		t.Fatalf("missing key: %s", got)
	}
}

func TestRegionFallsBackToLanguage(t *testing.T) {
	b := NewBundle("en")
	b.Load("en", map[string]string{"hi": "Hi"})
	b.Load("es", map[string]string{"hi": "Hola"})
	if got := b.T("es-MX", "hi", nil); got != "Hola" {
		t.Fatalf("region fallback: %s", got)
	}
}

func TestPickLocale(t *testing.T) {
	if got := PickLocale("es-MX,en;q=0.5", "en"); got != "es-mx" {
		t.Fatalf("pick: %s", got)
	}
	if got := PickLocale("", "en"); got != "en" {
		t.Fatalf("empty: %s", got)
	}
	if got := PickLocale("fr;q=0.7,en;q=0.9", "x"); got != "en" {
		t.Fatalf("highest q: %s", got)
	}
}

func TestLocaleMiddleware(t *testing.T) {
	b := NewBundle("en")
	mw := LocaleMiddleware(b)
	var seen string
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = LocaleFrom(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Accept-Language", "es,en;q=0.5")
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if seen != "es" {
		t.Fatalf("locale: %s", seen)
	}

	// Empty header → fallback.
	req2 := httptest.NewRequest(http.MethodGet, "/x", nil)
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req2)
	if seen != "en" {
		t.Fatalf("fallback: %s", seen)
	}
}

func TestLocaleContext(t *testing.T) {
	ctx := WithLocale(context.Background(), "es")
	if got := LocaleFrom(ctx); got != "es" {
		t.Fatal("ctx locale")
	}
}
