package resources

import (
	"context"
	"fmt"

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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &ReportScheduleResource{}
	_ resource.ResourceWithModifyPlan     = &ReportScheduleResource{}
	_ resource.ResourceWithImportState    = &ReportScheduleResource{}
	_ resource.ResourceWithValidateConfig = &ReportScheduleResource{}
)

var reportScheduleTypes = []costnative.ReportScheduleFrequency{
	costnative.ReportScheduleFrequencyDaily, costnative.ReportScheduleFrequencyWeekdays, costnative.ReportScheduleFrequencyWeekly, costnative.ReportScheduleFrequencyMonthly,
	costnative.ReportScheduleFrequencyOnDemand,
}

// reportScheduleDefaultHour is the delivery hour the API fills in.
const reportScheduleDefaultHour = 9

// ReportScheduleResource is a cost report or a dashboard sent on a schedule.
type ReportScheduleResource struct {
	managed
}

type ReportScheduleResourceModel struct {
	ID           types.String `tfsdk:"id"`
	WorkspaceID  types.String `tfsdk:"workspace_id"`
	CostReportID types.String `tfsdk:"cost_report_id"`
	DashboardID  types.String `tfsdk:"dashboard_id"`
	Name         types.String `tfsdk:"name"`
	Frequency    types.String `tfsdk:"frequency"`
	DeliveryHour types.Int64  `tfsdk:"delivery_hour"`
	TimeZone     types.String `tfsdk:"time_zone"`
	DayOfWeek    types.String `tfsdk:"day_of_week"`
	DayOfMonth   types.Int64  `tfsdk:"day_of_month"`
	WeekOfMonth  types.String `tfsdk:"week_of_month"`
	ChannelIDs   types.Set    `tfsdk:"channel_ids"`
	Blocks       types.List   `tfsdk:"blocks"`
	IsEnabled    types.Bool   `tfsdk:"is_enabled"`
	CreatedAt    types.String `tfsdk:"created_at"`
}

func NewReportScheduleResource() resource.Resource {
	return &ReportScheduleResource{managed{name: "report_schedule", restrictable: true, needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageReportSchedules},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewReportSchedules},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageReportSchedules, costnative.APITokenCapabilityViewReportSchedules},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageReportSchedules, costnative.APITokenCapabilityViewReportSchedules},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityViewSavingsFindings, Sent: sentWithSavingsBlock}},
	}}}
}

func (r *ReportScheduleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a report schedule: a saved cost report sent on a schedule to email, Slack or Teams channels, or a " +
			"dashboard sent with each widget's figure and a link to it. " +
			r.needs.sentence() + " Creating one for a dashboard that shows a savings view, or changing its channels, needs " +
			"`viewSavingsFindings` too, which the API checks.",
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Report schedule ID (crs_...)."),
			"workspace_id": workspaceIDAttribute(),
			"cost_report_id": schema.StringAttribute{
				Optional: true,
				Description: "The cost report to send. Exactly one of it and `dashboard_id` is set. Another report replaces the " +
					"schedule.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					validators.TokenPrefix("crp_"),
					stringvalidator.ExactlyOneOf(path.MatchRoot("dashboard_id")),
				},
			},
			"dashboard_id": schema.StringAttribute{
				Optional: true,
				Description: "The dashboard to send. A restricted dashboard needs the `manage` permission on it. Another dashboard " +
					"replaces the schedule.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{validators.TokenPrefix("dsh_")},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the report schedule, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"frequency": schema.StringAttribute{
				Required: true,
				Description: "How often it is sent: `daily`, `weekdays` (Monday to Friday), `weekly`, `monthly`, or `onDemand` for " +
					"only when someone asks.",
				Validators: []validator.String{oneOf(reportScheduleTypes...)},
			},
			"delivery_hour": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(reportScheduleDefaultHour),
				Description: fmt.Sprintf("The hour, 0 to 23, it is sent at in `time_zone`. Defaults to %d.", reportScheduleDefaultHour),
				Validators:  []validator.Int64{int64validator.Between(0, 23)},
			},
			"time_zone": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "The IANA time zone the schedule runs in, such as `Europe/Berlin`. Without it, the schedule is created " +
					"in the workspace's time zone and keeps it.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:    []validator.String{validators.TimeZone()},
			},
			"day_of_week": schema.StringAttribute{
				Optional: true,
				Description: "The weekday a `weekly` schedule is sent on, Monday without it, or a `monthly` one together with " +
					"`week_of_month`: one of " + spelled(scheduleWeekdays) + ".",
				Validators: []validator.String{oneOf(scheduleWeekdays...)},
			},
			"day_of_month": schema.Int64Attribute{
				Optional: true,
				Description: "The day of the month, 1 to 28, a `monthly` schedule is sent on. Without it and `week_of_month`, it is " +
					"the first.",
				Validators: []validator.Int64{int64validator.Between(1, 28)},
			},
			"week_of_month": schema.StringAttribute{
				Optional: true,
				Description: "The week of the month a `monthly` schedule is sent in, on `day_of_week` and without `day_of_month`: one " +
					"of " + spelled(scheduleWeeksOfMonth) + ".",
				Validators: []validator.String{oneOf(scheduleWeeksOfMonth...)},
			},
			"channel_ids": schema.SetAttribute{
				Required:    true,
				ElementType: types.StringType,
				Description: "The email, Slack or Teams notification channels it is sent to, at least one.",
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
					setvalidator.ValueStringsAre(validators.TokenPrefix(channelIDPrefix)),
				},
			},
			"blocks": scheduleBlocksSchema(),
			"is_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(true),
				Description: "Whether the schedule is on. `false` pauses it without deleting it. Defaults to `true`.",
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses at plan the days and blocks the API refuses at apply.
func (r *ReportScheduleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config ReportScheduleResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateScheduleDays(config, &resp.Diagnostics)
	if !config.DashboardID.IsNull() && !config.Blocks.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("blocks"), "Invalid blocks",
			"Only a cost report's schedule takes blocks. A dashboard is sent with each widget's figure.")
		return
	}
	validateScheduleBlocks(ctx, config.Blocks, &resp.Diagnostics)
}

