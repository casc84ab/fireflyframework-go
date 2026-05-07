package config

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type AppCfg struct {
	Web struct {
		Port int    `yaml:"port"`
		Host string `yaml:"host"`
	} `yaml:"web"`
	Cache struct {
		Adapter string `yaml:"adapter"`
		TTL     int64  `yaml:"ttl"`
	} `yaml:"cache"`
	Tags []string `yaml:"tags"`
	On   bool     `yaml:"on"`
}

func TestLoadFromStaticEnvAndYAML(t *testing.T) {
	t.Setenv("FIREFLY_WEB_PORT", "9090")
	t.Setenv("FIREFLY_TAGS", "alpha,beta,gamma")

	dir := t.TempDir()
	yaml := []byte(`
web:
  port: 8080
  host: 0.0.0.0
cache:
  adapter: redis
  ttl: 60
on: true
tags:
  - one
  - two
`)
	path := filepath.Join(dir, "application.yaml")
	if err := os.WriteFile(path, yaml, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load[AppCfg](context.Background(),
		FromYAML(path),
		FromEnv("FIREFLY"),
	)
	if err != nil {
		t.Fatal(err)
	}
	// Env overrides YAML.
	if cfg.Web.Port != 9090 {
		t.Fatalf("port: %d", cfg.Web.Port)
	}
	if cfg.Web.Host != "0.0.0.0" {
		t.Fatalf("host: %s", cfg.Web.Host)
	}
	if cfg.Cache.Adapter != "redis" || cfg.Cache.TTL != 60 {
		t.Fatalf("cache: %+v", cfg.Cache)
	}
	if !cfg.On {
		t.Fatal("bool not bound")
	}
	if strings.Join(cfg.Tags, ",") != "alpha,beta,gamma" {
		t.Fatalf("tags from env: %v", cfg.Tags)
	}
}

func TestProfileSelection(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "application.yaml"), []byte(`
web:
  port: 8080
`), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "application-prod.yaml"), []byte(`
web:
  port: 443
`), 0o600)

	t.Setenv("FIREFLY_PROFILE", "prod")
	cfg, err := LoadFromProfile[AppCfg](context.Background(), dir, "application", "dev")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.Port != 443 {
		t.Fatalf("profile override missed: %+v", cfg)
	}

	if ActiveProfile("dev") != "prod" {
		t.Fatal("active profile mismatch")
	}
}

func TestFlagSourceWins(t *testing.T) {
	flags := NewFlagSource()
	flags.Set("web.port", "1234")

	cfg, err := Load[AppCfg](context.Background(),
		&Static{NameValue: "default", Entries: map[string]string{"web.port": "8080"}},
		flags,
	)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.Port != 1234 {
		t.Fatalf("flag override missed: %d", cfg.Web.Port)
	}
}

func TestOptionalYAMLAbsence(t *testing.T) {
	cfg, err := Load[AppCfg](context.Background(), FromOptionalYAML("/nonexistent/firefly.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Web.Port != 0 {
		t.Fatalf("optional yaml should produce zero values: %+v", cfg)
	}
}

func TestParseDurationViaInt(t *testing.T) {
	type cfg struct {
		Server struct {
			TimeoutMs int64 `yaml:"timeoutms"`
		} `yaml:"server"`
	}
	loaded, err := Load[cfg](context.Background(),
		&Static{NameValue: "x", Entries: map[string]string{"server.timeoutms": "5000"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if time.Duration(loaded.Server.TimeoutMs)*time.Millisecond != 5*time.Second {
		t.Fatalf("duration: %v", loaded)
	}
}
