output "namespace" {
  description = "Kubernetes namespace the config service is deployed into"
  value       = kubernetes_namespace.config_service.metadata[0].name
}

output "service_account" {
  description = "Service account name for the config-service pods"
  value       = kubernetes_service_account.config_service.metadata[0].name
}
