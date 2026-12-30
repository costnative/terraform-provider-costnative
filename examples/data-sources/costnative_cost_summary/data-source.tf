# September against the 30 days before it.
data "costnative_cost_summary" "september" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}

output "total_cost" {
  value = data.costnative_cost_summary.september.total_cost
}

output "change_percent" {
  value = data.costnative_cost_summary.september.change_percent
}

# Summary for one workspace rather than the provider's default.
data "costnative_workspace" "prod" {
  name = "Production"
}

data "costnative_cost_summary" "production" {
  workspace_id = data.costnative_workspace.prod.id
  start_date   = "2026-09-01"
  end_date     = "2026-09-30"
}

output "production_effective" {
  value = data.costnative_cost_summary.production.total_effective_cost
}
