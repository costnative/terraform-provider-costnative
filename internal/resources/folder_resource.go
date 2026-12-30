package resources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &FolderResource{}
	_ resource.ResourceWithConfigure   = &FolderResource{}
	_ resource.ResourceWithModifyPlan  = &FolderResource{}
	_ resource.ResourceWithImportState = &FolderResource{}
)

type FolderResource struct {
	managed
}

type FolderResourceModel struct {
	ID             types.String `tfsdk:"id"`
	WorkspaceID    types.String `tfsdk:"workspace_id"`
	Name           types.String `tfsdk:"name"`
	ParentFolderID types.String `tfsdk:"parent_folder_id"`
	SavedFilterID  types.String `tfsdk:"saved_filter_id"`
}

func NewFolderResource() resource.Resource {
	return &FolderResource{managed{name: "folder", restrictable: true, needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityCreateFolder},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostReports},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityUpdateFolder, costnative.APITokenCapabilityViewCostReports},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityDeleteFolder, costnative.APITokenCapabilityViewCostReports},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityUpdateFolder, Sent: sentWhenSet(path.Root("saved_filter_id"))}},
	}}}
}

func (r *FolderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a folder that cost reports, dashboards and other folders are filed in. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Folder ID (fld_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the folder, at most 200 characters.",
				Validators:  []validator.String{validators.UTF16LengthBetween(1, 200)},
			},
			"parent_folder_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the folder it is in. Without it, it is at the top of the workspace, and removing it moves the " +
					"folder back there.",
				Validators: []validator.String{validators.TokenPrefix("fld_")},
			},
			"saved_filter_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of a saved filter in the same workspace. Every cost report in the folder and its subfolders is " +
					"read through it, on top of the report's own filter. Remove it to detach the filter.",
				Validators: []validator.String{validators.TokenPrefix("flt_")},
			},
		},
	}
}

func (r *FolderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FolderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	folder, err := r.client.CreateFolder(ctx, costnative.CreateFolderRequest{
		WorkspaceID:    workspaceID,
		Name:           plan.Name.ValueString(),
		ParentFolderID: knownString(plan.ParentFolderID),
		SavedFilterID:  knownString(plan.SavedFilterID),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create folder", err)
		return
	}

	mapFolderToModel(folder, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, folder.ETag)...)
}

func (r *FolderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FolderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	folder, err := r.client.GetFolder(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read folder", err)
		return
	}

	mapFolderToModel(folder, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, folder.ETag)...)
}

func (r *FolderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state FolderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	body := costnative.UpdateFolderRequest{
		Name:           knownString(plan.Name),
		ParentFolderID: orNull(knownString(plan.ParentFolderID)),
		SavedFilterID:  orNull(knownString(plan.SavedFilterID)),
	}
	var folder *costnative.Folder
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		var err error
		folder, err = r.client.UpdateFolder(ctx, id, body, condition)
		return err
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state)
	})
	if changedOutsideTerraform(err, &resp.Diagnostics, "Folder", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update folder", err)
		return
	}

	mapFolderToModel(folder, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, folder.ETag)...)
}

func (r *FolderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state FolderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id := state.ID.ValueString()
	err := retryWhenUnchanged(ifMatch(ctx, req.Private, &resp.Diagnostics), func(condition costnative.RequestOption) error {
		return r.client.DeleteFolder(ctx, id, condition)
	}, func() (string, bool, error) {
		return r.readUnchanged(ctx, id, state)
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Folder", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete folder", err)
	}
}

// readUnchanged reads the folder again for retryWhenUnchanged: its version, and whether it reads as
// before does in everything Terraform manages. Restricting the folder, or one above it, moves its
// version without changing any of that.
func (r *FolderResource) readUnchanged(ctx context.Context, id string, before FolderResourceModel) (string, bool, error) {
	folder, err := r.client.GetFolder(ctx, id)
	if err != nil {
		return "", false, err
	}
	read := before
	mapFolderToModel(folder, &read)
	return folder.ETag, sameAttributes(read, before), nil
}

func (r *FolderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "fld_")
}

func mapFolderToModel(f *costnative.Folder, model *FolderResourceModel) {
	model.ID = types.StringValue(f.ID)
	model.WorkspaceID = types.StringValue(f.WorkspaceID)
	model.Name = sameTrimmed(model.Name, f.Name)
	model.ParentFolderID = optionalString(f.ParentFolderID)
	model.SavedFilterID = optionalString(f.SavedFilterID)
}
