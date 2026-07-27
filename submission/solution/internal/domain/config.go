package domain

import (
	"fmt"
	"strings"
)

// Config is a single configuration record managed by the service.
//
// ID is a client-supplied stable identifier (for example "cfg_1"). It is the
// primary key and the value used by GET /configs/{id}.
type Config struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	AppName  string `json:"app_name"`
	LogLevel string `json:"log_level"`
}

// validLogLevels is the closed set of accepted log levels. Keeping this small
// and explicit means the API rejects typos instead of silently storing them.
var validLogLevels = map[string]struct{}{
	"DEBUG": {},
	"INFO":  {},
	"WARN":  {},
	"ERROR": {},
}

// Validate enforces the invariants required before a Config may be persisted.
// It returns a ValidationError describing the first problem it finds so the
// handler can translate it into a 400 response.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.ID) == "" {
		return &ValidationError{Field: "id", Msg: "must not be empty"}
	}
	if strings.TrimSpace(c.Host) == "" {
		return &ValidationError{Field: "host", Msg: "must not be empty"}
	}
	if c.Port < 1 || c.Port > 65535 {
		return &ValidationError{Field: "port", Msg: "must be between 1 and 65535"}
	}
	if strings.TrimSpace(c.AppName) == "" {
		return &ValidationError{Field: "app_name", Msg: "must not be empty"}
	}
	level := strings.ToUpper(strings.TrimSpace(c.LogLevel))
	if _, ok := validLogLevels[level]; !ok {
		return &ValidationError{Field: "log_level", Msg: "must be one of DEBUG, INFO, WARN, ERROR"}
	}
	c.LogLevel = level
	return nil
}

// ValidationError is returned when a Config fails input validation.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Msg)
}
