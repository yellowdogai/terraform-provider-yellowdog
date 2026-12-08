package testutil

import (
	"context"
	"testing"
)

// Keyring creates a keyring directly through the SDK and returns its name, deleting it, and the credentials in it,
// when the test finishes.
func Keyring(t *testing.T) string {
	t.Helper()
	skipUnlessAcceptance(t)

	client := testAccClient(t)

	name := RandomName()
	if _, err := client.Keyring.AddKeyring(context.Background(), name, "fixture created by the acceptance suite"); err != nil {
		t.Fatalf("Failed to create keyring fixture: %v", err)
	}

	t.Cleanup(func() {
		if err := client.Keyring.DeleteKeyringByName(context.Background(), name); err != nil {
			t.Errorf("Failed to delete keyring fixture %s: %v", name, err)
		}
	})
	return name
}

// RevokeApplicationAccessToKeyring revokes the application's access to the keyring directly through the SDK, as a
// change made outside Terraform.
func RevokeApplicationAccessToKeyring(t *testing.T, keyringName string, applicationId string) {
	t.Helper()

	client := testAccClient(t)

	if _, err := client.Keyring.RevokeApplicationAccessToKeyring(context.Background(), keyringName, applicationId); err != nil {
		t.Fatalf("Failed to revoke application %s's access to keyring %s: %v", applicationId, keyringName, err)
	}
}
