variable "finance_team_id" {
  type        = string
  description = "Team ID (team_) of the team that reads the payroll reports."
}

resource "costnative_folder" "payroll" {
  name = "Payroll"
}

# Only the finance team and the organization's owners reach the folder and every report and
# dashboard filed below it
resource "costnative_folder_access" "payroll" {
  folder_id = costnative_folder.payroll.id

  grants = [
    {
      principal_type = "team"
      principal_id   = var.finance_team_id
      access_level   = "canView"
    },
  ]
}
