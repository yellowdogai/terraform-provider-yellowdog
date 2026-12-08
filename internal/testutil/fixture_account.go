package testutil

import (
	"context"
	"fmt"
	"testing"

	"github.com/yellowdogai/yellowdog-sdk-go/account"
	"github.com/yellowdogai/yellowdog-sdk-go/model"
	"github.com/yellowdogai/yellowdog-sdk-go/optional"
)

// Group creates a group directly through the SDK and returns its ID, deleting it when the test finishes.
func Group(t *testing.T) string {
	t.Helper()
	skipUnlessAcceptance(t)

	client := testAccClient(t)

	group, err := client.Account.AddGroup(context.Background(), &account.AddGroupRequest{
		Name:        RandomName(),
		Description: optional.Of("fixture created by the acceptance suite"),
	})
	if err != nil {
		t.Fatalf("Failed to create group fixture: %v", err)
	}
	id, ok := group.Id.Get()
	if !ok {
		t.Fatal("Group fixture was created without an ID")
	}

	t.Cleanup(func() {
		if err := client.Account.DeleteGroup(context.Background(), id); err != nil {
			t.Errorf("Failed to delete group fixture %s: %v", id, err)
		}
	})
	return id
}

// Application creates an application directly through the SDK and returns its ID, deleting it when the test finishes.
func Application(t *testing.T) string {
	t.Helper()
	return ApplicationWithApiKey(t).Id
}

// ApplicationFixture is an application ApplicationWithApiKey created, with its API key.
type ApplicationFixture struct {
	Id        string
	ApiKey    string
	ApiSecret string
}

// ApplicationWithApiKey creates an application directly through the SDK and returns it with its API key, deleting it
// when the test finishes.
func ApplicationWithApiKey(t *testing.T) ApplicationFixture {
	t.Helper()
	skipUnlessAcceptance(t)

	client := testAccClient(t)

	resp, err := client.Account.AddApplication(context.Background(), &account.AddApplicationRequest{
		Name:        RandomName(),
		Description: optional.Of("fixture created by the acceptance suite"),
	})
	if err != nil {
		t.Fatalf("Failed to create application fixture: %v", err)
	}
	application, ok := resp.Application.Get()
	if !ok {
		t.Fatal("Application fixture was created without an application")
	}
	id, ok := application.Id.Get()
	if !ok {
		t.Fatal("Application fixture was created without an ID")
	}

	t.Cleanup(func() {
		if err := client.Account.DeleteApplication(context.Background(), id); err != nil {
			t.Errorf("Failed to delete application fixture %s: %v", id, err)
		}
	})

	apiKey, ok := resp.ApiKey.Get()
	if !ok {
		t.Fatal("Application fixture was created without an API key")
	}
	return ApplicationFixture{Id: id, ApiKey: apiKey.Id.Or(""), ApiSecret: apiKey.Secret.Or("")}
}

// User returns the ID of the user that platform-qa's seed_account script creates. The tests can't create the users
// directly because applications are not allowed to add and delete them.
func User(t *testing.T, n int) string {
	t.Helper()
	return user(t, n).GetId()
}

// UserEmail returns the email of the user that User returns the ID of.
func UserEmail(t *testing.T, n int) string {
	t.Helper()
	internalUser, ok := user(t, n).(*model.InternalUser)
	if !ok {
		t.Fatalf("User fixture %d is not an internal user", n)
	}
	email, ok := internalUser.Email.Get()
	if !ok {
		t.Fatalf("User fixture %d has no email", n)
	}
	return email
}

func user(t *testing.T, n int) model.User {
	t.Helper()
	skipUnlessAcceptance(t)

	client := testAccClient(t)
	name := fmt.Sprintf("terraform-provider-acc-test-%d", n)

	users, err := client.Account.GetUsers(&account.UserSearch{Name: optional.Of(name)}).ListAll(context.Background())
	if err != nil {
		t.Fatalf("Failed to search for user fixture %s: %v", name, err)
	}
	for _, user := range users {
		if user.GetName() == name {
			return user
		}
	}
	t.Fatalf("User fixture %s not found. Run platform-qa's scripts/seed_account against the test account.", name)
	return nil
}
