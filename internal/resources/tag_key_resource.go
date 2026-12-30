package resources

import (
	"context"
	"fmt"
	"reflect"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &TagKeyResource{}
	_ resource.ResourceWithConfigure   = &TagKeyResource{}
	_ resource.ResourceWithModifyPlan  = &TagKeyResource{}
	_ resource.ResourceWithImportState = &TagKeyResource{}
)

const (
	tagKeyIDPrefix = "tag_"
	tagKeyListPage = 100

	// tagKeyRestrictedHere is the private state naming a restriction this resource set, which is the only
	// one its destroy lifts: a refresh reads one set in the console into is_restricted all the same.
	tagKeyRestrictedHere = "restricted_here"
)

// TagKeyResource is how one tag key an import found is offered and who may read it. The key itself comes
// and goes with the cost that carries it, so creating the resource adopts it and destroying it resets it.
type TagKeyResource struct {
	managed
}

type TagKeyResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Key          types.String `tfsdk:"key"`
	Visibility   types.String `tfsdk:"visibility"`
	IsRestricted types.Bool   `tfsdk:"is_restricted"`
	CreatedAt    types.String `tfsdk:"created_at"`
}

func NewTagKeyResource() resource.Resource {
	// Reading needs manageTagKeys although the operation declares viewOrganization only: to a token without
	// it a restricted key answers not found, as one that is gone does.
	return &TagKeyResource{managed{name: "tag_key", needs: Needs{
		Organization: true,
		Create:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTagKeys, costnative.APITokenCapabilityViewOrganization},
		Read:         []costnative.APITokenCapability{costnative.APITokenCapabilityViewOrganization, costnative.APITokenCapabilityManageTagKeys},
		Update:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTagKeys},
		Delete:       []costnative.APITokenCapability{costnative.APITokenCapabilityManageTagKeys},
	}}}
}

func (r *TagKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages where a tag key stands in the console's menus and who may read cost by it. A tag key is " +
			"not created here: an import finds it on the cost it brings, and this resource takes over the one its `key` " +
			"names. Creating it fails while no imported cost carries the key. Destroying it sets the visibility back " +
			"to normal and lifts the restriction if this resource set it. The key itself is never deleted, and no cost " +
			"changes. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id": idAttribute("Tag key ID (tag_...)."),
			"key": schema.StringAttribute{
				Required: true,
				Description: "The tag key as the provider writes it, upper and lower case included, such as `Environment`. " +
					"Another key replaces the resource.",
				Validators:    []validator.String{notBlankValidator{}},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"visibility": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Default:  stringdefault.StaticString(string(costnative.TagKeyVisibilityShown)),
				Description: "Where the key stands in the menus to filter and group by: `shown`, `preferred` to list it first, " +
					"or `hidden` to leave it out. Defaults to `shown`.",
				Validators: []validator.String{
					oneOf(costnative.TagKeyVisibilityShown, costnative.TagKeyVisibilityPreferred, costnative.TagKeyVisibilityHidden),
				},
			},
			"is_restricted": schema.BoolAttribute{
				Optional: true,
				Computed: true,
				Default:  booldefault.StaticBool(false),
				Description: "Whether only those who may manage tag keys (`manageTagKeys`) can list the key and read cost by " +
					"it. Everyone else is refused such a read. Defaults to false. A key that is restricted already is taken " +
					"over only when this is set, so that leaving it out never opens the key to everyone.",
			},
			"created_at": schema.StringAttribute{
				Computed:      true,
				Description:   "When an import first found the key.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *TagKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan, config TagKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.find(ctx, plan.Key.ValueString())
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to look up tag key", err)
		return
	}
	if found == nil {
		resp.Diagnostics.AddAttributeError(path.Root("key"), "Tag key not found", fmt.Sprintf(
			"No imported cost carries the tag key %q. An import adds a tag key once it brings cost with it. Check that "+
				"the key is spelled as the provider writes it, upper and lower case included, or apply again after the "+
				"next import.", plan.Key.ValueString()))
		return
	}
	if found.IsRestricted && config.IsRestricted.IsNull() {
		resp.Diagnostics.AddAttributeError(path.Root("is_restricted"), "Tag key is restricted", fmt.Sprintf(
			"The tag key %q is restricted already. Set is_restricted to true to keep it so, or to false to let everyone "+
				"read cost by it.", plan.Key.ValueString()))
		return
	}

	key, err := r.client.UpdateTagKey(ctx, found.ID, costnative.UpdateTagKeyRequest{
		Visibility:   knownAs[costnative.TagKeyVisibility](plan.Visibility),
		IsRestricted: knownBool(plan.IsRestricted),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to change tag key", err)
		return
	}

	mapTagKeyToModel(key, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	if plan.IsRestricted.ValueBool() && !found.IsRestricted {
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tagKeyRestrictedHere, []byte("true"))...)
	}
}

