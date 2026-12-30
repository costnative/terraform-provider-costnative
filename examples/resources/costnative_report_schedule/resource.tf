resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_cost_report" "monthly" {
  workspace_id = costnative_workspace.production.id
  name         = "Monthly spend"
}

resource "costnative_dashboard" "overview" {
  workspace_id = costnative_workspace.production.id
  name         = "Cloud overview"
  date_range   = "thisMonth"
}

resource "costnative_notification_channel" "finance" {
  name  = "Finance"
  email = { recipients = ["finance@example.com"] }
}

# Weekly, at 8 o'clock Berlin time
resource "costnative_report_schedule" "weekly" {
  workspace_id   = costnative_workspace.production.id
  cost_report_id = costnative_cost_report.monthly.id
  name           = "Weekly spend"
  frequency      = "weekly"
  delivery_hour  = 8
  time_zone      = "Europe/Berlin"
  channel_ids    = [costnative_notification_channel.finance.id]
}

# The first Monday of each month, opening with the figures, then what rose by service and account
resource "costnative_report_schedule" "monthly_review" {
  workspace_id   = costnative_workspace.production.id
  cost_report_id = costnative_cost_report.monthly.id
  name           = "Monthly review"
  frequency      = "monthly"
  day_of_week    = "monday"
  week_of_month  = "first"
  channel_ids    = [costnative_notification_channel.finance.id]

  blocks = [
    { type = "summary" },
    {
      type       = "changes"
      group_by   = [{ dimension = "serviceName" }, { dimension = "subAccount" }]
      min_amount = "100"
      direction  = "increases"
    },
    { type = "text", text = "Questions about {report}? Reply to this message." },
  ]
}

# Every Monday, the open savings findings of a savings view from the Savings page
resource "costnative_report_schedule" "savings" {
  workspace_id   = costnative_workspace.production.id
  cost_report_id = costnative_cost_report.monthly.id
  name           = "Top savings"
  frequency      = "weekly"
  channel_ids    = [costnative_notification_channel.finance.id]

  blocks = [
    { type = "savings", savings_view_id = "svw_0000000000000000000001" },
  ]
}

# Every weekday: each widget's figure and a link to the dashboard
resource "costnative_report_schedule" "dashboard" {
  workspace_id = costnative_workspace.production.id
  dashboard_id = costnative_dashboard.overview.id
  name         = "Daily overview"
  frequency    = "weekdays"
  channel_ids  = [costnative_notification_channel.finance.id]
}
