package resources

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// SegmentSplitModel is how a shared segment's pool is split.
type SegmentSplitModel struct {
	Method              types.String `tfsdk:"method"`
	Targets             types.List   `tfsdk:"targets"`
	BusinessMetricID    types.String `tfsdk:"business_metric_id"`
	LabelColumn         types.String `tfsdk:"label_column"`
	LabelPattern        types.String `tfsdk:"label_pattern"`
	IsMeasuredUsageOnly types.Bool   `tfsdk:"is_measured_usage_only"`
	JoinKeys            types.List   `tfsdk:"join_keys"`
}

// SegmentSplitJoinKeyModel pairs a cost field with a label column of a business metric split's metric.
type SegmentSplitJoinKeyModel struct {
	Field       types.String `tfsdk:"field"`
	TagKey      types.String `tfsdk:"tag_key"`
	LabelColumn types.String `tfsdk:"label_column"`
}

// SegmentSplitTargetModel is one direct segment a split gives a share to.
type SegmentSplitTargetModel struct {
	SegmentID    types.String  `tfsdk:"segment_id"`
	Percent      types.Float64 `tfsdk:"percent"`
	MatchValues  types.Set     `tfsdk:"match_values"`
	MatchPattern types.String  `tfsdk:"match_pattern"`
}

var segmentSplitTargetType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"segment_id":    types.StringType,
	"percent":       types.Float64Type,
	"match_values":  types.SetType{ElemType: types.StringType},
	"match_pattern": types.StringType,
}}

var segmentSplitJoinKeyType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"field":        types.StringType,
	"tag_key":      types.StringType,
	"label_column": types.StringType,
}}

var segmentSplitAttrTypes = map[string]attr.Type{
	"method":                 types.StringType,
	"targets":                types.ListType{ElemType: segmentSplitTargetType},
	"business_metric_id":     types.StringType,
	"label_column":           types.StringType,
	"label_pattern":          types.StringType,
	"is_measured_usage_only": types.BoolType,
	"join_keys":              types.ListType{ElemType: segmentSplitJoinKeyType},
}

var segmentSplitMethods = []costnative.SegmentSplitMethod{
	costnative.SegmentSplitMethodProportional, costnative.SegmentSplitMethodEven, costnative.SegmentSplitMethodPercent,
	costnative.SegmentSplitMethodBusinessMetric,
}

var segmentSplitJoinFields = []costnative.SegmentSplitJoinField{
	costnative.SegmentSplitJoinFieldSubAccount, costnative.SegmentSplitJoinFieldBillingAccount, costnative.SegmentSplitJoinFieldServiceName,
	costnative.SegmentSplitJoinFieldServiceCategory, costnative.SegmentSplitJoinFieldRegion, costnative.SegmentSplitJoinFieldResourceGroup,
	costnative.SegmentSplitJoinFieldCluster, costnative.SegmentSplitJoinFieldNamespace, costnative.SegmentSplitJoinFieldNodePool,
	costnative.SegmentSplitJoinFieldWorkload, costnative.SegmentSplitJoinFieldUsageUnit, costnative.SegmentSplitJoinFieldTag,
}

// The API's limits on a split.
const (
	segmentSplitMaxTargets           = 100
	segmentSplitMaxLabelColumnLength = 100
	segmentSplitMaxMatchValues       = 100
	segmentSplitMaxPatternLength     = 500
	segmentSplitMaxTagKeyLength      = costReportMaxGroupingKeyLength
	segmentSplitMaxJoinKeys          = 3
)

