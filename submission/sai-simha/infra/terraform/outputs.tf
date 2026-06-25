output "cluster_name" {
  description = "Name of the Kind cluster"
  value       = var.cluster_name
}

output "namespace" {
  description = "Namespace the config service is deployed into"
  value       = kubernetes_namespace.config_service.metadata[0].name
}

output "postgres_release" {
  description = "Name of the PostgreSQL Helm release"
  value       = helm_release.postgres.name
}

output "app_release" {
  description = "Name of the config-service Helm release"
  value       = helm_release.config_service.name
}
