terraform {
  required_version = ">= 1.8"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.30"
    }
    helm = {
      source  = "hashicorp/helm"
      version = "~> 2.17"
    }
  }
}

# --- Providers (configured via kubeconfig set by Kind) ---

provider "kubernetes" {
  config_path    = pathexpand("~/.kube/config")
  config_context = "kind-${var.cluster_name}"
}

provider "helm" {
  kubernetes {
    config_path    = pathexpand("~/.kube/config")
    config_context = "kind-${var.cluster_name}"
  }
}

# --- Namespace ---

resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }

}

# --- PostgreSQL (Bitnami Helm Chart) ---

resource "helm_release" "postgres" {
  name       = "postgres"
  repository = "oci://registry-1.docker.io/bitnamicharts"
  chart      = "postgresql"
  version    = "18.7.8"
  namespace  = kubernetes_namespace.config_service.metadata[0].name

  set {
    name  = "auth.username"
    value = var.db_user
  }

  set_sensitive {
    name  = "auth.password"
    value = var.db_password
  }

  set {
    name  = "auth.database"
    value = var.db_name
  }

  set {
    name  = "primary.persistence.size"
    value = "1Gi"
  }

  set {
    name  = "primary.resources.requests.cpu"
    value = "200m"
  }

  set {
    name  = "primary.resources.requests.memory"
    value = "128Mi"
  }

  set {
    name  = "primary.resources.limits.cpu"
    value = "500m"
  }

  set {
    name  = "primary.resources.limits.memory"
    value = "256Mi"
  }

  atomic          = true
  wait            = true
  cleanup_on_fail = true
  max_history     = 20
  timeout         = 300
}

# --- Application Secret (DATABASE_URL pointing to Helm-deployed PostgreSQL) ---

resource "kubernetes_secret" "postgres_credentials" {
  metadata {
    name      = "postgres-credentials"
    namespace = kubernetes_namespace.config_service.metadata[0].name

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }

  data = {
    DATABASE_URL = "postgres://${var.db_user}:${var.db_password}@postgres-postgresql:5432/${var.db_name}?sslmode=disable"
  }

  depends_on = [helm_release.postgres]
}

# --- Config Service (Application Helm Chart) ---

resource "helm_release" "config_service" {
  name      = "config-service"
  chart     = "${path.module}/../../charts/config-service"
  namespace = kubernetes_namespace.config_service.metadata[0].name

  set {
    name  = "image.repository"
    value = var.image_name
  }

  set {
    name  = "image.tag"
    value = var.image_tag
  }

  set {
    name  = "config.appPort"
    value = var.app_port
  }

  set {
    name  = "config.logLevel"
    value = var.log_level
  }

  set {
    name  = "databaseSecret"
    value = kubernetes_secret.postgres_credentials.metadata[0].name
  }

  atomic          = true
  wait            = true
  cleanup_on_fail = true
  max_history     = 20
  timeout         = 300

  depends_on = [helm_release.postgres, kubernetes_secret.postgres_credentials]
}
