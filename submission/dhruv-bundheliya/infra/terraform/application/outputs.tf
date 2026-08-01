output "namespace" {
  description = "Namespace containing the application and database."
  value       = kubernetes_namespace.this.metadata[0].name
}

output "postgres_service" {
  description = "In-cluster DNS name of the PostgreSQL service."
  value       = local.postgres_host
}

output "app_db_secret_name" {
  description = "Name of the Secret holding DATABASE_URL."
  value       = kubernetes_secret.app_db.metadata[0].name
}

output "app_release_name" {
  description = "Helm release name of the deployed application."
  value       = helm_release.application.name
}
