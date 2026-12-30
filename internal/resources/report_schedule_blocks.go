package resources

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API's limits on a delivery's blocks, which ValidateConfig holds a plan to.
const (
	scheduleMaxBlocks        = 10
	scheduleMaxChangesBlocks = 3
	scheduleMinBlockLimit    = 5
	scheduleMaxBlockLimit    = 50
	scheduleMaxTextLength    = 1000
	scheduleMaxTextLines     = 20
	scheduleMaxChangeLevels  = 4
	scheduleTopGroupsLimit   = 5
	scheduleChangesLimit     = 10
)

const invalidScheduleBlock = "Invalid block"

var (
	scheduleWeekdays = []costnative.DayOfWeek{
		costnative.DayOfWeekMonday, costnative.DayOfWeekTuesday, costnative.DayOfWeekWednesday, costnative.DayOfWeekThursday,
		costnative.DayOfWeekFriday, costnative.DayOfWeekSaturday, costnative.DayOfWeekSunday,
	}
	scheduleWeeksOfMonth = []costnative.WeekOfMonth{
		costnative.WeekOfMonthFirst, costnative.WeekOfMonthSecond, costnative.WeekOfMonthThird, costnative.WeekOfMonthFourth,
		costnative.WeekOfMonthLast,
	}
	scheduleBlockKinds = []costnative.ReportScheduleBlockType{
		costnative.ReportScheduleBlockTypeSummary, costnative.ReportScheduleBlockTypeTopGroups,
		costnative.ReportScheduleBlockTypeChanges, costnative.ReportScheduleBlockTypeAlerts,
		costnative.ReportScheduleBlockTypeText, costnative.ReportScheduleBlockTypeDivider,
		costnative.ReportScheduleBlockTypeSavings,
	}
	changeDirections = []costnative.ChangeDirection{
		costnative.ChangeDirectionBoth, costnative.ChangeDirectionIncreases, costnative.ChangeDirectionDecreases,
	}
	changeLayouts          = []costnative.ChangeLayout{costnative.ChangeLayoutTree, costnative.ChangeLayoutTable}
	scheduleBlockAttrTypes = map[string]attr.Type{
		"type":            types.StringType,
		"limit":           types.Int64Type,
		"group_by":        types.ListType{ElemType: costReportGroupingType},
		"min_amount":      types.StringType,
		"min_percent":     types.Float64Type,
		"direction":       types.StringType,
		"layout":          types.StringType,
		"text":            types.StringType,
		"savings_view_id": types.StringType,
	}
)

// BreakdownBlockModel is what a section of a delivery and one of an alert's message have in common.
type BreakdownBlockModel struct {
	Type       types.String  `tfsdk:"type"`
	Limit      types.Int64   `tfsdk:"limit"`
	GroupBy    types.List    `tfsdk:"group_by"`
	MinAmount  types.String  `tfsdk:"min_amount"`
	MinPercent types.Float64 `tfsdk:"min_percent"`
	Direction  types.String  `tfsdk:"direction"`
	Layout     types.String  `tfsdk:"layout"`
}

// ReportScheduleBlockModel is one section of a delivery's message.
type ReportScheduleBlockModel struct {
	BreakdownBlockModel
	Text types.String `tfsdk:"text"`
	// SavingsViewID is a savings block's savings view.
	SavingsViewID types.String `tfsdk:"savings_view_id"`
}

// spelled lists the values of an enum for a description, each as code.
func spelled[T ~string](values []T) string {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = "`" + string(value) + "`"
	}
	return strings.Join(texts, ", ")
}

func scheduleBlocksSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional: true,
		Description: fmt.Sprintf("The message's sections in order, at most %d, of which at most %d are `changes`. "+
			"Without it the schedule sends the standard message.", scheduleMaxBlocks, scheduleMaxChangesBlocks),
		Validators: []validator.List{listvalidator.SizeBetween(1, scheduleMaxBlocks)},
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"type": schema.StringAttribute{
					Required:    true,
					Description: "What the section holds: one of " + spelled(scheduleBlockKinds) + ". Each type takes only its own options.",
					Validators:  []validator.String{oneOf(scheduleBlockKinds...)},
				},
				"limit": schema.Int64Attribute{
					Optional:      true,
					Computed:      true,
					PlanModifiers: blockLimit(),
					Description: fmt.Sprintf("How many groups a `topGroups` or `changes` section lists, %d to %d. Defaults to %d for "+
						"`topGroups` and %d for `changes`.",
						scheduleMinBlockLimit, scheduleMaxBlockLimit, scheduleTopGroupsLimit, scheduleChangesLimit),
					Validators: []validator.Int64{int64validator.Between(scheduleMinBlockLimit, scheduleMaxBlockLimit)},
				},
				"group_by": schema.ListNestedAttribute{
					Optional: true,
					Description: fmt.Sprintf("The dimensions a `changes` section is broken down by, one level each, 1 to %d in order. "+
						"Required for that section.", scheduleMaxChangeLevels),
					Validators:   []validator.List{listvalidator.SizeBetween(1, scheduleMaxChangeLevels)},
					NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
				},
				"min_amount": schema.StringAttribute{
					Optional:      true,
					Computed:      true,
					PlanModifiers: changesText("0"),
					Description: "The smallest change a `changes` section shows, up or down, in the report's currency, as a " +
						"decimal string. Defaults to 0.",
					Validators: []validator.String{nonNegativeDecimal()},
				},
				"min_percent": schema.Float64Attribute{
					Optional:      true,
					Computed:      true,
					PlanModifiers: changesMinPercent(),
					Description: "The smallest change a `changes` section shows, up or down, in percent of the cost before. " +
						"Defaults to 0.",
					Validators: []validator.Float64{float64validator.AtLeast(0)},
				},
				"direction": schema.StringAttribute{
					Optional:      true,
					Computed:      true,
					PlanModifiers: changesText(string(costnative.ChangeDirectionBoth)),
					Description: "Which changes a `changes` section shows: one of " + spelled(changeDirections) + ". Defaults to `" +
						string(costnative.ChangeDirectionBoth) + "`.",
					Validators: []validator.String{oneOf(changeDirections...)},
				},
				"layout": schema.StringAttribute{
					Optional:      true,
					Computed:      true,
					PlanModifiers: changesText(string(costnative.ChangeLayoutTree)),
					Description: "How a `changes` section is laid out: a `tree`, the default, or a `table` of the deepest level " +
						"with its full path.",
					Validators: []validator.String{oneOf(changeLayouts...)},
				},
				"text": schema.StringAttribute{
					Optional: true,
					Description: fmt.Sprintf("The plain text of a `text` section, at most %d characters and %d lines. It may hold the "+
						"placeholders {report}, {schedule}, {period}, {total}, {change} and {dataThrough}.",
						scheduleMaxTextLength, scheduleMaxTextLines),
				},
				"savings_view_id": schema.StringAttribute{
					Optional: true,
					Description: "The savings view of the workspace a `savings` section lists. Required for that section, and " +
						"storing one needs a token with `viewSavingsFindings` on the workspace.",
					Validators: []validator.String{validators.TokenPrefix("svw_")},
				},
			},
		},
	}
}

// validateScheduleDays refuses at plan the days the API refuses for the schedule type.
func validateScheduleDays(model ReportScheduleResourceModel, diags *diag.Diagnostics) {
	if model.Frequency.IsUnknown() || model.DayOfWeek.IsUnknown() || model.DayOfMonth.IsUnknown() || model.WeekOfMonth.IsUnknown() {
		return
	}
	weekday, day, week := !model.DayOfWeek.IsNull(), !model.DayOfMonth.IsNull(), !model.WeekOfMonth.IsNull()
	refuse := func(attribute, problem string) {
		diags.AddAttributeError(path.Root(attribute), "Invalid schedule day", problem)
	}
	switch costnative.ReportScheduleFrequency(model.Frequency.ValueString()) {
	case costnative.ReportScheduleFrequencyWeekly:
		if day {
			refuse("day_of_month", "A weekly schedule takes day_of_week, not day_of_month.")
		}
		if week {
			refuse("week_of_month", "Only a monthly schedule takes week_of_month.")
		}
	case costnative.ReportScheduleFrequencyMonthly:
		switch {
		case week && day:
			refuse("day_of_month", "A monthly schedule takes day_of_month or week_of_month, not both.")
		case week && !weekday:
			refuse("day_of_week", "week_of_month needs the day_of_week it sends on.")
		case !week && weekday:
			refuse("week_of_month", "A monthly schedule takes day_of_week only with week_of_month.")
		}
	default:
		for attribute, set := range map[string]bool{"day_of_week": weekday, "day_of_month": day, "week_of_month": week} {
			if set {
				refuse(attribute, fmt.Sprintf("A schedule of type %s takes no day.", model.Frequency.ValueString()))
			}
		}
	}
}

