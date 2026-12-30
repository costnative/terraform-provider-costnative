resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_folder" "reports" {
  workspace_id = costnative_workspace.production.id
  name         = "Reports"
}

# A saved cost report: one window, up to four dimensions, one filter, and which cost it counts.
resource "costnative_cost_report" "monthly_by_service" {
  workspace_id = costnative_workspace.production.id
  name         = "Monthly cost by service"

  date_range  = "thisMonth"
  granularity = "day"

  # Service, then the team tag within each service. `group_by = []` saves a single total.
  group_by = [
    { dimension = "serviceName" },
    { dimension = "tag", key = "team" },
  ]

  cost_basis      = "effective"
  include_credits = false
  show_estimates  = true
  include_refunds = true
  include_tax     = true

  comparison = { mode = "previousPeriod" }
}

# Each service as a category, this month's bar beside last month's: the group axis sets the
# report's own grouping along the chart, for a bar or stacked bar chart in any granularity
# but cumulative.
resource "costnative_cost_report" "services_side_by_side" {
  workspace_id = costnative_workspace.production.id
  name         = "This month against last, by service"

  date_range  = "thisMonth"
  granularity = "month"
  chart       = { type = "bar", axis = "group" }
  group_by    = [{ dimension = "serviceName" }]
  comparison  = { mode = "previousPeriod" }
}

# Each service's share of each day's cost, every day's bar filling to 100%.
resource "costnative_cost_report" "service_shares" {
  workspace_id = costnative_workspace.production.id
  name         = "Share of each day, by service"

  date_range = "last30Days"
  chart      = { values = "percentOfTotal" }
  group_by   = [{ dimension = "serviceName" }]
}

# The filter travels as the same JSON document the app puts in its URL, so a report saved here and
# one saved in the app are the same definition.
resource "costnative_cost_report" "q4_eu_compute" {
  workspace_id = costnative_workspace.production.id
  name         = "Q4 EU compute"
  folder_id    = costnative_folder.reports.id

  date_range  = "custom"
  start_date  = "2026-10-01"
  end_date    = "2026-12-31"
  granularity = "month"
  group_by    = [{ dimension = "region" }]

  filter = jsonencode([
    {
      field    = "serviceName"
      operator = "in"
      values   = ["Amazon Elastic Compute Cloud", "Amazon Relational Database Service"]
    },
    {
      field    = "region"
      operator = "startsWith"
      values   = ["eu-"]
    }
  ])
}

# The same kind of filter written as CQL, which also reaches what the JSON list cannot say: OR.
# The API stores it as JSON; the provider keeps this text while it means what is stored.
resource "costnative_cost_report" "eu_compute_or_storage" {
  workspace_id = costnative_workspace.production.id
  name         = "EU compute, or any storage"

  date_range = "last30Days"
  group_by   = [{ dimension = "serviceName" }]

  filter = "(costs.service IN ('Amazon Elastic Compute Cloud', 'Amazon Relational Database Service') AND costs.region LIKE 'eu-%') OR costs.service = 'Amazon Simple Storage Service'"
}

# What every team costs in one report: each segment's row holds its share of the shared segments.
resource "costnative_cost_report" "teams" {
  workspace_id = costnative_workspace.production.id
  name         = "Cost by team"

  date_range          = "lastMonth"
  group_by            = [{ dimension = "segment" }]
  shared_cost_display = "split"
}

# A segment's cost: what the allocation rules assign to it directly, plus its share of the
# shared segments. Name segments by id, with = or IN, in one condition outside any OR.
resource "costnative_segment" "checkout" {
  workspace_id = costnative_workspace.production.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
}

resource "costnative_cost_report" "checkout_team" {
  workspace_id = costnative_workspace.production.id
  name         = "Checkout team"

  date_range = "lastMonth"
  group_by   = [{ dimension = "serviceName" }]

  filter = "costs.segment = '${costnative_segment.checkout.id}'"
}

# What a customer costs, per thousand customers and within a target band, with the days on which the
# total moved to a new level marked.
resource "costnative_business_metric" "customers" {
  workspace_id = costnative_workspace.production.id
  name         = "Active customers"
  unit         = "customer"

  # A month counts its average day. Summed, every customer would count once for each day.
  roll_up = "average"
}

resource "costnative_cost_report" "cost_per_customer" {
  workspace_id = costnative_workspace.production.id
  name         = "Cost per thousand customers"

  unit_cost = {
    business_metric_id = costnative_business_metric.customers.id
    scale              = 1000
    target_max         = "250"
  }
  change_points = { ignore_weekends = true }
}

# The change from the month before in percent, over the report's own cost (A) and a series (B) that
# reads the same cost one month back.
resource "costnative_cost_report" "monthly_growth" {
  workspace_id = costnative_workspace.production.id
  name         = "Growth by month"

  date_range  = "last12Months"
  granularity = "month"
  group_by    = []
  series      = [{ letter = "B", type = "cost", shift_bins = 1 }]
  formula     = "(A - B) / B * 100"
}
