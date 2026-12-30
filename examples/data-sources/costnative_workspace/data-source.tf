# Lookup workspace by name
data "costnative_workspace" "production" {
  name = "Production"
}

# Use in other resources
resource "costnative_budget" "prod_budget" {
  workspace_id = data.costnative_workspace.production.id
  name         = "Production Budget"
  amount       = "50000"
  currency     = data.costnative_workspace.production.currency
}

output "workspace_currency" {
  value = data.costnative_workspace.production.currency
}
