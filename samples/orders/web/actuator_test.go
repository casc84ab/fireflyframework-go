package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/startercore"
)

// TestActuatorMounted proves the new lifecycle/actuator wiring exposes
// the management endpoints alongside the public API.
func TestActuatorMounted(t *testing.T) {
	core := startercore.New(startercore.Config{AppName: "orders-test"})
	srv := httptest.NewServer(core.ActuatorHandler())
	defer srv.Close()

	for path, want := range map[string]int{
		"/actuator/health":     http.StatusOK,
		"/actuator/info":       http.StatusOK,
		"/actuator/metrics":    http.StatusOK,
		"/actuator/version":    http.StatusOK,
		"/actuator/goroutines": http.StatusOK,
	} {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatalf("get %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("%s status: %d want %d", path, resp.StatusCode, want)
		}
	}
}

func TestActuatorVersionContainsAppMeta(t *testing.T) {
	core := startercore.New(startercore.Config{AppName: "orders-test", AppVersion: "1.2.3"})
	srv := httptest.NewServer(core.ActuatorHandler())
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/actuator/version")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body := make([]byte, 512)
	n, _ := resp.Body.Read(body)
	out := string(body[:n])
	for _, want := range []string{"orders-test", "1.2.3", "firefly"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in %s", want, out)
		}
	}
}
