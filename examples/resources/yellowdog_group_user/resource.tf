# Makes a user a member of a group, so that they are granted the group's roles.
# Changing either ID replaces the membership. To add the users who have signed
# in through SSO, find their IDs with the yellowdog_users data source.
resource "yellowdog_group" "example" {
  name = "example-group"
}

# Use the yellowdog_users to look up user_id
resource "yellowdog_group_user" "example" {
  group_id = yellowdog_group.example.id
  user_id  = "ydid:user:000000:00000000-0000-0000-0000-000000000000"
}
