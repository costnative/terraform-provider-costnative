package resources

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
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
	_ resource.Resource                   = &LookupTableResource{}
	_ resource.ResourceWithConfigure      = &LookupTableResource{}
	_ resource.ResourceWithModifyPlan     = &LookupTableResource{}
	_ resource.ResourceWithImportState    = &LookupTableResource{}
	_ resource.ResourceWithValidateConfig = &LookupTableResource{}
)

// LookupTableResource manages a lookup table: per key of one cost row field, a value for each
// of its columns, which reports, filters and rules read like any other dimension.
//
// Lookups are read at query time, so applying a change restates every past month that reads the
// table, as an allocation rule change does.
type LookupTableResource struct {
	managed
}

type LookupTableResourceModel struct {
	ID          types.String              `tfsdk:"id"`
	WorkspaceID types.String              `tfsdk:"workspace_id"`
	Name        types.String              `tfsdk:"name"`
	KeyField    types.String              `tfsdk:"key_field"`
	KeyTagKey   types.String              `tfsdk:"key_tag_key"`
	Columns     []LookupTableColumnModel  `tfsdk:"columns"`
	Filter      types.String              `tfsdk:"filter"`
	Entries     []LookupTableEntryModel   `tfsdk:"entries"`
	Patterns    []LookupTablePatternModel `tfsdk:"patterns"`
	CreatedAt   types.String              `tfsdk:"created_at"`
}

type LookupTableColumnModel struct {
	Name         types.String `tfsdk:"name"`
	DefaultValue types.String `tfsdk:"default_value"`
	PreferTagKey types.String `tfsdk:"prefer_tag_key"`
}

// LookupTableEntryModel is an entry, its values by the name of their column.
type LookupTableEntryModel struct {
	Key       types.String            `tfsdk:"key"`
	Values    map[string]types.String `tfsdk:"values"`
	StartDate types.String            `tfsdk:"start_date"`
	EndDate   types.String            `tfsdk:"end_date"`
}

type LookupTablePatternModel struct {
	Pattern   types.String            `tfsdk:"pattern"`
	Values    map[string]types.String `tfsdk:"values"`
	StartDate types.String            `tfsdk:"start_date"`
	EndDate   types.String            `tfsdk:"end_date"`
}

// The API's limits on a lookup table.
const (
	lookupTableMaxNameLength       = 100
	lookupTableMaxColumns          = 5
	lookupTableMaxColumnNameLength = 64
	lookupTableMaxEntries          = 10_000
	lookupTableMaxKeyLength        = 256
	lookupTableMaxValueLength      = 256
	lookupTableMaxPatterns         = 100
	lookupTableMaxPatternLength    = 256
)

// lookupTableKeyFields are the cost row fields a table may be keyed on.
var lookupTableKeyFields = []costnative.LookupTableKeyField{
	costnative.LookupTableKeyFieldSubAccount,
	costnative.LookupTableKeyFieldBillingAccount,
	costnative.LookupTableKeyFieldServiceName,
	costnative.LookupTableKeyFieldServiceCategory,
	costnative.LookupTableKeyFieldRegion,
	costnative.LookupTableKeyFieldResourceGroup,
	costnative.LookupTableKeyFieldCluster,
	costnative.LookupTableKeyFieldNamespace,
	costnative.LookupTableKeyFieldTag,
}

func NewLookupTableResource() resource.Resource {
	return &LookupTableResource{managed{name: "lookup_table", needs: Needs{
		Create:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Read:        []costnative.APITokenCapability{costnative.APITokenCapabilityViewCostAllocation},
		Update:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Delete:      []costnative.APITokenCapability{costnative.APITokenCapabilityManageCostAllocation},
		Conditional: []Conditional{{Capability: costnative.APITokenCapabilityViewCosts, Sent: sentForCQL(path.MatchRoot("filter"))}},
	}, filters: []path.Expression{path.MatchRoot("filter")}}}
}

