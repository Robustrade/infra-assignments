output "cluster_name" {
  description = "Name of the k3d cluster created."
  value       = var.cluster_name
}

output "kube_context" {
  description = "kubeconfig context k3d registers for this cluster (k3d always names it k3d-<cluster_name>)."
  value       = "k3d-${var.cluster_name}"

  depends_on = [null_resource.cluster]
}
