resource "costnative_workspace" "production" {
  name     = "Production"
  currency = "USD"
}

# Each AWS service's owning team and cost center. A row tagged team keeps its own tag; a service
# without an entry reads unowned and none. EC2 moved from the platform team to the data team on
# 1 November, so its cost up to and including 31 October stays with platform.
resource "costnative_lookup_table" "service_owners" {
  workspace_id = costnative_workspace.production.id
  name         = "Service owners"
  key_field    = "serviceName"
  filter       = "costs.provider = 'aws'"

  columns = [
    { name = "team", default_value = "unowned", prefer_tag_key = "team" },
    { name = "cost_center", default_value = "none" },
  ]

  entries = [
    { key = "Amazon Elastic Compute Cloud", values = { team = "platform", cost_center = "CC-100" }, end_date = "2026-10-31" },
    { key = "Amazon Elastic Compute Cloud", values = { team = "data", cost_center = "CC-300" }, start_date = "2026-11-01" },
    { key = "Amazon Simple Storage Service", values = { team = "data", cost_center = "CC-300" } },
  ]
}

# Each account's owning team and cost center, kept as a CSV file. With a file beside the configuration, write
# csvdecode(file("${path.module}/account-owners.csv")) for the same rows. Each Google Cloud project's
# team, kept as YAML, which yamldecode reads from a file the same way.
locals {
  account_owners = csvdecode(<<-CSV
    account,team,cost_center
    123456789012,platform,CC-100
    210987654321,data,CC-300
  CSV
  )

  project_teams = yamldecode(<<-YAML
    projects:
      prod-legacy-reports: finance

    # Tried in this order.
    patterns:
      - pattern: "^prod-data-"
        team: data
      - pattern: "^prod-"
        team: platform
  YAML
  )
}

resource "costnative_lookup_table" "account_owners" {
  workspace_id = costnative_workspace.production.id
  name         = "Account owners"
  key_field    = "subAccount"

  columns = [
    { name = "team", default_value = "unowned" },
    { name = "cost_center", default_value = "none" },
  ]

  entries = [
    for row in local.account_owners :
    { key = row.account, values = { team = row.team, cost_center = row.cost_center } }
  ]
}

# A project the YAML does not name takes the first pattern its ID matches.
resource "costnative_lookup_table" "project_teams" {
  workspace_id = costnative_workspace.production.id
  name         = "Project teams"
  key_field    = "subAccount"
  filter       = "costs.provider = 'gcp'"

  columns = [{ name = "team", default_value = "unowned" }]

  entries = [
    for project, team in local.project_teams.projects :
    { key = project, values = { team = team } }
  ]

  patterns = [
    for rule in local.project_teams.patterns :
    { pattern = rule.pattern, values = { team = rule.team } }
  ]
}
