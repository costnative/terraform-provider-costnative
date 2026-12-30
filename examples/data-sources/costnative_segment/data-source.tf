# Look a segment up by its name, for its ID.
data "costnative_segment" "cluster" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Cluster"
}

output "cluster_segment_id" {
  value = data.costnative_segment.cluster.id
}
