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

var _ datasource.DataSource = &CommitmentsDataSource{}
var _ datasource.DataSourceWithConfigure = &CommitmentsDataSource{}

// commitmentsPerPage is the largest page the API answers.
const commitmentsPerPage = 100

type CommitmentsDataSource struct {
	reader
}

type CommitmentsDataSourceModel struct {
	WorkspaceID    types.String      `tfsdk:"workspace_id"`
	Providers      types.Set         `tfsdk:"provider_keys"`
	Statuses       types.Set         `tfsdk:"statuses"`
	Types          types.Set         `tfsdk:"types"`
	ServiceNames   types.Set         `tfsdk:"service_names"`
	AccountIDs     types.Set         `tfsdk:"account_ids"`
	Regions        types.Set         `tfsdk:"regions"`
	TermYears      types.Int64       `tfsdk:"term_years"`
	PaymentOptions types.Set         `tfsdk:"payment_options"`
	Commitments    []CommitmentModel `tfsdk:"commitments"`

	UnreadConnections []UnreadCommitmentConnectionModel `tfsdk:"unread_connections"`
}

type UnreadCommitmentConnectionModel struct {
	ConnectionID   types.String `tfsdk:"connection_id"`
	ConnectionName types.String `tfsdk:"connection_name"`
	Provider       types.String `tfsdk:"provider_key"`
	Detail         types.String `tfsdk:"detail"`
}

type CommitmentModel struct {
	ID                   types.String  `tfsdk:"id"`
	ConnectionID         types.String  `tfsdk:"connection_id"`
	ConnectionName       types.String  `tfsdk:"connection_name"`
	Provider             types.String  `tfsdk:"provider_key"`
	Type                 types.String  `tfsdk:"type"`
	Description          types.String  `tfsdk:"description"`
	AccountID            types.String  `tfsdk:"account_id"`
	Region               types.String  `tfsdk:"region"`
	ServiceName          types.String  `tfsdk:"service_name"`
	Status               types.String  `tfsdk:"status"`
	ProviderStatus       types.String  `tfsdk:"provider_status"`
	StartsAt             types.String  `tfsdk:"starts_at"`
	EndsAt               types.String  `tfsdk:"ends_at"`
	DaysUntilExpiry      types.Int64   `tfsdk:"days_until_expiry"`
	TermYears            types.Int64   `tfsdk:"term_years"`
	PaymentOption        types.String  `tfsdk:"payment_option"`
	HourlyCommitment     types.String  `tfsdk:"hourly_commitment"`
	FullTermCost         types.String  `tfsdk:"full_term_cost"`
	UtilizationPercent   types.Float64 `tfsdk:"utilization_percent"`
	UnusedCost           types.String  `tfsdk:"unused_cost"`
	RemainingAmount      types.String  `tfsdk:"remaining_amount"`
	Currency             types.String  `tfsdk:"currency"`
	UtilizationStartDate types.String  `tfsdk:"utilization_start_date"`
	UtilizationEndDate   types.String  `tfsdk:"utilization_end_date"`
	LastReadAt           types.String  `tfsdk:"last_read_at"`
}

func NewCommitmentsDataSource() datasource.DataSource {
	return &CommitmentsDataSource{}
}

func (d *CommitmentsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_commitments"
}

