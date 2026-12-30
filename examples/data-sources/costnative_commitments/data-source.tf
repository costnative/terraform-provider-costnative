# Commitments held through the provider's workspace's connections that end soon.
data "costnative_commitments" "expiring" {
  statuses = ["expiring"]
}

output "expiring_commitments" {
  value = [for c in data.costnative_commitments.expiring.commitments : "${c.type} ${c.id} ends ${c.ends_at}"]
}

# Three-year AWS Savings Plans, with how much of each went unused.
data "costnative_commitments" "aws_savings_plans" {
  provider_keys = ["aws"]
  types         = ["savingsPlan"]
  term_years    = 3
}

output "savings_plan_utilization" {
  value = { for c in data.costnative_commitments.aws_savings_plans.commitments : c.id => c.utilization_percent }
}

# The databases reserved in two accounts, in either of two regions.
data "costnative_commitments" "databases" {
  service_names = ["Amazon Relational Database Service", "Amazon ElastiCache"]
  account_ids   = ["111122223333", "444455556666"]
  regions       = ["eu-central-1", "eu-west-1"]
}
