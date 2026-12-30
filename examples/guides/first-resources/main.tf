resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "EUR"
}

resource "costnative_cost_report" "by_service" {
  workspace_id = costnative_workspace.production.id
  name         = "Monthly cost by service"
  date_range   = "thisMonth"
  granularity  = "day"
  group_by     = [{ dimension = "serviceName" }]
}

resource "costnative_budget" "monthly" {
  workspace_id = costnative_workspace.production.id
  name         = "Monthly cloud budget"
  amount       = "10000"
  currency     = "EUR"
  start_date   = "2026-01-01"

  alerts = [
    { threshold_percent = 80 },
    { threshold_percent = 100 },
  ]
}
