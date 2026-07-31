terraform {
  required_version = ">= 1.5.0"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.31"
    }
  }
}

# Points at whatever cluster is current in the local kubeconfig
# (kind/minikube/k3d). No cloud credentials, no remote state backend —
# this is intentionally a local-only setup. See README "Infrastructure
# design" for what changes for a shared/production environment
# (remote state, workspaces per env, a real provider like aws/azurerm).
provider "kubernetes" {
  config_path = var.kubeconfig_path
}
