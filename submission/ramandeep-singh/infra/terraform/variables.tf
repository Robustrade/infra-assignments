variable "namespace" {
  description = "Kubernetes namespace for the config service"
  type        = string
  default     = "config-service"
}

variable "cluster_name" {
  description = "Name of the Kind cluster"
  type        = string
  default     = "config-service"
}

variable "kubeconfig_path" {
  description = "Absolute path to the kubeconfig file"
  type        = string
  default     = "~/.kube/config"
}

variable "kubeconfig_context" {
  description = "Kubernetes context to use (defaults to kind-<cluster_name> if empty)"
  type        = string
  default     = ""
}
