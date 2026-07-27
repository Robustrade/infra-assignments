-- 0001_init: base schema for the config service.
--
-- Design notes:
--   * id is the natural, client-supplied primary key (e.g. "cfg_1"). Upserts
--     key off it via ON CONFLICT, giving idempotent create-or-update.
--   * port is SMALLINT with a CHECK constraint mirroring the app-level
--     validation (1..65535) so the database stays correct even if a future
--     writer bypasses the service.
--   * log_level is constrained to the supported set.
--   * updated_at is maintained by the application on every upsert; created_at
--     is set once by the default.

CREATE TABLE IF NOT EXISTS configs (
    id         TEXT        PRIMARY KEY,
    host       TEXT        NOT NULL,
    port       INTEGER     NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT        NOT NULL,
    log_level  TEXT        NOT NULL CHECK (log_level IN ('DEBUG', 'INFO', 'WARN', 'ERROR')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- app_name is a common lookup/filter dimension; index it for future queries.
CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
