#!/usr/bin/env bash
# End-to-end deploy: build image -> load into cluster -> provision
# infra with Terraform -> apply app manifests -> wait for rollout.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLUSTER_NAME="config-service"
IMAGE_TAG="config-service:local"

echo "==> 1/5 Building application image"
docker build -t "${IMAGE_TAG}" "${ROOT_DIR}/app"

echo "==> 2/5 Loading image into kind cluster (no registry needed for local dev)"
kind load docker-image "${IMAGE_TAG}" --name "${CLUSTER_NAME}"

echo "==> 3/5 Provisioning infrastructure (namespace, secret, Postgres) with Terraform"
pushd "${ROOT_DIR}/infra/terraform" > /dev/null
terraform init -input=false
terraform apply -auto-approve
popd > /dev/null

echo "==> 4/5 Waiting for Postgres to be ready"
kubectl -n config-service rollout status deployment/postgres --timeout=120s

echo "==> 5/5 Applying application manifests"
kubectl apply -f "${ROOT_DIR}/k8s/app/configmap.yaml"
kubectl apply -f "${ROOT_DIR}/k8s/app/deployment.yaml"
kubectl apply -f "${ROOT_DIR}/k8s/app/service.yaml"

kubectl -n config-service rollout status deployment/config-service --timeout=120s

echo ""
echo "Deployment complete. App reachable at http://localhost:30080"
echo "Run scripts/smoke-test.sh to validate."
