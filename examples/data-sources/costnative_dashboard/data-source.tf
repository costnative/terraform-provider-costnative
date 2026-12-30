# Look a dashboard up by its name, for its ID.
data "costnative_dashboard" "finance" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Finance"
}

output "finance_dashboard_id" {
  value = data.costnative_dashboard.finance.id
}
