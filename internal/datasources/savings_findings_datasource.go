package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &SavingsFindingsDataSource{}
var _ datasource.DataSourceWithConfigure = &SavingsFindingsDataSource{}

type SavingsFindingsDataSource struct {
	reader
}

type SavingsFindingsDataSourceModel struct {
	WorkspaceID      types.String          `tfsdk:"workspace_id"`
	Stages           types.Set             `tfsdk:"stages"`
	Sources          types.Set             `tfsdk:"sources"`
	Types            types.Set             `tfsdk:"types"`
	ConnectionIDs    types.Set             `tfsdk:"connection_ids"`
	MinMonthlySaving types.String          `tfsdk:"min_monthly_saving"`
	AccountIDs       types.Set             `tfsdk:"account_ids"`
	Regions          types.Set             `tfsdk:"regions"`
	FoundWithinDays  types.Int64           `tfsdk:"found_within_days"`
	OwnerSegmentID   types.String          `tfsdk:"owner_segment_id"`
	OwnerName        types.String          `tfsdk:"owner_name"`
	WithoutOwner     types.Bool            `tfsdk:"without_owner"`
	Efforts          types.Set             `tfsdk:"efforts"`
	Sort             types.String          `tfsdk:"sort"`
	SavingsFindings  []SavingsFindingModel `tfsdk:"savings_findings"`
}

type SavingsFindingModel struct {
	ID                     types.String `tfsdk:"id"`
	Title                  types.String `tfsdk:"title"`
	Evidence               types.String `tfsdk:"evidence"`
	EstimatedMonthlySaving types.String `tfsdk:"estimated_monthly_saving"`
	Currency               types.String `tfsdk:"currency"`
	EstimateBasis          types.String `tfsdk:"estimate_basis"`
	OwnerName              types.String `tfsdk:"owner_name"`
	OwnerSegmentID         types.String `tfsdk:"owner_segment_id"`
	OwnerSegmentName       types.String `tfsdk:"owner_segment_name"`
	Confidence             types.String `tfsdk:"confidence"`
	Risk                   types.String `tfsdk:"risk"`
	Effort                 types.String `tfsdk:"effort"`
	Status                 types.String `tfsdk:"status"`
	DeclineReason          types.String `tfsdk:"decline_reason"`
	SavingsDeclineRuleID   types.String `tfsdk:"savings_decline_rule_id"`
	VerifiedMonthlySaving  types.String `tfsdk:"verified_monthly_saving"`
	Source                 types.String `tfsdk:"source"`
	RecommendationType     types.String `tfsdk:"recommendation_type"`
	Type                   types.String `tfsdk:"type"`
	ResourceID             types.String `tfsdk:"resource_id"`
	FilterQuery            types.String `tfsdk:"filter_query"`
	AccountID              types.String `tfsdk:"account_id"`
	Region                 types.String `tfsdk:"region"`
	LastSeenAt             types.String `tfsdk:"last_seen_at"`

	LastMeasurement *SavingsMeasurementModel `tfsdk:"last_measurement"`

	AcceptedAt    types.String `tfsdk:"accepted_at"`
	ImplementedAt types.String `tfsdk:"implemented_at"`
	VerifiedAt    types.String `tfsdk:"verified_at"`
	DeclinedAt    types.String `tfsdk:"declined_at"`
	CreatedAt     types.String `tfsdk:"created_at"`
	UpdatedAt     types.String `tfsdk:"updated_at"`
}

type SavingsMeasurementModel struct {
	Outcome       types.String `tfsdk:"outcome"`
	FilterQuery   types.String `tfsdk:"filter_query"`
	MonthlySaving types.String `tfsdk:"monthly_saving"`
	MeasuredAt    types.String `tfsdk:"measured_at"`
}

// The limits the API refuses a filter past, the first two of every list of the provider's own names.
const (
	maxFilterValues                   = 50
	maxFilterValueLength              = 256
	savingsFindingsMaxFoundWithinDays = 365
	savingsFindingsMaxOwnerLength     = 200
)

