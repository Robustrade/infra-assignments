package service_test

import (
	"context"
	"errors"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

func validConfig() *domain.Config {
	return &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "config-service",
		LogLevel: "INFO",
	}
}

func TestUpsertConfig_Valid(t *testing.T) {
	svc := service.New(repository.NewInMemory())

	if err := svc.UpsertConfig(context.Background(), validConfig()); err != nil {
		t.Fatalf("UpsertConfig returned error for valid config: %v", err)
	}
}

func TestUpsertConfig_InvalidPort(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	cfg := validConfig()
	cfg.Port = 70000

	err := svc.UpsertConfig(context.Background(), cfg)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for out-of-range port, got %v", err)
	}
}

func TestUpsertConfig_MissingRequiredFields(t *testing.T) {
	cases := []struct {
		name string
		cfg  *domain.Config
	}{
		{"missing id", &domain.Config{Host: "h", Port: 1, AppName: "a"}},
		{"missing host", &domain.Config{ID: "x", Port: 1, AppName: "a"}},
		{"missing app_name", &domain.Config{ID: "x", Host: "h", Port: 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := service.New(repository.NewInMemory())
			err := svc.UpsertConfig(context.Background(), tc.cfg)
			if !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("expected ErrValidation, got %v", err)
			}
		})
	}
}

func TestUpsertConfig_InvalidLogLevel(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	cfg := validConfig()
	cfg.LogLevel = "VERBOSE"

	err := svc.UpsertConfig(context.Background(), cfg)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid log_level, got %v", err)
	}
}

func TestUpsertConfig_DefaultsLogLevel(t *testing.T) {
	repo := repository.NewInMemory()
	svc := service.New(repo)
	cfg := validConfig()
	cfg.LogLevel = ""

	if err := svc.UpsertConfig(context.Background(), cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, err := svc.GetConfig(context.Background(), cfg.ID)
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
	if got.LogLevel != "INFO" {
		t.Fatalf("expected default log_level INFO, got %q", got.LogLevel)
	}
}

func TestGetConfig_NotFound(t *testing.T) {
	svc := service.New(repository.NewInMemory())

	_, err := svc.GetConfig(context.Background(), "does-not-exist")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGetConfig_RoundTrip(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	want := validConfig()

	if err := svc.UpsertConfig(context.Background(), want); err != nil {
		t.Fatalf("UpsertConfig failed: %v", err)
	}

	got, err := svc.GetConfig(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}

	if got.Host != want.Host || got.Port != want.Port || got.AppName != want.AppName {
		t.Fatalf("round-tripped config mismatch: got %+v, want %+v", got, want)
	}
}

func TestUpsertConfig_UpdatesExisting(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	cfg := validConfig()

	if err := svc.UpsertConfig(context.Background(), cfg); err != nil {
		t.Fatalf("initial upsert failed: %v", err)
	}

	update := validConfig()
	update.Host = "updated-host"
	if err := svc.UpsertConfig(context.Background(), update); err != nil {
		t.Fatalf("update upsert failed: %v", err)
	}

	got, err := svc.GetConfig(context.Background(), cfg.ID)
	if err != nil {
		t.Fatalf("GetConfig failed: %v", err)
	}
	if got.Host != "updated-host" {
		t.Fatalf("expected updated host, got %q", got.Host)
	}
}

func TestReady_DelegatesToRepository(t *testing.T) {
	svc := service.New(repository.NewInMemory())
	if err := svc.Ready(context.Background()); err != nil {
		t.Fatalf("expected in-memory repository to always be ready, got %v", err)
	}
}
