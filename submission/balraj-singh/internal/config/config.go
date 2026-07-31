// Runtime configuration for the process, read from the environment exactly once
// at startup. This is the only package in the codebase that touches os.Getenv,
// so every knob the service honours is visible in one place. An empty
// DATABASE_URL is a supported mode, not an error: it selects in-memory storage.

package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type App struct {
	Port        int
	LogLevel    string
	DatabaseURL string
}

func Load() (*App, error) {
	port, err := strconv.Atoi(lookup("APP_PORT", "8080"))
	if err != nil {
		return nil, fmt.Errorf("APP_PORT must be an integer: %w", err)
	}

	if port < 1 || port > 65535 {
		return nil, errors.New("APP_PORT must be between 1 and 65535")
	}

	return &App{
		Port:        port,
		LogLevel:    strings.ToUpper(lookup("LOG_LEVEL", "INFO")),
		DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
	}, nil
}

func lookup(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}

	return fallback
}
