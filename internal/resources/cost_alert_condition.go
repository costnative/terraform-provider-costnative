package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// costAlertConditionModel is a cost alert's condition as the configuration writes it.
type costAlertConditionModel struct {
	RollingDays      types.Int64  `tfsdk:"rolling_days"`
	PeriodToDate     types.String `tfsdk:"period_to_date"`
	DaysOfWeek       types.Set    `tfsdk:"days_of_week"`
	ComparisonMode   types.String `tfsdk:"comparison_mode"`
	ShiftDays        types.Int64  `tfsdk:"shift_days"`
	ComparisonFilter types.String `tfsdk:"comparison_filter"`
	Direction        types.String `tfsdk:"direction"`
	Measure          types.String `tfsdk:"measure"`
	UsageUnit        types.String `tfsdk:"usage_unit"`
}

var costAlertConditionAttrTypes = map[string]attr.Type{
	"rolling_days":      types.Int64Type,
	"period_to_date":    types.StringType,
	"days_of_week":      types.SetType{ElemType: types.StringType},
	"comparison_mode":   types.StringType,
	"shift_days":        types.Int64Type,
	"comparison_filter": types.StringType,
	"direction":         types.StringType,
	"measure":           types.StringType,
	"usage_unit":        types.StringType,
}

const (
	costAlertMaxRollingDays = 90
	costAlertMaxShiftDays   = 365
	costAlertMaxDaysOfWeek  = 6
	costAlertMaxUsageUnit   = 50
)

var (
	costAlertKinds = []costnative.CostAlertType{
		costnative.CostAlertTypeCost, costnative.CostAlertTypeTagCoverage, costnative.CostAlertTypeAnomaly,
	}
	costAlertToDates = []costnative.CostAlertToDate{
		costnative.CostAlertToDateWeek, costnative.CostAlertToDateMonth, costnative.CostAlertToDateQuarter,
	}
	costAlertDaysOfWeek = []costnative.DayOfWeek{
		costnative.DayOfWeekMonday, costnative.DayOfWeekTuesday, costnative.DayOfWeekWednesday, costnative.DayOfWeekThursday,
		costnative.DayOfWeekFriday, costnative.DayOfWeekSaturday, costnative.DayOfWeekSunday,
	}
)

// costAlertUnitCostModel is what an alert divides its cost by.
type costAlertUnitCostModel struct {
	BusinessMetricID types.String `tfsdk:"business_metric_id"`
	Scale            types.Int64  `tfsdk:"scale"`
	LabelFilter      types.List   `tfsdk:"label_filter"`
}

var costAlertUnitCostAttrTypes = map[string]attr.Type{
	"business_metric_id": types.StringType,
	"scale":              types.Int64Type,
	"label_filter":       types.ListType{ElemType: costReportUnitCostLabelType},
}

func costAlertConditionSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "What a `cost` alert measures and when it is set off, required for that type and refused for the others: " +
			"a window (rolling_days or period_to_date), what it is compared with (comparison_mode), which way it has to move (direction), " +
			"and what is measured (measure).",
		Attributes: map[string]schema.Attribute{
			"rolling_days": schema.Int64Attribute{
				Optional:    true,
				Description: "A rolling window of this many settled days, 1 to 90. Set this or period_to_date.",
				Validators:  []validator.Int64{int64validator.Between(1, costAlertMaxRollingDays)},
			},
			"period_to_date": schema.StringAttribute{
				Optional:    true,
				Description: "A window from the start of the `week`, `month` or `quarter`. Set this or rolling_days.",
				Validators:  []validator.String{oneOf(costAlertToDates...)},
			},
			"days_of_week": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The days the window sums, such as `saturday` and `sunday`. Unset sums every day. Only a rolling " +
					"window of at least 7 days that measures cost takes them, and naming all seven is refused.",
				Validators: []validator.Set{
					// An empty set reads back as every day, an unset attribute, and the API refuses all seven.
					setvalidator.SizeBetween(1, costAlertMaxDaysOfWeek),
					setvalidator.ValueStringsAre(oneOf(costAlertDaysOfWeek...)),
				},
			},
			"comparison_mode": schema.StringAttribute{
				Required: true,
				Description: "`none` for a level, `shiftDays` to compare a rolling window with the same span shift_days " +
					"earlier, `sameDayLastMonth` to compare it with as many days up to the same day of the month before, " +
					"`previousPeriod` to compare a period-to-date window with the previous period, or `filter` to compare " +
					"with comparison_filter over the same window.",
				Validators: []validator.String{oneOf(
					costnative.CostAlertComparisonModeNone,
					costnative.CostAlertComparisonModeShiftDays,
					costnative.CostAlertComparisonModeSameDayLastMonth,
					costnative.CostAlertComparisonModePreviousPeriod,
					costnative.CostAlertComparisonModeFilter,
				)},
			},
			"shift_days": schema.Int64Attribute{
				Optional:    true,
				Description: "How many days back the comparison window is shifted, 1 to 365; only with comparison_mode `shiftDays`.",
				Validators:  []validator.Int64{int64validator.Between(1, costAlertMaxShiftDays)},
			},
			"comparison_filter": schema.StringAttribute{
				Optional: true,
				Description: "The second filter, as CQL text or its JSON document, which must differ from the alert's own " +
					"filter; only with comparison_mode `filter`. The configured text is kept while it means the filter the API stores.",
				Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"direction": schema.StringAttribute{
				Required: true,
				Description: "Which way the figure has to move: `increases`, `decreases` or `both`. With comparison_mode `none` it is " +
					"`increases` (at or above the threshold) or `decreases` (below it).",
				Validators: []validator.String{oneOf(
					costnative.ChangeDirectionIncreases, costnative.ChangeDirectionDecreases, costnative.ChangeDirectionBoth,
				)},
			},
			"measure": schema.StringAttribute{
				Required: true,
				Description: "`cost`, `unitCost` (the cost per unit of unit_cost's business metric), `grossMargin` (the margin over " +
					"that metric read as revenue, in percent), `commitmentCoverage` (the covered share of " +
					"eligible on-demand cost in percent, which is a level) or `usage` (the quantity of usage_unit).",
				Validators: []validator.String{oneOf(
					costnative.CostAlertMeasureCost, costnative.CostAlertMeasureUnitCost,
					costnative.CostAlertMeasureGrossMargin, costnative.CostAlertMeasureCommitmentCoverage,
					costnative.CostAlertMeasureUsage,
				)},
			},
			"usage_unit": schema.StringAttribute{
				Optional: true,
				Description: "The one unit a condition on `usage` counts, spelled as on the provider's bill, such as Tokens. Usage in " +
					"any other unit does not count. Required with measure `usage` and refused with every other. From 1 to 50 characters.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, costAlertMaxUsageUnit),
					stringvalidator.RegexMatches(notBlank, "must not be blank"),
				},
			},
		},
	}
}

// costAlertThresholdModel is where an alert is set off, in exactly one of its three units.
type costAlertThresholdModel struct {
	Amount           types.String  `tfsdk:"amount"`
	Percent          types.Float64 `tfsdk:"percent"`
	PercentagePoints types.Float64 `tfsdk:"percentage_points"`
}

var costAlertThresholdAttrTypes = map[string]attr.Type{
	costAlertUnitAmount:           types.StringType,
	costAlertUnitPercent:          types.Float64Type,
	costAlertUnitPercentagePoints: types.Float64Type,
}

// The units of a threshold, each an attribute of its own.
const (
	costAlertUnitAmount           = "amount"
	costAlertUnitPercent          = "percent"
	costAlertUnitPercentagePoints = "percentage_points"
)

// costAlertMaxCoverage is the highest share of its cost a workspace can have tagged, in percent.
const costAlertMaxCoverage = 100

func costAlertThresholdSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required: true,
		Description: "The figure that sets the alert off, as exactly one of amount, percent and percentage_points. " +
			"Which one the alert takes follows from type and condition.",
		Attributes: map[string]schema.Attribute{
			costAlertUnitAmount: schema.StringAttribute{
				Optional: true,
				Description: "An amount in the alert's currency, or a quantity of usage_unit for a condition on `usage`, as a decimal " +
					"string (\"250\", \"12.5\"). A condition on `cost`, `unitCost` or `usage` takes it: with comparison_mode `none` it is the level, otherwise how much the figure has to change. " +
					"For `anomaly` it is the smallest rise over the usual daily cost worth an alert, and \"0\" takes every " +
					"one. Above 0 for every other type. The same number at another scale shows as a change in the plan and sends nothing.",
				Validators: []validator.String{validators.Decimal()},
			},
			costAlertUnitPercent: schema.Float64Attribute{
				Optional: true,
				Description: "A percent, above 0. For a condition that compares it is the change relative to what the figure is " +
					"compared with. With comparison_mode `none` it is the level of `grossMargin` or `commitmentCoverage`. For " +
					"`tagCoverage` it is the coverage the alert is set off under, at most 100.",
			},
			costAlertUnitPercentagePoints: schema.Float64Attribute{
				Optional: true,
				Description: "By how many percentage points the margin has to change, above 0. Only a condition on " +
					"`grossMargin` that compares takes it.",
			},
		},
	}
}

// costAlertUnits are the units an alert of this kind and condition takes, none while a value that
// decides it is unknown or not one the API names.
func costAlertUnits(kind types.String, condition types.Object) []string {
	switch costnative.CostAlertType(kind.ValueString()) {
	case costnative.CostAlertTypeAnomaly:
		return []string{costAlertUnitAmount}
	case costnative.CostAlertTypeTagCoverage:
		return []string{costAlertUnitPercent}
	case costnative.CostAlertTypeCost:
	default:
		return nil
	}
	compare, _ := condition.Attributes()["comparison_mode"].(types.String)
	measure, _ := condition.Attributes()["measure"].(types.String)
	if compare.ValueString() == "" || measure.ValueString() == "" {
		return nil
	}
	compares := compare.ValueString() != string(costnative.CostAlertComparisonModeNone)
	switch costnative.CostAlertMeasure(measure.ValueString()) {
	case costnative.CostAlertMeasureCommitmentCoverage:
		return []string{costAlertUnitPercent}
	case costnative.CostAlertMeasureGrossMargin:
		if compares {
			return []string{costAlertUnitPercentagePoints, costAlertUnitPercent}
		}
		return []string{costAlertUnitPercent}
	default:
		if compares {
			return []string{costAlertUnitAmount, costAlertUnitPercent}
		}
		return []string{costAlertUnitAmount}
	}
}

// validateCostAlertThreshold holds the threshold to what the API takes: one unit, that fits the alert,
// above 0 but for the amount of an anomaly alert.
func validateCostAlertThreshold(kind types.String, condition, threshold types.Object, diags *diag.Diagnostics) {
	if threshold.IsNull() || threshold.IsUnknown() {
		return
	}
	at := path.Root("threshold")
	var set []string
	for _, unit := range []string{costAlertUnitAmount, costAlertUnitPercent, costAlertUnitPercentagePoints} {
		value := threshold.Attributes()[unit]
		if value.IsUnknown() {
			return
		}
		if !value.IsNull() {
			set = append(set, unit)
		}
	}
	if len(set) != 1 {
		diags.AddAttributeError(at, "Invalid threshold", "Set exactly one of amount, percent and percentage_points.")
		return
	}
	unit := set[0]
	if units := costAlertUnits(kind, condition); units != nil && !slices.Contains(units, unit) {
		diags.AddAttributeError(at.AtName(unit), "Threshold in another unit",
			"This alert's threshold is set as "+strings.Join(units, " or ")+", not "+unit+".")
		return
	}
	if above, valid := aboveZero(threshold.Attributes()[unit]); valid && !above &&
		kind.ValueString() != string(costnative.CostAlertTypeAnomaly) {
		diags.AddAttributeError(at.AtName(unit), "Invalid threshold", unit+" must be above 0.")
	}
}

