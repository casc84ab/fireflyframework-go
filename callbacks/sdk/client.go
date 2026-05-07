package callbackssdk

import (
	"context"
	"net/http"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
	"github.com/fireflyframework/fireflyframework-go/client"
)

// Client is the typed callbacks-admin SDK.
type Client struct {
	rc *client.RESTClient
}

// New returns a Client targeting baseURL.
func New(baseURL string) *Client {
	return &Client{rc: client.NewREST(baseURL).Build()}
}

// Targets returns every registered callback target.
func (c *Client) Targets(ctx context.Context) ([]cbi.Target, error) {
	var out []cbi.Target
	err := c.rc.Do(ctx, http.MethodGet, "/callbacks/targets", nil, &out)
	return out, err
}

// Upsert registers or updates a target.
func (c *Client) Upsert(ctx context.Context, t cbi.Target) (cbi.Target, error) {
	var out cbi.Target
	err := c.rc.Do(ctx, http.MethodPost, "/callbacks/targets", t, &out)
	return out, err
}

// Delete removes a target by id.
func (c *Client) Delete(ctx context.Context, id string) error {
	return c.rc.Do(ctx, http.MethodDelete, "/callbacks/targets/"+id, nil, nil)
}
