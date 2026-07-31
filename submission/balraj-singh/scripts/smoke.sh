#!/usr/bin/env bash
# End-to-end proof that the deployed system works, not just that pods are green.
# It waits for the rollout, opens a port-forward, then writes a record and reads
# it back: a passing run means the HTTP layer, the service, the database
# connection and the migration that created the table are all correct. The
# port-forward is always torn down through a trap, so a failed assertion does not
# leave a stray process behind.

set -euo pipefail

NAMESPACE="${NAMESPACE:-config-service}"
SERVICE="${SERVICE:-config-service}"
LOCAL_PORT="${LOCAL_PORT:-18080}"
BASE_URL="http://127.0.0.1:${LOCAL_PORT}"
RECORD_ID="smoke_cfg"
RECORD_HOST="smoke.local"

kubectl -n "${NAMESPACE}" rollout status "deploy/${SERVICE}" --timeout=120s

kubectl -n "${NAMESPACE}" port-forward "svc/${SERVICE}" "${LOCAL_PORT}:8080" >/dev/null 2>&1 &
PORT_FORWARD_PID=$!

cleanup() {
  kill "${PORT_FORWARD_PID}" 2>/dev/null || true
  wait "${PORT_FORWARD_PID}" 2>/dev/null || true
}
trap cleanup EXIT

for _ in $(seq 1 30); do
  if curl -fsS "${BASE_URL}/ping" >/dev/null 2>&1; then
    break
  fi
  sleep 0.5
done

echo "checking liveness"
PING=$(curl -fsS "${BASE_URL}/ping")
if [ "${PING}" != "pong" ]; then
  echo "expected pong from /ping, got: ${PING}" >&2
  exit 1
fi

echo "checking readiness"
curl -fsS "${BASE_URL}/healthz" >/dev/null

echo "writing config ${RECORD_ID}"
curl -fsS -X POST "${BASE_URL}/configs" \
  -H 'Content-Type: application/json' \
  -d "{\"id\":\"${RECORD_ID}\",\"host\":\"${RECORD_HOST}\",\"port\":8080,\"app_name\":\"config-service\",\"log_level\":\"INFO\"}" \
  >/dev/null

echo "reading config ${RECORD_ID} back"
STORED=$(curl -fsS "${BASE_URL}/configs/${RECORD_ID}")
if ! echo "${STORED}" | grep -q "\"host\":\"${RECORD_HOST}\""; then
  echo "round trip failed, got: ${STORED}" >&2
  exit 1
fi

echo "checking 404 handling"
MISSING_STATUS=$(curl -s -o /dev/null -w '%{http_code}' "${BASE_URL}/configs/does_not_exist")
if [ "${MISSING_STATUS}" != "404" ]; then
  echo "expected 404 for an unknown id, got: ${MISSING_STATUS}" >&2
  exit 1
fi

echo "SMOKE OK"