func (r *ReportScheduleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ReportScheduleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	body := costnative.CreateReportScheduleRequest{
		WorkspaceID:  workspaceID,
		CostReportID: knownString(plan.CostReportID),
		DashboardID:  knownString(plan.DashboardID),
		Name:         plan.Name.ValueString(),
		Frequency:    costnative.ReportScheduleFrequency(plan.Frequency.ValueString()),
		DeliveryHour: knownInt(plan.DeliveryHour),
		TimeZone:     knownString(plan.TimeZone),
		DayOfWeek:    knownAs[costnative.DayOfWeek](plan.DayOfWeek),
		DayOfMonth:   knownInt(plan.DayOfMonth),
		WeekOfMonth:  knownAs[costnative.WeekOfMonth](plan.WeekOfMonth),
		Blocks:       scheduleBlocksInput(ctx, plan.Blocks, &resp.Diagnostics),
		IsEnabled:    knownBool(plan.IsEnabled),
	}
	resp.Diagnostics.Append(plan.ChannelIDs.ElementsAs(ctx, &body.ChannelIDs, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	schedule, err := r.client.CreateReportSchedule(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create report schedule", err)
		return
	}

	if diags := mapReportScheduleToModel(ctx, schedule, &plan); diags.HasError() {
		createdButUnmapped(ctx, resp, schedule.ID, schedule.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, schedule.ETag)...)
}

func (r *ReportScheduleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ReportScheduleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	schedule, err := r.client.GetReportSchedule(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read report schedule", err)
		return
	}

	resp.Diagnostics.Append(mapReportScheduleToModel(ctx, schedule, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, schedule.ETag)...)
}

func (r *ReportScheduleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ReportScheduleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateReportScheduleRequest{
		Name:         changed(plan.Name, state.Name, knownString(plan.Name)),
		Frequency:    changed(plan.Frequency, state.Frequency, knownAs[costnative.ReportScheduleFrequency](plan.Frequency)),
		DeliveryHour: changed(plan.DeliveryHour, state.DeliveryHour, knownInt(plan.DeliveryHour)),
		TimeZone:     changed(plan.TimeZone, state.TimeZone, knownString(plan.TimeZone)),
		ChannelIDs:   changed(plan.ChannelIDs, state.ChannelIDs, knownStrings(ctx, plan.ChannelIDs, &resp.Diagnostics)),
		IsEnabled:    changed(plan.IsEnabled, state.IsEnabled, knownBool(plan.IsEnabled)),
	}
	if !plan.DayOfWeek.Equal(state.DayOfWeek) || !plan.DayOfMonth.Equal(state.DayOfMonth) || !plan.WeekOfMonth.Equal(state.WeekOfMonth) {
		weekday, day, week := plannedScheduleDays(plan)
		body.DayOfWeek, body.DayOfMonth, body.WeekOfMonth = whereSet(weekday), whereSet(day), whereSet(week)
	}
	// A block naming a savings view is refused to a token that may not view savings findings, so blocks
	// that stay the same are not sent.
	if !plan.Blocks.Equal(state.Blocks) {
		body.Blocks = orEmpty(scheduleBlocksInput(ctx, plan.Blocks, &resp.Diagnostics))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	var schedule *costnative.ReportSchedule
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		var err error
		schedule, err = r.client.UpdateReportSchedule(ctx, id, body, condition)
		return err
	}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state, &resp.Diagnostics) })
	if changedOutsideTerraform(err, &resp.Diagnostics, "Report schedule", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update report schedule", err)
		return
	}

	resp.Diagnostics.Append(mapReportScheduleToModel(ctx, schedule, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, schedule.ETag)...)
}

