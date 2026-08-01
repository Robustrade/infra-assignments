#!/usr/bin/env bash
# Creates the k3d cluster if it doesn't already exist. Invoked by Terraform
set -euo pipefail

CLUSTER_NAME="${CLUSTER_NAME:?CLUSTER_NAME is required}"
SERVER_COUNT="${SERVER_COUNT:-1}"
AGENT_COUNT="${AGENT_COUNT:-0}"
PORT_MAPPINGS="${PORT_MAPPINGS:-}"

log() { echo "[create-cluster] $*"; }

if k3d cluster list "${CLUSTER_NAME}" >/dev/null 2>&1; then
  log "cluster '${CLUSTER_NAME}' already exists, skipping create"
  exit 0
fi

args=(cluster create "${CLUSTER_NAME}" --servers "${SERVER_COUNT}" --agents "${AGENT_COUNT}")

if [[ -n "${PORT_MAPPINGS}" ]]; then
  IFS=',' read -ra mappings <<< "${PORT_MAPPINGS}"
  for mapping in "${mappings[@]}"; do
    args+=(--port "${mapping}")
  done
fi

log "k3d ${args[*]}"
k3d "${args[@]}"
