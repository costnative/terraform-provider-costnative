package resources

import (
	"context"
	"encoding/json"
	"io"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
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
	_ resource.Resource                   = &VirtualTagResource{}
	_ resource.ResourceWithConfigure      = &VirtualTagResource{}
	_ resource.ResourceWithModifyPlan     = &VirtualTagResource{}
	_ resource.ResourceWithImportState    = &VirtualTagResource{}
	_ resource.ResourceWithValidateConfig = &VirtualTagResource{}
)

type VirtualTagResource struct {
	managed
}

type VirtualTagResourceModel struct {
	ID              types.String                  `tfsdk:"id"`
	WorkspaceID     types.String                  `tfsdk:"workspace_id"`
	Key             types.String                  `tfsdk:"key"`
	Description     types.String                  `tfsdk:"description"`
	DefaultValue    types.String                  `tfsdk:"default_value"`
	ProviderTagKeys types.List                    `tfsdk:"provider_tag_keys"`
	Rules           []VirtualTagRuleModel         `tfsdk:"rules"`
	ValueMappings   []VirtualTagValueMappingModel `tfsdk:"value_mappings"`
	OwnerUserID     types.String                  `tfsdk:"owner_user_id"`
	CreatedAt       types.String                  `tfsdk:"created_at"`
}

type VirtualTagRuleModel struct {
	Value  types.String `tfsdk:"value"`
	Filter types.String `tfsdk:"filter"`
}

type VirtualTagValueMappingModel struct {
	Spellings []types.String `tfsdk:"spellings"`
	Value     types.String   `tfsdk:"value"`
}

// The API's limits on a virtual tag.
const (
	virtualTagMaxKeyLength         = 128
	virtualTagDescriptionMaxLength = 1000
	virtualTagMaxValueLength       = 256
	virtualTagMaxProviderKeys      = 10
	virtualTagMaxRules             = 50
	virtualTagMaxValueMappings     = 100
	virtualTagMaxSpellings         = 100
)

// virtualTagDescription matches a description the API stores as written. The API stores one that is
// empty or all whitespace as none, so letting one through would save the tag and then fail the apply
// as an inconsistent result. Its whitespace is .NET's: Unicode White_Space, which RE2's \s alone
// is not.
var virtualTagDescription = regexp.MustCompile(`[^\s\x{0B}\x{85}\p{Z}]`)

func NewVirtualTagResource() resource.Resource {
	return &VirtualTagResource{managed{name: "virtual_tag", needs: Needs{
		Create: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
		Read:   []costnative.APITokenCapability{costnative.APITokenCapabilityViewTags},
		Update: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
		Delete: []costnative.APITokenCapability{costnative.APITokenCapabilityManageTags},
		Conditional: []Conditional{{
			Capability: costnative.APITokenCapabilityViewCosts,
			Sent:       sentForCQL(path.MatchRoot("rules").AtAnyListIndex().AtName("filter")),
		}},
	}, filters: []path.Expression{path.MatchRoot("rules").AtAnyListIndex().AtName("filter")}}}
}

