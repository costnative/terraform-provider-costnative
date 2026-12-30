package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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
	_ resource.Resource                = &AllocationRuleResource{}
	_ resource.ResourceWithConfigure   = &AllocationRuleResource{}
	_ resource.ResourceWithModifyPlan  = &AllocationRuleResource{}
	_ resource.ResourceWithImportState = &AllocationRuleResource{}
)

// AllocationRuleResource manages one ordered rule mapping cost to a segment.
//
// Allocation is evaluated at query time, so applying a change here restates every past month
// immediately. That is the product's whole point — a corrected mapping fixes history rather than
// only the future — but it does mean a plan on this resource changes numbers a customer has
// already seen, and the apply is not reversible by simply reverting the config.
type AllocationRuleResource struct {
	managed
}

type AllocationRuleResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Name        types.String `tfsdk:"name"`
	Priority    types.Int64  `tfsdk:"priority"`
	Filter      types.String `tfsdk:"filter"`
	SegmentID   types.String `tfsdk:"segment_id"`
	IsEnabled   types.Bool   `tfsdk:"is_enabled"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

// The API's limits on a rule's name and priority. A priority may be as far below zero as above it.
const (
	allocationRuleMaxNameLength = 200
	allocationRuleMaxPriority   = 1_000_000
)

func NewAllocationRuleResource() resource.Resource {
	return &AllocationRuleResource{managed{name: "allocation_rule", needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostAllocation},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityViewCosts, Sent: sentForCQL(path.MatchRoot("filter"))}},
	}, filters: []path.Expression{path.MatchRoot("filter")}}}
}

func (r *AllocationRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative allocation rule: which cost belongs to which segment. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Allocation rule ID (alr_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Rule name, 1 to 200 characters, not blank. Documentation only; it moves no cost.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, allocationRuleMaxNameLength),
					notBlankValidator{},
				},
			},
			"priority": schema.Int64Attribute{
				Optional: true,
				Computed: true,
				Default:  int64default.StaticInt64(100),
				Description: "Evaluation order, from -1000000 to 1000000; lower wins. Ties break by " +
					"creation time, so the order is total and stable. Leave gaps: inserting a rule ahead " +
					"of another then needs no renumbering.",
				Validators: []validator.Int64{
					int64validator.Between(-allocationRuleMaxPriority, allocationRuleMaxPriority),
				},
			},
			"filter": schema.StringAttribute{
				Required: true,
				Description: "The cost this rule claims, as the cost filter's JSON document (build it with " +
					"jsonencode) or as CQL text, as costnative_cost_report takes it. It must constrain at least " +
					"one dimension and may not read a virtual tag.",
			},
			"segment_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the segment this rule assigns cost to (seg_...).",
				Validators: []validator.String{
					validators.TokenPrefix("seg_"),
				},
			},
			"is_enabled": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(true),
				Description: "Whether the rule claims cost. A disabled rule affects no total, so " +
					"this is how a mapping is staged before it moves anyone's numbers.",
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

func (r *AllocationRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan AllocationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.CreateAllocationRule(ctx, costnative.CreateAllocationRuleRequest{
		WorkspaceID: workspaceID,
		Name:        plan.Name.ValueString(),
		Priority:    knownInt(plan.Priority),
		Filter:      plan.Filter.ValueString(),
		SegmentID:   plan.SegmentID.ValueString(),
		IsEnabled:   knownBool(plan.IsEnabled),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create allocation rule", err)
		return
	}

	kept, diags := mapAllocationRuleToModel(ctx, r.client, filterMemory{written: true}, rule, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, rule.ID, rule.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, rule.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *AllocationRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state AllocationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.GetAllocationRule(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read allocation rule", err)
		return
	}

	kept, diags := mapAllocationRuleToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, rule, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, rule.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *AllocationRuleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state AllocationRuleResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.UpdateAllocationRule(ctx, state.ID.ValueString(), costnative.UpdateAllocationRuleRequest{
		Name:      changed(plan.Name, state.Name, knownString(plan.Name)),
		Priority:  changed(plan.Priority, state.Priority, knownInt(plan.Priority)),
		Filter:    changed(plan.Filter, state.Filter, knownString(plan.Filter)),
		SegmentID: changed(plan.SegmentID, state.SegmentID, knownString(plan.SegmentID)),
		IsEnabled: changed(plan.IsEnabled, state.IsEnabled, knownBool(plan.IsEnabled)),
	}, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Allocation rule", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update allocation rule", err)
		return
	}

	kept, diags := mapAllocationRuleToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, rule, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, rule.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *AllocationRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state AllocationRuleResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteAllocationRule(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Allocation rule", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete allocation rule", err)
	}
}

func (r *AllocationRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "alr_")
}

// mapAllocationRuleToModel writes the stored rule into the model. The API returns the filter as its
// JSON document, so a configured filter that means the stored one is kept as written.
func mapAllocationRuleToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, rule *costnative.AllocationRule, model *AllocationRuleResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}
	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, &rule.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the allocation rule filter", err)
		return kept, diags
	}

	model.ID = types.StringValue(rule.ID)
	model.WorkspaceID = types.StringValue(rule.WorkspaceID)
	model.Name = sameTrimmed(model.Name, rule.Name)
	model.Priority = types.Int64Value(int64(rule.Priority))
	model.Filter = filter
	model.SegmentID = types.StringValue(rule.SegmentID)
	model.IsEnabled = types.BoolValue(rule.IsEnabled)
	model.CreatedAt = timeText(rule.CreatedAt)
	return kept, diags
}
