#!/usr/bin/env bash
#
# req.sh — verify (and, by default, install) the tools needed to run the
# Config Service locally on macOS or Linux.
#
# Required tooling: docker, kind, kubectl, terraform, go (>=1.22), curl.
#
# Usage:
#   ./scripts/req.sh              # check and auto-install anything missing
#   ./scripts/req.sh --check-only # only report status, install nothing
#   ./scripts/req.sh --help
#
# Every step is timestamped and mirrored to scripts/req.log.
set -uo pipefail

# ---------------------------------------------------------------------------
# Setup + logging
# ---------------------------------------------------------------------------
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_FILE="${LOG_FILE:-$SCRIPT_DIR/req.log}"
CHECK_ONLY=false

GO_MIN_MAJOR=1
GO_MIN_MINOR=22
GO_VERSION="1.22.5"
KIND_VERSION="v0.23.0"
TERRAFORM_VERSION="1.9.5"

# Colors only when attached to a terminal.
if [ -t 1 ]; then
  C_RESET='\033[0m'; C_INFO='\033[0;36m'; C_OK='\033[0;32m'
  C_WARN='\033[0;33m'; C_ERR='\033[0;31m'
else
  C_RESET=''; C_INFO=''; C_OK=''; C_WARN=''; C_ERR=''
fi

_log() { # level color message...
  local level="$1" color="$2"; shift 2
  local ts; ts="$(date '+%Y-%m-%d %H:%M:%S')"
  printf '%b%s [%-5s] %s%b\n' "$color" "$ts" "$level" "$*" "$C_RESET"
  printf '%s [%-5s] %s\n' "$ts" "$level" "$*" >>"$LOG_FILE"
}
info() { _log INFO "$C_INFO" "$@"; }
ok()   { _log OK   "$C_OK"   "$@"; }
warn() { _log WARN "$C_WARN" "$@"; }
err()  { _log ERROR "$C_ERR" "$@"; }
step() { _log STEP "$C_INFO" "----- $* -----"; }

have() { command -v "$1" >/dev/null 2>&1; }

for arg in "$@"; do
  case "$arg" in
    --check-only|-c) CHECK_ONLY=true ;;
    --help|-h)
      grep -E '^# ' "$0" | sed 's/^# \{0,1\}//'
      exit 0 ;;
    *) warn "Ignoring unknown argument: $arg" ;;
  esac
done

: >"$LOG_FILE" 2>/dev/null || true
info "Logging to $LOG_FILE"

# ---------------------------------------------------------------------------
# Platform detection
# ---------------------------------------------------------------------------
UNAME_S="$(uname -s)"
case "$UNAME_S" in
  Darwin) PLATFORM=mac ;;
  Linux)  PLATFORM=linux ;;
  *) err "Unsupported OS: $UNAME_S (this script supports macOS and Linux; use req.ps1 on Windows)"; exit 1 ;;
esac

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  arm64|aarch64) ARCH=arm64 ;;
  *) ARCH="$(uname -m)" ;;
esac

SUDO=""
if [ "$(id -u)" -ne 0 ]; then SUDO="sudo"; fi

PKG=""
detect_pkg_manager() {
  local m
  for m in apt-get dnf yum pacman zypper; do
    if have "$m"; then PKG="$m"; return; fi
  done
}
[ "$PLATFORM" = linux ] && detect_pkg_manager

info "Detected platform: $PLATFORM/$ARCH${PKG:+ (package manager: $PKG)}"

MISSING=()

# ---------------------------------------------------------------------------
# Package-manager helpers
# ---------------------------------------------------------------------------
ensure_brew() {
  if have brew; then return 0; fi
  info "Homebrew not found — installing it"
  NONINTERACTIVE=1 /bin/bash -c \
    "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)" \
    >>"$LOG_FILE" 2>&1 || { err "Homebrew install failed (see $LOG_FILE)"; return 1; }
  # Make brew available in the current shell.
  if [ -x /opt/homebrew/bin/brew ]; then eval "$(/opt/homebrew/bin/brew shellenv)";
  elif [ -x /usr/local/bin/brew ]; then eval "$(/usr/local/bin/brew shellenv)"; fi
  have brew
}

