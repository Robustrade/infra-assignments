package model

import "time"

// Config represents a single configuration record.
// ID is a caller-supplied, human-readable identifier (e.g. "cfg_1"),
// not a database-generated surrogate key. This is intentional: clients
// need a stable, predictable key to upsert against.
type Config struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	AppName   string    `json:"app_name"`
	LogLevel  string    `json:"log_level"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate applies basic field-level validation before persistence.
// Kept intentionally small: this is not a full validation framework,
// just enough to reject obviously malformed input at the boundary.
func (c *Config) Validate() []string {
	var errs []string

	if c.ID == "" {
		errs = append(errs, "id is required")
	}
	if c.Host == "" {
		errs = append(errs, "host is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		errs = append(errs, "port must be between 1 and 65535")
	}
	if c.AppName == "" {
		errs = append(errs, "app_name is required")
	}

	switch c.LogLevel {
	case "DEBUG", "INFO", "WARN", "ERROR":
		// valid
	case "":
		errs = append(errs, "log_level is required")
	default:
		errs = append(errs, "log_level must be one of DEBUG, INFO, WARN, ERROR")
	}

	return errs
}