func (d *CommitmentsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	computed := func(description string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, Description: description}
	}
	resp.Schema = schema.Schema{
		Description: "Lists the reservations, savings plans and committed use discounts held through a workspace's connections, " +
			"narrowed to the accounts the workspace reads of each, by end date: earliest first, and those without an end last. " +
			"`service_names`, `account_ids` and `regions` match whole values, ignoring case. Needs a token with `viewCosts` on the workspace.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the workspace whose commitments to read. Uses the provider's workspace if not specified.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"provider_keys": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments held through connections to any of these vendors, such as aws, azure or gcp, in the API's spelling. Every vendor when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(validators.ProviderKeys()...)),
				},
			},
			"statuses": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments in any of these states: active, expiring, expired or unknown (no end stated). Every state when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(costnative.CommitmentExpiryStatusActive, costnative.CommitmentExpiryStatusExpiring,
						costnative.CommitmentExpiryStatusExpired, costnative.CommitmentExpiryStatusUnknown)),
				},
			},
			"types": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments of any of these types: reservation, savingsPlan, committedUseDiscount or consumptionCommitment. Every type when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(costnative.CommitmentTypeReservation, costnative.CommitmentTypeSavingsPlan,
						costnative.CommitmentTypeCommittedUseDiscount, costnative.CommitmentTypeConsumptionCommitment)),
				},
			},
			"service_names": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments for any of these services, as a commitment's service_name names them, compared without " +
					"case: at most 50, each 1 to 256 characters. Every service when omitted or empty.",
				Validators: filterValuesValidators(),
			},
			"account_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments held in any of these accounts, as a commitment's account_id names them, compared without " +
					"case: at most 50, each 1 to 256 characters. Every account when omitted or empty.",
				Validators: filterValuesValidators(),
			},
			"regions": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments in any of these regions, as a commitment's region names them, compared without case: " +
					"at most 50, each 1 to 256 characters. A commitment that names no region matches none. Every region " +
					"when omitted or empty.",
				Validators: filterValuesValidators(),
			},
			"term_years": schema.Int64Attribute{
				Optional:    true,
				Description: "Only commitments with this term, in years: 1, 3 or 5.",
				Validators:  []validator.Int64{int64validator.OneOf(1, 3, 5)},
			},
			"payment_options": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only commitments paid in any of these ways: allUpfront, partialUpfront or noUpfront. All of them, and those that state none, when omitted or empty.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(oneOf(costnative.CommitmentPaymentOptionAllUpfront,
						costnative.CommitmentPaymentOptionPartialUpfront, costnative.CommitmentPaymentOptionNoUpfront)),
				},
			},
			"unread_connections": schema.ListNestedAttribute{
				Computed: true,
				Description: "The workspace's connections whose last check was refused the commitments they hold, by name, " +
					"whatever the filters. `commitments` has none of theirs, so an empty list does not mean that they hold none.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"connection_id":   computed("The connection's ID."),
						"connection_name": computed("The connection's name."),
						"provider_key":    computed("The connection's vendor, such as azure."),
						"detail":          computed("What the vendor refused and what to grant. Null when the check recorded none."),
					},
				},
			},
			"commitments": schema.ListNestedAttribute{
				Computed:    true,
				Description: "The commitments, by end date.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":              computed("The provider's own ID of the commitment, as cost rows carry it."),
						"connection_id":   computed("The connection the commitment was read through."),
						"connection_name": computed("The connection's name."),
						"provider_key":    computed("The connection's vendor, such as aws."),
						"type":            computed("reservation, savingsPlan, committedUseDiscount or consumptionCommitment."),
						"description":     computed("What the commitment covers, as the provider describes it."),
						"account_id":      computed("The account that holds the commitment."),
						"region":          computed("The region the commitment applies in."),
						"service_name":    computed("The service the commitment applies to."),
						"status":          computed("active, expiring, expired or unknown (no end stated)."),
						"provider_status": computed("The vendor's own word for the commitment's state, such as Active or Retired."),
						"starts_at":       computed("When the term started."),
						"ends_at":         computed("When the term ends; null when the provider states no end."),
						"days_until_expiry": schema.Int64Attribute{
							Computed:    true,
							Description: "Whole days to the end; negative once ended, null without an end.",
						},
						"term_years": schema.Int64Attribute{
							Computed:    true,
							Description: "The term, in years.",
						},
						"payment_option":    computed("allUpfront, partialUpfront or noUpfront; null when the vendor states none."),
						"hourly_commitment": computed("The amount committed each hour, in currency."),
						"full_term_cost":    computed("The cost of the whole term, in currency."),
						"utilization_percent": schema.Float64Attribute{
							Computed:    true,
							Description: "The share of the commitment used over the utilization window, 0 to 100.",
						},
						"unused_cost":            computed("What the unused part cost over the utilization window, in currency."),
						"remaining_amount":       computed("What is left of a consumption commitment to spend before its end, in currency; null for every other commitment."),
						"currency":               computed("Currency of the commitment's amounts."),
						"utilization_start_date": computed("First day of the utilization window (YYYY-MM-DD)."),
						"utilization_end_date":   computed("Last day of the utilization window (YYYY-MM-DD)."),
						"last_read_at":           computed("When Costnative last read the commitment from the provider."),
					},
				},
			},
		},
	}
}

