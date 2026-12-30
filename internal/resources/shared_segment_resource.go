package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &SharedSegmentResource{}
	_ resource.ResourceWithModifyPlan     = &SharedSegmentResource{}
	_ resource.ResourceWithImportState    = &SharedSegmentResource{}
	_ resource.ResourceWithValidateConfig = &SharedSegmentResource{}
)

// SharedSegmentResource is a pool of cost that is split across direct segments. It is a segment in
// the API, with none of a direct one's owner, product, cost center or anomaly channels.
type SharedSegmentResource struct {
	managed
}

type SharedSegmentResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Name        types.String `tfsdk:"name"`
	Split       types.Object `tfsdk:"split"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

func NewSharedSegmentResource() resource.Resource {
	return &SharedSegmentResource{managed{name: "shared_segment", needs: segmentNeeds}}
}

func (r *SharedSegmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a shared segment: a pool of cost that allocation rules fill and that is split across the " +
			"workspace's direct segments, each a costnative_segment. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Shared segment ID (seg_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required: true,
				Description: "Name of the shared segment, at most 200 characters. No other shared segment of the workspace has it, " +
					"compared ignoring case.",
				Validators: []validator.String{validators.UTF16LengthBetween(1, segmentMaxTextLength)},
			},
			"split": segmentSplitSchema(),
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

// ValidateConfig refuses at plan a split the API refuses at apply.
func (r *SharedSegmentResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config SharedSegmentResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateSegmentSplit(ctx, config.Split, &resp.Diagnostics)
}

func (r *SharedSegmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SharedSegmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	body := costnative.CreateSegmentRequest{
		WorkspaceID: workspaceID,
		Name:        knownString(plan.Name),
		IsShared:    costnative.Ptr(true),
		Split:       segmentSplitInput(ctx, plan.Split, &resp.Diagnostics),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	segment, err := r.client.CreateSegment(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create shared segment", err)
		return
	}

	if diags := mapSharedSegmentToModel(ctx, segment, &plan); diags.HasError() {
		createdButUnmapped(ctx, resp, segment.ID, segment.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

func (r *SharedSegmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SharedSegmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	segment, err := r.client.GetSegment(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read shared segment", err)
		return
	}
	if refuseOtherSegmentKind(segment, true, &resp.Diagnostics) {
		return
	}

	resp.Diagnostics.Append(mapSharedSegmentToModel(ctx, segment, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

func (r *SharedSegmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SharedSegmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateSegmentRequest{
		Name:  orNull(knownString(plan.Name)),
		Split: whereSet(segmentSplitInput(ctx, plan.Split, &resp.Diagnostics)),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	segment, err := r.client.UpdateSegment(ctx, state.ID.ValueString(), body, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Shared segment", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update shared segment", err)
		return
	}

	resp.Diagnostics.Append(mapSharedSegmentToModel(ctx, segment, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

func (r *SharedSegmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SharedSegmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.deleteSegment(ctx, state.ID, state.WorkspaceID, "Shared segment", req, resp)
}

func (r *SharedSegmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "seg_")
}

func mapSharedSegmentToModel(ctx context.Context, s *costnative.Segment, model *SharedSegmentResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics
	model.ID = types.StringValue(s.ID)
	model.WorkspaceID = types.StringValue(s.WorkspaceID)
	model.Name = sameOptionalTrimmed(model.Name, s.Name)
	model.Split = segmentSplitObject(ctx, s.Split, model.Split, &diags)
	model.CreatedAt = timeText(s.CreatedAt)
	return diags
}
