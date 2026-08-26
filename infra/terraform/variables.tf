variable "namespace" {
  description = "Namespace for the config service"
  type        = string
  default     = "config-service"
}

variable "postgres_user" {
  description = "Postgres username"
  type        = string
  default     = "user"
}

variable "postgres_password" {
  description = "Postgres password"
  type        = string
  default     = "password"
  sensitive   = true
}

variable "postgres_db" {
  description = "Postgres database name"
  type        = string
  default     = "configdb"
}
