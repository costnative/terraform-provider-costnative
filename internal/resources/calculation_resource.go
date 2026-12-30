package resources

import (
	"context"
	"fmt"
	"regexp"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var (
	_ resource.Resource                   = &CalculationResource{}
	_ resource.ResourceWithConfigure      = &CalculationResource{}
	_ resource.ResourceWithModifyPlan     = &CalculationResource{}
	_ resource.ResourceWithValidateConfig = &CalculationResource{}
	_ resource.ResourceWithImportState    = &CalculationResource{}
)

// The API's limits on a calculation.
const (
	calculationMaxName        = 200
	calculationMaxDescription = 500
	calculationMaxInputs      = 4
	calculationMaxFormula     = 200
)

// calculationLetter is one of the letters an input can have.
var calculationLetter = regexp.MustCompile(`^[A-D]$`)

// calculationScales are the scales a number reads per; a percentage reads per 1.
var calculationScales = []int64{1, 100, 1_000, 1_000_000, 1_000_000_000}

// calculationIDPrefix is what the ID of a calculation starts with.
const calculationIDPrefix = "clc_"

type CalculationResource struct {
	managed
}

type CalculationResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Inputs      types.List   `tfsdk:"inputs"`
	Formula     types.String `tfsdk:"formula"`
	Display     types.String `tfsdk:"display"`
	Scale       types.Int64  `tfsdk:"scale"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

// CalculationInputModel is one of a calculation's inputs, A to D.
type CalculationInputModel struct {
	Letter  types.String `tfsdk:"letter"`
	Measure types.String `tfsdk:"measure"`
	Filter  types.String `tfsdk:"filter"`
}

var calculationInputType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"letter":  types.StringType,
	"measure": types.StringType,
	"filter":  types.StringType,
}}

func NewCalculationResource() resource.Resource {
	return &CalculationResource{managed{name: "calculation", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics},
		Conditional: []Conditional{{
			Capability: costnative.APITokenCapabilityViewCosts,
			Sent:       sentForCQL(path.MatchRoot("inputs").AtAnyListIndex().AtName("filter")),
		}},
	}, filters: []path.Expression{path.MatchRoot("inputs").AtAnyListIndex().AtName("filter")}}}
}

func (r *CalculationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative calculation: a workspace's figure, such as a cache hit rate or a cost per " +
			"million tokens, that any of its cost reports reads over its own rows. Each input sums cost or usage " +
			"through its own filter, always inside the report's, and `formula` combines them. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Calculation ID (clc_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Calculation name, unique in its workspace, not blank, at most %d characters.", calculationMaxName),
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, calculationMaxName),
					notBlankValidator{},
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Description: fmt.Sprintf("What the figure tells, at most %d characters. Unset, it has none.", calculationMaxDescription),
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, calculationMaxDescription),
					notBlankValidator{},
				},
			},
			"inputs": schema.ListNestedAttribute{
				Required: true,
				Description: fmt.Sprintf("The inputs, 1 to %d, listed in letter order from `A`, each once, and each one "+
					"`formula` uses.", calculationMaxInputs),
				Validators: []validator.List{listvalidator.SizeBetween(1, calculationMaxInputs)},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"letter": schema.StringAttribute{
							Required:    true,
							Description: "The input's letter, `A` to `D`, which `formula` names it by.",
							Validators:  []validator.String{stringvalidator.RegexMatches(calculationLetter, "must be A, B, C or D")},
						},
						"measure": schema.StringAttribute{
							Optional: true,
							Description: "What the input sums: `cost`, `usage`, `normalizedUsage` or `count`, of resources. " +
								"Unset sums `cost`.",
							Validators: []validator.String{
								oneOf(costnative.CostMeasureCost, costnative.CostMeasureUsage, costnative.CostMeasureCount,
									costnative.CostMeasureNormalizedUsage),
							},
						},
						"filter": schema.StringAttribute{
							Optional: true,
							Description: "The input's cost filter, as CQL text or its JSON document (build it with jsonencode), " +
								"read inside the filter of the report the calculation is read on. Unset sums all of the " +
								"report's rows.",
							// The API reads a blank filter as none, which would read back unset after the apply.
							Validators: []validator.String{notBlankValidator{}},
						},
					},
				},
			},
			"formula": schema.StringAttribute{
				Required: true,
				Description: "How the inputs combine, such as `A / (A + B)`: the letters, numbers, `+`, `-`, `*`, `/` and " +
					"parentheses. Over a range it combines the range's totals, never an average of its periods, and a " +
					"figure with no reading, such as a zero divisor, has none rather than zero.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, calculationMaxFormula),
					notBlankValidator{},
				},
			},
			"display": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.CalculationDisplayNumber)),
				Description: "How the figure reads: `number`, or `percent`, a ratio shown as a percentage. " +
					"Unset reads as a number.",
				Validators: []validator.String{
					oneOf(costnative.CalculationDisplayNumber, costnative.CalculationDisplayPercent),
				},
			},
			"scale": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(1),
				Description: "The scale a number reads per, such as 1000000 for a cost per million tokens: 1, 100, " +
					"1000, 1000000 or 1000000000. A percentage reads per 1. Unset reads per 1.",
				Validators: []validator.Int64{int64validator.OneOf(calculationScales...)},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses at plan what the API refuses at apply and no attribute validator sees: inputs
// out of letter order or named twice, which the API would store reordered or refuse, and a
// percentage scaled by anything but 1.
func (r *CalculationResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config CalculationResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !config.Inputs.IsNull() && !config.Inputs.IsUnknown() {
		var inputs []types.Object
		resp.Diagnostics.Append(config.Inputs.ElementsAs(ctx, &inputs, false)...)
		previous := ""
		for i, object := range inputs {
			if object.IsUnknown() {
				return
			}
			var input CalculationInputModel
			resp.Diagnostics.Append(object.As(ctx, &input, basetypes.ObjectAsOptions{UnhandledUnknownAsEmpty: true})...)
			if input.Letter.IsNull() || input.Letter.IsUnknown() {
				return
			}
			letter := input.Letter.ValueString()
			if previous != "" && letter <= previous {
				resp.Diagnostics.AddAttributeError(path.Root("inputs").AtListIndex(i).AtName("letter"), "Invalid calculation inputs",
					fmt.Sprintf("Input %s follows input %s: list the inputs in letter order from A, each letter once.", letter, previous))
				return
			}
			previous = letter
		}
	}

	if config.Display.ValueString() == string(costnative.CalculationDisplayPercent) &&
		!config.Scale.IsNull() && !config.Scale.IsUnknown() && config.Scale.ValueInt64() != 1 {
		resp.Diagnostics.AddAttributeError(path.Root("scale"), "Invalid calculation scale",
			"A percentage reads per 1: remove scale or set it to 1.")
	}
}

func (r *CalculationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CalculationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	inputs := calculationInputSpecs(ctx, plan.Inputs, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	calculation, err := r.client.CreateCalculation(ctx, costnative.CreateCalculationRequest{
		WorkspaceID: workspaceID,
		Name:        plan.Name.ValueString(),
		Description: knownString(plan.Description),
		Inputs:      inputs,
		Formula:     plan.Formula.ValueString(),
		Display:     knownAs[costnative.CalculationDisplay](plan.Display),
		Scale:       knownInt(plan.Scale),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create calculation", err)
		return
	}

	kept, diags := mapCalculationToModel(ctx, r.client, filterMemory{written: true}, calculation, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, calculation.ID, calculation.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, calculation.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CalculationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CalculationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	calculation, err := r.client.GetCalculation(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read calculation", err)
		return
	}

	kept, diags := mapCalculationToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, calculation, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, calculation.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CalculationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state CalculationResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateCalculationRequest{
		Name:    changed(plan.Name, state.Name, knownString(plan.Name)),
		Formula: changed(plan.Formula, state.Formula, knownString(plan.Formula)),
		Display: changed(plan.Display, state.Display, knownAs[costnative.CalculationDisplay](plan.Display)),
		Scale:   changed(plan.Scale, state.Scale, knownInt(plan.Scale)),
	}
	if !plan.Description.Equal(state.Description) {
		input.Description = orNull(knownString(plan.Description))
	}
	if !plan.Inputs.Equal(state.Inputs) {
		inputs := calculationInputSpecs(ctx, plan.Inputs, &resp.Diagnostics)
		input.Inputs = &inputs
	}
	if resp.Diagnostics.HasError() {
		return
	}

	calculation, err := r.client.UpdateCalculation(ctx, state.ID.ValueString(), input,
		ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Calculation", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update calculation", err)
		return
	}

	kept, diags := mapCalculationToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, calculation, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, calculation.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *CalculationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CalculationResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteCalculation(ctx, state.ID.ValueString(),
		ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Calculation", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete calculation", err)
	}
}

func (r *CalculationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, calculationIDPrefix)
}

// calculationInputSpecs is the configured inputs as the API takes them.
func calculationInputSpecs(ctx context.Context, list types.List, diags *diag.Diagnostics) []costnative.CalculationInputRequest {
	var models []CalculationInputModel
	diags.Append(list.ElementsAs(ctx, &models, false)...)
	specs := make([]costnative.CalculationInputRequest, 0, len(models))
	for _, input := range models {
		specs = append(specs, costnative.CalculationInputRequest{
			Letter:  input.Letter.ValueString(),
			Filter:  knownString(input.Filter),
			Measure: knownAs[costnative.CostMeasure](input.Measure),
		})
	}
	return specs
}

// mapCalculationToModel writes the stored calculation into the model. The API trims the name,
// description and formula and stores each input's filter as its JSON document, so a configured value
// that means the stored one is kept as written, and an unset measure stays unset while it is cost.
func mapCalculationToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, c *costnative.Calculation, model *CalculationResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}

	var prior []CalculationInputModel
	if !model.Inputs.IsNull() && !model.Inputs.IsUnknown() {
		diags.Append(model.Inputs.ElementsAs(ctx, &prior, false)...)
	}
	inputs := make([]CalculationInputModel, len(c.Inputs))
	for i, stored := range c.Inputs {
		was := CalculationInputModel{Measure: types.StringNull(), Filter: types.StringNull()}
		if i < len(prior) && prior[i].Letter.ValueString() == stored.Letter {
			was = prior[i]
		}
		filter, err := memory.keepConfiguredFilter(ctx, client, was.Filter, stored.Filter, kept)
		if err != nil {
			apidiag.AddError(&diags, "Failed to compare a calculation input's filter", err)
			return kept, diags
		}
		measure := types.StringValue(string(stored.Measure))
		if was.Measure.IsNull() && stored.Measure == costnative.CostMeasureCost {
			measure = types.StringNull()
		}
		inputs[i] = CalculationInputModel{Letter: types.StringValue(stored.Letter), Measure: measure, Filter: filter}
	}
	list, listDiags := types.ListValueFrom(ctx, calculationInputType, inputs)
	diags.Append(listDiags...)

	model.ID = types.StringValue(c.ID)
	model.WorkspaceID = types.StringValue(c.WorkspaceID)
	model.Name = sameTrimmed(model.Name, c.Name)
	model.Description = sameOptionalTrimmed(model.Description, c.Description)
	model.Inputs = list
	model.Formula = sameTrimmed(model.Formula, c.Formula)
	model.Display = types.StringValue(string(c.Display))
	model.Scale = types.Int64Value(int64(c.Scale))
	model.CreatedAt = timeText(c.CreatedAt)
	return kept, diags
}
