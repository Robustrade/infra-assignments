variable "kubeconfig_path" {
  description = "Path to the local kubeconfig file."
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "Kubeconfig context pointing at the local kind cluster."
  type        = string
  default     = "kind-config-service"
}

variable "namespace" {
  description = "Kubernetes namespace for all config-service resources."
  type        = string
  default     = "config-service"
}

variable "postgres_image" {
  description = "Postgres image used for the local database."
  type        = string
  default     = "postgres:16-alpine"
}

variable "db_name" {
  type    = string
  default = "configservice"
}

variable "db_user" {
  type    = string
  default = "config_service_app"
}

variable "app_image_repository" {
  type    = string
  default = "config-service"
}

variable "app_image_tag" {
  type    = string
  default = "local"
}

variable "app_replica_count" {
  type    = number
  default = 2
}
