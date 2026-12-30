resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_cost_report" "contractors" {
  workspace_id = costnative_workspace.production.id
  name         = "Contractor spend"
  date_range   = "last30Days"
}

# The whole organization may view the report, and only its owners change it
resource "costnative_cost_report_access" "contractors" {
  cost_report_id = costnative_cost_report.contractors.id

  grants = [
    {
      principal_type = "organization"
      access_level   = "canView"
    },
  ]
}