// validateCostAlertOptions refuses at plan an option the API refuses for the alert's type or condition. What the
// configuration does not know yet refuses nothing.
func validateCostAlertOptions(config CostAlertResourceModel, diags *diag.Diagnostics) {
	if config.Type.IsUnknown() || config.Condition.IsUnknown() {
		return
	}
	kind := costnative.CostAlertType(config.Type.ValueString())
	isCost := kind == costnative.CostAlertTypeCost
	compare, _ := config.Condition.Attributes()["comparison_mode"].(types.String)
	measure, _ := config.Condition.Attributes()["measure"].(types.String)
	percent := config.Threshold.Attributes()[costAlertUnitPercent]
	measures := func(only costnative.CostAlertMeasure) bool {
		return measure.IsUnknown() || measure.ValueString() == string(only)
	}
	compares := compare.IsUnknown() || compare.ValueString() != string(costnative.CostAlertComparisonModeNone)
	byPercent := percent == nil || !percent.IsNull()

	for _, option := range []struct {
		name  string
		value attr.Value
		takes bool
		why   string
	}{
		{"cost_basis", config.CostBasis, isCost && measuresCost(measure),
			"The alert measures no cost, so it has no cost basis."},
		{"new_value_days", config.NewValueDays, kind == costnative.CostAlertTypeAnomaly,
			"Only an alert of type anomaly tells of new values."},
		{"min_amount", config.MinAmount, isCost && compares && byPercent,
			"Only a condition that compares and has a threshold in percent takes one."},
		{"min_spend", config.MinSpend, isCost && compares && byPercent && measures(costnative.CostAlertMeasureCost),
			"Only a condition on cost that compares and has a threshold in percent takes one."},
	} {
		if !option.takes && !option.value.IsNull() && !option.value.IsUnknown() {
			diags.AddAttributeError(path.Root(option.name), "Option of another alert", option.why)
		}
	}
	if value, ok := percent.(types.Float64); ok && kind == costnative.CostAlertTypeTagCoverage && value.ValueFloat64() > costAlertMaxCoverage {
		diags.AddAttributeError(path.Root("threshold").AtName(costAlertUnitPercent), "Invalid threshold",
			fmt.Sprintf("A share of the cost is at most %d percent.", costAlertMaxCoverage))
	}
}

// measuresCost is whether a condition on measure has a cost basis: a share of cost and a quantity of usage have none.
func measuresCost(measure types.String) bool {
	switch costnative.CostAlertMeasure(measure.ValueString()) {
	case costnative.CostAlertMeasureCommitmentCoverage, costnative.CostAlertMeasureUsage:
		return false
	default:
		return true
	}
}

// validateCostAlertUsageUnit holds the unit to a condition on usage, which needs one, while both are known.
func validateCostAlertUsageUnit(condition types.Object, diags *diag.Diagnostics) {
	measure, _ := condition.Attributes()["measure"].(types.String)
	unit, _ := condition.Attributes()["usage_unit"].(types.String)
	if condition.IsNull() || measure.IsUnknown() || unit.IsUnknown() {
		return
	}
	at := path.Root("condition").AtName("usage_unit")
	switch onUsage := measure.ValueString() == string(costnative.CostAlertMeasureUsage); {
	case onUsage && unit.IsNull():
		diags.AddAttributeError(at, "Missing usage unit", "A condition on usage needs usage_unit, the one unit it counts.")
	case !onUsage && !unit.IsNull():
		diags.AddAttributeError(at, "Usage unit on another measure", "Only a condition whose measure is usage takes usage_unit.")
	}
}

// aboveZero is whether a threshold is above 0. A text that is no decimal has its own validator's error.
func aboveZero(value attr.Value) (above, valid bool) {
	switch v := value.(type) {
	case types.Float64:
		return v.ValueFloat64() > 0, true
	case types.String:
		amount, err := costnative.Decimal(v.ValueString()).Rat()
		return err == nil && amount.Sign() > 0, err == nil
	default:
		return false, false
	}
}

func thresholdFromPlan(ctx context.Context, obj types.Object, diags *diag.Diagnostics) costnative.CostAlertThresholdRequest {
	m := thresholdModel(ctx, obj, diags)
	return costnative.CostAlertThresholdRequest{
		Amount:           knownDecimal(m.Amount),
		Percent:          knownFloat(m.Percent),
		PercentagePoints: knownFloat(m.PercentagePoints),
	}
}

