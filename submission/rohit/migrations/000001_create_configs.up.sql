-- Migration: 000001_create_configs
-- Creates the configs table.
--
-- Schema decisions:
--   id        TEXT PRIMARY KEY  — user-supplied string keys (e.g. "cfg_1")
--                                 are more ergonomic than auto-increment ints
--                                 and avoid the need for a secondary index on
--                                 a "name" column.
--   port      INTEGER           — fits in 2 bytes but INTEGER is fine at this
--                                 scale; a CHECK constraint enforces the valid
--                                 TCP port range.
--   log_level TEXT with CHECK   — keeps the domain explicit without adding an
--                                 enum type that would require a migration to
--                                 extend.
--   created_at/updated_at       — default to now(); updated_at is bumped on
--                                 every upsert via the ON CONFLICT clause in
--                                 the repository layer.

CREATE TABLE IF NOT EXISTS configs (
    id         TEXT         PRIMARY KEY,
    host       TEXT         NOT NULL,
    port       INTEGER      NOT NULL CHECK (port >= 1 AND port <= 65535),
    app_name   TEXT         NOT NULL,
    log_level  TEXT         NOT NULL CHECK (log_level IN ('DEBUG','INFO','WARN','ERROR')),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- Index on app_name to support future listing/filtering queries.
CREATE INDEX IF NOT EXISTS idx_configs_app_name ON configs (app_name);
