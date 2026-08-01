variable "cluster_name" {
  description = "Name of the k3d cluster to create."
  type        = string
  default     = "config-service"
}

variable "k3d_version" {
  description = "k3d CLI version to install (git tag from k3d-io/k3d releases, e.g. v5.9.0)."
  type        = string
  default     = "v5.9.0"
}

variable "server_count" {
  description = "Number of k3s server (control-plane) nodes."
  type        = number
  default     = 1
}

variable "agent_count" {
  description = "Number of k3s agent (worker) nodes."
  type        = number
  default     = 0
}

variable "port_mappings" {
  description = "Host:container port mappings passed to k3d as repeated --port flags (e.g. [\"8080:80@loadbalancer\"])."
  type        = list(string)
  default     = []
}
