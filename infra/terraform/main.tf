# SPLIT OF RESPONSIBILITIES (documented per assignment requirement):
#
# Terraform owns the "infrastructure" layer: the namespace, the
# Postgres credentials Secret, and the Postgres Deployment/PVC/Service.
# This is the stuff that changes rarely and benefits from Terraform's
# state tracking and plan/apply review.
#
# The application Deployment/Service/ConfigMap (k8s/app/*.yaml) are
# applied directly with kubectl/kustomize instead, because the app
# changes on every code iteration during development — re-running
# `terraform apply` for every rebuild adds state-locking and plan-diff
# overhead that isn't worth it for a fast local edit/deploy loop.
# `scripts/deploy.sh` runs both steps in the right order.
#
# The YAML files under k8s/postgres/*.yaml are kept as a manual
# fallback (e.g. `kubectl apply -f k8s/postgres/`) so the Postgres
# layer can also be stood up without Terraform if needed for
# debugging — they describe the same resources Terraform creates here.

resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace
    labels = {
      "app.kubernetes.io/part-of" = "config-service"
    }
  }
}

resource "kubernetes_secret" "postgres_credentials" {
  metadata {
    name      = "postgres-credentials"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }

  data = {
    POSTGRES_USER     = var.postgres_user
    POSTGRES_PASSWORD = var.postgres_password
    POSTGRES_DB       = var.postgres_db
  }

  type = "Opaque"
}

resource "kubernetes_persistent_volume_claim" "postgres_data" {
  metadata {
    name      = "postgres-data"
    namespace = kubernetes_namespace.config_service.metadata[0].name
  }
  spec {
    access_modes = ["ReadWriteOnce"]
    resources {
      requests = {
        storage = var.postgres_storage_size
      }
    }
  }
  wait_until_bound = false # local storage classes bind on first consumer; don't block apply
}

resource "kubernetes_deployment" "postgres" {
  metadata {
    name      = "postgres"
    namespace = kubernetes_namespace.config_service.metadata[0].name
    labels    = { app = "postgres" }
  }

  spec {
    replicas = 1
    strategy {
      type = "Recreate"
    }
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
          image = "postgres:16-alpine"

          port {
            container_port = 5432
          }

          env_from {
            secret_ref {
              name = kubernetes_secret.postgres_credentials.metadata[0].name
            }
          }

          volume_mount {
            name       = "postgres-data"
            mount_path = "/var/lib/postgresql/data"
            sub_path   = "pgdata"
          }

          readiness_probe {
            exec {
              command = ["pg_isready", "-U", var.postgres_user]
            }
            initial_delay_seconds = 5
            period_seconds        = 5
          }

          liveness_probe {
            exec {
              command = ["pg_isready", "-U", var.postgres_user]
            }
            initial_delay_seconds = 15
            period_seconds        = 10
          }

          resources {
            requests = { cpu = "100m", memory = "128Mi" }
            limits   = { cpu = "500m", memory = "512Mi" }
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
    type     = "ClusterIP"
    selector = { app = "postgres" }
    port {
      port        = 5432
      target_port = 5432
    }
  }
}
