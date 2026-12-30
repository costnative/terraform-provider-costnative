resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_team" "checkout" {
  name = "Checkout"
}

# A segment is what an allocation rule gives cost to: a team or a name, a product and a cost center.
# The matching lives on ordered allocation rules, not here.
resource "costnative_segment" "checkout" {
  workspace_id = costnative_workspace.production.id
  team_id      = costnative_team.checkout.id
  product      = "Checkout"
  cost_center  = "CC-1001"
}

# Owned by a name, for a team that is not in Costnative
resource "costnative_segment" "data_platform" {
  workspace_id = costnative_workspace.production.id
  name         = "Data Platform"
  product      = "Ingestion"
  cost_center  = "CC-1002"

  # An anomaly whose increase is mostly this segment's also goes to these channels.
  anomaly_channel_ids = ["app_0000000000000000000001"]
}
