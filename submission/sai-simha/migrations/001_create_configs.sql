CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT NOT NULL,
    port       INTEGER NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name   TEXT NOT NULL,
    log_level  TEXT NOT NULL DEFAULT 'INFO' CHECK (log_level IN ('TRACE','DEBUG','INFO','WARN','ERROR','FATAL')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
