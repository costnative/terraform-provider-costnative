package datasources

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var _ datasource.DataSource = &CostsDataSource{}
var _ datasource.DataSourceWithConfigure = &CostsDataSource{}

type CostsDataSource struct {
	reader
}

type CostsDataSourceModel struct {
	DateRange          types.String `tfsdk:"date_range"`
	ConnectionIDs      types.Set    `tfsdk:"connection_ids"`
	SavedFilterID      types.String `tfsdk:"saved_filter_id"`
	HistoryStartDate   types.String `tfsdk:"history_start_date"`
	WorkspaceID        types.String `tfsdk:"workspace_id"`
	StartDate          types.String `tfsdk:"start_date"`
	EndDate            types.String `tfsdk:"end_date"`
	Granularity        types.String `tfsdk:"granularity"`
	GroupBy            types.List   `tfsdk:"group_by"`
	Filter             types.String `tfsdk:"filter"`
	Measure            types.String `tfsdk:"measure"`
	CountOf            types.Object `tfsdk:"count_of"`
	CostBasis          types.String `tfsdk:"cost_basis"`
	IncludeCredits     types.Bool   `tfsdk:"include_credits"`
	IncludeRefunds     types.Bool   `tfsdk:"include_refunds"`
	IncludeTax         types.Bool   `tfsdk:"include_tax"`
	Limit              types.Int64  `tfsdk:"limit"`
	IncludeEstimates   types.Bool   `tfsdk:"include_estimates"`
	Costs              types.List   `tfsdk:"costs"`
	TotalCost          types.String `tfsdk:"total_cost"`
	TotalEstimatedCost types.String `tfsdk:"total_estimated_cost"`
	TotalRowCount      types.Int64  `tfsdk:"total_row_count"`
	Currency           types.String `tfsdk:"currency"`
	// ConnectionsWithoutHours names, for an hourly read, the connections whose cost no hour holds.
	ConnectionsWithoutHours types.List `tfsdk:"connections_without_hours"`
}

type CostsRowModel struct {
	Date          types.String  `tfsdk:"date"`
	Hour          types.String  `tfsdk:"hour"`
	Dimensions    types.Map     `tfsdk:"dimensions"`
	Cost          types.String  `tfsdk:"cost"`
	ListCost      types.String  `tfsdk:"list_cost"`
	EffectiveCost types.String  `tfsdk:"effective_cost"`
	EstimatedCost types.String  `tfsdk:"estimated_cost"`
	Currency      types.String  `tfsdk:"currency"`
	Quantity      types.Float64 `tfsdk:"quantity"`
	Unit          types.String  `tfsdk:"unit"`
}

var costDataRowAttrTypes = map[string]attr.Type{
	"date":           types.StringType,
	"hour":           types.StringType,
	"dimensions":     types.MapType{ElemType: types.StringType},
	"cost":           types.StringType,
	"list_cost":      types.StringType,
	"effective_cost": types.StringType,
	"estimated_cost": types.StringType,
	"currency":       types.StringType,
	"quantity":       types.Float64Type,
	"unit":           types.StringType,
}

func NewCostsDataSource() datasource.DataSource {
	return &CostsDataSource{}
}

func (d *CostsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_costs"
}

