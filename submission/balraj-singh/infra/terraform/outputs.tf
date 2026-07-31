# Values the deployment layer and an operator need after an apply. The database
# password and the composed DATABASE_URL are deliberately not exported: they
# already live in a Kubernetes Secret, and echoing them to a terminal or a CI log
# would defeat that.

output "namespace" {
  description = "Namespace the config service and its database are provisioned into"
  value       = kubernetes_namespace_v1.this.metadata[0].name
}

output "postgres_service" {
  description = "In-cluster DNS name of the PostgreSQL service"
  value       = local.postgres_host
}

output "app_secret_name" {
  description = "Secret the application reads DATABASE_URL from"
  value       = kubernetes_secret_v1.app_database_url.metadata[0].name
}
