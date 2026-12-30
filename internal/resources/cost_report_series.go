package resources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The API's limits on a report's series.
const (
	costReportMaxSeries      = 5
	costReportMaxSeriesShift = 12
)

const invalidCostReportSeries = "Invalid cost report series"

// CostReportSeriesModel is one of a report's series, B to F.
type CostReportSeriesModel struct {
	Letter           types.String `tfsdk:"letter"`
	Type             types.String `tfsdk:"type"`
	Filter           types.String `tfsdk:"filter"`
	Measure          types.String `tfsdk:"measure"`
	CostBasis        types.String `tfsdk:"cost_basis"`
	ShiftBins        types.Int64  `tfsdk:"shift_bins"`
	BusinessMetricID types.String `tfsdk:"business_metric_id"`
	LabelFilter      types.List   `tfsdk:"label_filter"`
	BudgetID         types.String `tfsdk:"budget_id"`
}

var costReportSeriesAttrTypes = map[string]attr.Type{
	"letter":             types.StringType,
	"type":               types.StringType,
	"filter":             types.StringType,
	"measure":            types.StringType,
	"cost_basis":         types.StringType,
	"shift_bins":         types.Int64Type,
	"business_metric_id": types.StringType,
	"label_filter":       types.ListType{ElemType: costReportUnitCostLabelType},
	"budget_id":          types.StringType,
}

var costReportSeriesType = types.ObjectType{AttrTypes: costReportSeriesAttrTypes}

func costReportSeriesSchema() schema.ListNestedAttribute {
	labelFilter := unitCostLabelFilterSchema("series")
	labelFilter.Description = "Which of a `businessMetric` series' values count: those whose label in every listed column is one of that " +
		"column's values. Unset counts every value."
	return schema.ListNestedAttribute{
		Optional: true,
		Description: fmt.Sprintf("Further series beside the report's own, at most %d, for `formula` to name. The report's own is `A`. "+
			"Remove it to have none.", costReportMaxSeries),
		Validators: []validator.List{listvalidator.SizeBetween(1, costReportMaxSeries)},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"letter": schema.StringAttribute{
					Required:    true,
					Description: "The letter `formula` names the series by, from `B` to `F`, each used once.",
					Validators:  []validator.String{stringvalidator.OneOf("B", "C", "D", "E", "F")},
				},
				"type": schema.StringAttribute{
					Required: true,
					Description: "What the series shows: `cost`, the report's window read through a filter, measure and cost basis of its " +
						"own, `businessMetric`, a business metric, or `budget`, a budget spread over the report's periods.",
					Validators: []validator.String{
						oneOf(costnative.ReportSeriesTypeCost, costnative.ReportSeriesTypeBusinessMetric, costnative.ReportSeriesTypeBudget),
					},
				},
				"filter": schema.StringAttribute{
					Optional: true,
					Description: "Which cost a `cost` series counts, as the report's `filter` takes it and in place of that and the saved " +
						"filter. Unset counts all of the workspace's cost.",
					Validators: []validator.String{stringvalidator.RegexMatches(notBlank, "must name at least one clause")},
				},
				"measure": schema.StringAttribute{
					Optional:    true,
					Description: "What a `cost` series measures: one of " + spelled(costMeasures) + ", `count` of resources. Unset measures `cost`.",
					Validators:  []validator.String{oneOf(costMeasures...)},
				},
				"cost_basis": schema.StringAttribute{
					Optional:    true,
					Description: "Which cost a `cost` series counts: one of " + spelled(costBases) + ". Unset takes the report's.",
					Validators:  []validator.String{oneOf(costBases...)},
				},
				"shift_bins": schema.Int64Attribute{
					Optional: true,
					Description: fmt.Sprintf("How many of the report's periods back a `cost` series reads, 0 to %d, so `(A - B) / B` with "+
						"`B` one back is the change from the period before. Not in a `cumulative` granularity. Unset reads none back.",
						costReportMaxSeriesShift),
					Validators: []validator.Int64{int64validator.Between(0, costReportMaxSeriesShift)},
				},
				"business_metric_id": schema.StringAttribute{
					Optional:    true,
					Description: "The business metric a `businessMetric` series shows. Required for that type.",
					Validators:  []validator.String{validators.TokenPrefix(businessMetricIDPrefix)},
				},
				"label_filter": labelFilter,
				"budget_id": schema.StringAttribute{
					Optional: true,
					Description: "The budget a `budget` series shows. Required for that type, and not in an `hour` or `cumulative` " +
						"granularity. On a report grouped by the dimension the budget's lines split it by, each group reads its line.",
					Validators: []validator.String{validators.TokenPrefix("bud_")},
				},
			},
		},
	}
}

