package resources

import (
	"context"
	"maps"
	"reflect"
	"regexp"
	"slices"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                   = &BudgetResource{}
	_ resource.ResourceWithConfigure      = &BudgetResource{}
	_ resource.ResourceWithModifyPlan     = &BudgetResource{}
	_ resource.ResourceWithImportState    = &BudgetResource{}
	_ resource.ResourceWithValidateConfig = &BudgetResource{}
)

// The Public API's bounds on a budget.
const (
	budgetMaxNameLength      = 200
	budgetMaxPeriods         = 1000
	budgetMaxIntervalCount   = 366
	budgetMaxUsageUnitLength = 64
	budgetMaxLines           = 50
	budgetMaxLineValueLength = 512
)

// notBlank matches a value with something other than whitespace, as the API holds a usage unit to.
var notBlank = regexp.MustCompile(`\S`)

type BudgetResource struct {
	managed
}

type BudgetResourceModel struct {
	ID                types.String `tfsdk:"id"`
	WorkspaceID       types.String `tfsdk:"workspace_id"`
	Name              types.String `tfsdk:"name"`
	Amount            types.String `tfsdk:"amount"`
	Currency          types.String `tfsdk:"currency"`
	Measure           types.String `tfsdk:"measure"`
	UsageUnit         types.String `tfsdk:"usage_unit"`
	StartDate         types.String `tfsdk:"start_date"`
	IntervalCount     types.Int64  `tfsdk:"interval_count"`
	IntervalUnit      types.String `tfsdk:"interval_unit"`
	Periods           types.List   `tfsdk:"periods"`
	SegmentID         types.String `tfsdk:"segment_id"`
	CostReportID      types.String `tfsdk:"cost_report_id"`
	CostBasis         types.String `tfsdk:"cost_basis"`
	Alerts            types.List   `tfsdk:"alerts"`
	CreatedAt         types.String `tfsdk:"created_at"`
	SplitBy           types.Object `tfsdk:"split_by"`
	Lines             types.Map    `tfsdk:"lines"`
	IsOpenEnded       types.Bool   `tfsdk:"is_open_ended"`
	SendWeeklySummary types.Bool   `tfsdk:"send_weekly_summary"`
	MessageNote       types.String `tfsdk:"message_note"`
	NotifyUserID      types.String `tfsdk:"notify_user_id"`
}

type BudgetLineModel struct {
	TeamID     types.String `tfsdk:"team_id"`
	ChannelIDs types.Set    `tfsdk:"channel_ids"`
	Amount     types.String `tfsdk:"amount"`
	Amounts    types.List   `tfsdk:"amounts"`
}

type BudgetLineAmountModel struct {
	StartDate types.String `tfsdk:"start_date"`
	Amount    types.String `tfsdk:"amount"`
}

var budgetLineAmountType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"start_date": types.StringType,
	"amount":     types.StringType,
}}

var budgetLineType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"team_id":     types.StringType,
	"channel_ids": types.SetType{ElemType: types.StringType},
	"amount":      types.StringType,
	"amounts":     types.ListType{ElemType: budgetLineAmountType},
}}

type BudgetAlertModel struct {
	ThresholdPercent types.Int64  `tfsdk:"threshold_percent"`
	Basis            types.String `tfsdk:"basis"`
	ChannelIDs       types.Set    `tfsdk:"channel_ids"`
}

var budgetAlertType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"threshold_percent": types.Int64Type,
	"basis":             types.StringType,
	"channel_ids":       types.SetType{ElemType: types.StringType},
}}

// budgetAlertBases are the bases in the order the API returns a budget's thresholds.
var budgetAlertBases = []string{
	string(costnative.BudgetAlertBasisActual), string(costnative.BudgetAlertBasisForecast),
}

type BudgetPeriodModel struct {
	StartDate types.String `tfsdk:"start_date"`
	Amount    types.String `tfsdk:"amount"`
}

var budgetPeriodType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"start_date": types.StringType,
	"amount":     types.StringType,
}}

// The thresholds the Public API gives a budget created without alerts. A schema default rather
// than a computed value: Terraform proposes null for an omitted nested list, which the framework
// would read as a change and plan a no-op update after every apply.
var defaultBudgetAlerts = types.ListValueMust(budgetAlertType, []attr.Value{
	actualBudgetAlert(50), actualBudgetAlert(80), actualBudgetAlert(100),
})

func actualBudgetAlert(percent int64) attr.Value {
	return types.ObjectValueMust(budgetAlertType.AttrTypes, map[string]attr.Value{
		"threshold_percent": types.Int64Value(percent),
		"basis":             types.StringValue(string(costnative.BudgetAlertBasisActual)),
		"channel_ids":       types.SetNull(types.StringType),
	})
}

func NewBudgetResource() resource.Resource {
	return &BudgetResource{managed{name: "budget", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityCreateBudget},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewBudgets},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateBudget, costnative.APITokenCapabilityViewBudgets},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteBudget, costnative.APITokenCapabilityViewBudgets},
	}}}
}

