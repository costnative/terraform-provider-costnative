package resources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &CostAdjustmentResource{}
	_ resource.ResourceWithConfigure      = &CostAdjustmentResource{}
	_ resource.ResourceWithModifyPlan     = &CostAdjustmentResource{}
	_ resource.ResourceWithValidateConfig = &CostAdjustmentResource{}
	_ resource.ResourceWithImportState    = &CostAdjustmentResource{}
)

// The API's limits on a cost adjustment.
const (
	costAdjustmentMaxName    = 100
	costAdjustmentMinPercent = -90
	costAdjustmentMaxPercent = 100
	costAdjustmentMaxValues  = 50
	costAdjustmentMaxPlace   = 1_000_000
)

type CostAdjustmentResource struct {
	managed
}

type CostAdjustmentResourceModel struct {
	ID           types.String  `tfsdk:"id"`
	Name         types.String  `tfsdk:"name"`
	Percent      types.Float64 `tfsdk:"percent"`
	StartDate    types.String  `tfsdk:"start_date"`
	EndDate      types.String  `tfsdk:"end_date"`
	ProviderKey  types.String  `tfsdk:"provider_key"`
	ConnectionID types.String  `tfsdk:"connection_id"`
	ServiceNames types.Set     `tfsdk:"service_names"`
	AccountIDs   types.Set     `tfsdk:"account_ids"`
	Priority     types.Int64   `tfsdk:"priority"`
	CreatedAt    types.String  `tfsdk:"created_at"`
}

func NewCostAdjustmentResource() resource.Resource {
	return &CostAdjustmentResource{managed{name: "cost_adjustment", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewConnections},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageConnections},
	}}}
}

func (r *CostAdjustmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	values := func(what string) schema.SetAttribute {
		return schema.SetAttribute{
			Optional:    true,
			ElementType: types.StringType,
			Description: fmt.Sprintf("%s it is narrowed to, at most %d. Unset covers every one.", what, costAdjustmentMaxValues),
			Validators: []validator.Set{
				setvalidator.SizeBetween(1, costAdjustmentMaxValues),
				setvalidator.ValueStringsAre(notBlankValidator{}),
			},
		}
	}
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative cost adjustment: a discount or markup the provider's bill leaves out, such as " +
			"a reseller's, stated once as a percentage of effective cost. Every report, budget and alert in effective " +
			"cost counts it at once, past months included, and billed, list and contracted cost never move. A cost " +
			"line takes the first adjustment, in the organization's order, that matches it. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Cost adjustment ID (cad_...)."),
			"name": schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("Name, which a cost report shows, not blank, at most %d characters.", costAdjustmentMaxName),
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, costAdjustmentMaxName),
					notBlankValidator{},
				},
			},
			"percent": schema.Float64Attribute{
				Required: true,
				Description: fmt.Sprintf("What is added to effective cost, in percent of it: -10 is ten percent less, 8 is "+
					"eight percent more. From %d to %d with at most two decimals, and not 0.", costAdjustmentMinPercent, costAdjustmentMaxPercent),
				Validators: []validator.Float64{
					float64validator.Between(costAdjustmentMinPercent, costAdjustmentMaxPercent),
					float64validator.NoneOf(0),
					validators.TwoDecimals(),
				},
			},
			"start_date": schema.StringAttribute{
				Required:    true,
				Description: "First charge day it covers (YYYY-MM-DD).",
				Validators:  []validator.String{validators.Date()},
			},
			"end_date": schema.StringAttribute{
				Optional:    true,
				Description: "Last charge day it covers, itself included (YYYY-MM-DD). Unset, it has no end.",
				Validators:  []validator.String{validators.Date(), validators.NotBefore("start_date")},
			},
			"provider_key": schema.StringAttribute{
				Optional: true,
				Description: "Provider whose connections it covers, one connected later among them, such as `aws`. " +
					"Exactly one of `provider_key` and `connection_id` is set.",
				Validators: []validator.String{
					oneOf(validators.ProviderKeys()...),
					stringvalidator.ExactlyOneOf(path.MatchRoot("connection_id")),
				},
			},
			"connection_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the one connection it covers (prv_...), a `costnative_connection`'s `id`.",
				Validators:  []validator.String{validators.TokenPrefix(connectionIDPrefix)},
			},
			"service_names": values("Services, as the bill names them,"),
			"account_ids":   values("The provider's own IDs of the accounts"),
			"priority": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Description: fmt.Sprintf("Its place in the order adjustments are tried in, from 1 to %d. Places can have gaps, "+
					"so 10, 20 and 30 leave room between them. On a place another adjustment has, this one is tried before it. "+
					"Without it, a new adjustment is tried last and an existing one keeps its place.", costAdjustmentMaxPlace),
				Validators:    []validator.Int64{int64validator.Between(1, costAdjustmentMaxPlace)},
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses at plan an end before the start, which the API refuses at apply.
func (r *CostAdjustmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config CostAdjustmentResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() || config.StartDate.IsUnknown() || config.EndDate.IsNull() || config.EndDate.IsUnknown() {
		return
	}
	// Two ISO dates compare as text.
	if config.EndDate.ValueString() < config.StartDate.ValueString() {
		resp.Diagnostics.AddAttributeError(path.Root("end_date"), "Invalid cost adjustment days",
			fmt.Sprintf("It ends on %s, before it starts on %s.", config.EndDate.ValueString(), config.StartDate.ValueString()))
	}
}

