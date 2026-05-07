package webhooksweb

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	core "github.com/fireflyframework/fireflyframework-go/webhooks/core"
	whi "github.com/fireflyframework/fireflyframework-go/webhooks/interfaces"
)

type captureProcessor struct {
	provider string
	hits     int32
}

func (p *captureProcessor) Provider() string { return p.provider }
func (p *captureProcessor) Process(_ context.Context, _ whi.Inbound) error {
	atomic.AddInt32(&p.hits, 1)
	return nil
}

func TestIngestEndpointVerifiesAndDispatches(t *testing.T) {
	secret := []byte("s3cret")
	pipeline := core.NewPipeline(core.NewMemoryDLQ())
	pipeline.RegisterValidator(core.NewHMACValidator("generic", secret))

	proc := &captureProcessor{provider: "generic"}
	pipeline.RegisterProcessor(proc)

	srv := httptest.NewServer(Handler(pipeline))
	defer srv.Close()

	body := []byte(`{"x":1}`)
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/webhooks/generic", bytes.NewReader(body))
	req.Header.Set("X-Signature", sig)
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if atomic.LoadInt32(&proc.hits) != 1 {
		t.Fatalf("processor hits: %d", proc.hits)
	}

	// Bad signature → 401.
	req2, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/webhooks/generic", bytes.NewReader(body))
	req2.Header.Set("X-Signature", "sha256=bad")
	resp2, err := srv.Client().Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("bad sig status: %d", resp2.StatusCode)
	}

	// Unknown provider → 404.
	req3, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/webhooks/missing", bytes.NewReader(body))
	resp3, err := srv.Client().Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown status: %d", resp3.StatusCode)
	}
}