// validateScheduleBlocks refuses at plan the blocks the API refuses: an option of another kind,
// a changes block without levels, a text block without text, a savings block without its view, and
// more than three changes blocks.
func validateScheduleBlocks(ctx context.Context, list types.List, diags *diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return
	}
	var blocks []ReportScheduleBlockModel
	diags.Append(list.ElementsAs(ctx, &blocks, true)...)
	changes := 0
	for i, block := range blocks {
		if block.Type.IsUnknown() {
			continue
		}
		at := path.Root("blocks").AtListIndex(i)
		kind := costnative.ReportScheduleBlockType(block.Type.ValueString())
		changing := kind == costnative.ReportScheduleBlockTypeChanges
		limited := changing || kind == costnative.ReportScheduleBlockTypeTopGroups
		for attribute, foreign := range map[string]bool{
			"limit":           !limited && !block.Limit.IsNull(),
			"group_by":        !changing && !block.GroupBy.IsNull(),
			"min_amount":      !changing && !block.MinAmount.IsNull(),
			"min_percent":     !changing && !block.MinPercent.IsNull(),
			"direction":       !changing && !block.Direction.IsNull(),
			"layout":          !changing && !block.Layout.IsNull(),
			"text":            kind != costnative.ReportScheduleBlockTypeText && !block.Text.IsNull(),
			"savings_view_id": kind != costnative.ReportScheduleBlockTypeSavings && !block.SavingsViewID.IsNull(),
		} {
			if foreign {
				diags.AddAttributeError(at.AtName(attribute), invalidScheduleBlock, fmt.Sprintf("A %s block takes no %s.", kind, attribute))
			}
		}
		switch kind {
		case costnative.ReportScheduleBlockTypeChanges:
			changes++
			if block.GroupBy.IsNull() {
				diags.AddAttributeError(at.AtName("group_by"), invalidScheduleBlock, "A changes block groups by at least one dimension.")
			}
			if !block.GroupBy.IsUnknown() {
				validateCostReportGrouping(ctx, block.GroupBy, at.AtName("group_by"), diags)
			}
		case costnative.ReportScheduleBlockTypeText:
			if !block.Text.IsUnknown() {
				validateScheduleText(block.Text, at.AtName("text"), diags)
			}
		case costnative.ReportScheduleBlockTypeSavings:
			if block.SavingsViewID.IsNull() {
				diags.AddAttributeError(at.AtName("savings_view_id"), invalidScheduleBlock, "A savings block names its savings view.")
			}
		}
	}
	if changes > scheduleMaxChangesBlocks {
		diags.AddAttributeError(path.Root("blocks"), "Invalid blocks",
			fmt.Sprintf("A delivery has at most %d changes blocks.", scheduleMaxChangesBlocks))
	}
}

// sentWithSavingsBlock is whether a create or update sends a savings block, whose savings view the API
// reads only for a token that may view savings findings: on a create when the plan has one, and on
// an update when the blocks change, which is when it sends them, and still have one. Blocks or a kind
// not known until apply count as one.
func sentWithSavingsBlock(ctx context.Context, req resource.ModifyPlanRequest, creating bool) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	var planned, stored types.List
	diags.Append(req.Plan.GetAttribute(ctx, path.Root("blocks"), &planned)...)
	if diags.HasError() || planned.IsNull() {
		return false, diags
	}
	if planned.IsUnknown() {
		return true, diags
	}
	if !creating {
		diags.Append(req.State.GetAttribute(ctx, path.Root("blocks"), &stored)...)
		if diags.HasError() || planned.Equal(stored) {
			return false, diags
		}
	}
	var blocks []ReportScheduleBlockModel
	diags.Append(planned.ElementsAs(ctx, &blocks, true)...)
	for _, block := range blocks {
		if block.Type.IsUnknown() || block.Type.ValueString() == string(costnative.ReportScheduleBlockTypeSavings) {
			return true, diags
		}
	}
	return false, diags
}

func validateScheduleText(text types.String, at path.Path, diags *diag.Diagnostics) {
	value := apiLineBreaks.Replace(text.ValueString())
	switch {
	case text.IsNull() || strings.TrimSpace(value) == "":
		diags.AddAttributeError(at, invalidScheduleBlock, "A text block needs its text.")
	case utf16Length(value) > scheduleMaxTextLength:
		diags.AddAttributeError(at, invalidScheduleBlock, fmt.Sprintf("A text block holds at most %d characters.", scheduleMaxTextLength))
	case strings.Count(value, "\n")+1 > scheduleMaxTextLines:
		diags.AddAttributeError(at, invalidScheduleBlock, fmt.Sprintf("A text block holds at most %d lines.", scheduleMaxTextLines))
	}
}