func (r *VirtualTagResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative virtual tag: a tag key whose value per cost row is that of the first " +
			"provider tag key the row carries, then the first rule whose filter matches, then the default. " +
			"It is evaluated when cost is read, so an edit applies to the next report. " +
			r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Virtual tag ID (vtag_...)."),
			"workspace_id": workspaceIDAttribute(),
			"key": schema.StringAttribute{
				Required:    true,
				Description: "The key reports group and filter by. Unique in the workspace, case-sensitively.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, virtualTagMaxKeyLength),
				},
			},
			"description": schema.StringAttribute{
				Optional: true,
				Description: "Virtual tag description, at most 1000 characters. Leave it unset for none: an empty " +
					"or whitespace-only value is refused.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, virtualTagDescriptionMaxLength),
					stringvalidator.RegexMatches(virtualTagDescription,
						"must not be blank; leave it unset for no description"),
				},
			},
			"owner_user_id": schema.StringAttribute{
				Optional: true,
				Description: "ID of the member answerable for the virtual tag, who must be able to view the workspace's " +
					"virtual tags. Unset, the tag has no owner; removing it clears the owner.",
				Validators: []validator.String{
					validators.TokenPrefix("usr_"),
				},
			},
			"default_value": schema.StringAttribute{
				Optional:    true,
				Description: "Value for rows no provider tag key or rule claims. Unset, such rows have an empty value.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, virtualTagMaxValueLength),
				},
			},
			"provider_tag_keys": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Provider tag keys read in order before any rule; the first a row carries gives its " +
					"value, so team and Team can be one tag. At most 10.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(virtualTagMaxProviderKeys),
				},
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"rules": schema.ListNestedAttribute{
				Optional: true,
				Description: "Rules in evaluation order; the first whose filter matches assigns its value. At most 50, with at most 50 " +
					"filter clauses across them. " +
					"A virtual tag needs at least one rule or one provider tag key.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(virtualTagMaxRules),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"value": schema.StringAttribute{
							Required:    true,
							Description: "The value a matching row gets.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(1, virtualTagMaxValueLength),
							},
						},
						"filter": schema.StringAttribute{
							Required: true,
							Description: "The cost filter as its JSON document (build it with jsonencode) or as CQL text, " +
								"as costnative_cost_report takes it. At least one clause and no OR: write each alternative as its own rule. " +
								"A clause may read another virtual tag of the workspace (field VirtualTag, tagKey its id) when that tag " +
								"reads none itself and no other tag reads this one, so nesting stays one level deep.",
						},
					},
				},
			},
			"value_mappings": schema.ListNestedAttribute{
				Optional: true,
				Description: "Spellings that read as one value, whether a provider tag key or a rule gave them, such as prod and prd " +
					"as production. Spellings compare without case and the API stores them lowercased; one spelling belongs to one entry. " +
					"At most 100 entries of at most 100 spellings.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(virtualTagMaxValueMappings),
					validators.UniqueSpellings("spellings"),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"spellings": schema.SetAttribute{
							Required:    true,
							ElementType: types.StringType,
							Description: "The spellings that read as value.",
							Validators: []validator.Set{
								setvalidator.SizeBetween(1, virtualTagMaxSpellings),
								setvalidator.ValueStringsAre(validators.UTF16LengthBetween(1, virtualTagMaxValueLength)),
							},
						},
						"value": schema.StringAttribute{
							Required:    true,
							Description: "The value they read as.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(1, virtualTagMaxValueLength),
							},
						},
					},
				},
			},
		},
	}
}

// ValidateConfig refuses a virtual tag that gives no row a value.
func (r *VirtualTagResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var keys, rules types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("provider_tag_keys"), &keys)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("rules"), &rules)...)
	if resp.Diagnostics.HasError() || keys.IsUnknown() || rules.IsUnknown() {
		return
	}
	if len(keys.Elements()) == 0 && len(rules.Elements()) == 0 {
		resp.Diagnostics.AddAttributeError(path.Root("rules"), "Nothing sets the tag",
			"A virtual tag needs at least one rule or one entry in provider_tag_keys.")
	}
}

func (r *VirtualTagResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan VirtualTagResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	collapsed := knownStrings(ctx, plan.ProviderTagKeys, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	tag, err := r.client.CreateVirtualTag(ctx, costnative.CreateVirtualTagRequest{
		WorkspaceID:     workspaceID,
		Key:             plan.Key.ValueString(),
		Description:     knownString(plan.Description),
		DefaultValue:    knownString(plan.DefaultValue),
		ProviderTagKeys: collapsed,
		Rules:           virtualTagRulesOf(plan.Rules),
		ValueMappings:   virtualTagValueMapOf(plan.ValueMappings),
		OwnerUserID:     knownString(plan.OwnerUserID),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create virtual tag", err)
		return
	}

	kept, diags := mapVirtualTagToModel(ctx, r.client, filterMemory{written: true}, tag, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, tag.ID, tag.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, tag.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *VirtualTagResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state VirtualTagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tag, err := r.client.GetVirtualTag(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read virtual tag", err)
		return
	}

	kept, diags := mapVirtualTagToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, tag, &state)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, tag.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *VirtualTagResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state VirtualTagResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateVirtualTagRequest{Key: changed(plan.Key, state.Key, knownString(plan.Key))}
	if !plan.Description.Equal(state.Description) {
		input.Description = orNull(knownString(plan.Description))
	}
	if !plan.DefaultValue.Equal(state.DefaultValue) {
		input.DefaultValue = orNull(knownString(plan.DefaultValue))
	}
	if !plan.ProviderTagKeys.Equal(state.ProviderTagKeys) {
		input.ProviderTagKeys = orEmpty(knownStrings(ctx, plan.ProviderTagKeys, &resp.Diagnostics))
	}
	if !reflect.DeepEqual(plan.Rules, state.Rules) {
		input.Rules = orEmpty(virtualTagRulesOf(plan.Rules))
	}
	if !reflect.DeepEqual(plan.ValueMappings, state.ValueMappings) {
		input.ValueMappings = orEmpty(virtualTagValueMapOf(plan.ValueMappings))
	}
	if !plan.OwnerUserID.Equal(state.OwnerUserID) {
		input.OwnerUserID = orNull(knownString(plan.OwnerUserID))
	}
	if resp.Diagnostics.HasError() {
		return
	}

	tag, err := r.client.UpdateVirtualTag(ctx, state.ID.ValueString(), input, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Virtual tag", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update virtual tag", err)
		return
	}

	kept, diags := mapVirtualTagToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, tag, &plan)
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, tag.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *VirtualTagResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state VirtualTagResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteVirtualTag(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Virtual tag", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete virtual tag", err)
	}
}

