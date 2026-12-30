resource "costnative_team" "platform" {
  name = "Platform"
}

data "costnative_user" "lena" {
  email = "lena@example.com"
}

# Lena edits in every workspace the platform team can edit
resource "costnative_team_member" "lena_platform" {
  team_id = costnative_team.platform.id
  user_id = data.costnative_user.lena.id
  role    = "editor"
}
