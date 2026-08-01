// Package config loads runtime configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// AppConfig holds all environment-derived settings for the service.
type AppConfig struct {
	AppPort     int
	AppName     string
	LogLevel    string
	DatabaseURL string
}

// Load reads AppConfig from the environment, applying defaults for
// everything except DATABASE_URL, which must be supplied explicitly so a
// misconfigured deployment fails fast at startup rather than silently
// falling back to an unintended datastore.
func Load() (*AppConfig, error) {
	port, err := parseIntEnv("APP_PORT", 8080)
	if err != nil {
		return nil, err
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return &AppConfig{
		AppPort:     port,
		AppName:     getEnvDefault("APP_NAME", "config-service"),
		LogLevel:    getEnvDefault("LOG_LEVEL", "INFO"),
		DatabaseURL: dbURL,
	}, nil
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseIntEnv(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return n, nil
}