func (r *VirtualTagResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, virtualTagIDPrefix)
}

// virtualTagRulesOf is the rules as a request sends them, and nil while the configuration leaves them out.
func virtualTagRulesOf(rules []VirtualTagRuleModel) *[]costnative.VirtualTagRuleRequest {
	if rules == nil {
		return nil
	}
	out := make([]costnative.VirtualTagRuleRequest, 0, len(rules))
	for _, rule := range rules {
		out = append(out, costnative.VirtualTagRuleRequest{Value: rule.Value.ValueString(), Filter: rule.Filter.ValueString()})
	}
	return &out
}

func virtualTagValueMapOf(mappings []VirtualTagValueMappingModel) *[]costnative.VirtualTagValueMappingRequest {
	if mappings == nil {
		return nil
	}
	out := make([]costnative.VirtualTagValueMappingRequest, 0, len(mappings))
	for _, mapping := range mappings {
		spellings := make([]string, 0, len(mapping.Spellings))
		for _, spelling := range mapping.Spellings {
			spellings = append(spellings, spelling.ValueString())
		}
		out = append(out, costnative.VirtualTagValueMappingRequest{Spellings: spellings, Value: mapping.Value.ValueString()})
	}
	return &out
}

// valueMappingsModelOf writes the stored value mappings into the model. The API lowercases each spelling, so a
// configured spelling equal to a stored one but for case is kept as configured, which plans no change that
// is not one.
func valueMappingsModelOf(stored []costnative.VirtualTagValueMapping, configured []VirtualTagValueMappingModel) []VirtualTagValueMappingModel {
	if len(stored) == 0 && configured == nil {
		return nil
	}
	out := make([]VirtualTagValueMappingModel, 0, len(stored))
	for i, mapping := range stored {
		var written []types.String
		if i < len(configured) {
			written = configured[i].Spellings
		}
		spellings := make([]types.String, 0, len(mapping.Spellings))
		for _, spelling := range mapping.Spellings {
			kept := types.StringValue(spelling)
			for _, w := range written {
				if strings.EqualFold(w.ValueString(), spelling) {
					kept = w
				}
			}
			spellings = append(spellings, kept)
		}
		out = append(out, VirtualTagValueMappingModel{Spellings: spellings, Value: types.StringValue(mapping.Value)})
	}
	return out
}

// mapVirtualTagToModel writes the stored tag into the model. A filter the API returns in a
// different form that means the same keeps the configured string, and an unset list stays unset while
// the API holds none, so neither plans a change that is not one.
func mapVirtualTagToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, t *costnative.VirtualTag, model *VirtualTagResourceModel,
) (filterRecord, diag.Diagnostics) {
	model.ID = types.StringValue(t.ID)
	model.WorkspaceID = types.StringValue(t.WorkspaceID)
	model.Key = types.StringValue(t.Key)
	model.Description = types.StringPointerValue(t.Description)
	model.DefaultValue = types.StringPointerValue(t.DefaultValue)
	model.OwnerUserID = types.StringPointerValue(t.OwnerUserID)
	model.CreatedAt = timeText(t.CreatedAt)

	var diags diag.Diagnostics
	kept := filterRecord{}
	if len(t.ProviderTagKeys) == 0 && model.ProviderTagKeys.IsNull() {
		model.ProviderTagKeys = types.ListNull(types.StringType)
	} else {
		var listDiags diag.Diagnostics
		model.ProviderTagKeys, listDiags = types.ListValueFrom(ctx, types.StringType, t.ProviderTagKeys)
		diags.Append(listDiags...)
	}

	rules := make([]VirtualTagRuleModel, 0, len(t.Rules))
	for i, rule := range t.Rules {
		configured := types.StringNull()
		if i < len(model.Rules) {
			configured = model.Rules[i].Filter
		}
		filter, err := memory.keepConfiguredFilter(ctx, client, configured, &rule.Filter, kept)
		if err != nil {
			apidiag.AddError(&diags, "Failed to compare a virtual tag rule filter", err)
			return kept, diags
		}
		rules = append(rules, VirtualTagRuleModel{Value: types.StringValue(rule.Value), Filter: filter})
	}
	if model.Rules != nil || len(rules) > 0 {
		model.Rules = rules
	}
	model.ValueMappings = valueMappingsModelOf(t.ValueMappings, model.ValueMappings)

	return kept, diags
}

