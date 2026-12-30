package provider_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"costnative": providerserver.NewProtocol6WithError(provider.New("test")()),
}

const (
	configWorkspace = "wsp_0000000000000000000011"
	envWorkspace    = "wsp_0000000000000000000022"
)

// clearProviderEnv keeps the developer's own COSTNATIVE_* settings out of the test.
func clearProviderEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"COSTNATIVE_TERRAFORM_TOKEN", "COSTNATIVE_WORKSPACE_ID", "COSTNATIVE_BASE_URL"} {
		t.Setenv(name, "")
	}
}

// fakeWorkspaces answers GET /v1/workspaces with one workspace in the PaginatedResponse shape.
func fakeWorkspaces(api *fakeapi.Server) {
	api.Handle("GET /v1/workspaces", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/workspaces?page=1"},
			"data": []any{map[string]any{
				"id": configWorkspace, "name": "Production", "currency": "EUR",
				"isCurrencyConversionEnabled": false, "isCollectionEnabled": true,
				"connectionCount": 2, "createdAt": "2026-09-01T00:00:00Z",
			}},
		})
	})
}

const workspacesDataSource = `
data "costnative_workspaces" "all" {}
`

func authorizationOf(api *fakeapi.Server) string {
	return api.LastRequest(http.MethodGet, "/v1/workspaces").Header.Get("Authorization")
}

func TestConfigureUsesTheConfiguredTokenAndBaseURL(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	fakeWorkspaces(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + workspacesDataSource,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_workspaces.all", "workspaces.0.name", "Production"),
				func(*terraform.State) error {
					if got := authorizationOf(api); got != "Bearer cf_org_test" {
						return fmt.Errorf("authorization = %q", got)
					}
					return nil
				},
			),
		}},
	})
}

// The API's logs tell a provider release from any other SDK caller by its User-Agent.
func TestConfigureSendsTheProviderVersionInTheUserAgent(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	fakeWorkspaces(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + workspacesDataSource,
			Check: func(*terraform.State) error {
				ua := api.LastRequest(http.MethodGet, "/v1/workspaces").Header.Get("User-Agent")
				if ua != "terraform-provider-costnative/test "+costnative.DefaultUserAgent {
					return fmt.Errorf("User-Agent = %q", ua)
				}
				return nil
			},
		}},
	})
}

// COSTNATIVE_API_TOKEN is the other tools' variable, so the provider leaves it alone.
func TestConfigureFallsBackToTheEnvironment(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("COSTNATIVE_API_TOKEN", "cf_org_of_another_tool")
	api := fakeapi.New(t)
	fakeWorkspaces(api)
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", "cf_org_from_env")
	t.Setenv("COSTNATIVE_BASE_URL", api.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: `provider "costnative" {}` + workspacesDataSource,
			Check: func(*terraform.State) error {
				if got := authorizationOf(api); got != "Bearer cf_org_from_env" {
					return fmt.Errorf("authorization = %q", got)
				}
				return nil
			},
		}},
	})
}

// A value written in the configuration wins over the environment, so a module pinning its own
// endpoint is not redirected by whatever the shell exports.
func TestConfigureConfigurationWinsOverTheEnvironment(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	fakeWorkspaces(api)
	elsewhere := fakeapi.New(t) // fails the test on any request it receives
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", "cf_org_from_env")
	t.Setenv("COSTNATIVE_BASE_URL", elsewhere.URL)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + workspacesDataSource,
			Check: func(*terraform.State) error {
				if got := authorizationOf(api); got != "Bearer cf_org_test" {
					return fmt.Errorf("authorization = %q", got)
				}
				if got := elsewhere.Requests("", ""); len(got) != 0 {
					return fmt.Errorf("the environment's base URL received %d requests", len(got))
				}
				return nil
			},
		}},
	})
}

func TestConfigureRefusesAMissingAPIToken(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("COSTNATIVE_API_TOKEN", "cf_org_of_another_tool")
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      fmt.Sprintf("provider \"costnative\" {\n  base_url = %q\n}\n", api.URL) + workspacesDataSource,
			ExpectError: regexp.MustCompile(`(?s)Missing API token.*COSTNATIVE_TERRAFORM_TOKEN`),
		}},
	})
	if got := api.Requests("", ""); len(got) != 0 {
		t.Fatalf("requests without a token = %d, want none", len(got))
	}
}

// The provider reads its token before anything else, so a wrong, expired or revoked one stops
// the run at configure with the place to fix it, never echoing the token.
func TestConfigureRefusesATokenTheAPIRefuses(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	fakeWorkspaces(api)
	api.FailNext(http.MethodGet, "/v1/me", fakeapi.Problem(http.StatusUnauthorized, "unauthorized", "The API token is invalid, expired or revoked"))
	api.FailNext(http.MethodGet, "/v1/me", fakeapi.Problem(http.StatusForbidden, "plan_upgrade_required", "API tokens are not included in the Free plan"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      api.ProviderBlock() + workspacesDataSource,
				ExpectError: regexp.MustCompile(`(?s)Invalid API token.*Settings,\s+API\s+tokens.*invalid,\s+expired\s+or\s+revoked`),
			},
			{
				Config:      api.ProviderBlock() + workspacesDataSource,
				ExpectError: regexp.MustCompile(`(?s)API token refused.*not\s+included\s+in\s+the\s+Free\s+plan`),
			},
		},
	})
	if got := api.Requests(http.MethodGet, "/v1/workspaces"); len(got) != 0 {
		t.Errorf("read workspaces %d times with a refused token", len(got))
	}
	if got := api.Requests(http.MethodGet, "/v1/me"); len(got) != 2 || got[0].Header.Get("Authorization") != "Bearer cf_org_test" {
		t.Errorf("token reads = %+v, want two with the configured token", got)
	}
}

