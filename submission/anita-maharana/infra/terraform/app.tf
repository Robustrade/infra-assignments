# Deploys the app via its Helm chart, using Terraform's helm provider so the
# whole stack (namespace, database, app) is applied/destroyed through a
# single `terraform apply`/`terraform destroy`. Explicit `depends_on` ensures
# the DB Secret/ConfigMap the chart references already exist before Helm
# tries to install the Deployment that consumes them.

resource "helm_release" "config_service" {
  name      = "config-service"
  namespace = kubernetes_namespace.config_service.metadata[0].name
  chart     = "${path.module}/../../helm/config-service"
  wait      = true
  timeout   = 180

  set {
    name  = "image.repository"
    value = var.app_image_repository
  }

  set {
    name  = "image.tag"
    value = var.app_image_tag
  }

  set {
    name  = "replicaCount"
    value = var.app_replica_count
  }

  set {
    name  = "db.existingConfigMap"
    value = kubernetes_config_map.app_db_config.metadata[0].name
  }

  set {
    name  = "db.existingSecret"
    value = kubernetes_secret.app_db_credentials.metadata[0].name
  }

  depends_on = [
    kubernetes_deployment.postgres,
    kubernetes_service.postgres,
    kubernetes_config_map.app_db_config,
    kubernetes_secret.app_db_credentials,
  ]
}
