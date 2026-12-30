# Look a budget up by its name, for its ID and for where its current period stands.
data "costnative_budget" "platform" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Platform"
}

output "platform_budget_id" {
  value = data.costnative_budget.platform.id
}

# The spend so far in percent of the period's amount. Null when the token does not hold viewCosts.
output "platform_budget_percent_used" {
  value = data.costnative_budget.platform.used_percent
}