// A 429 the client stopped retrying is an answer: the token's quota is spent, which waiting fixes.
func TestConfigureReportsARateLimitedToken(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	limited := fakeapi.Problem(http.StatusTooManyRequests, "rate_limited", "Too many requests")
	limited.Header = http.Header{"Retry-After": []string{"3600"}}
	api.FailNext(http.MethodGet, "/v1/me", limited)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + workspacesDataSource,
			ExpectError: regexp.MustCompile(`(?s)Costnative rate limited the API token.*/v1/me.*retry\s+in\s+3600s`),
		}},
	})
}

// Short rate limits, as a token contended by Terraform's parallel workers meets them, are waited out
// for as long as the waits stay within a minute in all, however many there are.
func TestConfigureOutlastsShortRateLimits(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	for range 4 {
		limited := fakeapi.Problem(http.StatusTooManyRequests, "rate_limited", "Too many requests")
		limited.Header = http.Header{"Retry-After": []string{"0"}}
		api.FailNext(http.MethodGet, "/v1/me", limited)
	}
	fakeWorkspaces(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + workspacesDataSource,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_workspaces.all", "workspaces.0.name", "Production"),
				func(*terraform.State) error {
					if got := len(api.Requests(http.MethodGet, "/v1/me")); got < 5 {
						return fmt.Errorf("token read %d times, want the four 429s and then the answer", got)
					}
					return nil
				},
			),
		}},
	})
}

func TestConfigureReportsAnAPIThatDoesNotAnswer(t *testing.T) {
	clearProviderEnv(t)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      fmt.Sprintf("provider \"costnative\" {\n  api_token = \"cf_org_test\"\n  base_url  = %q\n}\n", gone.URL) + workspacesDataSource,
			ExpectError: regexp.MustCompile(`(?s)Costnative did not answer.*/v1/me`),
		}},
	})
}

func fakeFolders(api *fakeapi.Server) {
	api.Collection("/v1/folders", fakeapi.Collection{
		IDPrefix: "fld_", Scope: fakeapi.WorkspaceScoped,
	})
}

const folderWithoutWorkspace = `
resource "costnative_folder" "f" {
  name = "Finance"
}
`

func createdInWorkspace(api *fakeapi.Server, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := api.LastRequest(http.MethodPost, "/v1/folders").Body["workspaceId"]; got != want {
			return fmt.Errorf("created in workspace %v, want %s", got, want)
		}
		return nil
	}
}

func TestConfigureWorkspaceIsTheDefaultForWorkspaceScopedResources(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("COSTNATIVE_WORKSPACE_ID", envWorkspace)

	t.Run("from the configuration", func(t *testing.T) {
		api := fakeapi.New(t)
		fakeFolders(api)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", configWorkspace)) + folderWithoutWorkspace,
				Check: resource.ComposeAggregateTestCheckFunc(
					createdInWorkspace(api, configWorkspace),
					resource.TestCheckResourceAttr("costnative_folder.f", "workspace_id", configWorkspace),
				),
			}},
		})
	})

	t.Run("from the environment", func(t *testing.T) {
		api := fakeapi.New(t)
		fakeFolders(api)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config: api.ProviderBlock() + folderWithoutWorkspace,
				Check:  createdInWorkspace(api, envWorkspace),
			}},
		})
	})
}

// notKnownYet is a resource whose output Terraform knows only once it is applied.
const notKnownYet = `
resource "terraform_data" "later" {
  input = "wsp_0000000000000000000033"
}
`

// Terraform reads a data source during the plan while its own arguments are known, so one that would fall
// back to a workspace nobody knows yet has to stop, or it answers for the whole organization.
func TestReadsStopWhileTheProvidersWorkspaceIsNotKnownYet(t *testing.T) {
	for name, read := range map[string]string{
		"costs":     `data "costnative_costs" "read" { start_date = "2026-09-01", end_date = "2026-09-30" }`,
		"summary":   `data "costnative_cost_summary" "read" { start_date = "2026-09-01", end_date = "2026-09-30" }`,
		"anomalies": `data "costnative_anomalies" "read" {}`,
		"savings":   `data "costnative_savings_findings" "read" {}`,
		"folder":    `data "costnative_folder" "read" { name = "Production" }`,
	} {
		t.Run(name, func(t *testing.T) {
			clearProviderEnv(t)
			api := fakeapi.New(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: notKnownYet + api.ProviderBlock("workspace_id = terraform_data.later.output") +
						strings.NewReplacer("{ ", "{\n", ", ", "\n", " }", "\n}\n").Replace(read),
					ExpectError: regexp.MustCompile(`(?s)Workspace not known yet.*known\s+only\s+after\s+apply`),
				}},
			})
			for _, sent := range api.Requests(http.MethodGet, "") {
				if sent.Path != "/v1/me" {
					t.Errorf("sent GET %s for a workspace that is not known", sent.Path)
				}
			}
		})
	}
}

