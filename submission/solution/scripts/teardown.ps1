#Requires -Version 5.1
<#
.SYNOPSIS
  Tear down everything created by deploy.ps1 on Windows.
#>
$ErrorActionPreference = "Continue"

$Cluster = if ($env:CLUSTER) { $env:CLUSTER } else { "config-service" }
$Ns      = if ($env:NS)      { $env:NS }      else { "config-service" }
$Context = "kind-$Cluster"

Set-Location (Join-Path $PSScriptRoot "..")

Write-Host ">> Deleting application manifests"
kubectl delete -f k8s/ --ignore-not-found=true

Write-Host ">> Destroying Terraform-managed resources"
terraform -chdir=infra/terraform destroy -auto-approve `
    -var "kube_context=$Context" `
    -var "namespace=$Ns"

Write-Host ">> Deleting kind cluster '$Cluster'"
kind delete cluster --name $Cluster

Write-Host "Teardown complete."
