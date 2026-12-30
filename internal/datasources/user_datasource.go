package datasources

import (
	"context"
	"fmt"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &UserDataSource{}
var _ datasource.DataSourceWithConfigure = &UserDataSource{}

type UserDataSource struct {
	reader
}

type UserDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Email     types.String `tfsdk:"email"`
	FirstName types.String `tfsdk:"first_name"`
	LastName  types.String `tfsdk:"last_name"`
	Role      types.String `tfsdk:"role"`
	Status    types.String `tfsdk:"status"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func NewUserDataSource() datasource.DataSource {
	return &UserDataSource{}
}

func (d *UserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *UserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Look a member of the organization, or a pending invitation, up by email, for its ID " +
			"in costnative_team_member. People removed from the organization are not found. Needs an organization token with `viewUsers`.",
		Attributes: map[string]schema.Attribute{
			"email": schema.StringAttribute{
				Required:    true,
				Description: "The member's email address, matched without regard to case.",
			},
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "User ID.",
			},
			"first_name": schema.StringAttribute{
				Computed:    true,
				Description: "First name.",
			},
			"last_name": schema.StringAttribute{
				Computed:    true,
				Description: "Last name.",
			},
			"role": schema.StringAttribute{
				Computed:    true,
				Description: "Organization role: owner, integrationOwner, editor or viewer.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "invited, active, suspended or removed.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "When the member joined, or was invited.",
			},
		},
	}
}

func (d *UserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config UserDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	email := config.Email.ValueString()
	for user, err := range d.client.AllUsers(ctx, costnative.ListUsersParams{}) {
		if err != nil {
			apidiag.AddError(&resp.Diagnostics, "Failed to list users", err)
			return
		}
		if !strings.EqualFold(user.Email, email) {
			continue
		}
		config.ID = types.StringValue(user.ID)
		config.FirstName = types.StringValue(user.FirstName)
		config.LastName = types.StringValue(user.LastName)
		config.Role = types.StringValue(string(user.Role))
		config.Status = types.StringValue(string(user.Status))
		config.CreatedAt = timeText(user.CreatedAt)
		resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
		return
	}
	resp.Diagnostics.AddError("User not found", fmt.Sprintf("No member of the organization has the email %q", email))
}
