package resources

import (
	"context"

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
	_ resource.Resource                = &SavedFilterResource{}
	_ resource.ResourceWithConfigure   = &SavedFilterResource{}
	_ resource.ResourceWithModifyPlan  = &SavedFilterResource{}
	_ resource.ResourceWithImportState = &SavedFilterResource{}
)

type SavedFilterResource struct {
	managed
}

type SavedFilterResourceModel struct {
	ID          types.String `tfsdk:"id"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	Name        types.String `tfsdk:"name"`
	Filter      types.String `tfsdk:"filter"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

func NewSavedFilterResource() resource.Resource {
	return &SavedFilterResource{managed{name: "saved_filter", needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityCreateSavedFilter},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateSavedFilter, costnative.APITokenCapabilityViewCostReports},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteSavedFilter, costnative.APITokenCapabilityViewCostReports},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityViewCosts, Sent: sentForCQL(path.MatchRoot("filter"))}},
	}, filters: []path.Expression{path.MatchRoot("filter")}}}
}

func (r *SavedFilterResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a saved filter: a named cost filter that cost reports, folders and dashboards of the workspace use. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Saved filter ID (flt_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the saved filter, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"filter": schema.StringAttribute{
				Required: true,
				Description: "The cost filter as CQL text, such as `costs.provider = 'aws'`, or as its JSON document " +
					"(build it with jsonencode). The API stores the JSON document, and the configured text is kept " +
					"while it means the stored filter.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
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

func (r *SavedFilterResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan SavedFilterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	filter, err := r.client.CreateSavedFilter(ctx, costnative.CreateSavedFilterRequest{
		WorkspaceID: workspaceID,
		Name:        plan.Name.ValueString(),
		Filter:      plan.Filter.ValueString(),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create saved filter", err)
		return
	}

	kept, diags := mapSavedFilterToModel(ctx, r.client, filterMemory{written: true}, filter, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, filter.ID, filter.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, filter.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *SavedFilterResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state SavedFilterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filter, err := r.client.GetSavedFilter(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read saved filter", err)
		return
	}

	kept, diags := mapSavedFilterToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, filter, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, filter.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *SavedFilterResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state SavedFilterResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := costnative.UpdateSavedFilterRequest{
		Name:   changed(plan.Name, state.Name, knownString(plan.Name)),
		Filter: changed(plan.Filter, state.Filter, knownString(plan.Filter)),
	}

	id := state.ID.ValueString()
	var filter *costnative.SavedFilter
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		var err error
		filter, err = r.client.UpdateSavedFilter(ctx, id, body, condition)
		return err
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state, getFilterRecord(ctx, req.Private, &resp.Diagnostics), &resp.Diagnostics)
	})
	if changedOutsideTerraform(err, &resp.Diagnostics, "Saved filter", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update saved filter", err)
		return
	}

	kept, diags := mapSavedFilterToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, filter, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, filter.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

// readUnchanged reads the saved filter again for retryWhenUnchanged: its version, and whether it reads
// as before does in everything Terraform manages. Making it the workspace's default, or no longer that,
// moves its version without changing any of it, so one run that destroys the workspace's defaults and
// then the filter meets a version it never read.
func (r *SavedFilterResource) readUnchanged(
	ctx context.Context, id string, before SavedFilterResourceModel, record filterRecord, diags *diag.Diagnostics,
) (string, bool, error) {
	filter, err := r.client.GetSavedFilter(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	if _, d := mapSavedFilterToModel(ctx, r.client, filterMemory{record: record}, filter, &read); d.HasError() {
		diags.Append(d...)
		return "", false, errNotCompared
	}
	return filter.ETag, sameAttributes(read, before), nil
}

func (r *SavedFilterResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state SavedFilterResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteSavedFilter(ctx, id, condition)
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state, getFilterRecord(ctx, req.Private, &resp.Diagnostics), &resp.Diagnostics)
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Saved filter", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete saved filter", err)
	}
}

func (r *SavedFilterResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "flt_")
}

// mapSavedFilterToModel writes the stored saved filter into the model. The API returns the filter as
// its JSON document, so a configured filter that means the stored one is kept as written.
func mapSavedFilterToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, f *costnative.SavedFilter, model *SavedFilterResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}

	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, &f.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the saved filter", err)
		return kept, diags
	}

	model.ID = types.StringValue(f.ID)
	model.WorkspaceID = types.StringValue(f.WorkspaceID)
	model.Name = sameTrimmed(model.Name, f.Name)
	model.Filter = filter
	model.CreatedAt = timeText(f.CreatedAt)
	return kept, diags
}
