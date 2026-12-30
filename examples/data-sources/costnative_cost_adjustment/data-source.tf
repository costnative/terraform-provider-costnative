# Look a cost adjustment up by its name. Needs an organization token with viewConnections.
data "costnative_cost_adjustment" "reseller" {
  name = "Reseller discount"
}

output "reseller_discount_id" {
  value = data.costnative_cost_adjustment.reseller.id
}
