#!/usr/bin/env bash
# Applies the SQL migrations in ./migrations against the in-cluster Postgres,
# reached via a temporary port-forward. Not required for normal operation —
# the app applies these same migrations itself on startup — this is for
# inspecting/re-running schema changes in isolation.
set -euo pipefail

NAMESPACE="config-service"
LOCAL_PORT=15432

if ! command -v migrate >/dev/null 2>&1; then
  echo "golang-migrate CLI not found on PATH."
  echo "Install it from https://github.com/golang-migrate/migrate/releases, or skip:"
  echo "the app already applies these migrations automatically on startup."
  exit 1
fi

kubectl -n "$NAMESPACE" port-forward svc/postgres "$LOCAL_PORT:5432" >/tmp/pf-migrate.log 2>&1 &
PF_PID=$!
trap 'kill $PF_PID 2>/dev/null || true' EXIT

DB_USER=$(kubectl -n "$NAMESPACE" get secret config-service-db-credentials -o jsonpath='{.data.DB_USER}' | base64 -d)
DB_PASSWORD=$(kubectl -n "$NAMESPACE" get secret config-service-db-credentials -o jsonpath='{.data.DB_PASSWORD}' | base64 -d)
DB_NAME=$(kubectl -n "$NAMESPACE" get configmap config-service-db-config -o jsonpath='{.data.DB_NAME}')

sleep 2 # let the port-forward establish

migrate -source "file://migrations" \
        -database "postgres://${DB_USER}:${DB_PASSWORD}@localhost:${LOCAL_PORT}/${DB_NAME}?sslmode=disable" \
        up

echo "Migrations applied."
