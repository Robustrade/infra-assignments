#!/usr/bin/env bash
# Bring up the full local stack: kind cluster -> image -> PostgreSQL (Terraform)
# -> app (kubectl). Idempotent: safe to re-run.
set -euo pipefail

CLUSTER="${CLUSTER:-config-service}"
IMAGE="${IMAGE:-config-service:local}"
NS="${NS:-config-service}"
CONTEXT="kind-${CLUSTER}"

# Run from the solution root regardless of where the script is invoked.
cd "$(dirname "$0")/.."

echo ">> [1/6] Ensuring kind cluster '${CLUSTER}' exists"
if ! kind get clusters 2>/dev/null | grep -qx "${CLUSTER}"; then
  kind create cluster --name "${CLUSTER}"
else
  echo "   cluster already exists"
fi

echo ">> [2/6] Building image ${IMAGE}"
docker build -t "${IMAGE}" .

echo ">> [3/6] Loading image into kind"
kind load docker-image "${IMAGE}" --name "${CLUSTER}"

echo ">> [4/6] Provisioning namespace + PostgreSQL + secret (Terraform)"
terraform -chdir=infra/terraform init -input=false
terraform -chdir=infra/terraform apply -auto-approve \
  -var "kube_context=${CONTEXT}" \
  -var "namespace=${NS}"

echo ">> [5/6] Deploying application manifests"
kubectl apply -f k8s/

echo ">> [6/6] Waiting for rollouts"
kubectl -n "${NS}" rollout status statefulset/postgres --timeout=180s
kubectl -n "${NS}" rollout status deploy/config-service --timeout=180s

echo
echo "Done. Access the API with:"
echo "  kubectl -n ${NS} port-forward svc/config-service 8080:8080"
echo "  curl http://localhost:8080/ping"
echo "Or run the smoke test: ./scripts/smoke.sh"
