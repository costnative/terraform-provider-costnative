package resources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &TeamWorkspaceAccessResource{}
	_ resource.ResourceWithConfigure      = &TeamWorkspaceAccessResource{}
	_ resource.ResourceWithModifyPlan     = &TeamWorkspaceAccessResource{}
	_ resource.ResourceWithImportState    = &TeamWorkspaceAccessResource{}
	_ resource.ResourceWithValidateConfig = &TeamWorkspaceAccessResource{}
)

type TeamWorkspaceAccessResource struct {
	managed
}

type TeamWorkspaceAccessResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	TeamID             types.String `tfsdk:"team_id"`
	WorkspaceID        types.String `tfsdk:"workspace_id"`
	AccessLevel        types.String `tfsdk:"access_level"`
	DefaultDashboardID types.String `tfsdk:"default_dashboard_id"`
	ReportDefaults     types.Object `tfsdk:"report_defaults"`
}

// teamReportDefaultsModel is what the team's members' new reports start from.
type teamReportDefaultsModel struct {
	SavedFilterID types.String `tfsdk:"saved_filter_id"`
	CostBasis     types.String `tfsdk:"cost_basis"`
}

var teamReportDefaultsAttrTypes = map[string]attr.Type{"saved_filter_id": types.StringType, "cost_basis": types.StringType}

func NewTeamWorkspaceAccessResource() resource.Resource {
	// Creating one needs neither of the rights that reading it does. Declared here, the plan refuses to create or
	// change a grant under a token without them; the create would succeed and every later refresh would then fail.
	return &TeamWorkspaceAccessResource{managed{name: "team_workspace_access", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageWorkspaceAccess},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewUsers, costnative.APITokenCapabilityViewWorkspace},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageWorkspaceAccess},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageWorkspaceAccess},
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityViewDashboards, Sent: sentWhenSet(path.Root("default_dashboard_id"))},
			{Capability: costnative.APITokenCapabilityViewCostReports, Sent: sentWhenSet(path.Root("report_defaults").AtName("saved_filter_id"),
				path.Root("report_defaults").AtName("cost_basis"))},
		},
	}}}
}

func (r *TeamWorkspaceAccessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages what one team's members may do in one workspace. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("\"<team ID>:<workspace ID>\"."),
			"team_id": schema.StringAttribute{
				Required:    true,
				Description: "Team ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix("team_"),
				},
			},
			"workspace_id": schema.StringAttribute{
				Required:    true,
				Description: "Workspace ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix(workspaceIDPrefix),
				},
			},
			"access_level": schema.StringAttribute{
				Required:    true,
				Description: "One of noAccess, canView or canEdit.",
				Validators:  []validator.String{oneOf(costnative.WorkspaceAccessLevelNoAccess, costnative.WorkspaceAccessLevelCanView, costnative.WorkspaceAccessLevelCanEdit)},
			},
			"default_dashboard_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of a dashboard in the workspace that the team's members open after signing in, " +
					"unless they chose their own; not allowed with noAccess. Remove it to clear the default. Setting " +
					"or clearing it also needs `viewDashboards`. Changing the team's default in the console shows as " +
					"drift, which the next apply sets back; deleting the dashboard clears the default. A dashboard the " +
					"provider's token may not see reads as none: it stays the default, and naming it fails as an unknown ID.",
				Validators: []validator.String{
					validators.TokenPrefix("dsh_"),
				},
			},
			"report_defaults": schema.SingleNestedAttribute{
				Optional: true,
				Description: "What the team's members' new reports in the workspace start from, at least one of " +
					"`saved_filter_id` and `cost_basis`; not allowed with noAccess. Remove it to clear both. Setting " +
					"or clearing either also needs `viewCostReports`. Changing them in the console shows as drift, " +
					"which the next apply sets back.",
				Attributes: map[string]schema.Attribute{
					"saved_filter_id": schema.StringAttribute{
						Optional: true,
						Description: "ID of a saved filter in the workspace that the reports open narrowed by, labelled " +
							"with the team. A member in several teams takes the scope of the first team they joined that " +
							"sets one. Deleting the saved filter is refused while a team names it.",
						Validators: []validator.String{
							validators.TokenPrefix("flt_"),
							// The API answers no defaults the way it answers empty ones, so an empty object would plan a change forever.
							stringvalidator.AtLeastOneOf(path.MatchRelative().AtParent().AtName("cost_basis")),
						},
					},
					"cost_basis": schema.StringAttribute{
						Optional: true,
						Description: "Which cost the reports count: one of billed, effective, list or contracted. " +
							"Without it, the workspace's.",
						Validators: []validator.String{oneOf(costBases...)},
					},
				},
			},
		},
	}
}

