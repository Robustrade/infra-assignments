variable "kubeconfig_path" {
  description = "Path to the kubeconfig file for the target cluster."
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "kubeconfig context to deploy into. Must match the cluster_name used in ../k3d-cluster (k3d always registers the context as k3d-<cluster_name>)."
  type        = string
  default     = "k3d-config-service"
}

variable "namespace" {
  description = "Kubernetes namespace for the application and its database."
  type        = string
  default     = "config-service"
}

variable "migrations_dir" {
  description = "Path (relative to this module) to the directory of golang-migrate *.up.sql files to load into the migrations ConfigMap."
  type        = string
  default     = "../../../migrations"
}

# --- PostgreSQL (upstream Helm chart) -----------------------------------

variable "postgres_release_name" {
  description = "Helm release name for PostgreSQL."
  type        = string
  default     = "postgres"
}

variable "postgres_chart_repository" {
  description = "OCI repository for the bitnami/postgresql chart. The classic index-based repo (https://charts.bitnami.com/bitnami) currently breaks the Terraform Helm provider (invalid_reference: invalid tag); OCI works."
  type        = string
  default     = "oci://registry-1.docker.io/bitnamicharts"
}

variable "postgres_chart_name" {
  description = "Chart name within the OCI repository."
  type        = string
  default     = "postgresql"
}

variable "postgres_chart_version" {
  description = "Version of the bitnami/postgresql Helm chart to install."
  type        = string
  default     = "18.8.4"
}

variable "postgres_values_file" {
  description = "Path (relative to this module) to the PostgreSQL Helm values override file."
  type        = string
  default     = "../../../helm/postgres/local-values.yaml"
}

variable "postgres_username" {
  description = "Application database user. Must match auth.username in postgres_values_file."
  type        = string
  default     = "configservice"
}

variable "postgres_database" {
  description = "Database name. Must match auth.database in postgres_values_file."
  type        = string
  default     = "configservice"
}

# --- Application (local Helm chart) -------------------------------------

variable "app_release_name" {
  description = "Helm release name for the application."
  type        = string
  default     = "config-service"
}

variable "app_chart_path" {
  description = "Path (relative to this module) to the application's local Helm chart."
  type        = string
  default     = "../../../helm/application"
}

variable "app_values_file" {
  description = "Path (relative to this module) to the application Helm values override file for this environment."
  type        = string
  default     = "../../../helm/application/local-values.yaml"
}

variable "app_db_secret_name" {
  description = "Name of the Secret (key DATABASE_URL) Terraform creates and the application chart references by name."
  type        = string
  default     = "config-service-db"
}

variable "migrations_configmap_name" {
  description = "Name of the ConfigMap Terraform creates from migrations_dir and the application chart mounts into its migrate init container."
  type        = string
  default     = "config-service-migrations"
}
