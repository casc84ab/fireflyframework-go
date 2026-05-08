package openapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type Order struct {
	ID        string    `json:"id"`
	Customer  string    `json:"customer"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"createdAt"`
}

type PlaceOrderRequest struct {
	Customer string `json:"customer"`
	Quantity int    `json:"quantity"`
}

func TestBuildAndServe(t *testing.T) {
	b := New(Info{Title: "Orders API", Version: "1.0.0"}).
		AddServer(Server{URL: "http://localhost:8080"}).
		Add(RouteDef{
			Method:   http.MethodPost,
			Path:     "/api/v1/orders",
			Summary:  "Place an order",
			Tags:     []string{"orders"},
			Request:  PlaceOrderRequest{},
			Response: Order{},
		}).
		Add(RouteDef{
			Method:   http.MethodGet,
			Path:     "/api/v1/orders/{id}",
			Summary:  "Get one order",
			Tags:     []string{"orders"},
			Response: Order{},
		})

	doc := b.Build()
	if doc.OpenAPI != "3.1.0" {
		t.Fatalf("openapi version: %s", doc.OpenAPI)
	}
	if _, ok := doc.Paths["/api/v1/orders"]; !ok {
		t.Fatal("path missing")
	}
	post, ok := doc.Paths["/api/v1/orders"]["post"]
	if !ok {
		t.Fatal("post operation missing")
	}
	if post.Summary != "Place an order" {
		t.Fatalf("summary: %s", post.Summary)
	}
	if _, ok := doc.Components.Schemas["Order"]; !ok {
		t.Fatal("Order schema not registered")
	}
	if _, ok := doc.Components.Schemas["ProblemDetail"]; !ok {
		t.Fatal("ProblemDetail schema not registered")
	}

	// Handler serves JSON.
	srv := httptest.NewServer(b.Handler())
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("ct: %s", resp.Header.Get("Content-Type"))
	}
	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out["openapi"] != "3.1.0" {
		t.Fatal("served json malformed")
	}

	// UI serves HTML.
	resp2, err := srv.Client().Get(srv.URL + "/openapi/ui")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if !strings.Contains(resp2.Header.Get("Content-Type"), "text/html") {
		t.Fatal("ui not html")
	}
}

func TestSchemaPrimitives(t *testing.T) {
	components := map[string]map[string]any{}
	if s := schemaFor("x", components); s["type"] != "string" {
		t.Fatal("string schema")
	}
	if s := schemaFor(42, components); s["type"] != "integer" {
		t.Fatal("int schema")
	}
	if s := schemaFor([]int{}, components); s["type"] != "array" {
		t.Fatal("slice schema")
	}
	if s := schemaFor(time.Time{}, components); s["format"] != "date-time" {
		t.Fatalf("time schema: %v", s)
	}
}