func segmentSplitSchema() schema.SingleNestedAttribute {
	text := func(most int, description string) schema.StringAttribute {
		return schema.StringAttribute{
			Optional: true, Description: description, Validators: []validator.String{validators.UTF16LengthBetween(1, most)},
		}
	}
	joinColumn := text(segmentSplitMaxLabelColumnLength, "The metric's label column whose values match the field's exactly. It is not the "+
		"split's own `label_column`, and serves one field.")
	joinColumn.Optional, joinColumn.Required = false, true
	return schema.SingleNestedAttribute{
		Optional: true,
		Description: "How the segment's pool is split across direct segments of its workspace. Without it, the pool is split " +
			"by their direct cost (`proportional`). A change applies to past months too.",
		Attributes: map[string]schema.Attribute{
			"method": schema.StringAttribute{
				Required: true,
				Description: "`proportional` splits the pool by each direct segment's positive direct cost and names no targets. " +
					"`even` gives two or more targets the same share. `percent` gives each target its percent, which add up " +
					"to exactly 100. `businessMetric` splits each day's pool by a business metric's usage that day: each label of " +
					"`label_column` goes to the first target whose name, `match_values` or `match_pattern` takes it.",
				Validators: []validator.String{oneOf(segmentSplitMethods...)},
			},
			"business_metric_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the workspace's business metric a `businessMetric` split goes by. Required for that method, refused " +
					"for any other.",
				Validators: []validator.String{validators.TokenPrefix(businessMetricIDPrefix)},
			},
			"label_column": text(segmentSplitMaxLabelColumnLength, "The metric's label column whose values decide which target the "+
				"usage belongs to. Required for a `businessMetric` split, refused for any other."),
			"label_pattern": text(segmentSplitMaxPatternLength, "A regular expression in RE2 syntax a `businessMetric` split reads each label through "+
				"before it looks for a target. Its one capture group is the value, or the whole match without one, and a label "+
				"it does not match goes to no target. Without it, each label is read whole."),
			"is_measured_usage_only": schema.BoolAttribute{
				Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Whether a `businessMetric` split divides only the usage the metric counted, by the metric's own unit. The rest " +
					"of the pool's quantity in that unit stays undistributed. `true` is refused for any other method. Defaults to " +
					"`false`, which divides the whole pool.",
			},
			"join_keys": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("The cost fields a `businessMetric` split matches usage to cost by, at most %d. A cost line is then "+
					"shared only by the usage whose labels hold its values of those fields.", segmentSplitMaxJoinKeys),
				Validators: []validator.List{listvalidator.SizeBetween(1, segmentSplitMaxJoinKeys)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"field": schema.StringAttribute{
							Required:    true,
							Description: "The cost field whose value is matched: one of " + spelled(segmentSplitJoinFields) + ".",
							Validators:  []validator.String{oneOf(segmentSplitJoinFields...)},
						},
						"tag_key": text(segmentSplitMaxTagKeyLength,
							"The tag key to match by. Required when `field` is `tag`, refused otherwise."),
						"label_column": joinColumn,
					},
				},
			},
			"targets": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("The direct segments of the workspace that receive a share, in order, each once and at most "+
					"%d. The last one takes the rounding remainder. A `proportional` split takes none.", segmentSplitMaxTargets),
				Validators: []validator.List{listvalidator.SizeBetween(1, segmentSplitMaxTargets)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"segment_id": schema.StringAttribute{
							Required:    true,
							Description: "ID of a direct segment in the same workspace.",
							Validators:  []validator.String{validators.TokenPrefix("seg_")},
						},
						"percent": schema.Float64Attribute{
							Optional: true,
							Description: "The target's percent of the pool in a `percent` split, above 0 and at most 100 with at most " +
								"two decimals. Refused for any other method.",
						},
						"match_values": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: fmt.Sprintf("The labels a `businessMetric` split gives this target besides the segment's own name, "+
								"compared ignoring case and the spaces around them, each once and at most %d. Refused for any other method.", segmentSplitMaxMatchValues),
							Validators: []validator.Set{
								setvalidator.SizeBetween(1, segmentSplitMaxMatchValues),
								validators.DistinctIgnoringCase(),
							},
						},
						"match_pattern": text(segmentSplitMaxPatternLength, "A regular expression in RE2 syntax for the labels a `businessMetric` split "+
							"gives this target. Refused for any other method."),
					},
				},
			},
		},
	}
}

