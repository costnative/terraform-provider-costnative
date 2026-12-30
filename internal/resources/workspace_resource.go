package resources

import (
	"context"
	"reflect"
	"regexp"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                = &WorkspaceResource{}
	_ resource.ResourceWithConfigure   = &WorkspaceResource{}
	_ resource.ResourceWithModifyPlan  = &WorkspaceResource{}
	_ resource.ResourceWithImportState = &WorkspaceResource{}
)

type WorkspaceResource struct {
	managed
}

type WorkspaceResourceModel struct {
	ID                             types.String `tfsdk:"id"`
	Name                           types.String `tfsdk:"name"`
	Currency                       types.String `tfsdk:"currency"`
	IsCurrencyConversionEnabled    types.Bool   `tfsdk:"is_currency_conversion_enabled"`
	ConversionMethod               types.String `tfsdk:"conversion_method"`
	IsCollectionEnabled            types.Bool   `tfsdk:"is_collection_enabled"`
	SpreadCommitmentDiscounts      types.Bool   `tfsdk:"spread_commitment_discounts"`
	IdleCapacitySpread             types.String `tfsdk:"idle_capacity_spread"`
	TimeZone                       types.String `tfsdk:"time_zone"`
	ReportDefaults                 types.Object `tfsdk:"report_defaults"`
	AnomaliesExcludeMarketplace    types.Bool   `tfsdk:"anomalies_exclude_marketplace"`
	AnomaliesExcludeCommitmentFees types.Bool   `tfsdk:"anomalies_exclude_commitment_fees"`
	AnomalyNotificationThreshold   types.String `tfsdk:"anomaly_notification_threshold"`
	IsAnomalyNotificationEnabled   types.Bool   `tfsdk:"is_anomaly_notification_enabled"`
	AnomalyChannelIDs              types.Set    `tfsdk:"anomaly_channel_ids"`
	CommitmentExpiryNoticeDays     types.Int64  `tfsdk:"commitment_expiry_notice_days"`
	CommitmentExpiryChannelIDs     types.Set    `tfsdk:"commitment_expiry_channel_ids"`
	RecordDay                      types.Int64  `tfsdk:"record_day"`
	DeletionProtection             types.Bool   `tfsdk:"deletion_protection"`
	CreatedAt                      types.String `tfsdk:"created_at"`
}

// reportDefaultsAttrTypes is what a new cost report in the workspace starts from.
var reportDefaultsAttrTypes = map[string]attr.Type{
	"date_range":          types.StringType,
	"granularity":         types.StringType,
	"include_credits":     types.BoolType,
	"include_refunds":     types.BoolType,
	"include_tax":         types.BoolType,
	"cost_basis":          types.StringType,
	"shared_cost_display": types.StringType,
	"show_forecast":       types.BoolType,
	"comparison_mode":     types.StringType,
	"show_estimates":      types.BoolType,
}

type reportDefaultsModel struct {
	DateRange         types.String `tfsdk:"date_range"`
	Granularity       types.String `tfsdk:"granularity"`
	IncludeCredits    types.Bool   `tfsdk:"include_credits"`
	IncludeRefunds    types.Bool   `tfsdk:"include_refunds"`
	IncludeTax        types.Bool   `tfsdk:"include_tax"`
	CostBasis         types.String `tfsdk:"cost_basis"`
	SharedCostDisplay types.String `tfsdk:"shared_cost_display"`
	ShowForecast      types.Bool   `tfsdk:"show_forecast"`
	ComparisonMode    types.String `tfsdk:"comparison_mode"`
	ShowEstimates     types.Bool   `tfsdk:"show_estimates"`
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func NewWorkspaceResource() resource.Resource {
	return &WorkspaceResource{managed{name: "workspace", erases: "its reports, dashboards and budgets, with everything else in it,", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityCreateWorkspace},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewWorkspace},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateWorkspace, costnative.APITokenCapabilityViewWorkspace},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteWorkspace, costnative.APITokenCapabilityViewWorkspace},
	}}}
}

