# Look a channel up by its name, such as a Slack channel added in the console. Needs an organization
# token with viewUsers.
data "costnative_notification_channel" "ops" {
  name = "Ops alerts"
}

# The team's anomalies go to it
resource "costnative_team" "platform" {
  name                = "Platform"
  anomaly_channel_ids = [data.costnative_notification_channel.ops.id]
}
