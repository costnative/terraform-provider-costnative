package resources

import (
	"context"
	"fmt"
	"reflect"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/objectvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                   = &DashboardWidgetResource{}
	_ resource.ResourceWithConfigure      = &DashboardWidgetResource{}
	_ resource.ResourceWithModifyPlan     = &DashboardWidgetResource{}
	_ resource.ResourceWithImportState    = &DashboardWidgetResource{}
	_ resource.ResourceWithValidateConfig = &DashboardWidgetResource{}
)

// The API's limits on a widget.
const (
	widgetMaxTitle        = 200
	widgetGridColumns     = 12
	widgetMaxContent      = 10000
	widgetMaxChartGroups  = 8
	widgetMaxTableGroups  = 100
	widgetMaxDecimals     = 4
	widgetMaxChangeLevels = 4
	widgetMinChangeRows   = 5
	widgetMaxChangeRows   = 20
)

// DashboardWidgetResource manages one widget of a dashboard: a saved cost report, a budget, a saved
// savings view or text.
type DashboardWidgetResource struct {
	managed
}

// DashboardWidgetResourceModel holds what the widget shows in the one of its four blocks that is set.
type DashboardWidgetResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	DashboardID types.String `tfsdk:"dashboard_id"`
	Title       types.String `tfsdk:"title"`
	Position    types.Object `tfsdk:"position"`
	CostReport  types.Object `tfsdk:"cost_report"`
	Budget      types.Object `tfsdk:"budget"`
	SavingsView types.Object `tfsdk:"savings_view"`
	Text        types.Object `tfsdk:"text"`
}

type widgetPositionModel struct {
	X      types.Int64 `tfsdk:"x"`
	Y      types.Int64 `tfsdk:"y"`
	Width  types.Int64 `tfsdk:"width"`
	Height types.Int64 `tfsdk:"height"`
}

var widgetPositionAttrTypes = map[string]attr.Type{
	"x":      types.Int64Type,
	"y":      types.Int64Type,
	"width":  types.Int64Type,
	"height": types.Int64Type,
}

type widgetCostReportModel struct {
	CostReportID         types.String `tfsdk:"cost_report_id"`
	Display              types.String `tfsdk:"display"`
	Palette              types.String `tfsdk:"palette"`
	UseDashboardGrouping types.Bool   `tfsdk:"use_dashboard_grouping"`
	KPI                  types.Object `tfsdk:"kpi"`
	Table                types.Object `tfsdk:"table"`
	Chart                types.Object `tfsdk:"chart"`
	Changes              types.Object `tfsdk:"changes"`
	Range                types.Object `tfsdk:"range"`
}

var widgetCostReportAttrTypes = map[string]attr.Type{
	"cost_report_id":         types.StringType,
	"display":                types.StringType,
	"palette":                types.StringType,
	"use_dashboard_grouping": types.BoolType,
	"kpi":                    types.ObjectType{AttrTypes: widgetKPIAttrTypes},
	"table":                  types.ObjectType{AttrTypes: widgetTableAttrTypes},
	"chart":                  types.ObjectType{AttrTypes: widgetChartAttrTypes},
	"changes":                types.ObjectType{AttrTypes: widgetChangesAttrTypes},
	"range":                  types.ObjectType{AttrTypes: widgetRangeAttrTypes},
}

type widgetKPIModel struct {
	Figure        types.String `tfsdk:"figure"`
	CalculationID types.String `tfsdk:"calculation_id"`
}

var widgetKPIAttrTypes = map[string]attr.Type{
	"figure":         types.StringType,
	"calculation_id": types.StringType,
}

type widgetTableModel struct {
	View              types.String `tfsdk:"view"`
	Sort              types.String `tfsdk:"sort"`
	SortDirection     types.String `tfsdk:"sort_direction"`
	Limit             types.Int64  `tfsdk:"limit"`
	Decimals          types.Int64  `tfsdk:"decimals"`
	HideEmptyRows     types.Bool   `tfsdk:"hide_empty_rows"`
	ShowPreviousCost  types.Bool   `tfsdk:"show_previous_cost"`
	ShowChange        types.Bool   `tfsdk:"show_change"`
	ShowChangePercent types.Bool   `tfsdk:"show_change_percent"`
}

var widgetTableAttrTypes = map[string]attr.Type{
	"view":                types.StringType,
	"sort":                types.StringType,
	"sort_direction":      types.StringType,
	"limit":               types.Int64Type,
	"decimals":            types.Int64Type,
	"hide_empty_rows":     types.BoolType,
	"show_previous_cost":  types.BoolType,
	"show_change":         types.BoolType,
	"show_change_percent": types.BoolType,
}

type widgetChartModel struct {
	ShowLegend types.Bool  `tfsdk:"show_legend"`
	Limit      types.Int64 `tfsdk:"limit"`
}

var widgetChartAttrTypes = map[string]attr.Type{
	"show_legend": types.BoolType,
	"limit":       types.Int64Type,
}

type widgetChangesModel struct {
	GroupBy    types.List    `tfsdk:"group_by"`
	Limit      types.Int64   `tfsdk:"limit"`
	MinAmount  types.String  `tfsdk:"min_amount"`
	MinPercent types.Float64 `tfsdk:"min_percent"`
	Direction  types.String  `tfsdk:"direction"`
	Layout     types.String  `tfsdk:"layout"`
}

var widgetChangesAttrTypes = map[string]attr.Type{
	"group_by":    types.ListType{ElemType: costReportGroupingType},
	"limit":       types.Int64Type,
	"min_amount":  types.StringType,
	"min_percent": types.Float64Type,
	"direction":   types.StringType,
	"layout":      types.StringType,
}

type widgetRangeModel struct {
	DateRange      types.String `tfsdk:"date_range"`
	StartDate      types.String `tfsdk:"start_date"`
	EndDate        types.String `tfsdk:"end_date"`
	Granularity    types.String `tfsdk:"granularity"`
	ComparisonMode types.String `tfsdk:"comparison_mode"`
}

