package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &SavingsViewResource{}
	_ resource.ResourceWithConfigure   = &SavingsViewResource{}
	_ resource.ResourceWithModifyPlan  = &SavingsViewResource{}
	_ resource.ResourceWithImportState = &SavingsViewResource{}
)

type SavingsViewResource struct {
	managed
}

type SavingsViewResourceModel struct {
	ID               types.String `tfsdk:"id"`
	WorkspaceID      types.String `tfsdk:"workspace_id"`
	Name             types.String `tfsdk:"name"`
	Stage            types.String `tfsdk:"stage"`
	Sources          types.Set    `tfsdk:"sources"`
	Types            types.Set    `tfsdk:"types"`
	ConnectionIDs    types.Set    `tfsdk:"connection_ids"`
	MinMonthlySaving types.String `tfsdk:"min_monthly_saving"`
	AccountIDs       types.Set    `tfsdk:"account_ids"`
	Regions          types.Set    `tfsdk:"regions"`
	FoundWithinDays  types.Int64  `tfsdk:"found_within_days"`
	OwnerSegmentID   types.String `tfsdk:"owner_segment_id"`
	OwnerName        types.String `tfsdk:"owner_name"`
	WithoutOwner     types.Bool   `tfsdk:"without_owner"`
	Efforts          types.Set    `tfsdk:"efforts"`
	CreatedAt        types.String `tfsdk:"created_at"`
}

var (
	savingsQueueStages = []costnative.SavingsFindingStage{
		costnative.SavingsFindingStageToReview, costnative.SavingsFindingStageInProgress, costnative.SavingsFindingStageVerified,
		costnative.SavingsFindingStageClosed,
	}
	savingsFindingSources = []costnative.SavingsFindingSource{
		costnative.SavingsFindingSourceManual, costnative.SavingsFindingSourceAWSCostOptimizationHub, costnative.SavingsFindingSourceAzureAdvisor,
		costnative.SavingsFindingSourceGCPRecommender, costnative.SavingsFindingSourceCurated, costnative.SavingsFindingSourceBillingAnalysis,
		costnative.SavingsFindingSourceKubernetesAnalysis, costnative.SavingsFindingSourceAWSCostExplorer,
		costnative.SavingsFindingSourceAzureResourceGraph, costnative.SavingsFindingSourceGCPClusterRecommender,
		costnative.SavingsFindingSourceSnowflakeUsage, costnative.SavingsFindingSourceDatabricksUsage,
		costnative.SavingsFindingSourceGitHubCopilotSeats,
	}
	savingsFindingKinds = []costnative.SavingsFindingType{
		costnative.SavingsFindingTypeRightsizing, costnative.SavingsFindingTypeIdle, costnative.SavingsFindingTypeGenerational,
		costnative.SavingsFindingTypeStorage, costnative.SavingsFindingTypeCommitmentPurchase, costnative.SavingsFindingTypeExtendedSupport,
		costnative.SavingsFindingTypePricingTier, costnative.SavingsFindingTypeDataTransfer, costnative.SavingsFindingTypeOther,
	}
	savingsFindingRatings = []costnative.SavingsFindingRating{
		costnative.SavingsFindingRatingLow, costnative.SavingsFindingRatingMedium, costnative.SavingsFindingRatingHigh,
	}
)

func NewSavingsViewResource() resource.Resource {
	return &SavingsViewResource{managed{name: "savings_view", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageSavingsFindings},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewSavingsFindings},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageSavingsFindings},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageSavingsFindings},
	}}}
}

