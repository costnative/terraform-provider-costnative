# Look a business metric up by its name, for its ID.
data "costnative_business_metric" "requests" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Requests"
}

output "requests_metric_id" {
  value = data.costnative_business_metric.requests.id
}
