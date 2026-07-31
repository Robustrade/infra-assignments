#!/usr/bin/env bash
# Creates a local Kind cluster if one doesn't already exist.
# Kind was chosen over minikube/k3d mainly because it runs entirely
# as Docker containers (no VM driver setup), starts fast, and its
# `kind load docker-image` command makes the local-image workflow
# below (no registry needed) simplest to script reliably in CI-like
# environments too.
set -euo pipefail

CLUSTER_NAME="config-service"

if ! command -v kind &> /dev/null; then
  echo "ERROR: kind is not installed. See https://kind.sigs.k8s.io/docs/user/quick-start/#installation" >&2
  exit 1
fi

if kind get clusters 2>/dev/null | grep -qx "${CLUSTER_NAME}"; then
  echo "Kind cluster '${CLUSTER_NAME}' already exists, skipping creation."
else
  echo "Creating kind cluster '${CLUSTER_NAME}'..."
  cat <<EOF | kind create cluster --name "${CLUSTER_NAME}" --config=-
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
  - role: control-plane
    extraPortMappings:
      - containerPort: 30080
        hostPort: 30080
        protocol: TCP
EOF
fi

kubectl cluster-info --context "kind-${CLUSTER_NAME}"
echo "Cluster ready."
