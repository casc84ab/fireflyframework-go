package callbacksweb

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	cbi "github.com/fireflyframework/fireflyframework-go/callbacks/interfaces"
	cbm "github.com/fireflyframework/fireflyframework-go/callbacks/models"
)

func TestAdminCRUD(t *testing.T) {
	store := cbm.NewMemoryStore()
	srv := httptest.NewServer(Handler(store))
	defer srv.Close()

	body, _ := json.Marshal(cbi.Target{ID: "t1", URL: "https://example.com/cb", Active: true})
	resp, err := srv.Client().Post(srv.URL+"/callbacks/targets", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status: %d", resp.StatusCode)
	}
	resp.Body.Close()

	resp, err = srv.Client().Get(srv.URL + "/callbacks/targets")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var list []cbi.Target
	_ = json.NewDecoder(resp.Body).Decode(&list)
	if len(list) != 1 || list[0].ID != "t1" {
		t.Fatalf("list: %+v", list)
	}

	req, _ := http.NewRequest(http.MethodDelete, srv.URL+"/callbacks/targets/t1", nil)
	resp2, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", resp2.StatusCode)
	}
}
