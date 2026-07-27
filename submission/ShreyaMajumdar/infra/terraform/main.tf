locals {
  app_name = "config-service"

  common_labels = {
    app        = local.app_name
    managed-by = "terraform"
  }

  postgres_labels = {
    app        = local.app_name
    component  = "postgres"
    managed-by = "terraform"
  }

  db_password = var.db_password != "" ? var.db_password : random_password.db.result

  # sslmode=disable is acceptable for an in-cluster local database. A managed
  # instance would use verify-full with a pinned CA.
  database_url = format(
    "postgres://%s:%s@%s:5432/%s?sslmode=disable",
    var.db_user,
    local.db_password,
    kubernetes_service_v1.postgres.metadata[0].name,
    var.db_name,
  )
}

# Generated so no credential is ever committed. Alphanumeric only, which keeps
# the value safe to embed in a connection URL without percent-encoding.
resource "random_password" "db" {
  length  = 24
  special = false
}

resource "kubernetes_namespace_v1" "this" {
  metadata {
    name   = var.namespace
    labels = local.common_labels
  }
}

# Consumed by the application Deployment and by the migration Job.
resource "kubernetes_secret_v1" "app_db" {
  metadata {
    name      = "config-service-db"
    namespace = kubernetes_namespace_v1.this.metadata[0].name
    labels    = local.common_labels
  }

  type = "Opaque"

  data = {
    DATABASE_URL = local.database_url
  }
}
