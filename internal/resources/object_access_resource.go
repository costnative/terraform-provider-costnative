package resources

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &ObjectAccessResource{}
	_ resource.ResourceWithConfigure      = &ObjectAccessResource{}
	_ resource.ResourceWithModifyPlan     = &ObjectAccessResource{}
	_ resource.ResourceWithImportState    = &ObjectAccessResource{}
	_ resource.ResourceWithValidateConfig = &ObjectAccessResource{}
)

// objectKind is one kind of object a restriction applies to: its resource, its ID's prefix, the
// capability its access calls need, and those calls. Each kind is a resource of its own because the
// token a plan needs is decided per resource, a destroy's included.
type objectKind struct {
	name       string
	label      string
	attribute  string
	prefix     string
	capability costnative.APITokenCapability
	get        func(c *costnative.Client, ctx context.Context, id string, opts ...costnative.RequestOption) (*costnative.ObjectAccess, error)
	set        func(c *costnative.Client, ctx context.Context, id string, body costnative.SetObjectAccessRequest, opts ...costnative.RequestOption) (*costnative.ObjectAccess, error)
	// reach is the sentence the description adds when the restriction reaches beyond the object.
	reach string
}

// The prefix of each principal that carries an ID.
var principalPrefixes = map[costnative.ObjectGrantPrincipalType]string{
	costnative.ObjectGrantPrincipalTypeUser: "usr_",
	costnative.ObjectGrantPrincipalTypeTeam: "team_",
}

type ObjectAccessResource struct {
	managed
	kind objectKind
}

// objectAccessModel is the resource's attributes. The one that names the object is called after its
// kind, so they are read and written one by one.
type objectAccessModel struct {
	ObjectID    types.String
	WorkspaceID types.String
	Grants      types.Set
}

// attributeReader is what the configuration, a plan and a state have in common.
type attributeReader interface {
	GetAttribute(ctx context.Context, path path.Path, target any) diag.Diagnostics
}

func (k objectKind) read(ctx context.Context, from attributeReader, diags *diag.Diagnostics) objectAccessModel {
	var model objectAccessModel
	diags.Append(from.GetAttribute(ctx, path.Root(k.attribute), &model.ObjectID)...)
	diags.Append(from.GetAttribute(ctx, path.Root("workspace_id"), &model.WorkspaceID)...)
	diags.Append(from.GetAttribute(ctx, path.Root("grants"), &model.Grants)...)
	return model
}

func (k objectKind) write(ctx context.Context, model objectAccessModel, state *tfsdk.State, diags *diag.Diagnostics) {
	diags.Append(state.SetAttribute(ctx, path.Root("id"), model.ObjectID)...)
	diags.Append(state.SetAttribute(ctx, path.Root(k.attribute), model.ObjectID)...)
	diags.Append(state.SetAttribute(ctx, path.Root("workspace_id"), model.WorkspaceID)...)
	diags.Append(state.SetAttribute(ctx, path.Root("grants"), model.Grants)...)
}

type objectGrantModel struct {
	PrincipalType types.String `tfsdk:"principal_type"`
	PrincipalID   types.String `tfsdk:"principal_id"`
	AccessLevel   types.String `tfsdk:"access_level"`
}

var objectGrantAttrTypes = map[string]attr.Type{
	"principal_type": types.StringType,
	"principal_id":   types.StringType,
	"access_level":   types.StringType,
}

func NewDashboardAccessResource() resource.Resource {
	return newObjectAccessResource(objectKind{
		name: "dashboard_access", label: "dashboard", attribute: "dashboard_id", prefix: "dsh_", capability: costnative.APITokenCapabilityUpdateDashboard,
		get: (*costnative.Client).GetDashboardAccess,
		set: (*costnative.Client).SetDashboardAccess,
	})
}

func NewCostReportAccessResource() resource.Resource {
	return newObjectAccessResource(objectKind{
		name: "cost_report_access", label: "cost report", attribute: "cost_report_id", prefix: "crp_", capability: costnative.APITokenCapabilityUpdateCostReport,
		get: (*costnative.Client).GetCostReportAccess,
		set: (*costnative.Client).SetCostReportAccess,
	})
}

func NewCostAlertAccessResource() resource.Resource {
	return newObjectAccessResource(objectKind{
		name: "cost_alert_access", label: "cost alert", attribute: "cost_alert_id", prefix: costAlertIDPrefix, capability: costnative.APITokenCapabilityManageCostAlerts,
		get: (*costnative.Client).GetCostAlertAccess,
		set: (*costnative.Client).SetCostAlertAccess,
	})
}

