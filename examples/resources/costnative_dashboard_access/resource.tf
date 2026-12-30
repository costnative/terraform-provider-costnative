resource "costnative_team" "finance" {
  name = "Finance"
}

resource "costnative_dashboard" "payroll" {
  name = "Payroll costs"
}

# Only the finance team and the organization's owners open the payroll dashboard, and the finance
# team may change it; everyone else in the workspace no longer sees it
resource "costnative_dashboard_access" "payroll" {
  dashboard_id = costnative_dashboard.payroll.id

  grants = [
    {
      principal_type = "team"
      principal_id   = costnative_team.finance.id
      access_level   = "canEdit"
    },
  ]
}