// asJSONEncodeWrites spells a stored JSON filter as Terraform's jsonencode spells the same value:
// members sorted by name, no whitespace, and only <, >, &, U+2028 and U+2029 escaped, which is how
// encoding/json writes it too. The API writes a clause's tagKey after its values and escapes every
// character outside ASCII, and an import has no configuration to keep, so without this an import into
// a configuration that builds the filter with jsonencode plans an update of a filter that did not
// change. Text that is not JSON is returned as it is.
func asJSONEncodeWrites(stored string) string {
	decoder := json.NewDecoder(strings.NewReader(stored))
	// Numbers keep their exact text rather than passing through a float64.
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) == nil && decoder.Decode(new(any)) == io.EOF {
		if spelled, err := json.Marshal(value); err == nil {
			return string(spelled)
		}
	}
	return stored
}

// isCQL reports whether a filter is written as CQL, which the API translates, rather than as its
// JSON document.
func isCQL(filter string) bool {
	trimmed := strings.TrimSpace(filter)
	return trimmed != "" && trimmed[0] != '[' && trimmed[0] != '{'
}

// filterClause is one clause of a JSON cost filter, holding only the members the API reads.
type filterClause struct {
	Field    string
	Operator string
	Values   []string
	TagKey   *string
}

// sameFilter reports whether two JSON cost filters mean the same filter to the API. The API matches
// member names exactly and skips any it does not know, reads field and operator values in any case,
// one group wrapped in anyOf as the bare array it stores, absent or null values as none, and a null
// tag key as none, and answers one canonical document; comparing the text or the JSON would count a
// filter it accepted as a change and fail the create that sent it. Values and tag keys are kept as
// sent, so they compare exactly and in order. Text that does not read as a filter is compared as
// text.
func sameFilter(a, b string) bool {
	x, okX := readFilter(a)
	y, okY := readFilter(b)
	if !okX || !okY {
		return a == b
	}
	return slices.EqualFunc(x, y, func(g, h []filterClause) bool {
		return slices.EqualFunc(g, h, func(c, d filterClause) bool {
			return strings.EqualFold(c.Field, d.Field) &&
				strings.EqualFold(c.Operator, d.Operator) &&
				slices.Equal(c.Values, d.Values) &&
				(c.TagKey == nil) == (d.TagKey == nil) &&
				(c.TagKey == nil || *c.TagKey == *d.TagKey)
		})
	})
}

func readFilter(text string) ([][]filterClause, bool) {
	trimmed := strings.TrimSpace(text)
	var groups [][]map[string]json.RawMessage
	if strings.HasPrefix(trimmed, "{") {
		var document map[string]json.RawMessage
		if json.Unmarshal([]byte(trimmed), &document) != nil ||
			!readMember(document, "anyOf", &groups) || groups == nil {
			return nil, false
		}
	} else {
		var group []map[string]json.RawMessage
		if json.Unmarshal([]byte(trimmed), &group) != nil {
			return nil, false
		}
		groups = [][]map[string]json.RawMessage{group}
	}

	filter := make([][]filterClause, len(groups))
	for i, group := range groups {
		filter[i] = make([]filterClause, len(group))
		for j, members := range group {
			clause := &filter[i][j]
			if !readMember(members, "field", &clause.Field) ||
				!readMember(members, "operator", &clause.Operator) ||
				!readMember(members, "values", &clause.Values) ||
				!readMember(members, "tagKey", &clause.TagKey) {
				return nil, false
			}
		}
	}
	return filter, true
}

// readMember decodes the member named exactly name into target, and leaves target as it is when
// there is none. Decoding into a struct would also take a member named in another case, which the
// API skips, and so count a filter it stored without that member as a change.
func readMember(members map[string]json.RawMessage, name string, target any) bool {
	raw, ok := members[name]
	return !ok || json.Unmarshal(raw, target) == nil
}
