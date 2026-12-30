package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The API answers not found for an object that is gone and for one the token cannot see, and does not say which.
// So not found proves a deletion only for a token that could have seen the object. Taken as proof under any other,
// it drops live objects from state: the next apply creates each a second time, and a destroy reports as destroyed
// what still exists. Every resource of a workspace therefore answers not found through the two methods below.

// readNotFound answers a refresh the API found no object for. It keeps the state, with a warning, while the token
// cannot view the workspace, and removes the resource otherwise.
func (m *managed) readNotFound(ctx context.Context, id, workspaceID types.String, resp *resource.ReadResponse) {
	// An import has nothing to keep: removed, it fails as not found.
	if workspaceID.IsNull() || importing(resp.State) {
		resp.State.RemoveResource(ctx)
		return
	}
	hidden, err := m.hides(ctx, workspaceID.ValueString())
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read "+m.label(), err)
		return
	}
	if hidden {
		resp.Diagnostics.AddWarning(sentenceCase(m.label())+" kept unread", m.hiddenDetail(id, workspaceID)+
			" It is kept in state as last read; use a token of an Owner, which sees every workspace, to read it.")
		return
	}
	m.warnOfRestriction(id, "the next apply creates another one", &resp.Diagnostics)
	resp.State.RemoveResource(ctx)
}

// deleteNotFound answers a delete the API found no object for. It fails, which keeps the state, while the token
// cannot view the workspace. Otherwise the object is gone already.
func (m *managed) deleteNotFound(ctx context.Context, id, workspaceID types.String, diags *diag.Diagnostics) {
	hidden, err := m.hides(ctx, workspaceID.ValueString())
	if err != nil {
		apidiag.AddError(diags, "Failed to delete "+m.label(), err)
		return
	}
	if hidden {
		diags.AddError("Failed to delete "+m.label(), m.hiddenDetail(id, workspaceID)+
			" It may still exist, so it is kept in state; destroy it with a token of an Owner, which sees every workspace.")
		return
	}
	m.warnOfRestriction(id, "it still exists if it was restricted", diags)
}

// hides reports whether the token cannot view the workspace, which it asks the API only where the token itself
// does not say.
func (m *managed) hides(ctx context.Context, workspaceID string) (bool, error) {
	if seesEveryWorkspace(m.me) {
		return false, nil
	}
	if m.me.WorkspaceID != nil {
		// A token whose creator lost its workspace still names it, and lists no capability there. One that only
		// lacks the right to read is refused, never answered not found.
		return *m.me.WorkspaceID != workspaceID || len(session.Missing(m.me, m.needs.Read...)) > 0, nil
	}
	if len(session.Missing(m.me, costnative.APITokenCapabilityViewWorkspace)) > 0 {
		return true, nil
	}
	_, err := m.client.GetWorkspace(ctx, workspaceID)
	if costnative.IsNotFound(err) {
		return true, nil
	}
	return false, err
}

// seesEveryWorkspace reports whether no workspace of the organization is hidden from the token, nor any object
// someone restricted: only an Owner manages workspace access, and the token's capabilities leave out what its
// creator can no longer do.
func seesEveryWorkspace(me *costnative.Me) bool {
	return me.WorkspaceID == nil && len(session.Missing(me, costnative.APITokenCapabilityManageWorkspaceAccess)) == 0
}

func (m *managed) hiddenDetail(id, workspaceID types.String) string {
	return fmt.Sprintf("The API answers not found for %s %s, deleted or not, because this token cannot view workspace %s.",
		m.label(), id.ValueString(), workspaceID.ValueString())
}

// warnOfRestriction names the other cause of not found in a workspace the token does view. The object still leaves
// state, or a member's token would never notice a real deletion.
func (m *managed) warnOfRestriction(id types.String, consequence string, diags *diag.Diagnostics) {
	if !m.restrictable || seesEveryWorkspace(m.me) {
		return
	}
	diags.AddWarning(sentenceCase(m.label())+" not found", fmt.Sprintf("The API answers not found for %s %s. It was deleted, "+
		"or it, or the folder, dashboard or report it belongs to, was restricted to members who do not include this token's. "+
		"It leaves the state, and %s. To tell which, look for it with a token of an Owner or a service token, which read "+
		"every restricted object.", m.label(), id.ValueString(), consequence))
}

// label is the resource's name in a sentence.
func (m *managed) label() string { return strings.ReplaceAll(m.name, "_", " ") }

// importing reports whether the state is that of an import before its first read, which holds only what the import
// ID named: an attribute every configuration sets is still null.
func importing(state tfsdk.State) bool {
	var held map[string]tftypes.Value
	if err := state.Raw.As(&held); err != nil {
		return false
	}
	for name, attribute := range state.Schema.GetAttributes() {
		if attribute.IsRequired() && held[name].IsNull() {
			return true
		}
	}
	return false
}
