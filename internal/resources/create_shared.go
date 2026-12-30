package resources

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// createdButUnmapped reports the diagnostics of writing an object the API has just created into
// state, and keeps the object in state: its ID, and its workspace unless workspaceID is empty.
// Terraform then holds it as tainted and replaces it on the next apply, instead of creating a
// duplicate beside an object nothing manages.
func createdButUnmapped(ctx context.Context, resp *resource.CreateResponse, id, workspaceID string, diags diag.Diagnostics) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
	if workspaceID != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), workspaceID)...)
	}
	resp.Diagnostics.Append(diags...)
}
