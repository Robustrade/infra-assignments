#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="${NAMESPACE:-config-service}"
CLUSTER_NAME="${CLUSTER_NAME:-config-service}"
KUBE_CONTEXT="${KUBE_CONTEXT:-kind-$CLUSTER_NAME}"
PORT=8080

echo "==> Starting port-forward..."
kubectl --context "$KUBE_CONTEXT" -n "$NAMESPACE" port-forward svc/config-service "$PORT:$PORT" &
PF_PID=$!
sleep 3

cleanup() {
  kill "$PF_PID" 2>/dev/null || true
}
trap cleanup EXIT

BASE="http://localhost:$PORT"

echo "=== GET /ping ==="
echo "Request:  GET $BASE/ping"
PONG=$(curl -sf "$BASE/ping")
echo "Response: $PONG"
if [ "$PONG" = "pong" ]; then
  echo "PASS: /ping returned pong"
else
  echo "FAIL: /ping returned '$PONG'"
  exit 1
fi

echo ""
echo "=== POST /configs (create) ==="
REQ='{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -sf -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"id":"cfg_1"' && echo "PASS: config created" || { echo "FAIL"; exit 1; }

echo ""
echo "=== GET /configs/cfg_1 ==="
echo "Request:  GET $BASE/configs/cfg_1"
RESULT=$(curl -sf "$BASE/configs/cfg_1")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"id":"cfg_1"' && echo "PASS: config retrieved" || { echo "FAIL"; exit 1; }

echo ""
echo "=== POST /configs (update) ==="
REQ='{"id":"cfg_1","host":"0.0.0.0","port":9090,"app_name":"config-service","log_level":"DEBUG"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -sf -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"port":9090' && echo "PASS: config updated" || { echo "FAIL"; exit 1; }

echo ""
echo "=== GET /configs/cfg_1 (verify update persisted) ==="
echo "Request:  GET $BASE/configs/cfg_1"
RESULT=$(curl -sf "$BASE/configs/cfg_1")
echo "Response: $RESULT"
echo "$RESULT" | grep -q '"port":9090' && echo "$RESULT" | grep -q '"host":"0.0.0.0"' && echo "PASS: update persisted" || { echo "FAIL: update not persisted"; exit 1; }

echo ""
echo "=== GET /configs/nonexistent (expect 404) ==="
echo "Request:  GET $BASE/configs/nonexistent"
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/configs/nonexistent")
echo "Response: HTTP $HTTP_CODE"
if [ "$HTTP_CODE" = "404" ]; then
  echo "PASS: 404 for missing config"
else
  echo "FAIL: expected 404, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (missing required fields) ==="
REQ='{"id":"cfg_bad"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -s -w "\n%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
HTTP_CODE=$(echo "$RESULT" | tail -1)
BODY=$(echo "$RESULT" | sed '$d')
echo "Response: HTTP $HTTP_CODE  $BODY"
if [ "$HTTP_CODE" = "400" ]; then
  echo "PASS: 400 for missing required fields"
else
  echo "FAIL: expected 400, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (invalid log_level) ==="
REQ='{"id":"cfg_2","host":"localhost","port":8082,"app_name":"demo-service","log_level":"war"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -s -w "\n%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
HTTP_CODE=$(echo "$RESULT" | tail -1)
BODY=$(echo "$RESULT" | sed '$d')
echo "Response: HTTP $HTTP_CODE  $BODY"
if [ "$HTTP_CODE" = "400" ] && echo "$BODY" | grep -q "log_level must be one of"; then
  echo "PASS: 400 for invalid log_level"
else
  echo "FAIL: expected 400 with log_level error, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (invalid port) ==="
REQ='{"id":"cfg_2","host":"localhost","port":100000,"app_name":"demo-service","log_level":"INFO"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -s -w "\n%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
HTTP_CODE=$(echo "$RESULT" | tail -1)
BODY=$(echo "$RESULT" | sed '$d')
echo "Response: HTTP $HTTP_CODE  $BODY"
if [ "$HTTP_CODE" = "400" ] && echo "$BODY" | grep -q "port must be between"; then
  echo "PASS: 400 for invalid port"
else
  echo "FAIL: expected 400 with port error, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (empty host) ==="
REQ='{"id":"cfg_2","host":"","port":8080,"app_name":"demo-service","log_level":"INFO"}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -s -w "\n%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
HTTP_CODE=$(echo "$RESULT" | tail -1)
BODY=$(echo "$RESULT" | sed '$d')
echo "Response: HTTP $HTTP_CODE  $BODY"
if [ "$HTTP_CODE" = "400" ] && echo "$BODY" | grep -q "host is required"; then
  echo "PASS: 400 for empty host"
else
  echo "FAIL: expected 400 with host error, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== POST /configs (malformed JSON) ==="
REQ='{"id":"cfg_2","host":,"port":8080}'
echo "Request:  POST $BASE/configs  Body: $REQ"
RESULT=$(curl -s -w "\n%{http_code}" -X POST "$BASE/configs" \
  -H "Content-Type: application/json" \
  -d "$REQ")
HTTP_CODE=$(echo "$RESULT" | tail -1)
BODY=$(echo "$RESULT" | sed '$d')
echo "Response: HTTP $HTTP_CODE  $BODY"
if [ "$HTTP_CODE" = "400" ] && echo "$BODY" | grep -q "invalid request body"; then
  echo "PASS: 400 for malformed JSON"
else
  echo "FAIL: expected 400 with invalid body error, got $HTTP_CODE"
  exit 1
fi

echo ""
echo "All smoke tests passed!"
