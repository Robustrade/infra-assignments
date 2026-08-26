package repository

import (
    "database/sql"
    "config-service/internal/models"
)

type ConfigRepository struct {
    DB *sql.DB
}

func (r *ConfigRepository) GetByID(id string) (*models.Config, error) {
    var cfg models.Config
    err := r.DB.QueryRow("SELECT id, host, port, app_name, log_level FROM configs WHERE id=$1", id).
        Scan(&cfg.ID, &cfg.Host, &cfg.Port, &cfg.AppName, &cfg.LogLevel)
    if err != nil {
        return nil, err
    }
    return &cfg, nil
}

func (r *ConfigRepository) Upsert(cfg models.Config) error {
    _, err := r.DB.Exec(`
        INSERT INTO configs (id, host, port, app_name, log_level)
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (id) DO UPDATE SET host=$2, port=$3, app_name=$4, log_level=$5`,
        cfg.ID, cfg.Host, cfg.Port, cfg.AppName, cfg.LogLevel)
    return err
}
