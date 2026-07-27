package config_test

import (
	"testing"

	"config-service/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_PORT", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("DATABASE_URL", "")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", cfg.Port)
	}

	if cfg.LogLevel != "INFO" {
		t.Fatalf("expected default log level INFO, got %q", cfg.LogLevel)
	}

	if cfg.UsesDatabase() {
		t.Fatal("expected no database to be configured")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Port != 9090 {
		t.Fatalf("expected port 9090, got %d", cfg.Port)
	}

	if cfg.LogLevel != "DEBUG" {
		t.Fatalf("expected log level to be upper-cased, got %q", cfg.LogLevel)
	}

	if !cfg.UsesDatabase() {
		t.Fatal("expected a database to be configured")
	}
}

func TestLoadRejectsBadPort(t *testing.T) {
	for _, v := range []string{"nope", "0", "65536", "-1"} {
		t.Run(v, func(t *testing.T) {
			t.Setenv("APP_PORT", v)

			if _, err := config.Load(); err == nil {
				t.Fatalf("expected an error for APP_PORT=%q", v)
			}
		})
	}
}
