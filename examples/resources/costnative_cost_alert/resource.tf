# A connection's daily cost up by 1,000 on the day before, told to a notification channel
resource "costnative_cost_alert" "daily_rise" {
  name      = "Daily cost up by 1,000"
  type      = "cost"
  threshold = { amount = "1000" }

  condition = {
    rolling_days    = 1
    comparison_mode = "shiftDays"
    shift_days      = 1
    direction       = "increases"
    measure         = "cost"
  }

  connection_ids = ["prv_0000000000000000000001"]
  channel_ids    = ["app_0000000000000000000001"]
}

# A team's daily contracted cost, which holds steady when a commitment discount moves
resource "costnative_cost_alert" "team_contracted" {
  name       = "Platform team contracted spend"
  type       = "cost"
  threshold  = { amount = "500" }
  filter     = "tags->>'team' = 'platform'"
  cost_basis = "contracted"

  condition = {
    rolling_days    = 1
    comparison_mode = "none"
    direction       = "increases"
    measure         = "cost"
  }
}

# The week so far 20% over the same days of the week before, narrowed by a filter, evaluated every
# 6 hours (paused)
resource "costnative_cost_alert" "ec2_growth" {
  name                        = "EC2 week-over-week growth"
  type                        = "cost"
  threshold                   = { percent = 20 }
  filter                      = "costs.service = 'Amazon Elastic Compute Cloud'"
  evaluation_interval_minutes = 360
  is_enabled                  = false

  condition = {
    period_to_date  = "week"
    comparison_mode = "previousPeriod"
    direction       = "increases"
    measure         = "cost"
  }
}

# The last 30 days against as many days up to the same day of the month before, whose message lists
# the top regions and the services that rose most. A rise under 50 stays quiet.
resource "costnative_cost_alert" "growth_with_breakdowns" {
  name       = "Month-over-month growth, broken down"
  type       = "cost"
  threshold  = { percent = 15 }
  min_amount = "50"

  condition = {
    rolling_days    = 30
    comparison_mode = "sameDayLastMonth"
    direction       = "increases"
    measure         = "cost"
  }

  blocks = [
    { type = "topGroups", limit = 5, group_by = [{ dimension = "region" }] },
    { type = "changes", group_by = [{ dimension = "serviceName" }], direction = "increases" },
  ]
}

# Any service up 20% over a rolling 7 days against the 7 days before, each service alone
resource "costnative_cost_alert" "any_service_up" {
  name      = "Any service up 20% week over week"
  type      = "cost"
  threshold = { percent = 20 }
  severity  = "critical"

  condition = {
    rolling_days    = 7
    comparison_mode = "shiftDays"
    shift_days      = 7
    direction       = "increases"
    measure         = "cost"
  }

  group_by = [{
    dimension = "serviceName"
  }]
}

# Each team's daily cost against its own usual day, telling every team that stands out
resource "costnative_cost_alert" "team_stands_out" {
  name      = "A team standing out"
  type      = "anomaly"
  threshold = { amount = "0" }

  group_by = [{
    dimension = "tag"
    key       = "team"
  }]
}

# Fires on the third day in a row above 500, so one unusual day tells nobody
resource "costnative_cost_alert" "three_days_over" {
  name             = "Three days above 500"
  type             = "cost"
  threshold        = { amount = "500" }
  consecutive_days = 3

  condition = {
    rolling_days    = 1
    comparison_mode = "none"
    direction       = "increases"
    measure         = "cost"
  }
}

# Each AI key's cost against its own usual day, checked during the day while the cost still arrives
resource "costnative_cost_alert" "ai_key_stands_out" {
  name                   = "An AI key standing out today"
  type                   = "anomaly"
  threshold              = { amount = "0" }
  include_unsettled_days = true

  # Also tells the channels once the key is back to its usual cost
  notify_on_recovery = true

  # One line for everyone who reads the message
  message_note = "Rotate the key first, then ask Platform"

  filter = "costs.category = 'AI and Machine Learning'"

  group_by = [{
    dimension = "resourceName"
  }]
}

# A new account or project, one with no cost in the 30 days before, once a day of it reaches 10
resource "costnative_cost_alert" "new_account" {
  name           = "A new account"
  type           = "anomaly"
  threshold      = { amount = "10" }
  new_value_days = 30

  group_by = [{
    dimension = "subAccount"
  }]
}

# Cost per 1,000 requests in the EU over the last seven settled days, above 0.002
resource "costnative_cost_alert" "cost_per_request" {
  name      = "Cost per 1,000 EU requests"
  type      = "cost"
  threshold = { amount = "0.002" }

  condition = {
    rolling_days    = 7
    comparison_mode = "none"
    direction       = "increases"
    measure         = "unitCost"
  }

  unit_cost = {
    business_metric_id = "bmt_0000000000000000000001"
    label_filter       = [{ key = "region", values = ["eu"] }]
    scale              = 1000
  }
}

# The gross margin over the last 30 days down by 5 percentage points on the 30 days before
resource "costnative_cost_alert" "margin_down" {
  name      = "Gross margin down"
  type      = "cost"
  threshold = { percentage_points = 5 }

  condition = {
    rolling_days    = 30
    comparison_mode = "shiftDays"
    shift_days      = 30
    direction       = "decreases"
    measure         = "grossMargin"
  }

  unit_cost = {
    business_metric_id = "bmt_0000000000000000000002"
  }
}

# The tokens used over the last 7 days up by 50% on the 7 days before, which credits keep out of the cost
resource "costnative_cost_alert" "tokens_up" {
  name      = "Token usage up"
  type      = "cost"
  threshold = { percent = 50 }

  condition = {
    rolling_days    = 7
    comparison_mode = "shiftDays"
    shift_days      = 7
    direction       = "increases"
    measure         = "usage"
    usage_unit      = "Tokens"
  }
}

# Less than 80% of the cost carries the tags the workspace's tag policy asks for
resource "costnative_cost_alert" "tag_coverage" {
  name      = "Tag coverage under 80%"
  type      = "tagCoverage"
  threshold = { percent = 80 }
}
