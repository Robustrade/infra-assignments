#Requires -Version 5.1
<#
.SYNOPSIS
  Bring up the full local stack on Windows: kind cluster -> image ->
  PostgreSQL (Terraform) -> app (kubectl). Idempotent; safe to re-run.
.NOTES
  Requires Docker Desktop, kind, kubectl, and terraform on PATH.
#>
$ErrorActionPreference = "Stop"

$Cluster = if ($env:CLUSTER) { $env:CLUSTER } else { "config-service" }
$Image   = if ($env:IMAGE)   { $env:IMAGE }   else { "config-service:local" }
$Ns      = if ($env:NS)      { $env:NS }      else { "config-service" }
$Context = "kind-$Cluster"

# Run from the solution root regardless of the caller's location.
Set-Location (Join-Path $PSScriptRoot "..")

Write-Host ">> [1/6] Ensuring kind cluster '$Cluster' exists"
$clusters = (kind get clusters) 2>$null
if ($clusters -notcontains $Cluster) {
    kind create cluster --name $Cluster
} else {
    Write-Host "   cluster already exists"
}

Write-Host ">> [2/6] Building image $Image"
docker build -t $Image .

Write-Host ">> [3/6] Loading image into kind"
kind load docker-image $Image --name $Cluster

Write-Host ">> [4/6] Provisioning namespace + PostgreSQL + secret (Terraform)"
terraform -chdir=infra/terraform init -input=false
terraform -chdir=infra/terraform apply -auto-approve `
    -var "kube_context=$Context" `
    -var "namespace=$Ns"

Write-Host ">> [5/6] Deploying application manifests"
kubectl apply -f k8s/

Write-Host ">> [6/6] Waiting for rollouts"
kubectl -n $Ns rollout status statefulset/postgres --timeout=180s
kubectl -n $Ns rollout status deploy/config-service --timeout=180s

Write-Host ""
Write-Host "Done. Access the API with:"
Write-Host "  kubectl -n $Ns port-forward svc/config-service 8080:8080"
Write-Host "  curl http://localhost:8080/ping"
Write-Host "Or run the smoke test: ./scripts/smoke.ps1"
