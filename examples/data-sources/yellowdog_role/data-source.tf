# Looks up the built-in viewer roles by name, to grant each to a group without hard-coding their IDs.
data "yellowdog_role" "viewer" {
  for_each = toset(["compute-viewer", "object-viewer", "work-viewer"])
  name     = each.key
}

resource "yellowdog_group" "example" {
  name = "example-group"
}

resource "yellowdog_group_role" "example" {
  for_each = data.yellowdog_role.viewer
  group_id = yellowdog_group.example.id
  role_id  = each.value.id
}
