package resources

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &BusinessMetricResource{}
	_ resource.ResourceWithConfigure      = &BusinessMetricResource{}
	_ resource.ResourceWithModifyPlan     = &BusinessMetricResource{}
	_ resource.ResourceWithImportState    = &BusinessMetricResource{}
	_ resource.ResourceWithValidateConfig = &BusinessMetricResource{}
)

var (
	businessMetricRollUps = []costnative.MetricRollUp{
		costnative.MetricRollUpSum, costnative.MetricRollUpAverage, costnative.MetricRollUpMaximum,
		costnative.MetricRollUpMinimum, costnative.MetricRollUpLast,
	}
	businessMetricGapFills = []costnative.MetricGapFill{
		costnative.MetricGapFillNone, costnative.MetricGapFillZero, costnative.MetricGapFillCarryForward,
	}
	businessMetricGranularities = []costnative.MetricGranularity{
		costnative.MetricGranularityDay, costnative.MetricGranularityHour,
	}
)

// businessMetricIDPrefix is what the ID of a business metric starts with.
const businessMetricIDPrefix = "bmt_"

type BusinessMetricResource struct {
	managed
}

type BusinessMetricResourceModel struct {
	ID           types.String `tfsdk:"id"`
	WorkspaceID  types.String `tfsdk:"workspace_id"`
	Name         types.String `tfsdk:"name"`
	Unit         types.String `tfsdk:"unit"`
	LabelColumns types.Set    `tfsdk:"label_columns"`
	RollUp       types.String `tfsdk:"roll_up"`
	GapFill      types.String `tfsdk:"gap_fill"`
	Granularity  types.String `tfsdk:"granularity"`
	CreatedAt    types.String `tfsdk:"created_at"`
}

func NewBusinessMetricResource() resource.Resource {
	return &BusinessMetricResource{managed{name: "business_metric", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
	}}}
}

func (r *BusinessMetricResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative business metric: a business quantity, such as customers or transactions, " +
			"whose values, by the day or by the UTC hour, a cost report divides its cost by. Its values are imported by CSV in the " +
			"console or through the API, not managed here. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Business metric ID (bmt_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Metric name, not blank.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, 200),
					notBlankValidator{},
				},
			},
			"unit": schema.StringAttribute{
				Required:    true,
				Description: "What one unit counts, in the singular, such as customer or transaction. Not blank.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, 50),
					notBlankValidator{},
				},
			},
			"label_columns": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: fmt.Sprintf("Up to %d columns each value is labeled by, such as customer or region. Each is "+
					"named, at most %d characters, does not start like a spreadsheet formula (=, +, - or @, unless it "+
					"is a number), is not date or amount in any case, nor hour for a metric by the hour, and differs "+
					"from the others ignoring case. "+
					"Every stored value is keyed by them, so changing them replaces the metric and its values.",
					businessMetricMaxLabelColumns, businessMetricMaxLabelLength),
				Validators: []validator.Set{
					// None reads back as an unset attribute.
					setvalidator.SizeBetween(1, businessMetricMaxLabelColumns),
					labelColumnsValidator{},
				},
				PlanModifiers: []planmodifier.Set{
					setplanmodifier.RequiresReplace(),
				},
			},
			"roll_up": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.MetricRollUpSum)),
				Description: "How the metric's days add up to a report's week, month or quarter: `sum` for a volume such " +
					"as transactions, `average` or `last` for a count such as active users, or `maximum` or `minimum`. " +
					"Defaults to `sum`.",
				Validators: []validator.String{
					oneOf(businessMetricRollUps...),
				},
			},
			"gap_fill": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.MetricGapFillNone)),
				Description: "What the metric reads on a day it has no value for: `none`, `zero`, or `carryForward`, the " +
					"latest earlier value up to 92 days back, which needs a roll_up other than sum. Defaults to `none`.",
				Validators: []validator.String{
					oneOf(businessMetricGapFills...),
				},
			},
			"granularity": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.MetricGranularityDay)),
				Description: "The period each value covers: `day`, or `hour` for a value a UTC hour, which a report by the " +
					"hour divides its cost by and roll_up makes the day from. Defaults to `day`. Every stored value is " +
					"keyed by it, so changing it replaces the metric and its values.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:    []validator.String{oneOf(businessMetricGranularities...)},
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