// scheduleBlocksInput is the configured blocks as the API takes them, nil while they are unset or
// unknown. An option a block leaves out is not sent, so the API fills its default.
func scheduleBlocksInput(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.ReportScheduleBlockRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var blocks []ReportScheduleBlockModel
	diags.Append(list.ElementsAs(ctx, &blocks, false)...)
	sent := make([]costnative.ReportScheduleBlockRequest, len(blocks))
	for i, block := range blocks {
		sent[i] = costnative.ReportScheduleBlockRequest{
			Type:          costnative.ReportScheduleBlockType(block.Type.ValueString()),
			Limit:         knownInt(block.Limit),
			GroupBy:       plannedGrouping(ctx, block.GroupBy, diags),
			MinAmount:     knownDecimal(block.MinAmount),
			MinPercent:    knownFloat(block.MinPercent),
			Direction:     knownAs[costnative.ChangeDirection](block.Direction),
			Layout:        knownAs[costnative.ChangeLayout](block.Layout),
			Text:          knownString(block.Text),
			SavingsViewID: knownString(block.SavingsViewID),
		}
	}
	return &sent
}

// scheduleBlocksList is the API's blocks as the blocks list, null where it answers none. An option
// the configuration leaves out stays out where the API answers its default, and an amount keeps its
// configured spelling while the number is the same, so blocks read back plan nothing. Without prior
// blocks, as after an import, every block reads as one that leaves its options out.
func scheduleBlocksList(ctx context.Context, prior types.List, blocks []costnative.ReportScheduleBlock, diags *diag.Diagnostics) types.List {
	blockType := types.ObjectType{AttrTypes: scheduleBlockAttrTypes}
	if len(blocks) == 0 {
		return types.ListNull(blockType)
	}
	var configured []ReportScheduleBlockModel
	if !prior.IsNull() && !prior.IsUnknown() {
		diags.Append(prior.ElementsAs(ctx, &configured, false)...)
	}

	models := make([]ReportScheduleBlockModel, len(blocks))
	for i, block := range blocks {
		var was ReportScheduleBlockModel
		if i < len(configured) && configured[i].Type.ValueString() == string(block.Type) {
			was = configured[i]
		}
		model := ReportScheduleBlockModel{
			BreakdownBlockModel: breakdownBlock(was.BreakdownBlockModel, storedBreakdown{
				kind: string(block.Type), limit: block.Limit, groupBy: block.GroupBy, minAmount: block.MinAmount,
				minPercent: block.MinPercent, direction: block.Direction, layout: block.Layout,
			}),
			Text:          optionalString(block.Text),
			SavingsViewID: optionalString(block.SavingsViewID),
		}
		if block.Text != nil && sameText(was.Text, *block.Text) {
			model.Text = was.Text
		}
		models[i] = model
	}

	list, listDiags := types.ListValueFrom(ctx, blockType, models)
	diags.Append(listDiags...)
	return list
}

// storedBreakdown is the part of a stored block both messages have.
type storedBreakdown struct {
	kind       string
	limit      *int
	groupBy    []costnative.ReportGrouping
	minAmount  *costnative.Decimal
	minPercent *float64
	direction  *costnative.ChangeDirection
	layout     *costnative.ChangeLayout
}

// breakdownBlock is a stored block as the configured one it was writes it.
func breakdownBlock(was BreakdownBlockModel, block storedBreakdown) BreakdownBlockModel {
	model := BreakdownBlockModel{
		Type:       types.StringValue(block.kind),
		Limit:      optionalInt(block.limit),
		GroupBy:    types.ListNull(costReportGroupingType),
		MinAmount:  types.StringNull(),
		MinPercent: types.Float64PointerValue(block.minPercent),
		Direction:  optionalString(block.direction),
		Layout:     optionalString(block.layout),
	}
	if len(block.groupBy) > 0 {
		model.GroupBy = groupingList(block.groupBy)
	}
	if block.minAmount != nil {
		model.MinAmount = keepDecimal(was.MinAmount, *block.minAmount)
	}
	return model
}

// apiLineBreaks turns every line break the API reads in a text block into the \n it stores: a form
// feed and Unicode's next line, line separator and paragraph separator beside \r\n and \r.
var apiLineBreaks = strings.NewReplacer(
	"\r\n", "\n", "\r", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

// sameText is whether the configured text is the one the API stored, which it keeps with its line
// breaks normalised to \n.
func sameText(configured types.String, stored string) bool {
	if configured.IsNull() || configured.IsUnknown() {
		return false
	}
	return apiLineBreaks.Replace(configured.ValueString()) == stored
}

// decimalStringPattern is a non-negative amount as the API takes one: digits and at most eight decimals.
var decimalStringPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,8})?$`)

func nonNegativeDecimal() validator.String {
	return stringvalidator.RegexMatches(decimalStringPattern, "must be a non-negative decimal with at most eight decimals, such as 25 or 12.5")
}
