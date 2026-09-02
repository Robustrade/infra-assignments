#!/usr/bin/env bash
# smoke-test.sh — End-to-end validation against the running service.
# Usage:
#   BASE_URL=http://localhost:8080 ./scripts/smoke-test.sh
#   (or let the Makefile set BASE_URL via port-forward)
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8080}"
PASS=0
FAIL=0

log()  { echo "[smoke] $*"; }
ok()   { echo "  ✓ $*"; PASS=$((PASS + 1)); }
fail() { echo "  ✗ $*" >&2; FAIL=$((FAIL + 1)); }

assert_status() {
  local label="$1"
  local expected="$2"
  local actual="$3"
  if [[ "$actual" == "$expected" ]]; then
    ok "${label} → HTTP ${actual}"
  else
    fail "${label} → expected HTTP ${expected}, got ${actual}"
  fi
}

log "Running smoke tests against ${BASE_URL}"
echo ""

# ── 1. Liveness ───────────────────────────────────────────────────────────────
log "1. Liveness check (GET /ping)"
status=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/ping")
assert_status "/ping" "200" "$status"
body=$(curl -s "${BASE_URL}/ping")
if [[ "$body" == "pong" ]]; then
  ok "/ping body = 'pong'"
else
  fail "/ping body expected 'pong', got '${body}'"
fi

# ── 2. Readiness ──────────────────────────────────────────────────────────────
log "2. Readiness check (GET /ready)"
status=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/ready")
assert_status "/ready" "200" "$status"

# ── 3. Create config ──────────────────────────────────────────────────────────
log "3. Create config (POST /configs → expect 201)"
status=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "${BASE_URL}/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_smoke","host":"localhost","port":8080,"app_name":"smoke-test","log_level":"INFO"}')
assert_status "POST /configs (insert)" "201" "$status"

# ── 4. Retrieve config ────────────────────────────────────────────────────────
log "4. Retrieve config (GET /configs/cfg_smoke → expect 200)"
status=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/configs/cfg_smoke")
assert_status "GET /configs/cfg_smoke" "200" "$status"

body=$(curl -s "${BASE_URL}/configs/cfg_smoke")
id=$(echo "$body" | grep -o '"id":"[^"]*"' | cut -d'"' -f4)
if [[ "$id" == "cfg_smoke" ]]; then
  ok "Retrieved id = '${id}'"
else
  fail "Retrieved id expected 'cfg_smoke', got '${id}'"
fi

# ── 5. Upsert (update existing) ───────────────────────────────────────────────
log "5. Upsert existing config (POST /configs → expect 200)"
status=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "${BASE_URL}/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_smoke","host":"remotehost","port":9090,"app_name":"smoke-test","log_level":"DEBUG"}')
assert_status "POST /configs (update)" "200" "$status"

body=$(curl -s "${BASE_URL}/configs/cfg_smoke")
host=$(echo "$body" | grep -o '"host":"[^"]*"' | cut -d'"' -f4)
if [[ "$host" == "remotehost" ]]; then
  ok "Updated host = '${host}'"
else
  fail "Updated host expected 'remotehost', got '${host}'"
fi

# ── 6. Not Found ──────────────────────────────────────────────────────────────
log "6. Not found (GET /configs/nonexistent → expect 404)"
status=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/configs/nonexistent")
assert_status "GET /configs/nonexistent" "404" "$status"

# ── 7. Validation error ───────────────────────────────────────────────────────
log "7. Validation error (POST with missing id → expect 400)"
status=$(curl -s -o /dev/null -w "%{http_code}" \
  -X POST "${BASE_URL}/configs" \
  -H "Content-Type: application/json" \
  -d '{"host":"localhost","port":80,"app_name":"x","log_level":"INFO"}')
assert_status "POST /configs (no id)" "400" "$status"

# ── 8. Prometheus Metrics ─────────────────────────────────────────────────────
log "8. Prometheus metrics check (GET /metrics)"
metrics_body=$(curl -s "${BASE_URL}/metrics")
status=$(curl -s -o /dev/null -w "%{http_code}" "${BASE_URL}/metrics")
assert_status "GET /metrics" "200" "$status"

if echo "$metrics_body" | grep -q "config_service_http_requests_total"; then
  pass "Metrics contains config_service_http_requests_total"
else
  fail "Metrics missing config_service_http_requests_total"
fi

if echo "$metrics_body" | grep -q "config_service_db_operations_total"; then
  pass "Metrics contains config_service_db_operations_total"
else
  fail "Metrics missing config_service_db_operations_total"
fi

# ── Summary ───────────────────────────────────────────────────────────────────
echo ""
echo "Results: ${PASS} passed, ${FAIL} failed"
if [[ "$FAIL" -gt 0 ]]; then
  echo "SMOKE TEST FAILED" >&2
  exit 1
fi
echo "SMOKE TEST PASSED"
