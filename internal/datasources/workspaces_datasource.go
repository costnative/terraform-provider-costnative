package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &WorkspacesDataSource{}
var _ datasource.DataSourceWithConfigure = &WorkspacesDataSource{}

type WorkspacesDataSource struct {
	reader
}

type WorkspacesDataSourceModel struct {
	Workspaces []WorkspaceModel `tfsdk:"workspaces"`
}

type WorkspaceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Currency  types.String `tfsdk:"currency"`
	TimeZone  types.String `tfsdk:"time_zone"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func NewWorkspacesDataSource() datasource.DataSource {
	return &WorkspacesDataSource{}
}

func (d *WorkspacesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspaces"
}

func (d *WorkspacesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the workspaces the token can view.",
		Attributes: map[string]schema.Attribute{
			"workspaces": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of workspaces.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed:    true,
							Description: "Workspace ID.",
						},
						"name": schema.StringAttribute{
							Computed:    true,
							Description: "Workspace name.",
						},
						"currency": schema.StringAttribute{
							Computed:    true,
							Description: "The currency the workspace shows its costs in, by its ISO 4217 code.",
						},
						"time_zone": schema.StringAttribute{
							Computed:    true,
							Description: "IANA time zone the workspace's calendar runs in, such as Europe/Berlin.",
						},
						"created_at": schema.StringAttribute{
							Computed:    true,
							Description: "Creation timestamp.",
						},
						"updated_at": schema.StringAttribute{
							Computed:    true,
							Description: "Last update timestamp.",
						},
					},
				},
			},
		},
	}
}

func (d *WorkspacesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	state := WorkspacesDataSourceModel{Workspaces: []WorkspaceModel{}}
	for ws, err := range d.client.AllWorkspaces(ctx, costnative.ListWorkspacesParams{}) {
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list workspaces", err)
			return
		}
		state.Workspaces = append(state.Workspaces, WorkspaceModel{
			ID:        types.StringValue(ws.ID),
			Name:      types.StringValue(ws.Name),
			Currency:  types.StringValue(ws.Currency),
			TimeZone:  types.StringValue(ws.TimeZone),
			CreatedAt: timeText(ws.CreatedAt),
			UpdatedAt: optionalTime(ws.UpdatedAt),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
