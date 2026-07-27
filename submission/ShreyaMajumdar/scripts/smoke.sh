#!/usr/bin/env bash
#
# End-to-end verification against the deployed service.
#
# Exits non-zero on the first failure so `make up` fails loudly rather than
# reporting success over a broken deployment.
set -euo pipefail

CLUSTER="${CLUSTER:-config-service}"
NAMESPACE="${NAMESPACE:-config-service}"
LOCAL_PORT="${LOCAL_PORT:-18080}"

KUBECTL=(kubectl --context "kind-${CLUSTER}" -n "${NAMESPACE}")
BASE="http://127.0.0.1:${LOCAL_PORT}"
ID="smoke-$(date +%s)"

pf_pid=""

cleanup() {
  if [[ -n "${pf_pid}" ]]; then
    kill "${pf_pid}" 2>/dev/null || true
    wait "${pf_pid}" 2>/dev/null || true
  fi
}
trap cleanup EXIT

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

start_port_forward() {
  cleanup
  "${KUBECTL[@]}" port-forward "svc/config-service" "${LOCAL_PORT}:8080" \
    >/dev/null 2>&1 &
  pf_pid=$!

  local ready=0
  for _ in $(seq 1 30); do
    if curl -fsS "${BASE}/ping" >/dev/null 2>&1; then
      ready=1
      break
    fi
    sleep 1
  done

  if [[ "${ready}" -ne 1 ]]; then
    fail "service never became reachable on ${BASE}"
  fi
}

status_of() {
  curl -sS -o /dev/null -w '%{http_code}' "$@"
}

echo "==> opening a port-forward to config-service"
start_port_forward

echo "==> GET /ping returns pong"
body="$(curl -fsS "${BASE}/ping")"
[[ "${body}" == "pong" ]] || fail "expected 'pong', got '${body}'"

echo "==> GET /healthz/ready reports the database is reachable"
code="$(status_of "${BASE}/healthz/ready")"
[[ "${code}" == "200" ]] || fail "readiness returned ${code}, expected 200"

echo "==> POST /configs creates a record"
payload="$(printf '{"id":"%s","host":"db.internal","port":5432,"app_name":"smoke-test","log_level":"DEBUG"}' "${ID}")"
code="$(curl -sS -o /dev/null -w '%{http_code}' \
  -X POST "${BASE}/configs" \
  -H 'Content-Type: application/json' \
  -d "${payload}")"
[[ "${code}" == "200" ]] || fail "POST /configs returned ${code}, expected 200"

echo "==> GET /configs/{id} returns what was written"
got="$(curl -fsS "${BASE}/configs/${ID}")"
grep -q '"app_name":"smoke-test"' <<<"${got}" \
  || fail "unexpected body: ${got}"

echo "==> POST /configs rejects an out-of-range port"
code="$(curl -sS -o /dev/null -w '%{http_code}' \
  -X POST "${BASE}/configs" \
  -H 'Content-Type: application/json' \
  -d '{"id":"smoke-invalid","host":"h","port":70000,"app_name":"a"}')"
[[ "${code}" == "400" ]] || fail "invalid port returned ${code}, expected 400"

echo "==> GET /configs/{id} for a missing record returns 404"
code="$(status_of "${BASE}/configs/definitely-does-not-exist")"
[[ "${code}" == "404" ]] || fail "missing record returned ${code}, expected 404"

# The check that actually proves PostgreSQL is in use: if the service were
# still on the in-memory fallback, the record would not survive a new pod.
echo "==> restarting the deployment to confirm the record persisted"
"${KUBECTL[@]}" rollout restart deployment/config-service >/dev/null
"${KUBECTL[@]}" rollout status deployment/config-service --timeout=180s >/dev/null

start_port_forward

got="$(curl -fsS "${BASE}/configs/${ID}")"
grep -q '"app_name":"smoke-test"' <<<"${got}" \
  || fail "record did not survive a restart, so storage is not durable: ${got}"

echo
echo "All smoke checks passed."
