package config

import (
	"fmt"
	"os"
)

// AppConfig is populated entirely from environment variables so the same
// binary/image works unmodified across local, CI, and (eventually)
// production, with only the environment differing.
type AppConfig struct {
	AppPort  string
	LogLevel string

	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
}

func Load() (*AppConfig, error) {
	cfg := &AppConfig{
		AppPort:    getEnvDefault("APP_PORT", "8080"),
		LogLevel:   getEnvDefault("LOG_LEVEL", "INFO"),
		DBHost:     getEnvDefault("DB_HOST", "localhost"),
		DBPort:     getEnvDefault("DB_PORT", "5432"),
		DBName:     getEnvDefault("DB_NAME", "configservice"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
	}

	if cfg.DBUser == "" {
		return nil, fmt.Errorf("DB_USER is required")
	}
	if cfg.DBPassword == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}

	return cfg, nil
}

// DSN builds the Postgres connection string for pgx/pgxpool. Never logged in
// full since it contains the password.
func (c *AppConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

// MigrationDSN uses the "pgx5://" scheme, which is what golang-migrate's
// pgx5 database driver registers itself under (a distinct scheme from the
// "postgres://" that pgxpool accepts).
func (c *AppConfig) MigrationDSN() string {
	return fmt.Sprintf(
		"pgx5://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}

func getEnvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
