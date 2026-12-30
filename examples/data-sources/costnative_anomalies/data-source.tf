# Anomalies nobody has acknowledged yet
data "costnative_anomalies" "open" {
  statuses = ["open"]
  limit    = 50
}

output "open_anomaly_count" {
  value = length(data.costnative_anomalies.open.anomalies)
}

output "high_severity" {
  value = [for a in data.costnative_anomalies.open.anomalies : a if a.severity == "high"]
}
