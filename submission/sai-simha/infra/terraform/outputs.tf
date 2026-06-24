output "namespace" {
  description = "Namespace the config service is deployed into"
  value       = kubernetes_namespace.config_service.metadata[0].name
}

output "configmap_name" {
  description = "Name of the application ConfigMap"
  value       = kubernetes_config_map.config_service.metadata[0].name
}

output "secret_name" {
  description = "Name of the database credentials Secret"
  value       = kubernetes_secret.postgres_credentials.metadata[0].name
}
