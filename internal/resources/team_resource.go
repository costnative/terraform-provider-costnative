package resources

import (
	"context"
	"regexp"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &TeamResource{}
	_ resource.ResourceWithConfigure   = &TeamResource{}
	_ resource.ResourceWithModifyPlan  = &TeamResource{}
	_ resource.ResourceWithImportState = &TeamResource{}
)

type TeamResource struct {
	managed
}

type TeamResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Visibility  types.String `tfsdk:"visibility"`
	// AnomalyChannelIDs are the channels an anomaly of the team's segments goes to when the segment names none.
	AnomalyChannelIDs types.Set    `tfsdk:"anomaly_channel_ids"`
	CreatedAt         types.String `tfsdk:"created_at"`
}

// teamDescription is a description the API stores as sent: it trims the whitespace .NET's
// char.IsWhiteSpace names, which Go's \s leaves out the vertical tab, U+0085 and the Unicode
// separators of, and stores a blank description as none, so the state would never match it.
var teamDescription = regexp.MustCompile(`^[^\s\x{0B}\x{85}\p{Z}](?s:.*[^\s\x{0B}\x{85}\p{Z}])?$`)

func NewTeamResource() resource.Resource {
	return &TeamResource{managed{name: "team", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityCreateTeam},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewUsers},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTeam},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteTeam},
	}}}
}

func (r *TeamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative team: a group of the organization's members that workspace access is " +
			"granted to with costnative_team_workspace_access. Its members are costnative_team_member " +
			"resources. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Team ID (team_...)."),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Team name, unique in the organization.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, 200),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Description: "What the team is for, at most 500 characters, neither starting nor ending with whitespace " +
					"(wrap a heredoc in `chomp()`). Removing it clears the team's description.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, 500),
					stringvalidator.RegexMatches(teamDescription, "must not start or end with whitespace, which the API trims"),
				},
			},
			"visibility": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Who lists the team: `organization` (everyone who may view the organization's members, the " +
					"default) or `members` (its own members, whoever manages teams, and API tokens). It narrows " +
					"listing only; the team's workspace access is the same either way.",
				Validators: []validator.String{
					oneOf(costnative.TeamVisibilityOrganization, costnative.TeamVisibilityMembers),
				},
				Default: stringdefault.StaticString(string(costnative.TeamVisibilityOrganization)),
			},
			"anomaly_channel_ids": anomalyChannelIDsAttribute("The notification channels an anomaly goes to when most of its " +
				"increase is one of the team's segments and that segment names none of its own, beside the " +
				"workspace's channels."),
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *TeamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TeamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	team, err := r.client.CreateTeam(ctx, costnative.CreateTeamRequest{
		Name:              plan.Name.ValueString(),
		Description:       knownString(plan.Description),
		Visibility:        knownAs[costnative.TeamVisibility](plan.Visibility),
		AnomalyChannelIDs: knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create team", err)
		return
	}

	mapTeamToModel(team, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, team.ETag)...)
}

func (r *TeamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TeamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	team, err := r.client.GetTeam(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read team", err)
		return
	}

	mapTeamToModel(team, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, team.ETag)...)
}

func (r *TeamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state TeamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateTeamRequest{
		Name:       changed(plan.Name, state.Name, knownString(plan.Name)),
		Visibility: changed(plan.Visibility, state.Visibility, knownAs[costnative.TeamVisibility](plan.Visibility)),
	}
	if !plan.Description.Equal(state.Description) {
		input.Description = orNull(knownString(plan.Description))
	}
	if !plan.AnomalyChannelIDs.Equal(state.AnomalyChannelIDs) {
		input.AnomalyChannelIDs = orEmpty(knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics))
	}
	team, err := r.client.UpdateTeam(ctx, state.ID.ValueString(), input, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Team", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update team", err)
		return
	}

	mapTeamToModel(team, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, team.ETag)...)
}

func (r *TeamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TeamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteTeam(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) || changedOutsideTerraform(err, &resp.Diagnostics, "Team", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete team", err)
	}
}

func (r *TeamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "team_")
}

func mapTeamToModel(team *costnative.Team, model *TeamResourceModel) {
	model.ID = types.StringValue(team.ID)
	model.Name = types.StringValue(team.Name)
	model.Description = types.StringPointerValue(team.Description)
	model.Visibility = types.StringValue(string(team.Visibility))
	model.AnomalyChannelIDs = setOfStrings(team.AnomalyChannelIDs)
	model.CreatedAt = timeText(team.CreatedAt)
}