func thresholdModel(ctx context.Context, obj types.Object, diags *diag.Diagnostics) costAlertThresholdModel {
	var m costAlertThresholdModel
	if !obj.IsNull() && !obj.IsUnknown() {
		diags.Append(obj.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	}
	return m
}

// sameThreshold reports whether a planned threshold is the one already stored, whatever its amount's scale.
func sameThreshold(ctx context.Context, plan, state types.Object, diags *diag.Diagnostics) bool {
	p, s := thresholdModel(ctx, plan, diags), thresholdModel(ctx, state, diags)
	return sameDecimal(p.Amount, s.Amount) && p.Percent.Equal(s.Percent) && p.PercentagePoints.Equal(s.PercentagePoints)
}

func thresholdToModel(prior types.Object, t costnative.CostAlertThreshold) types.Object {
	amount := types.StringNull()
	if t.Amount != nil {
		configured, _ := prior.Attributes()[costAlertUnitAmount].(types.String)
		amount = keepDecimal(configured, *t.Amount)
	}
	return types.ObjectValueMust(costAlertThresholdAttrTypes, map[string]attr.Value{
		costAlertUnitAmount:           amount,
		costAlertUnitPercent:          types.Float64PointerValue(t.Percent),
		costAlertUnitPercentagePoints: types.Float64PointerValue(t.PercentagePoints),
	})
}

// dividesByMetric is whether an alert divides by its business metric, as a condition on unit cost or
// margin does. Unknown while the condition's measure is.
func dividesByMetric(kind types.String, condition types.Object) types.Bool {
	if kind.ValueString() != string(costnative.CostAlertTypeCost) {
		return types.BoolValue(false)
	}
	measure, _ := condition.Attributes()["measure"].(types.String)
	if measure.IsUnknown() {
		return types.BoolUnknown()
	}
	return types.BoolValue(measure.ValueString() == string(costnative.CostAlertMeasureUnitCost) ||
		measure.ValueString() == string(costnative.CostAlertMeasureGrossMargin))
}

func costAlertGroupBySchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional: true,
		Computed: true,
		Default:  listdefault.StaticValue(types.ListValueMust(costReportGroupingType, []attr.Value{})),
		Description: fmt.Sprintf("The dimension a condition on cost, without days_of_week or comparison_mode `filter`, is evaluated "+
			"per value of, at most %d: each value is held against the threshold alone and fires once per crossing. An `anomaly` "+
			"alert needs one, and scores each of its values against its own usual daily cost. Defaults to `[]`, which evaluates "+
			"one figure.", costAlertMaxGroupings),
		Validators:   []validator.List{listvalidator.SizeAtMost(costAlertMaxGroupings)},
		NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
	}
}

func costAlertUnitCostSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "What the alert divides its cost by. Required with a condition whose measure is `unitCost` or " +
			"`grossMargin`, and refused on any other alert.",
		Attributes: map[string]schema.Attribute{
			"business_metric_id": schema.StringAttribute{
				Required:    true,
				Description: "The `costnative_business_metric` of the alert's workspace it divides by (bmt_...).",
				Validators:  []validator.String{validators.TokenPrefix(businessMetricIDPrefix)},
			},
			"scale": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(1),
				Description: "How many units of the metric the alert's unit cost is for: `1`, `100`, `1000`, " +
					"`1000000` or `1000000000`. Defaults to `1`.",
				Validators: []validator.Int64{int64validator.OneOf(1, 100, 1_000, 1_000_000, 1_000_000_000)},
			},
			"label_filter": unitCostLabelFilterSchema("alert"),
		},
	}
}

