#!/usr/bin/env bash
# Tear down everything created by deploy.sh.
set -euo pipefail

CLUSTER="${CLUSTER:-config-service}"
NS="${NS:-config-service}"
CONTEXT="kind-${CLUSTER}"

cd "$(dirname "$0")/.."

echo ">> Deleting application manifests"
kubectl delete -f k8s/ --ignore-not-found=true || true

echo ">> Destroying Terraform-managed resources"
terraform -chdir=infra/terraform destroy -auto-approve \
  -var "kube_context=${CONTEXT}" \
  -var "namespace=${NS}" || true

echo ">> Deleting kind cluster '${CLUSTER}'"
kind delete cluster --name "${CLUSTER}" || true

echo "Teardown complete."
