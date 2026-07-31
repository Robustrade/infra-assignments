-- 001_init.sql
--
-- Schema design notes (see README for full rationale):
--   * id is a caller-supplied natural key (e.g. "cfg_1"), stored as TEXT
--     and used directly as the primary key. There is no separate
--     surrogate id because clients address records by this value and
--     an extra numeric id would just add a redundant unique index.
--   * port is validated at the application layer (1-65535) but we still
--     add a CHECK constraint as a second line of defense in case a
--     future caller talks to the DB directly.
--   * created_at/updated_at give basic auditability and support future
--     "list recently changed configs" queries without extra plumbing.
--   * log_level is constrained to a fixed set of values via CHECK
--     rather than a separate lookup table — the value set is small,
--     static, and not worth a join for.

CREATE TABLE IF NOT EXISTS configs (
    id          TEXT PRIMARY KEY,
    host        TEXT NOT NULL,
    port        INTEGER NOT NULL CHECK (port > 0 AND port <= 65535),
    app_name    TEXT NOT NULL,
    log_level   TEXT NOT NULL CHECK (log_level IN ('DEBUG', 'INFO', 'WARN', 'ERROR')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Supports an anticipated "list configs updated since X" operational
-- query (e.g. for cache invalidation or auditing) without a full scan.
CREATE INDEX IF NOT EXISTS idx_configs_updated_at ON configs (updated_at);