func NewFolderAccessResource() resource.Resource {
	return newObjectAccessResource(objectKind{
		name: "folder_access", label: "folder", attribute: "folder_id", prefix: "fld_", capability: costnative.APITokenCapabilityUpdateFolder,
		get: (*costnative.Client).GetFolderAccess,
		set: (*costnative.Client).SetFolderAccess,
		reach: "The restriction reaches every report, dashboard and subfolder below the folder, each of which also " +
			"passes its own restriction, at the lowest access level along the path. ",
	})
}

func newObjectAccessResource(kind objectKind) resource.Resource {
	every := []costnative.APITokenCapability{kind.capability}
	return &ObjectAccessResource{
		managed: managed{name: kind.name, restrictable: true, needs: Needs{Create: every, Read: every, Update: every, Delete: every}},
		kind:    kind,
	}
}

func (r *ObjectAccessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	label := r.kind.label
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Restricts one %s to the members, teams or organization its grants name. While the "+
			"resource exists the %s is reached only by those grants, at their access level, and by the organization's Owners "+
			"and service tokens; workspace access still bounds every grant. Destroying it lifts the "+
			"restriction, so everyone the workspace reaches reaches the %s again. ", label, label, label) +
			r.kind.reach + r.needs.sentence() + fmt.Sprintf(" A member's token also needs Can manage on the %s, and its grants must "+
			"name that member at canManage, or the API refuses them.", label),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute(fmt.Sprintf("The %s's ID.", label)),
			"workspace_id": workspaceIDOfObjectAttribute(label),
			r.kind.attribute: schema.StringAttribute{
				Required:    true,
				Description: fmt.Sprintf("ID of the %s to restrict (%s...). Another one replaces the resource.", label, r.kind.prefix),
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					validators.TokenPrefix(r.kind.prefix),
				},
			},
			"grants": schema.SetNestedAttribute{
				Required: true,
				Description: "Who reaches the object beyond the organization's Owners and service tokens. An empty set " +
					"leaves it to them alone.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"principal_type": schema.StringAttribute{
							Required:    true,
							Description: "One of user, team or organization.",
							Validators:  []validator.String{oneOf(costnative.ObjectGrantPrincipalTypeUser, costnative.ObjectGrantPrincipalTypeTeam, costnative.ObjectGrantPrincipalTypeOrganization)},
						},
						"principal_id": schema.StringAttribute{
							Optional:    true,
							Description: "The member's user ID (`usr_`) or the team's ID (`team_`); none for organization.",
						},
						"access_level": schema.StringAttribute{
							Required: true,
							Description: "One of canView, canEdit or canManage; each includes the ones before it. Can manage " +
								"also lets the principal change the object's access.",
							Validators: []validator.String{oneOf(costnative.ObjectAccessLevelCanView, costnative.ObjectAccessLevelCanEdit, costnative.ObjectAccessLevelCanManage)},
						},
					},
				},
			},
		},
	}
}

// ValidateConfig refuses a grant whose principal ID does not fit its type, which the API would
// refuse only at apply.
func (r *ObjectAccessResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	config := r.kind.read(ctx, req.Config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Grants.IsUnknown() || config.Grants.IsNull() {
		return
	}
	var grants []objectGrantModel
	resp.Diagnostics.Append(config.Grants.ElementsAs(ctx, &grants, false)...)
	for _, grant := range grants {
		if grant.PrincipalType.IsUnknown() || grant.PrincipalID.IsUnknown() {
			continue
		}
		principal := costnative.ObjectGrantPrincipalType(grant.PrincipalType.ValueString())
		prefix, needsID := principalPrefixes[principal]
		switch {
		case principal == costnative.ObjectGrantPrincipalTypeOrganization && !grant.PrincipalID.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root("grants"), "Principal ID on an organization grant",
				"A grant to the organization names no principal_id.")
		case needsID && grant.PrincipalID.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root("grants"), "Missing principal ID",
				fmt.Sprintf("A %s grant names the %s's ID in principal_id.", principal, principal))
		case needsID && !strings.HasPrefix(grant.PrincipalID.ValueString(), prefix):
			resp.Diagnostics.AddAttributeError(path.Root("grants"), "Principal ID of another type",
				fmt.Sprintf("A %s's ID starts with %q; got %q.", principal, prefix, grant.PrincipalID.ValueString()))
		}
	}
}

func (r *ObjectAccessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	plan := r.kind.read(ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.restrict(ctx, &plan); err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to restrict the "+r.kind.label, err)
		return
	}
	r.kind.write(ctx, plan, &resp.State, &resp.Diagnostics)
}

