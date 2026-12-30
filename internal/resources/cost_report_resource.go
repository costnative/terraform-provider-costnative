package resources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                   = &CostReportResource{}
	_ resource.ResourceWithValidateConfig = &CostReportResource{}
	_ resource.ResourceWithModifyPlan     = &CostReportResource{}
	_ resource.ResourceWithImportState    = &CostReportResource{}
)

const costReportMaxCalculations = 5

// CostReportResource manages a saved cost report: which cost it counts, how it groups and draws it,
// and what it shows beside it.
type CostReportResource struct {
	managed
}

type CostReportResourceModel struct {
	ID                types.String `tfsdk:"id"`
	WorkspaceID       types.String `tfsdk:"workspace_id"`
	Name              types.String `tfsdk:"name"`
	FolderID          types.String `tfsdk:"folder_id"`
	Filter            types.String `tfsdk:"filter"`
	SavedFilterID     types.String `tfsdk:"saved_filter_id"`
	GroupBy           types.List   `tfsdk:"group_by"`
	DateRange         types.String `tfsdk:"date_range"`
	StartDate         types.String `tfsdk:"start_date"`
	EndDate           types.String `tfsdk:"end_date"`
	Granularity       types.String `tfsdk:"granularity"`
	Chart             types.Object `tfsdk:"chart"`
	CostBasis         types.String `tfsdk:"cost_basis"`
	SharedCostDisplay types.String `tfsdk:"shared_cost_display"`
	IncludeCredits    types.Bool   `tfsdk:"include_credits"`
	ShowEstimates     types.Bool   `tfsdk:"show_estimates"`
	IncludeRefunds    types.Bool   `tfsdk:"include_refunds"`
	IncludeTax        types.Bool   `tfsdk:"include_tax"`
	Measure           types.String `tfsdk:"measure"`
	CountOf           types.Object `tfsdk:"count_of"`
	Series            types.List   `tfsdk:"series"`
	Formula           types.String `tfsdk:"formula"`
	Calculations      types.List   `tfsdk:"calculations"`
	Comparison        types.Object `tfsdk:"comparison"`
	Forecast          types.Object `tfsdk:"forecast"`
	ChangePoints      types.Object `tfsdk:"change_points"`
	UnitCost          types.Object `tfsdk:"unit_cost"`
	CreatedAt         types.String `tfsdk:"created_at"`
}

// CostReportCalculationModel is one of the workspace's calculations a report shows.
type CostReportCalculationModel struct {
	CalculationID types.String `tfsdk:"calculation_id"`
	IsOnChart     types.Bool   `tfsdk:"is_on_chart"`
}

var costReportCalculationAttrTypes = map[string]attr.Type{
	"calculation_id": types.StringType,
	"is_on_chart":    types.BoolType,
}

var costReportCalculationType = types.ObjectType{AttrTypes: costReportCalculationAttrTypes}

func NewCostReportResource() resource.Resource {
	return &CostReportResource{managed{name: "cost_report", restrictable: true, needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityCreateCostReport},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateCostReport, costnative.APITokenCapabilityViewCostReports},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteCostReport, costnative.APITokenCapabilityViewCostReports},
		Conditional: []Conditional{{
			Capability: costnative.APITokenCapabilityViewCosts,
			Sent:       sentForCQL(path.MatchRoot("filter"), path.MatchRoot("series").AtAnyListIndex().AtName("filter")),
		}},
	}, filters: []path.Expression{path.MatchRoot("filter"), path.MatchRoot("series").AtAnyListIndex().AtName("filter")}}}
}