func (r *BudgetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative budget: a start date, a cadence of interval_count days, weeks, months or " +
			"years, and an amount for each period, either one amount for every period or periods listed one " +
			"by one. measure says what the amounts count: money in currency for a cost budget, or a quantity " +
			"of usage_unit on a saved cost report's rows for a usage budget. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Budget ID (bud_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Budget name.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, budgetMaxNameLength)},
			},
			"amount": schema.StringAttribute{
				Optional: true,
				Description: "The same amount for every period, as a decimal string with at most two decimals (\"1250.50\"), " +
					"so it is never rounded through a float: money in currency, or for a usage budget a quantity in " +
					"usage_unit. The same number at another scale shows as a change in the plan and sends nothing. Exactly one of amount and periods.",
				Validators: []validator.String{
					validators.BudgetAmount(),
					stringvalidator.ExactlyOneOf(path.MatchRoot("periods")),
				},
			},
			"start_date": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "First day of the first period (YYYY-MM-DD). Defaults to today. Changing it recreates the budget.",
				Validators: []validator.String{
					validators.Date(),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
			"interval_count": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(1),
				Description: "How many interval_units each period lasts: a quarter is 3 months. Defaults to 1. Changing it recreates the budget.",
				Validators: []validator.Int64{
					int64validator.Between(1, budgetMaxIntervalCount),
				},
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"interval_unit": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(string(costnative.BudgetIntervalUnitMonth)),
				Description: "Unit of the cadence: `day`, `week`, `month` or `year`. Defaults to `month`. Changing it recreates the budget.",
				Validators: []validator.String{
					oneOf(costnative.BudgetIntervalUnitDay, costnative.BudgetIntervalUnitWeek,
						costnative.BudgetIntervalUnitMonth, costnative.BudgetIntervalUnitYear),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"periods": schema.ListNestedAttribute{
				Optional: true,
				Description: "An amount per period: the cadence's periods in order from start_date, none skipped. " +
					"A day after the last period falls in a period carrying the last amount. Exactly one of " +
					"amount and periods; with amount, the periods the API generates from it stay out of state.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, budgetMaxPeriods),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"start_date": schema.StringAttribute{
							Required:    true,
							Description: "First day of the period (YYYY-MM-DD). It ends the day before the next one of the cadence starts.",
							Validators:  []validator.String{validators.Date()},
						},
						"amount": schema.StringAttribute{
							Required:    true,
							Description: "The period's amount, as a decimal string with at most two decimals, in what measure counts.",
							Validators:  []validator.String{validators.BudgetAmount()},
						},
					},
				},
			},
			"currency": schema.StringAttribute{
				Required: true,
				Description: "Currency of the amount (ISO 4217). Changing it recreates the budget. A usage budget keeps " +
					"it, but nothing it counts is in it: its amounts are quantities in usage_unit.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(currencyCode, "must be an ISO 4217 code in capitals, such as EUR"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"measure": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.BudgetMeasureCost)),
				Description: "What the amounts count: `cost`, money in currency, or `usage`, a quantity of usage_unit on " +
					"cost_report_id's rows. Defaults to `cost`. Changing it recreates the budget.",
				Validators: []validator.String{
					oneOf(costnative.BudgetMeasureCost, costnative.BudgetMeasureUsage),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"usage_unit": schema.StringAttribute{
				Optional: true,
				Description: "The one usage unit a usage budget counts, such as Tokens or GPU-Hours, compared exactly " +
					"with the unit its report's rows carry. Required when measure is usage and refused when it is " +
					"cost. Changing it keeps the same budget and its periods' amounts.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, budgetMaxUsageUnitLength),
					stringvalidator.RegexMatches(notBlank, "must not be blank"),
				},
			},
			"segment_id": schema.StringAttribute{
				Optional: true,
				Description: "Allocation segment whose cost the budget tracks. Omit to track the whole workspace. " +
					"A usage budget takes none. Changing or removing it moves the same budget in place.",
				Validators: []validator.String{validators.TokenPrefix("seg_")},
			},
			"cost_report_id": schema.StringAttribute{
				Optional: true,
				Description: "Saved cost report whose total the budget tracks: its filter, virtual tags and money " +
					"settings. Conflicts with segment_id; a usage budget requires it. A report carries at most one cost " +
					"budget and one usage budget. Changing or removing it moves the same budget in place.",
				Validators: []validator.String{
					validators.TokenPrefix("crp_"),
					stringvalidator.ConflictsWith(path.MatchRoot("segment_id")),
				},
			},
			"cost_basis": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Which cost a workspace or segment cost budget counts: `billed`, `effective`, `list` or " +
					"`contracted`; its spend, forecast and thresholds all count it. List and contracted count only the " +
					"rows whose source states them, and the budget names the providers left out. Defaults to " +
					"`effective`. Null on a budget over cost_report_id, which counts its report's cost basis, and on a " +
					"usage budget; both refuse it.",
				Validators:    []validator.String{oneOf(costBases...)},
				PlanModifiers: []planmodifier.String{costBasisFollowsTheScope()},
			},
			"alerts": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				Default:  listdefault.StaticValue(defaultBudgetAlerts),
				Description: "Alert thresholds, at least one: the actual ones lowest first, then the forecast ones " +
					"lowest first, each percent once per basis. Defaults to actual thresholds at 50, 80 and 100 " +
					"percent. Changing them updates the budget in place: a threshold kept at the same percent and " +
					"basis keeps whether it fired this period, a new one starts armed, and one left out is removed.",
				// The API refuses an empty list on update and reads one as omitted on create. It returns
				// the actual thresholds lowest first, then the forecast ones, so only that order keeps
				// configuration, state and API equal.
				Validators: []validator.List{
					listvalidator.SizeAtLeast(1),
					validators.StrictlyAscending("basis", budgetAlertBases, "threshold_percent"),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"threshold_percent": schema.Int64Attribute{
							Required: true,
							Description: "Alert threshold as a percentage of the current period's amount (1-200). When several " +
								"are crossed at once, each channel hears once, about the highest crossed threshold that names " +
								"it, the actual one at an equal percent.",
							Validators: []validator.Int64{
								int64validator.Between(1, 200),
							},
						},
						"basis": schema.StringAttribute{
							Optional: true,
							Computed: true,
							Default:  stringdefault.StaticString(string(costnative.BudgetAlertBasisActual)),
							Description: "What the threshold is held against: `actual`, the spend so far in the period, or " +
								"`forecast`, the forecast for the period's end, which notifies once a period when it reaches " +
								"the threshold. Defaults to `actual`. A usage budget takes no forecast threshold.",
							Validators: []validator.String{
								stringvalidator.OneOf(budgetAlertBases...),
							},
						},
						"channel_ids": budgetChannelIDsAttribute("Notification channels this threshold delivers to, none " +
							"unless set. Each channel hears a crossing once, about the highest crossed threshold that names it."),
					},
				},
			},
			"split_by": schema.SingleNestedAttribute{
				Optional: true,
				Description: "The cost dimension a cost budget's lines split its cost by. Lines require it; a usage " +
					"budget takes none. Changing it drops the lines unless lines gives new ones; removing it removes " +
					"every line, and the amounts stay.",
				Attributes: groupingAttributes(),
			},
			"lines": schema.MapNestedAttribute{
				Optional: true,
				Description: "Up to 50 lines by the value of `split_by` each one budgets, such as `Amazon Elastic Compute Cloud` for serviceName, " +
					"each with its own amount, owning team and channels. \"Everything else\" is each period's amount " +
					"minus its lines, so no period's lines may add up to more than its amount. Changing them updates the " +
					"budget in place: a line kept at the same value keeps whether it fired this period, a new one starts " +
					"armed, and one left out is removed.",
				Validators: []validator.Map{
					mapvalidator.SizeBetween(1, budgetMaxLines),
					mapvalidator.AlsoRequires(path.MatchRoot("split_by")),
					mapvalidator.KeysAre(
						validators.UTF16LengthBetween(1, budgetMaxLineValueLength),
						stringvalidator.RegexMatches(notBlank, "must not be blank"),
					),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"team_id": schema.StringAttribute{
							Optional:    true,
							Description: "The team owning the line.",
							Validators:  []validator.String{validators.TokenPrefix("team_")},
						},
						"channel_ids": budgetChannelIDsAttribute("Notification channels the line's spend thresholds deliver to, " +
							"besides the in-product notification."),
						"amount": schema.StringAttribute{
							Optional: true,
							Description: "The line's amount for every stored period, as a decimal string with at most two " +
								"decimals; 0 is allowed. Exactly one of amount and amounts.",
							Validators: []validator.String{
								validators.BudgetLineAmount(),
								stringvalidator.ExactlyOneOf(path.MatchRelative().AtParent().AtName("amounts")),
							},
						},
						"amounts": schema.ListNestedAttribute{
							Optional:    true,
							Description: "The line's amount for each stored period, by the day the period starts.",
							Validators:  []validator.List{listvalidator.SizeBetween(1, budgetMaxPeriods)},
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"start_date": schema.StringAttribute{
										Required:    true,
										Description: "First day of the stored period (YYYY-MM-DD).",
										Validators:  []validator.String{validators.Date()},
									},
									"amount": schema.StringAttribute{
										Required:    true,
										Description: "The line's amount for that period, as a decimal string with at most two decimals.",
										Validators:  []validator.String{validators.BudgetLineAmount()},
									},
								},
							},
						},
					},
				},
			},
			"is_open_ended": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Whether a day after the last stored period falls in a period carrying the last amount on " +
					"(true, the default) or the budget ends with its last stored period (false).",
			},
			"send_weekly_summary": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether the channels in alerts and lines are told on Monday from 08:00, in the " +
					"workspace's time zone, where the budget stands, in one message with their other budgets. A webhook gets none. Defaults to false.",
			},
			"message_note": schema.StringAttribute{
				Optional: true,
				Description: "A note the budget adds to its messages, one line of up to 300 characters. Everyone who reads its " +
					"channels sees it. Removing it clears it in place.",
				Validators: []validator.String{
					messageNoteValidator{},
				},
			},
			"notify_user_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the member (usr_...) the budget's messages are for, who must be able to view the workspace. They are " +
					"mentioned where Costnative's Slack app posts and they linked their Slack account, and named elsewhere. " +
					"Removing it clears it in place.",
				Validators: []validator.String{
					validators.TokenPrefix("usr_"),
				},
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

