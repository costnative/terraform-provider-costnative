package resources

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const deletionProtection = "deletion_protection"

// deletionProtectionAttribute guards an object whose deletion cannot be undone. The API has no such field: the
// switch lives in the configuration and the state alone, so a read keeps it and a change of it sends nothing.
func deletionProtectionAttribute(erases string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Optional: true,
		Computed: true,
		Default:  booldefault.StaticBool(true),
		Description: "Whether Terraform refuses to destroy or replace it, which erases " + erases + " for good. To delete it " +
			"on purpose, set this to false and apply, then destroy it. Defaults to true.",
	}
}

// orProtected is the switch a read puts into the state: on where an import, or an older version of the provider,
// left none.
func orProtected(held types.Bool) types.Bool {
	if held.IsNull() {
		return types.BoolValue(true)
	}
	return held
}

// checkProtection refuses a plan that destroys or replaces a protected object. The state decides, so that turning
// the protection off takes an apply of its own, and a configuration that asks for it again decides too.
func (m *managed) checkProtection(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if m.erases == "" || req.State.Raw.IsNull() {
		return
	}
	var held types.Bool
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(deletionProtection), &held)...)
	action := planDestroying
	if !req.Plan.Raw.IsNull() {
		replacing, diags := replaces(ctx, req)
		resp.Diagnostics.Append(diags...)
		if !replacing || resp.Diagnostics.HasError() {
			return
		}
		action = "replacing"
		var planned types.Bool
		resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(deletionProtection), &planned)...)
		if isProtected(planned) {
			held = planned
		}
	}
	if resp.Diagnostics.HasError() || !isProtected(held) {
		return
	}
	resp.Diagnostics.AddError(fmt.Sprintf("costnative_%s is protected from deletion", m.name),
		fmt.Sprintf("%s it erases %s for good. To do it on purpose, set deletion_protection = false on the resource and "+
			"apply, then run this again. Nothing was changed.", sentenceCase(action), m.erases))
}

// refuseProtectedDelete reports whether the delete of a protected object was refused. Terraform plans a tainted
// object, and one named with -replace, as a new one, so checkProtection never sees that the old one goes.
func (m *managed) refuseProtectedDelete(held types.Bool, diags *diag.Diagnostics) bool {
	if !isProtected(held) {
		return false
	}
	diags.AddError(fmt.Sprintf("costnative_%s is protected from deletion", m.name),
		fmt.Sprintf("Destroying it erases %s for good. If it is marked as tainted, run terraform untaint on it to keep it. "+
			"To delete it on purpose, set deletion_protection = false on the resource and apply, then run this again. "+
			"The object was not deleted.", m.erases))
	return true
}

func isProtected(held types.Bool) bool { return held.IsNull() || held.IsUnknown() || held.ValueBool() }

func sentenceCase(word string) string { return string(word[0]-'a'+'A') + word[1:] }
