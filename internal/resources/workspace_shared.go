package resources

import (
	"context"
	"fmt"
	"strings"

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

// workspaceIDPrefix is what the ID of a workspace starts with.
const workspaceIDPrefix = "wsp_"

// workspaceIDAttribute is the workspace_id of a resource that is created in a workspace. The plan names the
// workspace (planWorkspace), the create sends it, and the state takes the one the API answers.
func workspaceIDAttribute() schema.StringAttribute {
	return schema.StringAttribute{
		Optional: true,
		Computed: true,
		Description: "ID of the workspace it is in (wsp_...). Without it, it is created in the provider's workspace_id, " +
			"or in the workspace of a workspace token, and stays there when the provider names another one later. " +
			"Another workspace replaces it.",
		PlanModifiers: []planmodifier.String{
			stringplanmodifier.UseStateForUnknown(),
			stringplanmodifier.RequiresReplaceIf(
				func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
					// An imported object whose workspace no read has filled in yet is not in another one.
					resp.RequiresReplace = !req.ConfigValue.IsNull() && !req.StateValue.IsNull()
				},
				"Another workspace replaces it.", "Another workspace replaces it.",
			),
		},
		Validators: []validator.String{validators.TokenPrefix(workspaceIDPrefix)},
	}
}

// workspaceFor is the workspace a create names: the planned workspace_id, or the provider's where the plan
// could not know it. With neither it adds the error that says what to set, and is empty.
func workspaceFor(client *costnative.Client, planned types.String, diags *diag.Diagnostics) string {
	workspaceID := client.ResolveWorkspace(planned.ValueString())
	if workspaceID == "" {
		addNoWorkspace(diags)
	}
	return workspaceID
}

func addNoWorkspace(diags *diag.Diagnostics) {
	diags.AddAttributeError(path.Root("workspace_id"), "No workspace to create it in",
		"Set workspace_id here or in the provider block.")
}

// planWorkspace puts the workspace of an object that is created without naming one into the plan, so a
// reviewer sees where it goes and the token is checked against it: the provider's, or a workspace token's
// own. With neither it refuses the plan, before anything else of it is created. A workspace that is known
// only after apply stays unknown. The request takes the value too, because CheckToken reads the plan there.
func (m *managed) planWorkspace(ctx context.Context, req *resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if m.me == nil || req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	attribute, ok := req.Plan.Schema.GetAttributes()["workspace_id"]
	if !ok || !attribute.IsOptional() || !attribute.IsComputed() {
		return
	}
	var configured types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("workspace_id"), &configured)...)
	if resp.Diagnostics.HasError() || !configured.IsNull() || m.workspaceUnknown {
		return
	}
	workspaceID := m.client.ResolveWorkspace("")
	if workspaceID == "" && m.me.TokenType == costnative.APITokenTypeWorkspace && m.me.WorkspaceID != nil {
		workspaceID = *m.me.WorkspaceID
	}
	if workspaceID == "" {
		addNoWorkspace(&resp.Diagnostics)
		return
	}
	resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("workspace_id"), workspaceID)...)
	req.Plan = resp.Plan
}

// workspaceIDOfObjectAttribute is the workspace_id of a resource that belongs to another object, such
// as a dashboard's widget, and is in that object's workspace. The plan reads it to refuse a token of
// another workspace, so it stays although nobody sets it.
func workspaceIDOfObjectAttribute(object string) schema.StringAttribute {
	return schema.StringAttribute{
		Computed:      true,
		Description:   "ID of the workspace the " + object + " is in.",
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

// idAttribute is the id of a resource whose ID the API gives it.
func idAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		Computed:      true,
		Description:   description,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
}

// importPart is one ID of an import ID: the attribute it fills and what the ID starts with.
type importPart struct {
	attribute string
	prefix    string
}

// importByID imports an object by its own ID, which starts with prefix. The read that follows fills in
// everything else, the workspace included.
func importByID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, prefix string) {
	importByParts(ctx, req, resp, importPart{attribute: "id", prefix: prefix})
}

// importByParts imports an object that several IDs name, written in the order of parts with a colon
// between them.
func importByParts(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, parts ...importPart) {
	ids := strings.Split(req.ID, ":")
	valid := len(ids) == len(parts)
	expected := make([]string, len(parts))
	for i, part := range parts {
		expected[i] = part.prefix + "..."
		valid = valid && strings.HasPrefix(ids[i], part.prefix) && ids[i] != part.prefix
	}
	if !valid {
		resp.Diagnostics.AddError("Invalid import ID",
			fmt.Sprintf("Expected %s, got %q.", strings.Join(expected, ":"), req.ID))
		return
	}
	for i, part := range parts {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(part.attribute), ids[i])...)
	}
}
