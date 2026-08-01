#!/usr/bin/env bash
# scripts/deploy.sh
#
# Builds the Docker image, loads it into the local cluster, and applies
# the Kubernetes manifests.
#
# Usage:
#   ./scripts/deploy.sh [minikube|kind]
#
# Defaults to minikube.

set -euo pipefail

CLUSTER_TYPE="${1:-minikube}"
IMAGE_NAME="config-service"
IMAGE_TAG="local"
FULL_IMAGE="${IMAGE_NAME}:${IMAGE_TAG}"
NAMESPACE="config-service"
K8S_DIR="$(dirname "$0")/../k8s/base"

echo "==> Building Docker image: ${FULL_IMAGE}"
docker build -t "${FULL_IMAGE}" "$(dirname "$0")/.."

echo "==> Loading image into ${CLUSTER_TYPE}"
case "${CLUSTER_TYPE}" in
  minikube)
    minikube image load "${FULL_IMAGE}"
    ;;
  kind)
    kind load docker-image "${FULL_IMAGE}"
    ;;
  *)
    echo "Unknown cluster type: ${CLUSTER_TYPE}. Supported: minikube, kind."
    exit 1
    ;;
esac

echo "==> Applying Kubernetes manifests"
kubectl apply -f "${K8S_DIR}/namespace.yaml"
kubectl apply -f "${K8S_DIR}/postgres.yaml"
kubectl apply -f "${K8S_DIR}/app.yaml"

echo "==> Waiting for Postgres to be ready"
kubectl rollout status statefulset/postgres -n "${NAMESPACE}" --timeout=120s

echo "==> Waiting for config-service to be ready"
kubectl rollout status deployment/config-service -n "${NAMESPACE}" --timeout=120s

echo ""
echo "✅ Deployment complete."
echo ""
echo "To get the service URL:"
if [ "${CLUSTER_TYPE}" = "minikube" ]; then
  echo "  minikube service config-service-nodeport -n ${NAMESPACE} --url"
else
  echo "  kubectl port-forward svc/config-service 8080:80 -n ${NAMESPACE}"
fi
