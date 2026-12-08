// This data source is not generated, sdk-differ does not generate data sources

package account

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/convert"
	yellowdog "github.com/yellowdogai/yellowdog-sdk-go"
	"github.com/yellowdogai/yellowdog-sdk-go/account"
	"github.com/yellowdogai/yellowdog-sdk-go/model"
)

var (
	// Ensure the implementation satisfies the expected interfaces.
	_ datasource.DataSource              = &roleDataSource{}
	_ datasource.DataSourceWithConfigure = &roleDataSource{}
)

// NewRoleDataSource is a helper function to simplify the provider implementation.
func NewRoleDataSource() datasource.DataSource {
	return &roleDataSource{}
}

// roleDataSource is the data source implementation.
type roleDataSource struct {
	client *yellowdog.PlatformClient
}

// roleModel maps the data source schema data.
type roleModel struct {
	Name types.String `tfsdk:"name"`
	Id   types.String `tfsdk:"id"`
}

func (d *roleDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_role"
}

func (d *roleDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a role by its name, such as `compute-viewer`, so a config can grant it to a " +
			"group with `yellowdog_group_role` without hard-coding its ID.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true,
				MarkdownDescription: "The role's name, matched exactly. Reading fails when no role has this name, " +
					"listing the names that exist.",
			},
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The role's ID.",
			},
		},
	}
}

func (d *roleDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	// nil check when handling ProviderData because Terraform sets it after calling the ConfigureProvider RPC
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*yellowdog.PlatformClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *yellowdog.PlatformClient, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}
	d.client = client
}

func (d *roleDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state roleModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API's name filter matches a substring, and rejects some names with a 400, so every role is listed and
	// matched here.
	var roles []model.Role
	for role, err := range d.client.Account.GetRoles(&account.RoleSearch{}).Iterate(ctx) {
		if err != nil {
			resp.Diagnostics.AddError("Unable to read roles", err.Error())
			return
		}
		roles = append(roles, role)
	}
	role, err := findRole(roles, state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("name"), "Unable to find role", err.Error())
		return
	}
	state.Id = convert.OptionalStringToTF(role.Id)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// findRole returns the first role with the name. Its error lists the names that exist when no role has it.
func findRole(roles []model.Role, name string) (model.Role, error) {
	var names []string
	for _, role := range roles {
		if role.Name == name {
			return role, nil
		}
		names = append(names, role.Name)
	}
	slices.Sort(names)
	return model.Role{}, fmt.Errorf("no role is named %q, the roles are: %s", name, strings.Join(names, ", "))
}
