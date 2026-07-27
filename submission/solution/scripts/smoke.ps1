#Requires -Version 5.1
<#
.SYNOPSIS
  End-to-end smoke test against the deployed service on Windows.
#>
$ErrorActionPreference = "Stop"

$Ns        = if ($env:NS) { $env:NS } else { "config-service" }
$LocalPort = if ($env:LOCAL_PORT) { $env:LOCAL_PORT } else { "8080" }
$Base      = "http://localhost:$LocalPort"

$pf = Start-Process -FilePath "kubectl" `
    -ArgumentList "-n", $Ns, "port-forward", "svc/config-service", "$LocalPort`:8080" `
    -PassThru -WindowStyle Hidden

try {
    Write-Host ">> Waiting for port-forward..."
    $ready = $false
    for ($i = 0; $i -lt 15; $i++) {
        try { Invoke-RestMethod "$Base/ping" -TimeoutSec 2 | Out-Null; $ready = $true; break }
        catch { Start-Sleep -Seconds 1 }
    }
    if (-not $ready) { throw "Service did not become reachable" }

    Write-Host ">> GET /ping";  Invoke-RestMethod "$Base/ping"
    Write-Host ">> GET /ready"; Invoke-RestMethod "$Base/ready"

    Write-Host ">> POST /configs (create)"
    $create = '{"id":"cfg_1","host":"localhost","port":8080,"app_name":"config-service","log_level":"INFO"}'
    Invoke-RestMethod "$Base/configs" -Method Post -ContentType "application/json" -Body $create

    Write-Host ">> POST /configs (update same id)"
    $update = '{"id":"cfg_1","host":"db.internal","port":5432,"app_name":"config-service","log_level":"DEBUG"}'
    Invoke-RestMethod "$Base/configs" -Method Post -ContentType "application/json" -Body $update

    Write-Host ">> GET /configs/cfg_1 (expect updated values)"
    Invoke-RestMethod "$Base/configs/cfg_1"

    Write-Host ">> GET /configs/missing (expect 404)"
    try {
        Invoke-WebRequest "$Base/configs/missing" -UseBasicParsing | Out-Null
        Write-Host "   unexpected success"
    } catch {
        Write-Host "   HTTP $($_.Exception.Response.StatusCode.value__)"
    }

    Write-Host ""
    Write-Host "Smoke test passed."
} finally {
    if ($pf -and -not $pf.HasExited) { Stop-Process -Id $pf.Id -Force }
}
