#Requires -Version 5.1
<#
.SYNOPSIS
  Verify (and, by default, install) the tools needed to run the Config Service
  locally on Windows: Docker Desktop, kind, kubectl, Terraform, Go, curl.

.DESCRIPTION
  Uses winget (preferred) or Chocolatey to install anything missing. Every step
  is timestamped and mirrored to scripts\req.log.

.PARAMETER CheckOnly
  Only report status; install nothing.

.EXAMPLE
  ./scripts/req.ps1
  ./scripts/req.ps1 -CheckOnly
#>
[CmdletBinding()]
param(
    [switch]$CheckOnly
)

$ErrorActionPreference = "Continue"

# ---------------------------------------------------------------------------
# Logging
# ---------------------------------------------------------------------------
$LogFile = Join-Path $PSScriptRoot "req.log"
Set-Content -Path $LogFile -Value "" -ErrorAction SilentlyContinue

function Write-Log {
    param(
        [string]$Level,
        [string]$Message,
        [ConsoleColor]$Color = [ConsoleColor]::Gray
    )
    $ts = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $line = "{0} [{1,-5}] {2}" -f $ts, $Level, $Message
    Write-Host $line -ForegroundColor $Color
    Add-Content -Path $LogFile -Value $line
}
function Info { param($m) Write-Log "INFO" $m Cyan }
function Ok   { param($m) Write-Log "OK"   $m Green }
function Warn { param($m) Write-Log "WARN" $m Yellow }
function Err  { param($m) Write-Log "ERROR" $m Red }
function Step { param($m) Write-Log "STEP" ("----- {0} -----" -f $m) Cyan }

Info "Logging to $LogFile"

function Test-Cmd { param($name) [bool](Get-Command $name -ErrorAction SilentlyContinue) }

function Update-SessionPath {
    # Pull the freshly-updated machine + user PATH into this session so newly
    # installed tools are visible without opening a new terminal.
    $machine = [Environment]::GetEnvironmentVariable("Path", "Machine")
    $user    = [Environment]::GetEnvironmentVariable("Path", "User")
    $env:Path = ($machine, $user | Where-Object { $_ }) -join ";"
}

# ---------------------------------------------------------------------------
# Privilege + package-manager detection
# ---------------------------------------------------------------------------
$IsAdmin = ([Security.Principal.WindowsPrincipal] `
    [Security.Principal.WindowsIdentity]::GetCurrent() `
    ).IsInRole([Security.Principal.WindowsBuiltinRole]::Administrator)

if (-not $IsAdmin) {
    Warn "Not running as Administrator. Installing Docker Desktop typically needs elevation."
    Warn "If installs fail, re-run in an elevated PowerShell (Run as administrator)."
}

$PkgMgr = $null
if (Test-Cmd winget) { $PkgMgr = "winget" }
elseif (Test-Cmd choco) { $PkgMgr = "choco" }

if (-not $PkgMgr -and -not $CheckOnly) {
    Warn "Neither winget nor Chocolatey found. Attempting to install Chocolatey..."
    try {
        Set-ExecutionPolicy Bypass -Scope Process -Force
        [System.Net.ServicePointManager]::SecurityProtocol = 3072
        Invoke-Expression ((New-Object System.Net.WebClient).DownloadString('https://community.chocolatey.org/install.ps1')) *>> $LogFile
        Update-SessionPath
        if (Test-Cmd choco) { $PkgMgr = "choco"; Ok "Chocolatey installed" }
    } catch {
        Err "Could not bootstrap a package manager: $($_.Exception.Message)"
    }
}
if ($PkgMgr) { Info "Using package manager: $PkgMgr" }

# ---------------------------------------------------------------------------
# Installer
# ---------------------------------------------------------------------------
function Install-Tool {
    param([string]$WingetId, [string]$ChocoId, [string]$Name)

    Step "Installing $Name"
    try {
        if ($PkgMgr -eq "winget") {
            winget install -e --id $WingetId --accept-source-agreements --accept-package-agreements *>> $LogFile
        } elseif ($PkgMgr -eq "choco") {
            choco install $ChocoId -y *>> $LogFile
        } else {
            Err "No package manager available to install $Name"
            return $false
        }
        Update-SessionPath
        return $true
    } catch {
        Err "Install of $Name failed: $($_.Exception.Message)"
        return $false
    }
}

# ---------------------------------------------------------------------------
# Tool table
# ---------------------------------------------------------------------------
$Tools = @(
    @{ Bin="docker";    Winget="Docker.DockerDesktop";  Choco="docker-desktop"; Name="Docker Desktop"; Version="docker --version" },
    @{ Bin="kubectl";   Winget="Kubernetes.kubectl";    Choco="kubernetes-cli"; Name="kubectl";        Version="kubectl version --client=true -o yaml" },
    @{ Bin="kind";      Winget="Kubernetes.kind";       Choco="kind";           Name="kind";           Version="kind version" },
    @{ Bin="terraform"; Winget="Hashicorp.Terraform";   Choco="terraform";      Name="Terraform";      Version="terraform version" },
    @{ Bin="go";        Winget="GoLang.Go";             Choco="golang";         Name="Go";             Version="go version" },
    @{ Bin="curl";      Winget="cURL.cURL";             Choco="curl";           Name="curl";           Version="curl --version" }
)

$Missing = New-Object System.Collections.Generic.List[string]

Step ("Checking prerequisites ({0})" -f ($(if ($CheckOnly) { "check-only" } else { "check-and-fix" })))

foreach ($t in $Tools) {
    if (Test-Cmd $t.Bin) {
        $ver = ""
        try { $ver = (Invoke-Expression $t.Version 2>$null | Select-Object -First 1) } catch {}
        Ok ("{0} is installed {1}" -f $t.Name, $(if ($ver) { "($ver)" } else { "" }))
        continue
    }

    Warn ("{0} is NOT installed" -f $t.Name)
    if ($CheckOnly) { $Missing.Add($t.Name); continue }

    $installed = Install-Tool -WingetId $t.Winget -ChocoId $t.Choco -Name $t.Name
    if ($installed -and (Test-Cmd $t.Bin)) {
        Ok ("{0} installed successfully" -f $t.Name)
    } else {
        Err ("{0} still not detected. A new terminal (or sign-out for Docker) may be required." -f $t.Name)
        $Missing.Add($t.Name)
    }
}

# ---------------------------------------------------------------------------
# Docker daemon reachability
# ---------------------------------------------------------------------------
if (Test-Cmd docker) {
    Step "Checking Docker daemon"
    docker info *> $null
    if ($LASTEXITCODE -eq 0) {
        Ok "Docker daemon is running"
    } else {
        Warn "Docker is installed but the daemon is not reachable."
        Warn "Start Docker Desktop, wait for 'Engine running', then re-run this script."
    }
}

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
Write-Host ""
Step "Summary"
if ($Missing.Count -eq 0) {
    Ok "All required tools are present. You're ready: run ./scripts/deploy.ps1"
    exit 0
} else {
    Err ("Still missing / needs attention: {0}" -f ($Missing -join ", "))
    Warn "Re-run this script in a NEW terminal so PATH changes take effect."
    exit 1
}