func (r *BusinessMetricResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BusinessMetricResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	columns := knownStrings(ctx, plan.LabelColumns, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	metric, err := r.client.CreateBusinessMetric(ctx, costnative.CreateBusinessMetricRequest{
		WorkspaceID:  workspaceID,
		Name:         plan.Name.ValueString(),
		Unit:         plan.Unit.ValueString(),
		LabelColumns: columns,
		RollUp:       knownAs[costnative.MetricRollUp](plan.RollUp),
		GapFill:      knownAs[costnative.MetricGapFill](plan.GapFill),
		Granularity:  knownAs[costnative.MetricGranularity](plan.Granularity),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create business metric", err)
		return
	}

	mapBusinessMetricToModel(metric, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, metric.ETag)...)
}

func (r *BusinessMetricResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BusinessMetricResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	metric, err := r.client.GetBusinessMetric(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read business metric", err)
		return
	}

	mapBusinessMetricToModel(metric, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, metric.ETag)...)
}

func (r *BusinessMetricResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state BusinessMetricResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	metric, err := r.client.UpdateBusinessMetric(ctx, state.ID.ValueString(), costnative.UpdateBusinessMetricRequest{
		Name:    changed(plan.Name, state.Name, knownString(plan.Name)),
		Unit:    changed(plan.Unit, state.Unit, knownString(plan.Unit)),
		RollUp:  changed(plan.RollUp, state.RollUp, knownAs[costnative.MetricRollUp](plan.RollUp)),
		GapFill: changed(plan.GapFill, state.GapFill, knownAs[costnative.MetricGapFill](plan.GapFill)),
	}, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Business metric", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update business metric", err)
		return
	}

	mapBusinessMetricToModel(metric, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, metric.ETag)...)
}

func (r *BusinessMetricResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BusinessMetricResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteBusinessMetric(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Business metric", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete business metric", err)
	}
}

// ValidateConfig refuses at plan what the API refuses at apply: carrying a value forward into a sum,
// since a value carried onto each missing day and then summed counts it once a day, and a label column
// taking the name of the hour column an hourly metric's values carry.
func (r *BusinessMetricResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config BusinessMetricResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if config.Granularity.ValueString() == string(costnative.MetricGranularityHour) {
		for _, element := range config.LabelColumns.Elements() {
			column, ok := element.(types.String)
			if ok && ignoringCase(strings.TrimSpace(column.ValueString())) == ignoringCase(businessMetricHourColumn) {
				resp.Diagnostics.AddAttributeError(path.Root("label_columns").AtSetValue(element), invalidLabelColumn,
					fmt.Sprintf("label_columns: %q is reserved, because every value import of a metric by the hour carries an hour column.",
						column.ValueString()))
			}
		}
	}
	if config.RollUp.IsUnknown() || config.GapFill.ValueString() != string(costnative.MetricGapFillCarryForward) {
		return
	}
	if config.RollUp.IsNull() || config.RollUp.ValueString() == string(costnative.MetricRollUpSum) {
		resp.Diagnostics.AddAttributeError(path.Root("gap_fill"), "Invalid gap_fill",
			"Carrying a value forward with sum counts it once a day; set roll_up to average, maximum, minimum or last, "+
				"or fill with zero.")
	}
}

func (r *BusinessMetricResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, businessMetricIDPrefix)
}

func mapBusinessMetricToModel(m *costnative.BusinessMetric, model *BusinessMetricResourceModel) {
	model.ID = types.StringValue(m.ID)
	model.WorkspaceID = types.StringValue(m.WorkspaceID)
	model.Name = sameTrimmed(model.Name, m.Name)
	model.Unit = sameTrimmed(model.Unit, m.Unit)
	model.CreatedAt = timeText(m.CreatedAt)
	model.RollUp = types.StringValue(string(m.RollUp))
	model.GapFill = types.StringValue(string(m.GapFill))
	model.Granularity = types.StringValue(string(m.Granularity))

	// The API trims a column, so one configured with whitespace around it stays as written.
	written := map[string]string{}
	for _, element := range model.LabelColumns.Elements() {
		if column, ok := element.(types.String); ok {
			written[strings.TrimSpace(column.ValueString())] = column.ValueString()
		}
	}
	columns := make([]string, len(m.LabelColumns))
	for i, column := range m.LabelColumns {
		columns[i] = cmp.Or(written[column], column)
	}
	model.LabelColumns = setOfStrings(columns)
}

// The API's label column rule, which the contract does not state: a refused column fails only at
// apply, and a changed column plans a replacement, so without this check the apply destroys the old
// metric before the API refuses the new one.
const (
	businessMetricMaxLabelColumns = 5
	businessMetricMaxLabelLength  = 100
)

// businessMetricReservedColumns are the CSV columns every value import carries.
var businessMetricReservedColumns = []string{"date", "amount"}

// businessMetricHourColumn is the CSV column a value import of an hourly metric carries besides.
const businessMetricHourColumn = "hour"

