-- 000001_create_configs.up.sql
-- Creates the configs table and associated index.
-- Run automatically on app startup via golang-migrate.

CREATE TABLE IF NOT EXISTS configs (
    id          TEXT        PRIMARY KEY,
    host        TEXT        NOT NULL,
    port        INTEGER     NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name    TEXT        NOT NULL,
    log_level   TEXT        NOT NULL DEFAULT 'INFO'
                            CHECK (log_level IN ('DEBUG', 'INFO', 'WARN', 'ERROR')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
