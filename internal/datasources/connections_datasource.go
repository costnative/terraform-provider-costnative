package datasources

import (
	"context"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSource = &ConnectionsDataSource{}
var _ datasource.DataSourceWithConfigure = &ConnectionsDataSource{}

type ConnectionsDataSource struct {
	reader
}

type ConnectionsDataSourceModel struct {
	Connections []ConnectionModel `tfsdk:"connections"`
}

func NewConnectionsDataSource() datasource.DataSource {
	return &ConnectionsDataSource{}
}

func (d *ConnectionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_connections"
}

func (d *ConnectionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists the organization's connections to providers. Needs an organization token with `viewConnections`.",
		Attributes: map[string]schema.Attribute{
			"connections": schema.ListNestedAttribute{
				Computed:     true,
				Description:  "The connections.",
				NestedObject: schema.NestedAttributeObject{Attributes: connectionAttributes()},
			},
		},
	}
}

func (d *ConnectionsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	state := ConnectionsDataSourceModel{Connections: []ConnectionModel{}}
	for connection, err := range d.client.AllConnections(ctx, costnative.ListConnectionsParams{}) {
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list connections", err)
			return
		}
		state.Connections = append(state.Connections, connectionModel(connection))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
