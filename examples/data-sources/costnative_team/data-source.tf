# Look a team up by its name, to add a member to it. Needs an organization token with viewUsers.
data "costnative_team" "platform" {
  name = "Platform"
}

data "costnative_user" "lena" {
  email = "lena@example.com"
}

resource "costnative_team_member" "lena" {
  team_id = data.costnative_team.platform.id
  user_id = data.costnative_user.lena.id
  role    = "viewer"
}
