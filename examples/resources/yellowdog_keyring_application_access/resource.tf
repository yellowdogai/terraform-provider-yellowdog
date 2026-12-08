# Grants an application access to a keyring, so that it can use the keyring's
# credentials, for example to provision compute. Terraform's own application
# has access to the keyring because it creates it.
resource "yellowdog_keyring" "example" {
  name = "example-keyring"
}

resource "yellowdog_application" "example" {
  name = "example-application"
}

resource "yellowdog_keyring_application_access" "example" {
  keyring_name = yellowdog_keyring.example.name
  application  = yellowdog_application.example
}