func (r *LookupTableResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	date := []validator.String{validators.Date()}
	lastDay := []validator.String{validators.Date(), validators.NotBefore("start_date")}
	tagKey := []validator.String{validators.UTF16LengthBetween(1, costReportMaxGroupingKeyLength), notBlankValidator{}}
	values := schema.MapAttribute{
		Required:    true,
		ElementType: types.StringType,
		Description: "The value of every column, by the column's name. None may be empty.",
		Validators: []validator.Map{
			mapvalidator.NoNullValues(),
			mapvalidator.ValueStringsAre(validators.UTF16LengthBetween(1, lookupTableMaxValueLength)),
		},
	}
	resp.Schema = schema.Schema{
		Description: "Manages a Costnative lookup table: per key of one cost row field, such as an account " +
			"or a service, a value for each of its columns, which reports, filters and allocation rules read like any " +
			"other dimension. " + r.needs.sentence(),
		Attributes: map[string]schema.Attribute{
			"id":           idAttribute("Lookup table ID (alk_...)."),
			"workspace_id": workspaceIDAttribute(),
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Table name, 1 to 100 characters, unique in the workspace.",
				Validators: []validator.String{
					validators.UTF16LengthBetween(1, lookupTableMaxNameLength),
					notBlankValidator{},
				},
			},
			"key_field": schema.StringAttribute{
				Required: true,
				Description: "The cost row field looked up: `subAccount`, `billingAccount`, `serviceName`, `serviceCategory`, " +
					"`region`, `resourceGroup`, `cluster`, `namespace` or `tag`.",
				Validators: []validator.String{
					oneOf(lookupTableKeyFields...),
				},
			},
			"key_tag_key": schema.StringAttribute{
				Optional:    true,
				Description: "The tag key looked up; required when `key_field` is `tag`, refused otherwise.",
				Validators:  tagKey,
			},
			"columns": schema.ListNestedAttribute{
				Required: true,
				Description: "The table's columns, one to five. Renaming one renames it in the `values` of every entry and pattern. " +
					"While `entries` is omitted, adding, renaming or removing a column of a table that has entries is refused.",
				Validators: []validator.List{
					listvalidator.SizeBetween(1, lookupTableMaxColumns),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:    true,
							Description: "Column name, unique in the table; reports group and filter by it.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(1, lookupTableMaxColumnNameLength),
							},
						},
						"default_value": schema.StringAttribute{
							Required: true,
							Description: "The value a row takes when no entry is in force for its key on its day, or when it is " +
								"outside the table's filter.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(0, lookupTableMaxValueLength),
							},
						},
						"prefer_tag_key": schema.StringAttribute{
							Optional:    true,
							Description: "A tag key whose non-empty value a row keeps for this column ahead of any entry.",
							Validators:  tagKey,
						},
					},
				},
			},
			"filter": schema.StringAttribute{
				Optional: true,
				Description: "The rows the table applies to, as the cost filter's JSON document (build it with jsonencode) or " +
					"as CQL text, reading only the provider and the key fields, at most five clauses. Omitted, the table applies " +
					"to every row.",
				// The API refuses blank text; removing the attribute is how the filter is cleared.
				Validators: []validator.String{stringvalidator.RegexMatches(notBlank, "must name at least one clause")},
			},
			"entries": schema.ListNestedAttribute{
				Optional: true,
				Description: "The table's entries, at most 10,000; a list such as " +
					"[for row in csvdecode(file(\"owners.csv\")) : { key = row.service, values = { team = row.team } }] reads them from a " +
					"CSV file. A key holds one entry on any day: dated entries of one key may not overlap. Omitted, Terraform " +
					"leaves the entries to whoever manages them, such as the console's CSV upload; an empty list removes them all.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(lookupTableMaxEntries),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Required:    true,
							Description: "The key field's value the entry is for.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(1, lookupTableMaxKeyLength),
							},
						},
						"values": values,
						"start_date": schema.StringAttribute{
							Optional:    true,
							Description: "The first day the entry is in force, as YYYY-MM-DD; omitted for every day before its end.",
							Validators:  date,
						},
						"end_date": schema.StringAttribute{
							Optional:    true,
							Description: "The last day the entry is in force, itself included, as YYYY-MM-DD; omitted for no end.",
							Validators:  lastDay,
						},
					},
				},
			},
			"patterns": schema.ListNestedAttribute{
				Optional: true,
				Description: "Values for the keys no entry in force names, at most 100: such a key takes the first pattern in " +
					"force, in this order, that matches it. The same expression may be listed twice only with dates that do " +
					"not overlap. Terraform manages the patterns even when this is omitted, unlike the entries: omitted or " +
					"empty, the table holds none, and a plan shows the removal of any added in the console or over the API.",
				Validators: []validator.List{
					listvalidator.SizeAtMost(lookupTableMaxPatterns),
				},
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"pattern": schema.StringAttribute{
							Required: true,
							Description: "A regular expression in RE2 syntax, matched anywhere in the key and case-sensitive: start it " +
								"with ^ to match from the key's first character, and with (?i) to ignore case.",
							Validators: []validator.String{
								validators.UTF16LengthBetween(1, lookupTableMaxPatternLength),
								validators.Regexp(),
							},
						},
						"values": values,
						"start_date": schema.StringAttribute{
							Optional:    true,
							Description: "The first day the pattern is in force, as YYYY-MM-DD; omitted for every day before its end.",
							Validators:  date,
						},
						"end_date": schema.StringAttribute{
							Optional:    true,
							Description: "The last day the pattern is in force, itself included, as YYYY-MM-DD; omitted for no end.",
							Validators:  lastDay,
						},
					},
				},
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Creation timestamp.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *LookupTableResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan LookupTableResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	workspaceID := workspaceFor(r.client, plan.WorkspaceID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	lookup, err := r.client.CreateLookupTable(ctx, costnative.CreateLookupTableRequest{
		WorkspaceID: workspaceID,
		Name:        plan.Name.ValueString(),
		KeyField:    costnative.LookupTableKeyField(plan.KeyField.ValueString()),
		KeyTagKey:   knownString(plan.KeyTagKey),
		Columns:     lookupTableColumnsOf(plan.Columns),
		Filter:      knownString(plan.Filter),
		Entries:     lookupTableEntriesOf(plan.Entries),
		Patterns:    lookupTablePatternsOf(plan.Patterns),
	})
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to create lookup table", err)
		return
	}

	kept, diags := mapLookupTableToModel(ctx, r.client, filterMemory{written: true}, lookup, &plan)
	if diags.HasError() {
		createdButUnmapped(ctx, resp, lookup.ID, lookup.WorkspaceID, diags)
		return
	}
	resp.Diagnostics.Append(diags...)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, lookup.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *LookupTableResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state LookupTableResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lookup, err := r.client.GetLookupTable(ctx, state.ID.ValueString())
	if costnative.IsNotFound(err) {
		r.readNotFound(ctx, state.ID, state.WorkspaceID, resp)
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read lookup table", err)
		return
	}

	kept, diags := mapLookupTableToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics)}, lookup, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, lookup.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *LookupTableResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state LookupTableResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := costnative.UpdateLookupTableRequest{
		Name:     changed(plan.Name, state.Name, knownString(plan.Name)),
		KeyField: changed(plan.KeyField, state.KeyField, knownAs[costnative.LookupTableKeyField](plan.KeyField)),
	}
	if !plan.KeyTagKey.Equal(state.KeyTagKey) {
		input.KeyTagKey = orNull(knownString(plan.KeyTagKey))
	}
	if !plan.Filter.Equal(state.Filter) {
		input.Filter = orNull(knownString(plan.Filter))
	}
	if !reflect.DeepEqual(plan.Columns, state.Columns) {
		input.Columns = costnative.Ptr(lookupTableColumnsOf(plan.Columns))
	}
	// The values name their columns, so a column added, renamed or removed changes every row and sends them
	// all beside it, as the API asks, while one that only moves sends none. Entries the configuration leaves
	// out belong to whoever manages them, so they are never emptied.
	entries := lookupTableEntriesOf(plan.Entries)
	if entries != nil && !reflect.DeepEqual(entries, lookupTableEntriesOf(state.Entries)) {
		input.Entries = entries
	}
	patterns := lookupTablePatternsOf(plan.Patterns)
	if !reflect.DeepEqual(patterns, lookupTablePatternsOf(state.Patterns)) {
		if patterns == nil {
			patterns = &[]costnative.LookupTablePatternRequest{}
		}
		input.Patterns = patterns
	}

	lookup, err := r.client.UpdateLookupTable(ctx, state.ID.ValueString(), input, ifMatch(ctx, req.Private, &resp.Diagnostics))
	if changedOutsideTerraform(err, &resp.Diagnostics, "Lookup table", false) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to update lookup table", err)
		return
	}

	kept, diags := mapLookupTableToModel(ctx, r.client, filterMemory{record: getFilterRecord(ctx, req.Private, &resp.Diagnostics), written: true}, lookup, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
	resp.Diagnostics.Append(setETag(ctx, resp.Private, lookup.ETag)...)
	resp.Diagnostics.Append(setFilterRecord(ctx, resp.Private, kept)...)
}