// budgetChannelIDsAttribute is the channel_ids of an alert or a line.
func budgetChannelIDsAttribute(description string) schema.SetAttribute {
	return schema.SetAttribute{
		Optional:    true,
		ElementType: types.StringType,
		Description: description,
		Validators: []validator.Set{
			// An empty set reads back as no channels, an unset attribute.
			setvalidator.SizeAtLeast(1),
			setvalidator.ValueStringsAre(validators.TokenPrefix(channelIDPrefix)),
		},
	}
}

// costBasisFollowsTheScope plans the cost basis a budget's configuration leaves out: none for a budget
// over a report or a usage budget, which the API refuses one for, and the API's default for any other,
// so removing the argument returns to it.
func costBasisFollowsTheScope() planmodifier.String {
	return costBasisPlan{}
}

type costBasisPlan struct{}

func (costBasisPlan) Description(context.Context) string {
	return "A budget over a report or a usage budget has no cost basis; any other counts effective cost unless it says otherwise."
}

func (m costBasisPlan) MarkdownDescription(ctx context.Context) string { return m.Description(ctx) }

func (costBasisPlan) PlanModifyString(ctx context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if !req.ConfigValue.IsNull() {
		return
	}
	var report, measure types.String
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("cost_report_id"), &report)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("measure"), &measure)...)
	if resp.Diagnostics.HasError() {
		return
	}
	switch {
	case measure.ValueString() == string(costnative.BudgetMeasureUsage) || (!report.IsNull() && !report.IsUnknown()):
		resp.PlanValue = types.StringNull()
	case measure.IsUnknown() || report.IsUnknown():
		resp.PlanValue = types.StringUnknown()
	default:
		resp.PlanValue = types.StringValue(string(costnative.CostBasisEffective))
	}
}

