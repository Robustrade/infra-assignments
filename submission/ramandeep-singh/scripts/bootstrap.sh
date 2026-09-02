#!/usr/bin/env bash
# bootstrap.sh — One-shot cluster + infrastructure setup.
# Run from the submission root or via `make cluster-up infra-apply`.
set -euo pipefail

CLUSTER_NAME="${CLUSTER_NAME:-config-service}"
NAMESPACE="${NAMESPACE:-config-service}"
IMAGE_NAME="${IMAGE_NAME:-config-service}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
TERRAFORM_DIR="${TERRAFORM_DIR:-./infra/terraform}"

log() { echo "[bootstrap] $*"; }

# ── Prerequisites ─────────────────────────────────────────────────────────────
check_prereq() {
  local cmd="$1"
  if ! command -v "$cmd" &>/dev/null; then
    echo "ERROR: '$cmd' is not installed or not in PATH." >&2
    exit 1
  fi
}

log "Checking prerequisites..."
for cmd in docker kind kubectl terraform helm; do
  check_prereq "$cmd"
done
log "All prerequisites found."

# ── Kind cluster ──────────────────────────────────────────────────────────────
if kind get clusters 2>/dev/null | grep -q "^${CLUSTER_NAME}$"; then
  log "Kind cluster '${CLUSTER_NAME}' already exists — skipping creation."
else
  log "Creating Kind cluster '${CLUSTER_NAME}' with config..."
  kind create cluster --name "${CLUSTER_NAME}" --config ./kind-config.yaml --wait 60s
fi

# ── Docker image ──────────────────────────────────────────────────────────────
log "Building Docker image ${IMAGE_NAME}:${IMAGE_TAG}..."
docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" .

log "Loading image into Kind cluster..."
kind load docker-image "${IMAGE_NAME}:${IMAGE_TAG}" --name "${CLUSTER_NAME}"

# ── Terraform ─────────────────────────────────────────────────────────────────
log "Running Terraform (namespace + RBAC)..."
cd "${TERRAFORM_DIR}"
terraform init -input=false
terraform apply -input=false -auto-approve
cd -

log ""
log "Bootstrap complete. Run 'make deploy' to install the Helm chart."
