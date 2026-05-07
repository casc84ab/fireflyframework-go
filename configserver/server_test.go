package configserver

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestConfigServerLookup(t *testing.T) {
	store := NewMemoryStore()
	store.Put("orders", "prod", "main", Environment{
		Name: "orders", Profiles: []string{"prod"}, Label: "main",
		PropertySources: []PropertySource{{Name: "default", Source: map[string]any{"db.url": "x"}}},
	})
	srv := httptest.NewServer(Handler(store))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/orders/prod/main")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var env Environment
	if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
		t.Fatal(err)
	}
	if env.PropertySources[0].Source["db.url"] != "x" {
		t.Fatalf("env: %+v", env)
	}
}

func TestConfigServerSoftMiss(t *testing.T) {
	srv := httptest.NewServer(Handler(NewMemoryStore()))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/missing/dev")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("expected soft-miss 200, got %d", resp.StatusCode)
	}
}
