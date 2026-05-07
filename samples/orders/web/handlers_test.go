package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/kernel"
	ifc "github.com/fireflyframework/fireflyframework-go/samples/orders/interfaces"
)

func TestPlaceAndGetOrder(t *testing.T) {
	srv := httptest.NewServer(BuildHandler())
	defer srv.Close()

	body, _ := json.Marshal(ifc.PlaceOrderRequest{Customer: "alice", Sku: "SKU-1", Quantity: 2, Total: 19.99})
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/orders", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(kernel.HeaderIdempotencyKey, "abc-123")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out ifc.OrderDTO
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.ID == "" || out.Status != "placed" || out.Customer != "alice" {
		t.Fatalf("dto: %+v", out)
	}
	if resp.Header.Get(kernel.HeaderCorrelationID) == "" {
		t.Fatal("correlation id missing on response")
	}

	// Idempotent replay returns same id.
	req2, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/orders", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set(kernel.HeaderIdempotencyKey, "abc-123")
	resp2, err := srv.Client().Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.Header.Get("Idempotent-Replay") != "true" {
		t.Fatal("expected idempotent replay")
	}
	var out2 ifc.OrderDTO
	_ = json.NewDecoder(resp2.Body).Decode(&out2)
	if out2.ID != out.ID {
		t.Fatalf("ids differ: %s vs %s", out.ID, out2.ID)
	}

	// GET returns the same order.
	resp3, err := srv.Client().Get(srv.URL + "/api/v1/orders/" + out.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("get status: %d", resp3.StatusCode)
	}
	var got ifc.OrderDTO
	_ = json.NewDecoder(resp3.Body).Decode(&got)
	if got.ID != out.ID {
		t.Fatalf("get id mismatch")
	}
}

func TestPlaceOrderValidation(t *testing.T) {
	srv := httptest.NewServer(BuildHandler())
	defer srv.Close()

	body := []byte(`{"customer":"","sku":"","quantity":0,"total":0}`)
	resp, err := srv.Client().Post(srv.URL+"/api/v1/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 == 2 {
		t.Fatalf("expected 4xx, got %d", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), kernel.ProblemContentType) {
		t.Fatalf("content-type: %s", resp.Header.Get("Content-Type"))
	}
	var pd kernel.ProblemDetail
	_ = json.NewDecoder(resp.Body).Decode(&pd)
	if pd.Status != http.StatusUnprocessableEntity && pd.Status != http.StatusBadRequest {
		t.Fatalf("status: %d", pd.Status)
	}
}

func TestGetOrderNotFound(t *testing.T) {
	srv := httptest.NewServer(BuildHandler())
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/api/v1/orders/missing")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), kernel.ProblemContentType) {
		t.Fatalf("content-type: %s", resp.Header.Get("Content-Type"))
	}
}