func (r *LookupTableResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state LookupTableResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteLookupTable(ctx, state.ID.ValueString(), ifMatch(ctx, req.Private, &resp.Diagnostics))
	if costnative.IsNotFound(err) {
		r.deleteNotFound(ctx, state.ID, state.WorkspaceID, &resp.Diagnostics)
		return
	}
	if changedOutsideTerraform(err, &resp.Diagnostics, "Lookup table", true) {
		return
	}
	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to delete lookup table", err)
	}
}

// ImportState imports a table that manages its entries, so they are read into state.
func (r *LookupTableResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importByID(ctx, req, resp, "alk_")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("entries"), []LookupTableEntryModel{})...)
}

func lookupTableColumnsOf(columns []LookupTableColumnModel) []costnative.LookupTableColumnRequest {
	out := make([]costnative.LookupTableColumnRequest, 0, len(columns))
	for _, c := range columns {
		out = append(out, costnative.LookupTableColumnRequest{
			Name:         c.Name.ValueString(),
			DefaultValue: c.DefaultValue.ValueString(),
			PreferTagKey: knownString(c.PreferTagKey),
		})
	}
	return out
}

// lookupTableEntriesOf is the entries as a request sends them, and nil while the configuration
// leaves them out.
func lookupTableEntriesOf(entries []LookupTableEntryModel) *[]costnative.LookupTableEntryRequest {
	if entries == nil {
		return nil
	}
	out := make([]costnative.LookupTableEntryRequest, 0, len(entries))
	for _, e := range entries {
		out = append(out, costnative.LookupTableEntryRequest{
			Key:       e.Key.ValueString(),
			Values:    lookupTableValuesOf(e.Values),
			StartDate: knownString(e.StartDate),
			EndDate:   knownString(e.EndDate),
		})
	}
	return &out
}

