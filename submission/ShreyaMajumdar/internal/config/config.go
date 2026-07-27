// Package config loads runtime settings from the environment.
//
// Non-secret values arrive from a Kubernetes ConfigMap, DATABASE_URL from a
// Secret. Nothing here reads a file, so there is no config file to keep in
// sync with the manifests.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds the resolved runtime settings.
type Config struct {
	Port        int
	LogLevel    string
	DatabaseURL string
}

// Load reads settings from the environment and applies defaults.
func Load() (Config, error) {
	cfg := Config{
		Port:        8080,
		LogLevel:    "INFO",
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if v := os.Getenv("APP_PORT"); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("APP_PORT must be an integer between 1 and 65535, got %q", v)
		}
		cfg.Port = port
	}

	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.LogLevel = strings.ToUpper(v)
	}

	return cfg, nil
}

// UsesDatabase reports whether a database connection was configured. When it
// returns false the service falls back to in-memory storage, which is useful
// for local runs but is not how it is deployed.
func (c Config) UsesDatabase() bool {
	return c.DatabaseURL != ""
}
