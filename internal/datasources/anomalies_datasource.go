package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &AnomaliesDataSource{}
var _ datasource.DataSourceWithConfigure = &AnomaliesDataSource{}

// anomaliesPageSize is the most anomalies the API answers at once.
const anomaliesPageSize = 100

type AnomaliesDataSource struct {
	reader
}

type AnomaliesDataSourceModel struct {
	WorkspaceID   types.String   `tfsdk:"workspace_id"`
	ConnectionIDs types.Set      `tfsdk:"connection_ids"`
	Severities    types.Set      `tfsdk:"severities"`
	Statuses      types.Set      `tfsdk:"statuses"`
	StartDate     types.String   `tfsdk:"start_date"`
	EndDate       types.String   `tfsdk:"end_date"`
	Limit         types.Int64    `tfsdk:"limit"`
	Anomalies     []AnomalyModel `tfsdk:"anomalies"`
}

type AnomalyModel struct {
	ID               types.String  `tfsdk:"id"`
	WorkspaceID      types.String  `tfsdk:"workspace_id"`
	ConnectionID     types.String  `tfsdk:"connection_id"`
	AnomalyDate      types.String  `tfsdk:"anomaly_date"`
	RiseStartDate    types.String  `tfsdk:"rise_start_date"`
	ServiceName      types.String  `tfsdk:"service_name"`
	Region           types.String  `tfsdk:"region"`
	Type             types.String  `tfsdk:"type"`
	Severity         types.String  `tfsdk:"severity"`
	ExpectedCost     types.String  `tfsdk:"expected_cost"`
	ActualCost       types.String  `tfsdk:"actual_cost"`
	DeviationPercent types.Float64 `tfsdk:"deviation_percent"`
	Currency         types.String  `tfsdk:"currency"`
	Status           types.String  `tfsdk:"status"`
	AcknowledgedAt   types.String  `tfsdk:"acknowledged_at"`
	DetectedAt       types.String  `tfsdk:"detected_at"`

	AttributedResourceID types.String                      `tfsdk:"attributed_resource_id"`
	ResourceContributors []AnomalyResourceContributorModel `tfsdk:"resource_contributors"`
	AttributedSku        types.String                      `tfsdk:"attributed_sku"`
	SkuContributors      []AnomalySkuContributorModel      `tfsdk:"sku_contributors"`
	RiseSplit            *AnomalyRiseSplitModel            `tfsdk:"rise_split"`
	MainPart             *AnomalyMainPartModel             `tfsdk:"main_part"`
}

type AnomalyRiseSplitModel struct {
	UsageChange   types.String `tfsdk:"usage_change"`
	RateChange    types.String `tfsdk:"rate_change"`
	MixChange     types.String `tfsdk:"mix_change"`
	UnsplitChange types.String `tfsdk:"unsplit_change"`
}

type AnomalyMainPartModel struct {
	Part    types.String  `tfsdk:"part"`
	Percent types.Float64 `tfsdk:"percent"`
	Offset  types.String  `tfsdk:"offset"`
}

type AnomalyResourceContributorModel struct {
	AccountID  types.String `tfsdk:"account_id"`
	ResourceID types.String `tfsdk:"resource_id"`
	Increase   types.String `tfsdk:"increase"`
}

type AnomalySkuContributorModel struct {
	Sku      types.String `tfsdk:"sku"`
	Increase types.String `tfsdk:"increase"`
}

func NewAnomaliesDataSource() datasource.DataSource {
	return &AnomaliesDataSource{}
}

func (d *AnomaliesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_anomalies"
}

