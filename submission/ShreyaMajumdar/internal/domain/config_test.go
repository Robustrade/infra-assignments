package domain_test

import (
	"errors"
	"testing"

	"config-service/internal/domain"
)

func TestValidate(t *testing.T) {
	valid := domain.Config{ID: "cfg_1", Host: "h", Port: 8080, AppName: "app", LogLevel: "INFO"}

	tests := []struct {
		name    string
		mutate  func(c *domain.Config)
		wantErr bool
	}{
		{name: "valid", mutate: func(*domain.Config) {}},
		{name: "missing id", mutate: func(c *domain.Config) { c.ID = "" }, wantErr: true},
		{name: "missing host", mutate: func(c *domain.Config) { c.Host = "" }, wantErr: true},
		{name: "missing app name", mutate: func(c *domain.Config) { c.AppName = "" }, wantErr: true},
		{name: "port too low", mutate: func(c *domain.Config) { c.Port = 0 }, wantErr: true},
		{name: "port too high", mutate: func(c *domain.Config) { c.Port = 65536 }, wantErr: true},
		{name: "unknown log level", mutate: func(c *domain.Config) { c.LogLevel = "TRACE" }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid
			tt.mutate(&cfg)

			err := cfg.Validate()
			if tt.wantErr {
				if !errors.Is(err, domain.ErrValidation) {
					t.Fatalf("expected a validation error, got %v", err)
				}

				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestNormaliseDefaultsLogLevel(t *testing.T) {
	cfg := domain.Config{ID: "cfg_1", Host: "h", Port: 80, AppName: "app"}
	cfg.Normalise()

	if cfg.LogLevel != "INFO" {
		t.Fatalf("expected INFO, got %q", cfg.LogLevel)
	}
}
