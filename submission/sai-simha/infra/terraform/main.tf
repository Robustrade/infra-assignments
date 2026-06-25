terraform {
  required_version = ">= 1.8"

  required_providers {
    kubernetes = {
      source  = "hashicorp/kubernetes"
      version = "~> 2.30"
    }
  }
}

provider "kubernetes" {
  config_path = "~/.kube/config"
}

resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }
}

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
    POSTGRES_USER     = var.db_user
    POSTGRES_PASSWORD = var.db_password
    POSTGRES_DB       = var.db_name
    DATABASE_URL      = "postgres://${var.db_user}:${var.db_password}@postgres:5432/${var.db_name}?sslmode=disable"
  }
}

resource "kubernetes_config_map" "config_service" {
  metadata {
    name      = "config-service"
    namespace = kubernetes_namespace.config_service.metadata[0].name

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }

  data = {
    APP_PORT  = var.app_port
    LOG_LEVEL = var.log_level
  }
}
