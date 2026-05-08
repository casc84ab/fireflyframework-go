package actuator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fireflyframework/fireflyframework-go/observability"
)

func TestHealthOK(t *testing.T) {
	c := observability.NewComposite()
	c.Add(observability.IndicatorFunc{NameValue: "db", Fn: func(_ context.Context) observability.HealthResult {
		return observability.HealthResult{Status: observability.StatusUp}
	}})
	srv := httptest.NewServer(Mount(Config{Health: c, AppName: "orders"}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["status"] != string(observability.StatusUp) {
		t.Fatalf("body: %+v", body)
	}
}

func TestHealthDown503(t *testing.T) {
	c := observability.NewComposite()
	c.Add(observability.IndicatorFunc{NameValue: "broker", Fn: func(_ context.Context) observability.HealthResult {
		return observability.HealthResult{Status: observability.StatusDown, Message: "disconnected"}
	}})
	srv := httptest.NewServer(Mount(Config{Health: c}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status: %d", resp.StatusCode)
	}
}

func TestInfoIncludesContributors(t *testing.T) {
	cfg := Config{
		AppName:    "orders",
		AppVersion: "1.2.3",
		InfoContributors: []func() map[string]any{
			func() map[string]any { return map[string]any{"git": map[string]any{"sha": "abc"}} },
		},
	}
	srv := httptest.NewServer(Mount(cfg))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/info")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := readJSON(resp)
	app := body["app"].(map[string]any)
	if app["name"] != "orders" || app["version"] != "1.2.3" {
		t.Fatalf("info: %+v", body)
	}
	if body["git"].(map[string]any)["sha"] != "abc" {
		t.Fatalf("contributors not merged: %+v", body)
	}
}

func TestEnvRedaction(t *testing.T) {
	t.Setenv("FIREFLY_WEB_PORT", "8080")
	t.Setenv("DATABASE_PASSWORD", "supersecret")

	srv := httptest.NewServer(Mount(Config{}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/env")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var env map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&env)
	if env["FIREFLY_WEB_PORT"] != "8080" {
		t.Fatalf("FIREFLY_ should pass through: %v", env["FIREFLY_WEB_PORT"])
	}
	if env["DATABASE_PASSWORD"] != "***" {
		t.Fatalf("non-allow-list should redact: %v", env["DATABASE_PASSWORD"])
	}
}

func TestMetricsPrometheus(t *testing.T) {
	reg := NewRegistry()
	reg.Counter("orders_placed_total").Inc()
	reg.Counter("orders_placed_total").Add(2)
	reg.Gauge("queue_depth").Set(42.5)

	srv := httptest.NewServer(Mount(Config{MetricRegistry: reg}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/metrics")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body := make([]byte, 4096)
	n, _ := resp.Body.Read(body)
	out := string(body[:n])
	if !strings.Contains(out, "# TYPE orders_placed_total counter") {
		t.Fatalf("output: %s", out)
	}
	if !strings.Contains(out, "orders_placed_total 3") {
		t.Fatalf("counter: %s", out)
	}
	if !strings.Contains(out, "queue_depth 42.5") {
		t.Fatalf("gauge: %s", out)
	}
}

func TestGoroutinesEndpoint(t *testing.T) {
	srv := httptest.NewServer(Mount(Config{}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/goroutines")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&body)
	if body["count"].(float64) <= 0 {
		t.Fatalf("count: %v", body["count"])
	}
}

func TestVersionEndpoint(t *testing.T) {
	srv := httptest.NewServer(Mount(Config{AppName: "orders", AppVersion: "9.9.9"}))
	defer srv.Close()

	resp, err := srv.Client().Get(srv.URL + "/actuator/version")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := readJSON(resp)
	if body["app"] != "orders" || body["appVersion"] != "9.9.9" {
		t.Fatalf("body: %+v", body)
	}
}

func readJSON(resp *http.Response) (map[string]any, error) {
	out := map[string]any{}
	err := json.NewDecoder(resp.Body).Decode(&out)
	return out, err
}