func TestConfigureRefusesAnArgumentThatIsNotKnownYet(t *testing.T) {
	for argument, value := range map[string]string{
		"api_token": "terraform_data.later.output",
		"base_url":  "terraform_data.later.output",
		"timeout":   "length(terraform_data.later.output)",
	} {
		t.Run(argument, func(t *testing.T) {
			clearProviderEnv(t)
			t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", "cf_org_test")
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      notKnownYet + fmt.Sprintf("provider \"costnative\" {\n  %s = %s\n}\n", argument, value) + workspacesDataSource,
					ExpectError: regexp.MustCompile(`(?s)not known yet.*` + argument + `\s+is\s+known\s+only\s+after\s+apply`),
				}},
			})
		})
	}
}

func TestConfigureTimeoutBoundsEachRequest(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	// Answers after five seconds, so only a one-second timeout turns this into an error.
	api.Handle("GET /v1/workspaces", func(r fakeapi.Request) fakeapi.Response {
		select {
		case <-r.Context.Done():
		case <-time.After(5 * time.Second):
		}
		return fakeapi.JSON(map[string]any{"links": map[string]any{"self": "/v1/workspaces"}, "data": []any{}})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock("timeout = 1") + workspacesDataSource,
			ExpectError: regexp.MustCompile(`Failed to list workspaces(.|\n)*(Timeout|deadline)`),
		}},
	})
}

// The API token travels in a header, so the provider refuses to send it in the clear anywhere but
// to the local machine, where the acceptance stack listens.
func TestConfigureRefusesAPlainHTTPBaseURL(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	fakeWorkspaces(api)
	block := func(baseURL string) string {
		return fmt.Sprintf("provider \"costnative\" {\n  api_token = \"cf_org_test\"\n  base_url  = %q\n}\n", baseURL)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      block("http://api.costnative.com") + workspacesDataSource,
				ExpectError: regexp.MustCompile(`(?s)Invalid base_url.*https`),
			},
			{
				Config:      block("ftp://localhost") + workspacesDataSource,
				ExpectError: regexp.MustCompile(`(?s)Invalid base_url.*https`),
			},
			{
				Config: block(strings.Replace(api.URL, "127.0.0.1", "localhost", 1)) + workspacesDataSource,
				Check:  resource.TestCheckResourceAttr("data.costnative_workspaces.all", "workspaces.0.name", "Production"),
			},
		},
	})
}

func TestConfigureRefusesAPlainHTTPBaseURLFromTheEnvironment(t *testing.T) {
	clearProviderEnv(t)
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", "cf_org_from_env")
	t.Setenv("COSTNATIVE_BASE_URL", "http://api.costnative.com")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      `provider "costnative" {}` + workspacesDataSource,
			ExpectError: regexp.MustCompile(`(?s)Invalid COSTNATIVE_BASE_URL.*https`),
		}},
	})
}

// The refusal of a token that cannot travel names the token and never the base URL beside it, and quotes neither.
func TestConfigureRefusesATokenThatHoldsALineBreak(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)
	config := fmt.Sprintf("provider \"costnative\" {\n  api_token = \"cf_org_SECRET\\nTOKEN\"\n  base_url  = %q\n}\n", api.URL) + workspacesDataSource

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		ErrorCheck: func(err error) error {
			if strings.Contains(err.Error(), "SECRET") || strings.Contains(err.Error(), "base_url") {
				t.Errorf("the refusal quotes the token or blames the base URL: %v", err)
			}
			return err
		},
		Steps: []resource.TestStep{{
			Config:      config,
			ExpectError: regexp.MustCompile(`(?s)Invalid API token.*holds\s+a\s+character\s+no\s+token\s+has`),
		}},
	})
}

func TestConfigureRefusesATimeoutBelowOneSecond(t *testing.T) {
	clearProviderEnv(t)
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock("timeout = 0") + workspacesDataSource,
			ExpectError: regexp.MustCompile(`(?s)timeout.*at\s+least\s+1`),
		}},
	})
}

var wantResources = []string{
	"costnative_allocation_rule", "costnative_budget", "costnative_business_metric",
	"costnative_business_metric_source", "costnative_calculation", "costnative_connection", "costnative_cost_adjustment",
	"costnative_cost_alert", "costnative_cost_alert_access", "costnative_cost_report", "costnative_cost_report_access",
	"costnative_dashboard", "costnative_dashboard_access", "costnative_dashboard_widget", "costnative_folder",
	"costnative_folder_access", "costnative_lookup_table", "costnative_notification_channel", "costnative_provider_trust_identity",
	"costnative_report_schedule", "costnative_saved_filter", "costnative_savings_decline_rule",
	"costnative_savings_view", "costnative_segment", "costnative_shared_segment", "costnative_tag_key", "costnative_tag_policy", "costnative_team", "costnative_team_member",
	"costnative_team_workspace_access", "costnative_virtual_tag", "costnative_workspace", "costnative_workspace_connection",
	"costnative_workspace_defaults",
}

