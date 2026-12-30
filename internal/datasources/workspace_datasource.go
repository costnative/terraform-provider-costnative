package datasources

import (
	"context"
	"fmt"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &WorkspaceDataSource{}
var _ datasource.DataSourceWithConfigure = &WorkspaceDataSource{}
var _ datasource.DataSourceWithConfigValidators = &WorkspaceDataSource{}

type WorkspaceDataSource struct {
	reader
}

type WorkspaceDataSourceModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Currency types.String `tfsdk:"currency"`
	TimeZone types.String `tfsdk:"time_zone"`

	IsCollectionEnabled       types.Bool   `tfsdk:"is_collection_enabled"`
	SpreadCommitmentDiscounts types.Bool   `tfsdk:"spread_commitment_discounts"`
	IdleCapacitySpread        types.String `tfsdk:"idle_capacity_spread"`

	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func NewWorkspaceDataSource() datasource.DataSource {
	return &WorkspaceDataSource{}
}

func (d *WorkspaceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (d *WorkspaceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a workspace by ID or name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The workspace's ID (wsp_...). Set either id or name.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"name": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The workspace's name, compared exactly, case included. Set either id or name.",
				Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"currency": schema.StringAttribute{
				Computed:    true,
				Description: "The currency the workspace shows its costs in, by its ISO 4217 code.",
			},
			"time_zone": schema.StringAttribute{
				Computed:    true,
				Description: "IANA time zone the workspace's calendar runs in, such as Europe/Berlin.",
			},
			"is_collection_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether Costnative collects the workspace's cost on its own schedule.",
			},
			"spread_commitment_discounts": schema.BoolAttribute{
				Computed: true,
				Description: "Whether every effective figure of this workspace spreads each day's AWS Savings Plan " +
					"and Reserved Instance discount evenly across the usage it could cover.",
			},
			"idle_capacity_spread": schema.StringAttribute{
				Computed: true,
				Description: "Where every figure of this workspace puts each Kubernetes cluster's idle capacity: " +
					"`off`, its own Idle capacity line, or spread `byCluster` or `byNode` onto the workloads " +
					"that ran there.",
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
	}
}

// ConfigValidators refuses both keys at once: a name beside the ID of another workspace would be ignored, and every
// object of the configuration would land in the wrong one.
func (d *WorkspaceDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name")),
	}
}

func (d *WorkspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config WorkspaceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var workspace *costnative.Workspace
	var err error

	if !config.ID.IsNull() {
		workspace, err = d.client.GetWorkspace(ctx, config.ID.ValueString())
	} else {
		name := config.Name.ValueString()
		for ws, listErr := range d.client.AllWorkspaces(ctx, costnative.ListWorkspacesParams{Search: name}) {
			if listErr != nil {
				apidiag.AddError(&resp.Diagnostics, "Failed to list workspaces", listErr)
				return
			}
			if ws.Name == name {
				workspace = &ws
				break
			}
		}
		if workspace == nil {
			resp.Diagnostics.AddError("Workspace not found", fmt.Sprintf("No workspace found with name %q", name))
			return
		}
	}

	if err != nil {
		apidiag.AddError(&resp.Diagnostics, "Failed to read workspace", err)
		return
	}

	config.ID = types.StringValue(workspace.ID)
	config.Name = types.StringValue(workspace.Name)
	config.Currency = types.StringValue(workspace.Currency)
	config.TimeZone = types.StringValue(workspace.TimeZone)
	config.IsCollectionEnabled = types.BoolValue(workspace.IsCollectionEnabled)
	config.SpreadCommitmentDiscounts = types.BoolValue(workspace.SpreadCommitmentDiscounts)
	config.IdleCapacitySpread = types.StringValue(string(workspace.IdleCapacitySpread))
	config.CreatedAt = timeText(workspace.CreatedAt)
	config.UpdatedAt = optionalTime(workspace.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
