resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

# A business metric, whose daily values are imported by CSV in the console or through the API.
# A count of customers is averaged over a month rather than summed, and a weekly count is carried
# forward onto the days between.
resource "costnative_business_metric" "customers" {
  workspace_id  = costnative_workspace.production.id
  name          = "Active customers"
  unit          = "customer"
  label_columns = ["region"]
  roll_up       = "average"
  gap_fill      = "carryForward"
}

# A report charting cost per customer beside its cost
resource "costnative_cost_report" "cost_per_customer" {
  workspace_id = costnative_workspace.production.id
  name         = "Cost per customer"
  unit_cost    = { business_metric_id = costnative_business_metric.customers.id }
}