var widgetRangeAttrTypes = map[string]attr.Type{
	"date_range":      types.StringType,
	"start_date":      types.StringType,
	"end_date":        types.StringType,
	"granularity":     types.StringType,
	"comparison_mode": types.StringType,
}

type widgetBudgetModel struct {
	BudgetID types.String `tfsdk:"budget_id"`
	Display  types.String `tfsdk:"display"`
}

var widgetBudgetAttrTypes = map[string]attr.Type{
	"budget_id": types.StringType,
	"display":   types.StringType,
}

type widgetSavingsViewModel struct {
	SavingsViewID types.String `tfsdk:"savings_view_id"`
	Display       types.String `tfsdk:"display"`
}

var widgetSavingsViewAttrTypes = map[string]attr.Type{
	"savings_view_id": types.StringType,
	"display":         types.StringType,
}

type widgetTextModel struct {
	Content types.String `tfsdk:"content"`
}

var widgetTextAttrTypes = map[string]attr.Type{"content": types.StringType}

func NewDashboardWidgetResource() resource.Resource {
	return &DashboardWidgetResource{managed{name: "dashboard_widget", restrictable: true, needs: Needs{
		Create: []costnative.APITokenCapability{
			costnative.APITokenCapabilityViewCostReports, costnative.APITokenCapabilityUpdateDashboard,
		},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewDashboards},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateDashboard},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateDashboard},
		// The create of a widget that names one needs them, and changing either ID recreates the widget;
		// turning a budget widget into a table needs viewBudgets again.
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityViewBudgets, Sent: sentWithBudgetLines},
			{
				Capability: costnative.APITokenCapabilityViewSavingsFindings,
				Sent:       sentWhenSet(path.Root("savings_view").AtName("savings_view_id")),
			},
		},
	}}}
}

// sentWithBudgetLines is the create of a budget widget, and the update that turns one into a table:
// one already a table is updated without reading its budget's lines again.
func sentWithBudgetLines(ctx context.Context, req resource.ModifyPlanRequest, creating bool) (bool, diag.Diagnostics) {
	budgetID, display := path.Root("budget").AtName("budget_id"), path.Root("budget").AtName("display")
	sent, diags := sentWhenSet(budgetID)(ctx, req, creating)
	if creating || sent || diags.HasError() {
		return sent, diags
	}
	const table = string(costnative.WidgetDisplayTable)
	var budget, planned, stored types.String
	diags.Append(req.Plan.GetAttribute(ctx, budgetID, &budget)...)
	diags.Append(req.Plan.GetAttribute(ctx, display, &planned)...)
	diags.Append(req.State.GetAttribute(ctx, display, &stored)...)
	if diags.HasError() || budget.IsNull() || stored.ValueString() == table {
		return false, diags
	}
	return planned.IsUnknown() || planned.ValueString() == table, diags
}

// replacesWithAnother recreates the widget when a block appears or goes, or names another object by the
// ID at idName, empty for text: the API never changes what a widget shows. It sits on the block because the token check
// does not run a nested attribute's modifiers.
func replacesWithAnother(idName string) planmodifier.Object {
	const description = "Showing something else recreates the widget."
	return objectplanmodifier.RequiresReplaceIf(
		func(_ context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
			before, after := req.StateValue.Attributes()[idName], req.PlanValue.Attributes()[idName]
			resp.RequiresReplace = req.StateValue.IsNull() != req.PlanValue.IsNull() ||
				before != nil && after != nil && !before.Equal(after)
		}, description, description)
}

// shownIDAttribute is the ID of what a widget shows.
func shownIDAttribute(description, prefix string) schema.StringAttribute {
	return schema.StringAttribute{
		Required:    true,
		Description: description + " Another one recreates the widget.",
		Validators:  []validator.String{validators.TokenPrefix(prefix)},
	}
}

func (r *DashboardWidgetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages one widget of a Costnative dashboard. It shows exactly one of a saved cost report, a budget, " +
			"a savings view and text, each in its own block. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Widget ID."),
			"workspace_id": workspaceIDOfObjectAttribute("dashboard"),
			"dashboard_id": schema.StringAttribute{
				Required:      true,
				Description:   "ID of the dashboard the widget is on. Another one recreates the widget.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{validators.TokenPrefix("dsh_")},
			},
			"title": schema.StringAttribute{
				Required:    true,
				Description: "Widget title.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, widgetMaxTitle)},
			},
			"position": schema.SingleNestedAttribute{
				Required:    true,
				Description: "Where the widget sits on the dashboard grid.",
				Attributes: map[string]schema.Attribute{
					"x": schema.Int64Attribute{
						Required:    true,
						Description: "Column the widget starts at, counted from 0. With `width` it stays within the grid's 12 columns.",
						Validators:  []validator.Int64{int64validator.Between(0, widgetGridColumns-1)},
					},
					"y": schema.Int64Attribute{
						Required:    true,
						Description: "Row the widget starts at, counted from 0.",
						Validators:  []validator.Int64{int64validator.AtLeast(0)},
					},
					"width": schema.Int64Attribute{
						Required:    true,
						Description: "Width in grid columns, 1 to 12.",
						Validators:  []validator.Int64{int64validator.Between(1, widgetGridColumns)},
					},
					"height": schema.Int64Attribute{
						Required:    true,
						Description: "Height in grid rows.",
						Validators:  []validator.Int64{int64validator.AtLeast(1)},
					},
				},
			},
			"cost_report": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Shows a saved cost report.",
				PlanModifiers: []planmodifier.Object{replacesWithAnother("cost_report_id")},
				Validators: []validator.Object{objectvalidator.ExactlyOneOf(
					path.MatchRoot("budget"), path.MatchRoot("savings_view"), path.MatchRoot("text"))},
				Attributes: widgetCostReportAttributes(),
			},
			"budget": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Shows how a budget stands. Deleting the budget removes the widget.",
				PlanModifiers: []planmodifier.Object{replacesWithAnother("budget_id")},
				Attributes: map[string]schema.Attribute{
					"budget_id": shownIDAttribute("ID of the budget.", "bud_"),
					"display": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Default:     stringdefault.StaticString(string(costnative.WidgetDisplayKPI)),
						Description: "`kpi`, or `table` for the lines the budget is split into. Defaults to `kpi`.",
						Validators:  []validator.String{oneOf(costnative.WidgetDisplayKPI, costnative.WidgetDisplayTable)},
					},
				},
			},
			"savings_view": schema.SingleNestedAttribute{
				Optional: true,
				Description: "Shows a savings view of the savings queue: what each reader may see of its savings findings, whatever the " +
					"dashboard's dates and filter. Deleting the view removes the widget.",
				PlanModifiers: []planmodifier.Object{replacesWithAnother("savings_view_id")},
				Attributes: map[string]schema.Attribute{
					"savings_view_id": shownIDAttribute("ID of the savings view, as a `costnative_savings_view`'s `id`.", "svw_"),
					"display": schema.StringAttribute{
						Optional:    true,
						Computed:    true,
						Default:     stringdefault.StaticString(string(costnative.WidgetDisplayTable)),
						Description: "`table` or `kpi`. Defaults to `table`.",
						Validators:  []validator.String{oneOf(costnative.WidgetDisplayTable, costnative.WidgetDisplayKPI)},
					},
				},
			},
			"text": schema.SingleNestedAttribute{
				Optional:      true,
				Description:   "Shows text.",
				PlanModifiers: []planmodifier.Object{replacesWithAnother("")},
				Attributes: map[string]schema.Attribute{
					"content": schema.StringAttribute{
						Required:    true,
						Description: "The text, at most 10,000 characters, rendered as markdown emphasis without HTML.",
						Validators:  []validator.String{validators.UTF16LengthBetween(1, widgetMaxContent)},
					},
				},
			},
		},
	}
}

func widgetCostReportAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"cost_report_id": shownIDAttribute("ID of the cost report.", "crp_"),
		"display": schema.StringAttribute{
			Optional: true,
			Computed: true,
			Default:  stringdefault.StaticString(string(costnative.WidgetDisplayChart)),
			Description: "`chart`, `table`, `kpi`, or `changes` for what rose and fell against the period the widget compares " +
				"with. Defaults to `chart`. Each display reads its own block below, and the others are kept.",
			Validators: []validator.String{oneOf(costnative.WidgetDisplayChart, costnative.WidgetDisplayTable,
				costnative.WidgetDisplayKPI, costnative.WidgetDisplayChanges)},
		},
		"palette": schema.StringAttribute{
			Optional:    true,
			Description: "The colours the chart draws in: `default`, `muted`, `vivid` or `monochrome`. Unset draws `default`.",
			Validators: []validator.String{oneOf(costnative.ChartPaletteDefault, costnative.ChartPaletteMuted,
				costnative.ChartPaletteVivid, costnative.ChartPaletteMonochrome)},
		},
		"use_dashboard_grouping": schema.BoolAttribute{
			Optional: true,
			Computed: true,
			Default:  booldefault.StaticBool(false),
			Description: "Read the report by the dashboard's `group_by` in place of its own, on the dashboard, its share link and " +
				"its digest alike. Defaults to false.",
		},
		"kpi": schema.SingleNestedAttribute{
			Optional:    true,
			Description: "What the `kpi` display shows. Unset shows the total.",
			Attributes: map[string]schema.Attribute{
				"figure": schema.StringAttribute{
					Required: true,
					Description: "`total`, `average` for the total per bin of the window, `formula` for the report's formula, `unitCost` " +
						"for its unit cost, `calculation` for the calculation `calculation_id` names, or `forecast` for where the " +
						"report's cost lands at the end of the current month, whatever the range.",
					Validators: []validator.String{oneOf(costnative.KPIFigureTotal, costnative.KPIFigureAverage,
						costnative.KPIFigureFormula, costnative.KPIFigureUnitCost, costnative.KPIFigureCalculation,
						costnative.KPIFigureForecast)},
				},
				"calculation_id": schema.StringAttribute{
					Optional: true,
					Description: "The calculation of the dashboard's workspace a `figure` of `calculation` shows, whether or not the " +
						"report reads it. Required with that figure and allowed with no other. A calculation a KPI shows cannot be deleted.",
					Validators: []validator.String{validators.TokenPrefix("clc_")},
				},
			},
		},
		"table": schema.SingleNestedAttribute{
			Optional: true,
			Description: "How the `table` display lays out its rows. `view` applies to every table, the rest to the `group` view " +
				"alone. An argument left out reads as the default table.",
			Attributes: map[string]schema.Attribute{
				"view": schema.StringAttribute{
					Optional: true,
					Description: "`group` for each group beside the previous period, `period` for one column per period, or `rows` for " +
						"the rows by date. Unset draws `group`.",
					Validators: []validator.String{oneOf(costnative.WidgetTableViewGroup, costnative.WidgetTableViewPeriod,
						costnative.WidgetTableViewRows)},
				},
				"sort": schema.StringAttribute{
					Optional:    true,
					Description: "The column the groups are ordered by: `cost`, `change`, `changePercent` or `name`. Unset orders by `cost`.",
					Validators: []validator.String{oneOf(costnative.WidgetTableSortCost, costnative.WidgetTableSortChange,
						costnative.WidgetTableSortChangePercent, costnative.WidgetTableSortName)},
				},
				"sort_direction": schema.StringAttribute{
					Optional:    true,
					Description: "`ascending` or `descending`. Unset is `descending`.",
					Validators:  []validator.String{oneOf(costnative.SortDirectionAscending, costnative.SortDirectionDescending)},
				},
				"limit": schema.Int64Attribute{
					Optional: true,
					Description: fmt.Sprintf("The groups shown, 1 to %d, the rest folded into Other for each currency. Unset shows "+
						"every group.", widgetMaxTableGroups),
					Validators: []validator.Int64{int64validator.Between(1, widgetMaxTableGroups)},
				},
				"decimals": schema.Int64Attribute{
					Optional:    true,
					Description: fmt.Sprintf("The decimal places each figure shows, 0 to %d. Unset uses the currency's own.", widgetMaxDecimals),
					Validators:  []validator.Int64{int64validator.Between(0, widgetMaxDecimals)},
				},
				"hide_empty_rows":     schema.BoolAttribute{Optional: true, Description: "Leave out a group whose cost is zero."},
				"show_previous_cost":  schema.BoolAttribute{Optional: true, Description: "Add the previous period's cost."},
				"show_change":         schema.BoolAttribute{Optional: true, Description: "Add the change from the previous period."},
				"show_change_percent": schema.BoolAttribute{Optional: true, Description: "Add that change in percent."},
			},
		},
		"chart": schema.SingleNestedAttribute{
			Optional:    true,
			Description: "How the `chart` display draws. An argument left out reads as the default chart.",
			Attributes: map[string]schema.Attribute{
				"show_legend": schema.BoolAttribute{Optional: true, Description: "Draw the legend. Unset draws it."},
				"limit": schema.Int64Attribute{
					Optional: true,
					Description: fmt.Sprintf("The groups the chart names, 1 to %d, the rest folded into Other. Unset names %d.",
						widgetMaxChartGroups, widgetMaxChartGroups),
					Validators: []validator.Int64{int64validator.Between(1, widgetMaxChartGroups)},
				},
			},
		},
		"changes": schema.SingleNestedAttribute{
			Optional: true,
			Description: "What the `changes` display lists. An argument left out reads as the default: the grouping the widget is " +
				"read with, ten rows a direction, every movement, both directions and the tree.",
			Attributes: map[string]schema.Attribute{
				"group_by": schema.ListNestedAttribute{
					Optional: true,
					Description: fmt.Sprintf("The levels, outermost first, 1 to %d of them. Unset reads the grouping the widget is "+
						"read with, or service and account where it has none.", widgetMaxChangeLevels),
					NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
					Validators:   []validator.List{listvalidator.SizeBetween(1, widgetMaxChangeLevels)},
				},
				"limit": schema.Int64Attribute{
					Optional: true,
					Description: fmt.Sprintf("The first level's rows in each direction, %d to %d. Unset lists ten.",
						widgetMinChangeRows, widgetMaxChangeRows),
					Validators: []validator.Int64{int64validator.Between(widgetMinChangeRows, widgetMaxChangeRows)},
				},
				"min_amount": schema.StringAttribute{
					Optional:    true,
					Description: "The smallest movement listed, in the report's currency, as a decimal string.",
					Validators:  []validator.String{nonNegativeDecimal()},
				},
				"min_percent": schema.Float64Attribute{
					Optional:    true,
					Description: "The smallest movement listed, in percent of the cost before.",
					Validators:  []validator.Float64{float64validator.AtLeast(0)},
				},
				"direction": schema.StringAttribute{
					Optional:    true,
					Description: "The movements listed: one of " + spelled(changeDirections) + ". Unset lists both.",
					Validators:  []validator.String{oneOf(changeDirections...)},
				},
				"layout": schema.StringAttribute{
					Optional:    true,
					Description: "`tree`, or `table` for the deepest level's rows by their full path. Unset draws the tree.",
					Validators:  []validator.String{oneOf(costnative.ChangeLayoutTree, costnative.ChangeLayoutTable)},
				},
			},
		},
		"range": schema.SingleNestedAttribute{
			Optional: true,
			Description: "What the widget reads in place of the dashboard's window, bin and comparison, on the dashboard, its share " +
				"link and its digest alike. An argument left out follows the dashboard, or for the comparison the report.",
			Attributes: map[string]schema.Attribute{
				"date_range": schema.StringAttribute{
					Optional:    true,
					Description: "The window: one of " + spelled(dateRanges) + ".",
					Validators:  []validator.String{oneOf(dateRanges...)},
				},
				"start_date": schema.StringAttribute{
					Optional:    true,
					Description: "First day (YYYY-MM-DD), required with a `date_range` of `custom` and refused with any other.",
					Validators:  []validator.String{validators.Date()},
				},
				"end_date": schema.StringAttribute{
					Optional:    true,
					Description: "Last day (YYYY-MM-DD), required with a `date_range` of `custom` and refused with any other.",
					Validators:  []validator.String{validators.Date(), validators.NotBefore("start_date")},
				},
				"granularity": schema.StringAttribute{
					Optional: true,
					Description: "The bin: one of " + spelled(granularities) + ". `hour` reads the UTC hours of the connections that " +
						"keep hourly cost.",
					Validators: []validator.String{oneOf(granularities...)},
				},
				"comparison_mode": comparisonModeAttribute("The earlier period the widget compares with. Unset keeps the report's comparison."),
			},
		},
	}
}

