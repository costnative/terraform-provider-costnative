# Listed first in the menus to filter and group by.
resource "costnative_tag_key" "environment" {
  key        = "Environment"
  visibility = "preferred"
}

# Only those who may manage tag keys can read cost by it.
resource "costnative_tag_key" "customer" {
  key           = "customer-name"
  visibility    = "hidden"
  is_restricted = true
}