func (d *AnomaliesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	computed := func(description string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, Description: description}
	}
	resp.Schema = schema.Schema{
		Description: "Lists the detected cost anomalies, newest first. An organization token reads those of every workspace unless " +
			"`workspace_id` or the provider names one, a workspace token those of its own. Needs a token with `viewAnomalies`.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "Only anomalies in the cost of this workspace. Uses the provider's workspace if not specified.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"connection_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only anomalies in the cost of these connections (prv_...), at most 100. Those of every connection when omitted.",
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, 100),
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(validators.TokenPrefix("prv_")),
				},
			},
			"severities": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only anomalies of any of these severities: low, medium, high or critical. Every severity when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(costnative.AnomalySeverityLow, costnative.AnomalySeverityMedium,
						costnative.AnomalySeverityHigh, costnative.AnomalySeverityCritical)),
				},
			},
			"statuses": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only anomalies in any of these statuses: open, acknowledged, archived or ignored. Every status when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(costnative.AnomalyStatusOpen, costnative.AnomalyStatusAcknowledged,
						costnative.AnomalyStatusArchived, costnative.AnomalyStatusIgnored)),
				},
			},
			"start_date": schema.StringAttribute{
				Optional:    true,
				Description: "Earliest anomaly date (YYYY-MM-DD).",
				Validators:  []validator.String{validators.Date()},
			},
			"end_date": schema.StringAttribute{
				Optional:    true,
				Description: "Latest anomaly date (YYYY-MM-DD).",
				Validators:  []validator.String{validators.Date()},
			},
			"limit": schema.Int64Attribute{
				Optional:    true,
				Description: "At most this many anomalies, the newest. Every one when omitted.",
				Validators:  []validator.Int64{int64validator.AtLeast(1)},
			},
			"anomalies": schema.ListNestedAttribute{
				Computed:    true,
				Description: "Detected anomalies.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":              computed("Anomaly ID."),
						"workspace_id":    computed("Workspace whose cost the anomaly is in."),
						"connection_id":   computed("Connection whose cost the anomaly is in."),
						"anomaly_date":    computed("Day the cost departed from what was expected. For lastingIncrease, the settled day the rise was confirmed on."),
						"rise_start_date": computed("The day a lastingIncrease began, about; null for every other type."),
						"service_name":    computed("Service whose cost departed."),
						"region":          computed("The region with more than half the increase; null when no one region holds most of it. For newSpend, the new region with more than half the new spend."),
						"type":            computed("Anomaly type: spike, a day well above its 30-day baseline, newSpend, a service or a region of one first billed within the seven days up to the anomaly date after none in the 95 days before it, or lastingIncrease, a service whose last four weeks stay above the eight before. Read any other value as an anomaly."),
						"severity":        computed("low, medium, high or critical."),
						"expected_cost": schema.StringAttribute{
							Computed:    true,
							Description: "Expected cost. For lastingIncrease, the cost of a usual day before the rise.",
						},
						"actual_cost": schema.StringAttribute{
							Computed:    true,
							Description: "Actual cost. For lastingIncrease, the cost of a usual day now.",
						},
						"deviation_percent": schema.Float64Attribute{
							Computed:    true,
							Description: "Deviation from the expected cost, in percent. Null when no cost was expected.",
						},
						"currency":               computed("Currency of the costs."),
						"status":                 computed("open, acknowledged, archived or ignored."),
						"acknowledged_at":        computed("When the anomaly was acknowledged; null unless its status is acknowledged."),
						"detected_at":            computed("Detection timestamp."),
						"attributed_resource_id": computed("The resource with more than half the increase; null when no one resource holds most of it."),
						"resource_contributors": schema.ListNestedAttribute{
							Computed:    true,
							Description: "The resources that added most to the increase, largest first, at most three.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"account_id":  computed("Account the resource is billed to; null when the provider names none."),
									"resource_id": computed("Resource ID."),
									"increase":    computed("The resource's part of the increase, in the anomaly's currency."),
								},
							},
						},
						"attributed_sku": computed("The SKU with more than half the increase, named as a cost report's SKU grouping names it; null when no one SKU holds most of it."),
						"sku_contributors": schema.ListNestedAttribute{
							Computed:    true,
							Description: "The SKUs that added most to the increase, largest first, at most three.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"sku":      computed("The provider's SKU label, such as an AWS usage type, or its SKU ID when it has none."),
									"increase": computed("The SKU's part of the increase, in the anomaly's currency."),
								},
							},
						},
						"rise_split": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "What a lastingIncrease is made of, in amounts a day; null for every other type, and where the bill states no SKU or quantity to compare.",
							Attributes: map[string]schema.Attribute{
								"usage_change":   computed("More use at the earlier price per unit."),
								"rate_change":    computed("The change in what was paid per unit."),
								"mix_change":     computed("SKUs used in only one of the periods, and AI tokens moved between models."),
								"unsplit_change": computed("Cost the bill states no comparable quantity for."),
							},
						},
						"main_part": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "The part that holds more than half of a lastingIncrease; null when none does.",
							Attributes: map[string]schema.Attribute{
								"part": computed("usage, rate, rateWithUsage (a higher average price while use grew too), move (other SKUs or models) or new (ones not used before)."),
								"percent": schema.Float64Attribute{
									Computed:    true,
									Description: "Its share of the rise in percent, rounded to five; 100 is the whole rise.",
								},
								"offset": computed("The part that lowered the cost meanwhile, usage, rate, rateWithUsage, move or new as in part; null when none did by much."),
							},
						},
					},
				},
			},
		},
	}
}

