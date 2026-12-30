resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

resource "costnative_segment" "checkout_platform" {
  workspace_id = costnative_workspace.production.id

  name        = "Checkout"
  product     = "Checkout"
  cost_center = "CC-1001"
}

# Every EC2 cost row in Frankfurt belongs to the checkout segment. The filter is CQL text, or the
# cost filter's JSON document built with jsonencode, as costnative_cost_report takes it.
resource "costnative_allocation_rule" "checkout_compute" {
  workspace_id = costnative_workspace.production.id
  name         = "Checkout compute in Frankfurt"
  priority     = 10

  filter = "costs.service = 'Amazon Elastic Compute Cloud' AND costs.region = 'eu-central-1'"

  segment_id = costnative_segment.checkout_platform.id
}

# A lower-priority fallback: the rest of the cost in resource groups named checkout-*.
resource "costnative_allocation_rule" "checkout_by_resource_group" {
  workspace_id = costnative_workspace.production.id
  name         = "Checkout resource groups"
  priority     = 20

  filter = jsonencode([{ field = "resourceGroup", operator = "startsWith", values = ["checkout-"] }])

  segment_id = costnative_segment.checkout_platform.id
}
