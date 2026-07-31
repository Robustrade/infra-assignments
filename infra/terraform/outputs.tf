output "namespace" {
  value = kubernetes_namespace.config_service.metadata[0].name
}

output "postgres_service_dns" {
  description = "In-cluster DNS name the app uses to reach Postgres"
  value       = "postgres.${kubernetes_namespace.config_service.metadata[0].name}.svc.cluster.local"
}
