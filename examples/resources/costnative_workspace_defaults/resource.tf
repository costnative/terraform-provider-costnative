resource "costnative_workspace" "production" {
  name      = "Production"
  currency  = "EUR"
  time_zone = "Europe/Berlin"
}

# The dashboard Costnative marks as the workspace's default, and the saved filter a new cost report opens
# with.
resource "costnative_dashboard" "overview" {
  workspace_id = costnative_workspace.production.id
  name         = "Overview"
}

resource "costnative_saved_filter" "without_sandboxes" {
  workspace_id = costnative_workspace.production.id
  name         = "Without sandboxes"
  filter       = "tags->>'Environment' <> 'sandbox'"
}

resource "costnative_workspace_defaults" "production" {
  workspace_id         = costnative_workspace.production.id
  default_dashboard_id = costnative_dashboard.overview.id

  report_defaults = {
    saved_filter_id = costnative_saved_filter.without_sandboxes.id
  }
}