func (r *CostAdjustmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CostAdjustmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	input := costnative.CreateCostAdjustmentRequest{
		Name:         plan.Name.ValueString(),
		Percent:      plan.Percent.ValueFloat64(),
		StartDate:    plan.StartDate.ValueString(),
		EndDate:      knownString(plan.EndDate),
		Provider:     knownAs[costnative.ProviderKey](plan.ProviderKey),
		ConnectionID: knownString(plan.ConnectionID),
		ServiceNames: knownStrings(ctx, plan.ServiceNames, &resp.Diagnostics),
		AccountIDs:   knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics),
		Priority:     knownInt(plan.Priority),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	adjustment, err := r.client.CreateCostAdjustment(ctx, input)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create cost adjustment", err)
		return
	}

	mapCostAdjustmentToModel(adjustment, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, adjustment.ETag)...)
}

func (r *CostAdjustmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CostAdjustmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	adjustment, err := r.client.GetCostAdjustment(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read cost adjustment", err)
		return
	}

	mapCostAdjustmentToModel(adjustment, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, adjustment.ETag)...)
}

func (r *CostAdjustmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state CostAdjustmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateCostAdjustmentRequest{
		Name:      changed(plan.Name, state.Name, knownString(plan.Name)),
		Percent:   changed(plan.Percent, state.Percent, knownFloat(plan.Percent)),
		StartDate: changed(plan.StartDate, state.StartDate, knownString(plan.StartDate)),
		Priority:  changed(plan.Priority, state.Priority, knownInt(plan.Priority)),
	}
	if !plan.EndDate.Equal(state.EndDate) {
		input.EndDate = orNull(knownString(plan.EndDate))
	}
	if !plan.ProviderKey.Equal(state.ProviderKey) {
		input.Provider = orNull(knownAs[costnative.ProviderKey](plan.ProviderKey))
	}
	if !plan.ConnectionID.Equal(state.ConnectionID) {
		input.ConnectionID = orNull(knownString(plan.ConnectionID))
	}
	if !plan.ServiceNames.Equal(state.ServiceNames) {
		input.ServiceNames = orNull(knownStrings(ctx, plan.ServiceNames, &resp.Diagnostics))
	}
	if !plan.AccountIDs.Equal(state.AccountIDs) {
		input.AccountIDs = orNull(knownStrings(ctx, plan.AccountIDs, &resp.Diagnostics))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	adjustment, err := r.client.UpdateCostAdjustment(ctx, state.ID.ValueString(), input, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Cost adjustment", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update cost adjustment", err)
		return
	}

	mapCostAdjustmentToModel(adjustment, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, adjustment.ETag)...)
}

func (r *CostAdjustmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CostAdjustmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteCostAdjustment(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) || changedOutsideTerraform(err, &resp.Diagnostics, "Cost adjustment", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete cost adjustment", err)
	}
}

func (r *CostAdjustmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "cad_")
}

// mapCostAdjustmentToModel writes the stored adjustment into the model. The API trims the name, so a
// configured one that means the stored one is kept as written.
func mapCostAdjustmentToModel(a *costnative.CostAdjustment, model *CostAdjustmentResourceModel) {
	model.ID = types.StringValue(a.ID)
	model.Name = sameTrimmed(model.Name, a.Name)
	model.Percent = types.Float64Value(a.Percent)
	model.StartDate = types.StringValue(a.StartDate)
	model.EndDate = types.StringPointerValue(a.EndDate)
	model.ProviderKey = optionalString(a.Provider)
	model.ConnectionID = types.StringPointerValue(a.ConnectionID)
	model.ServiceNames = setOfStrings(a.ServiceNames)
	model.AccountIDs = setOfStrings(a.AccountIDs)
	model.Priority = types.Int64Value(int64(a.Priority))
	model.CreatedAt = timeText(a.CreatedAt)
}
