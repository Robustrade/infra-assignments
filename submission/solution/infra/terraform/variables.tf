variable "kube_config_path" {
  description = "Path to the kubeconfig file."
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "kubeconfig context to target (kind prefixes cluster names with 'kind-')."
  type        = string
  default     = "kind-config-service"
}

variable "namespace" {
  description = "Namespace to provision the config service and its database into."
  type        = string
  default     = "config-service"
}

variable "db_name" {
  description = "PostgreSQL database name."
  type        = string
  default     = "config"
}

variable "db_user" {
  description = "PostgreSQL user."
  type        = string
  default     = "config"
}

variable "db_password" {
  description = "PostgreSQL password. Leave empty to auto-generate (recommended for local)."
  type        = string
  sensitive   = true
  default     = ""
}

variable "postgres_image" {
  description = "PostgreSQL container image."
  type        = string
  default     = "postgres:16-alpine"
}

variable "postgres_storage" {
  description = "PersistentVolumeClaim size for PostgreSQL."
  type        = string
  default     = "1Gi"
}
