variable "kubeconfig_path" {
  description = "Path to the local kubeconfig file"
  type        = string
  default     = "~/.kube/config"
}

variable "namespace" {
  description = "Kubernetes namespace for the config-service system"
  type        = string
  default     = "config-service"
}

variable "postgres_user" {
  description = "Postgres application user (local dev only)"
  type        = string
  default     = "configservice"
}

variable "postgres_password" {
  description = "Postgres application password (local dev only, override via TF_VAR_postgres_password)"
  type        = string
  default     = "localdevpassword"
  sensitive   = true
}

variable "postgres_db" {
  description = "Postgres database name"
  type        = string
  default     = "configservice"
}

variable "postgres_storage_size" {
  description = "Size of the PVC backing Postgres"
  type        = string
  default     = "1Gi"
}