// ValidateConfig holds each measure to the fields the API takes with it, so a plan fails before
// apply: a usage budget counts one unit on a saved report's rows and has no forecast threshold, and
// a cost budget counts no unit. Only a workspace or segment cost budget takes a cost basis.
func (r *BudgetResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config BudgetResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !config.SplitBy.IsNull() && !config.SplitBy.IsUnknown() {
		var split CostReportGroupingModel
		resp.Diagnostics.Append(config.SplitBy.As(ctx, &split, basetypes.ObjectAsOptions{})...)
		if !split.Dimension.IsUnknown() && !split.Key.IsUnknown() {
			if problem := groupingKeyProblem(split.Dimension.ValueString(), split.Key.ValueString()); problem != "" {
				resp.Diagnostics.AddAttributeError(path.Root("split_by"), "Invalid split", "split_by: "+problem+".")
			}
		}
	}
	// An unknown value is set to something at apply, which may be null: it fails only a requirement.
	given := func(v types.String) bool { return !v.IsNull() && !v.IsUnknown() }

	if given(config.CostBasis) && given(config.CostReportID) {
		resp.Diagnostics.AddAttributeError(path.Root("cost_basis"), "Unexpected cost_basis",
			"A budget over a saved cost report counts its report's cost basis; remove cost_basis, or set it on the report.")
	}
	if config.Measure.IsUnknown() {
		return
	}
	usage := config.Measure.ValueString() == string(costnative.BudgetMeasureUsage)
	if given(config.CostBasis) && usage {
		resp.Diagnostics.AddAttributeError(path.Root("cost_basis"), "Unexpected cost_basis",
			"A usage budget counts quantities, not a cost; remove cost_basis, or set measure to cost.")
	}

	if usage && (!config.SplitBy.IsNull() || !config.Lines.IsNull()) {
		resp.Diagnostics.AddAttributeError(path.Root("split_by"), "Unexpected split",
			"A usage budget counts one quantity and splits into no lines; remove split_by and lines, or set measure to cost.")
	}
	if !usage {
		if given(config.UsageUnit) {
			resp.Diagnostics.AddAttributeError(path.Root("usage_unit"), "Unexpected usage_unit",
				"A cost budget counts money in its currency, not a usage unit; remove usage_unit or set measure to usage.")
		}
		return
	}
	if config.UsageUnit.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("usage_unit"), "Missing usage_unit",
			"A usage budget counts one usage unit, such as Tokens; set usage_unit.")
	}
	if config.CostReportID.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("cost_report_id"), "Missing cost_report_id",
			"A usage budget counts usage on a saved cost report's rows; set cost_report_id.")
	}
	if given(config.SegmentID) {
		resp.Diagnostics.AddAttributeError(path.Root("segment_id"), "Unexpected segment_id",
			"A usage budget counts usage on a saved cost report's rows, not a segment's cost; remove segment_id.")
	}
	if config.Alerts.IsNull() || config.Alerts.IsUnknown() {
		return
	}
	for _, element := range config.Alerts.Elements() {
		alert, ok := element.(types.Object)
		if !ok || alert.IsNull() || alert.IsUnknown() {
			continue
		}
		if basis, ok := alert.Attributes()["basis"].(types.String); ok && basis.ValueString() == string(costnative.BudgetAlertBasisForecast) {
			resp.Diagnostics.AddAttributeError(path.Root("alerts"), "Unexpected forecast threshold",
				"A usage budget has no forecast; give its thresholds the actual basis, or set measure to cost.")
			return
		}
	}
}

