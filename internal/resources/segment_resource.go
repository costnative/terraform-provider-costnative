package resources

import (
	"context"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &SegmentResource{}
	_ resource.ResourceWithModifyPlan  = &SegmentResource{}
	_ resource.ResourceWithImportState = &SegmentResource{}
)

// segmentMaxTextLength is the API's limit on a segment's name, product and cost center.
const segmentMaxTextLength = 200

// segmentNeeds is what a token needs for a segment of either kind.
var segmentNeeds = Needs{
	Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
	Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostAllocation},
	Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
	Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
}

// SegmentResource is a direct segment: the owner, product and cost center an allocation rule gives
// cost to.
type SegmentResource struct {
	managed
}

type SegmentResourceModel struct {
	ID                types.String `tfsdk:"id"`
	WorkspaceID       types.String `tfsdk:"workspace_id"`
	Name              types.String `tfsdk:"name"`
	TeamID            types.String `tfsdk:"team_id"`
	Product           types.String `tfsdk:"product"`
	CostCenter        types.String `tfsdk:"cost_center"`
	AnomalyChannelIDs types.Set    `tfsdk:"anomaly_channel_ids"`
	CreatedAt         types.String `tfsdk:"created_at"`
}

func NewSegmentResource() resource.Resource {
	return &SegmentResource{managed{name: "segment", needs: segmentNeeds}}
}

func (r *SegmentResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	text := func(description string) schema.StringAttribute {
		return schema.StringAttribute{
			Required: true, Description: description, Validators: []validator.String{validators.UTF16LengthBetween(1, segmentMaxTextLength)},
		}
	}
	resp.Schema = schema.Schema{
		Description: "Manages a segment: an owner, a product and a cost center that allocation rules give cost to. A pool of cost " +
			"to split across segments is a costnative_shared_segment. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Segment ID (seg_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Optional: true,
				Description: "Name of the segment's owner when it is not a team in Costnative, at most 200 characters. Exactly one " +
					"of it and `team_id` is set.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, segmentMaxTextLength),
					stringvalidator.ExactlyOneOf(path.MatchRoot("team_id")),
				},
			},
			"team_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the team that owns the segment.",
				Validators:  []validator.String{validators.TokenPrefix("team_")},
			},
			"product":     text("The product the segment's cost is for, at most 200 characters."),
			"cost_center": text("The cost center the segment's cost is booked to, at most 200 characters."),
			"anomaly_channel_ids": anomalyChannelIDsAttribute("The notification channels an anomaly goes to when most of its " +
				"increase is this segment's, beside the workspace's channels. Without it, it goes to the channels of the " +
				"segment's team, if any."),
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "Creation timestamp.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *SegmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SegmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	body := costnative.CreateSegmentRequest{
		WorkspaceID:       workspaceID,
		TeamID:            knownString(plan.TeamID),
		Name:              knownString(plan.Name),
		Product:           knownString(plan.Product),
		CostCenter:        knownString(plan.CostCenter),
		AnomalyChannelIDs: knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	segment, err := r.client.CreateSegment(ctx, body)
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create segment", err)
		return
	}

	mapSegmentToModel(segment, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

func (r *SegmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SegmentResourceModel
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
		apidiag.AddError(&resp.Diagnostics, "Failed to read segment", err)
		return
	}
	if refuseOtherSegmentKind(segment, false, &resp.Diagnostics) {
		return
	}

	mapSegmentToModel(segment, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

func (r *SegmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SegmentResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The API takes null for the name or the team only beside the other, so both go together.
	body := costnative.UpdateSegmentRequest{
		TeamID:            orNull(knownString(plan.TeamID)),
		Name:              orNull(knownString(plan.Name)),
		Product:           whereSet(knownString(plan.Product)),
		CostCenter:        whereSet(knownString(plan.CostCenter)),
		AnomalyChannelIDs: orEmpty(knownStrings(ctx, plan.AnomalyChannelIDs, &resp.Diagnostics)),
	}
	if resp.Diagnostics.HasError() {
		return
	}

	segment, err := r.client.UpdateSegment(ctx, state.ID.ValueString(), body, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Segment", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update segment", err)
		return
	}

	mapSegmentToModel(segment, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, segment.ETag)...)
}

// Delete surfaces the API's refusal while a rule, a budget, a split, a report, an alert or a saved
// filter names the segment: allocation is evaluated at query time, so deleting it from under them
// would restate every past month.
func (r *SegmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SegmentResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.deleteSegment(ctx, state.ID, state.WorkspaceID, "Segment", req, resp)
}

func (r *SegmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "seg_")
}

// deleteSegment deletes a segment of either kind, which kind names in the errors.
func (m *managed) deleteSegment(
	ctx context.Context, id, workspaceID types.String, kind string, req resource.DeleteRequest, resp *resource.DeleteResponse,
) {
	err := m.client.DeleteSegment(ctx, id.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		m.deleteNotFound(ctx, id, workspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, kind, true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete "+strings.ToLower(kind), err)
	}
}

// refuseOtherSegmentKind reports an import of a segment into the resource of the other kind. A segment
// never changes its kind.
func refuseOtherSegmentKind(segment *costnative.Segment, shared bool, diags *diag.Diagnostics) bool {
	if segment.IsShared == shared {
		return false
	}
	kind, owner := "a shared segment", "costnative_shared_segment"
	if shared {
		kind, owner = "a direct segment", "costnative_segment"
	}
	diags.AddError("Segment of another kind", segment.ID+" is "+kind+". Import it into a "+owner+" resource.")
	return true
}

func mapSegmentToModel(s *costnative.Segment, model *SegmentResourceModel) {
	model.ID = types.StringValue(s.ID)
	model.WorkspaceID = types.StringValue(s.WorkspaceID)
	model.Name = sameOptionalTrimmed(model.Name, s.Name)
	model.TeamID = optionalString(s.TeamID)
	model.Product = sameOptionalTrimmed(model.Product, s.Product)
	model.CostCenter = sameOptionalTrimmed(model.CostCenter, s.CostCenter)
	model.AnomalyChannelIDs = setOfStrings(s.AnomalyChannelIDs)
	model.CreatedAt = timeText(s.CreatedAt)
}
