// This data source is not generated, sdk-differ does not generate data sources

package account

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/convert"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/utils"
	yellowdog "github.com/yellowdogai/yellowdog-sdk-go"
	"github.com/yellowdogai/yellowdog-sdk-go/account"
	"github.com/yellowdogai/yellowdog-sdk-go/model"
)

const (
	userTypeInternal = "internal"
	userTypeExternal = "external"
)

var (
	// Ensure the implementation satisfies the expected interfaces.
	_ datasource.DataSource                   = &usersDataSource{}
	_ datasource.DataSourceWithConfigure      = &usersDataSource{}
	_ datasource.DataSourceWithValidateConfig = &usersDataSource{}
)

// NewUsersDataSource is a helper function to simplify the provider implementation.
func NewUsersDataSource() datasource.DataSource {
	return &usersDataSource{}
}

// usersDataSource is the data source implementation.
type usersDataSource struct {
	client *yellowdog.PlatformClient
}

// usersModel maps the data source schema data.
type usersModel struct {
	ReturnAll             types.Bool   `tfsdk:"return_all"`
	Emails                types.Set    `tfsdk:"emails"`
	AllowDuplicateMatches types.Bool   `tfsdk:"allow_duplicate_matches"`
	Type                  types.String `tfsdk:"type"`
	Users                 []userModel  `tfsdk:"users"`
}

type userModel struct {
	Id    types.String `tfsdk:"id"`
	Name  types.String `tfsdk:"name"`
	Email types.String `tfsdk:"email"`
	Type  types.String `tfsdk:"type"`
}

func (d *usersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_users"
}

func (d *usersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the account's users, either all of them with `return_all = true`, or those " +
			"with one of the given `emails` and `allow_duplicate_matches`. Either can be narrowed by `type`. " +
			"A user who signs in through SSO is created when they first sign in, so is listed from the next " +
			"apply after that.\n\n" +
			"To use the users in a `for_each`, such as to add them to a group with `yellowdog_group_user`, " +
			"`emails` must be known at plan time, e.g. a variable or a file. " +
			"Otherwise `for_each` fails with \"Invalid for_each argument\". " +
			"Removing an email from `emails` then removes that user from the group on the next apply.",
		Attributes: map[string]schema.Attribute{
			"return_all": schema.BoolAttribute{
				Optional: true,
				MarkdownDescription: "List every user. Defaults to `false`. When `true`, `emails` and " +
					"`allow_duplicate_matches` can't be set. When `false`, both are required.",
			},
			"emails": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				MarkdownDescription: "Only list users with one of these emails, ignoring the case of ASCII letters " +
					"and surrounding whitespace. Blank entries are ignored. When empty, no user is listed. Required unless " +
					"`return_all` is `true`.",
				Validators: []validator.Set{
					// Loose, as the platform accepts emails a strict pattern would reject, such as a@b. It allows
					// surrounding whitespace and blank entries, as Read ignores them.
					setvalidator.ValueStringsAre(stringvalidator.RegexMatches(
						regexp.MustCompile(`^\s*([^@\s]+@[^@\s]+)?\s*$`), "must be an email address")),
				},
			},
			"allow_duplicate_matches": schema.BoolAttribute{
				Optional: true,
				MarkdownDescription: "Whether an entry in `emails` may match more than one user, after filtering " +
					"by `type`. When `false`, reading fails if any does. When `true`, every matching user is " +
					"listed. Required unless `return_all` is `true`.",
			},
			"type": schema.StringAttribute{
				Optional: true,
				MarkdownDescription: "Only list users of this type: `internal` for a user who signs in with a " +
					"username and password, or `external` for a user who signs in through SSO.",
				Validators: []validator.String{stringvalidator.OneOf(userTypeInternal, userTypeExternal)},
			},
			"users": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "The users that match the filters.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The user's ID.",
						},
						"name": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The user's name.",
						},
						"email": schema.StringAttribute{
							Computed: true,
							MarkdownDescription: "The user's email, as stored. Several users can have the same " +
								"email.",
						},
						"type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "The user's type, `internal` or `external`.",
						},
					},
				},
			},
		},
	}
}