func (r *ObjectAccessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	state := r.kind.read(ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	access, err := r.kind.get(r.client, ctx, state.ObjectID.ValueString())
	// A deleted object takes its restriction with it, and one lifted outside Terraform is a
	// restriction gone, which the next apply puts back.
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ObjectID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read the "+r.kind.label+"'s access", err)
		return
	}
	if !access.IsRestricted {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(state.take(access)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.kind.write(ctx, state, &resp.State, &resp.Diagnostics)
}

func (r *ObjectAccessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	plan := r.kind.read(ctx, req.Plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.restrict(ctx, &plan); err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to set the "+r.kind.label+"'s grants", err)
		return
	}
	r.kind.write(ctx, plan, &resp.State, &resp.Diagnostics)
}

// Delete lifts the restriction. An object already gone has none to lift.
func (r *ObjectAccessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	state := r.kind.read(ctx, req.State, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.kind.set(r.client, ctx, state.ObjectID.ValueString(), costnative.SetObjectAccessRequest{Grants: &[]costnative.ObjectGrantEntry{}})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ObjectID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to lift the "+r.kind.label+"'s restriction", err)
	}
}

// ImportState takes the ID of the object, which is the resource's own.
func (r *ObjectAccessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, r.kind.prefix)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.kind.attribute), req.ID)...)
	}
}

// restrict replaces the object's grants with the plan's and records them as the API stored them.
func (r *ObjectAccessResource) restrict(ctx context.Context, plan *objectAccessModel) error {
	var grants []objectGrantModel
	if diags := plan.Grants.ElementsAs(ctx, &grants, false); diags.HasError() {
		return fmt.Errorf("reading the planned grants: %v", diags)
	}
	entries := make([]costnative.ObjectGrantEntry, 0, len(grants))
	for _, grant := range grants {
		entries = append(entries, costnative.ObjectGrantEntry{
			Principal: costnative.ObjectGrantPrincipal{
				Type: costnative.ObjectGrantPrincipalType(grant.PrincipalType.ValueString()),
				ID:   grant.PrincipalID.ValueStringPointer(),
			},
			AccessLevel: costnative.ObjectAccessLevel(grant.AccessLevel.ValueString()),
		})
	}

	stored, err := r.kind.set(r.client, ctx, plan.ObjectID.ValueString(),
		costnative.SetObjectAccessRequest{IsRestricted: true, Grants: &entries})
	if user := ownGrantMissing(err); user != "" {
		return fmt.Errorf("the token applying this acts for user %s, who must stay able to manage a %s they restrict. "+
			"Add this grant and apply again: { principal_type = \"user\", principal_id = \"%s\", access_level = \"canManage\" }: %w",
			user, r.kind.label, user, err)
	}
	if err != nil {
		return err
	}
	if diags := plan.take(stored); diags.HasError() {
		return fmt.Errorf("recording the stored grants: %v", diags)
	}
	return nil
}

// take records the workspace and the grants the API answers.
func (m *objectAccessModel) take(access *costnative.ObjectAccess) diag.Diagnostics {
	grants, diags := grantsValue(access.Grants)
	m.WorkspaceID = types.StringValue(access.WorkspaceID)
	m.Grants = grants
	return diags
}

// ownGrantMissing is the user a token acts for when the API refused a restriction whose grants leave that user out at
// canManage; empty for every other answer.
func ownGrantMissing(err error) string {
	var refused *costnative.CostnativeError
	if !errors.As(err, &refused) {
		return ""
	}
	for _, entry := range refused.FieldErrors {
		if entry.Code == "object_access_own_grant_missing" {
			return entry.Params["userId"]
		}
	}
	return ""
}

// grantsValue is the API's grants as the resource's set.
func grantsValue(grants []costnative.ObjectGrantEntry) (types.Set, diag.Diagnostics) {
	elements := make([]attr.Value, 0, len(grants))
	var diags diag.Diagnostics
	for _, grant := range grants {
		element, d := types.ObjectValue(objectGrantAttrTypes, map[string]attr.Value{
			"principal_type": types.StringValue(string(grant.Principal.Type)),
			"principal_id":   types.StringPointerValue(grant.Principal.ID),
			"access_level":   types.StringValue(string(grant.AccessLevel)),
		})
		diags.Append(d...)
		elements = append(elements, element)
	}
	set, d := types.SetValue(types.ObjectType{AttrTypes: objectGrantAttrTypes}, elements)
	diags.Append(d...)
	return set, diags
}
