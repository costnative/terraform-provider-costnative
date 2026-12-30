# Rightsizing savings findings waiting for review that save at least 100 a month, in the provider's
# workspace.
resource "costnative_savings_view" "rightsizing" {
  name               = "Rightsizing over 100"
  stage              = "toReview"
  types              = ["rightsizing"]
  min_monthly_saving = "100"
}

# Savings findings one connection's provider generated, while they are being worked on.
resource "costnative_savings_view" "aws_in_progress" {
  workspace_id   = "wsp_0000000000000000000001"
  name           = "AWS in progress"
  stage          = "inProgress"
  sources        = ["awsCostOptimizationHub", "awsCostExplorer"]
  connection_ids = ["prv_0000000000000000000001"]
}

# Savings findings found in the last 30 days about two AWS accounts in Frankfurt. The accounts are the
# provider's own, as a savings finding names them, not the connection.
resource "costnative_savings_view" "recent_frankfurt" {
  name              = "New in Frankfurt"
  stage             = "toReview"
  account_ids       = ["123456789012", "210987654321"]
  regions           = ["eu-central-1"]
  found_within_days = 30
}

# What nobody owns yet: savings findings with neither an assigned owner nor a segment.
resource "costnative_savings_view" "without_owner" {
  name          = "Without an owner"
  stage         = "toReview"
  without_owner = true
}

# What is quick to do: savings findings of low effort that save at least 50 a month.
resource "costnative_savings_view" "quick_wins" {
  name               = "Quick wins"
  stage              = "toReview"
  efforts            = ["low"]
  min_monthly_saving = "50"
}