var wantDataSources = []string{
	"costnative_anomalies", "costnative_budget", "costnative_business_metric",
	"costnative_commitments", "costnative_connection", "costnative_connections", "costnative_cost_adjustment",
	"costnative_cost_report", "costnative_cost_summary", "costnative_costs", "costnative_dashboard",
	"costnative_folder", "costnative_notification_channel", "costnative_plan",
	"costnative_provider_trust_identity", "costnative_saved_filter", "costnative_savings_findings", "costnative_segment", "costnative_team", "costnative_user",
	"costnative_workspace", "costnative_workspaces",
}

func TestProviderRegistersEveryResourceAndDataSource(t *testing.T) {
	ctx := context.Background()
	p := provider.New("1.2.3")()

	var meta fwprovider.MetadataResponse
	p.Metadata(ctx, fwprovider.MetadataRequest{}, &meta)
	if meta.TypeName != "costnative" || meta.Version != "1.2.3" {
		t.Fatalf("metadata = %+v", meta)
	}

	var resources []string
	for _, newResource := range p.Resources(ctx) {
		var resp fwresource.MetadataResponse
		newResource().Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: meta.TypeName}, &resp)
		resources = append(resources, resp.TypeName)
	}
	slices.Sort(resources)
	if !slices.Equal(resources, wantResources) {
		t.Fatalf("resources = %v, want %v", resources, wantResources)
	}

	var dataSources []string
	for _, newDataSource := range p.DataSources(ctx) {
		var resp datasource.MetadataResponse
		newDataSource().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: meta.TypeName}, &resp)
		dataSources = append(dataSources, resp.TypeName)
	}
	slices.Sort(dataSources)
	if !slices.Equal(dataSources, wantDataSources) {
		t.Fatalf("data sources = %v, want %v", dataSources, wantDataSources)
	}
}

func TestProviderSchemaMarksTheAPITokenSensitive(t *testing.T) {
	var resp fwprovider.SchemaResponse
	provider.New("test")().Schema(context.Background(), fwprovider.SchemaRequest{}, &resp)

	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	if !resp.Schema.Attributes["api_token"].IsSensitive() {
		t.Fatal("api_token is not sensitive, so plans would print it")
	}
	for _, name := range []string{"api_token", "workspace_id", "base_url", "timeout"} {
		if a, ok := resp.Schema.Attributes[name]; !ok || !a.IsOptional() {
			t.Errorf("%s missing or not optional", name)
		}
	}
}

// wantSensitive is declared by hand: every attribute that must be redacted from plan and apply
// output, compared against the protocol schema Terraform receives. Data sources carry a data.
// prefix because costnative_connection names both a resource and a data source.
var wantSensitive = []string{
	"costnative_connection.secret_credentials",
	"costnative_notification_channel.generated_signing_secret",
	"costnative_notification_channel.slack.webhook_url",
	"costnative_notification_channel.teams.webhook_url",
	"costnative_notification_channel.webhook.signing_secret",
	"costnative_notification_channel.webhook.url",
	"provider.api_token",
}

