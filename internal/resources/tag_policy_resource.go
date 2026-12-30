package resources

import (
	"context"
	"maps"
	"slices"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &TagPolicyResource{}
	_ resource.ResourceWithConfigure   = &TagPolicyResource{}
	_ resource.ResourceWithModifyPlan  = &TagPolicyResource{}
	_ resource.ResourceWithImportState = &TagPolicyResource{}
)

// The API's limits on a tag policy (TagPolicyRule and TagPolicy in the domain).
const (
	tagPolicyMaxRules           = 20
	tagPolicyMaxKeys            = 20
	tagPolicyMaxKeyLength       = costReportMaxGroupingKeyLength
	tagPolicyMaxAccounts        = 50
	tagPolicyMaxAccountIDLength = 256
	tagPolicyMaxValuesPerKey    = 50
	tagPolicyMaxValueLength     = 256
)

type TagPolicyResource struct {
	managed
}

type TagPolicyResourceModel struct {
	ID           types.String         `tfsdk:"id"`
	WorkspaceID  types.String         `tfsdk:"workspace_id"`
	Rules        []TagPolicyRuleModel `tfsdk:"rules"`
	CostReportID types.String         `tfsdk:"cost_report_id"`
}

type TagPolicyRuleModel struct {
	ProviderKey     types.String `tfsdk:"provider_key"`
	AccountIDs      types.Set    `tfsdk:"account_ids"`
	RequiredTagKeys types.Set    `tfsdk:"required_tag_keys"`
	// AllowedTagValues maps a required key to the set of values it takes.
	AllowedTagValues types.Map `tfsdk:"allowed_tag_values"`
}

func NewTagPolicyResource() resource.Resource {
	return &TagPolicyResource{managed{name: "tag_policy", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewTags},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
	}}}
}

func (r *TagPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a workspace's tag policy: the tag keys its cost must carry and the values they may take. A workspace has one policy, " +
			"replaced whole on every apply, so manage it from one resource only; creating this resource replaces any " +
			"policy the workspace already has, and destroying it clears the rules. Costnative measures cost against " +
			"the policy and changes nothing in the cloud. A provider release without `allowed_tag_values` clears the " +
			"allowed values on its next apply, so upgrade every configuration that manages the policy before you set them. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("The workspace's ID: a workspace has one tag policy."),
			"workspace_id": workspaceIDAttribute(),
			"cost_report_id": schema.StringAttribute{
				Computed: true,
				Description: "The cost report listing cost that breaks a rule, by account. Saving the first rules " +
					"creates it; it is kept when the rules are cleared, and reused when rules are saved again. Null " +
					"before the first rules, or once the report is deleted, until the next save creates another.",
				PlanModifiers: []planmodifier.String{
					keepSeededReport{},
				},
			},
			"rules": schema.ListNestedAttribute{
				Optional: true,
				Description: "Rules in order. Rules add up: a cost row must carry the required keys of every rule that " +
					"applies to it. At most 20; with none, the workspace has no policy.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(tagPolicyMaxRules),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"provider_key": schema.StringAttribute{
							Optional: true,
							Description: "The provider whose cost the rule applies to, such as `aws`, `azure` or " +
								"`gcp`. Unset, the rule applies to every provider.",
							Validators: []validator.String{
								oneOf(validators.ProviderKeys()...),
							},
						},
						"account_ids": schema.SetAttribute{
							Optional:    true,
							ElementType: types.StringType,
							Description: "Account IDs as the provider writes them; the rule applies to cost of these accounts. " +
								"Unset, it applies to every account. One to 50.",
							Validators: []validator.Set{
								// An empty set would widen the rule to every account, which a list computed from
								// nothing never means.
								setvalidator.SizeBetween(1, tagPolicyMaxAccounts),
								setvalidator.ValueStringsAre(
									validators.UTF16LengthBetween(1, tagPolicyMaxAccountIDLength),
									notBlankValidator{},
								),
							},
						},
						"required_tag_keys": schema.SetAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "The tag keys a cost row the rule applies to must carry with a value, compared " +
								"case-sensitively. One to 20.",
							Validators: []validator.Set{
								setvalidator.SizeBetween(1, tagPolicyMaxKeys),
								setvalidator.ValueStringsAre(
									validators.UTF16LengthBetween(1, tagPolicyMaxKeyLength),
									notBlankValidator{},
								),
							},
						},
						"allowed_tag_values": schema.MapAttribute{
							Optional:    true,
							ElementType: types.SetType{ElemType: types.StringType},
							Description: "The only values a required key takes, by key, such as `{ environment = [\"prod\", " +
								"\"staging\"] }`. Values are compared case-sensitively, and cost with another value counts as " +
								"missing the key. A key left out takes any value. One to 50 values per key, each of up to 256 " +
								"characters, and up to 500 in the policy. Null for a restricted key keeps the values the policy " +
								"has, which only a token with `manageTagKeys` reads or changes.",
							Validators: []validator.Map{
								// The API answers a rule without values as none, so an empty map would never read back.
								mapvalidator.SizeAtLeast(1),
								mapvalidator.ValueSetsAre(
									setvalidator.SizeBetween(1, tagPolicyMaxValuesPerKey),
									setvalidator.ValueStringsAre(
										validators.UTF16LengthBetween(1, tagPolicyMaxValueLength),
										notBlankValidator{},
									),
								),
							},
						},
					},
				},
			},
		},
	}
}

func (r *TagPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TagPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	r.save(ctx, workspaceID, plan, &resp.Diagnostics, &resp.State, "Failed to create tag policy")
}