// validateSegmentSplit refuses at plan the splits the API refuses on apply: proportional names no
// targets, even names at least two and no percents, percent gives every target a percent above 0
// and at most 100 with at most two decimals, summing to exactly 100, and businessMetric names its metric,
// its label column and at least one target, with no percents. Only a business metric split names a metric,
// a label column, match values or a pattern. Targets are distinct.
func validateSegmentSplit(ctx context.Context, value types.Object, diags *diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	var split SegmentSplitModel
	diags.Append(value.As(ctx, &split, basetypes.ObjectAsOptions{})...)
	if diags.HasError() || split.Method.IsUnknown() || split.Targets.IsUnknown() {
		return
	}
	targets := []SegmentSplitTargetModel{}
	if !split.Targets.IsNull() {
		var objects []types.Object
		diags.Append(split.Targets.ElementsAs(ctx, &objects, false)...)
		for _, object := range objects {
			// A target not known yet reads with a null segment, and leaves the percents to the API.
			var target SegmentSplitTargetModel
			diags.Append(object.As(ctx, &target, basetypes.ObjectAsOptions{UnhandledUnknownAsEmpty: true})...)
			if object.IsUnknown() {
				target.Percent = types.Float64Unknown()
			}
			targets = append(targets, target)
		}
		if diags.HasError() {
			return
		}
	}

	at := path.Root("split").AtName("targets")
	method := costnative.SegmentSplitMethod(split.Method.ValueString())
	isMetric := method == costnative.SegmentSplitMethodBusinessMetric
	if !isMetric {
		for name, value := range map[string]attr.Value{
			"business_metric_id": split.BusinessMetricID, "label_column": split.LabelColumn, "label_pattern": split.LabelPattern,
			"join_keys": split.JoinKeys,
		} {
			if !value.IsNull() && !value.IsUnknown() {
				diags.AddAttributeError(path.Root("split").AtName(name), "Only a business metric split goes by a metric",
					name+" belongs to a business metric split. Remove it or use method = \"businessMetric\".")
			}
		}
		if split.IsMeasuredUsageOnly.ValueBool() {
			diags.AddAttributeError(path.Root("split").AtName("is_measured_usage_only"), "Only a business metric split goes by a metric",
				"is_measured_usage_only = true belongs to a business metric split. Remove it or use method = \"businessMetric\".")
		}
		for i, target := range targets {
			if !target.MatchValues.IsNull() || !target.MatchPattern.IsNull() {
				diags.AddAttributeError(at.AtListIndex(i), "Only a business metric split matches labels",
					"match_values and match_pattern name a business metric split's labels. Remove them or use method = \"businessMetric\".")
			}
		}
	}
	switch method {
	case costnative.SegmentSplitMethodProportional:
		if len(targets) > 0 {
			diags.AddAttributeError(at, "Proportional split names no targets",
				"A proportional split spreads across every direct segment by its direct cost. Remove targets.")
		}
		return
	case costnative.SegmentSplitMethodEven:
		if len(targets) < 2 {
			diags.AddAttributeError(at, "Even split needs two targets", "An even split names at least two targets.")
		}
	case costnative.SegmentSplitMethodPercent:
		if len(targets) == 0 {
			diags.AddAttributeError(at, "Percent split needs targets",
				"A percent split names its targets, each with a percent, summing to exactly 100.")
		}
	case costnative.SegmentSplitMethodBusinessMetric:
		if split.BusinessMetricID.IsNull() {
			diags.AddAttributeError(path.Root("split").AtName("business_metric_id"), "Business metric split needs a metric",
				"A business metric split names the business metric whose usage weighs the shares.")
		}
		if split.LabelColumn.IsNull() {
			diags.AddAttributeError(path.Root("split").AtName("label_column"), "Business metric split needs a label column",
				"A business metric split names the metric's label column whose values go to the targets.")
		}
		if len(targets) == 0 {
			diags.AddAttributeError(at, "Business metric split needs targets",
				"A business metric split names at least one target to take the labels of its metric.")
		}
		validateSegmentSplitJoinKeys(ctx, split, diags)
	default:
		return
	}

	seen := map[string]bool{}
	hundredthsTotal, percentsKnown := int64(0), true
	for i, target := range targets {
		if id := target.SegmentID; !id.IsNull() && !id.IsUnknown() {
			if seen[id.ValueString()] {
				diags.AddAttributeError(at.AtListIndex(i).AtName("segment_id"), "Split names a target twice",
					fmt.Sprintf("%s is already a target of this split, which names each target once.", id.ValueString()))
			}
			seen[id.ValueString()] = true
		}
		percent := target.Percent
		if percent.IsUnknown() {
			percentsKnown = false
			continue
		}
		where := at.AtListIndex(i).AtName("percent")
		if method != costnative.SegmentSplitMethodPercent {
			if !percent.IsNull() {
				diags.AddAttributeError(where, "Only a percent split takes percents",
					fmt.Sprintf("A split of method %s decides each target's share itself.", method))
			}
			continue
		}
		if percent.IsNull() {
			diags.AddAttributeError(where, "Percent split target needs a percent",
				"Each target of a percent split takes a percent above 0 and at most 100.")
			percentsKnown = false
			continue
		}
		value := percent.ValueFloat64()
		hundredths := math.Round(value * 100)
		if value <= 0 || value > 100 || hundredths/100 != value {
			diags.AddAttributeError(where, "Invalid split percent",
				fmt.Sprintf("%v is not a percent above 0 and at most 100 with at most two decimals.", value))
			percentsKnown = false
			continue
		}
		hundredthsTotal += int64(hundredths)
	}
	// Summed in hundredths: summed as float64, 0.01 + 64.04 + 35.95 is 100.00000000000001.
	if method == costnative.SegmentSplitMethodPercent && percentsKnown && len(targets) > 0 && hundredthsTotal != 100_00 {
		diags.AddAttributeError(at, "Split percents do not sum to 100",
			fmt.Sprintf("A percent split's percents sum to exactly 100. These sum to %.2f.", float64(hundredthsTotal)/100))
	}
}

