package keyring_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/schemautil"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/service/keyring"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/testutil"
)

func TestKeyringApplicationAccessResourceSchema(t *testing.T) {
	for _, d := range schemautil.ValidateSchema(context.Background(), keyring.NewKeyringApplicationAccessResource()).Errors() {
		t.Errorf("%s: %s", d.Summary(), d.Detail())
	}
}

func TestKeyringApplicationAccessResource(t *testing.T) {
	const resourceName = "yellowdog_keyring_application_access.test"
	const hcl = `
variable "keyring_name"   { default = null }
variable "application_id" { default = null }
variable "api_key"        { default = null }
variable "api_secret"     { default = null }

resource "yellowdog_keyring_application_access" "test" {
  keyring_name = var.keyring_name
  application = {
    id         = var.application_id
    api_key    = var.api_key
    api_secret = var.api_secret
  }
}
`
	configVariables := config.Variables{
		"keyring_name":   config.StringVariable("test-keyring"),
		"application_id": config.StringVariable("ydid:app:00000000-0000-0000-0000-000000000000"),
		"api_key":        config.StringVariable("test-api-key"),
		"api_secret":     config.StringVariable("test-api-secret"),
	}

	testutil.RunAllStepsPlanOnly(t, hcl, map[string]resource.TestStep{
		"plan create": {
			ConfigVariables:    configVariables,
			ExpectNonEmptyPlan: true,
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PostApplyPreRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionCreate),
					plancheck.ExpectSensitiveValue(resourceName, tfjsonpath.New("application").AtMapKey("api_key")),
					plancheck.ExpectSensitiveValue(resourceName, tfjsonpath.New("application").AtMapKey("api_secret")),
				},
			},
		},
		"invalid application id": {
			ConfigVariables: testutil.CloneWith(configVariables, "application_id", config.StringVariable("not a ydid")),
			ExpectError:     regexp.MustCompile("must be a app ydid"),
		},
		"missing keyring name": {
			ConfigVariables: testutil.CloneWithout(configVariables, "keyring_name"),
			ExpectError:     regexp.MustCompile(`value for the keyring_name\s+attribute`),
		},
		"missing api secret": {
			ConfigVariables: testutil.CloneWithout(configVariables, "api_secret"),
			ExpectError:     regexp.MustCompile(`application.api_secret`),
		},
	})
}
