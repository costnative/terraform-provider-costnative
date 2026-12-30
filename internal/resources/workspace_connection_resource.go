package resources

import (
	"context"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &WorkspaceConnectionResource{}
	_ resource.ResourceWithConfigure   = &WorkspaceConnectionResource{}
	_ resource.ResourceWithModifyPlan  = &WorkspaceConnectionResource{}
	_ resource.ResourceWithImportState = &WorkspaceConnectionResource{}
)

// WorkspaceConnectionResource enables a connection in a workspace, for the whole connection
// or for chosen accounts of it.
type WorkspaceConnectionResource struct {
	managed
}

type WorkspaceConnectionResourceModel struct {
	ID             types.String `tfsdk:"id"`
	WorkspaceID    types.String `tfsdk:"workspace_id"`
	ConnectionID   types.String `tfsdk:"connection_id"`
	AccountIDs     types.Set    `tfsdk:"account_ids"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	ConnectionName types.String `tfsdk:"connection_name"`
	ProviderKey    types.String `tfsdk:"provider_key"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func NewWorkspaceConnectionResource() resource.Resource {
	return &WorkspaceConnectionResource{managed{name: "workspace_connection", needs: Needs{
		OrganizationCreate: true,
		Create:             []costnative.APITokenCapability{costnative.APITokenCapabilityAddWorkspaceConnection, costnative.APITokenCapabilityManageConnections},
		Read:               []costnative.APITokenCapability{costnative.APITokenCapabilityViewWorkspace},
		Update:             []costnative.APITokenCapability{costnative.APITokenCapabilityAddWorkspaceConnection, costnative.APITokenCapabilityRemoveWorkspaceConnection},
		Delete:             []costnative.APITokenCapability{costnative.APITokenCapabilityRemoveWorkspaceConnection},
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityRemoveWorkspaceConnection, Sent: sentUnless(true, path.Root("is_enabled"))},
			{Capability: costnative.APITokenCapabilityManageConnections, Organization: true, Sent: readsMoreSent},
		},
	}}}
}

// readsMoreSent is the part of an update that decides what the workspace reads, which is the
// organization's to say: other accounts, or a link that was off turned back on.
func readsMoreSent(ctx context.Context, req resource.ModifyPlanRequest, creating bool) (bool, diag.Diagnostics) {
	if creating {
		return false, nil
	}
	var planned, stored types.Set
	diags := req.Plan.GetAttribute(ctx, path.Root("account_ids"), &planned)
	diags.Append(req.State.GetAttribute(ctx, path.Root("account_ids"), &stored)...)
	var on, wasOn types.Bool
	diags.Append(req.Plan.GetAttribute(ctx, path.Root("is_enabled"), &on)...)
	diags.Append(req.State.GetAttribute(ctx, path.Root("is_enabled"), &wasOn)...)
	turnedOn := !on.Equal(wasOn) && (on.IsUnknown() || on.ValueBool())
	return planned.IsUnknown() || !planned.Equal(stored) || turnedOn, diags
}

