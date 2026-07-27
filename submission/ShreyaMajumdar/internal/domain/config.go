package domain

import (
	"errors"
	"fmt"
)

// ErrValidation is returned when a Config fails validation. Callers use
// errors.Is to map it to a 400 response.
var ErrValidation = errors.New("validation error")

// Valid log levels accepted by the API. Kept in sync with the CHECK
// constraint in db/migrations/0001_init.up.sql.
var validLogLevels = map[string]bool{
	"DEBUG": true,
	"INFO":  true,
	"WARN":  true,
	"ERROR": true,
}

// Config holds the fields for a configuration record.
type Config struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	AppName  string `json:"app_name"`
	LogLevel string `json:"log_level"`
}

// Normalise applies defaults for optional fields. It is called before
// Validate so that an omitted log level does not fail the request.
func (c *Config) Normalise() {
	if c.LogLevel == "" {
		c.LogLevel = "INFO"
	}
}

// Validate checks that the record is safe to persist. The same rules are
// enforced by CHECK constraints in the database, so a caller that bypasses
// this layer still cannot write bad data.
func (c *Config) Validate() error {
	switch {
	case c.ID == "":
		return fmt.Errorf("%w: id is required", ErrValidation)
	case c.Host == "":
		return fmt.Errorf("%w: host is required", ErrValidation)
	case c.AppName == "":
		return fmt.Errorf("%w: app_name is required", ErrValidation)
	case c.Port < 1 || c.Port > 65535:
		return fmt.Errorf("%w: port must be between 1 and 65535", ErrValidation)
	case !validLogLevels[c.LogLevel]:
		return fmt.Errorf("%w: log_level must be one of DEBUG, INFO, WARN, ERROR", ErrValidation)
	}

	return nil
}
