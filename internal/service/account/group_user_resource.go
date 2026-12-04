// This resource is not generated, it does not have a Java model class

package account

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/resourceerror"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/validators"
	yellowdog "github.com/yellowdogai/yellowdog-sdk-go"
)

var (
	// Ensure the implementation satisfies the expected interfaces.
	_ resource.ResourceWithConfigure     = &groupUserResource{}
	_ resource.ResourceWithImportState   = &groupUserResource{}
	_ resource.Resource                  = &groupUserResource{}
	_ ResourceOperations[groupUserModel] = &groupUserResource{}

	// prevent import errors if imports are not used in generated code
	_ = stringvalidator.NoneOf()
	_ validator.Bool
)

// NewGroupUserResource is a helper function to simplify the provider implementation.
func NewGroupUserResource() resource.Resource {
	return &groupUserResource{}
}

// groupUserResource is the resource implementation.
type groupUserResource struct {
	client *yellowdog.PlatformClient
}

// groupUserModel maps the resource schema data.
type groupUserModel struct {
	UserId  types.String `tfsdk:"user_id"`
	GroupId types.String `tfsdk:"group_id"`
}

func (r *groupUserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group_user"
}

func (r *groupUserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"user_id": schema.StringAttribute{
			Optional:            false,
			Required:            true,
			MarkdownDescription: "User that should be a member of the group",
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			Validators:          []validator.String{validators.Ydid("user")},
		},
		"group_id": schema.StringAttribute{
			Optional:            false,
			Required:            true,
			MarkdownDescription: "Group the User should be a member of",
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			Validators:          []validator.String{validators.Ydid("group")},
		},
	}
	resp.Schema = schema.Schema{
		Description: "Manages a groupUserResource.",
		Attributes:  attributes,
	}
}

func (r *groupUserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
	r.client = client
}

func (r *groupUserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from context
	var state groupUserModel
	diags := req.Plan.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delegate creation
	created, err := r.create(ctx, &state, &resp.Diagnostics)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create group_user", err.Error())
	}
	if !created {
		return
	}

	// Update state
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *groupUserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state groupUserModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delegate read
	if err := r.read(ctx, &state, &resp.Diagnostics); err != nil {
		if resourceerror.IsNotFound(err) {
			// See https://developer.hashicorp.com/terraform/plugin/framework/resources/read#recommendations
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to read group_user", err.Error())
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *groupUserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	var state groupUserModel
	diags := req.Plan.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delegate update
	if err := r.update(ctx, &state, &resp.Diagnostics); err != nil {
		resp.Diagnostics.AddError("Unable to update group_user", err.Error())
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

func (r *groupUserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	var state groupUserModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A resource that is already gone counts as deleted. Any other error keeps it under management.
	if err := r.delete(ctx, state, &resp.Diagnostics); err != nil && !resourceerror.IsNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete group_user", err.Error())
	}
}

func (r *groupUserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	groupId, userId, found := strings.Cut(req.ID, "/")
	if !found || groupId == "" || userId == "" {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			fmt.Sprintf("Expected <group_id>/<user_id>, got: %q", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("group_id"), groupId)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("user_id"), userId)...)
}

func (r *groupUserResource) create(ctx context.Context, state *groupUserModel, _ *diag.Diagnostics) (bool, error) {
	if err := r.client.Account.AddUserToGroup(ctx, state.GroupId.ValueString(), state.UserId.ValueString()); err != nil {
		return NotCreated, err
	}
	return Created, nil
}

func (r *groupUserResource) read(ctx context.Context, state *groupUserModel, _ *diag.Diagnostics) error {
	for user, err := range r.client.Account.GetGroupUsers(state.GroupId.ValueString()).Iterate(ctx) {
		if err != nil {
			return err
		}
		userId := user.GetId()
		if userId == state.UserId.ValueString() {
			// the user is in the group, nothing to update
			return nil
		}
	}
	return resourceerror.NewNotFoundError(state.GroupId.ValueString()+"/"+state.UserId.ValueString(), "GroupUser")
}

func (r *groupUserResource) update(_ context.Context, _ *groupUserModel, diagnostics *diag.Diagnostics) error {
	diagnostics.AddError("group users cannot be updated", "there may be a bug in the provider")
	return nil
}

func (r *groupUserResource) delete(ctx context.Context, state groupUserModel, _ *diag.Diagnostics) error {
	return r.client.Account.RemoveUserFromGroup(ctx, state.GroupId.ValueString(), state.UserId.ValueString())
}
