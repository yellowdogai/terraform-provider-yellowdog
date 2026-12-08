// This resource is not generated, it does not have a Java model class

package keyring

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/resourceerror"
	"github.com/yellowdogai/terraform-provider-yellowdog/internal/validators"
	yellowdog "github.com/yellowdogai/yellowdog-sdk-go"
	"github.com/yellowdogai/yellowdog-sdk-go/model"
	"github.com/yellowdogai/yellowdog-sdk-go/optional"
)

var (
	// Ensure the implementation satisfies the expected interfaces.
	_ resource.ResourceWithConfigure                    = &keyringApplicationAccessResource{}
	_ resource.Resource                                 = &keyringApplicationAccessResource{}
	_ ResourceOperations[keyringApplicationAccessModel] = &keyringApplicationAccessResource{}
)

// NewKeyringApplicationAccessResource is a helper function to simplify the provider implementation.
func NewKeyringApplicationAccessResource() resource.Resource {
	return &keyringApplicationAccessResource{}
}

// keyringApplicationAccessResource is the resource implementation.
type keyringApplicationAccessResource struct {
	client *yellowdog.PlatformClient
}

// keyringApplicationAccessModel maps the resource schema data.
type keyringApplicationAccessModel struct {
	KeyringName types.String                              `tfsdk:"keyring_name"`
	Application *keyringApplicationAccessApplicationModel `tfsdk:"application"`
}

type keyringApplicationAccessApplicationModel struct {
	Id        types.String `tfsdk:"id"`
	ApiKey    types.String `tfsdk:"api_key"`
	ApiSecret types.String `tfsdk:"api_secret"`
}

func (r *keyringApplicationAccessResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_keyring_application_access"
}

func (r *keyringApplicationAccessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"keyring_name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Name of the keyring to grant access to",
			PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"application": schema.SingleNestedAttribute{
			Required: true,
			MarkdownDescription: "Application to grant access to, with its API key. A `yellowdog_application` created by " +
				"Terraform can be given whole",
			Attributes: map[string]schema.Attribute{
				"id": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "ID of the application",
					PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
					Validators:          []validator.String{validators.Ydid("app")},
				},
				"api_key": schema.StringAttribute{
					Required:            true,
					Sensitive:           true,
					MarkdownDescription: "ID of the application's API key",
					PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				},
				"api_secret": schema.StringAttribute{
					Required:            true,
					Sensitive:           true,
					MarkdownDescription: "Secret of the application's API key",
					PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				},
			},
		},
	}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Grants an application access to a keyring, so that it can use the keyring's credentials.\n\n" +
			"The identity Terraform runs as must already have access to the keyring. An application has access to a " +
			"keyring it created. A keyring created another way, such as in the portal, needs Terraform's application to " +
			"be granted access first.\n\n" +
			"Regenerating the application's API key revokes the grant. Terraform then plans to create it again, " +
			"which needs the new key and secret.\n\n" +
			"`yellowdog_application` returns the API key and secret only when it creates the application, so an " +
			"imported application can't be given whole. Give its ID, key and secret instead, such as " +
			"`application = { id = yellowdog_application.example.id, api_key = var.api_key, api_secret = var.api_secret }`.\n\n" +
			"If the application already has access to the keyring, such as through the portal, creating this resource " +
			"takes over that grant. Import is not supported, as the API key and secret can't be read back.",
		Attributes: attributes,
	}
}

func (r *keyringApplicationAccessResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *keyringApplicationAccessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from context
	var state keyringApplicationAccessModel
	diags := req.Plan.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delegate creation
	created, err := r.create(ctx, &state, &resp.Diagnostics)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create keyring_application_access", err.Error())
	}
	if !created {
		return
	}

	// Update state
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *keyringApplicationAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Get current state
	var state keyringApplicationAccessModel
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
		resp.Diagnostics.AddError("Unable to read keyring_application_access", err.Error())
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}

	// Set refreshed state
	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
}

func (r *keyringApplicationAccessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Retrieve values from plan
	var state keyringApplicationAccessModel
	diags := req.Plan.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Delegate update
	if err := r.update(ctx, &state, &resp.Diagnostics); err != nil {
		resp.Diagnostics.AddError("Unable to update keyring_application_access", err.Error())
		return
	}
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *keyringApplicationAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	var state keyringApplicationAccessModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A resource that is already gone counts as deleted. Any other error keeps it under management.
	if err := r.delete(ctx, state, &resp.Diagnostics); err != nil && !resourceerror.IsNotFound(err) {
		resp.Diagnostics.AddError("Unable to delete keyring_application_access", err.Error())
	}
}

func (r *keyringApplicationAccessResource) create(ctx context.Context, state *keyringApplicationAccessModel, _ *diag.Diagnostics) (bool, error) {
	apiKey := &model.ApiKey{
		Id:     optional.Of(state.Application.ApiKey.ValueString()),
		Secret: optional.Of(state.Application.ApiSecret.ValueString()),
	}
	if _, err := r.client.Keyring.GrantApplicationAccessToKeyring(ctx, state.KeyringName.ValueString(), state.Application.Id.ValueString(), apiKey); err != nil {
		return NotCreated, err
	}
	return Created, nil
}

func (r *keyringApplicationAccessResource) read(ctx context.Context, state *keyringApplicationAccessModel, _ *diag.Diagnostics) error {
	keyringName, applicationId := state.KeyringName.ValueString(), state.Application.Id.ValueString()
	hasAccess, err := applicationHasAccessToKeyring(ctx, r.client, keyringName, applicationId)
	if err != nil {
		return err
	}
	if !hasAccess {
		return resourceerror.NewNotFoundError(keyringName+"/"+applicationId, "KeyringApplicationAccess")
	}
	// the API key and secret can't be read back, so the state keeps them
	return nil
}

func (r *keyringApplicationAccessResource) update(_ context.Context, _ *keyringApplicationAccessModel, diagnostics *diag.Diagnostics) error {
	diagnostics.AddError("keyring application access cannot be updated", "there may be a bug in the provider")
	return nil
}

func (r *keyringApplicationAccessResource) delete(ctx context.Context, state keyringApplicationAccessModel, _ *diag.Diagnostics) error {
	keyringName, applicationId := state.KeyringName.ValueString(), state.Application.Id.ValueString()
	_, err := r.client.Keyring.RevokeApplicationAccessToKeyring(ctx, keyringName, applicationId)
	var apiErr *yellowdog.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest {
		return err
	}
	// The account service rejects revoking a grant that no longer exists with a 400, as it does other bad requests.
	hasAccess, readErr := applicationHasAccessToKeyring(ctx, r.client, keyringName, applicationId)
	if readErr != nil || hasAccess {
		return err
	}
	return nil
}

// applicationHasAccessToKeyring whether the application is one of the keyring's accessors. A keyring that doesn't
// exist has none.
func applicationHasAccessToKeyring(ctx context.Context, client *yellowdog.PlatformClient, keyringName string, applicationId string) (bool, error) {
	keyring, err := client.Keyring.GetKeyring(ctx, keyringName)
	if resourceerror.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, accessor := range keyring.Accessors {
		if accessor.AccessorId.Or("") == applicationId {
			return true, nil
		}
	}
	return false, nil
}
