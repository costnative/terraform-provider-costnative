package resources

import (
	"context"
	"slices"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &WorkspaceDefaultsResource{}
	_ resource.ResourceWithConfigure   = &WorkspaceDefaultsResource{}
	_ resource.ResourceWithModifyPlan  = &WorkspaceDefaultsResource{}
	_ resource.ResourceWithImportState = &WorkspaceDefaultsResource{}
)

// WorkspaceDefaultsResource is the dashboard and the saved filter a workspace names as its defaults.
// They are apart from the workspace because both are created in it, which would make each wait for the
// other.
type WorkspaceDefaultsResource struct {
	managed
}

type WorkspaceDefaultsResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	WorkspaceID        types.String `tfsdk:"workspace_id"`
	DefaultDashboardID types.String `tfsdk:"default_dashboard_id"`
	ReportDefaults     types.Object `tfsdk:"report_defaults"`
}

var workspaceFilterDefaultAttrTypes = map[string]attr.Type{"saved_filter_id": types.StringType}

// savedFilterID is the saved filter report_defaults names, null without one.
func (m WorkspaceDefaultsResourceModel) savedFilterID() types.String {
	id, _ := m.ReportDefaults.Attributes()["saved_filter_id"].(types.String)
	return id
}

var (
	workspaceDefaultDashboardPath   = path.Root("default_dashboard_id")
	workspaceDefaultSavedFilterPath = path.Root("report_defaults").AtName("saved_filter_id")
)

func NewWorkspaceDefaultsResource() resource.Resource {
	return &WorkspaceDefaultsResource{managed{name: "workspace_defaults", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateWorkspace},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewWorkspace},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateWorkspace, costnative.APITokenCapabilityViewWorkspace},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateWorkspace, costnative.APITokenCapabilityViewWorkspace},
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityUpdateDashboard, Sent: sentWhenSet(workspaceDefaultDashboardPath)},
			{Capability: costnative.APITokenCapabilityUpdateSavedFilter, Sent: sentWhenSet(workspaceDefaultSavedFilterPath)},
		},
	}}}
}

func (r *WorkspaceDefaultsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a workspace's default dashboard and the saved filter its new cost reports open with. A workspace has " +
			"one of each, so manage them from one resource only. Creating this resource replaces the defaults the workspace already " +
			"has, one left out included, and destroying it leaves the workspace without them. A team can set its own on " +
			"costnative_team_workspace_access, which its members get instead. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("The workspace's ID: a workspace has one set of defaults."),
			"workspace_id": workspaceIDAttribute(),
			"default_dashboard_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the workspace's default dashboard (dsh_...), which Costnative marks and lists ahead of the others. " +
					"Without it, the workspace has none.",
				Validators: []validator.String{validators.TokenPrefix("dsh_")},
			},
			"report_defaults": schema.SingleNestedAttribute{
				Optional: true,
				Description: "What a new cost report in Costnative opens with beside the report_defaults of costnative_workspace. " +
					"Without it, a new report opens with no saved filter.",
				Attributes: map[string]schema.Attribute{
					"saved_filter_id": schema.StringAttribute{
						Required: true,
						Description: "ID of the saved filter (flt_...). Members can take it off a report, so it does not limit what they " +
							"see, and a report created through the API or Terraform does not take it.",
						Validators: []validator.String{validators.TokenPrefix("flt_")},
					},
				},
			},
		},
	}
}

// ModifyPlan names the workspace and checks the token. Destroying the defaults needs a right over dashboards and saved filters
// only while they name one, which the state says and Needs cannot.
func (r *WorkspaceDefaultsResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	needs := r.needs
	if req.Plan.Raw.IsNull() {
		var state WorkspaceDefaultsResourceModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		needs.Delete = slices.Clone(needs.Delete)
		if !state.DefaultDashboardID.IsNull() {
			needs.Delete = append(needs.Delete, costnative.APITokenCapabilityUpdateDashboard)
		}
		if !state.savedFilterID().IsNull() {
			needs.Delete = append(needs.Delete, costnative.APITokenCapabilityUpdateSavedFilter)
		}
	}
	r.planWorkspace(ctx, &req, resp)
	if resp.Diagnostics.HasError() {
		return
	}
	CheckToken(ctx, r.me, "costnative_"+r.name, needs, req, resp)
}

