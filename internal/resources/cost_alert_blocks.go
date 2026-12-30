package resources

import (
	"context"
	"fmt"
	"maps"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API's limits on an alert's message blocks, which ValidateConfig holds a plan to.
const (
	costAlertMaxBlocks             = 3
	costAlertMaxBlockLimit         = 20
	costAlertMaxTopGroupsGroupings = 3
)

// costAlertBlockKinds are the kinds an alert's message takes.
var costAlertBlockKinds = []costnative.CostAlertMessageBlockType{
	costnative.CostAlertMessageBlockTypeTopGroups, costnative.CostAlertMessageBlockTypeChanges,
}

var costAlertBlockType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"type":        types.StringType,
	"limit":       types.Int64Type,
	"group_by":    types.ListType{ElemType: costReportGroupingType},
	"min_amount":  types.StringType,
	"min_percent": types.Float64Type,
	"direction":   types.StringType,
	"layout":      types.StringType,
}}

// costAlertBlocksSchema is a delivery's blocks attribute held to what an alert's message takes, so
// both resources state their blocks alike and read them back the same way: two kinds, at most three
// blocks of at most 20 rows, each grouped by its own slots, and neither a text nor a savings view.
func costAlertBlocksSchema() schema.ListNestedAttribute {
	blocks := scheduleBlocksSchema()
	blocks.Description = fmt.Sprintf("The breakdowns the alert's message adds after its figures, in order, at most %d. "+
		"Omitted, the message adds none.", costAlertMaxBlocks)
	blocks.Validators = []validator.List{listvalidator.SizeBetween(1, costAlertMaxBlocks)}

	attributes := maps.Clone(blocks.NestedObject.Attributes)
	attributes["type"] = schema.StringAttribute{
		Required: true,
		Description: "One of " + spelled(costAlertBlockKinds) +
			". A `changes` block needs an alert that compares two windows. Each type takes only its own options.",
		Validators: []validator.String{oneOf(costAlertBlockKinds...)},
	}
	attributes["limit"] = schema.Int64Attribute{
		Optional:      true,
		Computed:      true,
		PlanModifiers: blockLimit(),
		Description: fmt.Sprintf("Rows the block lists, %d to %d; %d for `topGroups` and %d for `changes` when omitted.",
			scheduleMinBlockLimit, costAlertMaxBlockLimit, scheduleTopGroupsLimit, scheduleChangesLimit),
		Validators: []validator.Int64{int64validator.Between(scheduleMinBlockLimit, costAlertMaxBlockLimit)},
	}
	attributes["group_by"] = schema.ListNestedAttribute{
		Required: true,
		Description: fmt.Sprintf("The block's groupings, shaped as a cost report's group_by: 1 to %d slots for a "+
			"`topGroups` block's rows, 1 to %d for a `changes` block's levels.",
			costAlertMaxTopGroupsGroupings, scheduleMaxChangeLevels),
		NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes()},
		Validators:   []validator.List{listvalidator.SizeBetween(1, scheduleMaxChangeLevels)},
	}
	delete(attributes, "text")
	delete(attributes, "savings_view_id")
	blocks.NestedObject.Attributes = attributes
	return blocks
}

// validateCostAlertBlocks refuses at plan the blocks the API refuses: a block with more groupings than
// its kind takes or grouped as no report is, and an option only a changes block takes on a topGroups block.
func validateCostAlertBlocks(ctx context.Context, list types.List, diags *diag.Diagnostics) {
	if list.IsNull() || list.IsUnknown() {
		return
	}
	var blocks []BreakdownBlockModel
	diags.Append(list.ElementsAs(ctx, &blocks, true)...)
	for i, block := range blocks {
		if block.Type.IsUnknown() {
			continue
		}
		at := path.Root("blocks").AtListIndex(i)
		kind := costnative.CostAlertMessageBlockType(block.Type.ValueString())
		changes := kind == costnative.CostAlertMessageBlockTypeChanges
		for attribute, foreign := range map[string]bool{
			"min_amount":  !changes && !block.MinAmount.IsNull(),
			"min_percent": !changes && !block.MinPercent.IsNull(),
			"direction":   !changes && !block.Direction.IsNull(),
			"layout":      !changes && !block.Layout.IsNull(),
		} {
			if foreign {
				diags.AddAttributeError(at.AtName(attribute), "Invalid block", fmt.Sprintf("A %s block takes no %s.", kind, attribute))
			}
		}
		if !changes && len(block.GroupBy.Elements()) > costAlertMaxTopGroupsGroupings {
			diags.AddAttributeError(at.AtName("group_by"), "Invalid block",
				fmt.Sprintf("A %s block groups by at most %d dimensions.", kind, costAlertMaxTopGroupsGroupings))
		}
		if !block.GroupBy.IsUnknown() {
			validateCostReportGrouping(ctx, block.GroupBy, at.AtName("group_by"), diags)
		}
	}
}

// costAlertBlocksInput is the configured blocks as the API takes them, nil while they are unset or
// unknown. An option a block leaves out is not sent, so the API fills its default.
func costAlertBlocksInput(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.CostAlertMessageBlockRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var blocks []BreakdownBlockModel
	diags.Append(list.ElementsAs(ctx, &blocks, false)...)
	sent := make([]costnative.CostAlertMessageBlockRequest, len(blocks))
	for i, block := range blocks {
		sent[i] = costnative.CostAlertMessageBlockRequest{
			Type:       costnative.CostAlertMessageBlockType(block.Type.ValueString()),
			Limit:      knownInt(block.Limit),
			GroupBy:    *orEmpty(plannedGrouping(ctx, block.GroupBy, diags)),
			MinAmount:  knownDecimal(block.MinAmount),
			MinPercent: knownFloat(block.MinPercent),
			Direction:  knownAs[costnative.ChangeDirection](block.Direction),
			Layout:     knownAs[costnative.ChangeLayout](block.Layout),
		}
	}
	return &sent
}

// costAlertBlocksList is the API's blocks as the blocks list, null where it answers none, each written
// as the configured one it was (breakdownBlock).
func costAlertBlocksList(
	ctx context.Context, prior types.List, blocks []costnative.CostAlertMessageBlock, diags *diag.Diagnostics,
) types.List {
	if len(blocks) == 0 {
		return types.ListNull(costAlertBlockType)
	}
	var configured []BreakdownBlockModel
	if !prior.IsNull() && !prior.IsUnknown() {
		diags.Append(prior.ElementsAs(ctx, &configured, false)...)
	}
	models := make([]BreakdownBlockModel, len(blocks))
	for i, block := range blocks {
		var was BreakdownBlockModel
		if i < len(configured) && configured[i].Type.ValueString() == string(block.Type) {
			was = configured[i]
		}
		models[i] = breakdownBlock(was, storedBreakdown{
			kind: string(block.Type), limit: block.Limit, groupBy: block.GroupBy, minAmount: block.MinAmount,
			minPercent: block.MinPercent, direction: block.Direction, layout: block.Layout,
		})
	}
	list, listDiags := types.ListValueFrom(ctx, costAlertBlockType, models)
	diags.Append(listDiags...)
	return list
}
