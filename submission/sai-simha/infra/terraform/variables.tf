variable "cluster_name" {
  description = "Name of the Kind cluster"
  type        = string
  default     = "config-service"
}

variable "namespace" {
  description = "Kubernetes namespace for the config service"
  type        = string
  default     = "config-service"
}

variable "db_user" {
  description = "PostgreSQL username"
  type        = string
  default     = "configuser"
}

variable "db_password" {
  description = "PostgreSQL password (supply via -var or TF_VAR_db_password)"
  type        = string
  sensitive   = true
}

variable "db_name" {
  description = "PostgreSQL database name"
  type        = string
  default     = "configdb"
}

variable "app_port" {
  description = "Application listen port"
  type        = string
  default     = "8080"
}

variable "log_level" {
  description = "Application log level"
  type        = string
  default     = "INFO"
}

variable "image_name" {
  description = "Docker image name for the config service"
  type        = string
  default     = "config-service"
}

variable "image_tag" {
  description = "Docker image tag for the config service"
  type        = string
  default     = "dev"
}
