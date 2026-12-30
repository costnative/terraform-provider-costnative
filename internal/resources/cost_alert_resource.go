package resources

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &CostAlertResource{}
	_ resource.ResourceWithConfigure      = &CostAlertResource{}
	_ resource.ResourceWithModifyPlan     = &CostAlertResource{}
	_ resource.ResourceWithImportState    = &CostAlertResource{}
	_ resource.ResourceWithValidateConfig = &CostAlertResource{}
)

const (
	// costAlertIDPrefix is what the ID of a cost alert starts with.
	costAlertIDPrefix = "alrt_"

	costAlertMaxName          = 255
	costAlertDefaultFrequency = 60
	// costAlertMaxGroupings is the most dimensions the API evaluates a cost alert per value of.
	costAlertMaxGroupings = 1
)

type CostAlertResource struct {
	managed
}

type CostAlertResourceModel struct {
	ID                        types.String `tfsdk:"id"`
	WorkspaceID               types.String `tfsdk:"workspace_id"`
	Name                      types.String `tfsdk:"name"`
	Type                      types.String `tfsdk:"type"`
	Threshold                 types.Object `tfsdk:"threshold"`
	MinAmount                 types.String `tfsdk:"min_amount"`
	MinSpend                  types.String `tfsdk:"min_spend"`
	ConnectionIDs             types.Set    `tfsdk:"connection_ids"`
	Filter                    types.String `tfsdk:"filter"`
	SavedFilterID             types.String `tfsdk:"saved_filter_id"`
	CostBasis                 types.String `tfsdk:"cost_basis"`
	ChannelIDs                types.Set    `tfsdk:"channel_ids"`
	EvaluationIntervalMinutes types.Int64  `tfsdk:"evaluation_interval_minutes"`
	IsEnabled                 types.Bool   `tfsdk:"is_enabled"`
	Condition                 types.Object `tfsdk:"condition"`
	GroupBy                   types.List   `tfsdk:"group_by"`
	UnitCost                  types.Object `tfsdk:"unit_cost"`
	Severity                  types.String `tfsdk:"severity"`
	Blocks                    types.List   `tfsdk:"blocks"`
	IncludeUnsettledDays      types.Bool   `tfsdk:"include_unsettled_days"`
	NotifyOnRecovery          types.Bool   `tfsdk:"notify_on_recovery"`
	ConsecutiveDays           types.Int64  `tfsdk:"consecutive_days"`
	NewValueDays              types.Int64  `tfsdk:"new_value_days"`
	MessageNote               types.String `tfsdk:"message_note"`
	NotifyUserID              types.String `tfsdk:"notify_user_id"`
	CreatedAt                 types.String `tfsdk:"created_at"`
}

func NewCostAlertResource() resource.Resource {
	return &CostAlertResource{managed{name: "cost_alert", restrictable: true, needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAlerts},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewCosts},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAlerts, costnative.APITokenCapabilityViewCosts},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAlerts, costnative.APITokenCapabilityViewCosts},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityViewCosts, Sent: sentForCQL(path.MatchRoot("filter"))}},
	}, filters: []path.Expression{path.MatchRoot("filter"), path.MatchRoot("condition").AtName("comparison_filter")}}}
}

