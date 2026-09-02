#!/usr/bin/env bash
# deploy.sh — Build image, load into Kind, and Helm upgrade --install.
set -euo pipefail

CLUSTER_NAME="${CLUSTER_NAME:-config-service}"
NAMESPACE="${NAMESPACE:-config-service}"
RELEASE_NAME="${RELEASE_NAME:-config-service}"
IMAGE_NAME="${IMAGE_NAME:-config-service}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
CHART_PATH="${CHART_PATH:-./helm/config-service}"
VALUES_FILE="${VALUES_FILE:-${CHART_PATH}/values.yaml}"
EXTRA_VALUES="${EXTRA_VALUES:-}"   # e.g. "./values.override.yaml"

log() { echo "[deploy] $*"; }

# ── Build ─────────────────────────────────────────────────────────────────────
log "Building Docker image ${IMAGE_NAME}:${IMAGE_TAG}..."
docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" .

# ── Load into Kind ────────────────────────────────────────────────────────────
log "Loading image into Kind cluster '${CLUSTER_NAME}'..."
kind load docker-image "${IMAGE_NAME}:${IMAGE_TAG}" --name "${CLUSTER_NAME}"

# ── Helm upgrade --install ────────────────────────────────────────────────────
HELM_CMD=(
  helm upgrade --install "${RELEASE_NAME}" "${CHART_PATH}"
  --namespace "${NAMESPACE}"
  --values "${VALUES_FILE}"
  --wait
  --timeout 3m
)

if [[ -n "${EXTRA_VALUES}" ]]; then
  HELM_CMD+=(--values "${EXTRA_VALUES}")
fi

log "Running: ${HELM_CMD[*]}"
"${HELM_CMD[@]}"

log ""
log "Deployment complete. Pods:"
kubectl -n "${NAMESPACE}" get pods
