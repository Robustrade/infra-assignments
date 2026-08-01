package domain

import (
	"errors"
	"fmt"
)

// ErrValidation wraps any Config validation failure so callers (the HTTP
// handler) can distinguish a 400 from an unexpected 500.
var ErrValidation = errors.New("validation error")

// Config holds the fields for a configuration record.
// ID is the caller-supplied identifier used for lookups and upserts.
type Config struct {
	ID        string `json:"id"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	AppName   string `json:"app_name"`
	LogLevel  string `json:"log_level"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

var validLogLevels = map[string]bool{
	"DEBUG": true,
	"INFO":  true,
	"WARN":  true,
	"ERROR": true,
}

// Validate checks that a Config satisfies the constraints required before
// it is persisted. It normalizes LogLevel to uppercase and defaults it to
// INFO when empty, matching the database column default.
func (c *Config) Validate() error {
	if c.ID == "" {
		return fmt.Errorf("id is required")
	}
	if c.Host == "" {
		return fmt.Errorf("host is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", c.Port)
	}
	if c.AppName == "" {
		return fmt.Errorf("app_name is required")
	}
	if c.LogLevel == "" {
		c.LogLevel = "INFO"
	}
	if !validLogLevels[c.LogLevel] {
		return fmt.Errorf("log_level must be one of DEBUG, INFO, WARN, ERROR, got %q", c.LogLevel)
	}
	return nil
}