func (d *CommitmentsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config CommitmentsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspace := d.workspaceOf(config.WorkspaceID, "commitments", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var providers []costnative.ProviderKey
	var statuses []costnative.CommitmentExpiryStatus
	var kinds []costnative.CommitmentType
	var serviceNames, accountIDs, regions []string
	var paymentOptions []costnative.CommitmentPaymentOption
	resp.Diagnostics.Append(config.Providers.ElementsAs(ctx, &providers, false)...)
	resp.Diagnostics.Append(config.Statuses.ElementsAs(ctx, &statuses, false)...)
	resp.Diagnostics.Append(config.Types.ElementsAs(ctx, &kinds, false)...)
	resp.Diagnostics.Append(config.ServiceNames.ElementsAs(ctx, &serviceNames, false)...)
	resp.Diagnostics.Append(config.AccountIDs.ElementsAs(ctx, &accountIDs, false)...)
	resp.Diagnostics.Append(config.Regions.ElementsAs(ctx, &regions, false)...)
	resp.Diagnostics.Append(config.PaymentOptions.ElementsAs(ctx, &paymentOptions, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := costnative.ListCommitmentsParams{
		WorkspaceID:    workspace,
		Providers:      providers,
		Statuses:       statuses,
		Types:          kinds,
		ServiceNames:   serviceNames,
		AccountIDs:     accountIDs,
		Regions:        regions,
		PaymentOptions: paymentOptions,
	}
	if !config.TermYears.IsNull() {
		params.TermYears = costnative.Ptr(int(config.TermYears.ValueInt64()))
	}

	commitments, unread, err := readCommitments(ctx, d.client, params)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to list commitments", err)
		return
	}
	config.Commitments = make([]CommitmentModel, len(commitments))
	for i, c := range commitments {
		config.Commitments[i] = CommitmentModel{
			ID:                   types.StringValue(c.ID),
			ConnectionID:         types.StringValue(c.ConnectionID),
			ConnectionName:       types.StringValue(c.ConnectionName),
			Provider:             types.StringValue(string(c.Provider)),
			Type:                 types.StringValue(string(c.Type)),
			Description:          types.StringPointerValue(c.Description),
			AccountID:            types.StringPointerValue(c.AccountID),
			Region:               types.StringPointerValue(c.Region),
			ServiceName:          types.StringPointerValue(c.ServiceName),
			Status:               types.StringValue(string(c.Status)),
			ProviderStatus:       types.StringPointerValue(c.ProviderStatus),
			StartsAt:             optionalTime(c.StartsAt),
			EndsAt:               optionalTime(c.EndsAt),
			DaysUntilExpiry:      optionalInt(c.DaysUntilExpiry),
			TermYears:            optionalInt(c.TermYears),
			PaymentOption:        optionalString(c.PaymentOption),
			HourlyCommitment:     optionalDecimal(c.HourlyCommitment),
			FullTermCost:         optionalDecimal(c.FullTermCost),
			UtilizationPercent:   types.Float64PointerValue(c.UtilizationPercent),
			UnusedCost:           optionalDecimal(c.UnusedCost),
			RemainingAmount:      optionalDecimal(c.RemainingAmount),
			Currency:             types.StringPointerValue(c.Currency),
			UtilizationStartDate: types.StringValue(c.UtilizationStartDate),
			UtilizationEndDate:   types.StringValue(c.UtilizationEndDate),
			LastReadAt:           timeText(c.LastReadAt),
		}
	}
	config.UnreadConnections = make([]UnreadCommitmentConnectionModel, len(unread))
	for i, c := range unread {
		config.UnreadConnections[i] = UnreadCommitmentConnectionModel{
			ConnectionID:   types.StringValue(c.ConnectionID),
			ConnectionName: types.StringValue(c.ConnectionName),
			Provider:       types.StringValue(string(c.Provider)),
			Detail:         types.StringPointerValue(c.Detail),
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

// readCommitments reads every page itself, because AllCommitments yields the commitments alone and not
// the connections the list has none of.
func readCommitments(
	ctx context.Context, client *costnative.Client, params costnative.ListCommitmentsParams,
) ([]costnative.Commitment, []costnative.UnreadCommitmentConnection, error) {
	var commitments []costnative.Commitment
	params.Limit = commitmentsPerPage
	for params.Page = 1; ; params.Page++ {
		list, err := client.ListCommitments(ctx, params)
		if err != nil {
			return nil, nil, err
		}
		commitments = append(commitments, list.Data...)
		if !list.Links.HasNextPage() || len(list.Data) == 0 {
			return commitments, list.Meta.UnreadConnections, nil
		}
	}
}
