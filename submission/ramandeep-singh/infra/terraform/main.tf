terraform {
  required_version = ">= 1.8"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.31"
    }
  }
}

# The Kubernetes provider authenticates via the local kubeconfig file.
# The Kind cluster is created by `make cluster-up` before Terraform runs.
provider "kubernetes" {
  config_path    = var.kubeconfig_path
  config_context = var.kubeconfig_context != "" ? var.kubeconfig_context : "kind-${var.cluster_name}"
}

# ── Namespace ────────────────────────────────────────────────────────────────
# Terraform owns the namespace lifecycle so it is tracked in state.
resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace
    labels = {
      "app.kubernetes.io/managed-by" = "terraform"
      "environment"                  = "local"
    }
  }
}

# ── Service Account ──────────────────────────────────────────────────────────
# Least-privilege service account for the config-service pods.
resource "kubernetes_service_account" "config_service" {
  metadata {
    name      = "config-service"
    namespace = kubernetes_namespace.config_service.metadata[0].name
    labels = {
      "app.kubernetes.io/managed-by" = "terraform"
    }
  }
}

# ── Role: allow pods to read their own config ────────────────────────────────
resource "kubernetes_role" "config_service_reader" {
  metadata {
    name      = "config-service-reader"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  rule {
    api_groups = [""]
    resources  = ["configmaps", "secrets"]
    verbs      = ["get", "list", "watch"]
  }
}

resource "kubernetes_role_binding" "config_service_reader" {
  metadata {
    name      = "config-service-reader"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  role_ref {
    api_group = "rbac.authorization.k8s.io"
    kind      = "Role"
    name      = kubernetes_role.config_service_reader.metadata[0].name
  }

  subject {
    kind      = "ServiceAccount"
    name      = kubernetes_service_account.config_service.metadata[0].name
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }
}
