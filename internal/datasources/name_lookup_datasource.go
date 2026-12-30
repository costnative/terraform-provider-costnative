package datasources

import (
	"context"
	"fmt"
	"iter"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// found is one object a lookup read: its ID, its name, the workspace it is in, and the attributes beyond
// them its kind adds.
type found struct {
	id          string
	name        types.String
	workspaceID string
	extra       map[string]attr.Value
}

// lookupKind is what tells one name-lookup data source from another: its kind's names, and how it reads
// the kind by ID and by name.
type lookupKind struct {
	typeName    string // "cost_report"
	noun, nouns string // "cost report", "cost reports"
	idPrefix    string // "crp_"
	capability  costnative.APITokenCapability
	// workspace is false for an organization-wide kind, which has no workspace_id.
	workspace bool
	// needs, when set, replaces the description's sentence naming the capability the token needs.
	needs string
	// note ends the description, when anything is left to say.
	note  string
	extra map[string]schema.Attribute
	// byID reads the object; byName lists the objects whose name equals the one given, case included.
	byID   func(ctx context.Context, c *costnative.Client, id string) (found, error)
	byName func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error)
}

func byID[T any](
	get func(*costnative.Client, context.Context, string, ...costnative.RequestOption) (*T, error), toFound func(T) found,
) func(context.Context, *costnative.Client, string) (found, error) {
	return func(ctx context.Context, c *costnative.Client, id string) (found, error) {
		object, err := get(c, ctx, id)
		if err != nil {
			return found{}, err
		}
		return toFound(*object), nil
	}
}

// named keeps the objects of a listing whose name equals name exactly. The API's search matches every
// word in any order, case ignored, so it narrows the pages and this comparison decides.
func named[T any](name string, objects iter.Seq2[T, error], toFound func(T) found) ([]found, error) {
	var out []found
	for object, err := range objects {
		if err != nil {
			return nil, err
		}
		if match := toFound(object); match.name.ValueString() == name {
			out = append(out, match)
		}
	}
	return out, nil
}

func folderFound(f costnative.Folder) found {
	return found{id: f.ID, name: types.StringValue(f.Name), workspaceID: f.WorkspaceID,
		extra: map[string]attr.Value{"parent_folder_id": optionalString(f.ParentFolderID)}}
}

func savedFilterFound(f costnative.SavedFilter) found {
	return found{id: f.ID, name: types.StringValue(f.Name), workspaceID: f.WorkspaceID,
		extra: map[string]attr.Value{"filter": types.StringValue(f.Filter)}}
}

func segmentFound(s costnative.Segment) found {
	return found{id: s.ID, name: optionalString(s.Name), workspaceID: s.WorkspaceID,
		extra: map[string]attr.Value{"is_shared": types.BoolValue(s.IsShared)}}
}

func costReportFound(c costnative.CostReport) found {
	return found{id: c.ID, name: types.StringValue(c.Name), workspaceID: c.WorkspaceID}
}

func dashboardFound(d costnative.Dashboard) found {
	return found{id: d.ID, name: types.StringValue(d.Name), workspaceID: d.WorkspaceID}
}

func businessMetricFound(b costnative.BusinessMetric) found {
	return found{id: b.ID, name: types.StringValue(b.Name), workspaceID: b.WorkspaceID}
}

func costAdjustmentFound(c costnative.CostAdjustment) found {
	return found{id: c.ID, name: types.StringValue(c.Name)}
}

func notificationChannelFound(n costnative.NotificationChannel) found {
	return found{id: n.ID, name: types.StringValue(n.Name)}
}

func teamFound(t costnative.Team) found { return found{id: t.ID, name: types.StringValue(t.Name)} }

