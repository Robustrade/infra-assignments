resource "kubernetes_namespace" "config_service" {
  metadata {
    name = var.namespace
  }
}
