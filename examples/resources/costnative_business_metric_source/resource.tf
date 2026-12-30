resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_business_metric" "api_calls" {
  workspace_id  = costnative_workspace.production.id
  name          = "API calls"
  unit          = "call"
  label_columns = ["customer"]
}

# Fill the metric from a Metronome billable metric's daily usage, split by Metronome customer. The
# metric then takes no CSV import, and destroying the source keeps the values read so far.
resource "costnative_business_metric_source" "api_calls" {
  business_metric_id = costnative_business_metric.api_calls.id
  connection_id      = "prv_0000000000000000000001"
  query = jsonencode({
    metronome = {
      type             = "usage"
      billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9"
      groupBy          = ["customer"]
    }
  })
}

resource "costnative_business_metric" "ai_tokens" {
  workspace_id  = costnative_workspace.production.id
  name          = "AI tokens by team"
  unit          = "token"
  label_columns = ["team", "ai:model"]
}

# Without connection_id, the source counts the tokens the workspace's own AI tools report, here by team
# and model.
resource "costnative_business_metric_source" "ai_tokens" {
  business_metric_id = costnative_business_metric.ai_tokens.id
  query = jsonencode({
    aiUsage = {
      metric  = "ai.tokens"
      groupBy = ["team", "ai:model"]
    }
  })
}
