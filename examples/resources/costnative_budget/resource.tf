# The same amount every month from the start date; interval_count and interval_unit default to
# one month.
resource "costnative_budget" "monthly" {
  name       = "Monthly Cloud Budget"
  amount     = "10000"
  currency   = "EUR"
  start_date = "2026-01-01"

  # The cost the budget counts: billed, effective (the default), list or contracted. Its spend,
  # forecast and thresholds all count it. A budget over a saved cost report counts its report's.
  cost_basis = "billed"

  # Alert thresholds, as percentages of the current period's amount: the actual ones, held against
  # the spend so far, lowest first, then the forecast ones, which notify once a period when the
  # forecast for the period's end reaches them. Changing them updates the budget in place.
  #
  # Each threshold sends to its own channels: here the team's Slack hears 50%, finance's email 100%.
  # One that names none sends only the in-product notification.
  alerts = [
    { threshold_percent = 50, channel_ids = ["app_AAAAAAAAAAAAAAAAAAAAAA"] },
    { threshold_percent = 80 },
    { threshold_percent = 100, channel_ids = ["app_BBBBBBBBBBBBBBBBBBBBBB"] },
    { threshold_percent = 100, basis = "forecast" },
  ]

  # On Monday morning each of the channels also hears where the budget stands, in one message with
  # the other budgets that name it.
  send_weekly_summary = true
}

resource "costnative_segment" "platform" {
  name        = "Platform"
  product     = "Core API"
  cost_center = "CC-1001"
}

# A budget that tracks one allocation segment's cost, a quarter at a time, with an amount for each
# quarter. After the last one, the last amount carries on.
resource "costnative_budget" "platform" {
  name           = "Platform quarterly"
  currency       = "EUR"
  start_date     = "2026-01-01"
  interval_count = 3
  interval_unit  = "month"
  segment_id     = costnative_segment.platform.id

  periods = [
    { start_date = "2026-01-01", amount = "25000" },
    { start_date = "2026-04-01", amount = "27500" },
  ]
}

resource "costnative_cost_report" "production_compute" {
  name   = "Production compute"
  filter = "costs.service = 'Amazon Elastic Compute Cloud'"
}

# A budget that counts what one saved cost report counts: its filter, virtual tags and money
# settings. A report carries at most one cost budget and one usage budget.
resource "costnative_budget" "production_compute" {
  name           = "Production compute"
  amount         = "8000"
  currency       = "EUR"
  cost_report_id = costnative_cost_report.production_compute.id
}

resource "costnative_cost_report" "ai_spend" {
  name = "AI spend"
}

# A usage budget counts one usage unit on a saved cost report's rows instead of money: five million
# tokens a month. Its amounts are quantities in usage_unit; currency is still required, and nothing
# the budget counts is in it.
resource "costnative_budget" "ai_tokens" {
  name           = "AI tokens"
  measure        = "usage"
  usage_unit     = "Tokens"
  amount         = "5000000"
  currency       = "EUR"
  cost_report_id = costnative_cost_report.ai_spend.id
}

resource "costnative_team" "payments" {
  name = "Payments"
}

# A budget split by service into lines, each with its own amount, owning team and channels.
# "Everything else" is each month's amount minus its lines, so no cost of the workspace escapes it.
# With is_open_ended false the budget ends after its last stored period.
resource "costnative_budget" "by_service" {
  name          = "Cloud by service"
  amount        = "20000"
  currency      = "EUR"
  start_date    = "2026-01-01"
  is_open_ended = false

  split_by = { dimension = "serviceName" }
  lines = {
    "Amazon Elastic Compute Cloud" = {
      amount      = "9000"
      team_id     = costnative_team.payments.id
      channel_ids = ["app_AAAAAAAAAAAAAAAAAAAAAA"]
    }
    "Amazon Relational Database Service" = { amount = "4000" }
  }
}
