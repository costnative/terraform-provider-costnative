# Look a saved filter up by its name, for its ID and its filter.
data "costnative_saved_filter" "eu" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "EU regions"
}

output "eu_filter" {
  value = data.costnative_saved_filter.eu.filter
}