// TestEnumFiltersMatchTheContract holds both lists to the contract.
var savingsFindingSources = []costnative.SavingsFindingSource{
	costnative.SavingsFindingSourceManual,
	costnative.SavingsFindingSourceAWSCostOptimizationHub,
	costnative.SavingsFindingSourceAzureAdvisor,
	costnative.SavingsFindingSourceGCPRecommender,
	costnative.SavingsFindingSourceCurated,
	costnative.SavingsFindingSourceBillingAnalysis,
	costnative.SavingsFindingSourceKubernetesAnalysis,
	costnative.SavingsFindingSourceAWSCostExplorer,
	costnative.SavingsFindingSourceAzureResourceGraph,
	costnative.SavingsFindingSourceGCPClusterRecommender,
	costnative.SavingsFindingSourceSnowflakeUsage,
	costnative.SavingsFindingSourceDatabricksUsage,
	costnative.SavingsFindingSourceGitHubCopilotSeats,
}

var savingsFindingKinds = []costnative.SavingsFindingType{
	costnative.SavingsFindingTypeRightsizing,
	costnative.SavingsFindingTypeIdle,
	costnative.SavingsFindingTypeGenerational,
	costnative.SavingsFindingTypeStorage,
	costnative.SavingsFindingTypeCommitmentPurchase,
	costnative.SavingsFindingTypeExtendedSupport,
	costnative.SavingsFindingTypePricingTier,
	costnative.SavingsFindingTypeDataTransfer,
	costnative.SavingsFindingTypeOther,
}

func savingsFindingsChoiceValidators(value validator.String) []validator.Set {
	return []validator.Set{setvalidator.NoNullValues(), setvalidator.ValueStringsAre(value)}
}

// filterValuesValidators hold a filter by the provider's own names, such as accounts or regions, to what the API takes.
func filterValuesValidators() []validator.Set {
	return []validator.Set{
		setvalidator.NoNullValues(),
		setvalidator.SizeAtMost(maxFilterValues),
		setvalidator.ValueStringsAre(validators.UTF16LengthBetween(1, maxFilterValueLength)),
	}
}

func NewSavingsFindingsDataSource() datasource.DataSource {
	return &SavingsFindingsDataSource{}
}

func (d *SavingsFindingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_savings_findings"
}

