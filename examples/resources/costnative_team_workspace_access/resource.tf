resource "costnative_team" "platform" {
  name = "Platform"
}

resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_dashboard" "platform_costs" {
  workspace_id = costnative_workspace.production.id
  name         = "Platform costs"
}

# The platform team's members can view and change everything in the production workspace, and open
# on the platform costs dashboard after signing in unless they chose their own. Their new reports count effective cost
resource "costnative_team_workspace_access" "platform_production" {
  team_id              = costnative_team.platform.id
  workspace_id         = costnative_workspace.production.id
  access_level         = "canEdit"
  default_dashboard_id = costnative_dashboard.platform_costs.id
  report_defaults = {
    cost_basis = "effective"
  }
}