func (r *TeamWorkspaceAccessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeamWorkspaceAccessResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.SetTeamWorkspaceAccessRequest{
		AccessLevel:        costnative.WorkspaceAccessLevel(plan.AccessLevel.ValueString()),
		DefaultDashboardID: knownString(plan.DefaultDashboardID),
	}
	if !plan.ReportDefaults.IsNull() {
		defaults := objectAs[teamReportDefaultsModel](ctx, plan.ReportDefaults, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		body.ReportDefaults = &costnative.TeamReportDefaultsRequest{
			SavedFilterID: knownString(defaults.SavedFilterID),
			CostBasis:     knownAs[costnative.CostBasis](defaults.CostBasis),
		}
	}
	// Over access that already exists the API clears every default the request leaves out, so the access is
	// as planned.
	if _, err := r.client.SetTeamWorkspaceAccess(ctx, plan.TeamID.ValueString(), plan.WorkspaceID.ValueString(), body); err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to set team workspace access", err)
		return
	}
	plan.ID = types.StringValue(plan.TeamID.ValueString() + ":" + plan.WorkspaceID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TeamWorkspaceAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamWorkspaceAccessResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := state.WorkspaceID.ValueString()
	access, err := r.client.GetTeamWorkspaceAccess(ctx, state.TeamID.ValueString(), workspaceID)
	if err == nil {
		state.AccessLevel = types.StringValue(string(access.AccessLevel))
		state.DefaultDashboardID = types.StringPointerValue(access.DefaultDashboardID)
		state.ReportDefaults = teamReportDefaultsObject(access.ReportDefaults)
		state.ID = types.StringValue(state.TeamID.ValueString() + ":" + access.WorkspaceID)
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return
	}
	if !costnative.IsNotFound(err) {
		apidiag.AddError(&resp.Diagnostics, "Failed to read team workspace access", err)
		return
	}
	// The state is kept while the token cannot view the workspace, unless the team itself is gone, so a later
	// removal or destroy still sends the DELETE, which is not workspace-scoped.
	hidden, err := r.hides(ctx, workspaceID)
	if hidden {
		_, err = r.client.GetTeam(ctx, state.TeamID.ValueString())
	}
	if hidden && err == nil {
		detail := fmt.Sprintf("The API answers not found for workspace %s, as it does for one this token cannot view, "+
			"so the access of %s on it cannot be told from access removed.", workspaceID, state.TeamID.ValueString())
		// An import has no level to keep.
		if state.AccessLevel.IsNull() {
			resp.Diagnostics.AddError("Failed to read team workspace access", detail+
				" Import it with a token of an Owner, which sees every workspace.")
			return
		}
		resp.Diagnostics.AddWarning("Team workspace access kept unread", detail+
			" The access is kept in state as last read; use a token of an Owner, which sees every workspace, to read it.")
		return
	}
	if err != nil && !costnative.IsNotFound(err) {
		apidiag.AddError(&resp.Diagnostics, "Failed to read team workspace access", err)
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *TeamWorkspaceAccessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state TeamWorkspaceAccessResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateTeamWorkspaceAccessRequest{
		AccessLevel: changed(plan.AccessLevel, state.AccessLevel, knownAs[costnative.WorkspaceAccessLevel](plan.AccessLevel)),
	}
	if !plan.DefaultDashboardID.Equal(state.DefaultDashboardID) {
		body.DefaultDashboardID = orNull(knownString(plan.DefaultDashboardID))
	}
	planned := objectAs[teamReportDefaultsModel](ctx, plan.ReportDefaults, &resp.Diagnostics)
	stored := objectAs[teamReportDefaultsModel](ctx, state.ReportDefaults, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var reports costnative.UpdateTeamReportDefaultsRequest
	if !planned.SavedFilterID.Equal(stored.SavedFilterID) {
		reports.SavedFilterID = orNull(knownString(planned.SavedFilterID))
	}
	if !planned.CostBasis.Equal(stored.CostBasis) {
		reports.CostBasis = orNull(knownAs[costnative.CostBasis](planned.CostBasis))
	}
	if reports != (costnative.UpdateTeamReportDefaultsRequest{}) {
		body.ReportDefaults = costnative.Value(reports)
	}
	if _, err := r.client.UpdateTeamWorkspaceAccess(ctx, plan.TeamID.ValueString(), plan.WorkspaceID.ValueString(), body); err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to change team workspace access", err)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TeamWorkspaceAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeamWorkspaceAccessResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.RemoveTeamWorkspaceAccess(ctx, state.TeamID.ValueString(), state.WorkspaceID.ValueString())
	if costnative.IsNotFound(err) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to remove team workspace access", err)
	}
}

// ImportState takes "<team ID>:<workspace ID>".
func (r *TeamWorkspaceAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByParts(ctx, req, resp, importPart{"team_id", "team_"}, importPart{"workspace_id", workspaceIDPrefix})
}

// ValidateConfig refuses a default dashboard or report defaults on a noAccess grant, which the API
// refuses only at apply.
func (r *TeamWorkspaceAccessResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config TeamWorkspaceAccessResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.AccessLevel.IsUnknown() || config.AccessLevel.ValueString() != string(costnative.WorkspaceAccessLevelNoAccess) {
		return
	}
	if !config.DefaultDashboardID.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("default_dashboard_id"), "No default dashboard without access",
			"A team with noAccess on the workspace has no default dashboard there: remove default_dashboard_id or grant canView or canEdit.")
	}
	if !config.ReportDefaults.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("report_defaults"), "No report defaults without access",
			"A team with noAccess on the workspace has no report defaults there: remove report_defaults or grant canView or canEdit.")
	}
}

// teamReportDefaultsObject is the API's report defaults as the attribute, null where the team has none.
func teamReportDefaultsObject(defaults costnative.TeamReportDefaults) types.Object {
	if defaults.SavedFilterID == nil && defaults.CostBasis == nil {
		return types.ObjectNull(teamReportDefaultsAttrTypes)
	}
	return types.ObjectValueMust(teamReportDefaultsAttrTypes, map[string]attr.Value{
		"saved_filter_id": optionalString(defaults.SavedFilterID),
		"cost_basis":      optionalString(defaults.CostBasis),
	})
}