// providerSchemas is every schema as Terraform receives it.
func providerSchemas(t *testing.T) *tfprotov6.GetProviderSchemaResponse {
	t.Helper()
	server, err := factories["costnative"]()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := server.GetProviderSchema(context.Background(), &tfprotov6.GetProviderSchemaRequest{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range resp.Diagnostics {
		t.Errorf("diagnostic: %s: %s", d.Summary, d.Detail)
	}
	if t.Failed() {
		t.FailNow()
	}
	return resp
}

func TestSchemasMarkExactlyTheSecretAttributesSensitive(t *testing.T) {
	resp := providerSchemas(t)
	if resp.Provider == nil {
		t.Fatal("the response has no provider schema")
	}
	unwalked := map[string][]string{
		"ephemeral resource": slices.Sorted(maps.Keys(resp.EphemeralResourceSchemas)),
		"list resource":      slices.Sorted(maps.Keys(resp.ListResourceSchemas)),
		"action":             slices.Sorted(maps.Keys(resp.ActionSchemas)),
	}
	for kind, names := range unwalked {
		if len(names) > 0 {
			t.Errorf("%s schemas %v are served but not walked: extend the walk to them so their sensitive attributes are checked", kind, names)
		}
	}

	// An empty or partial response would collect no sensitive paths from what it left out and so
	// pass the set comparison below; this holds the walk to every registered type.
	if got := slices.Sorted(maps.Keys(resp.ResourceSchemas)); !slices.Equal(got, wantResources) {
		t.Fatalf("resource schemas = %v, want %v", got, wantResources)
	}
	if got := slices.Sorted(maps.Keys(resp.DataSourceSchemas)); !slices.Equal(got, wantDataSources) {
		t.Fatalf("data source schemas = %v, want %v", got, wantDataSources)
	}

	got := sensitivePaths("provider", resp.Provider.Block)
	for name, s := range resp.ResourceSchemas {
		got = append(got, sensitivePaths(name, s.Block)...)
	}
	for name, s := range resp.DataSourceSchemas {
		got = append(got, sensitivePaths("data."+name, s.Block)...)
	}
	slices.Sort(got)

	for _, path := range wantSensitive {
		if !slices.Contains(got, path) {
			t.Errorf("%s is not sensitive, so every plan and apply would print it", path)
		}
	}
	for _, path := range got {
		if !slices.Contains(wantSensitive, path) {
			t.Errorf("%s is sensitive but not declared here: a new secret goes into both its schema and wantSensitive", path)
		}
	}
}

// attributesOf is every attribute under block by its path, those of nested attributes and blocks included.
func attributesOf(block *tfprotov6.SchemaBlock) map[string]*tfprotov6.SchemaAttribute {
	out := map[string]*tfprotov6.SchemaAttribute{}
	var walkAttributes func(prefix string, attributes []*tfprotov6.SchemaAttribute)
	walkAttributes = func(prefix string, attributes []*tfprotov6.SchemaAttribute) {
		for _, a := range attributes {
			out[prefix+a.Name] = a
			if a.NestedType != nil {
				walkAttributes(prefix+a.Name+".", a.NestedType.Attributes)
			}
		}
	}
	var walkBlock func(prefix string, block *tfprotov6.SchemaBlock)
	walkBlock = func(prefix string, block *tfprotov6.SchemaBlock) {
		if block == nil {
			return
		}
		walkAttributes(prefix, block.Attributes)
		for _, nested := range block.BlockTypes {
			walkBlock(prefix+nested.TypeName+".", nested.Block)
		}
	}
	walkBlock("", block)
	return out
}

// otherWords are second names for something a schema already has a word for.
var otherWords = map[string]string{
	"provider":         "provider_key",
	"provider_id":      "connection_id",
	"provider_ids":     "connection_ids",
	"provider_name":    "connection_name",
	"cloud_account_id": "connection_id",
	"display_name":     "name",
	"title":            "name",
	"label":            "name",
	"parent_id":        "parent_folder_id",
	"report_id":        "cost_report_id",
	"metric_id":        "business_metric_id",
	"owner_id":         "owner_user_id",
	"app_ids":          "channel_ids",
	"anomaly_app_ids":  "anomaly_channel_ids",
	"account":          "account_id",
	"accounts":         "account_ids",
	"sub_accounts":     "account_ids",
	"cost_amount":      "cost_basis",
	"date_bin":         "granularity",
	"cost_centre":      "cost_center",
	"right":            "access_level",
	"is_active":        "is_enabled",
	"is_paused":        "is_enabled",
}

// titles are the attributes a title is the right word for: a heading above a widget and the sentence that
// says what a savings finding found, neither the name of an object.
var titles = []string{"costnative_dashboard_widget.title", "costnative_savings_findings.savings_findings.title"}

func TestSchemasHaveOneWordPerConcept(t *testing.T) {
	resp := providerSchemas(t)
	check := func(kind string, schemas map[string]*tfprotov6.Schema) {
		for typeName, s := range schemas {
			for path := range attributesOf(s.Block) {
				name := path[strings.LastIndex(path, ".")+1:]
				if word, ok := otherWords[name]; ok && !slices.Contains(titles, typeName+"."+path) {
					t.Errorf("%s %s.%s: the word is %s", kind, typeName, path, word)
				}
			}
		}
	}
	check("resource", resp.ResourceSchemas)
	check("data source", resp.DataSourceSchemas)
}

// How a resource names its workspace: most take the provider's when they name none, an object whose
// parent decides it only reports it, and a pairing with a workspace requires it.
var (
	workspaceRequired = []string{"costnative_team_workspace_access", "costnative_workspace_connection"}
	workspaceReported = []string{
		"costnative_business_metric_source", "costnative_cost_alert_access", "costnative_cost_report_access",
		"costnative_dashboard_access", "costnative_dashboard_widget", "costnative_folder_access",
	}
	ofTheOrganization = []string{
		"costnative_connection", "costnative_cost_adjustment", "costnative_notification_channel",
		"costnative_provider_trust_identity", "costnative_tag_key", "costnative_team", "costnative_team_member", "costnative_workspace",
	}
)

func TestResourcesNameTheirWorkspaceOneWay(t *testing.T) {
	for typeName, s := range providerSchemas(t).ResourceSchemas {
		a, ok := attributesOf(s.Block)["workspace_id"]
		if slices.Contains(ofTheOrganization, typeName) {
			if ok {
				t.Errorf("%s belongs to the organization, so it has no workspace_id", typeName)
			}
			continue
		}
		if !ok {
			t.Errorf("%s has no workspace_id", typeName)
			continue
		}
		required := slices.Contains(workspaceRequired, typeName)
		optional := !required && !slices.Contains(workspaceReported, typeName)
		if a.Required != required || a.Optional != optional || a.Computed == required {
			t.Errorf("%s.workspace_id is required %t, optional %t, computed %t; want %t, %t, %t",
				typeName, a.Required, a.Optional, a.Computed, required, optional, !required)
		}
	}
}

// A segment is named by its own name or by its team, so its name alone is optional.
func TestANamedResourceRequiresItsName(t *testing.T) {
	for typeName, s := range providerSchemas(t).ResourceSchemas {
		a, ok := attributesOf(s.Block)["name"]
		if ok && a.Required == (typeName == "costnative_segment") {
			t.Errorf("%s.name is required %t", typeName, a.Required)
		}
	}
}

// IDs have no order, so a list of them would plan a change whenever the API answers another one.
func TestResourcesHoldIDsInSets(t *testing.T) {
	for typeName, s := range providerSchemas(t).ResourceSchemas {
		for path, a := range attributesOf(s.Block) {
			if strings.HasSuffix(path, "_ids") && (a.Type == nil || !a.Type.Is(tftypes.Set{})) {
				t.Errorf("%s.%s is no set", typeName, path)
			}
		}
	}
}

// liveFigures change without an apply, so in a resource each refresh would report them as drift.
var liveFigures = []string{
	"archived_at", "is_archived", "current_spend", "dashboard_count", "entry_count", "last_evaluated_at", "last_sync_at", "last_sync_status", "last_sync_failure_reason",
	"next_sync_at", "used_percent", "provider_count", "connection_count", "cost_report_count", "spend_availability", "status", "updated_at",
}

func TestResourcesHoldNoLiveFigures(t *testing.T) {
	for typeName, s := range providerSchemas(t).ResourceSchemas {
		attributes := attributesOf(s.Block)
		for _, name := range liveFigures {
			if _, ok := attributes[name]; ok {
				t.Errorf("%s.%s changes without an apply; it belongs in a data source", typeName, name)
			}
		}
	}
}

func TestSensitivePathsWalksNestedAttributesAndBlocks(t *testing.T) {
	block := &tfprotov6.SchemaBlock{
		Attributes: []*tfprotov6.SchemaAttribute{
			{Name: "plain"},
			{Name: "secret", Sensitive: true},
			{Name: "settings", NestedType: &tfprotov6.SchemaObject{
				Attributes: []*tfprotov6.SchemaAttribute{
					{Name: "region"},
					{Name: "token", Sensitive: true},
				},
			}},
		},
		BlockTypes: []*tfprotov6.SchemaNestedBlock{{
			TypeName: "auth",
			Block: &tfprotov6.SchemaBlock{
				Attributes: []*tfprotov6.SchemaAttribute{{Name: "password", Sensitive: true}},
				BlockTypes: []*tfprotov6.SchemaNestedBlock{{
					TypeName: "inner",
					Block: &tfprotov6.SchemaBlock{
						Attributes: []*tfprotov6.SchemaAttribute{{Name: "key", Sensitive: true}},
					},
				}},
			},
		}},
	}

	got := sensitivePaths("costnative_example", block)
	slices.Sort(got)
	want := []string{
		"costnative_example.auth.inner.key",
		"costnative_example.auth.password",
		"costnative_example.secret",
		"costnative_example.settings.token",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("sensitive paths = %v, want %v", got, want)
	}
	if got := sensitivePaths("costnative_example", nil); len(got) != 0 {
		t.Fatalf("sensitive paths of a nil block = %v, want none", got)
	}
}

func sensitivePaths(prefix string, block *tfprotov6.SchemaBlock) []string {
	if block == nil {
		return nil
	}
	paths := sensitiveAttributePaths(prefix, block.Attributes)
	for _, nested := range block.BlockTypes {
		paths = append(paths, sensitivePaths(prefix+"."+nested.TypeName, nested.Block)...)
	}
	return paths
}

func sensitiveAttributePaths(prefix string, attributes []*tfprotov6.SchemaAttribute) []string {
	var paths []string
	for _, a := range attributes {
		path := prefix + "." + a.Name
		if a.Sensitive {
			paths = append(paths, path)
		}
		if a.NestedType != nil {
			paths = append(paths, sensitiveAttributePaths(path, a.NestedType.Attributes)...)
		}
	}
	return paths
}

// Terraform prints a diagnostic under the line of the argument it is on, so the output holds that line only when
// the refusal found its argument.
func TestARefusedFieldPointsAtTheArgumentTheConfigurationWrites(t *testing.T) {
	clearProviderEnv(t)
	const (
		workspace = "  workspace_id = \"" + configWorkspace + "\"\n"
		metric    = "bmt_0000000000000000000001"
		alert     = "alrt_0000000000000000000001"
		dashboard = "dsh_0000000000000000000001"
		report    = "crp_0000000000000000000001"
	)
	for name, c := range map[string]struct {
		method, path, field string
		config              string
		line, says          string
	}{
		"cost report settings": {
			http.MethodPost, "/v1/cost-reports", "settings.changePointsIgnoreWeekends",
			"resource \"costnative_cost_report\" \"r\" {\n  name = \"Spend\"\n" + workspace +
				"  change_points = {\n    ignore_weekends = true\n  }\n}\n",
			"ignore_weekends = true", "change_points.ignore_weekends",
		},
		"cost report chart": {
			http.MethodPost, "/v1/cost-reports", "chartType",
			"resource \"costnative_cost_report\" \"r\" {\n  name = \"Spend\"\n" + workspace +
				"  chart = {\n    type = \"line\"\n  }\n}\n",
			`type = "line"`, "chart.type",
		},
		"dashboard grouping": {
			http.MethodPost, "/v1/dashboards", "groupBy[0].key",
			"resource \"costnative_dashboard\" \"r\" {\n  name = \"Spend\"\n" + workspace +
				"  group_by = [{\n    dimension = \"tag\"\n    key = \"team\"\n  }]\n}\n",
			`key = "team"`, "group_by[0].key",
		},
		"widget options": {
			http.MethodPost, "/v1/dashboards/" + dashboard + "/widgets", "costReport.options.range.dateRange",
			"resource \"costnative_dashboard_widget\" \"r\" {\n  dashboard_id = \"" + dashboard + "\"\n" +
				"  title = \"Spend\"\n  position = { x = 0, y = 0, width = 8, height = 4 }\n  cost_report = {\n    cost_report_id = \"" + report + "\"\n" +
				"    range = {\n      date_range = \"last12Months\"\n      granularity = \"month\"\n    }\n  }\n}\n",
			`date_range = "last12Months"`, "cost_report.range.date_range",
		},
		"access grant": {
			http.MethodPut, "/v1/cost-alerts/" + alert + "/access", "grants[0].principal.id",
			"resource \"costnative_cost_alert_access\" \"r\" {\n  cost_alert_id = \"" + alert + "\"\n" +
				"  grants = [{ principal_type = \"user\", principal_id = \"usr_0000000000000000000001\", access_level = \"canManage\" }]\n}\n",
			"grants = [{", "grants.principal_id",
		},
		"tag policy rule": {
			http.MethodPut, "/v1/workspaces/" + configWorkspace + "/tag-policy", "rules[1].provider",
			"resource \"costnative_tag_policy\" \"r\" {\n" + workspace +
				"  rules = [\n    { required_tag_keys = [\"team\"] },\n    {\n      provider_key = \"aws\"\n      required_tag_keys = [\"env\"]\n    },\n  ]\n}\n",
			`provider_key = "aws"`, "rules[1].provider_key",
		},
		"workspace report defaults": {
			http.MethodPost, "/v1/workspaces", "reportDefaults.comparisonMode",
			"resource \"costnative_workspace\" \"r\" {\n  name = \"Production\"\n  currency = \"EUR\"\n" +
				"  report_defaults = {\n    comparison_mode = \"previousPeriod\"\n  }\n}\n",
			`comparison_mode = "previousPeriod"`, "report_defaults.comparison_mode",
		},
		"business metric source query": {
			http.MethodPut, "/v1/business-metrics/" + metric + "/source", "query.metronome.billableMetricId",
			"resource \"costnative_business_metric_source\" \"r\" {\n  business_metric_id = \"" + metric + "\"\n" +
				"  connection_id = \"prv_0000000000000000000001\"\n" +
				"  query = jsonencode({ metronome = { type = \"usage\", billableMetricId = \"8deed800-1b7a-495d-a207-6c52bac54dc9\" } })\n}\n",
			"query = jsonencode", "query.metronome.billableMetricId",
		},
		"connection secret": {
			http.MethodPost, "/v1/connections", "credentials.admin_key",
			"resource \"costnative_connection\" \"r\" {\n  name = \"Claude\"\n  provider_key = \"anthropic\"\n" +
				"  secret_credentials = {\n    admin_key = \"sk-secret\"\n  }\n}\n",
			"admin_key = ", `secret_credentials["admin_key"]`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			api := fakeapi.New(t)
			api.Handle("GET /v1/business-metrics/"+metric, func(fakeapi.Request) fakeapi.Response {
				return fakeapi.JSON(map[string]any{"id": metric, "workspaceId": configWorkspace, "name": "Calls", "unit": "call"})
			})
			refused := fakeapi.Problem(http.StatusBadRequest, "validation_failed", "One or more validation errors occurred")
			refused.Body.(map[string]any)["errors"] = []any{map[string]any{"field": c.field, "reason": "Not taken."}}
			api.FailNext(c.method, c.path, refused)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + c.config,
					ExpectError: regexp.MustCompile(`\d+:\s+` + regexp.QuoteMeta(c.line) + `(.|\n)*` +
						regexp.QuoteMeta(c.says) + `:\s+Not\s+taken\.`),
				}},
			})
		})
	}
}

