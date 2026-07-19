package domain

import (
	"errors"
	"strings"
	"time"
)

var validLogLevels = map[string]bool{
	"DEBUG": true,
	"INFO":  true,
	"WARN":  true,
	"ERROR": true,
}

var (
	ErrInvalidID       = errors.New("id must be non-empty and at most 128 characters")
	ErrInvalidHost     = errors.New("host must be non-empty")
	ErrInvalidPort     = errors.New("port must be between 1 and 65535")
	ErrInvalidAppName  = errors.New("app_name must be non-empty")
	ErrInvalidLogLevel = errors.New("log_level must be one of DEBUG, INFO, WARN, ERROR")
	ErrNotFound        = errors.New("config not found")
)

// Config represents a single configuration record.
type Config struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	AppName   string    `json:"app_name"`
	LogLevel  string    `json:"log_level"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// Validate normalizes and checks the fields required to persist a Config.
func (c *Config) Validate() error {
	if len(c.ID) == 0 || len(c.ID) > 128 {
		return ErrInvalidID
	}
	if strings.TrimSpace(c.Host) == "" {
		return ErrInvalidHost
	}
	if c.Port < 1 || c.Port > 65535 {
		return ErrInvalidPort
	}
	if strings.TrimSpace(c.AppName) == "" {
		return ErrInvalidAppName
	}

	level := strings.ToUpper(strings.TrimSpace(c.LogLevel))
	if !validLogLevels[level] {
		return ErrInvalidLogLevel
	}
	c.LogLevel = level

	return nil
}
