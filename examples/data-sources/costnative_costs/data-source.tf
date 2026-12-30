# Daily cost for September, grouped by service and then by the team tag.
data "costnative_costs" "by_service" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by   = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }]
  limit      = 100
}

output "total_cost" {
  value = data.costnative_costs.by_service.total_cost
}

output "daily_service_cost" {
  value = [for row in data.costnative_costs.by_service.costs : {
    date    = row.date
    service = row.dimensions["serviceName"]
    team    = row.dimensions["tag:team"]
    cost    = row.cost
  }]
}

# Monthly cost for the first quarter, narrowed to one region.
data "costnative_costs" "eu_west_q1" {
  start_date  = "2026-01-01"
  end_date    = "2026-03-31"
  granularity = "month"
  filter      = "costs.region = 'eu-west-1'"
}

output "eu_west_total" {
  value = data.costnative_costs.eu_west_q1.total_cost
}
