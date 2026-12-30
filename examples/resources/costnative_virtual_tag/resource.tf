# A virtual tag gives every cost row a value for one key: the first provider tag key the row
# carries, then the first rule whose filter matches, then the default. It is evaluated when cost is
# read, so reports use an edit straight away. Each filter is the cost filter JSON document, built
# with jsonencode, as costnative_cost_report takes it.
data "costnative_user" "lena" {
  email = "lena@example.com"
}

resource "costnative_virtual_tag" "team" {
  key         = "team"
  description = "Owning team for every cost line"

  # The member answerable for the tag, who must be able to view the workspace's virtual tags.
  owner_user_id = data.costnative_user.lena.id

  # Provider tags spelled two ways are one tag.
  provider_tag_keys = ["team", "Team"]

  rules = [
    {
      value = "platform"
      filter = jsonencode([
        { field = "serviceName", operator = "in", values = ["Amazon Elastic Container Service for Kubernetes", "Amazon Elastic Compute Cloud"] },
      ])
    },
    {
      value = "data"
      filter = jsonencode([
        { field = "tag", tagKey = "app", operator = "startsWith", values = ["warehouse-"] },
      ])
    },
  ]

  # Everything no provider tag or rule claimed.
  default_value = "unowned"

  # Spellings that read as one value, whatever their case.
  value_mappings = [
    { spellings = ["plat", "platform-team"], value = "platform" },
  ]
}