// validateSegmentSplitJoinKeys refuses what the API would of a business metric split's join keys: a tag join
// without a tag key, a tag key on another field, the split's own label column, and one column
// joined twice. Unknown values are left to the apply.
func validateSegmentSplitJoinKeys(ctx context.Context, split SegmentSplitModel, diags *diag.Diagnostics) {
	if split.JoinKeys.IsNull() || split.JoinKeys.IsUnknown() {
		return
	}
	var objects []types.Object
	diags.Append(split.JoinKeys.ElementsAs(ctx, &objects, false)...)
	at := path.Root("split").AtName("join_keys")
	columns := map[string]bool{}
	for i, object := range objects {
		if object.IsUnknown() {
			continue
		}
		var key SegmentSplitJoinKeyModel
		diags.Append(object.As(ctx, &key, basetypes.ObjectAsOptions{})...)
		if !key.Field.IsUnknown() && !key.TagKey.IsUnknown() {
			isTag := key.Field.ValueString() == string(costnative.SegmentSplitJoinFieldTag)
			if isTag && key.TagKey.IsNull() {
				diags.AddAttributeError(at.AtListIndex(i).AtName("tag_key"), "Tag join needs a tag key",
					"A join on field = \"tag\" names the tag key whose value places a row in its group.")
			}
			if !isTag && !key.TagKey.IsNull() {
				diags.AddAttributeError(at.AtListIndex(i).AtName("tag_key"), "Only a tag join names a tag key",
					"tag_key belongs to field = \"tag\". Remove it.")
			}
		}
		if key.LabelColumn.IsUnknown() || key.LabelColumn.IsNull() {
			continue
		}
		column := strings.TrimSpace(key.LabelColumn.ValueString())
		if !split.LabelColumn.IsUnknown() && !split.LabelColumn.IsNull() && column == strings.TrimSpace(split.LabelColumn.ValueString()) {
			diags.AddAttributeError(at.AtListIndex(i).AtName("label_column"), "Join key uses the split's label column",
				"The split's label_column maps labels to targets, so it cannot also join a cost field.")
		}
		if columns[column] {
			diags.AddAttributeError(at.AtListIndex(i).AtName("label_column"), "Label column joined twice",
				fmt.Sprintf("%s already joins a cost field, and each label column joins one.", column))
		}
		columns[column] = true
	}
}

