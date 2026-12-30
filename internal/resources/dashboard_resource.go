package resources

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &DashboardResource{}
	_ resource.ResourceWithModifyPlan  = &DashboardResource{}
	_ resource.ResourceWithImportState = &DashboardResource{}

	_ resource.ResourceWithValidateConfig = &DashboardResource{}
)

type DashboardResource struct {
	managed
}

type DashboardResourceModel struct {
	ID            types.String `tfsdk:"id"`
	WorkspaceID   types.String `tfsdk:"workspace_id"`
	Name          types.String `tfsdk:"name"`
	DateRange     types.String `tfsdk:"date_range"`
	Granularity   types.String `tfsdk:"granularity"`
	StartDate     types.String `tfsdk:"start_date"`
	EndDate       types.String `tfsdk:"end_date"`
	SavedFilterID types.String `tfsdk:"saved_filter_id"`
	Filter        types.String `tfsdk:"filter"`
	Description   types.String `tfsdk:"description"`
	Tags          types.Set    `tfsdk:"tags"`
	OwnerUserID   types.String `tfsdk:"owner_user_id"`
	FolderID      types.String `tfsdk:"folder_id"`
	// ComparisonMode, GroupBy and CostBasis are what the dashboard lends its report widgets.
	ComparisonMode types.String `tfsdk:"comparison_mode"`
	GroupBy        types.List   `tfsdk:"group_by"`
	CostBasis      types.String `tfsdk:"cost_basis"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func NewDashboardResource() resource.Resource {
	return &DashboardResource{managed{name: "dashboard", restrictable: true, needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityCreateDashboard},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewDashboards},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateDashboard, costnative.APITokenCapabilityViewDashboards},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteDashboard, costnative.APITokenCapabilityViewDashboards},
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityUpdateDashboard, Sent: sentWhenSet(path.Root("saved_filter_id"))},
			{Capability: costnative.APITokenCapabilityViewCosts, Sent: sentForCQL(path.MatchRoot("filter"))},
		},
	}, filters: []path.Expression{path.MatchRoot("filter")}}}
}

func (r *DashboardResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a dashboard. Its widgets are costnative_dashboard_widget resources, and costnative_workspace_defaults makes one " +
			"the workspace's default. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Dashboard ID (dsh_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the dashboard, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"date_range": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.DateRangeLast30Days)),
				Description: "The window every report widget is read over, unless the widget has a range of its own: `custom` for the " +
					"days of `start_date` and `end_date`, or one of " + spelled(validators.RelativeDateRanges()) + ". Defaults to `last30Days`.",
				Validators: []validator.String{oneOf(dateRanges...)},
			},
			"granularity": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.GranularityDay)),
				Description: "How the cost is split over time: one of " + spelled(granularities) + ". `hour` needs a window of at most " +
					"31 days within the last 62. Defaults to `day`.",
				Validators: []validator.String{oneOf(granularities...)},
			},
			"start_date": schema.StringAttribute{
				Optional:    true,
				Description: "The first day of a `custom` window, YYYY-MM-DD. Required with `custom` and refused otherwise.",
				Validators:  []validator.String{validators.Date()},
			},
			"end_date": schema.StringAttribute{
				Optional:    true,
				Description: "The last day of a `custom` window, itself included, YYYY-MM-DD. Required with `custom` and refused otherwise.",
				Validators:  []validator.String{validators.Date(), validators.NotBefore("start_date")},
			},
			"saved_filter_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of a saved filter in the same workspace. Every report widget on the dashboard " +
					"is read through it, on top of its report's own filter. Remove it to detach the filter.",
				Validators: []validator.String{
					validators.TokenPrefix("flt_"),
				},
			},
			"filter": schema.StringAttribute{
				Optional: true,
				Description: "The cost filter every report widget on the dashboard is read through, beside its report's " +
					"own filter and the saved filter, as its JSON document or as CQL text such as " +
					"`costs.provider = 'aws' AND costs.region LIKE 'eu-%'`. One AND group: an OR belongs in a saved " +
					"filter. The configured text is kept while it means the filter the API stores. Remove it to " +
					"clear the filter.",
				Validators: []validator.String{
					// The API reads blank text as no filter, which would read back as none and fail the
					// apply as an inconsistent result; removing the attribute is how a filter is cleared.
					stringvalidator.RegexMatches(notBlank, "must name at least one clause"),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: "What the dashboard is for, plain text of 1 to 500 characters. Remove it to clear the description.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, 500),
					notBlankValidator{},
				},
			},
			"tags": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The dashboard's labels, at most ten of 1 to 40 characters each, which the console filters dashboards " +
					"by. Tags differing only in case are one. Remove the attribute to clear them.",
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, 10),
					setvalidator.ValueStringsAre(validators.UTF16LengthBetween(1, 40)),
				},
			},
			"folder_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the folder the dashboard is filed in, one of the workspace's folders reports are " +
					"filed in. Removing it takes the dashboard out of its folder.",
				Validators: []validator.String{
					validators.TokenPrefix("fld_"),
				},
			},
			"owner_user_id": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "ID of the member who looks after the dashboard, one who can view the workspace's dashboards. Without it, " +
					"it is whoever the token that creates the dashboard belongs to, or no one for an organization token without a " +
					"creator. Removing it keeps the current owner.",
				Validators: []validator.String{
					validators.TokenPrefix("usr_"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"comparison_mode": comparisonModeAttribute("What every report widget on the dashboard compares with, unless its own range says " +
				"otherwise. Remove it to return each report to its own comparison."),
			"cost_basis": schema.StringAttribute{
				Optional: true,
				Description: "Which cost every report widget on the dashboard counts in place of its report's: one of " +
					spelled(costBases) + ". Remove it to return each report to its own.",
				Validators: []validator.String{oneOf(costBases...)},
			},
			"group_by": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("The dimensions the dashboard's report widgets with `use_dashboard_grouping` are split by, "+
					"in place of their report's: at most %d, outermost first and none twice. Remove it to return each report to "+
					"its own.", validators.MaxCostGroupings),
				Validators:   []validator.List{listvalidator.SizeBetween(1, validators.MaxCostGroupings)},
				NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
			},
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

// ValidateConfig refuses at plan the window and the grouping slots the API refuses at apply, by the cost
// report's rules, which the API holds a dashboard to as well.
func (r *DashboardResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config DashboardResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateCustomWindow(config.DateRange, config.StartDate, config.EndDate, path.Empty(), &resp.Diagnostics)
	validateCostReportGrouping(ctx, config.GroupBy, path.Root("group_by"), &resp.Diagnostics)
}

func (r *DashboardResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DashboardResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	body := costnative.CreateDashboardRequest{
		WorkspaceID:    workspaceID,
		Name:           plan.Name.ValueString(),
		DateRange:      knownAs[costnative.DateRange](plan.DateRange),
		Granularity:    knownAs[costnative.Granularity](plan.Granularity),
		StartDate:      knownString(plan.StartDate),
		EndDate:        knownString(plan.EndDate),
		Description:    knownString(plan.Description),
		Tags:           knownStrings(ctx, plan.Tags, &resp.Diagnostics),
		OwnerUserID:    knownString(plan.OwnerUserID),
		Filter:         knownString(plan.Filter),
		FolderID:       knownString(plan.FolderID),
		SavedFilterID:  knownString(plan.SavedFilterID),
		ComparisonMode: knownAs[costnative.ComparisonMode](plan.ComparisonMode),
		GroupBy:        plannedGrouping(ctx, plan.GroupBy, &resp.Diagnostics),
		CostBasis:      knownAs[costnative.CostBasis](plan.CostBasis),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	dashboard, err := r.client.CreateDashboard(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create dashboard", err)
		return
	}

	kept, diags := mapDashboardToModel(ctx, r.client, filterMemory{written: true}, dashboard, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, dashboard.ID, dashboard.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, dashboard.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *DashboardResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DashboardResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dashboard, err := r.client.GetDashboard(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read dashboard", err)
		return
	}

	kept, diags := mapDashboardToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, dashboard, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, dashboard.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *DashboardResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DashboardResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	body := costnative.UpdateDashboardRequest{
		Name:           knownString(plan.Name),
		Granularity:    changed(plan.Granularity, state.Granularity, knownAs[costnative.Granularity](plan.Granularity)),
		Description:    changedOrNull(plan.Description, state.Description, knownString(plan.Description)),
		Tags:           changed(plan.Tags, state.Tags, orEmpty(knownStrings(ctx, plan.Tags, &resp.Diagnostics))),
		OwnerUserID:    whereSet(changed(plan.OwnerUserID, state.OwnerUserID, knownString(plan.OwnerUserID))),
		Filter:         changedOrNull(plan.Filter, state.Filter, knownString(plan.Filter)),
		FolderID:       changedOrNull(plan.FolderID, state.FolderID, knownString(plan.FolderID)),
		SavedFilterID:  changedOrNull(plan.SavedFilterID, state.SavedFilterID, knownString(plan.SavedFilterID)),
		ComparisonMode: changedOrNull(plan.ComparisonMode, state.ComparisonMode, knownAs[costnative.ComparisonMode](plan.ComparisonMode)),
		GroupBy:        changed(plan.GroupBy, state.GroupBy, orEmpty(plannedGrouping(ctx, plan.GroupBy, &resp.Diagnostics))),
		CostBasis:      changedOrNull(plan.CostBasis, state.CostBasis, knownAs[costnative.CostBasis](plan.CostBasis)),
	}
	// A range is set whole: the dates go with the interval they belong to.
	if !plan.DateRange.Equal(state.DateRange) || !plan.StartDate.Equal(state.StartDate) || !plan.EndDate.Equal(state.EndDate) {
		body.DateRange = knownAs[costnative.DateRange](plan.DateRange)
		body.StartDate = orNull(knownString(plan.StartDate))
		body.EndDate = orNull(knownString(plan.EndDate))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var dashboard *costnative.Dashboard
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		var err error
		dashboard, err = r.client.UpdateDashboard(ctx, id, body, condition)
		return err
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state, getFilterRecord(ctx, req.Private, &resp.Diagnostics), &resp.Diagnostics)
	})
	if changedOutsideTerraform(err, &resp.Diagnostics, "Dashboard", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update dashboard", err)
		return
	}

	kept, diags := mapDashboardToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, dashboard, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, dashboard.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

// readUnchanged reads the dashboard again for retryWhenUnchanged: its version, and whether it reads
// as before does in everything Terraform manages. Restricting the dashboard or changing who it is
// shared with moves its version without changing any of that.
func (r *DashboardResource) readUnchanged(
	ctx context.Context, id string, before DashboardResourceModel, record filterRecord, diags *diag.Diagnostics,
) (string, bool, error) {
	dashboard, err := r.client.GetDashboard(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	if _, d := mapDashboardToModel(ctx, r.client, filterMemory{record: record}, dashboard, &read); d.HasError() {
		diags.Append(d...)
		return "", false, errNotCompared
	}
	return dashboard.ETag, sameAttributes(read, before), nil
}

func (r *DashboardResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DashboardResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteDashboard(ctx, id, condition)
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state, getFilterRecord(ctx, req.Private, &resp.Diagnostics), &resp.Diagnostics)
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Dashboard", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete dashboard", err)
	}
}

func (r *DashboardResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "dsh_")
}

func mapDashboardToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, d *costnative.Dashboard, model *DashboardResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}
	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, d.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the dashboard filter", err)
		return kept, diags
	}
	model.Filter = filter
	model.ID = types.StringValue(d.ID)
	model.WorkspaceID = types.StringValue(d.WorkspaceID)
	model.Name = sameTrimmed(model.Name, d.Name)
	model.DateRange = types.StringValue(string(d.DateRange))
	model.Granularity = types.StringValue(string(d.Granularity))
	model.StartDate = optionalString(d.StartDate)
	model.EndDate = optionalString(d.EndDate)
	model.SavedFilterID = optionalString(d.SavedFilterID)
	model.Description = sameOptionalTrimmed(model.Description, d.Description)
	model.Tags = sameTags(model.Tags, d.Tags)
	model.OwnerUserID = optionalString(d.OwnerUserID)
	model.FolderID = optionalString(d.FolderID)
	model.ComparisonMode = optionalString(d.ComparisonMode)
	model.CostBasis = optionalString(d.CostBasis)
	model.GroupBy = types.ListNull(costReportGroupingType)
	if len(d.GroupBy) > 0 {
		model.GroupBy = groupingList(d.GroupBy)
	}
	model.CreatedAt = timeText(d.CreatedAt)
	return kept, diags
}

// sameTags keeps the configured tags while they are the stored ones to the API, which trims each and
// takes tags differing only in case as one, in the spelling given first. Any other set is written back
// as stored.
func sameTags(configured types.Set, stored []string) types.Set {
	if configured.IsNull() || configured.IsUnknown() {
		return setOfStrings(stored)
	}
	kept := map[string]bool{}
	for _, element := range configured.Elements() {
		tag, _ := element.(types.String)
		kept[ignoringCase(strings.TrimSpace(tag.ValueString()))] = true
	}
	folded := map[string]bool{}
	for _, tag := range stored {
		folded[ignoringCase(tag)] = true
	}
	if maps.Equal(kept, folded) {
		return configured
	}
	return setOfStrings(stored)
}