func (d *SavingsFindingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	computed := func(description string) schema.StringAttribute {
		return schema.StringAttribute{Computed: true, Description: description}
	}
	resp.Schema = schema.Schema{
		Description: "Lists the savings findings in a workspace's savings queue, narrowed by the queue's filters. Savings findings are " +
			"read-only here: they move through their states in Costnative. " +
			"Needs a token with `viewSavingsFindings` on the workspace.",
		Attributes: map[string]schema.Attribute{
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the workspace whose savings queue to read. Uses the provider's workspace if not specified.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"stages": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only the savings findings in any of these stages of the queue: toReview, inProgress, verified or closed. Every stage when omitted or empty.",
				Validators: savingsFindingsChoiceValidators(
					oneOf(costnative.SavingsFindingStageToReview, costnative.SavingsFindingStageInProgress,
						costnative.SavingsFindingStageVerified, costnative.SavingsFindingStageClosed)),
			},
			"sources": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings from any of these sources: manual for one a member wrote, billingAnalysis, kubernetesAnalysis or " +
					"curated for Costnative's own, or a provider's engine " +
					"(awsCostOptimizationHub, awsCostExplorer, azureAdvisor, azureResourceGraph, gcpRecommender, gcpClusterRecommender, snowflakeUsage, databricksUsage, gitHubCopilotSeats). " +
					"Every source when omitted or empty.",
				Validators: savingsFindingsChoiceValidators(oneOf(savingsFindingSources...)),
			},
			"types": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings of any of these types: rightsizing, idle, generational, storage, commitmentPurchase, extendedSupport, pricingTier, dataTransfer or other. Every savings finding when omitted or empty, those without a kind included.",
				Validators:  savingsFindingsChoiceValidators(oneOf(savingsFindingKinds...)),
			},
			"connection_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings the provider of one of these connections generated (prv_...), at most 50. The workspace " +
					"has to read each of them. Every connection when omitted or empty.",
				Validators: append(savingsFindingsChoiceValidators(validators.TokenPrefix("prv_")), setvalidator.SizeAtMost(maxFilterValues)),
			},
			"min_monthly_saving": schema.StringAttribute{
				Optional: true,
				Description: "Only savings findings estimated to save at least this much each month, in each savings finding's own currency, " +
					"as a decimal string such as \"100\".",
				Validators: []validator.String{validators.Decimal()},
			},
			"account_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings about these provider accounts, subscriptions, projects or clusters, as a " +
					"savings finding's account_id names them, compared without case: at most 50, each 1 to 256 characters. Not " +
					"the connection, which `connection_ids` names. Every account when omitted or empty.",
				Validators: filterValuesValidators(),
			},
			"regions": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings in these regions, as a savings finding's region names them, compared without case: " +
					"at most 50, each 1 to 256 characters. A savings finding that names no region matches none. Every region " +
					"when omitted or empty.",
				Validators: filterValuesValidators(),
			},
			"found_within_days": schema.Int64Attribute{
				Optional: true,
				Description: "Only savings findings found in the last this many days, 1 to 365: the UTC days that end " +
					"today. Every savings finding when omitted.",
				Validators: []validator.Int64{int64validator.Between(1, savingsFindingsMaxFoundWithinDays)},
			},
			"owner_segment_id": schema.StringAttribute{
				Optional: true,
				Description: "Only savings findings this segment owns by the allocation rules, without those a member " +
					"assigned to someone else. At most one of `owner_segment_id`, `owner_name` and a true `without_owner`.",
				Validators: []validator.String{
					validators.TokenPrefix("seg_"),
					stringvalidator.ConflictsWith(path.MatchRoot("owner_name")),
				},
			},
			"owner_name": schema.StringAttribute{
				Optional: true,
				Description: "Only savings findings a member assigned to this person or team, compared ignoring case, " +
					"at most 200 characters.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, savingsFindingsMaxOwnerLength),
				},
			},
			"without_owner": schema.BoolAttribute{
				Optional:    true,
				Description: "Whether to list only the savings findings with neither an assigned owner nor a segment. False is the same as omitting it.",
				Validators:  []validator.Bool{validators.TrueConflictsWith("owner_segment_id", "owner_name")},
			},
			"efforts": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Only savings findings of any of these efforts: low, medium or high. Every effort when omitted or empty.",
				Validators: savingsFindingsChoiceValidators(
					oneOf(costnative.SavingsFindingRatingLow, costnative.SavingsFindingRatingMedium, costnative.SavingsFindingRatingHigh)),
			},
			"sort": schema.StringAttribute{
				Optional:    true,
				Description: "The order: newest (the default) or largestSaving.",
				Validators:  []validator.String{oneOf(costnative.SavingsFindingSortNewest, costnative.SavingsFindingSortLargestSaving)},
			},
			"savings_findings": schema.ListNestedAttribute{
				Computed:    true,
				Description: "The savings findings, in the order sort asks for.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                       computed("Savings finding ID."),
						"title":                    computed("What to change."),
						"evidence":                 computed("Why the savings finding saves money, such as the usage it was read from."),
						"estimated_monthly_saving": computed("Estimated saving each month, in currency."),
						"currency":                 computed("Currency of the savings finding's amounts."),
						"estimate_basis":           computed("What the estimate was worked out from, in words, such as Provider estimate or Billed cost."),
						"owner_name":               computed("The owner a member assigned; null when nobody is assigned."),
						"owner_segment_id":         computed("The segment the allocation rules give most of the savings finding's cost to, beside an owner a member assigned; null when no one segment holds most of it."),
						"owner_segment_name":       computed("The name of that segment."),
						"confidence":               computed("low, medium or high."),
						"risk":                     computed("low, medium or high."),
						"effort":                   computed("low, medium or high."),
						"status":                   computed("open, accepted, implemented, verified, declined or withdrawn."),
						"decline_reason":           computed("Why the savings finding was declined; null unless it was."),
						"savings_decline_rule_id":  computed("The savings decline rule (sdr_...) that declined the savings finding; null when a member did, or nobody."),
						"verified_monthly_saving":  computed("The saving a measurement confirmed each month, in currency; null until one did."),
						"source":                   computed("Where the savings finding came from: manual, awsCostOptimizationHub, azureAdvisor, gcpRecommender, curated, billingAnalysis, kubernetesAnalysis, awsCostExplorer, azureResourceGraph, gcpClusterRecommender, snowflakeUsage, databricksUsage or gitHubCopilotSeats. Read any other value as a new source."),
						"recommendation_type":      computed("What the source calls the recommendation, which costnative_savings_decline_rule takes; null for one a member or Costnative wrote."),
						"type":                     computed("What a generated savings finding asks for: rightsizing, idle, generational, storage, commitmentPurchase, extendedSupport, pricingTier, dataTransfer or other; null for one a member wrote."),
						"resource_id":              computed("The provider's identifier of the resource a generated savings finding is about."),
						"filter_query":             computed("The cost a measurement of a generated savings finding reads, as CQL."),
						"account_id":               computed("The provider's account, subscription, project or cluster the savings finding is about, which account_ids matches; null when it names none."),
						"region":                   computed("The provider's region the savings finding is about, which regions matches; null when it names none."),
						"last_seen_at":             computed("When the provider last reported a generated savings finding."),
						"last_measurement": schema.SingleNestedAttribute{
							Computed:    true,
							Description: "The latest measurement of what the change saves; null until one was made.",
							Attributes: map[string]schema.Attribute{
								"outcome":        computed("realized, partial, notRealized or inconclusive."),
								"filter_query":   computed("The cost the measurement read, as CQL."),
								"monthly_saving": computed("The monthly saving it found, in currency; null when it could not be worked out."),
								"measured_at":    computed("When it was made."),
							},
						},
						"accepted_at":    computed("When the savings finding was accepted."),
						"implemented_at": computed("When the savings finding was marked implemented."),
						"verified_at":    computed("When the savings finding was verified."),
						"declined_at":    computed("When the savings finding was declined."),
						"created_at":     computed("When the savings finding was created."),
						"updated_at":     computed("When the savings finding last changed."),
					},
				},
			},
		},
	}
}

