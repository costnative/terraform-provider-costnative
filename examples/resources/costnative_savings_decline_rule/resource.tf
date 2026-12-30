# Every open and future savings finding of one recommendation in one AWS account, declined for a reason
# the team stated once. The type is a savings finding's recommendation_type.
resource "costnative_savings_decline_rule" "instances" {
  source              = "awsCostOptimizationHub"
  recommendation_type = "Rightsize/Ec2Instance"
  account_id          = "123456789012"
  reason              = "The database team resizes these itself"
}

# One Azure Advisor recommendation, which Azure names by an ID, in every subscription of a workspace, until the
# migration is over. This one is "Right-size or shutdown underutilized virtual machines".
resource "costnative_savings_decline_rule" "until_migration" {
  workspace_id        = "wsp_0000000000000000000001"
  source              = "azureAdvisor"
  recommendation_type = "e10b1381-5f0a-47ff-8c7b-37bd13d7c974"
  reason              = "These machines move to Kubernetes by the end of the year"
  end_date            = "2099-12-31"
}
