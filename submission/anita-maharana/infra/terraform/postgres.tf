# Provisions PostgreSQL directly via the Kubernetes provider (Deployment +
# PVC + Service), plus the ConfigMap/Secret the app Deployment (installed via
# the helm_release in app.tf) consumes for its DB connection. Keeping these
# in the same file keeps "everything the database owns" in one place.

resource "random_password" "db_password" {
  length  = 24
  special = false
}

resource "kubernetes_secret" "postgres_superuser" {
  metadata {
    name      = "postgres-superuser"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    POSTGRES_PASSWORD = random_password.db_password.result
    POSTGRES_USER     = var.db_user
    POSTGRES_DB       = var.db_name
  }
}

# Consumed by the app Deployment (config-service-db-credentials in
# helm/config-service/values.yaml). Kept as a separate Secret object from
# postgres_superuser above so the app only ever sees exactly the two env
# vars it reads (DB_USER, DB_PASSWORD), nothing extra.
resource "kubernetes_secret" "app_db_credentials" {
  metadata {
    name      = "config-service-db-credentials"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    DB_USER     = var.db_user
    DB_PASSWORD = random_password.db_password.result
  }
}

# Non-sensitive DB topology, consumed by the same app Deployment.
resource "kubernetes_config_map" "app_db_config" {
  metadata {
    name      = "config-service-db-config"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    DB_HOST = "postgres.${var.namespace}.svc.cluster.local"
    DB_PORT = "5432"
    DB_NAME = var.db_name
  }
}

resource "kubernetes_persistent_volume_claim" "postgres_data" {
  # kind's default StorageClass uses WaitForFirstConsumer binding mode: the
  # PVC only binds once a pod that references it is actually scheduled. Since
  # that pod (the postgres Deployment below) is created in this same apply,
  # waiting for Bound here would deadlock — nothing ever consumes the claim
  # before Terraform gives up waiting on it.
  wait_until_bound = false

  metadata {
    name      = "postgres-data"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  spec {
    access_modes = ["ReadWriteOnce"]
    resources {
      requests = {
        storage = "1Gi"
      }
    }
  }
}

resource "kubernetes_deployment" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace.config_service.metadata[0].name
    labels    = { app = "postgres" }
  }

  spec {
    replicas = 1

    selector {
      match_labels = { app = "postgres" }
    }

    template {
      metadata {
        labels = { app = "postgres" }
      }

      spec {
        container {
          name  = "postgres"
          image = var.postgres_image

          port {
            container_port = 5432
          }

          env_from {
            secret_ref {
              name = kubernetes_secret.postgres_superuser.metadata[0].name
            }
          }

          volume_mount {
            name       = "postgres-data"
            mount_path = "/var/lib/postgresql/data"
            sub_path   = "pgdata"
          }

          readiness_probe {
            exec {
              # pg_isready defaults its target database to the given user
              # name when -d is omitted, which for this cluster doesn't
              # exist — harmless (the probe still reports the server as up)
              # but it spams "database ... does not exist" FATAL lines into
              # the Postgres logs on every probe. Pointing -d at the real
              # database keeps the logs clean.
              command = ["pg_isready", "-U", var.db_user, "-d", var.db_name]
            }
            initial_delay_seconds = 5
            period_seconds        = 5
          }

          liveness_probe {
            exec {
              # pg_isready defaults its target database to the given user
              # name when -d is omitted, which for this cluster doesn't
              # exist — harmless (the probe still reports the server as up)
              # but it spams "database ... does not exist" FATAL lines into
              # the Postgres logs on every probe. Pointing -d at the real
              # database keeps the logs clean.
              command = ["pg_isready", "-U", var.db_user, "-d", var.db_name]
            }
            initial_delay_seconds = 15
            period_seconds        = 10
          }

          resources {
            requests = {
              cpu    = "100m"
              memory = "128Mi"
            }
            limits = {
              cpu    = "500m"
              memory = "512Mi"
            }
          }
        }

        volume {
          name = "postgres-data"
          persistent_volume_claim {
            claim_name = kubernetes_persistent_volume_claim.postgres_data.metadata[0].name
          }
        }
      }
    }
  }
}

resource "kubernetes_service" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  spec {
    selector = { app = "postgres" }

    port {
      port        = 5432
      target_port = 5432
    }
  }
}
