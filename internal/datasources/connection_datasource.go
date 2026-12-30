package datasources

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource                     = &ConnectionDataSource{}
	_ datasource.DataSourceWithConfigure        = &ConnectionDataSource{}
	_ datasource.DataSourceWithConfigValidators = &ConnectionDataSource{}
)

type ConnectionDataSource struct {
	reader
}

type ConnectionDataSourceModel struct {
	ConnectionModel
	NextSyncAt types.String `tfsdk:"next_sync_at"`
	UpdatedAt  types.String `tfsdk:"updated_at"`
}

// ConnectionModel is what one connection reads as, alone or in the list.
type ConnectionModel struct {
	ID                     types.String `tfsdk:"id"`
	ProviderKey            types.String `tfsdk:"provider_key"`
	Name                   types.String `tfsdk:"name"`
	AccountID              types.String `tfsdk:"account_id"`
	Description            types.String `tfsdk:"description"`
	Status                 types.String `tfsdk:"status"`
	SyncIntervalMinutes    types.Int64  `tfsdk:"sync_interval_minutes"`
	IsAutomaticSyncEnabled types.Bool   `tfsdk:"is_automatic_sync_enabled"`
	LastSyncAt             types.String `tfsdk:"last_sync_at"`
	LastSyncStatus         types.String `tfsdk:"last_sync_status"`
	LastSyncFailureReason  types.String `tfsdk:"last_sync_failure_reason"`
	Settings               types.Map    `tfsdk:"settings"`
	CreatedAt              types.String `tfsdk:"created_at"`
}

// connectionAttributes are ConnectionModel's.
func connectionAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id":           schema.StringAttribute{Computed: true, Description: "Connection ID (prv_...)."},
		"provider_key": schema.StringAttribute{Computed: true, Description: "The provider it is to, such as `aws`."},
		"name":         schema.StringAttribute{Computed: true, Description: "Name of the connection."},
		"account_id": schema.StringAttribute{Computed: true,
			Description: "The provider's own ID of the account it reads, such as an AWS account number. Null until a sync finds it."},
		"description": schema.StringAttribute{Computed: true, Description: "What the connection is for."},
		"status":      schema.StringAttribute{Computed: true, Description: "Whether the connection works: `pending`, `connecting`, `active`, `syncing`, `error` or `disabled`."},
		"sync_interval_minutes": schema.Int64Attribute{Computed: true,
			Description: "Minutes between two scheduled syncs."},
		"is_automatic_sync_enabled": schema.BoolAttribute{Computed: true,
			Description: "Whether Costnative syncs the connection on its schedule. When false, it syncs only when a sync is requested."},
		"last_sync_at":     schema.StringAttribute{Computed: true, Description: "When the last sync ended. Null before the first."},
		"last_sync_status": schema.StringAttribute{Computed: true, Description: "How the last sync ended: `completed`, `partiallyCompleted` or `failed`. Null before the first."},
		"last_sync_failure_reason": schema.StringAttribute{Computed: true,
			Description: "Why the last sync failed: `throttled`, `quotaExceeded`, `restatementRefused`, `collectionStopped` or `processingFailed`. Null when it did not fail or the cause has no name."},
		"settings": schema.MapAttribute{Computed: true, ElementType: types.StringType,
			Description: "What the connection reads and how, by the names `costnative_connection` takes. Empty when it has none."},
		"created_at": schema.StringAttribute{Computed: true, Description: "Creation timestamp."},
	}
}

func connectionModel(connection costnative.Connection) ConnectionModel {
	settings := make(map[string]attr.Value, len(connection.Settings))
	for name, value := range connection.Settings {
		settings[name] = types.StringValue(value)
	}
	return ConnectionModel{
		ID:                     types.StringValue(connection.ID),
		ProviderKey:            types.StringValue(string(connection.Provider)),
		Name:                   types.StringValue(connection.Name),
		AccountID:              optionalString(connection.AccountID),
		Description:            optionalString(connection.Description),
		Status:                 types.StringValue(string(connection.Status)),
		SyncIntervalMinutes:    types.Int64Value(int64(connection.SyncIntervalMinutes)),
		IsAutomaticSyncEnabled: types.BoolValue(connection.IsAutomaticSyncEnabled),
		LastSyncAt:             optionalTime(connection.LastSyncAt),
		LastSyncStatus:         optionalString(connection.LastSyncStatus),
		LastSyncFailureReason:  optionalString(connection.LastSyncFailureReason),
		Settings:               types.MapValueMust(types.StringType, settings),
		CreatedAt:              timeText(connection.CreatedAt),
	}
}

func NewConnectionDataSource() datasource.DataSource {
	return &ConnectionDataSource{}
}

func (d *ConnectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_connection"
}

func (d *ConnectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := connectionAttributes()
	maps.Copy(attributes, map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Connection ID (prv_...). Set either id or name.",
			Validators:  []validator.String{validators.TokenPrefix("prv_")},
		},
		"name": schema.StringAttribute{
			Optional: true,
			Computed: true,
			Description: "Name of the connection, compared exactly, case included. Set either id or name. A connection " +
				"made without a name takes its provider's (`Amazon Web Services`), so several can share one. A name " +
				"several connections share is an error that lists their IDs.",
		},
		"next_sync_at": schema.StringAttribute{Computed: true, Description: "When the next scheduled sync starts."},
		"updated_at":   schema.StringAttribute{Computed: true, Description: "Last update timestamp."},
	})
	resp.Schema = schema.Schema{
		Description: "Reads one connection to a provider by ID or name. Needs an organization token with `viewConnections`.",
		Attributes:  attributes,
	}
}

func (d *ConnectionDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{datasourcevalidator.ExactlyOneOf(path.MatchRoot("id"), path.MatchRoot("name"))}
}

func (d *ConnectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ConnectionDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var connection *costnative.Connection
	if !config.ID.IsNull() {
		var err error
		if connection, err = d.client.GetConnection(ctx, config.ID.ValueString()); err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to read connection", err)
			return
		}
	} else {
		name := config.Name.ValueString()
		var matches []string
		for candidate, err := range d.client.AllConnections(ctx, costnative.ListConnectionsParams{Search: name}) {
			if err != nil {
				apidiag.AddError(&resp.Diagnostics, "Failed to list connections", err)
				return
			}
			if candidate.Name != name {
				continue
			}
			connection = &candidate
			match := candidate.ID
			if candidate.AccountID != nil {
				match += fmt.Sprintf(" (account %s)", *candidate.AccountID)
			}
			matches = append(matches, match)
		}
		if connection == nil {
			resp.Diagnostics.AddAttributeError(path.Root("name"), "Connection not found",
				fmt.Sprintf("No connection is named %q.", name))
			return
		}
		if len(matches) > 1 {
			resp.Diagnostics.AddAttributeError(path.Root("name"), "Connection name is ambiguous", fmt.Sprintf(
				"%d connections are named %q: %s. Set id to the one you mean instead of name.",
				len(matches), name, strings.Join(matches, ", ")))
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &ConnectionDataSourceModel{
		ConnectionModel: connectionModel(*connection),
		NextSyncAt:      optionalTime(connection.NextSyncAt),
		UpdatedAt:       optionalTime(connection.UpdatedAt),
	})...)
}