var lookupKinds = []lookupKind{
	{
		typeName: "folder", noun: "folder", nouns: "folders", idPrefix: "fld_",
		capability: costnative.APITokenCapabilityViewCostReports, workspace: true,
		note: " A subfolder is found by its own name wherever it sits.",
		extra: map[string]schema.Attribute{"parent_folder_id": schema.StringAttribute{Computed: true,
			Description: "ID of the folder this one sits in. Null for a top-level folder."}},
		byID: byID((*costnative.Client).GetFolder, folderFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllFolders(ctx, costnative.ListFoldersParams{WorkspaceID: workspace, Search: name}), folderFound)
		},
	},
	{
		typeName: "cost_report", noun: "cost report", nouns: "cost reports", idPrefix: "crp_",
		capability: costnative.APITokenCapabilityViewCostReports, workspace: true,
		byID: byID((*costnative.Client).GetCostReport, costReportFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllCostReports(ctx, costnative.ListCostReportsParams{WorkspaceID: workspace, Search: name}), costReportFound)
		},
	},
	{
		typeName: "dashboard", noun: "dashboard", nouns: "dashboards", idPrefix: "dsh_",
		capability: costnative.APITokenCapabilityViewDashboards, workspace: true,
		byID: byID((*costnative.Client).GetDashboard, dashboardFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllDashboards(ctx, costnative.ListDashboardsParams{WorkspaceID: workspace, Search: name}), dashboardFound)
		},
	},
	{
		typeName: "saved_filter", noun: "saved filter", nouns: "saved filters", idPrefix: "flt_",
		capability: costnative.APITokenCapabilityViewCostReports, workspace: true,
		extra: map[string]schema.Attribute{"filter": schema.StringAttribute{Computed: true,
			Description: "The saved filter's filter expression."}},
		byID: byID((*costnative.Client).GetSavedFilter, savedFilterFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllSavedFilters(ctx, costnative.ListSavedFiltersParams{WorkspaceID: workspace, Search: name}), savedFilterFound)
		},
	},
	{
		typeName: "segment", noun: "segment", nouns: "segments", idPrefix: "seg_",
		capability: costnative.APITokenCapabilityViewCostAllocation, workspace: true,
		note: " It finds a direct segment and a shared one. A segment a team owns has no name of its own and is found by ID.",
		extra: map[string]schema.Attribute{"is_shared": schema.BoolAttribute{Computed: true,
			Description: "Whether the segment is a shared one, whose cost is split across others."}},
		byID: byID((*costnative.Client).GetSegment, segmentFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllSegments(ctx, costnative.ListSegmentsParams{WorkspaceID: workspace, Search: name}), segmentFound)
		},
	},
	{
		typeName: "business_metric", noun: "business metric", nouns: "business metrics", idPrefix: "bmt_",
		capability: costnative.APITokenCapabilityViewCostReports, workspace: true,
		byID: byID((*costnative.Client).GetBusinessMetric, businessMetricFound),
		byName: func(ctx context.Context, c *costnative.Client, workspace, name string) ([]found, error) {
			return named(name, c.AllBusinessMetrics(ctx, costnative.ListBusinessMetricsParams{WorkspaceID: workspace, Search: name}), businessMetricFound)
		},
	},
	{
		typeName: "cost_adjustment", noun: "cost adjustment", nouns: "cost adjustments", idPrefix: "cad_",
		capability: costnative.APITokenCapabilityViewConnections,
		needs:      "Needs an organization token with `viewConnections`.",
		byID:       byID((*costnative.Client).GetCostAdjustment, costAdjustmentFound),
		byName: func(ctx context.Context, c *costnative.Client, _, name string) ([]found, error) {
			return named(name, c.AllCostAdjustments(ctx, costnative.ListCostAdjustmentsParams{}), costAdjustmentFound)
		},
	},
	{
		typeName: "team", noun: "team", nouns: "teams", idPrefix: "team_",
		capability: costnative.APITokenCapabilityViewUsers,
		needs:      "Needs an organization token with `viewUsers`, which the Read and write preset leaves out.",
		byID:       byID((*costnative.Client).GetTeam, teamFound),
		byName: func(ctx context.Context, c *costnative.Client, _, name string) ([]found, error) {
			return named(name, c.AllTeams(ctx, costnative.ListTeamsParams{Search: name}), teamFound)
		},
	},
	{
		typeName: "notification_channel", noun: "notification channel", nouns: "notification channels", idPrefix: "app_",
		capability: costnative.APITokenCapabilityViewUsers,
		needs:      "Needs an organization token with `viewUsers`, which the Read and write preset leaves out.",
		byID:       byID((*costnative.Client).GetNotificationChannel, notificationChannelFound),
		byName: func(ctx context.Context, c *costnative.Client, _, name string) ([]found, error) {
			return named(name, c.AllNotificationChannels(ctx, costnative.ListNotificationChannelsParams{}), notificationChannelFound)
		},
	},
	budgetLookup,
}

