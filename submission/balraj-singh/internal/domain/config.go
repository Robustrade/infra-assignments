// Domain model for configuration records. Config is the single record type the
// service stores and returns, and Validate is the only authority on what makes a
// record acceptable — the HTTP layer and the database CHECK constraints both
// enforce these same rules. Validate normalises log_level to upper case so that
// storage always holds a canonical value.

package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Config struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	AppName  string `json:"app_name"`
	LogLevel string `json:"log_level"`
}

var LogLevels = []string{"DEBUG", "INFO", "WARN", "ERROR"}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.ID) == "" {
		return errors.New("id is required")
	}

	if strings.TrimSpace(c.Host) == "" {
		return errors.New("host is required")
	}

	if strings.TrimSpace(c.AppName) == "" {
		return errors.New("app_name is required")
	}

	if c.Port < 1 || c.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}

	level := strings.ToUpper(strings.TrimSpace(c.LogLevel))
	if !slices.Contains(LogLevels, level) {
		return fmt.Errorf("log_level must be one of %s", strings.Join(LogLevels, ", "))
	}

	c.LogLevel = level

	return nil
}
