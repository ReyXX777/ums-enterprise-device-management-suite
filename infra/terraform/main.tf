terraform { required_providers { kubernetes = { source = "hashicorp/kubernetes" } } }
variable "replicas" { default = 2 }
resource "kubernetes_deployment" "control_plane" {
  metadata { name = "ums-control-plane" }
  spec { replicas = var.replicas selector { match_labels = { app = "ums-control-plane" } } template { metadata { labels = { app = "ums-control-plane" } } spec { container { name = "control-plane" image = "ums/control-plane:latest" } } } }
}
