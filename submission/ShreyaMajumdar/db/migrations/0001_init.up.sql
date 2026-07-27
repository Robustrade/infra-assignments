-- Initial schema for the config service.
--
-- id is an opaque caller-supplied string (e.g. "cfg_1"), so TEXT is the
-- natural key type. The primary key also provides the index that serves
-- GET /configs/:id, so no additional index is needed.
--
-- The CHECK constraints mirror the validation in internal/domain so that a
-- writer that bypasses the API still cannot store an invalid record.

CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT        NOT NULL,
    port       INTEGER     NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT        NOT NULL,
    log_level  TEXT        NOT NULL DEFAULT 'INFO'
                           CHECK (log_level IN ('DEBUG', 'INFO', 'WARN', 'ERROR')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE configs IS 'Application configuration records served by config-service.';
