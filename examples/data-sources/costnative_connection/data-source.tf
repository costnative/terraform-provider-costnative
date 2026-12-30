# Look a connection up by its name
data "costnative_connection" "aws_main" {
  name = "Production AWS"
}

# Alert on that one connection's cost
resource "costnative_cost_alert" "aws_only" {
  name      = "AWS daily spend"
  type      = "cost"
  threshold = { amount = "500" }

  condition = {
    rolling_days    = 1
    comparison_mode = "none"
    direction       = "increases"
    measure         = "cost"
  }

  connection_ids = [data.costnative_connection.aws_main.id]
}

output "connection_status" {
  value = data.costnative_connection.aws_main.status
}

output "last_sync" {
  value = data.costnative_connection.aws_main.last_sync_at
}
