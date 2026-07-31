# Provider and version pinning for the environment layer. The Kubernetes
# provider talks to whichever context the operator points it at, defaulting to
# the Kind cluster this project creates, so an apply can never silently target a
# remote cluster. No backend is configured: state is local by design for a
# laptop cluster, and the production answer (encrypted remote state) is recorded
# in the README.

terraform {
  required_version = ">= 1.8"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.31"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
}

provider "kubernetes" {
  config_path    = var.kubeconfig_path
  config_context = var.kube_context
}
