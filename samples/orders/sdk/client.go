package orderssdk

import (
	"context"
	"net/http"

	"github.com/fireflyframework/fireflyframework-go/client"
	ifc "github.com/fireflyframework/fireflyframework-go/samples/orders/interfaces"
)

// Client is the typed SDK over /api/v1/orders.
type Client struct {
	rc *client.RESTClient
}

// New returns a Client targeting baseURL.
func New(baseURL string) *Client {
	return &Client{rc: client.NewREST(baseURL).Build()}
}

// Place posts a new order.
func (c *Client) Place(ctx context.Context, req ifc.PlaceOrderRequest) (ifc.OrderDTO, error) {
	var out ifc.OrderDTO
	err := c.rc.Do(ctx, http.MethodPost, "/api/v1/orders", req, &out)
	return out, err
}

// Get returns the order with the given id.
func (c *Client) Get(ctx context.Context, id string) (ifc.OrderDTO, error) {
	var out ifc.OrderDTO
	err := c.rc.Do(ctx, http.MethodGet, "/api/v1/orders/"+id, nil, &out)
	return out, err
}
