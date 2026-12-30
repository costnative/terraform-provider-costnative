# Top-level folder
resource "costnative_folder" "teams" {
  name = "Teams"
}

# Nested folders
resource "costnative_folder" "engineering" {
  name             = "Engineering"
  parent_folder_id = costnative_folder.teams.id
}

resource "costnative_folder" "marketing" {
  name             = "Marketing"
  parent_folder_id = costnative_folder.teams.id
}