func (r *WorkspaceConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Enables a connection in a workspace, for the whole connection or for chosen" +
			" accounts of it. One connection can be enabled in several workspaces, each for its own " +
			"accounts. " +
			r.needs.sentence() +
			" Creating the link and any change but turning it off need `addWorkspaceConnection`; turning it off, " +
			"creating it turned off included, and destroying it need `removeWorkspaceConnection`. Which accounts a " +
			"workspace reads is the organization's to decide, so creating the link, changing `account_ids` and " +
			"turning a link that was off back on also need `manageConnections` on an organization token. A workspace " +
			"token can only turn the link off and destroy it.",
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("ID of the connection's link to the workspace (wpr_...)."),
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the workspace that reads the connection (wsp_...). Changing it recreates the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix(workspaceIDPrefix),
				},
			},
			"connection_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the connection the workspace reads (prv_...). Changing it recreates the resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix(connectionIDPrefix),
				},
			},
			"account_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1)},
				Description: "The cloud provider's own IDs of the accounts the workspace reads: AWS account numbers or " +
					"Azure subscription IDs, at least one. Without it, the workspace reads the whole connection, including " +
					"accounts discovered later. Only AWS and Azure connections list accounts, and an account the " +
					"connection does not cover is refused.",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the workspace reads the connection's cost. Defaults to true.",
			},
			"connection_name": schema.StringAttribute{
				Computed:    true,
				Description: "Name of the connection.",
			},
			"provider_key": schema.StringAttribute{
				Computed:    true,
				Description: "The provider the connection is to, such as `aws` or `azure`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the connection was enabled in the workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *WorkspaceConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WorkspaceConnectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.CreateWorkspaceConnectionRequest{
		WorkspaceID:  plan.WorkspaceID.ValueString(),
		ConnectionID: plan.ConnectionID.ValueString(),
		AccountIDs:   knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics),
		IsEnabled:    knownBool(plan.IsEnabled),
	}
	if resp.Diagnostics.HasError() {
		return
	}
	link, err := r.client.CreateWorkspaceConnection(ctx, input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to enable the connection in the workspace", err)
		return
	}

	mapWorkspaceConnectionToModel(link, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *WorkspaceConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WorkspaceConnectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	link, err := r.client.GetWorkspaceConnection(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read workspace connection", err)
		return
	}

	mapWorkspaceConnectionToModel(link, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *WorkspaceConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state WorkspaceConnectionResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateWorkspaceConnectionRequest{
		IsEnabled: changed(plan.IsEnabled, state.IsEnabled, knownBool(plan.IsEnabled)),
	}
	if !plan.AccountIDs.Equal(state.AccountIDs) {
		input.AccountIDs = orNull(knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	link, err := r.client.UpdateWorkspaceConnection(ctx, state.ID.ValueString(), input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update workspace connection", err)
		return
	}

	mapWorkspaceConnectionToModel(link, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *WorkspaceConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WorkspaceConnectionResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteWorkspaceConnection(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete workspace connection", err)
	}
}

// ImportState takes "<workspace ID>:<workspace connection ID>".
func (r *WorkspaceConnectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByParts(ctx, req, resp, importPart{"workspace_id", workspaceIDPrefix}, importPart{"id", "wpr_"})
}

// mapWorkspaceConnectionToModel writes the stored link into the model. The API answers null for
// the whole connection, which the configuration says by leaving account_ids out.
func mapWorkspaceConnectionToModel(link *costnative.WorkspaceConnection, model *WorkspaceConnectionResourceModel) {
	model.ID = types.StringValue(link.ID)
	model.WorkspaceID = types.StringValue(link.WorkspaceID)
	model.ConnectionID = types.StringValue(link.ConnectionID)
	model.ConnectionName = types.StringValue(link.ConnectionName)
	model.IsEnabled = types.BoolValue(link.IsEnabled)
	model.ProviderKey = types.StringValue(string(link.Provider))
	model.CreatedAt = timeText(link.CreatedAt)

	accounts := types.SetNull(types.StringType)
	if len(link.AccountIDs) > 0 {
		accounts = setOfStrings(sameAccounts(model.AccountIDs, link.AccountIDs))
	}
	model.AccountIDs = accounts
}

// sameAccounts keeps the configured spelling of the accounts the API returns in its stored one: the
// API resolves an account id trimmed and ignoring case, so a padded or upper-case id names the
// same account and must not plan a change against the stored spelling.
func sameAccounts(configured types.Set, returned []string) []string {
	var spelled []string
	if !configured.IsNull() && !configured.IsUnknown() {
		for _, element := range configured.Elements() {
			if s, ok := element.(types.String); ok && !s.IsNull() && !s.IsUnknown() {
				spelled = append(spelled, s.ValueString())
			}
		}
	}

	ids := make([]string, 0, len(returned))
	for _, id := range returned {
		matched := false
		for _, s := range spelled {
			if strings.EqualFold(strings.TrimSpace(s), id) {
				matched = true
				if !slices.Contains(ids, s) {
					ids = append(ids, s)
				}
			}
		}
		if !matched && !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}