func (d *CostsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Query cost over time with optional grouping and filtering. This query may be slow for large windows. A total counts what the workspace's reports count unless `include_credits`, `include_refunds` and `include_tax` say otherwise, and the answer holds what was counted.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "Workspace ID. Uses the provider's workspace if not specified, and the whole organization when neither is set.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"granularity": schema.StringAttribute{
				Optional:    true,
				Description: "Period each row covers: day, week, month, quarter, cumulative for daily points that each carry the window's running total, or hour for UTC hours, each row carrying its hour, over at most 31 days within the last 62, from the connections with collect_hourly on. Defaults to day.",
				Validators:  []validator.String{oneOf(validators.Granularities()...)},
			},
			"group_by": schema.ListNestedAttribute{
				Optional: true,
				Description: fmt.Sprintf("What to group by, outermost first, at most %d entries. ", validators.MaxCostGroupings) +
					"Each row's `dimensions` holds its value for every entry. `segment`, `virtualTag` and `lookupColumn` need a workspace.",
				NestedObject: schema.NestedAttributeObject{Attributes: groupingAttributes(validators.CostGroupDimensions())},
				Validators: []validator.List{
					listvalidator.SizeAtMost(validators.MaxCostGroupings),
				},
			},
			"cost_basis": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Which cost the read sums: `billed`, `effective`, `list` or `contracted`. List and contracted " +
					"count only the rows whose source states them and leave the rest out of every figure. Defaults to what the workspace's reports default to, and to `effective` without a workspace.",
				Validators: []validator.String{
					oneOf(costnative.CostBasisBilled, costnative.CostBasisEffective, costnative.CostBasisList, costnative.CostBasisContracted),
				},
			},
			"include_credits": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether credits count. Defaults as `cost_basis` does, to false without a workspace.",
			},
			"include_refunds": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether refunds count. Defaults as `cost_basis` does, to false without a workspace.",
			},
			"include_tax": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether tax counts. Defaults as `cost_basis` does, to true without a workspace.",
			},
			"measure": schema.StringAttribute{
				Optional: true,
				Description: "What each row's `quantity` holds beside its cost: `usage`, the consumed quantity, one row per " +
					"`unit`, `normalizedUsage`, AWS EC2 and RDS instance hours weighted by their size, or `count`, the distinct " +
					"resources or the distinct values of `count_of`. Omitted, or `cost`, leaves `quantity` and `unit` null.",
				Validators: []validator.String{
					oneOf(costnative.CostMeasureCost, costnative.CostMeasureUsage, costnative.CostMeasureCount,
						costnative.CostMeasureNormalizedUsage),
				},
			},
			"count_of": schema.SingleNestedAttribute{
				Optional: true,
				Description: "What `measure = \"count\"` counts the distinct values of, any dimension but `segment`. " +
					"Omitted, it counts resources.",
				Attributes: groupingAttributes(countableDimensions()),
			},
			"include_estimates": schema.BoolAttribute{
				Optional: true,
				Description: "Adds the unbilled-day estimates of each source billed by the month: its last billed month's cost " +
					"per day, carried onto each later day up to yesterday until the next bill replaces them. They are read " +
					"apart, in each row's `estimated_cost` and `total_estimated_cost`, and every other figure stays billed. Defaults to false, which leaves them null.",
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "At most this many rows, the first ones. Every row when omitted, up to 100,000.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"costs": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Cost rows.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"date": schema.StringAttribute{
							Computed:    true,
							Description: "First day of the period the row covers.",
						},
						"hour": schema.StringAttribute{
							Computed:    true,
							Description: "With granularity hour, the UTC hour the row starts at (RFC 3339), on date; null otherwise.",
						},
						"dimensions": schema.MapAttribute{
							Computed:    true,
							ElementType: types.StringType,
							Description: "Group values for this row, keyed by dimension, such as `serviceName`, or `tag:team` for one that takes a key.",
						},
						"cost": schema.StringAttribute{
							Computed:    true,
							Description: "Cost on `cost_basis`.",
						},
						"list_cost": schema.StringAttribute{
							Computed:    true,
							Description: "Cost at list prices.",
						},
						"effective_cost": schema.StringAttribute{
							Computed:    true,
							Description: "Effective cost, with commitments spread over the usage they cover.",
						},
						"estimated_cost": schema.StringAttribute{
							Computed: true,
							Description: "With `include_estimates`, the row's unbilled-day estimate, outside `cost` and every total; " +
								"a row of estimates alone reads `cost` 0, and a row with nothing estimated reads 0 here. Null otherwise.",
						},
						"currency": schema.StringAttribute{
							Computed:    true,
							Description: "Currency of the row.",
						},
						"quantity": schema.Float64Attribute{
							Computed:    true,
							Description: "With `measure = \"usage\"` or `normalizedUsage` the consumed quantity in `unit`, with `count` the distinct resources or values of `count_of`; null for cost.",
						},
						"unit": schema.StringAttribute{
							Computed:    true,
							Description: "With `measure = \"usage\"` the provider's consumed unit, such as `Hours`, with `normalizedUsage` `normalized units`; null otherwise.",
						},
					},
				},
			},
			"total_cost": schema.StringAttribute{
				Computed:    true,
				Description: "Total of the rows' `cost` in `currency`; rows of spend no exchange rate converts keep their billing currency and are not in it.",
			},
			"total_estimated_cost": schema.StringAttribute{
				Computed:    true,
				Description: "With `include_estimates`, every row's `estimated_cost` summed, outside `total_cost`. Null otherwise, and when `total_cost` is.",
			},
			"connections_without_hours": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "With granularity hour, the IDs of the connections with no hourly cost in the window, whose cost is missing from every hour rather than zero; empty otherwise.",
			},
			"total_row_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of rows that match, beyond the limit too.",
			},
			"currency": schema.StringAttribute{
				Computed:    true,
				Description: "Currency of the total.",
			},
		},
	}
	maps.Copy(resp.Schema.Attributes, costScopeAttributes())
}

