# A channel is of one kind: email, slack, teams or webhook
resource "costnative_notification_channel" "finance" {
  name = "Finance"
  email = {
    recipients = ["finance@example.com", "cfo@example.com"]
  }
}

# The API never returns the webhook URL, so keep it in a variable
variable "slack_webhook_url" {
  type      = string
  sensitive = true
}

resource "costnative_notification_channel" "ops" {
  name = "Ops alerts"
  slack = {
    webhook_url = var.slack_webhook_url
  }
}

# Without a signing_secret of its own, a webhook gets one, which your endpoint checks signatures with
resource "costnative_notification_channel" "incidents" {
  name = "Incidents"
  webhook = {
    url = "https://hooks.example.com/costnative"
  }
}

output "incidents_signing_secret" {
  value     = costnative_notification_channel.incidents.generated_signing_secret
  sensitive = true
}
