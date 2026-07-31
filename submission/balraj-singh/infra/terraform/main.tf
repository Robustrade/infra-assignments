# Environment layer: the namespace, the database credential, and PostgreSQL
# itself. Terraform owns what is provisioned rarely and holds state, while the
# stateless application is owned by the manifests in k8s/ — so shipping an
# application change never requires an apply, and rotating a credential never
# requires a kubectl apply. The password is generated here and only ever exists
# in the cluster and in Terraform state; nothing secret is written to git.

locals {
  postgres_labels = {
    app        = "postgres"
    managed-by = "terraform"
  }

  postgres_host = "${kubernetes_service_v1.postgres.metadata[0].name}.${var.namespace}.svc.cluster.local"

  database_url = "postgres://${var.db_user}:${random_password.db.result}@${local.postgres_host}:5432/${var.db_name}?sslmode=disable"
}

resource "kubernetes_namespace_v1" "this" {
  metadata {
    name = var.namespace

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }
}

resource "random_password" "db" {
  length  = 24
  special = false
}

resource "kubernetes_secret_v1" "postgres_credentials" {
  metadata {
    name      = "postgres-credentials"
    namespace = kubernetes_namespace_v1.this.metadata[0].name
    labels    = local.postgres_labels
  }

  data = {
    POSTGRES_DB       = var.db_name
    POSTGRES_USER     = var.db_user
    POSTGRES_PASSWORD = random_password.db.result
  }

  type = "Opaque"
}

resource "kubernetes_secret_v1" "app_database_url" {
  metadata {
    name      = "config-service-db"
    namespace = kubernetes_namespace_v1.this.metadata[0].name

    labels = {
      app        = "config-service"
      managed-by = "terraform"
    }
  }

  data = {
    DATABASE_URL = local.database_url
  }

  type = "Opaque"
}

resource "kubernetes_service_v1" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace_v1.this.metadata[0].name
    labels    = local.postgres_labels
  }

  spec {
    selector = local.postgres_labels
    type     = "ClusterIP"

    port {
      name        = "postgres"
      port        = 5432
      target_port = 5432
    }
  }
}

resource "kubernetes_stateful_set_v1" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace_v1.this.metadata[0].name
    labels    = local.postgres_labels
  }

  spec {
    replicas     = 1
    service_name = kubernetes_service_v1.postgres.metadata[0].name

    selector {
      match_labels = local.postgres_labels
    }

    template {
      metadata {
        labels = local.postgres_labels
      }

      spec {
        container {
          name              = "postgres"
          image             = var.postgres_image
          image_pull_policy = "IfNotPresent"

          port {
            name           = "postgres"
            container_port = 5432
          }

          env_from {
            secret_ref {
              name = kubernetes_secret_v1.postgres_credentials.metadata[0].name
            }
          }

          env {
            name  = "PGDATA"
            value = "/var/lib/postgresql/data/pgdata"
          }

          volume_mount {
            name       = "data"
            mount_path = "/var/lib/postgresql/data"
          }

          readiness_probe {
            exec {
              command = ["sh", "-c", "pg_isready -U \"$POSTGRES_USER\" -d \"$POSTGRES_DB\""]
            }

            initial_delay_seconds = 5
            period_seconds        = 10
            failure_threshold     = 3
          }

          liveness_probe {
            exec {
              command = ["sh", "-c", "pg_isready -U \"$POSTGRES_USER\" -d \"$POSTGRES_DB\""]
            }

            initial_delay_seconds = 15
            period_seconds        = 10
            failure_threshold     = 3
          }

          resources {
            requests = {
              cpu    = "100m"
              memory = "128Mi"
            }

            limits = {
              cpu    = "500m"
              memory = "256Mi"
            }
          }
        }
      }
    }

    volume_claim_template {
      metadata {
        name = "data"
      }

      spec {
        access_modes = ["ReadWriteOnce"]

        resources {
          requests = {
            storage = var.storage_size
          }
        }
      }
    }
  }
}
