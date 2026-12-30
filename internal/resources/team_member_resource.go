package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &TeamMemberResource{}
	_ resource.ResourceWithConfigure   = &TeamMemberResource{}
	_ resource.ResourceWithModifyPlan  = &TeamMemberResource{}
	_ resource.ResourceWithImportState = &TeamMemberResource{}
)

type TeamMemberResource struct {
	managed
}

type TeamMemberResourceModel struct {
	ID            types.String `tfsdk:"id"`
	TeamID        types.String `tfsdk:"team_id"`
	UserID        types.String `tfsdk:"user_id"`
	Role          types.String `tfsdk:"role"`
	IsTeamManager types.Bool   `tfsdk:"is_team_manager"`
}

func NewTeamMemberResource() resource.Resource {
	return &TeamMemberResource{managed{name: "team_member", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTeam},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewUsers},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTeam},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTeam},
	}}}
}

func (r *TeamMemberResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages one member of the organization in one team, with the role they hold there. The " +
			"costnative_user data source looks a member's ID up by email. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("\"<team ID>:<user ID>\"."),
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
			"user_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of a member of the organization.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix("usr_"),
				},
			},
			"role": schema.StringAttribute{
				Required:    true,
				Description: "The member's role in the team: viewer or editor, never above their organization role (a Viewer can only be a team viewer).",
				Validators:  []validator.String{oneOf(costnative.TeamRoleViewer, costnative.TeamRoleEditor)},
			},
			"is_team_manager": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether the member manages the team: adds, removes and changes its members and edits its " +
					"name, description, visibility and defaults in the console without being an Owner, but never gives " +
					"anyone workspace access they do not already have. False by default. Not allowed on the Everyone team.",
			},
		},
	}
}

func (r *TeamMemberResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeamMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.SetTeamMember(ctx, plan.TeamID.ValueString(), plan.UserID.ValueString(), costnative.SetTeamMemberRequest{
		Role:          costnative.TeamRole(plan.Role.ValueString()),
		IsTeamManager: plan.IsTeamManager.ValueBool(),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to add team member", err)
		return
	}

	plan.ID = types.StringValue(plan.TeamID.ValueString() + ":" + plan.UserID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TeamMemberResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	member, err := r.client.GetTeamMember(ctx, state.TeamID.ValueString(), state.UserID.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read team member", err)
		return
	}

	state.Role = types.StringValue(string(member.Role))
	state.IsTeamManager = types.BoolValue(member.IsTeamManager)
	state.ID = types.StringValue(state.TeamID.ValueString() + ":" + member.UserID)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *TeamMemberResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state TeamMemberResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.UpdateTeamMember(ctx, plan.TeamID.ValueString(), plan.UserID.ValueString(), costnative.UpdateTeamMemberRequest{
		Role:          changed(plan.Role, state.Role, knownAs[costnative.TeamRole](plan.Role)),
		IsTeamManager: changed(plan.IsTeamManager, state.IsTeamManager, knownBool(plan.IsTeamManager)),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to change team member", err)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TeamMemberResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeamMemberResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.RemoveTeamMember(ctx, state.TeamID.ValueString(), state.UserID.ValueString())
	if costnative.IsNotFound(err) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to remove team member", err)
	}
}

// ImportState takes "<team ID>:<user ID>".
func (r *TeamMemberResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByParts(ctx, req, resp, importPart{"team_id", "team_"}, importPart{"user_id", "usr_"})
}