// ValidateConfig holds the widget to the grid's columns, a KPI's calculation to the figure that shows one,
// the levels of a widget's changes to the grouping rules, and the days of its range to a custom window.
func (r *DashboardWidgetResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config DashboardWidgetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if isSet(config.Position) {
		position := objectAs[widgetPositionModel](ctx, config.Position, &resp.Diagnostics)
		if x, w := position.X.ValueInt64(), position.Width.ValueInt64(); x < widgetGridColumns && w <= widgetGridColumns && x+w > widgetGridColumns {
			resp.Diagnostics.AddAttributeError(path.Root("position").AtName("width"), "Widget past the grid",
				fmt.Sprintf("A widget %d columns wide from column %d ends past the dashboard's %d columns.", w, x, widgetGridColumns))
		}
	}
	if !isSet(config.CostReport) {
		return
	}
	report := objectAs[widgetCostReportModel](ctx, config.CostReport, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	root := path.Root("cost_report")
	if isSet(report.KPI) {
		kpi, at := objectAs[widgetKPIModel](ctx, report.KPI, &resp.Diagnostics), root.AtName("kpi").AtName("calculation_id")
		// Only checked where both are known: a figure or calculation from a variable is the API's to refuse.
		if !kpi.Figure.IsUnknown() && !kpi.CalculationID.IsUnknown() {
			shows := kpi.Figure.ValueString() == string(costnative.KPIFigureCalculation)
			if shows && kpi.CalculationID.IsNull() {
				resp.Diagnostics.AddAttributeError(at, "Missing calculation_id",
					"A figure of calculation shows the calculation calculation_id names. Set it.")
			}
			if !shows && !kpi.CalculationID.IsNull() {
				resp.Diagnostics.AddAttributeError(at, "Unexpected calculation_id",
					"Only a figure of calculation shows a calculation. Remove calculation_id or set figure to calculation.")
			}
		}
	}
	if isSet(report.Range) {
		window := objectAs[widgetRangeModel](ctx, report.Range, &resp.Diagnostics)
		validateCustomWindow(window.DateRange, window.StartDate, window.EndDate, root.AtName("range"), &resp.Diagnostics)
	}
	if isSet(report.Changes) {
		changes := objectAs[widgetChangesModel](ctx, report.Changes, &resp.Diagnostics)
		if !changes.GroupBy.IsUnknown() {
			validateCostReportGrouping(ctx, changes.GroupBy, root.AtName("changes").AtName("group_by"), &resp.Diagnostics)
		}
	}
}

func (r *DashboardWidgetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DashboardWidgetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	position := objectAs[widgetPositionModel](ctx, plan.Position, &resp.Diagnostics)
	body := costnative.CreateDashboardWidgetRequest{
		Title: plan.Title.ValueString(),
		Position: costnative.WidgetPositionRequest{
			X: knownInt(position.X), Y: knownInt(position.Y), Width: int(position.Width.ValueInt64()), Height: int(position.Height.ValueInt64()),
		},
	}
	switch {
	case isSet(plan.Budget):
		budget := objectAs[widgetBudgetModel](ctx, plan.Budget, &resp.Diagnostics)
		body.Budget = &costnative.BudgetWidgetRequest{
			BudgetID: budget.BudgetID.ValueString(), Display: knownAs[costnative.WidgetDisplay](budget.Display),
		}
	case isSet(plan.SavingsView):
		view := objectAs[widgetSavingsViewModel](ctx, plan.SavingsView, &resp.Diagnostics)
		body.SavingsView = &costnative.SavingsViewWidgetRequest{
			SavingsViewID: view.SavingsViewID.ValueString(), Display: knownAs[costnative.WidgetDisplay](view.Display),
		}
	case isSet(plan.Text):
		text := objectAs[widgetTextModel](ctx, plan.Text, &resp.Diagnostics)
		body.Text = &costnative.TextWidgetRequest{Content: text.Content.ValueString()}
	default:
		report := objectAs[widgetCostReportModel](ctx, plan.CostReport, &resp.Diagnostics)
		body.CostReport = &costnative.CostReportWidgetRequest{
			CostReportID: report.CostReportID.ValueString(), Display: knownAs[costnative.WidgetDisplay](report.Display),
		}
		if options := plannedWidgetOptions(ctx, report, &resp.Diagnostics); options != (costnative.WidgetOptionsRequest{}) {
			body.CostReport.Options = &options
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	widget, err := r.client.CreateDashboardWidget(ctx, plan.DashboardID.ValueString(), body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create dashboard widget", err)
		return
	}

	if diags := mapDashboardWidgetToModel(ctx, widget, &plan); diags.HasError() {
		// Delete addresses a widget through its dashboard, so a widget kept as tainted keeps it too.
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("dashboard_id"), plan.DashboardID)...)
		createdButUnmapped(ctx, resp, widget.ID, widget.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, widget.ETag)...)
}

func (r *DashboardWidgetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DashboardWidgetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	widget, err := r.client.GetDashboardWidget(ctx, state.DashboardID.ValueString(), state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read dashboard widget", err)
		return
	}

	if shown := keptWhileNotShared(ctx, widget, &state, &resp.Diagnostics); !shown.IsNull() {
		reason := "the cost report is not shared with this token. To read them, share the report with the token's creator, or " +
			"use a token of an Owner or a service token, which read every restricted report."
		if widget.Type == costnative.WidgetTypeSavingsView {
			reason = fmt.Sprintf("this token lacks the capability %s, which reading them takes.",
				costnative.APITokenCapabilityViewSavingsFindings)
		}
		resp.Diagnostics.AddWarning("Dashboard widget kept as last read", fmt.Sprintf("Dashboard widget %s shows %s. The API "+
			"leaves out its title and settings, which stay in state as last read, because %s", widget.ID, shown.ValueString(), reason))
	}
	resp.Diagnostics.Append(mapDashboardWidgetToModel(ctx, widget, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, widget.ETag)...)
}

func (r *DashboardWidgetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DashboardWidgetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateDashboardWidgetRequest{Title: whereSet(changed(plan.Title, state.Title, knownString(plan.Title)))}
	if !plan.Position.Equal(state.Position) {
		position := objectAs[widgetPositionModel](ctx, plan.Position, &resp.Diagnostics)
		body.Position = &costnative.UpdateWidgetPositionRequest{
			X: knownInt(position.X), Y: knownInt(position.Y), Width: knownInt(position.Width), Height: knownInt(position.Height),
		}
	}
	// A change of kind recreates the widget, so the plan and the state hold the same block here.
	switch {
	case isSet(plan.Budget):
		now := objectAs[widgetBudgetModel](ctx, plan.Budget, &resp.Diagnostics)
		before := objectAs[widgetBudgetModel](ctx, state.Budget, &resp.Diagnostics)
		if display := changed(now.Display, before.Display, knownAs[costnative.WidgetDisplay](now.Display)); display != nil {
			body.Budget = costnative.Value(costnative.UpdateBudgetWidgetRequest{Display: display})
		}
	case isSet(plan.SavingsView):
		now := objectAs[widgetSavingsViewModel](ctx, plan.SavingsView, &resp.Diagnostics)
		before := objectAs[widgetSavingsViewModel](ctx, state.SavingsView, &resp.Diagnostics)
		if display := changed(now.Display, before.Display, knownAs[costnative.WidgetDisplay](now.Display)); display != nil {
			body.SavingsView = costnative.Value(costnative.UpdateSavingsViewWidgetRequest{Display: display})
		}
	case isSet(plan.Text):
		now := objectAs[widgetTextModel](ctx, plan.Text, &resp.Diagnostics)
		before := objectAs[widgetTextModel](ctx, state.Text, &resp.Diagnostics)
		if content := changed(now.Content, before.Content, knownString(now.Content)); content != nil {
			body.Text = costnative.Value(costnative.UpdateTextWidgetRequest{Content: content})
		}
	default:
		now := objectAs[widgetCostReportModel](ctx, plan.CostReport, &resp.Diagnostics)
		before := objectAs[widgetCostReportModel](ctx, state.CostReport, &resp.Diagnostics)
		report := costnative.UpdateCostReportWidgetRequest{
			Display: changed(now.Display, before.Display, knownAs[costnative.WidgetDisplay](now.Display)),
		}
		if options := changedWidgetOptions(ctx, now, before, &resp.Diagnostics); !reflect.ValueOf(options).IsZero() {
			report.Options = costnative.Value(options)
		}
		if !reflect.ValueOf(report).IsZero() {
			body.CostReport = costnative.Value(report)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	widget, err := r.client.UpdateDashboardWidget(ctx, state.DashboardID.ValueString(), state.ID.ValueString(), body,
		ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Dashboard widget", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update dashboard widget", err)
		return
	}

	resp.Diagnostics.Append(mapDashboardWidgetToModel(ctx, widget, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, widget.ETag)...)
}

func (r *DashboardWidgetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DashboardWidgetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteDashboardWidget(ctx, state.DashboardID.ValueString(), state.ID.ValueString(),
		ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Dashboard widget", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete dashboard widget", err)
	}
}

// ImportState takes "<dashboard ID>:<widget ID>": a widget is addressed through its dashboard.
func (r *DashboardWidgetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByParts(ctx, req, resp, importPart{"dashboard_id", "dsh_"}, importPart{"id", "wdg_"})
}

// isSet is whether an object has a value: neither null nor still unknown.
func isSet(object types.Object) bool { return !object.IsNull() && !object.IsUnknown() }

// objectAs is an object as its model, the zero model of one that has no value.
func objectAs[T any](ctx context.Context, object types.Object, diags *diag.Diagnostics) T {
	var model T
	if isSet(object) {
		diags.Append(object.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	}
	return model
}

// plannedWidgetOptions is what a new report widget is drawn with, zero where the plan sets nothing.
func plannedWidgetOptions(ctx context.Context, report widgetCostReportModel, diags *diag.Diagnostics) costnative.WidgetOptionsRequest {
	options := costnative.WidgetOptionsRequest{Palette: knownAs[costnative.ChartPalette](report.Palette)}
	if report.UseDashboardGrouping.ValueBool() {
		options.UseDashboardGrouping = knownBool(report.UseDashboardGrouping)
	}
	if isSet(report.KPI) {
		kpi := objectAs[widgetKPIModel](ctx, report.KPI, diags)
		options.KPI = &costnative.WidgetKPIOptionsRequest{
			Figure: knownAs[costnative.KPIFigure](kpi.Figure), CalculationID: knownString(kpi.CalculationID),
		}
	}
	if isSet(report.Table) {
		table := objectAs[widgetTableModel](ctx, report.Table, diags)
		options.Table = &costnative.WidgetTableOptionsRequest{
			View:              knownAs[costnative.WidgetTableView](table.View),
			Sort:              knownAs[costnative.WidgetTableSort](table.Sort),
			SortDirection:     knownAs[costnative.SortDirection](table.SortDirection),
			Limit:             knownInt(table.Limit),
			Decimals:          knownInt(table.Decimals),
			HideEmptyRows:     knownBool(table.HideEmptyRows),
			ShowPreviousCost:  knownBool(table.ShowPreviousCost),
			ShowChange:        knownBool(table.ShowChange),
			ShowChangePercent: knownBool(table.ShowChangePercent),
		}
	}
	if isSet(report.Chart) {
		chart := objectAs[widgetChartModel](ctx, report.Chart, diags)
		options.Chart = &costnative.WidgetChartOptionsRequest{ShowLegend: knownBool(chart.ShowLegend), Limit: knownInt(chart.Limit)}
	}
	if isSet(report.Changes) {
		changes := objectAs[widgetChangesModel](ctx, report.Changes, diags)
		options.Changes = &costnative.WidgetChangesOptionsRequest{
			GroupBy:    plannedGrouping(ctx, changes.GroupBy, diags),
			Limit:      knownInt(changes.Limit),
			MinAmount:  knownDecimal(changes.MinAmount),
			MinPercent: knownFloat(changes.MinPercent),
			Direction:  knownAs[costnative.ChangeDirection](changes.Direction),
			Layout:     knownAs[costnative.ChangeLayout](changes.Layout),
		}
	}
	if isSet(report.Range) {
		window := objectAs[widgetRangeModel](ctx, report.Range, diags)
		options.Range = &costnative.WidgetRangeRequest{
			DateRange:      knownAs[costnative.DateRange](window.DateRange),
			StartDate:      knownString(window.StartDate),
			EndDate:        knownString(window.EndDate),
			Granularity:    knownAs[costnative.Granularity](window.Granularity),
			ComparisonMode: knownAs[costnative.ComparisonMode](window.ComparisonMode),
		}
	}
	return options
}

// changedWidgetOptions is what an update changes of a report widget's options. A block that changed is
// sent with every argument, null where the plan has none, so it ends as the configuration has it.
func changedWidgetOptions(ctx context.Context, now, before widgetCostReportModel, diags *diag.Diagnostics) costnative.UpdateWidgetOptionsRequest {
	planned := plannedWidgetOptions(ctx, now, diags)
	options := costnative.UpdateWidgetOptionsRequest{Palette: changedOrNull(now.Palette, before.Palette, planned.Palette)}
	if !now.UseDashboardGrouping.Equal(before.UseDashboardGrouping) {
		options.UseDashboardGrouping = costnative.Value(now.UseDashboardGrouping.ValueBool())
	}
	if kpi := planned.KPI; !now.KPI.Equal(before.KPI) {
		options.KPI = costnative.Null[costnative.UpdateWidgetKPIOptionsRequest]()
		if kpi != nil {
			options.KPI = costnative.Value(costnative.UpdateWidgetKPIOptionsRequest{
				Figure: orNull(kpi.Figure), CalculationID: orNull(kpi.CalculationID),
			})
		}
	}
	if table := planned.Table; !now.Table.Equal(before.Table) {
		options.Table = costnative.Null[costnative.UpdateWidgetTableOptionsRequest]()
		if table != nil {
			options.Table = costnative.Value(costnative.UpdateWidgetTableOptionsRequest{
				View:              orNull(table.View),
				Sort:              orNull(table.Sort),
				SortDirection:     orNull(table.SortDirection),
				Limit:             orNull(table.Limit),
				Decimals:          orNull(table.Decimals),
				HideEmptyRows:     orNull(table.HideEmptyRows),
				ShowPreviousCost:  orNull(table.ShowPreviousCost),
				ShowChange:        orNull(table.ShowChange),
				ShowChangePercent: orNull(table.ShowChangePercent),
			})
		}
	}
	if chart := planned.Chart; !now.Chart.Equal(before.Chart) {
		options.Chart = costnative.Null[costnative.UpdateWidgetChartOptionsRequest]()
		if chart != nil {
			options.Chart = costnative.Value(costnative.UpdateWidgetChartOptionsRequest{
				ShowLegend: orNull(chart.ShowLegend), Limit: orNull(chart.Limit),
			})
		}
	}
	if changes := planned.Changes; !now.Changes.Equal(before.Changes) {
		options.Changes = costnative.Null[costnative.UpdateWidgetChangesOptionsRequest]()
		if changes != nil {
			options.Changes = costnative.Value(costnative.UpdateWidgetChangesOptionsRequest{
				GroupBy:    orNull(changes.GroupBy),
				Limit:      orNull(changes.Limit),
				MinAmount:  orNull(changes.MinAmount),
				MinPercent: orNull(changes.MinPercent),
				Direction:  orNull(changes.Direction),
				Layout:     orNull(changes.Layout),
			})
		}
	}
	if window := planned.Range; !now.Range.Equal(before.Range) {
		options.Range = costnative.Null[costnative.UpdateWidgetRangeRequest]()
		if window != nil {
			options.Range = costnative.Value(costnative.UpdateWidgetRangeRequest{
				DateRange:      orNull(window.DateRange),
				StartDate:      orNull(window.StartDate),
				EndDate:        orNull(window.EndDate),
				Granularity:    orNull(window.Granularity),
				ComparisonMode: orNull(window.ComparisonMode),
			})
		}
	}
	return options
}

// mapDashboardWidgetToModel records a widget in the model, whose values before the call decide how an
// amount is spelled and whether a block that sets nothing stays.
func mapDashboardWidgetToModel(ctx context.Context, widget *costnative.DashboardWidget, model *DashboardWidgetResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	prior := objectAs[widgetCostReportModel](ctx, model.CostReport, &diags)
	object := func(attrTypes map[string]attr.Type, value any) types.Object {
		mapped, mapping := types.ObjectValueFrom(ctx, attrTypes, value)
		diags.Append(mapping...)
		return mapped
	}

	model.ID = types.StringValue(widget.ID)
	model.WorkspaceID = types.StringValue(widget.WorkspaceID)
	model.Position = object(widgetPositionAttrTypes, widgetPositionModel{
		X: types.Int64Value(int64(widget.Position.X)), Y: types.Int64Value(int64(widget.Position.Y)),
		Width: types.Int64Value(int64(widget.Position.Width)), Height: types.Int64Value(int64(widget.Position.Height)),
	})
	if !keptWhileNotShared(ctx, widget, model, &diags).IsNull() {
		return diags
	}
	model.Title = optionalString(widget.Title)
	model.CostReport, model.Budget = types.ObjectNull(widgetCostReportAttrTypes), types.ObjectNull(widgetBudgetAttrTypes)
	model.SavingsView, model.Text = types.ObjectNull(widgetSavingsViewAttrTypes), types.ObjectNull(widgetTextAttrTypes)

	// An imported widget that shows what the token may not see is answered with its type alone.
	switch widget.Type {
	case costnative.WidgetTypeBudget:
		shown := orElse(widget.Budget, costnative.BudgetWidget{Display: costnative.WidgetDisplayKPI})
		model.Budget = object(widgetBudgetAttrTypes, widgetBudgetModel{
			BudgetID: optionalString(shown.BudgetID), Display: types.StringValue(string(shown.Display)),
		})
	case costnative.WidgetTypeSavingsView:
		shown := orElse(widget.SavingsView, costnative.SavingsViewWidget{Display: costnative.WidgetDisplayTable})
		model.SavingsView = object(widgetSavingsViewAttrTypes, widgetSavingsViewModel{
			SavingsViewID: optionalString(shown.SavingsViewID), Display: types.StringValue(string(shown.Display)),
		})
	case costnative.WidgetTypeText:
		shown := orElse(widget.Text, costnative.TextWidget{})
		model.Text = object(widgetTextAttrTypes, widgetTextModel{Content: types.StringValue(shown.Content)})
	case costnative.WidgetTypeCostReport:
		shown := orElse(widget.CostReport, costnative.CostReportWidget{Display: costnative.WidgetDisplayChart})
		report := widgetReportOptions(ctx, shown.Options, prior, &diags)
		report.CostReportID, report.Display = optionalString(shown.CostReportID), types.StringValue(string(shown.Display))
		model.CostReport = object(widgetCostReportAttrTypes, report)
	default:
		diags.AddError("Unknown widget type",
			fmt.Sprintf("The API answered a widget of type %q, which this version of the provider does not know.", widget.Type))
	}
	return diags
}

// keptWhileNotShared is the ID of what a widget shows, as the model names it, while the API hides that from the
// token, and null for any other widget. The API then answers neither the title nor what the widget shows. Read as
// a change, that plans a replacement, which deletes the live widget for everyone and cannot create it again, so
// the model keeps both. An import names nothing yet and has nothing to keep.
func keptWhileNotShared(ctx context.Context, widget *costnative.DashboardWidget, model *DashboardWidgetResourceModel, diags *diag.Diagnostics) types.String {
	if widget.UnavailableReason == nil || *widget.UnavailableReason != costnative.WidgetUnavailableReasonNotShared {
		return types.StringNull()
	}
	switch widget.Type {
	case costnative.WidgetTypeCostReport:
		return objectAs[widgetCostReportModel](ctx, model.CostReport, diags).CostReportID
	case costnative.WidgetTypeSavingsView:
		return objectAs[widgetSavingsViewModel](ctx, model.SavingsView, diags).SavingsViewID
	default:
		return types.StringNull()
	}
}

// orElse is what value points at, or other where it is nil.
func orElse[T any](value *T, other T) T {
	if value == nil {
		return other
	}
	return *value
}

// widgetReportOptions is a report widget's options as its block holds them.
func widgetReportOptions(ctx context.Context, options costnative.WidgetOptions, prior widgetCostReportModel, diags *diag.Diagnostics) widgetCostReportModel {
	uses := options.UseDashboardGrouping != nil && *options.UseDashboardGrouping
	report := widgetCostReportModel{
		Palette:              optionalString(options.Palette),
		UseDashboardGrouping: types.BoolValue(uses),
		KPI:                  types.ObjectNull(widgetKPIAttrTypes),
		Table:                keptWhileEmpty(prior.Table, widgetTableAttrTypes),
		Chart:                keptWhileEmpty(prior.Chart, widgetChartAttrTypes),
		Changes:              keptWhileEmpty(prior.Changes, widgetChangesAttrTypes),
		Range:                keptWhileEmpty(prior.Range, widgetRangeAttrTypes),
	}
	object := func(attrTypes map[string]attr.Type, value any) types.Object {
		mapped, mapping := types.ObjectValueFrom(ctx, attrTypes, value)
		diags.Append(mapping...)
		return mapped
	}
	if kpi := options.KPI; kpi != nil && kpi.Figure != nil {
		report.KPI = object(widgetKPIAttrTypes, widgetKPIModel{
			Figure: optionalString(kpi.Figure), CalculationID: optionalString(kpi.CalculationID),
		})
	}
	if table := options.Table; table != nil && *table != (costnative.WidgetTableOptions{}) {
		report.Table = object(widgetTableAttrTypes, widgetTableModel{
			View:              optionalString(table.View),
			Sort:              optionalString(table.Sort),
			SortDirection:     optionalString(table.SortDirection),
			Limit:             optionalInt(table.Limit),
			Decimals:          optionalInt(table.Decimals),
			HideEmptyRows:     types.BoolPointerValue(table.HideEmptyRows),
			ShowPreviousCost:  types.BoolPointerValue(table.ShowPreviousCost),
			ShowChange:        types.BoolPointerValue(table.ShowChange),
			ShowChangePercent: types.BoolPointerValue(table.ShowChangePercent),
		})
	}
	if chart := options.Chart; chart != nil && *chart != (costnative.WidgetChartOptions{}) {
		report.Chart = object(widgetChartAttrTypes, widgetChartModel{
			ShowLegend: types.BoolPointerValue(chart.ShowLegend), Limit: optionalInt(chart.Limit),
		})
	}
	if changes := options.Changes; changes != nil && !reflect.ValueOf(*changes).IsZero() {
		before := objectAs[widgetChangesModel](ctx, prior.Changes, diags)
		listed := widgetChangesModel{
			GroupBy:    types.ListNull(costReportGroupingType),
			Limit:      optionalInt(changes.Limit),
			MinPercent: types.Float64PointerValue(changes.MinPercent),
			Direction:  optionalString(changes.Direction),
			Layout:     optionalString(changes.Layout),
		}
		if changes.MinAmount != nil {
			listed.MinAmount = keepDecimal(before.MinAmount, *changes.MinAmount)
		}
		if changes.GroupBy != nil {
			listed.GroupBy = groupingList(changes.GroupBy)
		}
		report.Changes = object(widgetChangesAttrTypes, listed)
	}
	if window := options.Range; window != nil && *window != (costnative.WidgetRange{}) {
		report.Range = object(widgetRangeAttrTypes, widgetRangeModel{
			DateRange:      optionalString(window.DateRange),
			StartDate:      optionalString(window.StartDate),
			EndDate:        optionalString(window.EndDate),
			Granularity:    optionalString(window.Granularity),
			ComparisonMode: optionalString(window.ComparisonMode),
		})
	}
	return report
}

// keptWhileEmpty is a block the API answers nothing for: null, or the configured one when it sets
// nothing itself, which the API does not store and a null in the state would plan again.
func keptWhileEmpty(prior types.Object, attrTypes map[string]attr.Type) types.Object {
	if !isSet(prior) {
		return types.ObjectNull(attrTypes)
	}
	for _, value := range prior.Attributes() {
		if !value.IsNull() {
			return types.ObjectNull(attrTypes)
		}
	}
	return prior
}
