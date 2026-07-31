#!/usr/bin/env bash
# Full local teardown: removes app resources, destroys Terraform-managed
# infra, and deletes the kind cluster. Safe to re-run.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CLUSTER_NAME="config-service"

echo "==> Removing application manifests"
kubectl delete -f "${ROOT_DIR}/k8s/app/service.yaml" --ignore-not-found
kubectl delete -f "${ROOT_DIR}/k8s/app/deployment.yaml" --ignore-not-found
kubectl delete -f "${ROOT_DIR}/k8s/app/configmap.yaml" --ignore-not-found

echo "==> Destroying Terraform-managed infrastructure"
pushd "${ROOT_DIR}/infra/terraform" > /dev/null
terraform destroy -auto-approve || true
popd > /dev/null

echo "==> Deleting kind cluster"
kind delete cluster --name "${CLUSTER_NAME}" || true

echo "Teardown complete."
