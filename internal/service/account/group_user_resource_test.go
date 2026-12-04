package account_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/testutil"
)

func TestGroupUserResource(t *testing.T) {
	const hcl = `
variable "group_id"       { default = null }
variable "user_id" { default = null }

resource "yellowdog_group_user" "test" {
  group_id       = var.group_id
  user_id = var.user_id
}
`
	groupId := "ydid:group:00000000-0000-0000-0000-000000000000"
	userId := "ydid:user:00000000-0000-0000-0000-000000000000"
	configVariables := config.Variables{
		"group_id": config.StringVariable(groupId),
		"user_id":  config.StringVariable(userId),
	}

	testutil.RunAllStepsPlanOnly(t, hcl, map[string]resource.TestStep{
		"invalid group id": {
			ConfigVariables: testutil.CloneWith(configVariables, "group_id", config.StringVariable("not a ydid")),
			ExpectError:     regexp.MustCompile("must be a group ydid"),
		},
		"invalid user id": {
			ConfigVariables: testutil.CloneWith(configVariables, "user_id", config.StringVariable("not a ydid")),
			ExpectError:     regexp.MustCompile("must be a user ydid"),
		},
		"missing group id": {
			ConfigVariables: testutil.CloneWithout(configVariables, "group_id"),
			ExpectError:     regexp.MustCompile("group_id"),
		},
		"missing user id": {
			ConfigVariables: testutil.CloneWithout(configVariables, "user_id"),
			ExpectError:     regexp.MustCompile("user_id"),
		},
	})
}

func TestGroupUserResource_ImportInvalidId(t *testing.T) {
	const hcl = `
resource "yellowdog_group_user" "test" {
  group_id = "ydid:group:000000:00000000-0000-0000-0000-000000000000"
  user_id  = "ydid:user:000000:00000000-0000-0000-0000-000000000000"
}
`
	for name, id := range map[string]string{
		"no separator": "ydid:group:000000:00000000-0000-0000-0000-000000000000",
		"no group id":  "/ydid:user:000000:00000000-0000-0000-0000-000000000000",
		"no user id":   "ydid:group:000000:00000000-0000-0000-0000-000000000000/",
	} {
		t.Run(name, func(t *testing.T) {
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testutil.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:        testutil.FakeYellowdogProviderHcl + hcl,
					ResourceName:  "yellowdog_group_user.test",
					ImportState:   true,
					ImportStateId: id,
					ExpectError:   regexp.MustCompile("Expected <group_id>/<user_id>"),
				}},
			})
		})
	}
}
