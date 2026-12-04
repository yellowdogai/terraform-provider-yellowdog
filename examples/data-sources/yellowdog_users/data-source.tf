# Adds external SSO users with an eligible email address the "example-group". SSO users will be added to the group on
# the first apply after they sign in.
variable "eligible_emails" {
  type    = set(string)
  default = ["alice@example.com", "bob@example.com"]
}

resource "yellowdog_group" "example" {
  name = "example-group"
}

data "yellowdog_users" "eligible" {
  emails = var.eligible_emails
  # Fails if an eligible email matches several SSO users, rather than adding them all to the group
  allow_duplicate_matches = false
  # "external" ensures only users created via SSO are eligible, internal users are ignored
  type = "external"
}

resource "yellowdog_group_user" "eligible" {
  for_each = { for u in data.yellowdog_users.eligible.users : u.id => u }
  group_id = yellowdog_group.example.id
  user_id  = each.key
}

# Adds every internal user, who signs in with a username and password, to the "internal-group".
resource "yellowdog_group" "internal" {
  name = "internal-group"
}

data "yellowdog_users" "internal" {
  return_all = true
  type       = "internal"
}

resource "yellowdog_group_user" "internal" {
  for_each = { for u in data.yellowdog_users.internal.users : u.id => u }
  group_id = yellowdog_group.internal.id
  user_id  = each.key
}