// invalidLabelColumn is the summary of every error about a label column.
const invalidLabelColumn = "Invalid label column"

// formulaStarts are the characters a spreadsheet may start a formula with, as the API reads them:
// the ASCII ones and the full-width forms of the four that have one.
var formulaStarts = []rune{'=', '+', '-', '@', '\t', '\r', '\n', '\uFF1D', '\uFF0B', '\uFF0D', '\uFF20'}

// plainNumber is a signed number as the API's invariant decimal parse reads one: digits with
// thousands separators anywhere after the first digit and before the point, or a point and digits.
var plainNumber = regexp.MustCompile(`^[+-](?:([0-9][0-9,]*)(?:\.([0-9]*))?|\.[0-9]+)$`)

// decimalMax is the largest magnitude a .NET decimal holds. A number past it fails the API's parse,
// so the API reads it as a formula.
const decimalMax = "79228162514264337593543950335"

// labelColumnsValidator holds each column, trimmed as the API trims it, to the API's rule.
type labelColumnsValidator struct{}

func (labelColumnsValidator) Description(_ context.Context) string {
	return fmt.Sprintf("each column named, at most %d characters, not starting like a formula, not %s, "+
		"and different from the others ignoring case",
		businessMetricMaxLabelLength, strings.Join(businessMetricReservedColumns, " or "))
}

func (v labelColumnsValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (labelColumnsValidator) ValidateSet(_ context.Context, req validator.SetRequest, resp *validator.SetResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	seen := map[string]string{}
	for _, element := range req.ConfigValue.Elements() {
		at := req.Path.AtSetValue(element)
		column, ok := element.(types.String)
		if !ok || column.IsUnknown() {
			continue
		}
		if column.IsNull() {
			resp.Diagnostics.AddAttributeError(at, invalidLabelColumn, fmt.Sprintf("%s holds a null.", req.Path))
			continue
		}
		value := column.ValueString()
		if problem := labelColumnProblem(strings.TrimSpace(value)); problem != "" {
			resp.Diagnostics.AddAttributeError(at, invalidLabelColumn, fmt.Sprintf("%s: %q %s.", req.Path, value, problem))
			continue
		}
		key := ignoringCase(strings.TrimSpace(value))
		if first, repeated := seen[key]; repeated {
			resp.Diagnostics.AddAttributeError(at, invalidLabelColumn,
				fmt.Sprintf("%s: %q repeats label column %q, ignoring case.", req.Path, value, first))
			continue
		}
		seen[key] = value
	}
}

func labelColumnProblem(column string) string {
	switch {
	case column == "":
		return "is blank"
	case utf16Length(column) > businessMetricMaxLabelLength:
		return fmt.Sprintf("is longer than %d characters", businessMetricMaxLabelLength)
	case startsAsFormula(column):
		return "starts like a spreadsheet formula and is not a number"
	}
	for _, reserved := range businessMetricReservedColumns {
		if ignoringCase(column) == ignoringCase(reserved) {
			return "is reserved: every value import carries a date and an amount column"
		}
	}
	return ""
}

// ignoringCase upper-cases each character as the API's ordinal ignore-case comparison does, which
// leaves the dotless i and the long s alone: to the API "ı" and "i" are different columns.
func ignoringCase(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\u0131' || r == '\u017F' {
			return r
		}
		return unicode.ToUpper(r)
	}, value)
}

func startsAsFormula(value string) bool {
	for _, start := range formulaStarts {
		if strings.HasPrefix(value, string(start)) {
			return !parsesAsDecimal(value)
		}
	}
	return false
}

// parsesAsDecimal reports whether the API's decimal parse accepts value. The parse rounds the fraction
// half to even and decimalMax is odd, so decimalMax with any fraction from one half up overflows.
func parsesAsDecimal(value string) bool {
	match := plainNumber.FindStringSubmatch(value)
	if match == nil {
		return false
	}
	integer := strings.TrimLeft(strings.ReplaceAll(match[1], ",", ""), "0")
	switch {
	case len(integer) != len(decimalMax):
		return len(integer) < len(decimalMax)
	case integer != decimalMax:
		return integer < decimalMax
	default:
		return match[2] == "" || match[2][0] < '5'
	}
}

// notBlankValidator refuses a value the API trims to nothing.
type notBlankValidator struct{}

func (notBlankValidator) Description(_ context.Context) string {
	return "must not be blank"
}

func (v notBlankValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (notBlankValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if strings.TrimSpace(req.ConfigValue.ValueString()) == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid value", fmt.Sprintf("%s is blank.", req.Path))
	}
}