func (r *BudgetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BudgetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.CreateBudgetRequest{
		WorkspaceID:       workspaceID,
		Name:              plan.Name.ValueString(),
		Currency:          knownString(plan.Currency),
		Measure:           knownAs[costnative.BudgetMeasure](plan.Measure),
		UsageUnit:         knownString(plan.UsageUnit),
		CostBasis:         knownAs[costnative.CostBasis](plan.CostBasis),
		StartDate:         knownString(plan.StartDate),
		IntervalCount:     knownInt(plan.IntervalCount),
		IntervalUnit:      knownAs[costnative.BudgetIntervalUnit](plan.IntervalUnit),
		Amount:            knownDecimal(plan.Amount),
		Periods:           plannedPeriods(ctx, plan.Periods, &resp.Diagnostics),
		Alerts:            plannedAlerts(ctx, plan.Alerts, &resp.Diagnostics),
		SegmentID:         knownString(plan.SegmentID),
		CostReportID:      knownString(plan.CostReportID),
		SplitBy:           plannedSplit(ctx, plan.SplitBy, &resp.Diagnostics),
		Lines:             plannedLines(ctx, plan.Lines, &resp.Diagnostics),
		IsOpenEnded:       knownBool(plan.IsOpenEnded),
		SendWeeklySummary: knownBool(plan.SendWeeklySummary),
		MessageNote:       knownString(plan.MessageNote),
		NotifyUserID:      knownString(plan.NotifyUserID),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	budget, err := r.client.CreateBudget(ctx, input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create budget", err)
		return
	}

	if diags := mapBudgetToModel(ctx, budget, &plan); diags.HasError() {
		createdButUnmapped(ctx, resp, budget.ID, budget.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, budget.ETag)...)
}

func (r *BudgetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BudgetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	budget, err := r.client.GetBudget(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read budget", err)
		return
	}

	resp.Diagnostics.Append(mapBudgetToModel(ctx, budget, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, budget.ETag)...)
}

func (r *BudgetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state BudgetResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := budgetChanges(ctx, plan, state, &resp.Diagnostics)
	condition := ifMatch(ctx, req.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	var budget *costnative.Budget
	var err error
	if reflect.ValueOf(input).IsZero() {
		// Only the scale of an amount changed: nothing to send, so the budget is read back instead.
		budget, err = r.client.GetBudget(ctx, id)
	} else {
		err = retryWhenUnchanged(condition, func(condition costnative.RequestOption) error {
			var err error
			budget, err = r.client.UpdateBudget(ctx, id, input, condition)
			return err
		}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state, &resp.Diagnostics) })
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Budget", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update budget", err)
		return
	}

	resp.Diagnostics.Append(mapBudgetToModel(ctx, budget, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, budget.ETag)...)
}

func (r *BudgetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BudgetResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteBudget(ctx, id, condition)
	}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state, &resp.Diagnostics) })
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Budget", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete budget", err)
	}
}

// readUnchanged reads the budget again for retryWhenUnchanged: its version, and whether it reads as
// before does in everything Terraform manages. An alert that fires, or is armed again for a new period,
// moves the version without changing any of it, so a plan applied after one meets a version it never read.
func (r *BudgetResource) readUnchanged(
	ctx context.Context, id string, before BudgetResourceModel, diags *diag.Diagnostics,
) (string, bool, error) {
	budget, err := r.client.GetBudget(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	if d := mapBudgetToModel(ctx, budget, &read); d.HasError() {
		diags.Append(d...)
		return "", false, errNotCompared
	}
	return budget.ETag, sameAttributes(read, before), nil
}

func (r *BudgetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "bud_")
}

