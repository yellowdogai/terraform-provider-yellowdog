package account_test

import (
	"context"
	"testing"

	"github.com/yellowdogai/terraform-provider-yellowdog/internal/schemautil"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/service/account"
)

func TestRoleDataSourceSchema(t *testing.T) {
	for _, d := range schemautil.ValidateDataSourceSchema(context.Background(), account.NewRoleDataSource()).Errors() {
		t.Errorf("%s: %s", d.Summary(), d.Detail())
	}
}