func (r *WorkspaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative workspace. Its default dashboard and the saved filter its new reports open with are " +
			"costnative_workspace_defaults. Destroying it deletes its reports, dashboards, budgets and everything else in it, " +
			"which cannot be undone. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Workspace ID (wsp_...)."),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Workspace name.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"currency": schema.StringAttribute{
				Required: true,
				Description: "The currency the workspace shows its costs in, by its ISO 4217 code such as EUR. While " +
					"is_currency_conversion_enabled is true, every cost is converted into it.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(currencyCode, "must be an ISO 4217 code in capitals, such as EUR"),
				},
			},
			"is_currency_conversion_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Convert every cost into currency using European Central Bank reference " +
					"rates. When false, costs stay in the currency they were billed in.",
			},
			"conversion_method": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.WorkspaceConversionMethodMonthlyAverage)),
				Description: "Exchange rate dates: monthlyAverage (the mean of the month's daily rates) or " +
					"transactionDate (each charge's own day).",
				Validators: []validator.String{oneOf(costnative.WorkspaceConversionMethodMonthlyAverage, costnative.WorkspaceConversionMethodTransactionDate)},
			},
			"is_collection_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Whether Costnative collects the workspace's cost on its own schedule. When " +
					"false, the recurring sync is skipped for every connection no other workspace still " +
					"collects. Cost already stored and a sync you ask for are unaffected.",
			},
			"spread_commitment_discounts": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Spread each day's AWS Savings Plan and Reserved Instance discount evenly across the " +
					"usage it could cover, in every effective figure of this workspace, rather than leave it on " +
					"the usage AWS applied it to. Billed figures, connection totals and commitment coverage do " +
					"not change. Only an Owner can change it.",
			},
			"idle_capacity_spread": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.IdleCapacitySpreadOff)),
				Description: "Where every figure of this workspace puts each Kubernetes cluster's idle capacity: " +
					"`off` keeps it as its own Idle capacity line; `byCluster` and `byNode` spread each " +
					"cluster's, or node's, daily idle cost onto the namespaces and workloads that ran there, " +
					"in proportion to their cost. A cluster's total does not change. Only an Owner can change it.",
				Validators: []validator.String{oneOf(costnative.IdleCapacitySpreadOff, costnative.IdleCapacitySpreadByCluster, costnative.IdleCapacitySpreadByNode)},
			},
			"time_zone": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("UTC"),
				Description: "IANA time zone the workspace's calendar runs in, such as Europe/Berlin: when its day " +
					"and its budget periods begin, and the default zone of its report notifications. Costs keep " +
					"the provider's UTC billing day, and cost alerts measure only those days that have settled.",
				Validators: []validator.String{validators.TimeZone()},
			},
			"anomalies_exclude_marketplace": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Leave marketplace charges out of anomaly detection.",
			},
			"anomalies_exclude_commitment_fees": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Leave commitment fees, reservation and Savings Plan purchases and fees, out of anomaly detection.",
			},
			"anomaly_notification_threshold": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString("0"),
				Description: "The smallest increase over its baseline, in the workspace currency and as a decimal " +
					"string (\"250\"), an anomaly must reach to be notified; a lasting increase is measured by what it adds a month. \"0\" notifies every anomaly.",
				Validators: []validator.String{
					validators.Decimal(),
				},
			},
			"is_anomaly_notification_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Whether anyone is notified of the workspace's anomalies. When false, they are still found and " +
					"listed. Defaults to true.",
			},
			"anomaly_channel_ids": anomalyChannelIDsAttribute("The notification channels that hear of the workspace's anomalies. " +
				"Without it, the notifications stay in Costnative."),
			"commitment_expiry_notice_days": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(30),
				Description: "How many days before its end a commitment counts as expiring and the workspace is notified, 7 to 180. " +
					"Defaults to 30.",
				Validators: []validator.Int64{int64validator.Between(7, 180)},
			},
			"commitment_expiry_channel_ids": anomalyChannelIDsAttribute("The notification channels that hear of the workspace's " +
				"expiring commitments. Without it, the notifications stay in Costnative."),
			"record_day": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(16),
				Description: "The day of the month, 1 to 28 in the workspace's time zone, on which each saved " +
					"cost report keeps a copy of the previous month, read beside the live figures, which keep " +
					"following the providers' corrections. Only an Owner can change it.",
				Validators: []validator.Int64{int64validator.Between(1, 28)},
			},
			"report_defaults": schema.SingleNestedAttribute{
				Optional: true,
				Computed: true,
				Description: "What a new cost report in the workspace starts from for every part its own " +
					"configuration leaves out. Each attribute left unset keeps the workspace's current value.",
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
				Attributes: map[string]schema.Attribute{
					"date_range": schema.StringAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "The window a new report opens with, such as thisMonth or last30Days.",
						Validators:    []validator.String{oneOf(validators.RelativeDateRanges()...)},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
					},
					"granularity": schema.StringAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "How a new report splits its cost over time: hour, day, week, month, quarter or cumulative.",
						Validators:    []validator.String{oneOf(granularities...)},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
					},
					"include_credits": schema.BoolAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "Whether new reports count credits, such as promotional credits.",
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"include_refunds": schema.BoolAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "Whether new reports count refunds and corrections.",
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"include_tax": schema.BoolAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "Whether new reports count tax.",
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"cost_basis": schema.StringAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "Which cost new reports count: billed, effective, list or contracted.",
						Validators:    []validator.String{oneOf(costBases...)},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
					},
					"shared_cost_display": schema.StringAttribute{
						Optional: true,
						Computed: true,
						Description: "How new reports grouped by `segment` show shared cost: `split` divides each shared segment's cost " +
							"between the other segments, `shownOnItsOwn` leaves it as unallocated cost.",
						Validators:    []validator.String{oneOf(sharedCostDisplays...)},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
					},
					"show_forecast": schema.BoolAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "Whether new reports show a forecast for the days to come.",
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
					"comparison_mode": schema.StringAttribute{
						Optional:      true,
						Computed:      true,
						Description:   "What new reports compare their window with: previousPeriod, samePeriodLastYear or none.",
						Validators:    []validator.String{oneOf(comparisonModes...)},
						PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
					},
					"show_estimates": schema.BoolAttribute{
						Optional: true,
						Computed: true,
						Description: "Whether new reports show the unbilled-day estimates of each source billed by the " +
							"month beside their billed cost, and whether the workspace forecast counts them. On unless " +
							"turned off.",
						PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
					},
				},
			},
			deletionProtection: deletionProtectionAttribute(r.erases),
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *WorkspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan WorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.CreateWorkspaceRequest{
		Name:                           plan.Name.ValueString(),
		Currency:                       plan.Currency.ValueString(),
		TimeZone:                       knownString(plan.TimeZone),
		IsCurrencyConversionEnabled:    knownBool(plan.IsCurrencyConversionEnabled),
		ConversionMethod:               knownAs[costnative.WorkspaceConversionMethod](plan.ConversionMethod),
		IsCollectionEnabled:            knownBool(plan.IsCollectionEnabled),
		SpreadCommitmentDiscounts:      knownBool(plan.SpreadCommitmentDiscounts),
		IdleCapacitySpread:             knownAs[costnative.IdleCapacitySpread](plan.IdleCapacitySpread),
		AnomaliesExcludeMarketplace:    knownBool(plan.AnomaliesExcludeMarketplace),
		AnomaliesExcludeCommitmentFees: knownBool(plan.AnomaliesExcludeCommitmentFees),
		AnomalyNotificationThreshold:   knownDecimal(plan.AnomalyNotificationThreshold),
		IsAnomalyNotificationEnabled:   knownBool(plan.IsAnomalyNotificationEnabled),
		AnomalyChannelIDs:              knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics),
		CommitmentExpiryNoticeDays:     knownInt(plan.CommitmentExpiryNoticeDays),
		CommitmentExpiryChannelIDs:     knownStrings(ctx, plan.CommitmentExpiryChannelIDs, &resp.Diagnostics),
		RecordDay:                      knownInt(plan.RecordDay),
	}
	if defaults := reportDefaultsOf(ctx, plan.ReportDefaults, &resp.Diagnostics); defaults != nil {
		input.ReportDefaults = &costnative.WorkspaceReportDefaultsRequest{
			DateRange:         defaults.DateRange,
			Granularity:       defaults.Granularity,
			IncludeCredits:    defaults.IncludeCredits,
			IncludeRefunds:    defaults.IncludeRefunds,
			IncludeTax:        defaults.IncludeTax,
			CostBasis:         defaults.CostBasis,
			SharedCostDisplay: defaults.SharedCostDisplay,
			ShowForecast:      defaults.ShowForecast,
			ComparisonMode:    defaults.ComparisonMode,
			ShowEstimates:     defaults.ShowEstimates,
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}
	workspace, err := r.client.CreateWorkspace(ctx, input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create workspace", err)
		return
	}

	mapWorkspaceToModel(workspace, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

func (r *WorkspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state WorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspace, err := r.client.GetWorkspace(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.ID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read workspace", err)
		return
	}

	mapWorkspaceToModel(workspace, &state)
	state.DeletionProtection = orProtected(state.DeletionProtection)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

func (r *WorkspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state WorkspaceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateWorkspaceRequest{
		Name:     changed(plan.Name, state.Name, knownString(plan.Name)),
		Currency: changed(plan.Currency, state.Currency, knownString(plan.Currency)),
		TimeZone: changed(plan.TimeZone, state.TimeZone, knownString(plan.TimeZone)),
		IsCurrencyConversionEnabled: changed(plan.IsCurrencyConversionEnabled, state.IsCurrencyConversionEnabled,
			knownBool(plan.IsCurrencyConversionEnabled)),
		ConversionMethod: changed(plan.ConversionMethod, state.ConversionMethod,
			knownAs[costnative.WorkspaceConversionMethod](plan.ConversionMethod)),
		IsCollectionEnabled: changed(plan.IsCollectionEnabled, state.IsCollectionEnabled, knownBool(plan.IsCollectionEnabled)),
		SpreadCommitmentDiscounts: changed(plan.SpreadCommitmentDiscounts, state.SpreadCommitmentDiscounts,
			knownBool(plan.SpreadCommitmentDiscounts)),
		IdleCapacitySpread: changed(plan.IdleCapacitySpread, state.IdleCapacitySpread,
			knownAs[costnative.IdleCapacitySpread](plan.IdleCapacitySpread)),
		AnomaliesExcludeMarketplace: changed(plan.AnomaliesExcludeMarketplace, state.AnomaliesExcludeMarketplace,
			knownBool(plan.AnomaliesExcludeMarketplace)),
		AnomaliesExcludeCommitmentFees: changed(plan.AnomaliesExcludeCommitmentFees, state.AnomaliesExcludeCommitmentFees,
			knownBool(plan.AnomaliesExcludeCommitmentFees)),
		IsAnomalyNotificationEnabled: changed(plan.IsAnomalyNotificationEnabled, state.IsAnomalyNotificationEnabled,
			knownBool(plan.IsAnomalyNotificationEnabled)),
		AnomalyChannelIDs: changed(plan.AnomalyChannelIDs, state.AnomalyChannelIDs,
			orEmpty(knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics))),
		CommitmentExpiryNoticeDays: changed(plan.CommitmentExpiryNoticeDays, state.CommitmentExpiryNoticeDays,
			knownInt(plan.CommitmentExpiryNoticeDays)),
		CommitmentExpiryChannelIDs: changed(plan.CommitmentExpiryChannelIDs, state.CommitmentExpiryChannelIDs,
			orEmpty(knownStrings(ctx, plan.CommitmentExpiryChannelIDs, &resp.Diagnostics))),
		RecordDay: changed(plan.RecordDay, state.RecordDay, knownInt(plan.RecordDay)),
	}
	if !plan.ReportDefaults.Equal(state.ReportDefaults) {
		// The plan holds the workspace's own value for each default left out, which is none to send.
		var configured types.Object
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("report_defaults"), &configured)...)
		input.ReportDefaults = reportDefaultsOf(ctx, configured, &resp.Diagnostics)
	}
	if !sameDecimal(plan.AnomalyNotificationThreshold, state.AnomalyNotificationThreshold) {
		input.AnomalyNotificationThreshold = knownDecimal(plan.AnomalyNotificationThreshold)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	var workspace *costnative.Workspace
	var err error
	if reflect.ValueOf(input).IsZero() {
		// Only deletion_protection or the scale of the threshold changed: nothing to send.
		workspace, err = r.client.GetWorkspace(ctx, id)
	} else {
		err = retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
			var err error
			workspace, err = r.client.UpdateWorkspace(ctx, id, input, condition)
			return err
		}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state) })
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Workspace", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update workspace", err)
		return
	}

	mapWorkspaceToModel(workspace, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, workspace.ETag)...)
}

