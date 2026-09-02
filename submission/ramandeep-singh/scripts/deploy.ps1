# deploy.ps1 — Build image, load into Kind, and Helm upgrade --install (PowerShell for Windows).
[CmdletBinding()]
param(
    [string]$ClusterName = $(if ($env:CLUSTER_NAME) { $env:CLUSTER_NAME } else { "config-service" }),
    [string]$Namespace = $(if ($env:NAMESPACE) { $env:NAMESPACE } else { "config-service" }),
    [string]$ReleaseName = $(if ($env:RELEASE_NAME) { $env:RELEASE_NAME } else { "config-service" }),
    [string]$ImageName = $(if ($env:IMAGE_NAME) { $env:IMAGE_NAME } else { "config-service" }),
    [string]$ImageTag = $(if ($env:IMAGE_TAG) { $env:IMAGE_TAG } else { "latest" }),
    [string]$ChartPath = $(if ($env:CHART_PATH) { $env:CHART_PATH } else { "$PSScriptRoot/../helm/config-service" }),
    [string]$ValuesFile = $(if ($env:VALUES_FILE) { $env:VALUES_FILE } else { "$PSScriptRoot/../helm/config-service/values.yaml" }),
    [string]$ExtraValues = $(if ($env:EXTRA_VALUES) { $env:EXTRA_VALUES } else { "" })
)

$ErrorActionPreference = "Stop"

function Write-DeployLog([string]$Message) {
    Write-Host "[deploy] $Message" -ForegroundColor Cyan
}

# Resolve candidate root directory (one level up from scripts/)
$RootDir = (Resolve-Path "$PSScriptRoot/..").Path
Set-Location $RootDir

# ── 1. Build Docker image ───────────────────────────────────────────────────
Write-DeployLog "Building Docker image ${ImageName}:${ImageTag}..."
docker build -t "${ImageName}:${ImageTag}" .
if ($LASTEXITCODE -ne 0) {
    Write-Error "Docker build failed with exit code $LASTEXITCODE"
    exit $LASTEXITCODE
}

# Refresh environment PATH in current session in case tools were recently installed
$env:Path = [System.Environment]::GetEnvironmentVariable("Path", "Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path", "User")

$activeContext = ""
try {
    $activeContext = (& kubectl config current-context 2>$null).Trim()
} catch {}

# ── 2. Load into Kind ────────────────────────────────────────────────────────
if ($activeContext -like "kind-*" -and (Get-Command "kind" -ErrorAction SilentlyContinue)) {
    $kindTarget = $activeContext -replace "^kind-", ""
    Write-DeployLog "Loading image into Kind cluster '$kindTarget'..."
    kind load docker-image "${ImageName}:${ImageTag}" --name "$kindTarget"
    if ($LASTEXITCODE -ne 0) {
        Write-Error "Failed to load image into Kind cluster with exit code $LASTEXITCODE"
        exit $LASTEXITCODE
    }
} else {
    Write-DeployLog "Image '${ImageName}:${ImageTag}' built in Docker daemon (context: '$activeContext')."
    if ($activeContext -eq "docker-desktop") {
        try {
            $initPid = (wsl -d docker-desktop pgrep -f "/sbin/init" 2>$null | Select-Object -First 1).Trim()
            if ($initPid) {
                Write-DeployLog "Importing '${ImageName}:${ImageTag}' into Docker Desktop containerd..."
                cmd.exe /c "docker save ${ImageName}:${ImageTag} | wsl -d docker-desktop sh -c ""chroot /proc/$initPid/root /usr/local/bin/ctr -n k8s.io images import -""" | Out-Null
                Write-DeployLog "Image successfully synced to Docker Desktop Kubernetes runtime."
            }
        } catch {
            Write-DeployLog "Notice: Proceeding with local Docker daemon cache."
        }
    }
}

# ── 3. Helm upgrade --install ────────────────────────────────────────────────
Write-DeployLog "Deploying Helm release '$ReleaseName' to namespace '$Namespace'..."
$helmArgs = @(
    "upgrade", "--install", $ReleaseName, $ChartPath,
    "--namespace", $Namespace,
    "--values", $ValuesFile,
    "--wait",
    "--timeout", "5m"
)

if (-not [string]::IsNullOrWhiteSpace($ExtraValues)) {
    $helmArgs += @("--values", $ExtraValues)
}

Write-DeployLog "Running: helm $($helmArgs -join ' ')"
& helm @helmArgs
if ($LASTEXITCODE -ne 0) {
    Write-Error "Helm deployment failed with exit code $LASTEXITCODE"
    exit $LASTEXITCODE
}

Write-Host ""
Write-DeployLog "Deployment complete! Pods:"
kubectl -n $Namespace get pods
