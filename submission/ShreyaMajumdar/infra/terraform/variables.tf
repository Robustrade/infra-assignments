variable "namespace" {
  description = "Kubernetes namespace for the config service"
  type        = string
  default     = "config-service"
}

variable "kubeconfig_path" {
  description = "Path to the kubeconfig used to reach the local cluster"
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "kubeconfig context to target"
  type        = string
  default     = "kind-config-service"
}

variable "db_name" {
  description = "PostgreSQL database name"
  type        = string
  default     = "config_service"
}

variable "db_user" {
  description = "PostgreSQL role used by the application"
  type        = string
  default     = "config_service"
}

variable "db_password" {
  description = "PostgreSQL password. Leave empty to generate one (supply via TF_VAR_db_password to pin it)"
  type        = string
  sensitive   = true
  default     = ""
}

variable "postgres_image" {
  description = "PostgreSQL container image"
  type        = string
  default     = "postgres:16-alpine"
}

variable "postgres_storage" {
  description = "Size of the PostgreSQL persistent volume claim"
  type        = string
  default     = "1Gi"
}
