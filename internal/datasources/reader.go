package datasources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// reader is what every data source reads with, taken from the provider's session.
type reader struct {
	client *costnative.Client
	// workspaceUnknown is set while the provider's workspace_id is known only after apply.
	workspaceUnknown bool
}

func (r *reader) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	s, ok := req.ProviderData.(*session.Session)
	if !ok {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", fmt.Sprintf("Expected *session.Session, got %T", req.ProviderData))
		return
	}
	r.client, r.workspaceUnknown = s.Client, s.WorkspaceUnknown
}

// knowsWorkspace says whether the workspace a read falls back to is known. Terraform reads a data source during
// the plan while its own arguments are known, and not again at apply, so a read that went on without the
// provider's workspace would put the whole organization's answer under that workspace's name.
func (r *reader) knowsWorkspace(configured types.String, diags *diag.Diagnostics) bool {
	if !r.workspaceUnknown || configured.ValueString() != "" {
		return true
	}
	diags.AddAttributeError(path.Root("workspace_id"), "Workspace not known yet",
		"The provider's workspace_id is known only after apply, so this read would not be limited to it. Set workspace_id "+
			"here, or add depends_on with the workspace, and Terraform reads this once the workspace exists.")
	return false
}

// workspaceOf is the workspace a workspace-scoped read names: workspace_id, or the provider's
// when it is unset. With neither it adds the error that says what to set, and is empty.
func (r *reader) workspaceOf(configured types.String, what string, diags *diag.Diagnostics) string {
	if !r.knowsWorkspace(configured, diags) {
		return ""
	}
	workspace := r.client.ResolveWorkspace(configured.ValueString())
	if workspace == "" {
		diags.AddAttributeError(path.Root("workspace_id"), "No workspace for the "+what,
			"Set workspace_id here or in the provider block to the workspace whose "+what+" to read.")
	}
	return workspace
}
