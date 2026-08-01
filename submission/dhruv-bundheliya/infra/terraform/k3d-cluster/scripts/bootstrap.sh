#!/usr/bin/env bash
# Installs the dependencies a k3d cluster needs (Docker, k3d, kubectl) on Ubuntu or macOS. Invoked by Terraform
set -euo pipefail

K3D_VERSION="${K3D_VERSION:-v5.9.0}"

log() { echo "[bootstrap] $*"; }
fail() { echo "[bootstrap] ERROR: $*" >&2; exit 1; }

OS="$(uname -s)"
ARCH_RAW="$(uname -m)"
case "${ARCH_RAW}" in
  x86_64) ARCH="amd64" ;;
  arm64 | aarch64) ARCH="arm64" ;;
  *) fail "unsupported architecture: ${ARCH_RAW}" ;;
esac

install_docker_ubuntu() {
  if command -v docker >/dev/null 2>&1; then
    log "docker already installed ($(docker --version))"
    return
  fi

  log "installing docker via get.docker.com"
  curl -fsSL https://get.docker.com | sh
  sudo systemctl enable --now docker
  sudo usermod -aG docker "${USER}" || true
  log "docker installed. If this is your first install, log out/in (or newgrp docker) for group membership to take effect."
}

install_docker_macos() {
  if command -v docker >/dev/null 2>&1; then
    log "docker already installed ($(docker --version))"
  else
    command -v brew >/dev/null 2>&1 || fail "Homebrew is required to install Docker Desktop on macOS. Install it from https://brew.sh and re-run."
    log "installing Docker Desktop via brew"
    brew install --cask docker
  fi

  if docker info >/dev/null 2>&1; then
    log "docker daemon already running"
    return
  fi

  log "starting Docker Desktop"
  open -a Docker
  for _ in $(seq 1 60); do
    docker info >/dev/null 2>&1 && { log "docker daemon is ready"; return; }
    sleep 2
  done
  fail "Docker daemon did not become ready after 120s; open Docker Desktop manually and re-run"
}

install_k3d() {
  if command -v k3d >/dev/null 2>&1; then
    log "k3d already installed ($(k3d version | head -1))"
    return
  fi
  log "installing k3d ${K3D_VERSION}"
  curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | TAG="${K3D_VERSION}" bash
}

install_kubectl() {
  if command -v kubectl >/dev/null 2>&1; then
    log "kubectl already installed ($(kubectl version --client 2>/dev/null | head -1))"
    return
  fi

  local os_lower version
  os_lower="$(echo "${OS}" | tr '[:upper:]' '[:lower:]')"
  version="$(curl -fsSL https://dl.k8s.io/release/stable.txt)"

  log "installing kubectl ${version} for ${os_lower}/${ARCH}"
  curl -fsSLo /tmp/kubectl "https://dl.k8s.io/release/${version}/bin/${os_lower}/${ARCH}/kubectl"
  chmod +x /tmp/kubectl
  sudo mv /tmp/kubectl /usr/local/bin/kubectl
}

case "${OS}" in
  Linux)
    if [[ ! -f /etc/os-release ]] || ! grep -qi ubuntu /etc/os-release; then
      fail "only Ubuntu is scripted for Linux; install Docker manually and re-run"
    fi
    install_docker_ubuntu
    ;;
  Darwin)
    install_docker_macos
    ;;
  *)
    fail "unsupported OS: ${OS}"
    ;;
esac

install_k3d
install_kubectl

log "all dependencies present: docker, k3d, kubectl"
