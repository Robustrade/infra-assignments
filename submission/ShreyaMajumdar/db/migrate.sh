#!/bin/sh
# Applies pending *.up.sql migrations in lexical order.
#
# Deliberately small: it runs inside a Kubernetes Job using the stock postgres
# image, so there is no extra tool or Go dependency to install. Applied
# versions are recorded in schema_migrations, so re-running the Job is a no-op
# rather than a re-apply. A project with a real migration history should move
# to golang-migrate or Flyway; this covers a single-table schema honestly
# without pretending to be more than it is.
set -eu

: "${DATABASE_URL:?DATABASE_URL must be set}"

MIGRATIONS_DIR="${MIGRATIONS_DIR:-/migrations}"

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -c \
  "CREATE TABLE IF NOT EXISTS schema_migrations (
     version    TEXT PRIMARY KEY,
     applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
   );"

for file in "$MIGRATIONS_DIR"/*.up.sql; do
  [ -e "$file" ] || { echo "no migrations found in $MIGRATIONS_DIR"; exit 0; }

  version=$(basename "$file" .up.sql)

  applied=$(psql "$DATABASE_URL" -tAc \
    "SELECT 1 FROM schema_migrations WHERE version = '$version';")

  if [ "$applied" = "1" ]; then
    echo "already applied: $version"
    continue
  fi

  echo "applying: $version"

  # -1 wraps the file in a single transaction so a failure leaves no
  # half-applied schema behind.
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -1 -f "$file"

  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q -c \
    "INSERT INTO schema_migrations (version) VALUES ('$version');"

  echo "applied: $version"
done

echo "migrations up to date"
