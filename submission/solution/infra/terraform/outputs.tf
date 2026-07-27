output "namespace" {
  description = "Namespace the config service is deployed into."
  value       = kubernetes_namespace_v1.this.metadata[0].name
}

output "db_secret_name" {
  description = "Secret holding DATABASE_URL and PostgreSQL credentials."
  value       = kubernetes_secret_v1.db.metadata[0].name
}

output "postgres_service" {
  description = "In-cluster DNS name of the PostgreSQL service."
  value       = "${kubernetes_service_v1.postgres.metadata[0].name}.${var.namespace}.svc.cluster.local:5432"
}
