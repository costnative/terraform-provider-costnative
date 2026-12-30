# Look a member's ID up by email
data "costnative_user" "lena" {
  email = "lena@example.com"
}

resource "costnative_team" "platform" {
  name = "Platform"
}

resource "costnative_team_member" "lena_platform" {
  team_id = costnative_team.platform.id
  user_id = data.costnative_user.lena.id
  role    = "editor"
}