func lookupTablePatternsOf(patterns []LookupTablePatternModel) *[]costnative.LookupTablePatternRequest {
	if patterns == nil {
		return nil
	}
	out := make([]costnative.LookupTablePatternRequest, 0, len(patterns))
	for _, p := range patterns {
		out = append(out, costnative.LookupTablePatternRequest{
			Pattern:   p.Pattern.ValueString(),
			Values:    lookupTableValuesOf(p.Values),
			StartDate: knownString(p.StartDate),
			EndDate:   knownString(p.EndDate),
		})
	}
	return &out
}

// lookupTableValuesOf is a row's values under the names the API stores the columns by, which it trims.
func lookupTableValuesOf(byColumn map[string]types.String) map[string]string {
	values := make(map[string]string, len(byColumn))
	for column, value := range byColumn {
		values[strings.TrimSpace(column)] = value.ValueString()
	}
	return values
}

// lookupTableValuesByColumn is a stored row's values under the configured spelling of the columns.
func lookupTableValuesByColumn(columns []LookupTableColumnModel, values map[string]string) map[string]types.String {
	byColumn := make(map[string]types.String, len(values))
	for _, column := range columns {
		name := column.Name.ValueString()
		if value, ok := values[strings.TrimSpace(name)]; ok {
			byColumn[name] = types.StringValue(value)
		}
	}
	return byColumn
}

// ValidateConfig refuses at plan what the API refuses at apply: a tag key on a table keyed on
// anything but a tag, a tag table without one, and values that do not name every column once.
func (r *LookupTableResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var keyField, keyTagKey types.String
	var columns, entries, patterns types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("key_field"), &keyField)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("key_tag_key"), &keyTagKey)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("columns"), &columns)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("entries"), &entries)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("patterns"), &patterns)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !keyField.IsUnknown() && !keyField.IsNull() && !keyTagKey.IsUnknown() {
		tagKeyed := keyField.ValueString() == string(costnative.LookupTableKeyFieldTag)
		switch {
		case tagKeyed && keyTagKey.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root("key_tag_key"), "Missing tag key",
				"A table keyed on tag needs key_tag_key, the tag key it looks up.")
		case !tagKeyed && !keyTagKey.IsNull():
			resp.Diagnostics.AddAttributeError(path.Root("key_tag_key"), "Unexpected tag key",
				"Only a table keyed on tag names key_tag_key; remove it or set key_field to tag.")
		}
	}

	if names, known := lookupTableColumnNames(columns); known {
		checkLookupTableValues(path.Root("entries"), entries, names, &resp.Diagnostics)
		checkLookupTableValues(path.Root("patterns"), patterns, names, &resp.Diagnostics)
	}
}