// budgetChanges is what an update sends: the fields the plan changes.
func budgetChanges(ctx context.Context, plan, state BudgetResourceModel, diags *diag.Diagnostics) costnative.UpdateBudgetRequest {
	input := costnative.UpdateBudgetRequest{
		Name:              changed(plan.Name, state.Name, knownString(plan.Name)),
		Alerts:            changed(plan.Alerts, state.Alerts, plannedAlerts(ctx, plan.Alerts, diags)),
		IsOpenEnded:       changed(plan.IsOpenEnded, state.IsOpenEnded, knownBool(plan.IsOpenEnded)),
		SendWeeklySummary: changed(plan.SendWeeklySummary, state.SendWeeklySummary, knownBool(plan.SendWeeklySummary)),
	}
	// A usage unit is never removed in place, since measure recreates the budget, and a cost basis goes
	// only with a move onto a report, which the API empties itself and refuses beside one.
	if !plan.UsageUnit.IsNull() && !plan.UsageUnit.Equal(state.UsageUnit) {
		input.UsageUnit = orNull(knownString(plan.UsageUnit))
	}
	if !plan.CostBasis.IsNull() && !plan.CostBasis.Equal(state.CostBasis) {
		input.CostBasis = orNull(knownAs[costnative.CostBasis](plan.CostBasis))
	}
	if !sameDecimal(plan.Amount, state.Amount) {
		input.Amount = whereSet(knownDecimal(plan.Amount))
	}
	if !samePeriods(ctx, plan.Periods, state.Periods, diags) {
		input.Periods = plannedPeriods(ctx, plan.Periods, diags)
	}
	// Naming a scope replaces the other, so a removed one is emptied only when the other is not named.
	if !plan.SegmentID.Equal(state.SegmentID) && (!plan.SegmentID.IsNull() || plan.CostReportID.IsNull()) {
		input.SegmentID = orNull(knownString(plan.SegmentID))
	}
	if !plan.CostReportID.Equal(state.CostReportID) && (!plan.CostReportID.IsNull() || plan.SegmentID.IsNull()) {
		input.CostReportID = orNull(knownString(plan.CostReportID))
	}
	if !plan.MessageNote.Equal(state.MessageNote) {
		input.MessageNote = orNull(knownString(plan.MessageNote))
	}
	if !plan.NotifyUserID.Equal(state.NotifyUserID) {
		input.NotifyUserID = orNull(knownString(plan.NotifyUserID))
	}

	_, amountSent := input.Amount.Get()
	switch {
	case plan.SplitBy.IsNull():
		// Emptying the split removes every line with it.
		if !state.SplitBy.IsNull() {
			input.SplitBy = costnative.Null[costnative.ReportGroupingRequest]()
		}
	case !plan.SplitBy.Equal(state.SplitBy) || !sameLines(ctx, plan.Lines, state.Lines, diags) ||
		// New periods would otherwise carry each line's last amount into them, which the lines
		// configured do not say; sent whole, the API holds the lines to the periods as configured.
		input.Periods != nil || amountSent:
		input.SplitBy = orNull(plannedSplit(ctx, plan.SplitBy, diags))
		input.Lines = orEmpty(plannedLines(ctx, plan.Lines, diags))
	}
	return input
}

// plannedPeriods is the configured periods to send, nil when there are none.
func plannedPeriods(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.BudgetPeriodRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var models []BudgetPeriodModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	periods := make([]costnative.BudgetPeriodRequest, len(models))
	for i, m := range models {
		periods[i] = costnative.BudgetPeriodRequest{
			StartDate: m.StartDate.ValueString(), Amount: costnative.Decimal(m.Amount.ValueString()),
		}
	}
	return &periods
}

// plannedAlerts is the configured thresholds to send, nil when there are none. Each sends its channels,
// none as an empty list: left out, a threshold would keep what it held or take the others'.
func plannedAlerts(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.BudgetAlertRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var models []BudgetAlertModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	alerts := make([]costnative.BudgetAlertRequest, len(models))
	for i, m := range models {
		channelIDs := knownStrings(ctx, m.ChannelIDs, diags)
		if channelIDs == nil {
			channelIDs = &[]string{}
		}
		alerts[i] = costnative.BudgetAlertRequest{
			ThresholdPercent: float64(m.ThresholdPercent.ValueInt64()),
			Basis:            knownAs[costnative.BudgetAlertBasis](m.Basis),
			ChannelIDs:       channelIDs,
		}
	}
	return &alerts
}