func (r *CostAlertResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative cost alert: a threshold on a workspace's cost, its tag coverage or its usual " +
			"daily cost, optionally narrowed to connections and a filter, that tells its notification channels when it is crossed. An alert archived " +
			"in the console stays archived: archiving is not configuration, so Terraform neither sets nor clears it. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Cost alert ID (alrt_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Alert name, not blank, at most %d characters.", costAlertMaxName),
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, costAlertMaxName),
					notBlankValidator{},
				},
			},
			"type": schema.StringAttribute{
				Required: true,
				Description: "What the alert watches: `cost` (the figure condition describes, optionally per group of group_by), " +
					"`tagCoverage` (the workspace's tag coverage falling under threshold's percent) or `anomaly` (each value of " +
					"group_by, which it needs, against its own usual daily cost as anomaly detection scores spend, set off by a " +
					"value that stands out by at least threshold's amount).",
				Validators: []validator.String{oneOf(costAlertKinds...)},
			},
			"threshold": costAlertThresholdSchema(),
			"min_amount": schema.StringAttribute{
				Optional: true,
				Description: "Smallest change worth an alert, in the alert's currency, in usage_unit for a condition on `usage`, or in " +
					"percentage points for one on `grossMargin`, as a decimal string above 0 (\"50\"), so a large percentage of a small cost stays quiet. " +
					"Unset, every change counts. Only a condition that compares and has a threshold in percent takes one.",
				Validators: []validator.String{
					validators.PositiveDecimal(),
				},
			},
			"connection_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Connections whose cost the alert watches (prv_...). Unset watches every connection of the workspace.",
				Validators: []validator.Set{
					// An empty set reads back as every connection, an unset attribute.
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(validators.TokenPrefix(connectionIDPrefix)),
				},
			},
			"filter": schema.StringAttribute{
				Optional: true,
				Description: "Cost filter narrowing what the alert watches, as CQL text, such as " +
					"`costs.service = 'Amazon Elastic Compute Cloud'`, or as its JSON document (build it with jsonencode). The API " +
					"stores and returns the JSON document; the configured text is kept while it means the filter " +
					"the API stores.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"saved_filter_id": schema.StringAttribute{
				Optional: true,
				Description: "Saved filter of the alert's workspace (flt_...), measured on top of `filter`. It stays a live " +
					"reference: editing the saved filter changes what the alert measures.",
				Validators: []validator.String{
					validators.TokenPrefix("flt_"),
				},
			},
			"channel_ids": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Notification channels the alert tells (app_...). Unset tells none.",
				Validators: []validator.Set{
					// An empty set reads back as no channels, an unset attribute.
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(validators.TokenPrefix(channelIDPrefix)),
				},
			},
			"evaluation_interval_minutes": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(costAlertDefaultFrequency),
				Description: "How often the alert is evaluated, 15 to 1440 minutes. Defaults to 60.",
				Validators: []validator.Int64{
					int64validator.Between(15, 1440),
				},
			},
			"is_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the alert is evaluated. Defaults to true, and false pauses it.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"condition": costAlertConditionSchema(),
			"group_by":  costAlertGroupBySchema(),
			"unit_cost": costAlertUnitCostSchema(),
			"severity": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(string(costnative.CostAlertSeverityWarning)),
				Description: "`info`, `warning` or `critical`, which messages and webhooks carry. Defaults to `warning`.",
				Validators: []validator.String{oneOf(
					costnative.CostAlertSeverityInfo, costnative.CostAlertSeverityWarning, costnative.CostAlertSeverityCritical,
				)},
			},
			"include_unsettled_days": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether the alert also checks yesterday and today while their cost still arrives, so a rise is " +
					"told once the day so far passes the threshold. Defaults to false. Taken by `anomaly` and by a condition on " +
					"`cost` whose direction is `increases` and that has no second filter.",
			},
			"notify_on_recovery": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether the alert's channels are also told when a firing is over, with how long it lasted and how " +
					"far it went, at most once a day for the alert or each of its groups. Defaults to false.",
			},
			"message_note": schema.StringAttribute{
				Optional: true,
				Description: "A note the alert adds to its messages, one line of up to 300 characters. Everyone who reads its " +
					"channels sees it.",
				Validators: []validator.String{
					messageNoteValidator{},
				},
			},
			"notify_user_id": schema.StringAttribute{
				Optional: true,
				Description: "The member the alert's messages are for (usr_...), who must be able to view the workspace. They are " +
					"mentioned where Costnative's Slack app posts and they linked their Slack account, and named elsewhere.",
				Validators: []validator.String{
					validators.TokenPrefix("usr_"),
				},
			},
			"consecutive_days": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(1),
				Description: "On how many days in a row, 1 to 6, the measure has to be over the threshold before the alert " +
					"fires. Each day of cost counts once, however often it is measured, and a day that could not be measured is skipped. Defaults to 1. " +
					"An `anomaly` alert takes only 1.",
				Validators: []validator.Int64{int64validator.Between(1, 6)},
			},
			"min_spend": schema.StringAttribute{
				Optional: true,
				Description: "Smallest cost worth an alert, in the alert's currency, as a decimal string above 0 (\"1000\"). The " +
					"larger of the two costs compared has to reach it, for a group_by each group's own. Unset, every cost " +
					"counts. Only a condition on `cost` that compares and has a threshold in percent takes one.",
				Validators: []validator.String{
					validators.PositiveDecimal(),
				},
			},
			"new_value_days": schema.Int64Attribute{
				Optional: true,
				Description: "After how many days without cost, 7 to 90, a value of an `anomaly` alert's grouping is told as new, such as a new account " +
					"or API key, once its day reaches the threshold. Unset tells no value as new. Refused on every other type.",
				Validators: []validator.Int64{int64validator.Between(7, 90)},
			},
			"blocks": costAlertBlocksSchema(),
			"cost_basis": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.String{alertCostBasis{}},
				Description: "The cost the alert measures: `billed`, `effective`, `list` or `contracted`. Unset measures `effective` " +
					"cost. Refused on `tagCoverage`, `anomaly` and a condition on `commitmentCoverage` or `usage`, which measure no cost.",
				Validators: []validator.String{oneOf(costBases...)},
			},
		},
	}
}

