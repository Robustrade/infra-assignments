package service_test

import (
	"context"
	"testing"

	"github.com/ramandeep-singh/config-service/internal/domain"
	"github.com/ramandeep-singh/config-service/internal/repository"
	"github.com/ramandeep-singh/config-service/internal/service"
)

func newService() *service.Service {
	return service.New(repository.NewInMemory())
}

func TestUpsertAndGet(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	cfg := &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "INFO",
	}

	inserted, err := svc.UpsertConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if !inserted {
		t.Fatal("expected inserted=true on first upsert")
	}
	if cfg.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be set after upsert")
	}

	got, err := svc.GetConfig(ctx, "cfg_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != cfg.ID {
		t.Fatalf("id: want %q, got %q", cfg.ID, got.ID)
	}
}

func TestUpsertUpdate(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	cfg := &domain.Config{ID: "cfg_2", Host: "a", Port: 80, AppName: "x", LogLevel: "INFO"}
	if _, err := svc.UpsertConfig(ctx, cfg); err != nil {
		t.Fatal(err)
	}

	cfg.Host = "b"
	inserted, err := svc.UpsertConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if inserted {
		t.Fatal("expected inserted=false on update")
	}

	got, _ := svc.GetConfig(ctx, "cfg_2")
	if got.Host != "b" {
		t.Fatalf("expected host=b, got %q", got.Host)
	}
}

func TestValidation(t *testing.T) {
	svc := newService()
	ctx := context.Background()

	cases := []struct {
		name string
		cfg  *domain.Config
	}{
		{"missing id", &domain.Config{Host: "h", Port: 80, AppName: "a", LogLevel: "INFO"}},
		{"missing host", &domain.Config{ID: "x", Port: 80, AppName: "a", LogLevel: "INFO"}},
		{"port zero", &domain.Config{ID: "x", Host: "h", Port: 0, AppName: "a", LogLevel: "INFO"}},
		{"port too high", &domain.Config{ID: "x", Host: "h", Port: 99999, AppName: "a", LogLevel: "INFO"}},
		{"missing app_name", &domain.Config{ID: "x", Host: "h", Port: 80, LogLevel: "INFO"}},
		{"bad log_level", &domain.Config{ID: "x", Host: "h", Port: 80, AppName: "a", LogLevel: "TRACE"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.UpsertConfig(ctx, tc.cfg)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if !service.IsValidation(err) {
				t.Fatalf("expected ValidationError, got %T: %v", err, err)
			}
		})
	}
}

func TestGetNotFound(t *testing.T) {
	svc := newService()
	_, err := svc.GetConfig(context.Background(), "nope")
	if !service.IsNotFound(err) {
		t.Fatalf("expected not-found error, got %v", err)
	}
}

func TestGetEmptyID(t *testing.T) {
	svc := newService()
	_, err := svc.GetConfig(context.Background(), "")
	if !service.IsValidation(err) {
		t.Fatalf("expected validation error for empty id, got %v", err)
	}
}
