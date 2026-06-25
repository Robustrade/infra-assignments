#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="${NAMESPACE:-config-service}"
PORT=8080

echo "==> Starting port-forward..."
kubectl -n "$NAMESPACE" port-forward svc/config-service "$PORT:$PORT" &
PF_PID=$!
sleep 3

cleanup() {
  kill "$PF_PID" 2>/dev/null || true
}
trap cleanup EXIT

BASE="http://localhost:$PORT"

echo "=== GET /ping ==="
PONG=$(curl -sf "$BASE/ping")
if [ "$PONG" = "pong" ]; then
  echo "PASS: /ping returned pong"
else
  echo "FAIL: /ping returned '$PONG'"
  exit 1
fi

echo ""
echo "=== POST /configs ==="
RESULT=$(curl -sf -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}')
echo "Response: $RESULT"

echo ""
echo "=== GET /configs/cfg_1 ==="
RESULT=$(curl -sf "$BASE/configs/cfg_1")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"id":"cfg_1"' && echo "PASS: config retrieved" || { echo "FAIL"; exit 1; }

echo ""
echo "=== POST /configs (update) ==="
RESULT=$(curl -sf -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_1","host":"0.0.0.0","port":9090,"app_name":"config-service","log_level":"DEBUG"}')
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"port":9090' && echo "PASS: config updated" || { echo "FAIL"; exit 1; }

echo ""
echo "=== GET /configs/cfg_1 (verify update persisted) ==="
RESULT=$(curl -sf "$BASE/configs/cfg_1")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"port":9090' && echo "$RESULT" | grep -q '"host":"0.0.0.0"' && echo "PASS: update persisted" || { echo "FAIL: update not persisted"; exit 1; }

echo ""
echo "=== GET /configs/nonexistent (expect 404) ==="
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/configs/nonexistent")
if [ "$HTTP_CODE" = "404" ]; then
  echo "PASS: 404 for missing config"
else
  echo "FAIL: expected 404, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (invalid body) ==="
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d '{"id":"cfg_bad"}')
if [ "$HTTP_CODE" = "400" ]; then
  echo "PASS: 400 for invalid body"
else
  echo "FAIL: expected 400, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "All smoke tests passed!"
