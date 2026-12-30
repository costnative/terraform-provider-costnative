package resources

import (
	"context"
	"regexp"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	chartTypes = []costnative.ChartType{
		costnative.ChartTypeLine, costnative.ChartTypeBar, costnative.ChartTypeStackedBar, costnative.ChartTypeArea,
		costnative.ChartTypePie, costnative.ChartTypeTable, costnative.ChartTypeWaterfall,
	}
	costMeasures = []costnative.CostMeasure{
		costnative.CostMeasureCost, costnative.CostMeasureUsage, costnative.CostMeasureNormalizedUsage, costnative.CostMeasureCount,
	}
)

// CostReportChartModel is how a report is drawn.
type CostReportChartModel struct {
	Type   types.String `tfsdk:"type"`
	Axis   types.String `tfsdk:"axis"`
	Values types.String `tfsdk:"values"`
}

var costReportChartAttrTypes = map[string]attr.Type{
	"type": types.StringType, "axis": types.StringType, "values": types.StringType,
}

func costReportChart(kind, axis, values string) types.Object {
	return types.ObjectValueMust(costReportChartAttrTypes, map[string]attr.Value{
		"type": types.StringValue(kind), "axis": types.StringValue(axis), "values": types.StringValue(values),
	})
}

func costReportChartAttribute() schema.SingleNestedAttribute {
	const kind, axis, values = string(costnative.ChartTypeStackedBar), string(costnative.ChartAxisDate), string(costnative.ChartValuesAmount)
	return schema.SingleNestedAttribute{
		Optional:    true,
		Computed:    true,
		Default:     objectdefault.StaticValue(costReportChart(kind, axis, values)),
		Description: "How the report is drawn. Without it, stacked bars of the amounts over time.",
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(kind),
				Description: "One of " + spelled(chartTypes) + ". `waterfall`, each group's change from an earlier window, needs " +
					"`comparison`. Defaults to `stackedBar`.",
				Validators: []validator.String{oneOf(chartTypes...)},
			},
			"axis": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(axis),
				Description: "Whether the chart runs along time (`date`) or draws one bar per group (`group`), which needs a `bar` or " +
					"`stackedBar` chart, a grouping and any granularity but `cumulative`. Defaults to `date`.",
				Validators: []validator.String{oneOf(costnative.ChartAxisDate, costnative.ChartAxisGroup)},
			},
			"values": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(values),
				Description: "What the chart draws: `amount`, or `percentOfTotal` for each group's share of its period's total. A chart " +
					"that cannot draw shares draws amounts. Defaults to `amount`.",
				Validators: []validator.String{oneOf(costnative.ChartValuesAmount, costnative.ChartValuesPercentOfTotal)},
			},
		},
	}
}

func plannedCostReportChart(ctx context.Context, chart types.Object, diags *diag.Diagnostics) CostReportChartModel {
	var model CostReportChartModel
	diags.Append(chart.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	return model
}

// CostComparisonModel is the earlier window a report shows beside its own.
type CostComparisonModel struct {
	Mode      types.String `tfsdk:"mode"`
	StartDate types.String `tfsdk:"start_date"`
	EndDate   types.String `tfsdk:"end_date"`
}

var costReportComparisonAttrTypes = map[string]attr.Type{
	"mode": types.StringType, "start_date": types.StringType, "end_date": types.StringType,
}

func costReportComparisonAttribute() schema.SingleNestedAttribute {
	date := func(which string, checks ...validator.String) schema.StringAttribute {
		return schema.StringAttribute{
			Optional: true,
			Description: "The " + which + " day of a `custom` comparison, itself included, YYYY-MM-DD. Required with `custom`, " +
				"refused with any other mode.",
			Validators: append([]validator.String{validators.Date()}, checks...),
		}
	}
	return schema.SingleNestedAttribute{
		Optional:    true,
		Description: "The earlier window the report shows beside its own. Without it, the report compares with nothing.",
		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				Required: true,
				Description: "`previousPeriod`, the period before, `samePeriodLastYear`, the same days a year earlier, or `custom` for " +
					"the days of `start_date` and `end_date`.",
				Validators: []validator.String{oneOf(costnative.ComparisonModePreviousPeriod, costnative.ComparisonModeSamePeriodLastYear,
					costnative.ComparisonModeCustom)},
			},
			"start_date": date("first"),
			"end_date":   date("last", validators.NotBefore("start_date")),
		},
	}
}

