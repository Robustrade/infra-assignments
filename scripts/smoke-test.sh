#!/usr/bin/env bash
# Post-deploy validation: proves the app started, can reach the DB,
# and configs can be created and retrieved end-to-end. Uses the
# NodePort exposed at :30080 (see k8s/app/service.yaml).
set -euo pipefail

BASE_URL="http://localhost:30080"
FAIL=0

check() {
  local desc="$1"; shift
  if "$@"; then
    echo "PASS: ${desc}"
  else
    echo "FAIL: ${desc}"
    FAIL=1
  fi
}

echo "==> Waiting for app to answer /ping (liveness)"
for i in $(seq 1 30); do
  if curl -sf "${BASE_URL}/ping" > /dev/null; then break; fi
  sleep 2
done

check "GET /ping returns pong" bash -c \
  "[ \"\$(curl -sf ${BASE_URL}/ping)\" = 'pong' ]"

check "GET /readyz returns 200 (DB reachable)" bash -c \
  "curl -sf -o /dev/null -w '%{http_code}' ${BASE_URL}/readyz | grep -q 200"

echo "==> Creating a config record"
check "POST /configs creates cfg_smoketest" bash -c \
  "curl -sf -X POST ${BASE_URL}/configs -H 'Content-Type: application/json' -d '{\"id\":\"cfg_smoketest\",\"host\":\"localhost\",\"port\":9090,\"app_name\":\"smoke-test\",\"log_level\":\"INFO\"}' -o /dev/null -w '%{http_code}' | grep -q 200"

echo "==> Retrieving the config record back"
check "GET /configs/cfg_smoketest returns the record" bash -c \
  "curl -sf ${BASE_URL}/configs/cfg_smoketest | grep -q cfg_smoketest"

check "GET /configs/does-not-exist returns 404" bash -c \
  "curl -sf -o /dev/null -w '%{http_code}' ${BASE_URL}/configs/does-not-exist | grep -q 404"

if [ "${FAIL}" -eq 0 ]; then
  echo ""
  echo "All smoke tests passed."
else
  echo ""
  echo "Some smoke tests failed. Check 'kubectl -n config-service logs deploy/config-service'."
  exit 1
fi
