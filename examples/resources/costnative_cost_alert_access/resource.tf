variable "finops_lead_user_id" {
  type        = string
  description = "User ID (usr_) of the member who manages the alert."
}

resource "costnative_cost_alert" "daily_spend" {
  name      = "Daily spend"
  type      = "cost"
  threshold = { amount = "500" }

  condition = {
    rolling_days    = 1
    comparison_mode = "none"
    direction       = "increases"
    measure         = "cost"
  }
}

# Only the FinOps lead and the organization's owners see and change the alert
resource "costnative_cost_alert_access" "daily_spend" {
  cost_alert_id = costnative_cost_alert.daily_spend.id

  grants = [
    {
      principal_type = "user"
      principal_id   = var.finops_lead_user_id
      access_level   = "canManage"
    },
  ]
}