// ValidateConfig refuses at plan what the API would refuse at apply: a cost alert without its
// condition, a condition on another kind, a threshold in a unit the alert does not take, a usage unit
// missing or on another measure, an anomaly
// alert without its grouping, a grouping on a tag coverage alert, an alert that divides by a business
// metric without one, and a unit cost on an alert that divides by none.
func (r *CostAlertResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config CostAlertResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.Type.IsUnknown() || config.Condition.IsUnknown() {
		return
	}
	isCost := config.Type.ValueString() == string(costnative.CostAlertTypeCost)
	switch {
	case isCost && config.Condition.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("condition"), "Missing condition",
			"A cost alert of type cost needs a condition.")
	case !isCost && !config.Condition.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("condition"), "Condition on another type",
			"Only a cost alert of type cost takes a condition.")
	}
	validateCostAlertThreshold(config.Type, config.Condition, config.Threshold, &resp.Diagnostics)
	validateCostAlertUsageUnit(config.Condition, &resp.Diagnostics)
	isAnomaly := config.Type.ValueString() == string(costnative.CostAlertTypeAnomaly)
	grouped := len(config.GroupBy.Elements()) > 0
	switch {
	case isAnomaly && !grouped && !config.GroupBy.IsUnknown():
		resp.Diagnostics.AddAttributeError(path.Root("group_by"), "Missing grouping",
			"A cost alert of type anomaly needs group_by, the grouping whose values it scores.")
	case !isCost && !isAnomaly && grouped:
		resp.Diagnostics.AddAttributeError(path.Root("group_by"), "Grouping on another type",
			"Only a cost alert of type cost or anomaly is evaluated per group.")
	}

	divides := dividesByMetric(config.Type, config.Condition)
	switch {
	case divides.ValueBool() && config.UnitCost.IsNull():
		resp.Diagnostics.AddAttributeError(path.Root("unit_cost"), "Missing unit cost",
			"A cost alert whose condition has measure unitCost or grossMargin needs unit_cost, which names the business "+
				"metric it divides by.")
	case !divides.IsUnknown() && !divides.ValueBool() && !config.UnitCost.IsNull() && !config.UnitCost.IsUnknown():
		resp.Diagnostics.AddAttributeError(path.Root("unit_cost"), "Unit cost on another alert",
			"Only a cost alert whose condition has measure unitCost or grossMargin takes unit_cost.")
	}
	if labels, ok := config.UnitCost.Attributes()["label_filter"].(types.List); ok {
		validateUnitCostLabelFilter(ctx, labels, path.Root("unit_cost").AtName("label_filter"), &resp.Diagnostics)
	}
	if !config.GroupBy.IsUnknown() {
		validateCostReportGrouping(ctx, config.GroupBy, path.Root("group_by"), &resp.Diagnostics)
	}
	validateCostAlertBlocks(ctx, config.Blocks, &resp.Diagnostics)
	validateCostAlertOptions(config, &resp.Diagnostics)
}