func costReportComparisonObject(comparison costnative.CostReportComparison) types.Object {
	if comparison.Mode == costnative.ComparisonModeNone {
		return types.ObjectNull(costReportComparisonAttrTypes)
	}
	return types.ObjectValueMust(costReportComparisonAttrTypes, map[string]attr.Value{
		"mode":       types.StringValue(string(comparison.Mode)),
		"start_date": optionalString(comparison.StartDate),
		"end_date":   optionalString(comparison.EndDate),
	})
}

func costReportForecastAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "Shows a forecast for the days to come, `forecast = {}` for the total alone. Without it, the report shows none. " +
			"Not in an `hour` granularity.",
		Attributes: map[string]schema.Attribute{
			"by_group": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Whether a `line` chart also forecasts each group it draws, from that group's own history. Defaults to `false`.",
			},
		},
	}
}

func costReportChangePointsAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "Marks where the report's total moved to a new level and stayed there, `change_points = {}` for every day. " +
			"Without it, the report marks none.",
		Attributes: map[string]schema.Attribute{
			"ignore_weekends": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Whether the change points of a daily report leave out Saturdays and Sundays. Defaults to `false`.",
			},
		},
	}
}

// switchedOn is an attribute the report has only while its switch is on, with its one option.
func switchedOn(on bool, option string, value bool) types.Object {
	attrTypes := map[string]attr.Type{option: types.BoolType}
	if !on {
		return types.ObjectNull(attrTypes)
	}
	return types.ObjectValueMust(attrTypes, map[string]attr.Value{option: types.BoolValue(value)})
}

// CostReportUnitCostModel is the business metric a report shows beside its cost.
type CostReportUnitCostModel struct {
	BusinessMetricID types.String `tfsdk:"business_metric_id"`
	Method           types.String `tfsdk:"method"`
	Scale            types.Int64  `tfsdk:"scale"`
	Name             types.String `tfsdk:"name"`
	LabelFilter      types.List   `tfsdk:"label_filter"`
	TargetMin        types.String `tfsdk:"target_min"`
	TargetMax        types.String `tfsdk:"target_max"`
}

var costReportUnitCostAttrTypes = map[string]attr.Type{
	"business_metric_id": types.StringType,
	"method":             types.StringType,
	"scale":              types.Int64Type,
	"name":               types.StringType,
	"label_filter":       types.ListType{ElemType: costReportUnitCostLabelType},
	"target_min":         types.StringType,
	"target_max":         types.StringType,
}

func costReportUnitCostAttribute() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "A business metric the report shows beside its cost, as a unit cost, a gross margin or the metric itself. In any " +
			"granularity but `cumulative`, and not beside a `formula`. Without it, the report shows none.",
		Attributes: map[string]schema.Attribute{
			"business_metric_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the business metric, one of the report's workspace.",
				Validators:  []validator.String{validators.TokenPrefix(businessMetricIDPrefix)},
			},
			"method": schema.StringAttribute{
				Optional: true, Computed: true, Default: stringdefault.StaticString(string(costnative.UnitCostMethodPerUnit)),
				Description: "What the metric's line shows: `perUnit`, the cost or usage for each unit of the metric, `grossMargin`, the " +
					"metric as revenue less the cost, as a share of the revenue, or `metricValue`, the metric itself. `grossMargin` " +
					"needs a metric in the report's currency. Defaults to `perUnit`.",
				Validators: []validator.String{oneOf(costnative.UnitCostMethodPerUnit, costnative.UnitCostMethodGrossMargin,
					costnative.UnitCostMethodMetricValue)},
			},
			"scale": schema.Int64Attribute{
				Optional: true, Computed: true, Default: int64default.StaticInt64(1),
				Description: "How many of the metric's units a `perUnit` figure is for: 1, 100, 1000, 1000000 or 1000000000. Any other " +
					"method takes only 1. Defaults to 1.",
				Validators: []validator.Int64{int64validator.OneOf(1, 100, 1_000, 1_000_000, 1_000_000_000)},
			},
			"name": schema.StringAttribute{
				Optional: true,
				Description: "The name the unit cost line shows in place of the computed one, such as \"Cost per customer\". At most 100 " +
					"characters. Remove it to show the computed one.",
				Validators: []validator.String{validators.UTF16LengthBetween(1, 100), notBlankValidator{}},
			},
			"label_filter": unitCostLabelFilterSchema("report"),
			"target_min": schema.StringAttribute{
				Optional: true,
				Description: "The low end of the unit cost's target band, a decimal string such as `\"0.05\"`: a cost or usage per " +
					"`scale` units, or a gross margin in percent, which can be below zero. `metricValue` takes none. Remove it to " +
					"leave this end open.",
				Validators: []validator.String{signedDecimal()},
			},
			"target_max": schema.StringAttribute{
				Optional: true,
				Description: "The high end of the unit cost's target band, at least `target_min` and in the same terms. Remove it to " +
					"leave this end open.",
				Validators: []validator.String{signedDecimal()},
			},
		},
	}
}