// segmentSplitInput is the configured split as the API takes it. The API keeps the split an update
// leaves out, so an unset one is sent as the proportional split it means.
func segmentSplitInput(ctx context.Context, value types.Object, diags *diag.Diagnostics) *costnative.SegmentSplitRequest {
	if value.IsNull() || value.IsUnknown() {
		return &costnative.SegmentSplitRequest{Method: costnative.Ptr(costnative.SegmentSplitMethodProportional)}
	}
	var split SegmentSplitModel
	diags.Append(value.As(ctx, &split, basetypes.ObjectAsOptions{})...)
	input := &costnative.SegmentSplitRequest{
		Method:              knownAs[costnative.SegmentSplitMethod](split.Method),
		BusinessMetricID:    knownString(split.BusinessMetricID),
		LabelColumn:         knownString(split.LabelColumn),
		LabelPattern:        knownString(split.LabelPattern),
		IsMeasuredUsageOnly: knownBool(split.IsMeasuredUsageOnly),
	}
	if !split.JoinKeys.IsNull() && !split.JoinKeys.IsUnknown() {
		var keys []SegmentSplitJoinKeyModel
		diags.Append(split.JoinKeys.ElementsAs(ctx, &keys, false)...)
		joinKeys := make([]costnative.SegmentSplitJoinKeyRequest, len(keys))
		for i, key := range keys {
			joinKeys[i] = costnative.SegmentSplitJoinKeyRequest{
				Field: costnative.SegmentSplitJoinField(key.Field.ValueString()), TagKey: knownString(key.TagKey),
				LabelColumn: key.LabelColumn.ValueString(),
			}
		}
		input.JoinKeys = &joinKeys
	}
	if !split.Targets.IsNull() && !split.Targets.IsUnknown() {
		var planned []SegmentSplitTargetModel
		diags.Append(split.Targets.ElementsAs(ctx, &planned, false)...)
		targets := make([]costnative.SegmentSplitTargetRequest, len(planned))
		for i, target := range planned {
			targets[i] = costnative.SegmentSplitTargetRequest{
				SegmentID: target.SegmentID.ValueString(), Percent: knownFloat(target.Percent),
				MatchValues: knownStrings(ctx, target.MatchValues, diags), MatchPattern: knownString(target.MatchPattern),
			}
		}
		input.Targets = &targets
	}
	return input
}