// unitCostFromPlan is the unit cost the configuration writes, nil when it writes none.
func unitCostFromPlan(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *costnative.CostAlertUnitCostRequest {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}
	var m costAlertUnitCostModel
	diags.Append(obj.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	return &costnative.CostAlertUnitCostRequest{
		BusinessMetricID: m.BusinessMetricID.ValueString(),
		Scale:            knownInt(m.Scale),
		LabelFilter:      unitCostLabelFilter(ctx, m.LabelFilter, diags),
	}
}

// unitCostChange is the whole configured unit cost as an update sends it. An update keeps each part it
// leaves out, so a label filter the configuration leaves out is sent as null.
func unitCostChange(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *costnative.UpdateCostAlertUnitCostRequest {
	planned := unitCostFromPlan(ctx, obj, diags)
	if planned == nil {
		return nil
	}
	return &costnative.UpdateCostAlertUnitCostRequest{
		BusinessMetricID: &planned.BusinessMetricID,
		Scale:            planned.Scale,
		LabelFilter:      orNull(planned.LabelFilter),
	}
}

// unitCostToModel is the stored unit cost as state holds it, null on an alert that divides by none.
func unitCostToModel(ctx context.Context, prior types.Object, u *costnative.CostAlertUnitCost) types.Object {
	if u == nil {
		return types.ObjectNull(costAlertUnitCostAttrTypes)
	}
	configured, ok := prior.Attributes()["label_filter"].(types.List)
	if !ok {
		configured = types.ListNull(costReportUnitCostLabelType)
	}
	return types.ObjectValueMust(costAlertUnitCostAttrTypes, map[string]attr.Value{
		"business_metric_id": types.StringValue(u.BusinessMetricID),
		"scale":              types.Int64Value(int64(u.Scale)),
		"label_filter":       unitCostLabelList(ctx, configured, u.LabelFilter),
	})
}

// conditionFromPlan is the condition the configuration writes, nil when it writes none.
func conditionFromPlan(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *costnative.CostAlertConditionRequest {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}
	var m costAlertConditionModel
	diags.Append(obj.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	return &costnative.CostAlertConditionRequest{
		RollingDays:      knownInt(m.RollingDays),
		PeriodToDate:     knownAs[costnative.CostAlertToDate](m.PeriodToDate),
		DaysOfWeek:       knownStringsAs[costnative.DayOfWeek](ctx, m.DaysOfWeek, diags),
		ComparisonMode:   costnative.CostAlertComparisonMode(m.ComparisonMode.ValueString()),
		ShiftDays:        knownInt(m.ShiftDays),
		ComparisonFilter: knownString(m.ComparisonFilter),
		Direction:        costnative.ChangeDirection(m.Direction.ValueString()),
		Measure:          costnative.CostAlertMeasure(m.Measure.ValueString()),
		UsageUnit:        knownString(m.UsageUnit),
	}
}

// conditionChange is the whole configured condition as an update sends it, nil when there is none. An
// update keeps each part it leaves out, so a part the configuration leaves out is sent as null.
func conditionChange(ctx context.Context, obj types.Object, diags *diag.Diagnostics) *costnative.UpdateCostAlertConditionRequest {
	planned := conditionFromPlan(ctx, obj, diags)
	if planned == nil {
		return nil
	}
	return &costnative.UpdateCostAlertConditionRequest{
		RollingDays:      orNull(planned.RollingDays),
		PeriodToDate:     orNull(planned.PeriodToDate),
		DaysOfWeek:       orNull(planned.DaysOfWeek),
		ComparisonMode:   &planned.ComparisonMode,
		ShiftDays:        orNull(planned.ShiftDays),
		ComparisonFilter: orNull(planned.ComparisonFilter),
		Direction:        &planned.Direction,
		Measure:          &planned.Measure,
		UsageUnit:        orNull(planned.UsageUnit),
	}
}

// conditionToModel is the stored condition as state holds it, a second filter kept as configured while
// it means the stored one.
func conditionToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, kept filterRecord,
	prior types.Object, c *costnative.CostAlertCondition,
) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	if c == nil {
		return types.ObjectNull(costAlertConditionAttrTypes), diags
	}
	configured, ok := prior.Attributes()["comparison_filter"].(types.String)
	if !ok {
		configured = types.StringNull()
	}
	comparisonFilter, err := memory.keepConfiguredFilter(ctx, client, configured, c.ComparisonFilter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the cost alert's second filter", err)
		return types.ObjectNull(costAlertConditionAttrTypes), diags
	}

	obj, d := types.ObjectValueFrom(ctx, costAlertConditionAttrTypes, costAlertConditionModel{
		RollingDays:      optionalInt(c.RollingDays),
		PeriodToDate:     optionalString(c.PeriodToDate),
		DaysOfWeek:       setOfStrings(enumTexts(c.DaysOfWeek)),
		ComparisonMode:   types.StringValue(string(c.ComparisonMode)),
		ShiftDays:        optionalInt(c.ShiftDays),
		ComparisonFilter: comparisonFilter,
		Direction:        types.StringValue(string(c.Direction)),
		Measure:          types.StringValue(string(c.Measure)),
		UsageUnit:        optionalString(c.UsageUnit),
	})
	diags.Append(d...)
	return obj, diags
}
