data "costnative_workspaces" "all" {}

output "workspace_names" {
  value = [for ws in data.costnative_workspaces.all.workspaces : ws.name]
}

# Lookup single workspace by name
data "costnative_workspace" "prod" {
  name = "Production"
}

output "prod_workspace_id" {
  value = data.costnative_workspace.prod.id
}
