# ---------------------------------------------------------------------------
# Environment + secrets layer.
#
# Terraform owns the stateful/foundational pieces: the namespace, the database
# credentials, and PostgreSQL itself (see postgres.tf). The stateless
# application is deployed from k8s/ manifests, which reference the Secret and
# Service created here. This split keeps a clear boundary between "provision
# the environment" (Terraform) and "deploy the app" (manifests/kubectl).
# ---------------------------------------------------------------------------

locals {
  app_name = "config-service"
  labels = {
    "app.kubernetes.io/part-of"    = local.app_name
    "app.kubernetes.io/managed-by" = "terraform"
  }

  # Alphanumeric-only so the value is always safe to embed in a URL DSN.
  db_password = coalesce(var.db_password, random_password.db.result)

  dsn = format(
    "postgres://%s:%s@postgres.%s.svc.cluster.local:5432/%s?sslmode=disable",
    var.db_user, local.db_password, var.namespace, var.db_name,
  )
}

resource "random_password" "db" {
  length  = 24
  special = false
}

resource "kubernetes_namespace_v1" "this" {
  metadata {
    name   = var.namespace
    labels = local.labels
  }
}

# Single Secret consumed by two workloads:
#   * PostgreSQL uses POSTGRES_USER/PASSWORD/DB to initialise itself.
#   * The app uses DATABASE_URL to connect and to run migrations.
# Keeping DB credentials with the DB they belong to (rather than scattered)
# makes rotation and review straightforward.
resource "kubernetes_secret_v1" "db" {
  metadata {
    name      = "config-service-db"
    namespace = kubernetes_namespace_v1.this.metadata[0].name
    labels    = local.labels
  }

  type = "Opaque"

  data = {
    POSTGRES_USER     = var.db_user
    POSTGRES_PASSWORD = local.db_password
    POSTGRES_DB       = var.db_name
    DATABASE_URL      = local.dsn
  }
}
