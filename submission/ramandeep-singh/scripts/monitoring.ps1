# monitoring.ps1 — Deploy or destroy local Prometheus + Grafana stack (PowerShell for Windows).
[CmdletBinding()]
param(
    [ValidateSet("deploy", "destroy", "status", "port-forward")]
    [string]$Action = "deploy",
    [string]$Namespace = $(if ($env:NAMESPACE) { $env:NAMESPACE } else { "config-service" })
)

$ErrorActionPreference = "Stop"

function Write-Step([string]$Message) {
    Write-Host "[monitoring] $Message" -ForegroundColor Cyan
}

$MonitoringDir = "$PSScriptRoot/../monitoring"

switch ($Action) {
    "deploy" {
        Write-Step "Deploying Prometheus to namespace '$Namespace'..."
        kubectl apply -f "$MonitoringDir/prometheus.yaml" -n $Namespace

        Write-Step "Creating Grafana dashboard ConfigMap..."
        kubectl create configmap grafana-dashboard-config-service `
            --from-file="config-service.json=$MonitoringDir/dashboard.json" `
            -n $Namespace `
            --dry-run=client -o yaml | kubectl apply -f -

        Write-Step "Deploying Grafana to namespace '$Namespace'..."
        kubectl apply -f "$MonitoringDir/grafana.yaml" -n $Namespace

        Write-Step "Waiting for Prometheus and Grafana pods to be ready..."
        kubectl rollout status deployment/prometheus -n $Namespace --timeout=300s
        kubectl rollout status deployment/grafana -n $Namespace --timeout=300s

        Write-Host ""
        Write-Host "================================================================" -ForegroundColor Green
        Write-Host " Monitoring Stack Deployed Successfully!" -ForegroundColor Green
        Write-Host "================================================================" -ForegroundColor Green
        Write-Host " Prometheus : http://localhost:30090 (or port-forward 9090)"
        Write-Host " Grafana    : http://localhost:30300 (or port-forward 3000)"
        Write-Host " Pre-loaded : 'Kubernetes Config Service Overview' Dashboard"
        Write-Host " Login      : Anonymous Admin (or user: admin / pass: admin)"
        Write-Host "================================================================" -ForegroundColor Green
    }

    "destroy" {
        Write-Step "Removing Grafana and Prometheus from namespace '$Namespace'..."
        kubectl delete -f "$MonitoringDir/grafana.yaml" -n $Namespace --ignore-not-found
        kubectl delete configmap grafana-dashboard-config-service -n $Namespace --ignore-not-found
        kubectl delete -f "$MonitoringDir/prometheus.yaml" -n $Namespace --ignore-not-found
        Write-Step "Monitoring stack removed."
    }

    "status" {
        Write-Step "Checking monitoring pods in namespace '$Namespace'..."
        kubectl get pods -n $Namespace -l "app.kubernetes.io/part-of=monitoring"
        kubectl get svc -n $Namespace -l "app.kubernetes.io/part-of=monitoring"
    }

    "port-forward" {
        Write-Step "Port-forwarding Prometheus (:9090) and Grafana (:3000)..."
        Start-Process powershell -ArgumentList "-NoExit", "-Command", "kubectl -n $Namespace port-forward svc/grafana 3000:3000"
        Start-Process powershell -ArgumentList "-NoExit", "-Command", "kubectl -n $Namespace port-forward svc/prometheus 9090:9090"
        Write-Host "Port-forwards started in background windows:"
        Write-Host " - Grafana:    http://localhost:3000"
        Write-Host " - Prometheus: http://localhost:9090"
    }
}