// readUnchanged reads the workspace again for retryWhenUnchanged: its version, and whether it reads as
// before does in everything Terraform manages here. The workspace's defaults are a resource of their
// own, whose writes in the same run move this version.
func (r *WorkspaceResource) readUnchanged(ctx context.Context, id string, before WorkspaceResourceModel) (string, bool, error) {
	workspace, err := r.client.GetWorkspace(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	mapWorkspaceToModel(workspace, &read)
	return workspace.ETag, sameAttributes(read, before), nil
}

func (r *WorkspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state WorkspaceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.refuseProtectedDelete(state.DeletionProtection, &resp.Diagnostics) {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteWorkspace(ctx, id, condition)
	}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state) })
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.ID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Workspace", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete workspace", err)
	}
}

func (r *WorkspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, workspaceIDPrefix)
}

// reportDefaultsOf is the parts of report_defaults the configuration names, and nil when it names none,
// so the workspace keeps its own.
func reportDefaultsOf(ctx context.Context, planned types.Object, diags *diag.Diagnostics) *costnative.UpdateWorkspaceReportDefaultsRequest {
	if planned.IsNull() || planned.IsUnknown() {
		return nil
	}

	var model reportDefaultsModel
	diags.Append(planned.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	defaults := costnative.UpdateWorkspaceReportDefaultsRequest{
		DateRange:         knownAs[costnative.SavedDateRange](model.DateRange),
		Granularity:       knownAs[costnative.Granularity](model.Granularity),
		IncludeCredits:    knownBool(model.IncludeCredits),
		IncludeRefunds:    knownBool(model.IncludeRefunds),
		IncludeTax:        knownBool(model.IncludeTax),
		CostBasis:         knownAs[costnative.CostBasis](model.CostBasis),
		SharedCostDisplay: knownAs[costnative.SharedCostDisplay](model.SharedCostDisplay),
		ShowForecast:      knownBool(model.ShowForecast),
		ComparisonMode:    knownAs[costnative.WorkspaceComparisonMode](model.ComparisonMode),
		ShowEstimates:     knownBool(model.ShowEstimates),
	}
	if defaults == (costnative.UpdateWorkspaceReportDefaultsRequest{}) {
		return nil
	}
	return &defaults
}

func mapWorkspaceToModel(ws *costnative.Workspace, model *WorkspaceResourceModel) {
	model.ID = types.StringValue(ws.ID)
	model.Name = types.StringValue(ws.Name)
	model.Currency = types.StringValue(ws.Currency)
	model.IsCurrencyConversionEnabled = types.BoolValue(ws.IsCurrencyConversionEnabled)
	model.ConversionMethod = types.StringValue(string(ws.ConversionMethod))
	model.IsCollectionEnabled = types.BoolValue(ws.IsCollectionEnabled)
	model.SpreadCommitmentDiscounts = types.BoolValue(ws.SpreadCommitmentDiscounts)
	model.IdleCapacitySpread = types.StringValue(string(ws.IdleCapacitySpread))
	model.TimeZone = sameTimeZone(model.TimeZone, ws.TimeZone)
	model.ReportDefaults = types.ObjectValueMust(reportDefaultsAttrTypes, map[string]attr.Value{
		"date_range":          types.StringValue(string(ws.ReportDefaults.DateRange)),
		"granularity":         types.StringValue(string(ws.ReportDefaults.Granularity)),
		"include_credits":     types.BoolValue(ws.ReportDefaults.IncludeCredits),
		"include_refunds":     types.BoolValue(ws.ReportDefaults.IncludeRefunds),
		"include_tax":         types.BoolValue(ws.ReportDefaults.IncludeTax),
		"cost_basis":          types.StringValue(string(ws.ReportDefaults.CostBasis)),
		"shared_cost_display": types.StringValue(string(ws.ReportDefaults.SharedCostDisplay)),
		"show_forecast":       types.BoolValue(ws.ReportDefaults.ShowForecast),
		"comparison_mode":     types.StringValue(string(ws.ReportDefaults.ComparisonMode)),
		"show_estimates":      types.BoolValue(ws.ReportDefaults.ShowEstimates),
	})
	model.AnomaliesExcludeMarketplace = types.BoolValue(ws.AnomaliesExcludeMarketplace)
	model.AnomaliesExcludeCommitmentFees = types.BoolValue(ws.AnomaliesExcludeCommitmentFees)
	model.AnomalyNotificationThreshold = keepDecimal(model.AnomalyNotificationThreshold, ws.AnomalyNotificationThreshold)
	model.IsAnomalyNotificationEnabled = types.BoolValue(ws.IsAnomalyNotificationEnabled)
	model.AnomalyChannelIDs = setOfStrings(ws.AnomalyChannelIDs)
	model.CommitmentExpiryNoticeDays = types.Int64Value(int64(ws.CommitmentExpiryNoticeDays))
	model.CommitmentExpiryChannelIDs = setOfStrings(ws.CommitmentExpiryChannelIDs)
	model.RecordDay = types.Int64Value(int64(ws.RecordDay))
	model.CreatedAt = timeText(ws.CreatedAt)
}
