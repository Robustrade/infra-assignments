output "namespace" {
  value = kubernetes_namespace.config_service.metadata[0].name
}

output "app_release_name" {
  value = helm_release.config_service.name
}

output "app_release_status" {
  value = helm_release.config_service.status
}