func (r *ReportScheduleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ReportScheduleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteReportSchedule(ctx, id, condition)
	}, func() (string, bool, error) { return r.readUnchanged(ctx, id, state, &resp.Diagnostics) })
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Report schedule", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete report schedule", err)
	}
}

// readUnchanged reads the schedule again for retryWhenUnchanged: its version, and whether it reads as
// before does in everything Terraform manages. Each delivery moves the version without changing any of
// it, so a plan applied after one meets a version it never read.
func (r *ReportScheduleResource) readUnchanged(
	ctx context.Context, id string, before ReportScheduleResourceModel, diags *diag.Diagnostics,
) (string, bool, error) {
	schedule, err := r.client.GetReportSchedule(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	if d := mapReportScheduleToModel(ctx, schedule, &read); d.HasError() {
		diags.Append(d...)
		return "", false, errNotCompared
	}
	return schedule.ETag, sameAttributes(read, before), nil
}

func (r *ReportScheduleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "crs_")
}

// plannedScheduleDays is the days an update sends when they change. The API keeps a day an update
// leaves out, so removing one sends the day it fills in on a create: Monday on a weekly schedule and
// the first on a monthly one.
func plannedScheduleDays(plan ReportScheduleResourceModel) (*costnative.DayOfWeek, *int, *costnative.WeekOfMonth) {
	weekday, day, week := knownAs[costnative.DayOfWeek](plan.DayOfWeek), knownInt(plan.DayOfMonth), knownAs[costnative.WeekOfMonth](plan.WeekOfMonth)
	switch costnative.ReportScheduleFrequency(plan.Frequency.ValueString()) {
	case costnative.ReportScheduleFrequencyWeekly:
		if weekday == nil {
			weekday = costnative.Ptr(costnative.DayOfWeekMonday)
		}
	case costnative.ReportScheduleFrequencyMonthly:
		if day == nil && week == nil {
			day = costnative.Ptr(1)
		}
	}
	return weekday, day, week
}

func mapReportScheduleToModel(ctx context.Context, schedule *costnative.ReportSchedule, model *ReportScheduleResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(schedule.ID)
	model.WorkspaceID = types.StringValue(schedule.WorkspaceID)
	model.CostReportID = optionalString(schedule.CostReportID)
	model.DashboardID = optionalString(schedule.DashboardID)
	model.Name = sameTrimmed(model.Name, schedule.Name)
	model.Frequency = types.StringValue(string(schedule.Frequency))
	model.DeliveryHour = types.Int64Value(int64(schedule.DeliveryHour))
	model.TimeZone = sameTimeZone(model.TimeZone, schedule.TimeZone)
	model.ChannelIDs = setOfStrings(schedule.ChannelIDs)
	model.IsEnabled = types.BoolValue(schedule.IsEnabled)
	model.CreatedAt = timeText(schedule.CreatedAt)

	// A day the configuration leaves out stays out where the API answers the one it fills in.
	weekday, day := optionalString(schedule.DayOfWeek), optionalInt(schedule.DayOfMonth)
	if model.DayOfWeek.IsNull() && schedule.Frequency == costnative.ReportScheduleFrequencyWeekly &&
		weekday.ValueString() == string(costnative.DayOfWeekMonday) {
		weekday = types.StringNull()
	}
	if model.DayOfMonth.IsNull() && day.ValueInt64() == 1 {
		day = types.Int64Null()
	}
	model.DayOfWeek, model.DayOfMonth, model.WeekOfMonth = weekday, day, optionalString(schedule.WeekOfMonth)

	model.Blocks = scheduleBlocksList(ctx, model.Blocks, schedule.Blocks, &diags)
	return diags
}
