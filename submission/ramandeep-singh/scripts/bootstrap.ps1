# bootstrap.ps1 — One-shot cluster + infrastructure setup (PowerShell for Windows).
[CmdletBinding()]
param(
    [string]$ClusterName = $(if ($env:CLUSTER_NAME) { $env:CLUSTER_NAME } else { "config-service" }),
    [string]$Namespace = $(if ($env:NAMESPACE) { $env:NAMESPACE } else { "config-service" }),
    [string]$ImageName = $(if ($env:IMAGE_NAME) { $env:IMAGE_NAME } else { "config-service" }),
    [string]$ImageTag = $(if ($env:IMAGE_TAG) { $env:IMAGE_TAG } else { "latest" }),
    [string]$TerraformDir = $(if ($env:TERRAFORM_DIR) { $env:TERRAFORM_DIR } else { "$PSScriptRoot/../infra/terraform" })
)

$ErrorActionPreference = "Stop"

# Refresh environment PATH in current session in case tools were recently installed
$env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")

function Write-BootstrapLog([string]$Message) {
    Write-Host "[bootstrap] $Message" -ForegroundColor Green
}

function Check-Prereq([string]$Cmd) {
    if (-not (Get-Command $Cmd -ErrorAction SilentlyContinue)) {
        Write-Error "ERROR: '$Cmd' is not installed or not in PATH."
        exit 1
    }
}

$RootDir = (Resolve-Path "$PSScriptRoot/..").Path
Set-Location $RootDir

# ── 1. Check prerequisites ───────────────────────────────────────────────────
Write-BootstrapLog "Checking prerequisites..."
foreach ($cmd in @("docker", "kubectl", "terraform", "helm")) {
    Check-Prereq $cmd
}

# ── 2. Detect existing cluster or create Kind cluster ────────────────────────
$activeContext = ""
$clusterReachable = $false
try {
    $clusterInfo = & kubectl cluster-info 2>$null
    if ($LASTEXITCODE -eq 0) {
        $clusterReachable = $true
        $activeContext = (& kubectl config current-context 2>$null).Trim()
    }
} catch {
    $clusterReachable = $false
}

if ($clusterReachable) {
    Write-BootstrapLog "Detected active Kubernetes cluster (context: '$activeContext') - using existing cluster."
} else {
    Check-Prereq "kind"
    $existingClusters = @()
    try {
        $existingClusters = @(& kind get clusters 2>$null)
    } catch {
        $existingClusters = @()
    }

    if ($existingClusters -contains $ClusterName) {
        Write-BootstrapLog "Kind cluster '$ClusterName' already exists - skipping creation."
    } else {
        Write-BootstrapLog "Creating Kind cluster '$ClusterName' with port mappings..."
        & kind create cluster --name $ClusterName --config "$RootDir/kind-config.yaml" --wait 60s
        if ($LASTEXITCODE -ne 0) {
            Write-Error "Failed to create Kind cluster"
            exit $LASTEXITCODE
        }
    }
    $activeContext = "kind-$ClusterName"
}

# ── 3. Build Docker image ───────────────────────────────────────────────────
Write-BootstrapLog "Building Docker image ${ImageName}:${ImageTag}..."
& docker build -t "${ImageName}:${ImageTag}" .
if ($LASTEXITCODE -ne 0) {
    Write-Error "Docker build failed"
    exit $LASTEXITCODE
}

# Load into Kind only if a standalone Kind cluster is active and kind CLI exists
if ($activeContext -like "kind-*" -and (Get-Command "kind" -ErrorAction SilentlyContinue)) {
    $kindTarget = $activeContext -replace "^kind-", ""
    Write-BootstrapLog "Loading image into Kind cluster '$kindTarget'..."
    & kind load docker-image "${ImageName}:${ImageTag}" --name $kindTarget
} else {
    Write-BootstrapLog "Image '${ImageName}:${ImageTag}' built locally in Docker daemon (accessible by Docker Desktop cluster)."
}

# ── 4. Apply Terraform (namespace + RBAC) ───────────────────────────────────
Write-BootstrapLog "Running Terraform (namespace + RBAC)..."
Push-Location $TerraformDir
try {
    & terraform init -input=false
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    $tfArgs = @("apply", "-input=false", "-auto-approve")
    if ($activeContext -and $activeContext -ne "kind-$ClusterName") {
        $tfArgs += @("-var", "kubeconfig_context=$activeContext")
    }

    & terraform @tfArgs
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}

Write-Host ""
Write-BootstrapLog "Bootstrap complete! Run './scripts/deploy.ps1' to install the Helm chart."