func (d *usersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *usersDataSource) ValidateConfig(ctx context.Context, req datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	var config usersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.ReturnAll.IsUnknown() {
		return
	}

	// An unknown value may still turn out null, so only a known value is checked.
	for name, value := range map[string]attr.Value{
		"emails":                  config.Emails,
		"allow_duplicate_matches": config.AllowDuplicateMatches,
	} {
		if config.ReturnAll.ValueBool() && !value.IsNull() && !value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Invalid Attribute Combination",
				fmt.Sprintf("%s can't be set when return_all is true.", name))
		}
		if !config.ReturnAll.ValueBool() && value.IsNull() {
			resp.Diagnostics.AddAttributeError(path.Root(name), "Missing Required Attribute",
				fmt.Sprintf("%s is required unless return_all is true.", name))
		}
	}
}

func (d *usersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state usersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API's email filter matches one case-sensitive substring, so every user is listed and filtered here.
	var users []userModel
	for sdkUser, err := range d.client.Account.GetUsers(&account.UserSearch{}).Iterate(ctx) {
		if err != nil {
			resp.Diagnostics.AddError("Unable to read users", err.Error())
			return
		}
		user, err := userFromSDK(sdkUser)
		if err != nil {
			resp.Diagnostics.AddError("Unable to read users", err.Error())
			return
		}
		users = append(users, user)
	}
	var matchesByEmail map[string]int
	state.Users, matchesByEmail = filterUsers(users, state.Emails, state.Type)
	if !state.ReturnAll.ValueBool() && !state.AllowDuplicateMatches.ValueBool() {
		if detail := duplicateMatches(matchesByEmail); detail != "" {
			resp.Diagnostics.AddAttributeError(path.Root("emails"), "Duplicate User Matches", detail)
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// filterUsers returns the users that match the emails and type filters, where null means no filter. It also returns
// how many of those users each distinct email matched, keyed by the email as given.
func filterUsers(users []userModel, emails types.Set, userType types.String) ([]userModel, map[string]int) {
	// Keyed by utils.ASCIILower, so entries differing only by case count once. Blank entries are dropped, as a user
	// with no email would match them.
	wantedEmails := map[string]string{}
	matchesByEmail := map[string]int{}
	for _, email := range convert.TFSetToStringSlice(emails) {
		if email = strings.TrimSpace(email); email != "" && wantedEmails[utils.ASCIILower(email)] == "" {
			wantedEmails[utils.ASCIILower(email)] = email
			matchesByEmail[email] = 0
		}
	}

	filtered := []userModel{}
	for _, user := range users {
		email, wanted := wantedEmails[utils.ASCIILower(user.Email.ValueString())]
		if !emails.IsNull() && !wanted {
			continue
		}
		if !userType.IsNull() && userType.ValueString() != user.Type.ValueString() {
			continue
		}
		filtered = append(filtered, user)
		if wanted {
			matchesByEmail[email]++
		}
	}
	return filtered, matchesByEmail
}

// duplicateMatches describes each email that matched more than one user, or returns "" when none did.
func duplicateMatches(matchesByEmail map[string]int) string {
	var lines []string
	for _, email := range slices.Sorted(maps.Keys(matchesByEmail)) {
		if matches := matchesByEmail[email]; matches > 1 {
			lines = append(lines, fmt.Sprintf("- %s: %d users", email, matches))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d emails matched more than one user:\n%s\n\n"+
		"Set type to narrow the matches, or set allow_duplicate_matches to true to list every matching user.",
		len(lines), len(matchesByEmail), strings.Join(lines, "\n"))
}

func userFromSDK(user model.User) (userModel, error) {
	switch u := user.(type) {
	case *model.InternalUser:
		return userModel{
			Id:    convert.OptionalStringToTF(u.Id),
			Name:  types.StringValue(u.Name),
			Email: convert.OptionalStringToTF(u.Email),
			Type:  types.StringValue(userTypeInternal),
		}, nil
	case *model.ExternalUser:
		return userModel{
			Id:    convert.OptionalStringToTF(u.Id),
			Name:  types.StringValue(u.Name),
			Email: convert.OptionalStringToTF(u.Email),
			Type:  types.StringValue(userTypeExternal),
		}, nil
	default:
		return userModel{}, fmt.Errorf("user %s has unexpected type %T", user.GetId(), user)
	}
}
