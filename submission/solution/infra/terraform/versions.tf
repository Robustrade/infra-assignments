terraform {
  required_version = ">= 1.5"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.30"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
}

# The provider talks to whichever local cluster the kubeconfig context points
# at (kind/minikube/k3d). No cloud credentials are involved.
provider "kubernetes" {
  config_path    = var.kube_config_path
  config_context = var.kube_context
}