// logged runs a provider whose log, at every level, goes to out.
type logged struct {
	tfprotov6.ProviderServer
	out io.Writer
}

// context starts anew, because the test framework's own carries a sink that takes the log away from out.
func (s logged) context() context.Context { return tflogtest.RootLogger(context.Background(), s.out) }

func (s logged) ConfigureProvider(_ context.Context, req *tfprotov6.ConfigureProviderRequest) (*tfprotov6.ConfigureProviderResponse, error) {
	return s.ProviderServer.ConfigureProvider(s.context(), req)
}

func (s logged) ReadResource(_ context.Context, req *tfprotov6.ReadResourceRequest) (*tfprotov6.ReadResourceResponse, error) {
	return s.ProviderServer.ReadResource(s.context(), req)
}

func (s logged) ApplyResourceChange(_ context.Context, req *tfprotov6.ApplyResourceChangeRequest) (*tfprotov6.ApplyResourceChangeResponse, error) {
	return s.ProviderServer.ApplyResourceChange(s.context(), req)
}

// syncBuffer takes the lines of calls Terraform makes at the same time.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// apiCalls are the log's lines about calls to the API.
func apiCalls(t *testing.T, log string) []map[string]any {
	t.Helper()
	lines, err := tflogtest.MultilineJSONDecode(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	return slices.DeleteFunc(lines, func(line map[string]any) bool { return line["method"] == nil })
}

func loggedFactories(out io.Writer) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"costnative": func() (tfprotov6.ProviderServer, error) {
			server, err := factories["costnative"]()
			return logged{server, out}, err
		},
	}
}

