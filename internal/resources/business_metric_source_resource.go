package resources

import (
	"context"
	"slices"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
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
	_ resource.Resource                = &BusinessMetricSourceResource{}
	_ resource.ResourceWithConfigure   = &BusinessMetricSourceResource{}
	_ resource.ResourceWithModifyPlan  = &BusinessMetricSourceResource{}
	_ resource.ResourceWithImportState = &BusinessMetricSourceResource{}
)

// BusinessMetricSourceResource fills a business metric from one of the organization's connections or
// from its workspace's own AI usage. It is a resource of its own, not an attribute of the metric,
// because reading a connection needs manageConnections, which a token that manages metrics may lack,
// and because a query the connection refuses must leave the metric and its values alone rather than
// taint them.
type BusinessMetricSourceResource struct {
	managed
}

type BusinessMetricSourceResourceModel struct {
	ID               types.String `tfsdk:"id"`
	WorkspaceID      types.String `tfsdk:"workspace_id"`
	BusinessMetricID types.String `tfsdk:"business_metric_id"`
	ConnectionID     types.String `tfsdk:"connection_id"`
	Query            types.String `tfsdk:"query"`
	StoredQuery      types.String `tfsdk:"stored_query"`
}

func NewBusinessMetricSourceResource() resource.Resource {
	manage := []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics}
	return &BusinessMetricSourceResource{managed{name: "business_metric_source", needs: Needs{
		// A create reads the metric to say which workspace the source is in.
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageBusinessMetrics, costnative.APITokenCapabilityViewCostReports},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update: manage,
		Delete: manage,
		Conditional: []Conditional{
			{Capability: costnative.APITokenCapabilityViewCosts, Sent: sourceReadsAIUsage},
			{Capability: costnative.APITokenCapabilityManageConnections, Organization: true, Sent: sourceReadsAConnection},
		},
	}}}
}

// sourceReadsAIUsage reports whether the plan may fill the metric from the workspace's AI usage.
func sourceReadsAIUsage(ctx context.Context, req resource.ModifyPlanRequest, _ bool) (bool, diag.Diagnostics) {
	var connectionID types.String
	diags := req.Plan.GetAttribute(ctx, path.Root("connection_id"), &connectionID)
	return connectionID.IsNull() || connectionID.IsUnknown(), diags
}

// sourceReadsAConnection reports whether the plan sets a source that reads a connection, or changes one
// that does.
func sourceReadsAConnection(ctx context.Context, req resource.ModifyPlanRequest, _ bool) (bool, diag.Diagnostics) {
	var planned, held types.String
	diags := req.Plan.GetAttribute(ctx, path.Root("connection_id"), &planned)
	if !req.State.Raw.IsNull() {
		diags.Append(req.State.GetAttribute(ctx, path.Root("connection_id"), &held)...)
	}
	return !planned.IsNull() || !held.IsNull(), diags
}

// ModifyPlan checks the token. Destroying a source needs a right over connections only while it reads
// one, which the state says and Needs cannot.
func (r *BusinessMetricSourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	needs := r.needs
	if req.Plan.Raw.IsNull() {
		var connectionID types.String
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("connection_id"), &connectionID)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if !connectionID.IsNull() {
			needs.Organization = true
			needs.Delete = append(slices.Clone(needs.Delete), costnative.APITokenCapabilityManageConnections)
		}
	}
	CheckToken(ctx, r.me, "costnative_"+r.name, needs, req, resp)
}