func (d *AnomaliesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config AnomaliesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || !d.knowsWorkspace(config.WorkspaceID, &resp.Diagnostics) {
		return
	}

	var connections []string
	var severities []costnative.AnomalySeverity
	var statuses []costnative.AnomalyStatus
	resp.Diagnostics.Append(config.ConnectionIDs.ElementsAs(ctx, &connections, false)...)
	resp.Diagnostics.Append(config.Severities.ElementsAs(ctx, &severities, false)...)
	resp.Diagnostics.Append(config.Statuses.ElementsAs(ctx, &statuses, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	atMost := int(config.Limit.ValueInt64())
	perPage := anomaliesPageSize
	if atMost > 0 {
		perPage = min(atMost, anomaliesPageSize)
	}
	var found []costnative.Anomaly
	for anomaly, err := range d.client.AllAnomalies(ctx, costnative.ListAnomaliesParams{
		WorkspaceID:   config.WorkspaceID.ValueString(),
		ConnectionIDs: connections,
		Severities:    severities,
		Statuses:      statuses,
		StartDate:     config.StartDate.ValueString(),
		EndDate:       config.EndDate.ValueString(),
		Limit:         perPage,
	}) {
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list anomalies", err)
			return
		}
		if found = append(found, anomaly); len(found) == atMost {
			break
		}
	}

	config.Anomalies = make([]AnomalyModel, len(found))
	for i, a := range found {
		config.Anomalies[i] = AnomalyModel{
			ID:               types.StringValue(a.ID),
			WorkspaceID:      types.StringValue(a.WorkspaceID),
			ConnectionID:     types.StringValue(a.ConnectionID),
			AnomalyDate:      types.StringValue(a.AnomalyDate),
			RiseStartDate:    types.StringPointerValue(a.RiseStartDate),
			ServiceName:      types.StringValue(a.ServiceName),
			Region:           types.StringPointerValue(a.Region),
			Type:             types.StringValue(string(a.Type)),
			Severity:         types.StringValue(string(a.Severity)),
			ExpectedCost:     decimalValue(a.ExpectedCost),
			ActualCost:       decimalValue(a.ActualCost),
			DeviationPercent: types.Float64PointerValue(a.DeviationPercent),
			Currency:         types.StringValue(a.Currency),
			Status:           types.StringValue(string(a.Status)),
			AcknowledgedAt:   optionalTime(a.AcknowledgedAt),
			DetectedAt:       timeText(a.DetectedAt),

			AttributedResourceID: types.StringPointerValue(a.AttributedResourceID),
			ResourceContributors: make([]AnomalyResourceContributorModel, len(a.ResourceContributors)),
			AttributedSku:        types.StringPointerValue(a.AttributedSKU),
			SkuContributors:      make([]AnomalySkuContributorModel, len(a.SKUContributors)),
		}
		if split := a.RiseSplit; split != nil {
			config.Anomalies[i].RiseSplit = &AnomalyRiseSplitModel{
				UsageChange:   optionalDecimal(split.UsageChange),
				RateChange:    optionalDecimal(split.RateChange),
				MixChange:     optionalDecimal(split.MixChange),
				UnsplitChange: decimalValue(split.UnsplitChange),
			}
		}
		if main := a.MainPart; main != nil {
			config.Anomalies[i].MainPart = &AnomalyMainPartModel{
				Part:    types.StringValue(string(main.Part)),
				Percent: types.Float64Value(main.Percent),
				Offset:  optionalString(main.Offset),
			}
		}
		for j, c := range a.ResourceContributors {
			config.Anomalies[i].ResourceContributors[j] = AnomalyResourceContributorModel{
				AccountID:  types.StringPointerValue(c.AccountID),
				ResourceID: types.StringValue(c.ResourceID),
				Increase:   decimalValue(c.Increase),
			}
		}
		for j, s := range a.SKUContributors {
			config.Anomalies[i].SkuContributors[j] = AnomalySkuContributorModel{
				Sku:      types.StringValue(s.SKU),
				Increase: decimalValue(s.Increase),
			}
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
