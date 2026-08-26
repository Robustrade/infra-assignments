output "namespace" {
  description = "Namespace where resources are deployed"
  value       = var.namespace
}

output "postgres_user" {
  description = "Postgres username"
  value       = var.postgres_user
}

output "postgres_db" {
  description = "Postgres database name"
  value       = var.postgres_db
}

output "postgres_secret_name" {
  description = "Name of the Kubernetes secret storing DB credentials"
  value       = kubernetes_secret.db_secret.metadata[0].name
}