func (r *SavingsViewResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a savings view: a stage of a workspace's savings list and its filters under a name, which everyone " +
			"who can view the list opens. A filter removed from the configuration is cleared. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Savings view ID (svw_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the savings view, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"stage": schema.StringAttribute{
				Required:    true,
				Description: "The stage of the savings list the view opens: one of " + spelled(savingsQueueStages) + ".",
				Validators:  []validator.String{oneOf(savingsQueueStages...)},
			},
			"sources": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Where the view's savings findings come from, any of " + spelled(savingsFindingSources) + ". `manual` is the " +
					"workspace's own savings findings. Every source without it.",
				Validators: savingsViewChoiceValidators(oneOf(savingsFindingSources...)),
			},
			"types": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "What the view's savings findings ask for, any of " + spelled(savingsFindingKinds) + ". Every type " +
					"without it.",
				Validators: savingsViewChoiceValidators(oneOf(savingsFindingKinds...)),
			},
			"connection_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "IDs of the connections whose savings findings the view lists (prv_...), at most 50. A view keeps a " +
					"connection removed since, which then adds no savings finding. Every connection without it.",
				Validators: []validator.Set{
					setvalidator.SizeBetween(1, savingsViewMaxValues),
					setvalidator.ValueStringsAre(validators.TokenPrefix(connectionIDPrefix)),
				},
			},
			"min_monthly_saving": schema.StringAttribute{
				Optional: true,
				Description: "The smallest estimated monthly saving the view lists, compared in each savings finding's own currency, as a " +
					"decimal string such as \"100\". Every saving without it.",
				Validators: []validator.String{validators.Decimal()},
			},
			"account_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The provider accounts, subscriptions, projects or clusters whose savings findings the view lists, as a " +
					"savings finding names its account, compared ignoring case: at most 50, each 1 to 256 characters and " +
					"named once ignoring case. Not the connection, which `connection_ids` names. Every account " +
					"without it.",
				Validators: savingsViewValuesValidators(),
			},
			"regions": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The regions whose savings findings the view lists, as a savings finding names its region, compared ignoring case: " +
					"at most 50, each 1 to 256 characters and named once ignoring case. Every region, and savings findings without " +
					"one, without it.",
				Validators: savingsViewValuesValidators(),
			},
			"found_within_days": schema.Int64Attribute{
				Optional: true,
				Description: "How many days back the view lists savings findings from, 1 to 365, by the UTC day each was found, today " +
					"included. Every savings finding without it.",
				Validators: []validator.Int64{
					int64validator.Between(1, savingsViewMaxFoundWithinDays),
				},
			},
			"owner_segment_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the segment whose savings findings the view lists, by the allocation rules and without those a member " +
					"assigned to someone else. A view keeps a segment deleted since, and then lists no savings finding. " +
					"At most one of `owner_segment_id`, `owner_name` and a true `without_owner` is set.",
				Validators: []validator.String{
					validators.TokenPrefix("seg_"),
					stringvalidator.ConflictsWith(path.MatchRoot("owner_name")),
				},
			},
			"owner_name": schema.StringAttribute{
				Optional: true,
				Description: "The person or team a member assigned the view's savings findings to, compared ignoring case, " +
					"at most 200 characters.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, savingsViewMaxOwnerLength),
				},
			},
			"without_owner": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether the view lists only savings findings with neither an assigned owner nor a segment. Defaults to " +
					"`false`.",
				Validators: []validator.Bool{validators.TrueConflictsWith("owner_segment_id", "owner_name")},
			},
			"efforts": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "The effort of the savings findings the view lists, any of " + spelled(savingsFindingRatings) + ". Every effort without it.",
				Validators:  savingsViewChoiceValidators(oneOf(savingsFindingRatings...)),
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *SavingsViewResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SavingsViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	body := costnative.CreateSavingsViewRequest{
		WorkspaceID:      workspaceID,
		Name:             plan.Name.ValueString(),
		Stage:            costnative.SavingsFindingStage(plan.Stage.ValueString()),
		Sources:          knownStringsAs[costnative.SavingsFindingSource](ctx, plan.Sources, &resp.Diagnostics),
		Types:            knownStringsAs[costnative.SavingsFindingType](ctx, plan.Types, &resp.Diagnostics),
		ConnectionIDs:    knownStrings(ctx, plan.ConnectionIDs, &resp.Diagnostics),
		MinMonthlySaving: knownDecimal(plan.MinMonthlySaving),
		AccountIDs:       knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics),
		Regions:          knownStrings(ctx, plan.Regions, &resp.Diagnostics),
		FoundWithinDays:  knownInt(plan.FoundWithinDays),
		OwnerSegmentID:   knownString(plan.OwnerSegmentID),
		OwnerName:        knownString(plan.OwnerName),
		WithoutOwner:     knownBool(plan.WithoutOwner),
		Efforts:          knownStringsAs[costnative.SavingsFindingRating](ctx, plan.Efforts, &resp.Diagnostics),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	view, err := r.client.CreateSavingsView(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create savings view", err)
		return
	}

	mapSavingsViewToModel(view, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, view.ETag)...)
}

