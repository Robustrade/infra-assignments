#!/usr/bin/env bash
# scripts/smoke-test.sh
#
# Validates that the deployed service behaves correctly.
# Runs against a live endpoint — pass BASE_URL as env var or first argument.
#
# Usage:
#   BASE_URL=http://192.168.49.2:30080 ./scripts/smoke-test.sh
#   ./scripts/smoke-test.sh http://localhost:8080

set -euo pipefail

BASE_URL="${BASE_URL:-${1:-http://localhost:8080}}"
PASS=0
FAIL=0

check() {
  local desc="$1"; local expected="$2"; local actual="$3"
  if echo "$actual" | grep -q "$expected"; then
    echo "  ✅ $desc"
    ((PASS++)) || true
  else
    echo "  ❌ $desc (expected: '$expected', got: '$actual')"
    ((FAIL++)) || true
  fi
}

echo "==> Smoke tests against ${BASE_URL}"
echo ""

# 1. Liveness
echo "── /ping"
RESP=$(curl -sf "${BASE_URL}/ping")
check "returns 'pong'" "pong" "$RESP"

# 2. Readiness
echo "── /ready"
RESP=$(curl -sf "${BASE_URL}/ready")
check "returns 'ready'" "ready" "$RESP"

# 3. Upsert
echo "── POST /configs"
RESP=$(curl -sf -X POST "${BASE_URL}/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"smoke_1","host":"localhost","port":9090,"app_name":"smoke-test","log_level":"INFO"}')
check "returns id 'smoke_1'" "smoke_1" "$RESP"
check "returns app_name" "smoke-test" "$RESP"

# 4. Get
echo "── GET /configs/smoke_1"
RESP=$(curl -sf "${BASE_URL}/configs/smoke_1")
check "returns config" "smoke_1" "$RESP"
check "port is 9090" "9090" "$RESP"

# 5. Update (upsert idempotency)
echo "── POST /configs (update)"
RESP=$(curl -sf -X POST "${BASE_URL}/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"smoke_1","host":"localhost","port":7070,"app_name":"smoke-test","log_level":"DEBUG"}')
check "updated port is 7070" "7070" "$RESP"

# 6. Not Found
echo "── GET /configs/does-not-exist"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/configs/does-not-exist")
check "returns 404" "404" "$HTTP_CODE"

echo ""
echo "Results: ${PASS} passed, ${FAIL} failed"
[ "$FAIL" -eq 0 ]