func (r *CostAlertResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CostAlertResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.CreateCostAlertRequest{
		WorkspaceID:               workspaceID,
		Name:                      plan.Name.ValueString(),
		Type:                      costnative.CostAlertType(plan.Type.ValueString()),
		Threshold:                 thresholdFromPlan(ctx, plan.Threshold, &resp.Diagnostics),
		MinAmount:                 knownDecimal(plan.MinAmount),
		MinSpend:                  knownDecimal(plan.MinSpend),
		ConnectionIDs:             knownStrings(ctx, plan.ConnectionIDs, &resp.Diagnostics),
		Filter:                    knownString(plan.Filter),
		SavedFilterID:             knownString(plan.SavedFilterID),
		CostBasis:                 knownAs[costnative.CostBasis](plan.CostBasis),
		ChannelIDs:                knownStrings(ctx, plan.ChannelIDs, &resp.Diagnostics),
		EvaluationIntervalMinutes: knownInt(plan.EvaluationIntervalMinutes),
		IsEnabled:                 knownBool(plan.IsEnabled),
		Condition:                 conditionFromPlan(ctx, plan.Condition, &resp.Diagnostics),
		GroupBy:                   plannedGrouping(ctx, plan.GroupBy, &resp.Diagnostics),
		UnitCost:                  unitCostFromPlan(ctx, plan.UnitCost, &resp.Diagnostics),
		Severity:                  knownAs[costnative.CostAlertSeverity](plan.Severity),
		Blocks:                    costAlertBlocksInput(ctx, plan.Blocks, &resp.Diagnostics),
		IncludeUnsettledDays:      knownBool(plan.IncludeUnsettledDays),
		NotifyOnRecovery:          knownBool(plan.NotifyOnRecovery),
		ConsecutiveDays:           knownInt(plan.ConsecutiveDays),
		NewValueDays:              knownInt(plan.NewValueDays),
		MessageNote:               knownString(plan.MessageNote),
		NotifyUserID:              knownString(plan.NotifyUserID),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	alert, err := r.client.CreateCostAlert(ctx, input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create cost alert", err)
		return
	}

	kept, diags := mapCostAlertToModel(ctx, r.client, filterMemory{written: true}, alert, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, alert.ID, alert.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, alert.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CostAlertResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CostAlertResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	alert, err := r.client.GetCostAlert(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read cost alert", err)
		return
	}

	kept, diags := mapCostAlertToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, alert, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, alert.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CostAlertResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state CostAlertResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	input := costAlertChanges(ctx, plan, state, &resp.Diagnostics)
	record := getFilterRecord(ctx, req.Private, &resp.Diagnostics)
	condition := ifMatch(ctx, req.Private, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var alert *costnative.CostAlert
	var err error
	written := !reflect.ValueOf(input).IsZero()
	if written {
		// The update sends only what changed, so a retry over an unchanged alert writes what the
		// first attempt would have.
		err = retryWhenUnchanged(condition, func(condition costnative.RequestOption) error {
			var err error
			alert, err = r.client.UpdateCostAlert(ctx, id, input, condition)
			return err
		}, func() (string, bool, error) {
			return r.readUnchanged(ctx, id, state, record, &resp.Diagnostics)
		})
		if changedOutsideTerraform(err, &resp.Diagnostics, "Cost alert", false) {
			return
		}
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to update cost alert", err)
			return
		}
	} else if alert, err = r.client.GetCostAlert(ctx, id); err != nil {
		// Only the scale of a decimal changed: nothing to send, so the alert is read back instead.
		apidiag.AddError(&resp.Diagnostics, "Failed to read cost alert", err)
		return
	}

	kept, diags := mapCostAlertToModel(ctx, r.client, filterMemory{record: record, written: written}, alert, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, alert.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

// costAlertChanges is what an update sends: each argument that changed, one that left the
// configuration as null, which clears it.
func costAlertChanges(ctx context.Context, plan, state CostAlertResourceModel, diags *diag.Diagnostics) costnative.UpdateCostAlertRequest {
	input := costnative.UpdateCostAlertRequest{
		Name:                 changed(plan.Name, state.Name, knownString(plan.Name)),
		Type:                 changed(plan.Type, state.Type, knownAs[costnative.CostAlertType](plan.Type)),
		Severity:             changed(plan.Severity, state.Severity, knownAs[costnative.CostAlertSeverity](plan.Severity)),
		IsEnabled:            changed(plan.IsEnabled, state.IsEnabled, knownBool(plan.IsEnabled)),
		IncludeUnsettledDays: changed(plan.IncludeUnsettledDays, state.IncludeUnsettledDays, knownBool(plan.IncludeUnsettledDays)),
		NotifyOnRecovery:     changed(plan.NotifyOnRecovery, state.NotifyOnRecovery, knownBool(plan.NotifyOnRecovery)),
		ConsecutiveDays:      changed(plan.ConsecutiveDays, state.ConsecutiveDays, knownInt(plan.ConsecutiveDays)),
		EvaluationIntervalMinutes: changed(plan.EvaluationIntervalMinutes, state.EvaluationIntervalMinutes,
			knownInt(plan.EvaluationIntervalMinutes)),
	}
	// The API takes another kind only with its threshold beside it.
	if input.Type != nil || !sameThreshold(ctx, plan.Threshold, state.Threshold, diags) {
		input.Threshold = costnative.Ptr(thresholdFromPlan(ctx, plan.Threshold, diags))
	}
	if !sameDecimal(plan.MinAmount, state.MinAmount) {
		input.MinAmount = orNull(knownDecimal(plan.MinAmount))
	}
	if !sameDecimal(plan.MinSpend, state.MinSpend) {
		input.MinSpend = orNull(knownDecimal(plan.MinSpend))
	}
	if !plan.ConnectionIDs.Equal(state.ConnectionIDs) {
		input.ConnectionIDs = orNull(knownStrings(ctx, plan.ConnectionIDs, diags))
	}
	if !plan.ChannelIDs.Equal(state.ChannelIDs) {
		input.ChannelIDs = orEmpty(knownStrings(ctx, plan.ChannelIDs, diags))
	}
	if !plan.Filter.Equal(state.Filter) {
		input.Filter = orNull(knownString(plan.Filter))
	}
	if !plan.SavedFilterID.Equal(state.SavedFilterID) {
		input.SavedFilterID = orNull(knownString(plan.SavedFilterID))
	}
	if !plan.NewValueDays.Equal(state.NewValueDays) {
		input.NewValueDays = orNull(knownInt(plan.NewValueDays))
	}
	if !plan.MessageNote.Equal(state.MessageNote) {
		input.MessageNote = orNull(knownString(plan.MessageNote))
	}
	if !plan.NotifyUserID.Equal(state.NotifyUserID) {
		input.NotifyUserID = orNull(knownString(plan.NotifyUserID))
	}
	if !plan.GroupBy.Equal(state.GroupBy) {
		input.GroupBy = plannedGrouping(ctx, plan.GroupBy, diags)
	}
	if !plan.CostBasis.Equal(state.CostBasis) {
		input.CostBasis = orNull(knownAs[costnative.CostBasis](plan.CostBasis))
	}
	if !plan.Condition.Equal(state.Condition) {
		input.Condition = orNull(conditionChange(ctx, plan.Condition, diags))
	}
	// Configured blocks are sent on every update, so a change of kind that would strip a changes
	// block is refused rather than applied without it.
	if !plan.Blocks.IsNull() || !state.Blocks.IsNull() {
		input.Blocks = orEmpty(costAlertBlocksInput(ctx, plan.Blocks, diags))
	}
	if !plan.UnitCost.Equal(state.UnitCost) {
		input.UnitCost = orNull(unitCostChange(ctx, plan.UnitCost, diags))
	}
	return input
}

// errCostAlertNotCompared is the reread's error when the alert read again cannot be put beside
// Terraform's state; the diagnostics added with it say why.
var errCostAlertNotCompared = errors.New("the cost alert read again could not be compared with Terraform's state")

// readUnchanged reads the alert again for retryWhenUnchanged: its version, and whether it reads as
// before does. What Costnative writes each time it evaluates the alert is in no attribute.
func (r *CostAlertResource) readUnchanged(
	ctx context.Context, id string, before CostAlertResourceModel, record filterRecord, diags *diag.Diagnostics,
) (string, bool, error) {
	alert, err := r.client.GetCostAlert(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	if _, d := mapCostAlertToModel(ctx, r.client, filterMemory{record: record}, alert, &read); d.HasError() {
		diags.Append(d...)
		return "", false, errCostAlertNotCompared
	}
	return alert.ETag, sameAttributes(read, before), nil
}

func (r *CostAlertResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CostAlertResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteCostAlert(ctx, id, condition)
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state, getFilterRecord(ctx, req.Private, &resp.Diagnostics), &resp.Diagnostics)
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Cost alert", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete cost alert", err)
	}
}

func (r *CostAlertResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, costAlertIDPrefix)
}

// mapCostAlertToModel writes the stored alert into the model. The API returns the filter as its JSON
// document, so a configured filter that means the stored one is kept as written.
func mapCostAlertToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, a *costnative.CostAlert, model *CostAlertResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}
	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, a.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the cost alert filter", err)
		return kept, diags
	}

	model.ID = types.StringValue(a.ID)
	model.WorkspaceID = types.StringValue(a.WorkspaceID)
	model.Name = sameTrimmed(model.Name, a.Name)
	model.Type = types.StringValue(string(a.Type))
	model.Threshold = thresholdToModel(model.Threshold, a.Threshold)
	model.MinAmount = keepOptionalDecimal(model.MinAmount, a.MinAmount)
	model.MinSpend = keepOptionalDecimal(model.MinSpend, a.MinSpend)
	model.ConnectionIDs = setOfStrings(a.ConnectionIDs)
	model.Filter = filter
	model.SavedFilterID = optionalString(a.SavedFilterID)
	model.ChannelIDs = setOfStrings(a.ChannelIDs)
	model.EvaluationIntervalMinutes = types.Int64Value(int64(a.EvaluationIntervalMinutes))
	model.IsEnabled = types.BoolValue(a.IsEnabled)
	model.CreatedAt = timeText(a.CreatedAt)
	model.IncludeUnsettledDays = types.BoolValue(a.IncludeUnsettledDays)
	model.NotifyOnRecovery = types.BoolValue(a.NotifyOnRecovery)
	model.MessageNote = sameOptionalTrimmed(model.MessageNote, a.MessageNote)
	model.NotifyUserID = optionalString(a.NotifyUserID)
	model.ConsecutiveDays = types.Int64Value(int64(a.ConsecutiveDays))
	model.NewValueDays = optionalInt(a.NewValueDays)
	model.Severity = types.StringValue(string(a.Severity))
	model.CostBasis = optionalString(a.CostBasis)
	model.Blocks = costAlertBlocksList(ctx, model.Blocks, a.Blocks, &diags)

	condition, d := conditionToModel(ctx, client, memory, kept, model.Condition, a.Condition)
	diags.Append(d...)
	model.Condition = condition
	model.GroupBy = groupingList(a.GroupBy)
	model.UnitCost = unitCostToModel(ctx, model.UnitCost, a.UnitCost)
	return kept, diags
}

// keepOptionalDecimal is keepDecimal for an amount the API may hold none of.
func keepOptionalDecimal(prior types.String, api *costnative.Decimal) types.String {
	if api == nil {
		return types.StringNull()
	}
	return keepDecimal(prior, *api)
}
