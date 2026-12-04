package account_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/schemautil"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/service/account"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/testutil"
)

func TestUsersDataSourceSchema(t *testing.T) {
	for _, d := range schemautil.ValidateDataSourceSchema(context.Background(), account.NewUsersDataSource()).Errors() {
		t.Errorf("%s: %s", d.Summary(), d.Detail())
	}
}

func TestUsersDataSource(t *testing.T) {
	const hcl = `
variable "return_all" { default = null }
variable "emails" {
  type    = set(string)
  default = null
}
variable "allow_duplicate_matches" { default = null }
variable "type" { default = null }

data "yellowdog_users" "test" {
  return_all              = var.return_all
  emails                  = var.emails
  allow_duplicate_matches = var.allow_duplicate_matches
  type                    = var.type
}
`
	emails := config.SetVariable(config.StringVariable("alice@example.com"))
	testutil.RunAllStepsPlanOnly(t, hcl, map[string]resource.TestStep{
		"neither form": {
			ExpectError: regexp.MustCompile("emails is required unless return_all is true"),
		},
		"emails without allow_duplicate_matches": {
			ConfigVariables: config.Variables{"emails": emails},
			ExpectError:     regexp.MustCompile("allow_duplicate_matches is required unless return_all is true"),
		},
		"return_all false without emails": {
			ConfigVariables: config.Variables{
				"return_all":              config.BoolVariable(false),
				"allow_duplicate_matches": config.BoolVariable(false),
			},
			ExpectError: regexp.MustCompile("emails is required unless return_all is true"),
		},
		"return_all with emails": {
			ConfigVariables: config.Variables{"return_all": config.BoolVariable(true), "emails": emails},
			ExpectError:     regexp.MustCompile("emails can't be set when return_all is true"),
		},
		"return_all with allow_duplicate_matches": {
			ConfigVariables: config.Variables{
				"return_all":              config.BoolVariable(true),
				"allow_duplicate_matches": config.BoolVariable(true),
			},
			ExpectError: regexp.MustCompile("allow_duplicate_matches can't be set when return_all is true"),
		},
		"invalid email": {
			ConfigVariables: config.Variables{"emails": config.SetVariable(config.StringVariable("alice"))},
			ExpectError:     regexp.MustCompile("must be an email address"),
		},
		"invalid type": {
			ConfigVariables: config.Variables{"type": config.StringVariable("robot")},
			ExpectError:     regexp.MustCompile("must be one of"),
		},
	})
}