func (r *CostReportResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	// The workspace decides these for a new report, and the API has no way back to that choice.
	workspaceDecides := " Without it, a new report takes the workspace's default, and removing it keeps what the report has."
	included := func(what string) schema.BoolAttribute {
		return schema.BoolAttribute{
			Optional: true, Computed: true,
			Description:   what + workspaceDecides,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
		}
	}
	resp.Schema = schema.Schema{
		Description: "Manages a cost report: which cost it counts, how it groups and draws it, and what it shows beside it. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Cost report ID (crp_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the cost report, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"folder_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the folder the report is kept in. Remove it to take the report out of its folder.",
				Validators:  []validator.String{validators.TokenPrefix("fld_")},
			},
			"filter": schema.StringAttribute{
				Optional: true,
				Description: "Which cost counts, as CQL text such as `costs.provider = 'aws' OR costs.region LIKE 'eu-%'` or as the " +
					"cost filter's JSON document. The configured text is kept while it means the filter the API stores. Remove it " +
					"to count all of the workspace's cost.",
				// The API reads blank text as no filter, which would read back as none and fail the
				// apply as an inconsistent result.
				Validators: []validator.String{stringvalidator.RegexMatches(notBlank, "must name at least one clause")},
			},
			"saved_filter_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the saved filter the report is read through, on top of its own `filter` and its folder's. A later " +
					"change to the saved filter changes the report too. Remove it to detach the filter.",
				Validators: []validator.String{validators.TokenPrefix("flt_")},
			},
			"group_by": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				Default: listdefault.StaticValue(types.ListValueMust(costReportGroupingType, []attr.Value{
					groupingObject(string(costnative.CostGroupDimensionServiceName), nil),
				})),
				Description: fmt.Sprintf("The dimensions the cost is split by, at most %d, outermost first and none twice. Defaults to "+
					"`serviceName`, and `[]` shows one total.", validators.MaxCostGroupings),
				Validators:   []validator.List{listvalidator.SizeAtMost(validators.MaxCostGroupings)},
				NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
			},
			"date_range": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The window the report covers: `custom` for the days of `start_date` and `end_date`, or one of " +
					spelled(validators.RelativeDateRanges()) + "." + workspaceDecides,
				Validators:    []validator.String{oneOf(dateRanges...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"start_date": schema.StringAttribute{
				Optional:    true,
				Description: "The first day of a `custom` window, YYYY-MM-DD. Required with `custom`, refused with any other window.",
				Validators:  []validator.String{validators.Date()},
			},
			"end_date": schema.StringAttribute{
				Optional:    true,
				Description: "The last day of a `custom` window, itself included, YYYY-MM-DD. Required with `custom`, refused with any other window.",
				Validators:  []validator.String{validators.Date(), validators.NotBefore("start_date")},
			},
			"granularity": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "How the cost is split over time: one of " + spelled(granularities) + ". `hour` needs a window of at most " +
					"31 days within the last 62 and shows no forecast." + workspaceDecides,
				Validators:    []validator.String{oneOf(granularities...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"chart": costReportChartAttribute(),
			"cost_basis": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Which cost the report counts: one of " + spelled(costBases) + ". `list` and `contracted` count only cost " +
					"whose source states them." + workspaceDecides,
				Validators:    []validator.String{oneOf(costBases...)},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"shared_cost_display": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "How a report grouped by `segment` shows shared cost: `split` divides each shared segment's cost between " +
					"the other segments, `shownOnItsOwn` leaves it as unallocated cost. `split` needs the `segment` grouping." + workspaceDecides,
				Validators:    []validator.String{oneOf(sharedCostDisplays...)},
				PlanModifiers: []planmodifier.String{keepSharedCostDisplay{}},
			},
			"include_credits": included("Whether the report counts credits, such as promotional credits."),
			"show_estimates": included("Whether the report shows, beside the billed cost, an estimate for the days a connection " +
				"billed by the month has not billed yet."),
			"include_refunds": included("Whether the report counts refunds and corrections."),
			"include_tax":     included("Whether the report counts tax."),
			"measure": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.CostMeasureCost)),
				Description: "What the report measures: `cost`, `usage` (the quantity used, each unit on its own), `normalizedUsage` " +
					"(AWS EC2 and RDS instance hours weighted by instance size) or `count` (resources, or the distinct values of " +
					"`count_of`). `count` has no `cumulative` granularity. Defaults to `cost`.",
				Validators: []validator.String{oneOf(costMeasures...)},
			},
			"count_of": schema.SingleNestedAttribute{
				Optional: true,
				Description: "The dimension whose distinct values a `count` counts in each group, such as `subAccount` for accounts per " +
					"team. Any dimension but `segment`, and only with `measure = \"count\"`. Remove it to count resources.",
				Attributes: groupingAttributes(),
			},
			"series": costReportSeriesSchema(),
			"formula": schema.StringAttribute{
				Optional: true,
				Description: "What the report charts over its series, such as `(A + B) / C`: the letters `A`, the report's own cost, to " +
					"`F`, numbers, `+ - * /` and parentheses. Not in a `cumulative` granularity or beside `unit_cost`. At most 200 " +
					"characters. Remove it to chart the report's own cost.",
				Validators: []validator.String{validators.UTF16LengthBetween(1, 200), notBlankValidator{}},
			},
			"calculations": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("The workspace's calculations the report shows over its own cost, in the order of its headline "+
					"figures: at most %d. At most one is drawn on the chart, and none beside `unit_cost`, a `formula` or in a "+
					"`cumulative` granularity. Remove it to show none.", costReportMaxCalculations),
				Validators: []validator.List{listvalidator.SizeBetween(1, costReportMaxCalculations)},
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"calculation_id": schema.StringAttribute{
						Required:    true,
						Description: "ID of the calculation.",
						Validators:  []validator.String{validators.TokenPrefix(calculationIDPrefix)},
					},
					"is_on_chart": schema.BoolAttribute{
						Optional: true, Computed: true, Default: booldefault.StaticBool(false),
						Description: "Whether the calculation is drawn as a line on the chart's right axis. Defaults to `false`.",
					},
				}},
			},
			"comparison":    costReportComparisonAttribute(),
			"forecast":      costReportForecastAttribute(),
			"change_points": costReportChangePointsAttribute(),
			"unit_cost":     costReportUnitCostAttribute(),
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses at plan what the API refuses at apply and no attribute validator sees. A
// value still unknown is left to the API.
func (r *CostReportResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config CostReportResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	refuse := func(attribute, problem string) {
		resp.Diagnostics.AddAttributeError(path.Root(attribute), "Invalid cost report", problem)
	}

	configured := func(value attr.Value) bool { return !value.IsNull() && !value.IsUnknown() }

	validateCostReportGrouping(ctx, config.GroupBy, path.Root("group_by"), &resp.Diagnostics)
	validateCostReportSeries(ctx, config.Series, path.Root("series"), &resp.Diagnostics)
	validateCountOf(ctx, config, &resp.Diagnostics)
	if labels, ok := config.UnitCost.Attributes()["label_filter"].(types.List); ok {
		validateUnitCostLabelFilter(ctx, labels, path.Root("unit_cost").AtName("label_filter"), &resp.Diagnostics)
	}
	if configured(config.Formula) && configured(config.UnitCost) {
		refuse("formula", "A report charts a formula or a unit cost, not both: remove formula or unit_cost.")
	}
	validateCustomWindow(config.DateRange, config.StartDate, config.EndDate, path.Empty(), &resp.Diagnostics)
	if mode, ok := config.Comparison.Attributes()["mode"].(types.String); ok {
		start, _ := config.Comparison.Attributes()["start_date"].(types.String)
		end, _ := config.Comparison.Attributes()["end_date"].(types.String)
		validateDays("mode", mode, start, end, path.Root("comparison"), &resp.Diagnostics)
	}
	if config.Granularity.ValueString() == string(costnative.GranularityHour) && configured(config.Forecast) {
		refuse("forecast", "An hourly report has no forecast: remove forecast or choose a longer granularity.")
	}
	if chart, ok := config.Chart.Attributes()["type"].(types.String); ok &&
		chart.ValueString() == string(costnative.ChartTypeWaterfall) && config.Comparison.IsNull() {
		refuse("chart", "A waterfall draws the change from an earlier window: set comparison or choose another type.")
	}
}

