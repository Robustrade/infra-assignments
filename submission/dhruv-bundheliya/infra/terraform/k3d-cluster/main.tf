resource "null_resource" "dependencies" {
  triggers = {
    k3d_version = var.k3d_version
  }

  provisioner "local-exec" {
    interpreter = ["bash", "-c"]
    command     = "${path.module}/scripts/bootstrap.sh"

    environment = {
      K3D_VERSION = var.k3d_version
    }
  }
}

resource "null_resource" "cluster" {
  depends_on = [null_resource.dependencies]

  triggers = {
    cluster_name  = var.cluster_name
    server_count  = var.server_count
    agent_count   = var.agent_count
    port_mappings = join(",", var.port_mappings)
  }

  provisioner "local-exec" {
    interpreter = ["bash", "-c"]
    command     = "${path.module}/scripts/create-cluster.sh"

    environment = {
      CLUSTER_NAME  = var.cluster_name
      SERVER_COUNT  = var.server_count
      AGENT_COUNT   = var.agent_count
      PORT_MAPPINGS = join(",", var.port_mappings)
    }
  }

  provisioner "local-exec" {
    when        = destroy
    interpreter = ["bash", "-c"]
    command     = "k3d cluster delete ${self.triggers.cluster_name}"
  }
}