// lookupTableColumnNames is the configured columns' names, and false while one is not known.
func lookupTableColumnNames(columns types.List) ([]string, bool) {
	if columns.IsNull() || columns.IsUnknown() {
		return nil, false
	}
	names := make([]string, 0, len(columns.Elements()))
	for _, element := range columns.Elements() {
		column, ok := element.(types.Object)
		if !ok {
			return nil, false
		}
		name, ok := column.Attributes()["name"].(types.String)
		if !ok || name.IsNull() || name.IsUnknown() {
			return nil, false
		}
		names = append(names, name.ValueString())
	}
	return names, true
}

// checkLookupTableValues adds an error for the first of rows, the entries or the patterns at p, whose
// values leave a column out or name one the table does not have. One wrong name in a table read from a file
// is wrong in every row, so the rows after it are left alone.
func checkLookupTableValues(p path.Path, rows types.List, columns []string, diags *diag.Diagnostics) {
	for i, element := range rows.Elements() {
		row, ok := element.(types.Object)
		if !ok {
			continue
		}
		values, ok := row.Attributes()["values"].(types.Map)
		if !ok || values.IsNull() || values.IsUnknown() {
			continue
		}
		named := values.Elements()
		var problems []string
		for _, column := range columns {
			if _, ok := named[column]; !ok {
				problems = append(problems, fmt.Sprintf("it has no value for the column %q", column))
			}
		}
		for _, name := range slices.Sorted(maps.Keys(named)) {
			if !slices.Contains(columns, name) {
				problems = append(problems, fmt.Sprintf("the table has no column %q", name))
			}
		}
		if len(problems) > 0 {
			diags.AddAttributeError(p.AtListIndex(i).AtName("values"), "Values that do not match the columns",
				"Give every column one value, by the column's name: "+strings.Join(problems, ", ")+".")
			return
		}
	}
}

// mapLookupTableToModel writes the stored table into the model. The API returns the filter as
// its JSON document, so a configured filter that means the stored one is kept as written. Entries
// are read only while the model manages them: a configuration that leaves them out keeps them out
// of state, whatever the table holds. Patterns are always read, so any the configuration does not
// name show as a change; a table without them keeps an omitted list omitted.
func mapLookupTableToModel(
	ctx context.Context, client *costnative.Client, memory filterMemory, lookup *costnative.LookupTable, model *LookupTableResourceModel,
) (filterRecord, diag.Diagnostics) {
	var diags diag.Diagnostics
	kept := filterRecord{}
	filter, err := memory.keepConfiguredFilter(ctx, client, model.Filter, lookup.Filter, kept)
	if err != nil {
		apidiag.AddError(&diags, "Failed to compare the lookup table filter", err)
		return kept, diags
	}

	model.ID = types.StringValue(lookup.ID)
	model.WorkspaceID = types.StringValue(lookup.WorkspaceID)
	model.Name = sameTrimmed(model.Name, lookup.Name)
	model.KeyField = types.StringValue(string(lookup.KeyField))
	model.KeyTagKey = types.StringPointerValue(lookup.KeyTagKey)
	model.Filter = filter
	model.CreatedAt = timeText(lookup.CreatedAt)

	configured := model.Columns
	model.Columns = make([]LookupTableColumnModel, 0, len(lookup.Columns))
	for i, c := range lookup.Columns {
		name := types.StringValue(c.Name)
		if i < len(configured) {
			name = sameTrimmed(configured[i].Name, c.Name)
		}
		model.Columns = append(model.Columns, LookupTableColumnModel{
			Name:         name,
			DefaultValue: types.StringValue(c.DefaultValue),
			PreferTagKey: types.StringPointerValue(c.PreferTagKey),
		})
	}

	if model.Entries != nil {
		model.Entries = make([]LookupTableEntryModel, 0, len(lookup.Entries))
		for _, e := range lookup.Entries {
			model.Entries = append(model.Entries, LookupTableEntryModel{
				Key:       types.StringValue(e.Key),
				Values:    lookupTableValuesByColumn(model.Columns, e.Values),
				StartDate: types.StringPointerValue(e.StartDate),
				EndDate:   types.StringPointerValue(e.EndDate),
			})
		}
	}
	if model.Patterns != nil || len(lookup.Patterns) > 0 {
		model.Patterns = make([]LookupTablePatternModel, 0, len(lookup.Patterns))
		for _, p := range lookup.Patterns {
			model.Patterns = append(model.Patterns, LookupTablePatternModel{
				Pattern:   types.StringValue(p.Pattern),
				Values:    lookupTableValuesByColumn(model.Columns, p.Values),
				StartDate: types.StringPointerValue(p.StartDate),
				EndDate:   types.StringPointerValue(p.EndDate),
			})
		}
	}
	return kept, diags
}
