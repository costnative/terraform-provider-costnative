# Its day and budget periods begin at midnight in Berlin, and a new cost report starts on last
# month by week, at billed cost, unless it says otherwise.
resource "costnative_workspace" "production" {
  name      = "Production"
  currency  = "EUR"
  time_zone = "Europe/Berlin"

  report_defaults = {
    date_range  = "lastMonth"
    granularity = "week"
    cost_basis  = "billed"
  }
}

# Costs billed in other currencies are converted into GBP at the rate of each charge's own day.
resource "costnative_workspace" "uk" {
  name              = "UK"
  currency          = "GBP"
  conversion_method = "transactionDate"
  time_zone         = "Europe/London"
}