linux_install() { # package name(s)
  case "$PKG" in
    apt-get) $SUDO apt-get update -y >>"$LOG_FILE" 2>&1 && $SUDO apt-get install -y "$@" >>"$LOG_FILE" 2>&1 ;;
    dnf)     $SUDO dnf install -y "$@" >>"$LOG_FILE" 2>&1 ;;
    yum)     $SUDO yum install -y "$@" >>"$LOG_FILE" 2>&1 ;;
    pacman)  $SUDO pacman -Sy --noconfirm "$@" >>"$LOG_FILE" 2>&1 ;;
    zypper)  $SUDO zypper install -y "$@" >>"$LOG_FILE" 2>&1 ;;
    *) return 1 ;;
  esac
}

install_binary() { # url dest_name
  local url="$1" name="$2" tmp
  tmp="$(mktemp -d)"
  info "Downloading $name from $url"
  if ! curl -fsSL "$url" -o "$tmp/$name" >>"$LOG_FILE" 2>&1; then
    rm -rf "$tmp"; return 1
  fi
  chmod +x "$tmp/$name"
  $SUDO mv "$tmp/$name" /usr/local/bin/"$name"
  rm -rf "$tmp"
}

# ---------------------------------------------------------------------------
# Per-tool installers
# ---------------------------------------------------------------------------
install_curl() {
  if [ "$PLATFORM" = mac ]; then ok "curl ships with macOS"; return 0; fi
  linux_install curl
}

install_go() {
  if [ "$PLATFORM" = mac ]; then ensure_brew && brew install go >>"$LOG_FILE" 2>&1; return; fi
  local url="https://go.dev/dl/go${GO_VERSION}.linux-${ARCH}.tar.gz" tmp
  tmp="$(mktemp -d)"
  info "Downloading Go ${GO_VERSION}"
  curl -fsSL "$url" -o "$tmp/go.tgz" >>"$LOG_FILE" 2>&1 || { rm -rf "$tmp"; return 1; }
  $SUDO rm -rf /usr/local/go
  $SUDO tar -C /usr/local -xzf "$tmp/go.tgz" >>"$LOG_FILE" 2>&1
  rm -rf "$tmp"
  export PATH="/usr/local/go/bin:$PATH"
  if ! grep -q '/usr/local/go/bin' "$HOME/.profile" 2>/dev/null; then
    echo 'export PATH="/usr/local/go/bin:$PATH"' >>"$HOME/.profile"
    info "Added /usr/local/go/bin to ~/.profile (open a new shell to persist)"
  fi
}

install_kubectl() {
  if [ "$PLATFORM" = mac ]; then ensure_brew && brew install kubectl >>"$LOG_FILE" 2>&1; return; fi
  local ver; ver="$(curl -fsSL https://dl.k8s.io/release/stable.txt)"
  install_binary "https://dl.k8s.io/release/${ver}/bin/linux/${ARCH}/kubectl" kubectl
}

install_kind() {
  if [ "$PLATFORM" = mac ]; then ensure_brew && brew install kind >>"$LOG_FILE" 2>&1; return; fi
  install_binary "https://kind.sigs.k8s.io/dl/${KIND_VERSION}/kind-linux-${ARCH}" kind
}

install_terraform() {
  if [ "$PLATFORM" = mac ]; then
    ensure_brew && brew install terraform >>"$LOG_FILE" 2>&1; return
  fi
  have unzip || linux_install unzip
  local url="https://releases.hashicorp.com/terraform/${TERRAFORM_VERSION}/terraform_${TERRAFORM_VERSION}_linux_${ARCH}.zip" tmp
  tmp="$(mktemp -d)"
  info "Downloading Terraform ${TERRAFORM_VERSION}"
  curl -fsSL "$url" -o "$tmp/tf.zip" >>"$LOG_FILE" 2>&1 || { rm -rf "$tmp"; return 1; }
  unzip -o "$tmp/tf.zip" -d "$tmp" >>"$LOG_FILE" 2>&1
  $SUDO mv "$tmp/terraform" /usr/local/bin/terraform
  rm -rf "$tmp"
}

install_docker() {
  if [ "$PLATFORM" = mac ]; then
    ensure_brew && brew install --cask docker >>"$LOG_FILE" 2>&1
    warn "Docker Desktop installed — launching it (first run needs the GUI)."
    open -a Docker >>"$LOG_FILE" 2>&1 || true
    return
  fi
  info "Installing Docker Engine via get.docker.com convenience script"
  curl -fsSL https://get.docker.com -o /tmp/get-docker.sh >>"$LOG_FILE" 2>&1 || return 1
  $SUDO sh /tmp/get-docker.sh >>"$LOG_FILE" 2>&1 || return 1
  $SUDO usermod -aG docker "$USER" 2>>"$LOG_FILE" || true
  $SUDO systemctl enable --now docker >>"$LOG_FILE" 2>&1 || true
  warn "Added $USER to the 'docker' group — log out/in (or run 'newgrp docker') for it to apply."
}