// NameLookupDataSources are the data sources that look an object another resource references up by
// the name its resource gives it, or by ID.
func NameLookupDataSources() []func() datasource.DataSource {
	out := make([]func() datasource.DataSource, 0, len(lookupKinds))
	for _, k := range lookupKinds {
		out = append(out, func() datasource.DataSource { return &nameLookupDataSource{kind: k} })
	}
	return out
}

type nameLookupDataSource struct {
	kind lookupKind
	reader
}

var _ datasource.DataSourceWithConfigure = &nameLookupDataSource{}
var _ datasource.DataSourceWithConfigValidators = &nameLookupDataSource{}

func (d *nameLookupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.kind.typeName
}

func (d *nameLookupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	k := d.kind
	scope := " in a workspace"
	if !k.workspace {
		scope = " of the organization"
	}
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{Optional: true, Computed: true,
			Validators:  []validator.String{validators.TokenPrefix(k.idPrefix)},
			Description: fmt.Sprintf("The %s's ID (%s...). Set either id or name.", k.noun, k.idPrefix)},
		"name": schema.StringAttribute{Optional: true, Computed: true,
			Validators: []validator.String{stringvalidator.LengthAtLeast(1)},
			Description: fmt.Sprintf("The %s's name, compared exactly, case included. Set either id or name. "+
				"Several %s with the name are an error that lists their IDs.", k.noun, k.nouns)},
	}
	if k.workspace {
		attrs["workspace_id"] = schema.StringAttribute{Optional: true, Computed: true,
			Validators: []validator.String{validators.TokenPrefix("wsp_")},
			Description: fmt.Sprintf("ID of the workspace the %s is in. A name is looked for there, or in the provider's "+
				"workspace without it.", k.noun)}
	}
	for name, a := range k.extra {
		attrs[name] = a
	}
	needs := k.needs
	if needs == "" {
		needs = fmt.Sprintf("Needs a token with `%s`.", k.capability)
	}
	resp.Schema = schema.Schema{
		Description: fmt.Sprintf("Looks a %s%s up by name or ID, for its ID in the resources that reference it. %s%s",
			k.noun, scope, needs, k.note),
		Attributes: attrs,
	}
}

func (d *nameLookupDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name")),
	}
}

func (d *nameLookupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	k := d.kind
	var id, name, configuredWorkspace types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if k.workspace {
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("workspace_id"), &configuredWorkspace)...)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	var match found
	if !id.IsNull() {
		var err error
		if match, err = k.byID(ctx, d.client, id.ValueString()); err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to read "+k.noun, err)
			return
		}
		if configured := configuredWorkspace.ValueString(); configured != "" && configured != match.workspaceID {
			resp.Diagnostics.AddAttributeError(path.Root("workspace_id"), fmt.Sprintf("The %s is in another workspace", k.noun),
				fmt.Sprintf("%s is in workspace %s, not %s. Remove workspace_id or correct it.", match.id, match.workspaceID, configured))
			return
		}
	} else {
		workspace, where := "", ""
		if k.workspace {
			if workspace = d.workspaceOf(configuredWorkspace, k.nouns, &resp.Diagnostics); workspace == "" {
				return
			}
			where = " in workspace " + workspace
		}
		matches, err := k.byName(ctx, d.client, workspace, name.ValueString())
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list "+k.nouns, err)
			return
		}
		switch len(matches) {
		case 0:
			resp.Diagnostics.AddAttributeError(path.Root("name"), fmt.Sprintf("No %s named %q", k.noun, name.ValueString()),
				fmt.Sprintf("No %s is named %q%s. The name is compared exactly, case included.", k.noun, name.ValueString(), where))
			return
		case 1:
			match = matches[0]
		default:
			ids := make([]string, len(matches))
			for i, m := range matches {
				ids[i] = m.id
			}
			resp.Diagnostics.AddAttributeError(path.Root("name"), fmt.Sprintf("Several %s named %q", k.nouns, name.ValueString()),
				fmt.Sprintf("Found %d %s named %q%s: %s. Set id to the one to read.", len(matches), k.nouns, name.ValueString(),
					where, strings.Join(ids, ", ")))
			return
		}
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), match.id)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), match.name)...)
	if k.workspace {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("workspace_id"), match.workspaceID)...)
	}
	for attribute := range k.extra {
		value, ok := match.extra[attribute]
		if !ok {
			value = types.StringNull()
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(attribute), value)...)
	}
}