// costReportUnitCostObject is the report's unit cost, null when it shows no metric. A name, a label
// filter and a bound keep the configured spelling while the API stores what they mean.
func costReportUnitCostObject(
	ctx context.Context, configured types.Object, stored *costnative.CostReportUnitCost, diags *diag.Diagnostics,
) types.Object {
	if stored == nil {
		return types.ObjectNull(costReportUnitCostAttrTypes)
	}
	prior := CostReportUnitCostModel{LabelFilter: types.ListNull(costReportUnitCostLabelType)}
	if !configured.IsNull() && !configured.IsUnknown() {
		diags.Append(configured.As(ctx, &prior, basetypes.ObjectAsOptions{})...)
	}
	bound := func(prior types.String, stored *costnative.Decimal) types.String {
		if stored == nil {
			return types.StringNull()
		}
		return keepDecimal(prior, *stored)
	}
	return types.ObjectValueMust(costReportUnitCostAttrTypes, map[string]attr.Value{
		"business_metric_id": types.StringValue(stored.BusinessMetricID),
		"method":             types.StringValue(string(stored.Method)),
		"scale":              types.Int64Value(int64(stored.Scale)),
		"name":               sameOptionalTrimmed(prior.Name, stored.Name),
		"label_filter":       unitCostLabelList(ctx, prior.LabelFilter, stored.LabelFilter),
		"target_min":         bound(prior.TargetMin, stored.TargetMin),
		"target_max":         bound(prior.TargetMax, stored.TargetMax),
	})
}