func (r *SavingsViewResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SavingsViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	view, err := r.client.GetSavingsView(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read savings view", err)
		return
	}

	mapSavingsViewToModel(view, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, view.ETag)...)
}

func (r *SavingsViewResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SavingsViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateSavingsViewRequest{
		Name:             knownString(plan.Name),
		Stage:            knownAs[costnative.SavingsFindingStage](plan.Stage),
		Sources:          orNull(knownStringsAs[costnative.SavingsFindingSource](ctx, plan.Sources, &resp.Diagnostics)),
		Types:            orNull(knownStringsAs[costnative.SavingsFindingType](ctx, plan.Types, &resp.Diagnostics)),
		ConnectionIDs:    orNull(knownStrings(ctx, plan.ConnectionIDs, &resp.Diagnostics)),
		MinMonthlySaving: orNull(knownDecimal(plan.MinMonthlySaving)),
		AccountIDs:       orNull(knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics)),
		Regions:          orNull(knownStrings(ctx, plan.Regions, &resp.Diagnostics)),
		FoundWithinDays:  orNull(knownInt(plan.FoundWithinDays)),
		OwnerSegmentID:   orNull(knownString(plan.OwnerSegmentID)),
		OwnerName:        orNull(knownString(plan.OwnerName)),
		WithoutOwner:     knownBool(plan.WithoutOwner),
		Efforts:          orNull(knownStringsAs[costnative.SavingsFindingRating](ctx, plan.Efforts, &resp.Diagnostics)),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	view, err := r.client.UpdateSavingsView(ctx, state.ID.ValueString(), body, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Savings view", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update savings view", err)
		return
	}

	mapSavingsViewToModel(view, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, view.ETag)...)
}

func (r *SavingsViewResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SavingsViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteSavingsView(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Savings view", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete savings view", err)
	}
}

func (r *SavingsViewResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "svw_")
}

func mapSavingsViewToModel(v *costnative.SavingsView, model *SavingsViewResourceModel) {
	model.ID = types.StringValue(v.ID)
	model.WorkspaceID = types.StringValue(v.WorkspaceID)
	model.Name = sameTrimmed(model.Name, v.Name)
	model.Stage = types.StringValue(string(v.Stage))
	model.Sources = setOfStrings(enumTexts(v.Sources))
	model.Types = setOfStrings(enumTexts(v.Types))
	model.ConnectionIDs = setOfStrings(v.ConnectionIDs)
	model.MinMonthlySaving = keepOptionalDecimal(model.MinMonthlySaving, v.MinMonthlySaving)
	model.AccountIDs = setOfStrings(v.AccountIDs)
	model.Regions = setOfStrings(v.Regions)
	model.FoundWithinDays = optionalInt(v.FoundWithinDays)
	model.OwnerSegmentID = optionalString(v.OwnerSegmentID)
	model.OwnerName = sameOptionalTrimmed(model.OwnerName, v.OwnerName)
	model.WithoutOwner = types.BoolValue(v.WithoutOwner)
	model.Efforts = setOfStrings(enumTexts(v.Efforts))
	model.CreatedAt = timeText(v.CreatedAt)
}

// The API's limits on a view's accounts, regions, days and owner.
const (
	savingsViewMaxValues          = 50
	savingsViewMaxValueLength     = 256
	savingsViewMaxFoundWithinDays = 365
	savingsViewMaxOwnerLength     = 200
)

// savingsViewChoiceValidators holds a set to the values the API names, and refuses an empty one as the
// API does: every value is an unset attribute.
func savingsViewChoiceValidators(value validator.String) []validator.Set {
	return []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(value)}
}

// enumTexts are the values of an enum as setOfStrings takes them.
func enumTexts[T ~string](values []T) []string {
	plain := make([]string, len(values))
	for i, value := range values {
		plain[i] = string(value)
	}
	return plain
}

// savingsViewValuesValidators holds an account or region set to the limits the API refuses at apply.
func savingsViewValuesValidators() []validator.Set {
	return []validator.Set{
		setvalidator.SizeBetween(1, savingsViewMaxValues),
		setvalidator.ValueStringsAre(validators.UTF16LengthBetween(1, savingsViewMaxValueLength)),
		validators.DistinctIgnoringCase(),
	}
}
