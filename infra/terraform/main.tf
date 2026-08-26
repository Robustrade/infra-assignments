provider "kubernetes" {
  config_path = "~/.kube/config"
}

resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace
  }
}

resource "kubernetes_secret" "db_secret" {
  metadata {
    name      = "db-secret"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }
  data = {
    POSTGRES_USER     = var.postgres_user
    POSTGRES_PASSWORD = var.postgres_password
    POSTGRES_DB       = var.postgres_db
  }
}
