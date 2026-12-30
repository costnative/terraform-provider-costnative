package resources

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// costReportMaxLabelFilterValues is the most labels of one column a label filter counts.
const costReportMaxLabelFilterValues = 100

const invalidLabelFilter = "Invalid label filter"

// CostReportUnitCostLabelModel is one condition of a label filter.
type CostReportUnitCostLabelModel struct {
	Key    types.String `tfsdk:"key"`
	Values types.Set    `tfsdk:"values"`
}

var costReportUnitCostLabelAttrTypes = map[string]attr.Type{
	"key":    types.StringType,
	"values": types.SetType{ElemType: types.StringType},
}

var costReportUnitCostLabelType = types.ObjectType{AttrTypes: costReportUnitCostLabelAttrTypes}

// unitCostLabelFilterSchema is the label_filter of a report's unit cost, a report's series and an
// alert's unit cost: which of the business metric's values the owner counts.
func unitCostLabelFilterSchema(owner string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional: true,
		Description: fmt.Sprintf("Which of the business metric's values the %s counts: a value counts when "+
			"its label in every listed column is one of that column's values. Each `key` is a label "+
			"column of the metric, listed once ignoring case, in at most %d conditions. "+
			"Unset counts every value.", owner, businessMetricMaxLabelColumns),
		Validators: []validator.List{
			listvalidator.SizeBetween(1, businessMetricMaxLabelColumns),
		},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"key": schema.StringAttribute{
					Required:    true,
					Description: fmt.Sprintf("A label column of the metric, at most %d characters.", businessMetricMaxLabelLength),
				},
				"values": schema.SetAttribute{
					Required:    true,
					ElementType: types.StringType,
					Description: fmt.Sprintf("The labels of that column that count, any one of them: "+
						"at most %d, each listed once and at most %d characters.",
						costReportMaxLabelFilterValues, businessMetricMaxLabelLength),
					Validators: []validator.Set{
						setvalidator.SizeAtLeast(1),
					},
				},
			},
		},
	}
}

// validateUnitCostLabelFilter holds the filter at filter to the API's rules, which it applies after
// trimming each key and value: a key of 1 to the label length, listed once ignoring case, and 1 to
// costReportMaxLabelFilterValues values of 1 to the label length, each listed once.
func validateUnitCostLabelFilter(ctx context.Context, list types.List, filter path.Path, diags *diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return
	}
	var conditions []types.Object
	diags.Append(list.ElementsAs(ctx, &conditions, false)...)
	seen := map[string]int{}
	for i, object := range conditions {
		at := filter.AtListIndex(i)
		// A condition unknown as a whole reads with a null key and values, and is left to the API.
		var condition CostReportUnitCostLabelModel
		diags.Append(object.As(ctx, &condition, basetypes.ObjectAsOptions{UnhandledUnknownAsEmpty: true})...)
		if !condition.Key.IsUnknown() && !condition.Key.IsNull() {
			key := strings.TrimSpace(condition.Key.ValueString())
			folded := ignoringCase(key)
			switch first, repeated := seen[folded]; {
			case key == "" || utf16Length(key) > businessMetricMaxLabelLength:
				diags.AddAttributeError(at.AtName("key"), invalidLabelFilter,
					fmt.Sprintf("%s: a label column is named in 1 to %d characters.", at.AtName("key"), businessMetricMaxLabelLength))
			case repeated:
				diags.AddAttributeError(at.AtName("key"), invalidLabelFilter,
					fmt.Sprintf("%s repeats the label column of %s, ignoring case: list its values in one condition.",
						at.AtName("key"), filter.AtListIndex(first)))
			default:
				seen[folded] = i
			}
		}
		if condition.Values.IsNull() || condition.Values.IsUnknown() {
			continue
		}
		var values []types.String
		diags.Append(condition.Values.ElementsAs(ctx, &values, false)...)
		distinct := map[string]bool{}
		for _, value := range values {
			if value.IsUnknown() {
				continue
			}
			// A null label reads as empty, which the API refuses as it does an empty one.
			trimmed := strings.TrimSpace(value.ValueString())
			if trimmed == "" || utf16Length(trimmed) > businessMetricMaxLabelLength {
				diags.AddAttributeError(at.AtName("values"), invalidLabelFilter,
					fmt.Sprintf("%s: a label is 1 to %d characters, not %q.", at.AtName("values"), businessMetricMaxLabelLength, value.ValueString()))
			} else if distinct[trimmed] {
				diags.AddAttributeError(at.AtName("values"), invalidLabelFilter,
					fmt.Sprintf("%s lists the label %q twice, the spaces around it aside: list it once.", at.AtName("values"), trimmed))
			}
			distinct[trimmed] = true
		}
		if len(distinct) > costReportMaxLabelFilterValues {
			diags.AddAttributeError(at.AtName("values"), invalidLabelFilter,
				fmt.Sprintf("%s: a condition counts at most %d labels.", at.AtName("values"), costReportMaxLabelFilterValues))
		}
	}
}

// unitCostLabelFilter is the configured label filter as a request sends it: nil while it is unset or
// unknown.
func unitCostLabelFilter(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.UnitCostLabelConditionRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var conditions []CostReportUnitCostLabelModel
	diags.Append(list.ElementsAs(ctx, &conditions, false)...)
	filter := make([]costnative.UnitCostLabelConditionRequest, len(conditions))
	for i, condition := range conditions {
		values := []string{}
		diags.Append(condition.Values.ElementsAs(ctx, &values, false)...)
		filter[i] = costnative.UnitCostLabelConditionRequest{Key: condition.Key.ValueString(), Values: values}
	}
	return &filter
}

// unitCostLabelList is the API's label filter as label_filter: null when there is none, as an unset
// attribute reads. The API trims every key and value, so a configured filter that normalizes to the stored
// one is kept as configured.
func unitCostLabelList(ctx context.Context, configured types.List, filter []costnative.UnitCostLabelCondition) types.List {
	if len(filter) == 0 {
		return types.ListNull(costReportUnitCostLabelType)
	}
	if normalizesTo(ctx, configured, filter) {
		return configured
	}
	conditions := make([]attr.Value, len(filter))
	for i, condition := range filter {
		conditions[i] = types.ObjectValueMust(costReportUnitCostLabelAttrTypes, map[string]attr.Value{
			"key": types.StringValue(condition.Key), "values": setOfStrings(condition.Values),
		})
	}
	return types.ListValueMust(costReportUnitCostLabelType, conditions)
}

// normalizesTo reports whether the configured label filter is the stored one once the API has
// normalized it, condition by condition: the key and the values trimmed.
func normalizesTo(ctx context.Context, configured types.List, stored []costnative.UnitCostLabelCondition) bool {
	if configured.IsNull() || configured.IsUnknown() {
		return false
	}
	var conditions []CostReportUnitCostLabelModel
	if configured.ElementsAs(ctx, &conditions, false).HasError() || len(conditions) != len(stored) {
		return false
	}
	for i, condition := range conditions {
		var values []string
		if condition.Values.ElementsAs(ctx, &values, false).HasError() ||
			strings.TrimSpace(condition.Key.ValueString()) != stored[i].Key {
			return false
		}
		for j, value := range values {
			values[j] = strings.TrimSpace(value)
		}
		slices.Sort(values)
		if !slices.Equal(values, slices.Sorted(slices.Values(stored[i].Values))) {
			return false
		}
	}
	return true
}