// signedDecimalPattern is a decimal as the API takes one, below zero too: digits and at most eight decimals.
var signedDecimalPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]{1,8})?$`)

func signedDecimal() validator.String {
	return stringvalidator.RegexMatches(signedDecimalPattern, "must be a decimal with at most eight decimals, such as 25 or -12.5")
}

// plannedCostReportSettings is what the plan counts and shows, as a create sends it. What the plan
// leaves out and the workspace does not decide is sent as off, since the workspace's defaults would
// otherwise turn on a comparison or a forecast the configuration does not have.
func plannedCostReportSettings(ctx context.Context, plan CostReportResourceModel, diags *diag.Diagnostics) *costnative.CostReportSettingsRequest {
	off := false
	settings := &costnative.CostReportSettingsRequest{
		CostBasis:         knownAs[costnative.CostBasis](plan.CostBasis),
		SharedCostDisplay: knownAs[costnative.SharedCostDisplay](plan.SharedCostDisplay),
		IncludeCredits:    knownBool(plan.IncludeCredits),
		ShowEstimates:     knownBool(plan.ShowEstimates),
		IncludeRefunds:    knownBool(plan.IncludeRefunds),
		IncludeTax:        knownBool(plan.IncludeTax),
		Measure:           knownAs[costnative.CostMeasure](plan.Measure),
		CountOf:           countedDimension(ctx, plan, diags),
		Series:            costReportSeriesInput(ctx, plan.Series, diags),
		Formula:           knownString(plan.Formula),
		Comparison:        &costnative.CostReportComparisonRequest{Mode: costnative.ComparisonModeNone},
		ShowForecast:      &off,
		ShowChangePoints:  &off,
	}
	if !plan.Comparison.IsNull() {
		var comparison CostComparisonModel
		diags.Append(plan.Comparison.As(ctx, &comparison, basetypes.ObjectAsOptions{})...)
		settings.Comparison = &costnative.CostReportComparisonRequest{
			Mode:      costnative.ComparisonMode(comparison.Mode.ValueString()),
			StartDate: knownString(comparison.StartDate),
			EndDate:   knownString(comparison.EndDate),
		}
	}
	option := func(object types.Object, name string) *bool {
		value, _ := object.Attributes()[name].(types.Bool)
		return knownBool(value)
	}
	if !plan.Forecast.IsNull() {
		settings.ShowForecast, settings.ForecastByGroup = costnative.Ptr(true), option(plan.Forecast, "by_group")
	}
	if !plan.ChangePoints.IsNull() {
		settings.ShowChangePoints, settings.ChangePointsIgnoreWeekends = costnative.Ptr(true), option(plan.ChangePoints, "ignore_weekends")
	}
	if !plan.UnitCost.IsNull() {
		var unitCost CostReportUnitCostModel
		diags.Append(plan.UnitCost.As(ctx, &unitCost, basetypes.ObjectAsOptions{})...)
		settings.UnitCost = &costnative.CostReportUnitCostRequest{
			BusinessMetricID: unitCost.BusinessMetricID.ValueString(),
			Method:           knownAs[costnative.UnitCostMethod](unitCost.Method),
			Scale:            knownInt(unitCost.Scale),
			Name:             knownString(unitCost.Name),
			LabelFilter:      unitCostLabelFilter(ctx, unitCost.LabelFilter, diags),
			TargetMin:        knownDecimal(unitCost.TargetMin),
			TargetMax:        knownDecimal(unitCost.TargetMax),
		}
	}
	return settings
}

// updatedCostReportSettings is the same as an update sends it: null, which empties it, for each part
// the plan has none of, inside the unit cost too, since the API keeps what it leaves out of one.
func updatedCostReportSettings(planned *costnative.CostReportSettingsRequest) *costnative.UpdateCostReportSettingsRequest {
	settings := &costnative.UpdateCostReportSettingsRequest{
		CostBasis:                  planned.CostBasis,
		SharedCostDisplay:          planned.SharedCostDisplay,
		IncludeCredits:             planned.IncludeCredits,
		ShowEstimates:              planned.ShowEstimates,
		IncludeRefunds:             planned.IncludeRefunds,
		IncludeTax:                 planned.IncludeTax,
		Measure:                    planned.Measure,
		CountOf:                    orNull(planned.CountOf),
		Series:                     orEmpty(planned.Series),
		Formula:                    orNull(planned.Formula),
		UnitCost:                   costnative.Null[costnative.UpdateCostReportUnitCostRequest](),
		Comparison:                 planned.Comparison,
		ShowForecast:               planned.ShowForecast,
		ForecastByGroup:            planned.ForecastByGroup,
		ShowChangePoints:           planned.ShowChangePoints,
		ChangePointsIgnoreWeekends: planned.ChangePointsIgnoreWeekends,
	}
	if unitCost := planned.UnitCost; unitCost != nil {
		settings.UnitCost = costnative.Value(costnative.UpdateCostReportUnitCostRequest{
			BusinessMetricID: &unitCost.BusinessMetricID,
			Method:           unitCost.Method,
			Scale:            unitCost.Scale,
			Name:             orNull(unitCost.Name),
			LabelFilter:      orNull(unitCost.LabelFilter),
			TargetMin:        orNull(unitCost.TargetMin),
			TargetMax:        orNull(unitCost.TargetMax),
		})
	}
	return settings
}

// countedDimension is what a count counts as the API takes it: the configured dimension, and nil for
// resources, which the API counts without one.
func countedDimension(ctx context.Context, plan CostReportResourceModel, diags *diag.Diagnostics) *costnative.ReportGroupingRequest {
	if plan.CountOf.IsNull() {
		return nil
	}
	var counted CostReportGroupingModel
	diags.Append(plan.CountOf.As(ctx, &counted, basetypes.ObjectAsOptions{})...)
	return &costnative.ReportGroupingRequest{
		Dimension: costnative.CostGroupDimension(counted.Dimension.ValueString()), Key: knownString(counted.Key),
	}
}

// keepSharedCostDisplay plans what the report has while its grouping stays by segment or stays by something else.
// Regrouped, the API decides: the split it had is refused off the segments, and a report new to them takes the
// workspace's default.
type keepSharedCostDisplay struct{}

func (keepSharedCostDisplay) Description(context.Context) string {
	return "Left out, it stays as the report has it until the report is grouped by segment or no longer is."
}

func (m keepSharedCostDisplay) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (keepSharedCostDisplay) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() || req.StateValue.IsNull() {
		return
	}
	var had, planned types.List
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("group_by"), &had)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("group_by"), &planned)...)
	was, _ := bySegment(had)
	if is, known := bySegment(planned); known && is == was {
		resp.PlanValue = req.StateValue
	}
}

// bySegment reports whether a report is grouped by segment, and false for known while the plan cannot say.
func bySegment(groupBy types.List) (is, known bool) {
	known = !groupBy.IsUnknown()
	for _, element := range groupBy.Elements() {
		grouping, _ := element.(types.Object)
		dimension, _ := grouping.Attributes()["dimension"].(types.String)
		is = is || dimension.ValueString() == string(costnative.CostGroupDimensionSegment)
		known = known && !grouping.IsUnknown() && !dimension.IsUnknown()
	}
	return is, known
}
