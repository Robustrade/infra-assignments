# Inputs for the environment layer. Every value has a default that works against
# the Kind cluster created by `make cluster`, so `terraform apply` needs no
# arguments locally while still being retargetable for another cluster or a
# larger volume. There is deliberately no password variable: the credential is
# generated during apply and never supplied by hand.

variable "namespace" {
  description = "Kubernetes namespace that holds the config service and its database"
  type        = string
  default     = "config-service"
}

variable "kubeconfig_path" {
  description = "Path to the kubeconfig file used to reach the cluster"
  type        = string
  default     = "~/.kube/config"
}

variable "kube_context" {
  description = "Kubeconfig context to target, so an apply cannot hit an unintended cluster"
  type        = string
  default     = "kind-config-service"
}

variable "postgres_image" {
  description = "Container image used for the PostgreSQL StatefulSet"
  type        = string
  default     = "postgres:16-alpine"
}

variable "db_name" {
  description = "Name of the application database created on first boot"
  type        = string
  default     = "configs"
}

variable "db_user" {
  description = "Database role the application authenticates as"
  type        = string
  default     = "app"
}

variable "storage_size" {
  description = "Size of the persistent volume claim backing PostgreSQL"
  type        = string
  default     = "1Gi"
}
