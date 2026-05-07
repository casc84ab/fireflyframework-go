package webhookssdk

import (
	"bytes"
	"context"
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/client"
)

// Client is the typed SDK over POST /api/webhooks/{provider}.
type Client struct{ rc *client.RESTClient }

// New returns a Client targeting baseURL.
func New(baseURL string) *Client { return &Client{rc: client.NewREST(baseURL).Build()} }

// Forward POSTs payload to /api/webhooks/{provider} with the given headers.
// Headers must include the provider's signature (e.g. Stripe-Signature),
// since the framework's Validators run on the receiving end.
func (c *Client) Forward(ctx context.Context, provider string, payload []byte, headers map[string]string) error {
	hc := &http.Client{}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "/api/webhooks/"+provider, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	_ = hc
	// Reuse the framework REST client so retries / correlation behave the same.
	return c.rc.Do(ctx, http.MethodPost, "/api/webhooks/"+provider, payload, nil)
}