// plannedSplit is the configured split to send, nil when there is none.
func plannedSplit(ctx context.Context, object types.Object, diags *diag.Diagnostics) *costnative.ReportGroupingRequest {
	if object.IsNull() || object.IsUnknown() {
		return nil
	}
	var m CostReportGroupingModel
	diags.Append(object.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	return &costnative.ReportGroupingRequest{
		Dimension: costnative.CostGroupDimension(m.Dimension.ValueString()), Key: knownString(m.Key),
	}
}

// plannedLines is the configured lines to send, in value order, nil when there are none.
func plannedLines(ctx context.Context, lines types.Map, diags *diag.Diagnostics) *[]costnative.BudgetLineRequest {
	if lines.IsNull() || lines.IsUnknown() {
		return nil
	}
	models := budgetLineModels(ctx, lines, diags)
	requests := make([]costnative.BudgetLineRequest, 0, len(models))
	for _, value := range slices.Sorted(maps.Keys(models)) {
		m := models[value]
		requests = append(requests, costnative.BudgetLineRequest{
			Value: value, TeamID: knownString(m.TeamID), ChannelIDs: knownStrings(ctx, m.ChannelIDs, diags),
			Amount: knownDecimal(m.Amount), Amounts: plannedLineAmounts(ctx, m.Amounts, diags),
		})
	}
	return &requests
}

func plannedLineAmounts(ctx context.Context, list types.List, diags *diag.Diagnostics) *[]costnative.BudgetLineAmountRequest {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	models := budgetLineAmountModels(ctx, list, diags)
	amounts := make([]costnative.BudgetLineAmountRequest, len(models))
	for i, m := range models {
		amounts[i] = costnative.BudgetLineAmountRequest{
			StartDate: m.StartDate.ValueString(), Amount: costnative.Decimal(m.Amount.ValueString()),
		}
	}
	return &amounts
}

// budgetLineModels is a budget's lines by value, none while they are unset or unknown.
func budgetLineModels(ctx context.Context, lines types.Map, diags *diag.Diagnostics) map[string]BudgetLineModel {
	models := map[string]BudgetLineModel{}
	if !lines.IsNull() && !lines.IsUnknown() {
		diags.Append(lines.ElementsAs(ctx, &models, false)...)
	}
	return models
}

func budgetLineAmountModels(ctx context.Context, list types.List, diags *diag.Diagnostics) []BudgetLineAmountModel {
	var models []BudgetLineAmountModel
	if !list.IsNull() && !list.IsUnknown() {
		diags.Append(list.ElementsAs(ctx, &models, false)...)
	}
	return models
}

// samePeriods holds two period lists equal when their first days match and their amounts are the same
// number, whatever the scale.
func samePeriods(ctx context.Context, plan, state types.List, diags *diag.Diagnostics) bool {
	if plan.IsNull() != state.IsNull() || plan.IsUnknown() {
		return false
	}
	var planned, stored []BudgetPeriodModel
	if !plan.IsNull() {
		diags.Append(plan.ElementsAs(ctx, &planned, false)...)
		diags.Append(state.ElementsAs(ctx, &stored, false)...)
	}
	return slices.EqualFunc(planned, stored, func(a, b BudgetPeriodModel) bool {
		return a.StartDate.Equal(b.StartDate) && sameDecimal(a.Amount, b.Amount)
	})
}

// sameLines holds two sets of lines equal when they name the same values with the same owners,
// channels and amounts, an amount being the same number whatever its scale.
func sameLines(ctx context.Context, plan, state types.Map, diags *diag.Diagnostics) bool {
	if plan.IsUnknown() {
		return false
	}
	return maps.EqualFunc(budgetLineModels(ctx, plan, diags), budgetLineModels(ctx, state, diags), func(a, b BudgetLineModel) bool {
		return a.TeamID.Equal(b.TeamID) && a.ChannelIDs.Equal(b.ChannelIDs) && sameDecimal(a.Amount, b.Amount) &&
			slices.EqualFunc(budgetLineAmountModels(ctx, a.Amounts, diags), budgetLineAmountModels(ctx, b.Amounts, diags),
				func(x, y BudgetLineAmountModel) bool {
					return x.StartDate.Equal(y.StartDate) && sameDecimal(x.Amount, y.Amount)
				})
	})
}

// mapBudgetToModel copies what the API returns. Of amount and periods, state holds the one the
// configuration sets: with periods, a uniform amount the API reports is not a change, and with
// amount, the generated periods are not. An import takes amount when every period carries one.
func mapBudgetToModel(ctx context.Context, b *costnative.Budget, model *BudgetResourceModel) diag.Diagnostics {
	periodsConfigured := model.Amount.IsNull() && !model.Periods.IsNull() && !model.Periods.IsUnknown()

	model.ID = types.StringValue(b.ID)
	model.WorkspaceID = types.StringValue(b.WorkspaceID)
	model.Name = types.StringValue(b.Name)
	model.Currency = types.StringValue(b.Currency)
	model.Measure = types.StringValue(string(b.Measure))
	model.UsageUnit = optionalString(b.UsageUnit)
	model.StartDate = types.StringValue(b.StartDate)
	model.IntervalCount = types.Int64Value(int64(b.IntervalCount))
	model.IntervalUnit = types.StringValue(string(b.IntervalUnit))
	model.SegmentID = optionalString(b.SegmentID)
	model.CostReportID = optionalString(b.CostReportID)
	model.CostBasis = optionalString(b.CostBasis)
	model.IsOpenEnded = types.BoolValue(b.IsOpenEnded)
	model.SendWeeklySummary = types.BoolValue(b.SendWeeklySummary)
	model.MessageNote = sameOptionalTrimmed(model.MessageNote, b.MessageNote)
	model.NotifyUserID = optionalString(b.NotifyUserID)
	model.CreatedAt = timeText(b.CreatedAt)

	var diags diag.Diagnostics
	if periodsConfigured || b.Amount == nil {
		model.Amount = types.StringNull()
		model.Periods = budgetPeriods(ctx, b.Periods, model.Periods, &diags)
	} else {
		model.Amount = keepDecimal(model.Amount, *b.Amount)
		model.Periods = types.ListNull(budgetPeriodType)
	}

	alerts := make([]BudgetAlertModel, len(b.Alerts))
	for i, a := range b.Alerts {
		alerts[i] = BudgetAlertModel{
			ThresholdPercent: types.Int64Value(int64(a.ThresholdPercent)),
			Basis:            types.StringValue(string(a.Basis)),
			ChannelIDs:       setOfStrings(a.ChannelIDs),
		}
	}
	list, d := types.ListValueFrom(ctx, budgetAlertType, alerts)
	model.Alerts = list
	diags.Append(d...)

	model.SplitBy = types.ObjectNull(costReportGroupingAttrTypes)
	if b.SplitBy != nil {
		model.SplitBy = groupingObject(string(b.SplitBy.Dimension), b.SplitBy.Key)
	}
	model.Lines = budgetLines(ctx, b.Lines, model.Lines, &diags)
	return diags
}

// budgetPeriods is the API's periods, keeping each prior amount written at another scale.
func budgetPeriods(ctx context.Context, periods []costnative.BudgetPeriod, prior types.List, diags *diag.Diagnostics) types.List {
	var written []BudgetPeriodModel
	if !prior.IsNull() && !prior.IsUnknown() {
		diags.Append(prior.ElementsAs(ctx, &written, false)...)
	}
	models := make([]BudgetPeriodModel, len(periods))
	for i, p := range periods {
		amount := types.StringNull()
		if i < len(written) && written[i].StartDate.ValueString() == p.StartDate {
			amount = written[i].Amount
		}
		models[i] = BudgetPeriodModel{
			StartDate: types.StringValue(p.StartDate),
			Amount:    keepDecimal(amount, p.Amount),
		}
	}
	list, d := types.ListValueFrom(ctx, budgetPeriodType, models)
	diags.Append(d...)
	return list
}

// budgetLines is the API's lines by value, null for none, each amount written at another scale kept.
func budgetLines(ctx context.Context, lines []costnative.BudgetLine, prior types.Map, diags *diag.Diagnostics) types.Map {
	if len(lines) == 0 {
		return types.MapNull(budgetLineType)
	}
	written := budgetLineModels(ctx, prior, diags)
	models := make(map[string]BudgetLineModel, len(lines))
	for _, line := range lines {
		models[line.Value] = budgetLine(ctx, line, written[line.Value], diags)
	}
	result, d := types.MapValueFrom(ctx, budgetLineType, models)
	diags.Append(d...)
	return result
}

// budgetLine is one of the API's lines. One amount stands for its periods' while they all carry it and
// the configuration does not list them.
func budgetLine(ctx context.Context, line costnative.BudgetLine, prior BudgetLineModel, diags *diag.Diagnostics) BudgetLineModel {
	m := BudgetLineModel{
		TeamID:     optionalString(line.TeamID),
		ChannelIDs: setOfStrings(line.ChannelIDs),
		Amount:     types.StringNull(),
		Amounts:    types.ListNull(budgetLineAmountType),
	}
	written := budgetLineAmountModels(ctx, prior.Amounts, diags)
	if line.Amount != nil && len(written) == 0 {
		m.Amount = keepDecimal(prior.Amount, *line.Amount)
		return m
	}

	// The API answers a line's amounts in period order; those configuration wrote keep its order
	// and scale, and any other follows in the API's order.
	byStart := make(map[string]costnative.Decimal, len(line.Amounts))
	for _, a := range line.Amounts {
		byStart[a.StartDate] = a.Amount
	}
	amounts := make([]BudgetLineAmountModel, 0, len(line.Amounts))
	for _, p := range written {
		if api, ok := byStart[p.StartDate.ValueString()]; ok {
			amounts = append(amounts, BudgetLineAmountModel{StartDate: p.StartDate, Amount: keepDecimal(p.Amount, api)})
			delete(byStart, p.StartDate.ValueString())
		}
	}
	for _, a := range line.Amounts {
		if _, left := byStart[a.StartDate]; left {
			amounts = append(amounts, BudgetLineAmountModel{
				StartDate: types.StringValue(a.StartDate), Amount: keepDecimal(types.StringNull(), a.Amount),
			})
		}
	}
	list, d := types.ListValueFrom(ctx, budgetLineAmountType, amounts)
	diags.Append(d...)
	m.Amounts = list
	return m
}
