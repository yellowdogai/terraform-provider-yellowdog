# Grants a role to a group, either in the listed namespaces or, with namespaces
# omitted, globally. Any change replaces the grant.
resource "yellowdog_group" "example" {
  name = "example-group"
}

resource "yellowdog_namespace" "example" {
  namespace = "example-namespace"
}

data "yellowdog_role" "compute_viewer" {
  name = "compute-viewer"
}

resource "yellowdog_group_role" "example" {
  group_id = yellowdog_group.example.id
  role_id  = data.yellowdog_role.compute_viewer.id
  # Namespace names, not IDs.
  namespaces = [yellowdog_namespace.example.namespace]
}
