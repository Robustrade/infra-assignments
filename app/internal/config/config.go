package config

import (
	"fmt"
	"os"
)

// AppConfig holds everything the process needs at startup.
// Deliberately flat and loaded once from the environment — this is how
// the app receives DB connection details, per the 12-factor pattern
// used across the k8s manifests (ConfigMap for non-secret values,
// Secret for credentials).
type AppConfig struct {
	Port        string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
}

// Load reads configuration from environment variables and applies
// sane local-dev defaults so `go run` works without a .env file.
func Load() (*AppConfig, error) {
	cfg := &AppConfig{
		Port:       getEnv("APP_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "configservice"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	if cfg.DBUser == "" || cfg.DBName == "" {
		return nil, fmt.Errorf("DB_USER and DB_NAME must not be empty")
	}

	return cfg, nil
}

// DSN builds the postgres connection string consumed by lib/pq.
func (c *AppConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
