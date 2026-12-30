package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// blockDefault plans the value the API fills in for an option a message block leaves out. A static default cannot,
// because the value depends on the block's type and most types take no such option, which the API answers as null.
type blockDefault[T attr.Value] struct {
	of      func(kind string) T
	unknown T
}

func (blockDefault[T]) Description(context.Context) string {
	return "Left out, it is the API's default for the block's type."
}

func (d blockDefault[T]) MarkdownDescription(ctx context.Context) string { return d.Description(ctx) }

// planned is the value to plan for the option at, or the planned one where the configuration sets it.
func (d blockDefault[T]) planned(ctx context.Context, config tfsdk.Config, at path.Path, configured, planned T, diags *diag.Diagnostics) T {
	if !configured.IsNull() {
		return planned
	}
	var kind types.String
	diags.Append(config.GetAttribute(ctx, at.ParentPath().AtName("type"), &kind)...)
	if kind.IsUnknown() {
		return d.unknown
	}
	return d.of(kind.ValueString())
}

type stringBlockDefault struct{ blockDefault[types.String] }

func (d stringBlockDefault) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	resp.PlanValue = d.planned(ctx, req.Config, req.Path, req.ConfigValue, req.PlanValue, &resp.Diagnostics)
}

type int64BlockDefault struct{ blockDefault[types.Int64] }

func (d int64BlockDefault) PlanModifyInt64(ctx context.Context, req planmodifier.Int64Request, resp *planmodifier.Int64Response) {
	resp.PlanValue = d.planned(ctx, req.Config, req.Path, req.ConfigValue, req.PlanValue, &resp.Diagnostics)
}

type float64BlockDefault struct{ blockDefault[types.Float64] }

func (d float64BlockDefault) PlanModifyFloat64(ctx context.Context, req planmodifier.Float64Request, resp *planmodifier.Float64Response) {
	resp.PlanValue = d.planned(ctx, req.Config, req.Path, req.ConfigValue, req.PlanValue, &resp.Diagnostics)
}

func isChangesBlock(kind string) bool {
	return kind == string(costnative.ReportScheduleBlockTypeChanges)
}

// changesText is a text option only a changes block has.
func changesText(value string) []planmodifier.String {
	return []planmodifier.String{stringBlockDefault{blockDefault[types.String]{
		unknown: types.StringUnknown(),
		of: func(kind string) types.String {
			if isChangesBlock(kind) {
				return types.StringValue(value)
			}
			return types.StringNull()
		},
	}}}
}

func changesMinPercent() []planmodifier.Float64 {
	return []planmodifier.Float64{float64BlockDefault{blockDefault[types.Float64]{
		unknown: types.Float64Unknown(),
		of: func(kind string) types.Float64 {
			if isChangesBlock(kind) {
				return types.Float64Value(0)
			}
			return types.Float64Null()
		},
	}}}
}

func blockLimit() []planmodifier.Int64 {
	return []planmodifier.Int64{int64BlockDefault{blockDefault[types.Int64]{
		unknown: types.Int64Unknown(),
		of: func(kind string) types.Int64 {
			switch {
			case isChangesBlock(kind):
				return types.Int64Value(scheduleChangesLimit)
			case kind == string(costnative.ReportScheduleBlockTypeTopGroups):
				return types.Int64Value(scheduleTopGroupsLimit)
			default:
				return types.Int64Null()
			}
		},
	}}}
}

// alertCostBasis plans the basis an alert measures where the configuration names none: effective, or none for an
// alert that measures no cost, for which the API answers null.
type alertCostBasis struct{}

func (alertCostBasis) Description(context.Context) string {
	return "Left out, it is effective on an alert that measures cost."
}

func (m alertCostBasis) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (alertCostBasis) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	var kind types.String
	var condition types.Object
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("type"), &kind)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("condition"), &condition)...)
	measure, _ := condition.Attributes()["measure"].(types.String)
	switch {
	case !kind.IsUnknown() && kind.ValueString() != string(costnative.CostAlertTypeCost),
		!measuresCost(measure):
		resp.PlanValue = types.StringNull()
	case kind.IsUnknown() || condition.IsUnknown() || measure.IsUnknown():
		resp.PlanValue = types.StringUnknown()
	default:
		resp.PlanValue = types.StringValue(string(costnative.CostBasisEffective))
	}
}

// keepExportNames plans the settings the state holds while they are the configured ones and the names the API gave
// the export, which an import reads and a configuration need not say.
type keepExportNames struct{}

func (keepExportNames) Description(context.Context) string {
	return "An export prefix or name the configuration leaves out stays as the API holds it."
}

func (m keepExportNames) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepExportNames) PlanModifyMap(_ context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
	if req.StateValue.IsNull() || req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	configured, held := req.ConfigValue.Elements(), req.StateValue.Elements()
	for name, value := range held {
		if written, set := configured[name]; set && !written.Equal(value) || !set && !filledIn(name, configured) {
			return
		}
	}
	for name := range configured {
		if _, has := held[name]; !has {
			return
		}
	}
	resp.PlanValue = req.StateValue
}

// keepMetricQuery plans the query the state holds, and what the API stored for it, while the configured one says
// the same with other members left to their defaults.
type keepMetricQuery struct{}

func (keepMetricQuery) Description(context.Context) string {
	return "A query that says what the API stored plans no change."
}

func (m keepMetricQuery) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (keepMetricQuery) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() {
		return
	}
	var configured, held types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("query"), &configured)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("query"), &held)...)
	if configured.IsUnknown() || held.IsNull() || resp.Diagnostics.HasError() ||
		!sameMetricQuery(configured.ValueString(), held.ValueString()) {
		return
	}
	resp.PlanValue = req.StateValue
}