// validateCountOf refuses what the API refuses at apply: a count_of without the count measure, of a segment
// or of resources, or with a key its dimension does not take.
func validateCountOf(ctx context.Context, config CostReportResourceModel, diags *diag.Diagnostics) {
	if config.CountOf.IsNull() || config.CountOf.IsUnknown() {
		return
	}
	at := path.Root("count_of")
	refuse := func(problem string) {
		diags.AddAttributeError(at, "Invalid cost report", fmt.Sprintf("%s: %s.", at, problem))
	}
	if !config.Measure.IsUnknown() && config.Measure.ValueString() != string(costnative.CostMeasureCount) {
		refuse("what a report counts needs measure = \"count\"")
	}
	var slot CostReportGroupingModel
	diags.Append(config.CountOf.As(ctx, &slot, basetypes.ObjectAsOptions{})...)
	if slot.Dimension.IsUnknown() {
		return
	}
	switch dimension := costnative.CostGroupDimension(slot.Dimension.ValueString()); {
	case dimension == costnative.CostGroupDimensionSegment:
		refuse("a report does not count segments")
	case dimension == costnative.CostGroupDimensionResourceID:
		refuse("leave count_of out to count resources")
	case !slot.Key.IsUnknown():
		if problem := groupingKeyProblem(string(dimension), slot.Key.ValueString()); problem != "" {
			refuse(problem)
		}
	}
}

