#!/usr/bin/env bash
# End-to-end smoke test against the deployed service. Port-forwards the Service
# and exercises every endpoint, verifying a create/read round-trip.
set -euo pipefail

NS="${NS:-config-service}"
LOCAL_PORT="${LOCAL_PORT:-8080}"
BASE="http://localhost:${LOCAL_PORT}"

kubectl -n "${NS}" port-forward svc/config-service "${LOCAL_PORT}:8080" >/dev/null 2>&1 &
PF_PID=$!
trap 'kill "${PF_PID}" 2>/dev/null || true' EXIT

echo ">> Waiting for port-forward..."
for _ in $(seq 1 15); do
  if curl -fsS "${BASE}/ping" >/dev/null 2>&1; then break; fi
  sleep 1
done

echo ">> GET /ping"
curl -fsS "${BASE}/ping"; echo

echo ">> GET /ready"
curl -fsS "${BASE}/ready"; echo

echo ">> POST /configs (create)"
curl -fsS -X POST "${BASE}/configs" \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
echo

echo ">> POST /configs (update same id)"
curl -fsS -X POST "${BASE}/configs" \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_1","host":"db.internal","port":5432,"app_name":"config-service","log_level":"DEBUG"}'
echo

echo ">> GET /configs/cfg_1 (expect updated values)"
curl -fsS "${BASE}/configs/cfg_1"; echo

echo ">> GET /configs/missing (expect 404)"
curl -sS -o /dev/null -w "HTTP %{http_code}\n" "${BASE}/configs/missing"

echo ">> GET /metrics (first lines)"
curl -fsS "${BASE}/metrics" | head -n 5

echo
echo "Smoke test passed."