func (r *BusinessMetricSourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fills a Costnative business metric and keeps it filled: from one of the organization's " +
			"connections, such as a Datadog query or a Metronome billable metric, or without connection_id from the " +
			"tokens the workspace's own AI tools, such as Claude Code, report, so a segment can divide an AI bill by " +
			"them. A metric has one source. Destroying it stops the filling and keeps the metric's values.\n\n" +
			"Before saving, the API reads the query's last seven closed days, which can take up to 90 seconds for a " +
			"connection. Each save that changes a connection's query is one of " +
			"the 30 connection checks an organization runs an hour, so an apply setting more than 30 sources within an " +
			"hour fails on the rest until the hour ends, and applying again then sets them. A query the connection " +
			"refuses saves nothing and leaves the metric alone.\n\n" +
			r.needs.sentence() + " `viewCosts` is needed only for the workspace's AI usage, and `manageConnections` only " +
			"to read a connection, or to replace or remove a source that reads one.",
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("The business metric's ID, which the source belongs to."),
			"workspace_id": workspaceIDOfObjectAttribute("business metric"),
			"business_metric_id": schema.StringAttribute{
				Required:    true,
				Description: "The business metric the source fills. Changing it replaces the source.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix(businessMetricIDPrefix),
				},
			},
			"connection_id": schema.StringAttribute{
				Optional: true,
				Description: "The connection the source reads with, one of the organization's (prv_...). Without it, the " +
					"source reads the workspace's own AI usage. Adding, changing or removing it changes the source in place.",
				Validators: []validator.String{
					validators.TokenPrefix(connectionIDPrefix),
				},
			},
			"query": schema.StringAttribute{
				Required: true,
				Description: "What to read, one JSON object as jsonencode writes it, with one member named after what it " +
					"reads. With connection_id that is the connection's provider, such as `metronome` or `aws`, and it holds " +
					"the query that provider takes, which the Public API reference lists. Without it, it is `aiUsage`, where " +
					"`metric` is always `ai.tokens`, `groupBy` takes any of `team`, `repository`, `feature`, `customer`, " +
					"`environment`, `ai:model` and `ai:token_type`, each a label column the metric must have, and `filters` " +
					"gives the value one of them must have. State keeps it as written while it means the query the API stores.",
				Validators: []validator.String{
					metricQueryValidator{},
				},
				PlanModifiers: []planmodifier.String{keepMetricQuery{}},
			},
			"stored_query": schema.StringAttribute{
				Computed:      true,
				PlanModifiers: []planmodifier.String{keepMetricQuery{}},
				Description: "The query as the API stored it after the last apply, in its canonical form with the " +
					"defaults it fills in.",
			},
		},
	}
}

func (r *BusinessMetricSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan BusinessMetricSourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A source's answer names no workspace, so its metric says which one it is in. Read before the
	// source is set, a failure leaves nothing behind that the state does not hold.
	metric, err := r.client.GetBusinessMetric(ctx, plan.BusinessMetricID.ValueString())
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read the business metric to set a source for", err)
		return
	}
	plan.WorkspaceID = types.StringValue(metric.WorkspaceID)
	r.set(ctx, &plan, &resp.Diagnostics, "Failed to set business metric source")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *BusinessMetricSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state BusinessMetricSourceResourceModel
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
		apidiag.AddError(&resp.Diagnostics, "Failed to read business metric source", err)
		return
	}
	// A source removed in the console, or one whose connection was deleted, is planned again.
	if metric.Source == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	stored := storedMetricQuery(metric.Source.Query)
	state.ID = types.StringValue(metric.ID)
	state.WorkspaceID = types.StringValue(metric.WorkspaceID)
	state.BusinessMetricID = types.StringValue(metric.ID)
	state.ConnectionID = optionalString(metric.Source.ConnectionID)
	// The query stays as written while the API still stores the one the last apply stored, so its key
	// order and the defaults the API fills in plan no change. When the stored query moved, as after an
	// edit in the console, or nothing was applied yet, as after an import, it becomes the API's.
	if state.Query.IsNull() || state.StoredQuery.IsNull() || state.StoredQuery.ValueString() != stored {
		state.Query = types.StringValue(stored)
	}
	state.StoredQuery = types.StringValue(stored)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *BusinessMetricSourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan BusinessMetricSourceResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.set(ctx, &plan, &resp.Diagnostics, "Failed to update business metric source")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *BusinessMetricSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state BusinessMetricSourceResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.RemoveBusinessMetricSource(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to remove business metric source", err)
	}
}

// ImportState takes the business metric's ID, which is the source's own.
func (r *BusinessMetricSourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, businessMetricIDPrefix)
}

// sourceCheckTimeout leaves room for the 90 seconds the API may take to check a connection's query before it
// saves the source.
const sourceCheckTimeout = 100 * time.Second

// set sends the plan's source and writes what the API stored into it.
func (r *BusinessMetricSourceResource) set(
	ctx context.Context, plan *BusinessMetricSourceResourceModel, diags *diag.Diagnostics, summary string,
) {
	kind := costnative.BusinessMetricSourceTypeConnection
	if plan.ConnectionID.IsNull() {
		kind = costnative.BusinessMetricSourceTypeAIUsage
	}
	query, err := sentMetricQuery(plan.Query.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("query"), "Invalid query", err.Error())
		return
	}
	source, err := r.client.SetBusinessMetricSource(ctx, plan.BusinessMetricID.ValueString(), costnative.SetBusinessMetricSourceRequest{
		Type:         kind,
		ConnectionID: knownString(plan.ConnectionID),
		Query:        query,
	}, costnative.Timeout(max(sourceCheckTimeout, r.timeout)))
	if err != nil {
		apidiag.AddError(diags, summary, err)
		return
	}
	plan.ID = plan.BusinessMetricID
	plan.ConnectionID = optionalString(source.ConnectionID)
	plan.StoredQuery = types.StringValue(storedMetricQuery(source.Query))
}