func (r *CostReportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CostReportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	chart := plannedCostReportChart(ctx, plan.Chart, &resp.Diagnostics)
	body := costnative.CreateCostReportRequest{
		WorkspaceID:   workspaceID,
		Name:          plan.Name.ValueString(),
		FolderID:      knownString(plan.FolderID),
		Filter:        knownString(plan.Filter),
		SavedFilterID: knownString(plan.SavedFilterID),
		GroupBy:       plannedGrouping(ctx, plan.GroupBy, &resp.Diagnostics),
		DateRange:     knownAs[costnative.DateRange](plan.DateRange),
		StartDate:     knownString(plan.StartDate),
		EndDate:       knownString(plan.EndDate),
		Granularity:   knownAs[costnative.Granularity](plan.Granularity),
		ChartType:     knownAs[costnative.ChartType](chart.Type),
		ChartAxis:     knownAs[costnative.ChartAxis](chart.Axis),
		ChartValues:   knownAs[costnative.ChartValues](chart.Values),
		Settings:      plannedCostReportSettings(ctx, plan, &resp.Diagnostics),
		Calculations:  plannedCalculations(ctx, plan.Calculations, &resp.Diagnostics),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	report, err := r.client.CreateCostReport(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create cost report", err)
		return
	}

	kept, diags := mapCostReportToModel(ctx, r.client, filterMemory{written: true}, report, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, report.ID, report.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, report.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CostReportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CostReportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	report, err := r.client.GetCostReport(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read cost report", err)
		return
	}

	kept, diags := mapCostReportToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, report, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, report.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CostReportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state CostReportResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	chart := plannedCostReportChart(ctx, plan.Chart, &resp.Diagnostics)
	body := costnative.UpdateCostReportRequest{
		// The workspace's All costs report refuses a new name, folder and filter, and saves the rest.
		Name:          changed(plan.Name, state.Name, knownString(plan.Name)),
		FolderID:      changedOrNull(plan.FolderID, state.FolderID, knownString(plan.FolderID)),
		Filter:        changedOrNull(plan.Filter, state.Filter, knownString(plan.Filter)),
		SavedFilterID: changedOrNull(plan.SavedFilterID, state.SavedFilterID, knownString(plan.SavedFilterID)),
		GroupBy:       orEmpty(plannedGrouping(ctx, plan.GroupBy, &resp.Diagnostics)),
		DateRange:     knownAs[costnative.DateRange](plan.DateRange),
		StartDate:     orNull(knownString(plan.StartDate)),
		EndDate:       orNull(knownString(plan.EndDate)),
		Granularity:   knownAs[costnative.Granularity](plan.Granularity),
		ChartType:     knownAs[costnative.ChartType](chart.Type),
		ChartAxis:     knownAs[costnative.ChartAxis](chart.Axis),
		ChartValues:   knownAs[costnative.ChartValues](chart.Values),
		Settings:      updatedCostReportSettings(plannedCostReportSettings(ctx, plan, &resp.Diagnostics)),
		Calculations:  orEmpty(plannedCalculations(ctx, plan.Calculations, &resp.Diagnostics)),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	record := getFilterRecord(ctx, req.Private, &resp.Diagnostics)
	var report *costnative.CostReport
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		var err error
		report, err = r.client.UpdateCostReport(ctx, id, body, condition)
		return err
	}, func() (string, bool, error) {
		etag, read, err := r.readAgain(ctx, id, state, record, &resp.Diagnostics)
		if err != nil || sameAttributes(read, state) {
			return etag, err == nil, err
		}
		reset, err := r.resetByReplacingItsMetric(ctx, plan, state, read)
		return etag, reset, err
	})
	if changedOutsideTerraform(err, &resp.Diagnostics, "Cost report", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update cost report", err)
		return
	}

	kept, diags := mapCostReportToModel(ctx, r.client, filterMemory{record: record, written: true}, report, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, report.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

// readAgain reads the report for retryWhenUnchanged: its version, and how it reads over what Terraform
// had. Restricting the report or changing who it is shared with moves its version without changing
// any of that.
func (r *CostReportResource) readAgain(
	ctx context.Context, id string, before CostReportResourceModel, record filterRecord, diags *diag.Diagnostics,
) (string, CostReportResourceModel, error) {
	report, err := r.client.GetCostReport(ctx, id)
	if err != nil {
		return "", before, err
	}
	if _, d := mapCostReportToModel(ctx, r.client, filterMemory{record: record}, report, &before); d.HasError() {
		diags.Append(d...)
		return "", before, errNotCompared
	}
	return report.ETag, before, nil
}

// resetByReplacingItsMetric reports whether read differs from state only by its unit cost, which the
// API removes from a report whose business metric is deleted, while the plan moves the report off that
// metric and the metric no longer exists. An apply that replaces the metric deletes it before this
// update, so that change is the apply's own, and refusing it would fail every such apply. A report whose
// unit cost someone removed reads the same, so only the metric being gone tells the two apart.
func (r *CostReportResource) resetByReplacingItsMetric(ctx context.Context, plan, state, read CostReportResourceModel) (bool, error) {
	held, ok := state.UnitCost.Attributes()["business_metric_id"].(types.String)
	if !ok || !read.UnitCost.IsNull() || held.Equal(plan.UnitCost.Attributes()["business_metric_id"]) {
		return false, nil
	}
	state.UnitCost = read.UnitCost
	if !sameAttributes(read, state) {
		return false, nil
	}
	_, err := r.client.GetBusinessMetric(ctx, held.ValueString())
	if costnative.IsNotFound(err) {
		return true, nil
	}
	return false, err
}

func (r *CostReportResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CostReportResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	record := getFilterRecord(ctx, req.Private, &resp.Diagnostics)
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteCostReport(ctx, id, condition)
	}, func() (string, bool, error) {
		etag, read, err := r.readAgain(ctx, id, state, record, &resp.Diagnostics)
		return etag, err == nil && sameAttributes(read, state), err
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Cost report", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete cost report", err)
	}
}

func (r *CostReportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "crp_")
}

func mapCostReportToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, report *costnative.CostReport, model *CostReportResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}
	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, report.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the cost report filter", err)
		return kept, diags
	}

	model.ID = types.StringValue(report.ID)
	model.WorkspaceID = types.StringValue(report.WorkspaceID)
	model.Name = sameTrimmed(model.Name, report.Name)
	model.FolderID = optionalString(report.FolderID)
	model.Filter = filter
	model.SavedFilterID = optionalString(report.SavedFilterID)
	model.GroupBy = groupingList(report.GroupBy)
	model.DateRange = types.StringValue(string(report.DateRange))
	model.StartDate = optionalString(report.StartDate)
	model.EndDate = optionalString(report.EndDate)
	model.Granularity = types.StringValue(string(report.Granularity))
	model.Chart = costReportChart(string(report.ChartType), string(report.ChartAxis), string(report.ChartValues))
	model.Calculations = calculationsList(report.Calculations)
	model.CreatedAt = timeText(report.CreatedAt)

	settings := report.Settings
	model.CostBasis = types.StringValue(string(settings.CostBasis))
	model.SharedCostDisplay = types.StringValue(string(settings.SharedCostDisplay))
	model.IncludeCredits = types.BoolValue(settings.IncludeCredits)
	model.ShowEstimates = types.BoolValue(settings.ShowEstimates)
	model.IncludeRefunds = types.BoolValue(settings.IncludeRefunds)
	model.IncludeTax = types.BoolValue(settings.IncludeTax)
	model.Measure = types.StringValue(string(settings.Measure))
	model.CountOf = types.ObjectNull(costReportGroupingAttrTypes)
	if settings.CountOf != nil {
		model.CountOf = groupingObject(string(settings.CountOf.Dimension), settings.CountOf.Key)
	}
	model.Series = costReportSeriesList(ctx, client, memory, kept, model.Series, settings.Series, &diags)
	model.Formula = sameOptionalTrimmed(model.Formula, settings.Formula)
	model.Comparison = costReportComparisonObject(settings.Comparison)
	model.Forecast = switchedOn(settings.ShowForecast, "by_group", settings.ForecastByGroup)
	model.ChangePoints = switchedOn(settings.ShowChangePoints, "ignore_weekends", settings.ChangePointsIgnoreWeekends)
	model.UnitCost = costReportUnitCostObject(ctx, model.UnitCost, settings.UnitCost, &diags)
	return kept, diags
}

// plannedCalculations is the configured calculations as a request takes them, nil without any.
func plannedCalculations(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.CostReportCalculationRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var models []CostReportCalculationModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	calculations := make([]costnative.CostReportCalculationRequest, len(models))
	for i, calculation := range models {
		calculations[i] = costnative.CostReportCalculationRequest{
			CalculationID: calculation.CalculationID.ValueString(), IsOnChart: knownBool(calculation.IsOnChart),
		}
	}
	return &calculations
}

// calculationsList is the report's calculations, null when it has none, as an unset attribute reads.
func calculationsList(stored []costnative.CostReportCalculation) types.List {
	if len(stored) == 0 {
		return types.ListNull(costReportCalculationType)
	}
	elements := make([]attr.Value, len(stored))
	for i, calculation := range stored {
		elements[i] = types.ObjectValueMust(costReportCalculationAttrTypes, map[string]attr.Value{
			"calculation_id": types.StringValue(calculation.CalculationID),
			"is_on_chart":    types.BoolValue(calculation.IsOnChart),
		})
	}
	return types.ListValueMust(costReportCalculationType, elements)
}
