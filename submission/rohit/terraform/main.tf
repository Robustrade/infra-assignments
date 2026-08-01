# terraform/main.tf
#
# Provisions the Kubernetes namespace and Postgres resources for the
# config-service using the Kubernetes Terraform provider.
#
# Why Terraform here instead of plain kubectl?
#   - State tracking: Terraform knows what it created and can plan diffs.
#   - Idempotent apply: safe to run on an already-provisioned cluster.
#   - Composable: a real setup would add RDS, VPC, IAM here alongside k8s.
#
# For local use the provider reads ~/.kube/config automatically.

terraform {
  required_version = ">= 1.7"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.30"
    }
  }
}

provider "kubernetes" {
  config_path    = "~/.kube/config"
  config_context = var.kube_context
}

variable "kube_context" {
  description = "kubectl context to use (e.g. minikube, kind-local)"
  type        = string
  default     = "minikube"
}

variable "db_user" {
  description = "PostgreSQL username"
  type        = string
  default     = "configuser"
}

variable "db_password" {
  description = "PostgreSQL password"
  type        = string
  sensitive   = true
  default     = "configpass"
}

variable "db_name" {
  description = "PostgreSQL database name"
  type        = string
  default     = "configdb"
}

# ── Namespace ────────────────────────────────────────────────────────────────
resource "kubernetes_namespace" "config_service" {
  metadata {
    name = "config-service"
  }
}

# ── Postgres Secret ──────────────────────────────────────────────────────────
resource "kubernetes_secret" "postgres" {
  metadata {
    name      = "postgres-secret"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    POSTGRES_USER     = var.db_user
    POSTGRES_PASSWORD = var.db_password
    POSTGRES_DB       = var.db_name
  }
}

# ── App Secret: DATABASE_URL ─────────────────────────────────────────────────
resource "kubernetes_secret" "app" {
  metadata {
    name      = "app-secret"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    DATABASE_URL = "postgres://${var.db_user}:${var.db_password}@postgres:5432/${var.db_name}?sslmode=disable"
  }
}

output "namespace" {
  value = kubernetes_namespace.config_service.metadata[0].name
}
