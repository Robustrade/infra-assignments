#!/usr/bin/env bash
# End-to-end smoke test: waits for rollout, checks liveness/readiness, then
# proves the full create -> read round trip against the deployed service.
set -euo pipefail

NAMESPACE="config-service"
LOCAL_PORT=18080
RELEASE="config-service"

echo "==> Waiting for rollout to finish..."
kubectl -n "$NAMESPACE" rollout status "deploy/${RELEASE}-config-service" --timeout=120s

echo "==> Starting port-forward on localhost:${LOCAL_PORT}..."
kubectl -n "$NAMESPACE" port-forward "svc/${RELEASE}-config-service" "${LOCAL_PORT}:8080" >/tmp/pf-validate.log 2>&1 &
PF_PID=$!
trap 'kill $PF_PID 2>/dev/null || true' EXIT

# give the port-forward a moment to establish
for _ in $(seq 1 10); do
  if curl -s -o /dev/null "http://localhost:${LOCAL_PORT}/ping"; then
    break
  fi
  sleep 1
done

echo "==> GET /ping"
PING_BODY=$(curl -sf "http://localhost:${LOCAL_PORT}/ping")
[ "$PING_BODY" = "pong" ] || { echo "FAIL: expected 'pong', got '${PING_BODY}'"; exit 1; }
echo "OK: $PING_BODY"

echo "==> GET /healthz/ready"
curl -sf "http://localhost:${LOCAL_PORT}/healthz/ready" | grep -q '"status":"ok"' \
  || { echo "FAIL: readiness check did not report ok"; exit 1; }
echo "OK"

echo "==> POST /configs (create cfg_smoketest)"
CREATE_RESPONSE=$(curl -sf -X POST "http://localhost:${LOCAL_PORT}/configs" \
  -H 'Content-Type: application/json' \
  -d '{"id":"cfg_smoketest","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}')
echo "$CREATE_RESPONSE"

echo "==> GET /configs/cfg_smoketest"
GET_RESPONSE=$(curl -sf "http://localhost:${LOCAL_PORT}/configs/cfg_smoketest")
echo "$GET_RESPONSE"
echo "$GET_RESPONSE" | grep -q '"host":"localhost"' \
  || { echo "FAIL: round-tripped config did not match what was created"; exit 1; }

echo "==> All smoke tests passed."
