package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &PlanDataSource{}
	_ datasource.DataSourceWithConfigure = &PlanDataSource{}
)

// PlanDataSource reads what the account is allowed.
//
// A data source and never a resource: a plan change needs a payment path behind it, and a Terraform
// apply that could move an account up the ladder for free would not be a pricing model. What it is
// for is the other direction — a module that declares twenty allocation rules can read the cap
// first and fail its own plan with a sentence, instead of failing halfway through an apply with a
// refusal from the API.
type PlanDataSource struct {
	reader
}

type PlanDataSourceModel struct {
	PlanCode types.String `tfsdk:"plan_code"`
	PlanName types.String `tfsdk:"plan_name"`
	Status   types.String `tfsdk:"status"`
	Currency types.String `tfsdk:"currency"`

	SpendCeiling       types.String `tfsdk:"spend_ceiling"`
	HistoryDays        types.Int64  `tfsdk:"history_days"`
	MaxConnections     types.Int64  `tfsdk:"max_connections"`
	MaxAllocationRules types.Int64  `tfsdk:"max_allocation_rules"`
	MaxBackfillMonths  types.Int64  `tfsdk:"max_backfill_months"`
	MaxRecordsPerMonth types.Int64  `tfsdk:"max_records_per_month"`
	MaxBytesPerMonth   types.Int64  `tfsdk:"max_bytes_per_month"`

	Features         []types.String `tfsdk:"features"`
	OverriddenLimits []types.String `tfsdk:"overridden_limits"`

	IsCollectionPaused     types.Bool   `tfsdk:"is_collection_paused"`
	CollectionPauseReason  types.String `tfsdk:"collection_pause_reason"`
	CollectionPauseMessage types.String `tfsdk:"collection_pause_message"`
	SpendPlanCode          types.String `tfsdk:"spend_plan_code"`

	CurrentPeriodStartDate types.String `tfsdk:"current_period_start_date"`
	CurrentPeriodEndDate   types.String `tfsdk:"current_period_end_date"`
}

func NewPlanDataSource() datasource.DataSource {
	return &PlanDataSource{}
}

func (d *PlanDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_plan"
}

func (d *PlanDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads the account's plan and the limits it carries. An unset numeric limit " +
			"means unlimited.",
		Attributes: map[string]schema.Attribute{
			"plan_code": schema.StringAttribute{
				Computed:    true,
				Description: "The tier the account is on: free, pro, business, scale or custom.",
			},
			"plan_name": schema.StringAttribute{
				Computed:    true,
				Description: "The tier's customer-facing name.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "free, active, pastDue or canceled.",
			},
			"currency": schema.StringAttribute{
				Computed:    true,
				Description: "Currency of the price and the spend ceiling.",
			},
			"spend_ceiling": schema.StringAttribute{
				Computed:    true,
				Description: "Tracked monthly spend the tier covers. Unset on Custom.",
			},
			"history_days": schema.Int64Attribute{
				Computed:    true,
				Description: "How far back a cost query may reach.",
			},
			"max_connections": schema.Int64Attribute{
				Computed:    true,
				Description: "Provider connections allowed. Unset means unlimited.",
			},
			"max_allocation_rules": schema.Int64Attribute{
				Computed:    true,
				Description: "Allocation rules allowed across the account. Unset means unlimited.",
			},
			"max_backfill_months": schema.Int64Attribute{
				Computed:    true,
				Description: "How far back a first collection may reach.",
			},
			"max_records_per_month": schema.Int64Attribute{
				Computed:    true,
				Description: "Cost rows accepted per UTC month. Unset means unlimited.",
			},
			"max_bytes_per_month": schema.Int64Attribute{
				Computed:    true,
				Description: "Provider payload bytes accepted per UTC month. Unset means unlimited.",
			},
			"features": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Everything the account's plan includes, plus anything granted to it: emailChannel, slackChannel, teamsChannel, webhookChannel, shareLinks, auditExport, bucketExport, apiTokens, issueTrackers, changeInvestigation, curatedSavings, exchangeRatePolicy, invoiceReconciliation, savingsVerification, dataProcessingAgreement and sso.",
			},
			"overridden_limits": schema.ListAttribute{
				Computed:    true,
				ElementType: types.StringType,
				Description: "Limits this account deviates from its plan on: spendCeiling, historyDays, maxConnections, maxAllocationRules, maxBackfillMonths, maxRecordsPerMonth or maxBytesPerMonth.",
			},
			"is_collection_paused": schema.BoolAttribute{
				Computed: true,
				Description: "Whether cost collection is paused for this account. Existing data and " +
					"published reports stay readable while it is.",
			},
			"collection_pause_reason": schema.StringAttribute{
				Computed: true,
				Description: "What paused cost collection: costnative for Costnative, unpaid for an unpaid invoice, or " +
					"trackedSpendAbovePlan for tracked spend above what the Free plan covers. Null when it is not paused.",
			},
			"collection_pause_message": schema.StringAttribute{
				Computed:    true,
				Description: "Why cost collection is paused, for a person to read. Null when it is not, and when no reason was given.",
			},
			"spend_plan_code": schema.StringAttribute{
				Computed: true,
				Description: "The tier three months of measured spend puts this account in: free, pro, business, scale or custom. " +
					"Recorded, never applied.",
			},
			"current_period_start_date": schema.StringAttribute{
				Computed:    true,
				Description: "First day of the current billing period.",
			},
			"current_period_end_date": schema.StringAttribute{
				Computed:    true,
				Description: "Last day of the current billing period, itself included.",
			},
		},
	}
}

func (d *PlanDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config PlanDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan, err := d.client.GetPlan(ctx)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read plan", err)
		return
	}

	config.PlanCode = types.StringValue(string(plan.PlanCode))
	config.PlanName = types.StringValue(plan.PlanName)
	config.Status = types.StringValue(string(plan.Status))
	config.Currency = types.StringValue(plan.Currency)

	// An absent limit is null rather than zero. Zero is a real cap that allows nothing, and reading
	// "unlimited" as "none" would be the worst possible way to get this wrong.
	config.SpendCeiling = optionalDecimal(plan.SpendCeiling)
	config.HistoryDays = optionalInt(plan.HistoryDays)
	config.MaxConnections = optionalInt(plan.MaxConnections)
	config.MaxAllocationRules = optionalInt(plan.MaxAllocationRules)
	config.MaxBackfillMonths = optionalInt(plan.MaxBackfillMonths)
	config.MaxRecordsPerMonth = optionalInt64(plan.MaxRecordsPerMonth)
	config.MaxBytesPerMonth = optionalInt64(plan.MaxBytesPerMonth)

	config.Features = stringList(plan.Features)
	config.OverriddenLimits = stringList(plan.OverriddenLimits)

	config.IsCollectionPaused = types.BoolValue(plan.IsCollectionPaused)
	config.CollectionPauseReason = optionalString(plan.CollectionPauseReason)
	config.CollectionPauseMessage = types.StringPointerValue(plan.CollectionPauseMessage)

	config.SpendPlanCode = optionalString(plan.SpendPlanCode)

	config.CurrentPeriodStartDate = types.StringValue(plan.CurrentPeriodStartDate)
	config.CurrentPeriodEndDate = types.StringValue(plan.CurrentPeriodEndDate)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func stringList[T ~string](values []T) []types.String {
	list := make([]types.String, 0, len(values))
	for _, value := range values {
		list = append(list, types.StringValue(string(value)))
	}
	return list
}
