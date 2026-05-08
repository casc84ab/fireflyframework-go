package sse

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSendEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer, err := NewWriter(w, r, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer writer.Close()
		_ = writer.Send(Event{ID: "1", Event: "ping", Data: "hello"})
		_ = writer.Send(Event{Data: "line1\nline2"})
	}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("ct: %s", resp.Header.Get("Content-Type"))
	}
	// Read until the handler returns and the response body is closed.
	// A single resp.Body.Read can return short on Linux when the kernel
	// hasn't yet flushed all the writes; io.ReadAll blocks until EOF.
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	for _, want := range []string{"id: 1", "event: ping", "data: hello", "data: line1", "data: line2"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}

func TestPingHeartbeat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer, err := NewWriter(w, r, 10*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		defer writer.Close()
		// Hold the connection for ~50 ms so a couple of pings emit.
		time.Sleep(50 * time.Millisecond)
	}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, ": ping ") {
		t.Fatalf("expected heartbeat in:\n%s", out)
	}
}

func TestLastEventID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Last-Event-Id", "evt-99")
	if got := LastEventID(req); got != "evt-99" {
		t.Fatalf("got: %s", got)
	}
}