func (d *CostsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CostsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || !d.knowsWorkspace(config.WorkspaceID, &resp.Diagnostics) {
		return
	}

	var groupBy []groupingModel
	if !config.GroupBy.IsNull() {
		resp.Diagnostics.Append(config.GroupBy.ElementsAs(ctx, &groupBy, false)...)
	}
	var countOf groupingModel
	if !config.CountOf.IsNull() {
		resp.Diagnostics.Append(config.CountOf.As(ctx, &countOf, basetypes.ObjectAsOptions{})...)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	slots := make([]string, len(groupBy))
	for i, grouping := range groupBy {
		slots[i] = grouping.slot()
	}

	var connections []string
	resp.Diagnostics.Append(config.ConnectionIDs.ElementsAs(ctx, &connections, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := readCosts(ctx, d.client, costnative.QueryCostsParams{
		DateRange:        costnative.DateRange(config.DateRange.ValueString()),
		StartDate:        config.StartDate.ValueString(),
		ConnectionIDs:    connections,
		SavedFilterID:    config.SavedFilterID.ValueString(),
		EndDate:          config.EndDate.ValueString(),
		WorkspaceID:      config.WorkspaceID.ValueString(),
		Granularity:      costnative.Granularity(config.Granularity.ValueString()),
		GroupBy:          slots,
		Filter:           config.Filter.ValueString(),
		CostBasis:        costnative.CostBasis(config.CostBasis.ValueString()),
		IncludeCredits:   config.IncludeCredits.ValueBoolPointer(),
		IncludeRefunds:   config.IncludeRefunds.ValueBoolPointer(),
		IncludeTax:       config.IncludeTax.ValueBoolPointer(),
		Measure:          costnative.CostMeasure(config.Measure.ValueString()),
		CountOf:          countOf.slot(),
		IncludeEstimates: config.IncludeEstimates.ValueBoolPointer(),
	}, int(config.Limit.ValueInt64()))
	var tooMany tooManyRows
	if errors.As(err, &tooMany) {
		resp.Diagnostics.AddError("Too many cost rows", tooMany.Error())
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to query cost data", err)
		return
	}

	rows := make([]CostsRowModel, len(result.Data))
	for i, row := range result.Data {
		dims, diags := types.MapValueFrom(ctx, types.StringType, row.Dimensions)
		resp.Diagnostics.Append(diags...)
		rows[i] = CostsRowModel{
			Date:          types.StringValue(row.Date),
			Hour:          optionalTime(row.Hour),
			Dimensions:    dims,
			Cost:          decimalValue(row.Cost),
			ListCost:      decimalValue(row.ListCost),
			EffectiveCost: decimalValue(row.EffectiveCost),
			EstimatedCost: optionalDecimal(row.EstimatedCost),
			Currency:      types.StringValue(row.Currency),
			Quantity:      types.Float64PointerValue(row.Quantity),
			Unit:          types.StringPointerValue(row.Unit),
		}
	}
	list, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: costDataRowAttrTypes}, rows)
	resp.Diagnostics.Append(diags...)
	config.Costs = list
	config.StartDate = types.StringValue(result.Meta.StartDate)
	config.EndDate = types.StringValue(result.Meta.EndDate)
	config.HistoryStartDate = types.StringPointerValue(result.Meta.HistoryStartDate)
	config.CostBasis = types.StringValue(string(result.Meta.CostBasis))
	config.IncludeCredits = types.BoolValue(result.Meta.IncludeCredits)
	config.IncludeRefunds = types.BoolValue(result.Meta.IncludeRefunds)
	config.IncludeTax = types.BoolValue(result.Meta.IncludeTax)
	config.TotalCost = optionalDecimal(result.Meta.TotalCost)
	config.TotalEstimatedCost = optionalDecimal(result.Meta.TotalEstimatedCost)
	config.TotalRowCount = types.Int64Value(int64(result.Meta.TotalRowCount))
	config.Currency = types.StringPointerValue(result.Meta.Currency)
	withoutHours, diags := types.ListValueFrom(ctx, types.StringType, append([]string{}, result.Meta.ConnectionsWithoutHours...))
	resp.Diagnostics.Append(diags...)
	config.ConnectionsWithoutHours = withoutHours

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// groupingModel is a dimension cost is grouped by or counted, and the key the dimensions that take one need.
type groupingModel struct {
	Dimension types.String `tfsdk:"dimension"`
	Key       types.String `tfsdk:"key"`
}

// slot is the grouping as the query names it, empty for no grouping. A row's dimensions are keyed by
// the same text.
func (g groupingModel) slot() string {
	if g.Key.IsNull() {
		return g.Dimension.ValueString()
	}
	return g.Dimension.ValueString() + ":" + g.Key.ValueString()
}

func groupingAttributes(dimensions []costnative.CostGroupDimension) map[string]schema.Attribute {
	names := make([]string, len(dimensions))
	for i, dimension := range dimensions {
		names[i] = "`" + string(dimension) + "`"
	}
	return map[string]schema.Attribute{
		"dimension": schema.StringAttribute{
			Required:    true,
			Description: "One of " + strings.Join(names, ", ") + ".",
			Validators:  []validator.String{oneOf(dimensions...)},
		},
		"key": schema.StringAttribute{
			Optional: true,
			Description: "The tag key for `tag`, the `id` of a `costnative_virtual_tag` for `virtualTag`, and the `id` of a " +
				"`costnative_lookup_table` and one of its column names, joined by a dot, for `lookupColumn`. " +
				"No other dimension takes one.",
			Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
		},
	}
}

// countableDimensions is what a read can count the distinct values of.
func countableDimensions() []costnative.CostGroupDimension {
	return slices.DeleteFunc(validators.CostGroupDimensions(), func(dimension costnative.CostGroupDimension) bool {
		return dimension == costnative.CostGroupDimensionSegment
	})
}