// validateCostReportSeries refuses at plan what the API refuses at apply and no attribute validator
// sees: a letter named twice, a business metric series without its metric or a budget series without its
// budget, and a field of another kind.
func validateCostReportSeries(ctx context.Context, list types.List, at path.Path, diags *diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return
	}
	var elements []types.Object
	diags.Append(list.ElementsAs(ctx, &elements, false)...)
	seen := map[string]int{}
	for i, object := range elements {
		if object.IsUnknown() {
			continue
		}
		var series CostReportSeriesModel
		diags.Append(object.As(ctx, &series, basetypes.ObjectAsOptions{UnhandledUnknownAsEmpty: true})...)
		item := at.AtListIndex(i)
		if letter := series.Letter; !letter.IsNull() && !letter.IsUnknown() {
			if first, repeated := seen[letter.ValueString()]; repeated {
				diags.AddAttributeError(item.AtName("letter"), invalidCostReportSeries,
					fmt.Sprintf("%s repeats the letter of %s: each series has a letter of its own.", item, at.AtListIndex(first)))
			} else {
				seen[letter.ValueString()] = i
			}
		}
		validateUnitCostLabelFilter(ctx, series.LabelFilter, item.AtName("label_filter"), diags)
		if series.Type.IsUnknown() || series.Type.IsNull() {
			continue
		}
		kind := costnative.ReportSeriesType(series.Type.ValueString())
		if kind == costnative.ReportSeriesTypeBusinessMetric && series.BusinessMetricID.IsNull() {
			diags.AddAttributeError(item.AtName("business_metric_id"), invalidCostReportSeries,
				fmt.Sprintf("%s: a businessMetric series names its business metric.", item))
		}
		if kind == costnative.ReportSeriesTypeBudget && series.BudgetID.IsNull() {
			diags.AddAttributeError(item.AtName("budget_id"), invalidCostReportSeries,
				fmt.Sprintf("%s: a budget series names its budget.", item))
		}
		costFields := map[string]attr.Value{"filter": series.Filter, "measure": series.Measure, "cost_basis": series.CostBasis, "shift_bins": series.ShiftBins}
		metricFields := map[string]attr.Value{"business_metric_id": series.BusinessMetricID, "label_filter": series.LabelFilter}
		wrong := map[string]attr.Value{"budget_id": series.BudgetID}
		for _, fields := range []map[string]attr.Value{costFields, metricFields} {
			for name, value := range fields {
				wrong[name] = value
			}
		}
		switch kind {
		case costnative.ReportSeriesTypeCost:
			for name := range costFields {
				delete(wrong, name)
			}
		case costnative.ReportSeriesTypeBusinessMetric:
			for name := range metricFields {
				delete(wrong, name)
			}
		case costnative.ReportSeriesTypeBudget:
			delete(wrong, "budget_id")
		}
		for name, value := range wrong {
			if !value.IsNull() {
				diags.AddAttributeError(item.AtName(name), invalidCostReportSeries,
					fmt.Sprintf("%s: a %s series has no %s.", item, series.Type.ValueString(), name))
			}
		}
	}
}

// costReportSeriesInput is the configured series as a request takes them, nil without any.
func costReportSeriesInput(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.CostReportSeriesRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var models []CostReportSeriesModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	inputs := make([]costnative.CostReportSeriesRequest, len(models))
	for i, series := range models {
		inputs[i] = costnative.CostReportSeriesRequest{
			Letter:           series.Letter.ValueString(),
			Type:             costnative.ReportSeriesType(series.Type.ValueString()),
			Filter:           knownString(series.Filter),
			Measure:          knownAs[costnative.CostMeasure](series.Measure),
			CostBasis:        knownAs[costnative.CostBasis](series.CostBasis),
			ShiftBins:        knownInt(series.ShiftBins),
			BusinessMetricID: knownString(series.BusinessMetricID),
			LabelFilter:      unitCostLabelFilter(ctx, series.LabelFilter, diags),
			BudgetID:         knownString(series.BudgetID),
		}
	}
	return &inputs
}

// costReportSeriesList is the report's series as `series`: null when it has none, as an unset
// attribute reads. A field the configuration leaves unset stays unset where the API reads it as its
// default: a cost measure, no shift, no label filter, the report's cost basis.
func costReportSeriesList(
	ctx context.Context, client *costnative.Client, memory filterMemory, kept filterRecord,
	configured types.List, stored []costnative.CostReportSeries, diags *diag.Diagnostics,
) types.List {
	if len(stored) == 0 {
		return types.ListNull(costReportSeriesType)
	}

	var prior []CostReportSeriesModel
	if !configured.IsNull() && !configured.IsUnknown() {
		diags.Append(configured.ElementsAs(ctx, &prior, false)...)
	}

	models := make([]CostReportSeriesModel, len(stored))
	for i, series := range stored {
		was := CostReportSeriesModel{
			Filter: types.StringNull(), Measure: types.StringNull(), CostBasis: types.StringNull(), ShiftBins: types.Int64Null(),
			LabelFilter: types.ListNull(costReportUnitCostLabelType),
		}
		if i < len(prior) && prior[i].Letter.ValueString() == series.Letter {
			was = prior[i]
		}

		filter, err := memory.keepConfiguredFilter(ctx, client, was.Filter, series.Filter, kept)
		if err != nil {
			apidiag.AddError(diags, "Failed to compare a cost report series filter", err)
		}
		model := CostReportSeriesModel{
			Letter:           types.StringValue(series.Letter),
			Type:             types.StringValue(string(series.Type)),
			Filter:           filter,
			Measure:          optionalString(series.Measure),
			CostBasis:        optionalString(series.CostBasis),
			ShiftBins:        types.Int64Value(int64(series.ShiftBins)),
			BusinessMetricID: optionalString(series.BusinessMetricID),
			LabelFilter:      unitCostLabelList(ctx, was.LabelFilter, series.LabelFilter),
			BudgetID:         optionalString(series.BudgetID),
		}
		if was.Measure.IsNull() && series.Measure != nil && *series.Measure == costnative.CostMeasureCost {
			model.Measure = types.StringNull()
		}
		if was.ShiftBins.IsNull() && series.ShiftBins == 0 {
			model.ShiftBins = types.Int64Null()
		}
		models[i] = model
	}

	list, listDiags := types.ListValueFrom(ctx, costReportSeriesType, models)
	diags.Append(listDiags...)
	return list
}
