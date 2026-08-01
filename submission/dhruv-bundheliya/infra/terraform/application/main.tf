resource "kubernetes_namespace" "this" {
  metadata {
    name = var.namespace
  }
}

resource "random_password" "postgres" {
  length  = 20
  special = false
}

resource "kubernetes_config_map" "migrations" {
  metadata {
    name      = var.migrations_configmap_name
    namespace = kubernetes_namespace.this.metadata[0].name
  }

  data = {
    for f in fileset(var.migrations_dir, "*.up.sql") :
    f => file("${var.migrations_dir}/${f}")
  }
}

resource "helm_release" "postgres" {
  name       = var.postgres_release_name
  repository = var.postgres_chart_repository
  chart      = var.postgres_chart_name
  version    = var.postgres_chart_version
  namespace  = kubernetes_namespace.this.metadata[0].name

  values = [file("${path.module}/${var.postgres_values_file}")]

  set_sensitive {
    name  = "auth.password"
    value = random_password.postgres.result
  }
}

locals {
  postgres_host = "${helm_release.postgres.name}-postgresql.${var.namespace}.svc.cluster.local"
}

resource "kubernetes_secret" "app_db" {
  metadata {
    name      = var.app_db_secret_name
    namespace = kubernetes_namespace.this.metadata[0].name
  }

  type = "Opaque"

  data = {
    DATABASE_URL = "postgres://${var.postgres_username}:${random_password.postgres.result}@${local.postgres_host}:5432/${var.postgres_database}?sslmode=disable"
  }

  depends_on = [helm_release.postgres]
}

resource "helm_release" "application" {
  name      = var.app_release_name
  chart     = "${path.module}/${var.app_chart_path}"
  namespace = kubernetes_namespace.this.metadata[0].name

  values = [file("${path.module}/${var.app_values_file}")]

  set {
    name  = "databaseSecretName"
    value = var.app_db_secret_name
  }

  set {
    name  = "migrations.configMapName"
    value = var.migrations_configmap_name
  }

  depends_on = [
    kubernetes_secret.app_db,
    kubernetes_config_map.migrations,
  ]
}