func (d *SavingsFindingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config SavingsFindingsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspace := d.workspaceOf(config.WorkspaceID, "savings queue", &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	// An unset set leaves its list nil, and an empty one sends no value either.
	var sources []costnative.SavingsFindingSource
	var stages []costnative.SavingsFindingStage
	var kinds []costnative.SavingsFindingType
	var efforts []costnative.SavingsFindingRating
	var connectionIDs, accountIDs, regions []string
	resp.Diagnostics.Append(config.Sources.ElementsAs(ctx, &sources, false)...)
	resp.Diagnostics.Append(config.Stages.ElementsAs(ctx, &stages, false)...)
	resp.Diagnostics.Append(config.Types.ElementsAs(ctx, &kinds, false)...)
	resp.Diagnostics.Append(config.Efforts.ElementsAs(ctx, &efforts, false)...)
	resp.Diagnostics.Append(config.ConnectionIDs.ElementsAs(ctx, &connectionIDs, false)...)
	resp.Diagnostics.Append(config.AccountIDs.ElementsAs(ctx, &accountIDs, false)...)
	resp.Diagnostics.Append(config.Regions.ElementsAs(ctx, &regions, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := costnative.ListSavingsFindingsParams{
		WorkspaceID:      workspace,
		Stages:           stages,
		Sources:          sources,
		Types:            kinds,
		ConnectionIDs:    connectionIDs,
		MinMonthlySaving: costnative.Decimal(config.MinMonthlySaving.ValueString()),
		AccountIDs:       accountIDs,
		Regions:          regions,
		OwnerSegmentID:   config.OwnerSegmentID.ValueString(),
		OwnerName:        config.OwnerName.ValueString(),
		Efforts:          efforts,
		Sort:             costnative.SavingsFindingSort(config.Sort.ValueString()),
	}
	if !config.FoundWithinDays.IsNull() {
		params.FoundWithinDays = costnative.Ptr(int(config.FoundWithinDays.ValueInt64()))
	}
	// The API refuses more than one owner filter, a false withoutOwner beside another one included.
	if config.WithoutOwner.ValueBool() {
		params.WithoutOwner = costnative.Ptr(true)
	}

	config.SavingsFindings = []SavingsFindingModel{}
	for item, err := range d.client.AllSavingsFindings(ctx, params) {
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list savings findings", err)
			return
		}
		config.SavingsFindings = append(config.SavingsFindings, SavingsFindingModel{
			ID:                     types.StringValue(item.ID),
			Title:                  types.StringValue(item.Title),
			Evidence:               types.StringValue(item.Evidence),
			EstimatedMonthlySaving: decimalValue(item.EstimatedMonthlySaving),
			Currency:               types.StringValue(item.Currency),
			EstimateBasis:          types.StringValue(item.EstimateBasis),
			OwnerName:              types.StringPointerValue(item.OwnerName),
			OwnerSegmentID:         types.StringPointerValue(item.OwnerSegmentID),
			OwnerSegmentName:       types.StringPointerValue(item.OwnerSegmentName),
			Confidence:             types.StringValue(string(item.Confidence)),
			Risk:                   types.StringValue(string(item.Risk)),
			Effort:                 types.StringValue(string(item.Effort)),
			Status:                 types.StringValue(string(item.Status)),
			DeclineReason:          types.StringPointerValue(item.DeclineReason),
			SavingsDeclineRuleID:   types.StringPointerValue(item.SavingsDeclineRuleID),
			VerifiedMonthlySaving:  optionalDecimal(item.VerifiedMonthlySaving),
			Source:                 types.StringValue(string(item.Source)),
			RecommendationType:     types.StringPointerValue(item.RecommendationType),
			Type:                   optionalString(item.Type),
			ResourceID:             types.StringPointerValue(item.ResourceID),
			FilterQuery:            types.StringPointerValue(item.FilterQuery),
			AccountID:              types.StringPointerValue(item.AccountID),
			Region:                 types.StringPointerValue(item.Region),
			LastSeenAt:             optionalTime(item.LastSeenAt),

			LastMeasurement: savingsMeasurement(item.LastMeasurement),

			AcceptedAt:    optionalTime(item.AcceptedAt),
			ImplementedAt: optionalTime(item.ImplementedAt),
			VerifiedAt:    optionalTime(item.VerifiedAt),
			DeclinedAt:    optionalTime(item.DeclinedAt),
			CreatedAt:     timeText(item.CreatedAt),
			UpdatedAt:     optionalTime(item.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}

func savingsMeasurement(m *costnative.SavingsMeasurement) *SavingsMeasurementModel {
	if m == nil {
		return nil
	}
	return &SavingsMeasurementModel{
		Outcome:       types.StringValue(string(m.Outcome)),
		FilterQuery:   types.StringValue(m.FilterQuery),
		MonthlySaving: optionalDecimal(m.MonthlySaving),
		MeasuredAt:    timeText(m.MeasuredAt),
	}
}
