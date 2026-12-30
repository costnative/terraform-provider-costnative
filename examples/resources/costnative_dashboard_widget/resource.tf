resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_dashboard" "engineering" {
  workspace_id = costnative_workspace.production.id
  name         = "Engineering Costs"
  group_by     = [{ dimension = "tag", key = "team" }]
}

resource "costnative_cost_report" "by_service" {
  workspace_id = costnative_workspace.production.id
  name         = "Spend by service"
}

# A widget shows exactly one of cost_report, budget, savings_view and text. This one draws a saved
# cost report as a chart, which is the default.
resource "costnative_dashboard_widget" "spend" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Spend by service"
  position     = { x = 0, y = 0, width = 8, height = 4 }

  cost_report = {
    cost_report_id = costnative_cost_report.by_service.id
    palette        = "muted"
    # No legend, the five largest services named and the rest folded into Other
    chart = { show_legend = false, limit = 5 }
    # Its own year by month beside a dashboard that shows the last 30 days
    range = { date_range = "last12Months", granularity = "month" }
  }
}

# The ten teams whose cost grew most, the rest folded into Other, beside the previous period's cost
resource "costnative_dashboard_widget" "growth" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Fastest growing teams"
  position     = { x = 0, y = 4, width = 8, height = 4 }

  cost_report = {
    cost_report_id = costnative_cost_report.by_service.id
    display        = "table"
    # Grouped by the dashboard's group_by in place of the report's
    use_dashboard_grouping = true

    table = {
      view               = "group"
      sort               = "change"
      limit              = 10
      show_previous_cost = true
      show_change        = true
    }
  }
}

# The average spend per day over the dashboard's window, as a KPI
resource "costnative_dashboard_widget" "daily" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Spend per day"
  position     = { x = 8, y = 4, width = 4, height = 2 }

  cost_report = {
    cost_report_id = costnative_cost_report.by_service.id
    display        = "kpi"
    kpi            = { figure = "average" }
  }
}

# What rose and fell against the month before, by service and then account, from 50 a movement
resource "costnative_dashboard_widget" "movers" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "What changed"
  position     = { x = 0, y = 12, width = 12, height = 5 }

  cost_report = {
    cost_report_id = costnative_cost_report.by_service.id
    display        = "changes"
    range          = { date_range = "lastMonth", comparison_mode = "previousPeriod" }

    changes = {
      group_by   = [{ dimension = "serviceName" }, { dimension = "subAccount" }]
      limit      = 5
      min_amount = "50"
    }
  }
}

# Words beside the numbers, rendered as markdown emphasis without HTML
resource "costnative_dashboard_widget" "notes" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Notes"
  position     = { x = 8, y = 0, width = 4, height = 4 }
  text         = { content = "Compute is *up* after the migration. Storage should fall next month." }
}

resource "costnative_budget" "cloud" {
  workspace_id = costnative_workspace.production.id
  name         = "Cloud budget"
  amount       = "10000"
  currency     = "USD"
  start_date   = "2026-01-01"
}

# A budget's standing this period: its spend against its amount and where it lands at this pace
resource "costnative_dashboard_widget" "budget" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Cloud budget"
  position     = { x = 8, y = 6, width = 4, height = 4 }
  budget       = { budget_id = costnative_budget.cloud.id }
}

resource "costnative_savings_view" "team" {
  workspace_id = costnative_workspace.production.id
  name         = "Team savings"
  stage        = "toReview"
}

# A savings view of the savings queue: its largest savings findings, or their total with display = "kpi"
resource "costnative_dashboard_widget" "savings" {
  dashboard_id = costnative_dashboard.engineering.id
  title        = "Team savings"
  position     = { x = 0, y = 8, width = 8, height = 4 }
  savings_view = { savings_view_id = costnative_savings_view.team.id }
}
