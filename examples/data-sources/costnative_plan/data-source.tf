# The plan the account is on and the limits it carries.
data "costnative_plan" "current" {}

output "plan" {
  value = data.costnative_plan.current.plan_name
}

# Unset means unlimited, so compare with care.
output "connections_allowed" {
  value = data.costnative_plan.current.max_connections
}
