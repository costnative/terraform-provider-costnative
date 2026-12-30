package datasources

import (
	"context"
	"maps"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &CostSummaryDataSource{}
var _ datasource.DataSourceWithConfigure = &CostSummaryDataSource{}

type CostSummaryDataSource struct {
	reader
}

type CostSummaryDataSourceModel struct {
	DateRange           types.String  `tfsdk:"date_range"`
	ConnectionIDs       types.Set     `tfsdk:"connection_ids"`
	SavedFilterID       types.String  `tfsdk:"saved_filter_id"`
	HistoryStartDate    types.String  `tfsdk:"history_start_date"`
	WorkspaceID         types.String  `tfsdk:"workspace_id"`
	StartDate           types.String  `tfsdk:"start_date"`
	EndDate             types.String  `tfsdk:"end_date"`
	Filter              types.String  `tfsdk:"filter"`
	CostBasis           types.String  `tfsdk:"cost_basis"`
	IncludeCredits      types.Bool    `tfsdk:"include_credits"`
	IncludeRefunds      types.Bool    `tfsdk:"include_refunds"`
	IncludeTax          types.Bool    `tfsdk:"include_tax"`
	IncludeEstimates    types.Bool    `tfsdk:"include_estimates"`
	TotalCost           types.String  `tfsdk:"total_cost"`
	TotalEstimatedCost  types.String  `tfsdk:"total_estimated_cost"`
	TotalListCost       types.String  `tfsdk:"total_list_cost"`
	TotalEffectiveCost  types.String  `tfsdk:"total_effective_cost"`
	Currency            types.String  `tfsdk:"currency"`
	Change              types.String  `tfsdk:"change"`
	ChangePercent       types.Float64 `tfsdk:"change_percent"`
	ComparedThroughDate types.String  `tfsdk:"compared_through_date"`
}

func NewCostSummaryDataSource() datasource.DataSource {
	return &CostSummaryDataSource{}
}

func (d *CostSummaryDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cost_summary"
}

func (d *CostSummaryDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Summarize cost over a window, with its change against the window before. This query may be slow. A total counts what the workspace's reports count unless `include_credits`, `include_refunds` and `include_tax` say otherwise, and the answer holds what was counted.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "Workspace ID. Uses the provider's workspace if not specified, and the whole organization when neither is set.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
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
			"include_estimates": schema.BoolAttribute{
				Optional: true,
				Description: "Adds the unbilled-day estimates of each source billed by the month: its last billed month's cost " +
					"per day, carried onto each later day up to yesterday until the next bill replaces them. They are read " +
					"apart, in `total_estimated_cost`, and every other figure stays billed. Defaults to false, which leaves them null.",
			},
			"total_cost": schema.StringAttribute{
				Computed:    true,
				Description: "Total cost for the window on `cost_basis`. Null when the window mixes currencies.",
			},
			"total_estimated_cost": schema.StringAttribute{
				Computed:    true,
				Description: "With `include_estimates`, the window's unbilled-day estimates, outside `total_cost` and every other figure. Null otherwise, and when `total_cost` is.",
			},
			"total_list_cost": schema.StringAttribute{
				Computed:    true,
				Description: "Total cost at list prices.",
			},
			"total_effective_cost": schema.StringAttribute{
				Computed:    true,
				Description: "Total effective cost, with commitments spread over the usage they cover.",
			},
			"currency": schema.StringAttribute{
				Computed:    true,
				Description: "Currency code. Null when the window mixes currencies.",
			},
			"change": schema.StringAttribute{
				Computed: true,
				Description: "Absolute change against the previous window of the same length. When the window runs past " +
					"compared_through_date, its days through that day against as many days from the start of the previous window.",
			},
			"change_percent": schema.Float64Attribute{
				Computed: true,
				Description: "Percentage change, compared as change is. Null when the previous window was not compared, " +
					"or the window has no settled day yet.",
			},
			"compared_through_date": schema.StringAttribute{
				Computed: true,
				Description: "The settled day (YYYY-MM-DD) the change is compared through, because the last days of a window " +
					"ending today are still arriving. Null when the two windows are compared whole.",
			},
		},
	}
	maps.Copy(resp.Schema.Attributes, costScopeAttributes())
}

func (d *CostSummaryDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CostSummaryDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || !d.knowsWorkspace(config.WorkspaceID, &resp.Diagnostics) {
		return
	}

	var connections []string
	resp.Diagnostics.Append(config.ConnectionIDs.ElementsAs(ctx, &connections, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	summary, err := d.client.GetCostSummary(ctx, costnative.GetCostSummaryParams{
		DateRange:        costnative.DateRange(config.DateRange.ValueString()),
		StartDate:        config.StartDate.ValueString(),
		ConnectionIDs:    connections,
		SavedFilterID:    config.SavedFilterID.ValueString(),
		EndDate:          config.EndDate.ValueString(),
		WorkspaceID:      config.WorkspaceID.ValueString(),
		Filter:           config.Filter.ValueString(),
		CostBasis:        costnative.CostBasis(config.CostBasis.ValueString()),
		IncludeCredits:   config.IncludeCredits.ValueBoolPointer(),
		IncludeRefunds:   config.IncludeRefunds.ValueBoolPointer(),
		IncludeTax:       config.IncludeTax.ValueBoolPointer(),
		IncludeEstimates: config.IncludeEstimates.ValueBoolPointer(),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to get cost summary", err)
		return
	}

	config.StartDate = types.StringValue(summary.StartDate)
	config.EndDate = types.StringValue(summary.EndDate)
	config.HistoryStartDate = types.StringPointerValue(summary.HistoryStartDate)
	config.CostBasis = types.StringValue(string(summary.CostBasis))
	config.IncludeCredits = types.BoolValue(summary.IncludeCredits)
	config.IncludeRefunds = types.BoolValue(summary.IncludeRefunds)
	config.IncludeTax = types.BoolValue(summary.IncludeTax)
	config.TotalCost = optionalDecimal(summary.TotalCost)
	config.TotalEstimatedCost = optionalDecimal(summary.TotalEstimatedCost)
	config.TotalListCost = optionalDecimal(summary.TotalListCost)
	config.TotalEffectiveCost = optionalDecimal(summary.TotalEffectiveCost)
	config.Currency = types.StringPointerValue(summary.Currency)
	config.Change = optionalDecimal(summary.Change)
	config.ChangePercent = types.Float64PointerValue(summary.ChangePercent)
	config.ComparedThroughDate = types.StringPointerValue(summary.ComparedThroughDate)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
