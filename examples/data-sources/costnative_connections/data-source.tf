# Every connection of the organization
data "costnative_connections" "all" {}

output "connection_names" {
  value = [for c in data.costnative_connections.all.connections : c.name]
}

# The AWS accounts among them
output "aws_account_ids" {
  value = [for c in data.costnative_connections.all.connections : c.account_id if c.provider_key == "aws"]
}
