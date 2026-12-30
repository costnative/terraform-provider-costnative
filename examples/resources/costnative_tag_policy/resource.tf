resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

# The tag keys the production workspace's cost must carry. Rules add up: a cost row must carry the
# required keys of every rule that applies to it. Costnative measures cost against the policy and
# changes nothing in the cloud. A workspace has one policy, so manage it from one resource only.
resource "costnative_tag_policy" "production" {
  workspace_id = costnative_workspace.production.id

  rules = [
    # Every provider and every account.
    { required_tag_keys = ["team"] },

    # Two AWS accounts also need an environment, one of three, and a cost center of any value.
    {
      provider_key       = "aws"
      account_ids        = ["123456789012", "210987654321"]
      required_tag_keys  = ["env", "cost-center"]
      allowed_tag_values = { env = ["prod", "staging", "dev"] }
    },
  ]
}

# Saving the first rules creates a cost report of the cost that breaks a rule, by account.
output "untagged_cost_report_id" {
  value = costnative_tag_policy.production.cost_report_id
}