// A connection's create carries the token in a header and a vendor's key in its body, and its answer the
// connection: the log names the calls and holds none of the three.
func TestTheLogShowsEachCallAndNoSecret(t *testing.T) {
	clearProviderEnv(t)
	const (
		connections = "/v1/connections"
		secret      = "sk-ant-admin-hunter2"
		trace       = "4bf92f3577b34da6a3ce929d0e0e4736"
	)
	api := fakeapi.New(t)
	api.Collection(connections, fakeapi.Collection{
		IDPrefix: "prv_",
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"provider": body["provider"], "name": body["name"], "category": "ai", "status": "active", "accountId": "acct-answered",
				"isAutomaticSyncEnabled": true, "collectHourly": false, "repeatsConnectedBill": false, "isSample": false,
				"syncIntervalMinutes": 1440, "authenticationMethod": "providerDefault", "settings": map[string]any{},
				"createdAt": "2026-10-01T05:00:00Z",
			}
		},
	})
	limited := fakeapi.Problem(http.StatusTooManyRequests, "rate_limited", "Too many requests")
	limited.Header = http.Header{"Retry-After": {"0"}, "X-Request-Id": {trace}}
	api.FailNext(http.MethodPost, connections, limited)

	var out syncBuffer
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: loggedFactories(&out),
		Steps: []resource.TestStep{{Config: api.ProviderBlock() + `
resource "costnative_connection" "claude" {
  name               = "Claude of finance"
  provider_key       = "anthropic"
  deletion_protection = false
  secret_credentials = { admin_key = "` + secret + `" }
}
`}},
	})

	if sent := string(api.LastRequest(http.MethodPost, connections).Raw); !strings.Contains(sent, secret) {
		t.Fatalf("the create sent %s, which proves nothing about the secret", sent)
	}
	log := out.String()
	for what, held := range map[string]string{
		"the token": "cf_org_test", "a header": "Bearer", "the secret": secret,
		"the request's body": "Claude of finance", "the answer's body": "acct-answered",
	} {
		if strings.Contains(log, held) {
			t.Errorf("the log holds %s", what)
		}
	}

	var creates []map[string]any
	seen := map[string]bool{}
	for _, call := range apiCalls(t, log) {
		seen[fmt.Sprint(call["method"], " ", call["path"])] = true
		if call["@level"] != "debug" {
			t.Errorf("%v is logged at %v, want debug", call, call["@level"])
		}
		if _, ok := call["duration_ms"].(float64); !ok {
			t.Errorf("%v has no duration", call)
		}
		if call["method"] == http.MethodPost {
			creates = append(creates, call)
		}
	}
	if !seen["GET /v1/me"] || !slices.ContainsFunc(slices.Collect(maps.Keys(seen)), func(call string) bool {
		return strings.HasPrefix(call, "DELETE "+connections+"/prv_")
	}) {
		t.Errorf("the log shows %v, want the token's read and the deletion too", slices.Sorted(maps.Keys(seen)))
	}
	if len(creates) != 2 {
		t.Fatalf("the log shows the creates %v, want the refused attempt and the next", creates)
	}
	if refused := creates[0]; refused["path"] != connections || refused["status"] != float64(http.StatusTooManyRequests) || refused["trace_id"] != trace {
		t.Errorf("the first attempt is logged as %v", refused)
	}
	if made := creates[1]; made["status"] != float64(http.StatusCreated) || made["trace_id"] != nil {
		t.Errorf("the second attempt is logged as %v", made)
	}
}

// A call that gets no answer is the one a slow or broken plan is about.
func TestTheLogShowsACallThatGotNoAnswer(t *testing.T) {
	clearProviderEnv(t)
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()

	var out syncBuffer
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: loggedFactories(&out),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf("provider \"costnative\" {\n  api_token = \"cf_org_test\"\n  base_url = %q\n}\n", gone.URL) +
				workspacesDataSource,
			ExpectError: regexp.MustCompile(`Costnative did not answer`),
		}},
	})
	calls := apiCalls(t, out.String())
	if len(calls) == 0 {
		t.Fatal("the log shows no call")
	}
	for _, call := range calls {
		said, _ := call["error"].(string)
		if call["path"] != "/v1/me" || call["status"] != nil || !strings.Contains(said, "refused") {
			t.Errorf("the call is logged as %v, want its error and no status", call)
		}
	}
	if strings.Contains(out.String(), "cf_org_test") {
		t.Error("the log holds the token")
	}
}
