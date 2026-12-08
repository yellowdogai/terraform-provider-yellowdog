package account

import (
	"testing"

	"github.com/yellowdogai/yellowdog-sdk-go/model"
	"github.com/yellowdogai/yellowdog-sdk-go/optional"
)

func TestFindRoleMatchesTheWholeName(t *testing.T) {
	// given
	roles := []model.Role{testRole("compute-requirement-template-manager"), testRole("compute-manager")}

	// when
	got, err := findRole(roles, "compute-manager")

	// then
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "compute-manager" {
		t.Errorf("findRole() = %q, want %q", got.Name, "compute-manager")
	}
}

func TestFindRoleListsTheNamesWhenNoneMatches(t *testing.T) {
	// given
	roles := []model.Role{testRole("work-manager"), testRole("compute-manager")}

	// when
	_, err := findRole(roles, "compute")

	// then
	want := `no role is named "compute", the roles are: compute-manager, work-manager`
	if err == nil || err.Error() != want {
		t.Errorf("findRole() error = %v, want %q", err, want)
	}
}

func testRole(name string) model.Role {
	return model.Role{Id: optional.Of("ydid:role:" + name), Name: name}
}
