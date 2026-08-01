#!/usr/bin/env bash
# scripts/bootstrap.sh
#
# Sets up a local Minikube cluster and provisions infrastructure via Terraform.
# Run once on a fresh machine before deploying.
#
# Prerequisites: minikube, kubectl, terraform, docker

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
TF_DIR="${SCRIPT_DIR}/../terraform"

echo "==> Starting Minikube"
minikube start \
  --driver=docker \
  --cpus=2 \
  --memory=4096 \
  --kubernetes-version=stable

echo "==> Provisioning infrastructure with Terraform"
cd "${TF_DIR}"
terraform init -input=false
terraform apply -input=false -auto-approve

echo "==> Bootstrap complete. Run 'make deploy' to build and deploy the app."
