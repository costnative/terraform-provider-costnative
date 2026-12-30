# Look a folder up by its name, to file a new report in it.
data "costnative_folder" "platform" {
  workspace_id = "wsp_0000000000000000000001"
  name         = "Platform"
}

resource "costnative_cost_report" "runners" {
  workspace_id = data.costnative_folder.platform.workspace_id
  name         = "CI runners"
  folder_id    = data.costnative_folder.platform.id
}
