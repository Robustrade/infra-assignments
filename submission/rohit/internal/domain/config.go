package domain

import (
	"errors"
	"time"
)

// Config represents a configuration record stored in the database.
// The ID is a user-supplied string key (e.g., "cfg_1", "service-auth").
type Config struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	AppName   string    `json:"app_name"`
	LogLevel  string    `json:"log_level"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UpsertConfigRequest is the DTO for creating or updating a config.
type UpsertConfigRequest struct {
	ID       string `json:"id"       binding:"required"`
	Host     string `json:"host"     binding:"required"`
	Port     int    `json:"port"     binding:"required,min=1,max=65535"`
	AppName  string `json:"app_name" binding:"required"`
	LogLevel string `json:"log_level" binding:"required,oneof=DEBUG INFO WARN ERROR"`
}

// Validate applies additional business rules beyond struct tags.
func (r *UpsertConfigRequest) Validate() error {
	if len(r.ID) > 255 {
		return errors.New("id must not exceed 255 characters")
	}
	return nil
}

// Sentinel errors used across layers.
var (
	ErrConfigNotFound = errors.New("config not found")
	ErrInvalidInput   = errors.New("invalid input")
)
