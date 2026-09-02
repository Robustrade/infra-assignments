# smoke-test.ps1 — End-to-end validation against the running service (PowerShell for Windows).
[CmdletBinding()]
param(
    [string]$BaseUrl = $env:BASE_URL
)

# Auto-detect accessible port if not explicitly set
if (-not $BaseUrl) {
    $canConnect30080 = $false
    try {
        $testRes = Invoke-WebRequest -Uri "http://localhost:30080/ping" -Method Get -UseBasicParsing -TimeoutSec 1 -ErrorAction SilentlyContinue
        if ($testRes.StatusCode -eq 200) { $canConnect30080 = $true }
    } catch {}

    if ($canConnect30080) {
        $BaseUrl = "http://localhost:30080"
    } else {
        $BaseUrl = "http://localhost:8080"
    }
}

$ErrorActionPreference = "Continue"

$Pass = 0
$Fail = 0

function Write-SmokeLog([string]$Message) {
    Write-Host "[smoke] $Message" -ForegroundColor Cyan
}

function Write-Pass([string]$Message) {
    Write-Host "  [PASS] $Message" -ForegroundColor Green
    $script:Pass++
}

function Write-Fail([string]$Message) {
    Write-Host "  [FAIL] $Message" -ForegroundColor Red
    $script:Fail++
}

function Assert-Status([string]$Label, [int]$Expected, [int]$Actual) {
    if ($Actual -eq $Expected) {
        Write-Pass "${Label} -> HTTP $Actual"
    } else {
        Write-Fail "${Label} -> expected HTTP $Expected, got $Actual"
    }
}

Write-SmokeLog "Running smoke tests against $BaseUrl"
Write-Host ""

# ── 1. Liveness check (GET /ping) ───────────────────────────────────────────
Write-SmokeLog "1. Liveness check (GET /ping)"
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/ping" -Method Get -UseBasicParsing -TimeoutSec 10
    Assert-Status "/ping" 200 $res.StatusCode
    if ($res.Content.Trim() -eq "pong") {
        Write-Pass "/ping body = 'pong'"
    } else {
        Write-Fail "/ping body expected 'pong', got '$($res.Content)'"
    }
} catch {
    Write-Fail "/ping request failed: $_"
}

# ── 2. Readiness check (GET /ready) ─────────────────────────────────────────
Write-SmokeLog "2. Readiness check (GET /ready)"
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/ready" -Method Get -UseBasicParsing -TimeoutSec 10
    Assert-Status "/ready" 200 $res.StatusCode
} catch {
    Write-Fail "/ready request failed: $_"
}

# ── 3. Create config (POST /configs -> expect 201) ───────────────────────────
$SmokeID = "cfg_smoke_" + [DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
Write-SmokeLog "3. Create config (POST /configs -> expect 201) with id '$SmokeID'"
$createBody = @{
    id        = $SmokeID
    host      = "localhost"
    port      = 8080
    app_name  = "smoke-test"
    log_level = "INFO"
} | ConvertTo-Json

try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/configs" -Method Post -Body $createBody -ContentType "application/json" -UseBasicParsing -TimeoutSec 10
    Assert-Status "POST /configs (insert)" 201 $res.StatusCode
} catch {
    $status = $_.Exception.Response.StatusCode.value__
    Assert-Status "POST /configs (insert)" 201 $status
}

# ── 4. Retrieve config (GET /configs/:id -> expect 200) ────────────────────────
Write-SmokeLog "4. Retrieve config (GET /configs/$SmokeID -> expect 200)"
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/configs/$SmokeID" -Method Get -UseBasicParsing -TimeoutSec 10
    Assert-Status "GET /configs/$SmokeID" 200 $res.StatusCode
    $json = $res.Content | ConvertFrom-Json
    if ($json.id -eq $SmokeID) {
        Write-Pass "Retrieved id = '$($json.id)'"
    } else {
        Write-Fail "Retrieved id expected '$SmokeID', got '$($json.id)'"
    }
} catch {
    Write-Fail "GET /configs/$SmokeID failed: $_"
}

# ── 5. Upsert (update existing) (POST /configs -> expect 200) ────────────────
Write-SmokeLog "5. Upsert existing config (POST /configs -> expect 200)"
$updateBody = @{
    id        = $SmokeID
    host      = "remotehost"
    port      = 9090
    app_name  = "smoke-test"
    log_level = "DEBUG"
} | ConvertTo-Json

try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/configs" -Method Post -Body $updateBody -ContentType "application/json" -UseBasicParsing -TimeoutSec 10
    Assert-Status "POST /configs (update)" 200 $res.StatusCode

    # Verify update persisted
    $verifyRes = Invoke-WebRequest -Uri "$BaseUrl/configs/$SmokeID" -Method Get -UseBasicParsing -TimeoutSec 10
    $verifyJson = $verifyRes.Content | ConvertFrom-Json
    if ($verifyJson.host -eq "remotehost") {
        Write-Pass "Updated host = '$($verifyJson.host)'"
    } else {
        Write-Fail "Updated host expected 'remotehost', got '$($verifyJson.host)'"
    }
} catch {
    Write-Fail "POST /configs (update) failed: $_"
}

# ── 6. Not Found (GET /configs/nonexistent -> expect 404) ────────────────────
Write-SmokeLog "6. Not found (GET /configs/nonexistent -> expect 404)"
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/configs/nonexistent" -Method Get -UseBasicParsing -TimeoutSec 10
    Assert-Status "GET /configs/nonexistent" 404 $res.StatusCode
} catch {
    $status = $_.Exception.Response.StatusCode.value__
    Assert-Status "GET /configs/nonexistent" 404 $status
}

# ── 7. Validation error (POST with missing id -> expect 400) ──────────────────
Write-SmokeLog "7. Validation error (POST with missing id -> expect 400)"
$badBody = @{
    host      = "localhost"
    port      = 80
    app_name  = "x"
    log_level = "INFO"
} | ConvertTo-Json

try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/configs" -Method Post -Body $badBody -ContentType "application/json" -UseBasicParsing -TimeoutSec 10
    Assert-Status "POST /configs (no id)" 400 $res.StatusCode
} catch {
    $status = $_.Exception.Response.StatusCode.value__
    Assert-Status "POST /configs (no id)" 400 $status
}

# ── 8. Prometheus Metrics (GET /metrics -> expect 200 + custom metrics) ──────
Write-SmokeLog "8. Prometheus metrics check (GET /metrics)"
try {
    $res = Invoke-WebRequest -Uri "$BaseUrl/metrics" -Method Get -UseBasicParsing -TimeoutSec 10
    Assert-Status "GET /metrics" 200 $res.StatusCode
    if ($res.Content -match "config_service_http_requests_total") {
        Write-Pass "Metrics contains config_service_http_requests_total"
    } else {
        Write-Fail "Metrics missing config_service_http_requests_total"
    }
    if ($res.Content -match "config_service_db_operations_total") {
        Write-Pass "Metrics contains config_service_db_operations_total"
    } else {
        Write-Fail "Metrics missing config_service_db_operations_total"
    }
} catch {
    Write-Fail "GET /metrics failed: $_"
}

# ── Summary ─────────────────────────────────────────────────────────────────
Write-Host ""
Write-Host "Results: $Pass passed, $Fail failed" -ForegroundColor $(if ($Fail -eq 0) { "Green" } else { "Red" })
if ($Fail -gt 0) {
    Write-Error "SMOKE TEST FAILED"
    exit 1
}
Write-Host "SMOKE TEST PASSED" -ForegroundColor Green