# ---------------------------------------------------------------------------
# Version check for Go
# ---------------------------------------------------------------------------
go_version_ok() {
  have go || return 1
  local v major minor
  v="$(go version 2>/dev/null | awk '{print $3}' | sed 's/^go//')"
  major="${v%%.*}"; minor="${v#*.}"; minor="${minor%%.*}"
  [ -z "$major" ] && return 1
  if [ "$major" -gt "$GO_MIN_MAJOR" ]; then return 0; fi
  [ "$major" -eq "$GO_MIN_MAJOR" ] && [ "${minor:-0}" -ge "$GO_MIN_MINOR" ]
}

# ---------------------------------------------------------------------------
# Check + fix loop
# ---------------------------------------------------------------------------
# Each entry: "binary|installer_fn|friendly name"
TOOLS=(
  "curl|install_curl|curl"
  "docker|install_docker|Docker"
  "kubectl|install_kubectl|kubectl"
  "kind|install_kind|kind"
  "terraform|install_terraform|Terraform"
  "go|install_go|Go >= ${GO_MIN_MAJOR}.${GO_MIN_MINOR}"
)

process_tool() {
  local bin="$1" installer="$2" name="$3" present=false

  if [ "$bin" = go ]; then
    go_version_ok && present=true
  else
    have "$bin" && present=true
  fi

  if $present; then
    local ver=""
    case "$bin" in
      docker)    ver="$(docker --version 2>/dev/null)";;
      kubectl)   ver="$(kubectl version --client -o yaml 2>/dev/null | awk -F'"' '/gitVersion/{print $2; exit}')";;
      kind)      ver="$(kind version 2>/dev/null)";;
      terraform) ver="$(terraform version 2>/dev/null | head -1)";;
      go)        ver="$(go version 2>/dev/null)";;
      curl)      ver="$(curl --version 2>/dev/null | head -1)";;
    esac
    ok "$name is installed ${ver:+($ver)}"
    return 0
  fi

  if [ "$bin" = go ] && have go; then
    warn "$name found but too old ($(go version 2>/dev/null | awk '{print $3}'))"
  else
    warn "$name is NOT installed"
  fi

  if $CHECK_ONLY; then
    MISSING+=("$name"); return 1
  fi

  step "Installing $name"
  if "$installer"; then
    hash -r 2>/dev/null || true
    if { [ "$bin" = go ] && go_version_ok; } || { [ "$bin" != go ] && have "$bin"; }; then
      ok "$name installed successfully"
    else
      err "$name still not detected after install (a new shell may be required)"
      MISSING+=("$name")
    fi
  else
    err "Failed to install $name — see $LOG_FILE"
    MISSING+=("$name")
  fi
}

if $CHECK_ONLY; then MODE="check-only"; else MODE="check-and-fix"; fi
step "Checking prerequisites (mode: $MODE)"
for entry in "${TOOLS[@]}"; do
  IFS='|' read -r bin fn name <<<"$entry"
  process_tool "$bin" "$fn" "$name"
done

# ---------------------------------------------------------------------------
# Docker daemon reachability (installed != running)
# ---------------------------------------------------------------------------
if have docker; then
  step "Checking Docker daemon"
  if docker info >/dev/null 2>&1; then
    ok "Docker daemon is running"
  else
    warn "Docker is installed but the daemon is not reachable."
    if [ "$PLATFORM" = mac ]; then
      warn "Start Docker Desktop and wait for it to say 'running', then re-run this script."
    else
      warn "Try: sudo systemctl start docker  (and ensure your user is in the 'docker' group)."
    fi
  fi
fi

# ---------------------------------------------------------------------------
# Summary
# ---------------------------------------------------------------------------
echo
step "Summary"
if [ "${#MISSING[@]}" -eq 0 ]; then
  ok "All required tools are present. You're ready: run 'make up' (or ./scripts/deploy.sh)."
  exit 0
else
  err "Still missing / needs attention: ${MISSING[*]}"
  warn "Re-run this script (a fresh terminal may be needed so PATH changes take effect)."
  exit 1
fi
