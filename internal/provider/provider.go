package provider

import (
	"context"
	"os"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/datasources"
	"github.com/costnative/terraform-provider-costnative/internal/httplog"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	"github.com/costnative/terraform-provider-costnative/internal/session"
	"github.com/costnative/terraform-provider-costnative/internal/validators"
)

var _ provider.Provider = &CostnativeProvider{}

// The environment variables an argument left out is read from. The token has a name of its own, apart
// from the COSTNATIVE_API_TOKEN the other tools read, so an assistant started in the same shell never
// inherits the token a pipeline changes things with.
const (
	envToken       = "COSTNATIVE_TERRAFORM_TOKEN" //nolint:gosec // the name of a variable, not a secret
	envWorkspaceID = "COSTNATIVE_WORKSPACE_ID"
	envBaseURL     = "COSTNATIVE_BASE_URL"
)

type CostnativeProvider struct {
	version string
}

type CostnativeProviderModel struct {
	APIToken    types.String `tfsdk:"api_token"`
	WorkspaceID types.String `tfsdk:"workspace_id"`
	BaseURL     types.String `tfsdk:"base_url"`
	Timeout     types.Int64  `tfsdk:"timeout"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &CostnativeProvider{
			version: version,
		}
	}
}

func (p *CostnativeProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "costnative"
	resp.Version = p.version
}

func (p *CostnativeProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Terraform provider for managing Costnative cloud cost management resources. The guide to the provider and the cost-access modules is https://docs.costnative.com/developers/terraform.",
		Attributes: map[string]schema.Attribute{
			"api_token": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Costnative API token. An organization token (cf_org_) reaches every workspace and the organization-level resources; a workspace token (cf_ws_) reaches only its workspace, so list data sources return that workspace alone and organization-level resources need an organization token. The provider reads the token when it is configured and stops on one Costnative refuses, and each resource checks at plan that the token carries the capabilities its change needs, so nothing is changed with a token that would be refused part way. Can also be set via the " + envToken + " environment variable, which is Terraform's own: the other Costnative tools read COSTNATIVE_API_TOKEN, so none of them picks up the token your pipeline makes changes with.",
			},
			"workspace_id": schema.StringAttribute{
				Optional:    true,
				Description: "ID of the workspace (wsp_...) that resources are created in and data sources read when they name none. Can also be set via the " + envWorkspaceID + " environment variable.",
				Validators:  []validator.String{validators.TokenPrefix("wsp_")},
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "Costnative API base URL, https except on localhost, 127.0.0.1 and ::1. Can also be set via the " + envBaseURL + " environment variable. Defaults to " + costnative.DefaultBaseURL + ".",
			},
			"timeout": schema.Int64Attribute{
				Optional:    true,
				Description: "Timeout of each request attempt in seconds, at least 1. Defaults to 30.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
		},
	}
}

func (p *CostnativeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config CostnativeProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	refuseUnknown(&resp.Diagnostics, "api_token", "API token", envToken, config.APIToken)
	refuseUnknown(&resp.Diagnostics, "base_url", "Base URL", envBaseURL, config.BaseURL)
	refuseUnknown(&resp.Diagnostics, "timeout", "Timeout", "", config.Timeout)
	if resp.Diagnostics.HasError() {
		return
	}

	token := setting(config.APIToken, envToken)
	if token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_token"),
			"Missing API token",
			"The provider needs a Costnative API token. Set it in api_token or in the "+envToken+" environment variable.",
		)
		return
	}
	opts := []costnative.Option{
		costnative.WithUserAgent("terraform-provider-costnative/" + p.version),
		costnative.WithHTTPClient(httplog.NewClient()),
	}
	if workspaceID := setting(config.WorkspaceID, envWorkspaceID); workspaceID != "" {
		opts = append(opts, costnative.WithWorkspaceID(workspaceID))
	}
	if baseURL := setting(config.BaseURL, envBaseURL); baseURL != "" || !config.BaseURL.IsNull() {
		opts = append(opts, costnative.WithBaseURL(baseURL))
	}
	timeout := time.Duration(config.Timeout.ValueInt64()) * time.Second
	if !config.Timeout.IsNull() {
		opts = append(opts, costnative.WithTimeout(timeout))
	}

	// Made from the token alone first, so that what New refuses after it is the base URL.
	if _, err := costnative.New(token); err != nil {
		resp.Diagnostics.AddError("Invalid API token", "Set the API token again, in api_token or "+envToken+". ("+err.Error()+")")
		return
	}
	client, err := costnative.New(token, opts...)
	if err != nil {
		if config.BaseURL.IsNull() {
			resp.Diagnostics.AddError("Invalid "+envBaseURL, err.Error())
		} else {
			resp.Diagnostics.AddAttributeError(path.Root("base_url"), "Invalid base_url", err.Error())
		}
		return
	}
	me, err := client.GetMe(ctx)
	if err != nil {
		reportUnreadToken(&resp.Diagnostics, err)
		return
	}

	configured := &session.Session{Client: client, Me: me, Timeout: timeout, WorkspaceUnknown: config.WorkspaceID.IsUnknown()}
	resp.DataSourceData = configured
	resp.ResourceData = configured
}

// refuseUnknown stops on an argument whose value Terraform knows only once it has applied something else, which
// would otherwise read as one that was left out.
func refuseUnknown(diags *diag.Diagnostics, argument, title, env string, value attr.Value) {
	if !value.IsUnknown() {
		return
	}
	instead := "set it to a value known at plan"
	if env != "" {
		instead = "set " + env + " and leave " + argument + " out"
	}
	diags.AddAttributeError(path.Root(argument), title+" not known yet",
		argument+" is known only after apply. Apply what it depends on first with -target, or "+instead+".")
}

// setting is an argument of the provider block, or the environment variable name where it is left out.
func setting(configured types.String, name string) string {
	if configured.IsNull() {
		return os.Getenv(name)
	}
	return configured.ValueString()
}

// reportUnreadToken reports why the token could not be read, with what fixes it.
func reportUnreadToken(diags *diag.Diagnostics, err error) {
	switch {
	case costnative.IsUnauthorized(err):
		diags.AddError("Invalid API token",
			"Costnative does not accept the API token: it is wrong, expired or revoked. Create a token under Settings, API tokens "+
				"and set it in api_token or "+envToken+". ("+err.Error()+")")
	case costnative.IsForbidden(err):
		diags.AddError("API token refused", err.Error())
	case costnative.IsRateLimited(err):
		diags.AddError("Costnative rate limited the API token",
			"Reading the API token with GET /v1/me was still refused with 429 Too Many Requests after retrying; "+
				"run again once the quota resets. ("+err.Error()+")")
	default:
		diags.AddError("Costnative did not answer", "Reading the API token with GET /v1/me failed: "+err.Error())
	}
}

func (p *CostnativeProvider) Resources(_ context.Context) []func() resource.Resource {
	bound := resourceTypes()
	for i, newResource := range bound {
		bound[i] = func() resource.Resource { return apidiag.Resource(newResource()) }
	}
	return bound
}

func resourceTypes() []func() resource.Resource {
	return []func() resource.Resource{
		resources.NewWorkspaceResource,
		resources.NewWorkspaceDefaultsResource,
		resources.NewConnectionResource,
		resources.NewProviderTrustIdentityResource,
		resources.NewFolderResource,
		resources.NewBudgetResource,
		resources.NewCostAlertResource,
		resources.NewCostReportResource,
		resources.NewLookupTableResource,
		resources.NewAllocationRuleResource,
		resources.NewDashboardResource,
		resources.NewDashboardWidgetResource,
		resources.NewSegmentResource,
		resources.NewSharedSegmentResource,
		resources.NewSavedFilterResource,
		resources.NewSavingsDeclineRuleResource,
		resources.NewSavingsViewResource,
		resources.NewBusinessMetricResource,
		resources.NewCalculationResource,
		resources.NewCostAdjustmentResource,
		resources.NewBusinessMetricSourceResource,
		resources.NewVirtualTagResource,
		resources.NewTagKeyResource,
		resources.NewTagPolicyResource,
		resources.NewWorkspaceConnectionResource,
		resources.NewTeamResource,
		resources.NewTeamWorkspaceAccessResource,
		resources.NewDashboardAccessResource,
		resources.NewCostReportAccessResource,
		resources.NewCostAlertAccessResource,
		resources.NewFolderAccessResource,
		resources.NewTeamMemberResource,
		resources.NewNotificationChannelResource,
		resources.NewReportScheduleResource,
	}
}

func (p *CostnativeProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	bound := dataSourceTypes()
	for i, newDataSource := range bound {
		bound[i] = func() datasource.DataSource { return apidiag.DataSource(newDataSource()) }
	}
	return bound
}

func dataSourceTypes() []func() datasource.DataSource {
	return append([]func() datasource.DataSource{
		datasources.NewWorkspaceDataSource,
		datasources.NewWorkspacesDataSource,
		datasources.NewConnectionDataSource,
		datasources.NewConnectionsDataSource,
		datasources.NewAnomaliesDataSource,
		datasources.NewSavingsFindingsDataSource,
		datasources.NewCommitmentsDataSource,
		datasources.NewCostSummaryDataSource,
		datasources.NewCostsDataSource,
		datasources.NewPlanDataSource,
		datasources.NewProviderTrustIdentityDataSource,
		datasources.NewUserDataSource,
	}, datasources.NameLookupDataSources()...)
}
