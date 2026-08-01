#!/usr/bin/env bash
# End-to-end smoke test against a deployed config-service: liveness,
# readiness (which requires the database to actually be reachable), then a
# create/read round trip through the real HTTP API and Postgres.
set -euo pipefail

NAMESPACE="${NAMESPACE:-config-service}"
LOCAL_PORT="${LOCAL_PORT:-18080}"
BASE_URL="http://localhost:${LOCAL_PORT}"

cleanup() {
  if [[ -n "${PF_PID:-}" ]]; then
    kill "${PF_PID}" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

echo "==> starting port-forward on :${LOCAL_PORT}"
kubectl -n "${NAMESPACE}" port-forward svc/config-service "${LOCAL_PORT}:8080" >/tmp/smoke-test-pf.log 2>&1 &
PF_PID=$!

for _ in $(seq 1 20); do
  if curl -sf "${BASE_URL}/ping" >/dev/null 2>&1; then
    break
  fi
  sleep 1
done

echo "==> GET /ping"
ping_body="$(curl -sf "${BASE_URL}/ping")"
[[ "${ping_body}" == "pong" ]] || { echo "FAIL: expected pong, got '${ping_body}'"; exit 1; }
echo "OK: ${ping_body}"

echo "==> GET /readyz"
ready_status="$(curl -s -o /dev/null -w '%{http_code}' "${BASE_URL}/readyz")"
[[ "${ready_status}" == "200" ]] || { echo "FAIL: readyz returned ${ready_status}, database not reachable"; exit 1; }
echo "OK: 200 (database reachable)"

CFG_ID="smoke-test-$(date +%s)"
echo "==> POST /configs (id=${CFG_ID})"
post_status="$(curl -s -o /tmp/smoke-test-post.json -w '%{http_code}' -X POST "${BASE_URL}/configs" \
  -H 'Content-Type: application/json' \
  -d "{\"id\":\"${CFG_ID}\",\"host\":\"localhost\",\"port\":8080,\"app_name\":\"smoke-test\",\"log_level\":\"INFO\"}")"
[[ "${post_status}" == "200" ]] || { echo "FAIL: POST /configs returned ${post_status}"; cat /tmp/smoke-test-post.json; exit 1; }
echo "OK: 200"

echo "==> GET /configs/${CFG_ID}"
get_body="$(curl -sf "${BASE_URL}/configs/${CFG_ID}")"
echo "${get_body}" | grep -q "\"host\":\"localhost\"" || { echo "FAIL: unexpected body: ${get_body}"; exit 1; }
echo "OK: ${get_body}"

echo "==> all smoke tests passed"