func (r *TagPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TagPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := state.ID.ValueString()
	policy, err := r.client.GetTagPolicy(ctx, workspaceID)
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read tag policy", err)
		return
	}

	mapTagPolicyToModel(workspaceID, policy, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *TagPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan TagPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	r.save(ctx, plan.ID.ValueString(), plan, &resp.Diagnostics, &resp.State, "Failed to update tag policy")
}

// Delete clears the rules: the policy is the workspace's and cannot be removed, only emptied. The
// report the first rules created stays, as the API keeps it.
func (r *TagPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TagPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.SetTagPolicy(ctx, state.ID.ValueString(), costnative.SetTagPolicyRequest{
		Rules: []costnative.TagPolicyRuleRequest{},
	})
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to clear tag policy", err)
	}
}

// ImportState takes the workspace's ID, which is the policy's.
func (r *TagPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, workspaceIDPrefix)
}

// save replaces the workspace's rules with the planned ones and writes the stored policy to state.
func (r *TagPolicyResource) save(
	ctx context.Context, workspaceID string, plan TagPolicyResourceModel, diags *diag.Diagnostics, state *tfsdk.State, summary string,
) {
	rules := make([]costnative.TagPolicyRuleRequest, 0, len(plan.Rules))
	for _, rule := range plan.Rules {
		request := costnative.TagPolicyRuleRequest{
			Provider:   knownAs[costnative.ProviderKey](rule.ProviderKey),
			AccountIDs: knownStrings(ctx, rule.AccountIDs, diags),
		}
		if keys := knownStrings(ctx, rule.RequiredTagKeys, diags); keys != nil {
			request.RequiredTagKeys = *keys
		}
		request.AllowedTagValues = allowedTagValuesRequest(ctx, rule.AllowedTagValues, diags)
		rules = append(rules, request)
	}
	if diags.HasError() {
		return
	}

	policy, err := r.client.SetTagPolicy(ctx, workspaceID, costnative.SetTagPolicyRequest{Rules: rules})
	if err != nil {
		apidiag.AddError(diags, summary, err)
		return
	}

	mapTagPolicyToModel(workspaceID, policy, &plan)
	diags.Append(state.Set(ctx, plan)...)
}

// mapTagPolicyToModel writes the stored policy of a workspace into the model. The answer does not name
// the workspace. A policy without rules leaves rules as the configuration has it, left out or empty.
func mapTagPolicyToModel(workspaceID string, p *costnative.TagPolicy, model *TagPolicyResourceModel) {
	model.ID = types.StringValue(workspaceID)
	model.WorkspaceID = types.StringValue(workspaceID)
	model.CostReportID = types.StringPointerValue(p.CostReportID)
	if model.Rules == nil && len(p.Rules) == 0 {
		return
	}

	model.Rules = make([]TagPolicyRuleModel, 0, len(p.Rules))
	for _, rule := range p.Rules {
		model.Rules = append(model.Rules, TagPolicyRuleModel{
			ProviderKey:      optionalString(rule.Provider),
			AccountIDs:       setOfStrings(rule.AccountIDs),
			RequiredTagKeys:  setOfStrings(rule.RequiredTagKeys),
			AllowedTagValues: allowedTagValues(rule.AllowedTagValues),
		})
	}
}

// allowedTagValuesRequest is the values of a rule as the API takes them, in key order so that one
// configuration always sends one body. A key whose set is null is sent without values, which keeps
// the ones a restricted key has.
func allowedTagValuesRequest(ctx context.Context, configured types.Map, diags *diag.Diagnostics) *[]costnative.TagPolicyAllowedValuesRequest {
	if configured.IsNull() || configured.IsUnknown() {
		return nil
	}
	byKey := map[string]types.Set{}
	diags.Append(configured.ElementsAs(ctx, &byKey, false)...)
	allowed := make([]costnative.TagPolicyAllowedValuesRequest, 0, len(byKey))
	for _, key := range slices.Sorted(maps.Keys(byKey)) {
		allowed = append(allowed, costnative.TagPolicyAllowedValuesRequest{
			TagKey: key,
			Values: knownStrings(ctx, byKey[key], diags),
		})
	}
	return &allowed
}

// allowedTagValues is the stored values by key, null when the rule has none. A restricted key whose
// values the token may not read has a null set.
func allowedTagValues(stored []costnative.TagPolicyAllowedValues) types.Map {
	elements := types.SetType{ElemType: types.StringType}
	if len(stored) == 0 {
		return types.MapNull(elements)
	}
	byKey := make(map[string]attr.Value, len(stored))
	for _, allowed := range stored {
		byKey[allowed.TagKey] = setOfStrings(allowed.Values)
	}
	return types.MapValueMust(elements, byKey)
}

// keepSeededReport plans the report an update leaves. The API keeps the report the first rules
// created and reuses it on every later save, so a known cost_report_id stays as it is and anything
// referring to it plans no change. With none yet, as before the first rules or after the report was
// deleted, the save may create one, so the value is left unknown.
type keepSeededReport struct{}

func (keepSeededReport) Description(context.Context) string {
	return "Keeps the report the policy already has."
}

func (m keepSeededReport) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (keepSeededReport) PlanModifyString(_ context.Context, req planmodifier.StringRequest, resp *planmodifier.StringResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() || req.StateValue.IsNull() || !req.PlanValue.IsUnknown() {
		// Creating, destroying, no report to keep, or nothing left to decide.
		return
	}
	resp.PlanValue = req.StateValue
}
