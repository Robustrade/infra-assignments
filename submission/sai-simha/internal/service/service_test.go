package service_test

import (
	"context"
	"testing"

	"config-service/internal/domain"
	"config-service/internal/repository"
	"config-service/internal/service"
)

type mockRepo struct {
	configs map[string]*domain.Config
}

func newMockRepo() *mockRepo {
	return &mockRepo{configs: make(map[string]*domain.Config)}
}

func (m *mockRepo) Get(_ context.Context, id string) (*domain.Config, error) {
	cfg, ok := m.configs[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return cfg, nil
}

func (m *mockRepo) Upsert(_ context.Context, cfg *domain.Config) (*domain.Config, error) {
	m.configs[cfg.ID] = cfg
	return cfg, nil
}

func (m *mockRepo) Ping(_ context.Context) error {
	return nil
}

func TestGetConfig_NotFound(t *testing.T) {
	svc := service.New(newMockRepo())

	_, err := svc.GetConfig(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent config")
	}
}

func TestGetConfig_EmptyID(t *testing.T) {
	svc := service.New(newMockRepo())

	_, err := svc.GetConfig(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty id")
	}
}

func TestUpsertConfig_Valid(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "INFO",
	}

	result, err := svc.UpsertConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "cfg_1" {
		t.Errorf("expected id cfg_1, got %s", result.ID)
	}
}

func TestUpsertConfig_MissingID(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "INFO",
	}

	_, err := svc.UpsertConfig(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error for missing id")
	}
}

func TestUpsertConfig_InvalidPort(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     0,
		AppName:  "test-app",
		LogLevel: "INFO",
	}

	_, err := svc.UpsertConfig(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error for invalid port")
	}
}

func TestUpsertConfig_InvalidLogLevel(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "INVALID",
	}

	_, err := svc.UpsertConfig(context.Background(), cfg)
	if err == nil {
		t.Fatal("expected error for invalid log level")
	}
}

func TestUpsertConfig_LogLevelNormalization(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		ID:       "cfg_1",
		Host:     "localhost",
		Port:     8080,
		AppName:  "test-app",
		LogLevel: "debug",
	}

	result, err := svc.UpsertConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.LogLevel != "DEBUG" {
		t.Errorf("expected log_level DEBUG, got %s", result.LogLevel)
	}
}

func TestGetConfig_AfterUpsert(t *testing.T) {
	svc := service.New(newMockRepo())

	cfg := &domain.Config{
		ID:       "cfg_2",
		Host:     "example.com",
		Port:     3000,
		AppName:  "my-app",
		LogLevel: "WARN",
	}

	_, err := svc.UpsertConfig(context.Background(), cfg)
	if err != nil {
		t.Fatalf("upsert failed: %v", err)
	}

	result, err := svc.GetConfig(context.Background(), "cfg_2")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if result.Host != "example.com" {
		t.Errorf("expected host example.com, got %s", result.Host)
	}
	if result.Port != 3000 {
		t.Errorf("expected port 3000, got %d", result.Port)
	}
}

func TestHealthCheck(t *testing.T) {
	svc := service.New(newMockRepo())

	err := svc.HealthCheck(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
