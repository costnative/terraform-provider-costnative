# Savings findings to review in the provider's workspace estimated to save at least 100 a month, largest
# first.
data "costnative_savings_findings" "to_review" {
  stages             = ["toReview"]
  min_monthly_saving = "100"
  sort               = "largestSaving"
}

output "largest_savings_finding" {
  value = try(data.costnative_savings_findings.to_review.savings_findings[0].title, null)
}

# Rightsizing savings findings one connection's provider generated, in another workspace.
data "costnative_savings_findings" "rightsizing" {
  workspace_id   = "wsp_0000000000000000000001"
  types          = ["rightsizing"]
  connection_ids = ["prv_0000000000000000000001"]
}

output "rightsizing_monthly_savings" {
  value = [for item in data.costnative_savings_findings.rightsizing.savings_findings : "${item.estimated_monthly_saving} ${item.currency}"]
}

# What was found in the last 30 days in two regions of one AWS account.
data "costnative_savings_findings" "recent" {
  account_ids       = ["111122223333"]
  regions           = ["eu-central-1", "eu-west-1"]
  found_within_days = 30
}

output "recent_savings_findings" {
  value = [for item in data.costnative_savings_findings.recent.savings_findings : "${item.region}: ${item.title}"]
}
