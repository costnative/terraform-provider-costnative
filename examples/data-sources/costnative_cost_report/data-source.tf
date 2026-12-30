# Look a saved cost report up by its name, to budget against it.
data "costnative_cost_report" "platform" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Platform spend"
}

resource "costnative_budget" "platform" {
  workspace_id   = data.costnative_cost_report.platform.workspace_id
  name           = "Platform"
  amount         = 10000
  currency       = "EUR"
  cost_report_id = data.costnative_cost_report.platform.id
}
