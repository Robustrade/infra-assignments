-- Initial schema for the configuration store. The identifier is caller-supplied
-- and opaque, so it is the natural primary key and the only index the access
-- pattern needs — every query is a lookup by id. The port CHECK mirrors the
-- application-level validation so the invariant holds even if a future writer
-- bypasses the API. Timestamps give basic audit visibility; updated_at is
-- maintained by the upsert statement.

CREATE TABLE IF NOT EXISTS configs (
    id         TEXT PRIMARY KEY,
    host       TEXT        NOT NULL,
    port       INTEGER     NOT NULL CHECK (port BETWEEN 1 AND 65535),
    app_name   TEXT        NOT NULL,
    log_level  TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