// segmentSplitObject is the API's split as the split attribute. An unset split is proportional, so a
// proportional one reads as null while the configuration sets none. The API trims the texts,
// which keep the configured spelling.
func segmentSplitObject(ctx context.Context, split *costnative.SegmentSplit, prior types.Object, diags *diag.Diagnostics) types.Object {
	configured := !prior.IsNull() && !prior.IsUnknown()
	if split == nil || split.Method == costnative.SegmentSplitMethodProportional && !configured {
		return types.ObjectNull(segmentSplitAttrTypes)
	}
	var was SegmentSplitModel
	var wasTargets []SegmentSplitTargetModel
	var wasKeys []SegmentSplitJoinKeyModel
	if configured {
		diags.Append(prior.As(ctx, &was, basetypes.ObjectAsOptions{})...)
	}
	if !was.Targets.IsNull() && !was.Targets.IsUnknown() {
		diags.Append(was.Targets.ElementsAs(ctx, &wasTargets, false)...)
	}
	if !was.JoinKeys.IsNull() && !was.JoinKeys.IsUnknown() {
		diags.Append(was.JoinKeys.ElementsAs(ctx, &wasKeys, false)...)
	}

	model := SegmentSplitModel{
		Method:              types.StringValue(string(split.Method)),
		BusinessMetricID:    optionalString(split.BusinessMetricID),
		LabelColumn:         sameOptionalTrimmed(was.LabelColumn, split.LabelColumn),
		LabelPattern:        sameOptionalTrimmed(was.LabelPattern, split.LabelPattern),
		IsMeasuredUsageOnly: types.BoolValue(split.IsMeasuredUsageOnly),
		Targets:             types.ListNull(segmentSplitTargetType),
		JoinKeys:            types.ListNull(segmentSplitJoinKeyType),
	}
	if len(split.Targets) > 0 {
		targets := make([]SegmentSplitTargetModel, len(split.Targets))
		for i, target := range split.Targets {
			var before SegmentSplitTargetModel
			if i < len(wasTargets) && wasTargets[i].SegmentID.ValueString() == target.SegmentID {
				before = wasTargets[i]
			}
			targets[i] = SegmentSplitTargetModel{
				SegmentID:    types.StringValue(target.SegmentID),
				Percent:      samePercent(before.Percent, target.Percent),
				MatchValues:  sameMatchValues(ctx, before.MatchValues, target.MatchValues, diags),
				MatchPattern: sameOptionalTrimmed(before.MatchPattern, target.MatchPattern),
			}
		}
		list, d := types.ListValueFrom(ctx, segmentSplitTargetType, targets)
		diags.Append(d...)
		model.Targets = list
	}
	if len(split.JoinKeys) > 0 {
		keys := make([]SegmentSplitJoinKeyModel, len(split.JoinKeys))
		for i, key := range split.JoinKeys {
			var before SegmentSplitJoinKeyModel
			if i < len(wasKeys) {
				before = wasKeys[i]
			}
			keys[i] = SegmentSplitJoinKeyModel{
				Field:       types.StringValue(string(key.Field)),
				TagKey:      sameOptionalTrimmed(before.TagKey, key.TagKey),
				LabelColumn: sameTrimmed(before.LabelColumn, key.LabelColumn),
			}
		}
		list, d := types.ListValueFrom(ctx, segmentSplitJoinKeyType, keys)
		diags.Append(d...)
		model.JoinKeys = list
	}
	object, d := types.ObjectValueFrom(ctx, segmentSplitAttrTypes, model)
	diags.Append(d...)
	return object
}

// sameMatchValues keeps the configured labels where the API answers the same ones, each trimmed.
func sameMatchValues(ctx context.Context, configured types.Set, stored []string, diags *diag.Diagnostics) types.Set {
	if !configured.IsNull() && !configured.IsUnknown() {
		var values []string
		diags.Append(configured.ElementsAs(ctx, &values, false)...)
		if slices.Equal(foldedLabels(values), foldedLabels(stored)) {
			return configured
		}
	}
	return setOfStrings(stored)
}

// foldedLabels is each label once, trimmed and in lower case, in order.
func foldedLabels(labels []string) []string {
	folded := make([]string, len(labels))
	for i, label := range labels {
		folded[i] = strings.ToLower(strings.TrimSpace(label))
	}
	slices.Sort(folded)
	return slices.Compact(folded)
}

// samePercent keeps the prior percent where the API answers the same number. Terraform hands a
// configured 33.33 back from state at a higher precision than the float64 the API's answer decodes
// to, and the two compare unequal, so without it every refresh would read a percent split as changed.
func samePercent(prior types.Float64, read *float64) types.Float64 {
	if read != nil && !prior.IsNull() && !prior.IsUnknown() && prior.ValueFloat64() == *read {
		return prior
	}
	return types.Float64PointerValue(read)
}