// find is the tag key named key, nil where no imported cost carries it.
func (r *TagKeyResource) find(ctx context.Context, key string) (*costnative.TagKey, error) {
	for listed, err := range r.client.AllTagKeys(ctx, costnative.ListTagKeysParams{Limit: tagKeyListPage}) {
		if err != nil {
			return nil, err
		}
		if listed.Key == key {
			return &listed, nil
		}
	}
	return nil, nil
}

func (r *TagKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TagKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key, err := r.client.GetTagKey(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		if len(session.Missing(r.me, costnative.APITokenCapabilityManageTagKeys)) > 0 {
			resp.Diagnostics.AddError("Failed to read tag key", fmt.Sprintf(
				"The API token lacks `%s`. Create a token that carries it in Settings, API tokens. Without it the API "+
					"answers a restricted tag key as not found, so %s cannot be told from one that is gone.",
				costnative.APITokenCapabilityManageTagKeys, state.ID.ValueString()))
			return
		}
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read tag key", err)
		return
	}

	mapTagKeyToModel(key, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *TagKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state TagKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key, err := r.client.UpdateTagKey(ctx, state.ID.ValueString(), costnative.UpdateTagKeyRequest{
		Visibility:   changed(plan.Visibility, state.Visibility, knownAs[costnative.TagKeyVisibility](plan.Visibility)),
		IsRestricted: changed(plan.IsRestricted, state.IsRestricted, knownBool(plan.IsRestricted)),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to change tag key", err)
		return
	}

	if !plan.IsRestricted.Equal(state.IsRestricted) {
		var restricted []byte
		if plan.IsRestricted.ValueBool() {
			restricted = []byte("true")
		}
		resp.Diagnostics.Append(resp.Private.SetKey(ctx, tagKeyRestrictedHere, restricted)...)
	}
	mapTagKeyToModel(key, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Delete resets the key rather than delete it: the next import that carries it would list it again.
func (r *TagKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TagKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	restrictedHere, diags := req.Private.GetKey(ctx, tagKeyRestrictedHere)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var body costnative.UpdateTagKeyRequest
	if state.Visibility.ValueString() != string(costnative.TagKeyVisibilityShown) {
		body.Visibility = costnative.Ptr(costnative.TagKeyVisibilityShown)
	}
	if state.IsRestricted.ValueBool() && restrictedHere != nil {
		body.IsRestricted = costnative.Ptr(false)
	}
	if reflect.ValueOf(body).IsZero() {
		return
	}
	_, err := r.client.UpdateTagKey(ctx, state.ID.ValueString(), body)
	if costnative.IsNotFound(err) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to reset tag key", err)
	}
}

func (r *TagKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, tagKeyIDPrefix)
}

func mapTagKeyToModel(key *costnative.TagKey, model *TagKeyResourceModel) {
	model.ID = types.StringValue(key.ID)
	model.Key = types.StringValue(key.Key)
	model.Visibility = types.StringValue(string(key.Visibility))
	model.IsRestricted = types.BoolValue(key.IsRestricted)
	model.CreatedAt = timeText(key.CreatedAt)
}
