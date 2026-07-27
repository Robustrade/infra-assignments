output "namespace" {
  description = "Namespace the config service is deployed into"
  value       = kubernetes_namespace_v1.this.metadata[0].name
}

output "db_secret_name" {
  description = "Secret holding DATABASE_URL for the application and migration Job"
  value       = kubernetes_secret_v1.app_db.metadata[0].name
}

output "postgres_service" {
  description = "In-cluster DNS name of the PostgreSQL service"
  value       = kubernetes_service_v1.postgres.metadata[0].name
}

output "database_url" {
  description = "Connection string for the application database"
  value       = local.database_url
  sensitive   = true
}
