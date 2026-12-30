# This month for the leadership team
resource "costnative_dashboard" "executive" {
  name        = "Executive Overview"
  description = "This month's cost for the leadership review."
  tags        = ["finance", "leadership"]
  date_range  = "thisMonth"
  granularity = "day"
}

# Quarterly view, binned by week, every report widget compared with the quarter before and read
# in billed cost, and the widgets that opt in with use_dashboard_grouping broken down by team
resource "costnative_dashboard" "engineering" {
  name            = "Engineering Costs"
  date_range      = "lastQuarter"
  granularity     = "week"
  comparison_mode = "previousPeriod"
  cost_basis      = "billed"
  group_by        = [{ dimension = "tag", key = "team" }]
}

# Every widget on this dashboard reads its report over August, week by week
resource "costnative_dashboard" "august" {
  name        = "August Review"
  date_range  = "custom"
  start_date  = "2026-08-01"
  end_date    = "2026-08-31"
  granularity = "week"
}

# Every report widget on this dashboard is read through the production filter
resource "costnative_saved_filter" "production" {
  name   = "Production Only"
  filter = "tags->>'Environment' = 'production'"
}

resource "costnative_dashboard" "production" {
  name            = "Production Costs"
  saved_filter_id = costnative_saved_filter.production.id
}

# Every report widget on this dashboard reads only Ireland's cost, beside its report's own filter
resource "costnative_dashboard" "ireland" {
  name   = "Ireland"
  filter = "costs.region = 'eu-west-1'"
}