func (r *WorkspaceDefaultsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WorkspaceDefaultsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	workspace, err := r.client.UpdateWorkspace(ctx, workspaceID, costnative.UpdateWorkspaceRequest{
		DefaultDashboardID: orNull(knownString(plan.DefaultDashboardID)),
		ReportDefaults:     &costnative.UpdateWorkspaceReportDefaultsRequest{SavedFilterID: orNull(knownString(plan.savedFilterID()))},
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to set workspace defaults", err)
		return
	}

	mapWorkspaceDefaultsToModel(workspace, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

func (r *WorkspaceDefaultsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WorkspaceDefaultsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspace, err := r.client.GetWorkspace(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read workspace defaults", err)
		return
	}

	mapWorkspaceDefaultsToModel(workspace, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

func (r *WorkspaceDefaultsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state WorkspaceDefaultsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateWorkspaceRequest{
		DefaultDashboardID: changedOrNull(plan.DefaultDashboardID, state.DefaultDashboardID, knownString(plan.DefaultDashboardID)),
	}
	if filter := plan.savedFilterID(); !filter.Equal(state.savedFilterID()) {
		input.ReportDefaults = &costnative.UpdateWorkspaceReportDefaultsRequest{SavedFilterID: orNull(knownString(filter))}
	}
	workspace, err := r.write(ctx, state, plan, input, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Workspace defaults", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update workspace defaults", err)
		return
	}

	mapWorkspaceDefaultsToModel(workspace, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

func (r *WorkspaceDefaultsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WorkspaceDefaultsResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.write(ctx, state, WorkspaceDefaultsResourceModel{}, costnative.UpdateWorkspaceRequest{
		DefaultDashboardID: costnative.Null[string](),
		ReportDefaults:     &costnative.UpdateWorkspaceReportDefaultsRequest{SavedFilterID: costnative.Null[string]()},
	}, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Workspace defaults", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to clear workspace defaults", err)
	}
}

// ImportState takes the workspace's ID, which is the defaults' own.
func (r *WorkspaceDefaultsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, workspaceIDPrefix)
}

// write updates the workspace while its defaults are still those of before. The version is the whole
// workspace's, which costnative_workspace moves in the same run. Deleting a dashboard or a saved filter
// takes it out of the defaults, so one planned to change may also read as none: replacing the dashboard
// deletes the old one before this update.
func (r *WorkspaceDefaultsResource) write(
	ctx context.Context, before, planned WorkspaceDefaultsResourceModel, input costnative.UpdateWorkspaceRequest, condition costnative.RequestOption,
) (*costnative.Workspace, error) {
	id := before.ID.ValueString()
	var workspace *costnative.Workspace
	err := retryWhenUnchanged(condition, func(condition costnative.RequestOption) error {
		var err error
		workspace, err = r.client.UpdateWorkspace(ctx, id, input, condition)
		return err
	}, func() (string, bool, error) {
		current, err := r.client.GetWorkspace(ctx, id)
		if err != nil {
			return "", false, err
		}
		read := before
		mapWorkspaceDefaultsToModel(current, &read)
		unchanged := func(read, before, planned types.String) bool {
			return read.Equal(before) || read.IsNull() && !planned.Equal(before)
		}
		return current.ETag, unchanged(read.DefaultDashboardID, before.DefaultDashboardID, planned.DefaultDashboardID) &&
			unchanged(read.savedFilterID(), before.savedFilterID(), planned.savedFilterID()), nil
	})
	return workspace, err
}

func mapWorkspaceDefaultsToModel(ws *costnative.Workspace, model *WorkspaceDefaultsResourceModel) {
	model.ID = types.StringValue(ws.ID)
	model.WorkspaceID = types.StringValue(ws.ID)
	model.DefaultDashboardID = optionalString(ws.DefaultDashboardID)
	model.ReportDefaults = types.ObjectNull(workspaceFilterDefaultAttrTypes)
	if filter := ws.ReportDefaults.SavedFilterID; filter != nil {
		model.ReportDefaults = types.ObjectValueMust(workspaceFilterDefaultAttrTypes,
			map[string]attr.Value{"saved_filter_id": types.StringValue(*filter)})
	}
}
