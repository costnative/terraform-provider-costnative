package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	tfresource "github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// without is an organization token carrying every capability but the ones named.
func without(lacking ...costnative.APITokenCapability) costnative.Me {
	var held []costnative.APITokenCapability
	for _, c := range fakeapi.Capabilities() {
		if !slices.Contains(lacking, c) {
			held = append(held, c)
		}
	}
	return costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "narrow", Capabilities: held}
}

// workspaceToken is a workspace token carrying every capability.
func workspaceToken() costnative.Me {
	workspace := testWorkspace
	return costnative.Me{TokenType: costnative.APITokenTypeWorkspace, TokenName: "workspace", WorkspaceID: &workspace,
		Capabilities: fakeapi.Capabilities()}
}

// prose matches a sentence however Terraform wraps it.
func prose(sentence string) string {
	words := strings.Fields(regexp.QuoteMeta(sentence))
	return strings.Join(words, `\s+`)
}

// refusal matches the plan error naming what a token lacks for an action.
func refusal(name, action string, lacking costnative.APITokenCapability) *regexp.Regexp {
	return regexp.MustCompile(`(?s)` + prose("The API token cannot apply "+name) + `.*` +
		prose("lacks `"+string(lacking)+"`") + `.*` + prose(action+" "+name+" needs") + `.*` + prose("Settings, API tokens."))
}

// lacksCapability matches the diagnostic of a write the API refused for a capability the token
// lacks: the action's title, the capability and where to create a token that carries it.
func lacksCapability(title string, capability costnative.APITokenCapability) *regexp.Regexp {
	return regexp.MustCompile(`(?s)` + prose(title) + `.*` + prose("The API token lacks `"+string(capability)+"`;") + `.*` +
		prose("Settings, API tokens."))
}

// refuseNext makes the next request to method and path a 403 for capability.
func refuseNext(api *fakeapi.Server, method string, path func() string, capability costnative.APITokenCapability) func() {
	return func() { api.FailNext(method, path(), fakeapi.MissingCapability(capability)) }
}

// noWrites fails when the fake received anything but a read.
func noWrites(api *fakeapi.Server) error {
	for _, r := range api.Requests("", "") {
		if r.Method != http.MethodGet {
			return fmt.Errorf("the API received %s %s although the plan was refused", r.Method, r.Path)
		}
	}
	return nil
}

func TestTokenCheckRefusesAPlanBeforeAnythingIsWritten(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name         string
		organization bool
		fake         func(*fakeapi.Server)
		config       func(*fakeapi.Server) string
		create       costnative.APITokenCapability
	}{
		{"costnative_team", true, func(api *fakeapi.Server) { teamFake(api) },
			func(api *fakeapi.Server) string { return teamConfig(api, "Platform", "") }, costnative.APITokenCapabilityCreateTeam},
		{"costnative_team_member", true, func(api *fakeapi.Server) { teamMemberFake(api) },
			func(api *fakeapi.Server) string { return teamMemberConfig(api, "viewer") }, costnative.APITokenCapabilityManageTeam},
		{"costnative_team_workspace_access", true, func(api *fakeapi.Server) { teamFake(api) },
			func(api *fakeapi.Server) string { return teamConfig(api, "Platform", "canView") }, costnative.APITokenCapabilityManageWorkspaceAccess},
		// Reading the grant back needs it: the API lists none to a token without it.
		{"costnative_team_workspace_access", true, func(api *fakeapi.Server) { teamFake(api) },
			func(api *fakeapi.Server) string { return teamConfig(api, "Platform", "canView") }, costnative.APITokenCapabilityViewWorkspace},
		{"costnative_notification_channel", true, channelFake,
			func(api *fakeapi.Server) string { return channelConfig(api, "Ops", slackBlock(slackHook)) }, costnative.APITokenCapabilityCreateNotificationChannel},
		{"costnative_workspace_connection", true, func(api *fakeapi.Server) { workspaceConnectionFake(api) },
			func(api *fakeapi.Server) string { return workspaceConnectionConfig(api, "") }, costnative.APITokenCapabilityAddWorkspaceConnection},
		{"costnative_workspace", true, workspaceFake,
			func(api *fakeapi.Server) string { return workspaceConfig(api, "Finance", "") }, costnative.APITokenCapabilityCreateWorkspace},
		{"costnative_budget", false, fakeBudgets,
			func(api *fakeapi.Server) string { return budgetConfig(api, "Platform", "500", "") }, costnative.APITokenCapabilityCreateBudget},
	}
	for _, tc := range cases {
		t.Run(tc.name+" without "+string(tc.create), func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			tc.fake(api)

			steps := []tfresource.TestStep{{
				PreConfig:   func() { api.Me(without(tc.create)) },
				Config:      tc.config(api),
				ExpectError: refusal(tc.name, "creating", tc.create),
			}}
			if tc.organization {
				// The access's team is refused first and nothing depending on it is planned.
				refused := strings.TrimSuffix(tc.name, "_workspace_access")
				steps = append(steps, tfresource.TestStep{
					PreConfig: func() { api.Me(workspaceToken()) },
					Config:    tc.config(api),
					ExpectError: regexp.MustCompile(`(?s)` + prose(refused+" needs an organization token") + `.*` +
						prose("this is a workspace token for "+testWorkspace+".")),
				})
			}
			steps = append(steps, tfresource.TestStep{
				PreConfig: func() {
					if err := noWrites(api); err != nil {
						t.Error(err)
					}
					api.Me(without())
				},
				Config: tc.config(api),
			})
			tfresource.UnitTest(t, tfresource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
		})
	}
}

// Each action is checked against what it sends: an update against the update capability, a
// destroy against the delete one, a replacement against the create one, and a plan that changes
// nothing against none.
func TestTokenCheckNamesWhatEachActionNeeds(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)

	tfresource.UnitTest(t, tfresource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []tfresource.TestStep{
			{Config: teamConfig(api, "Platform", "")},
			{
				PreConfig: func() {
					api.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, Capabilities: []costnative.APITokenCapability{costnative.APITokenCapabilityViewUsers}})
				},
				Config:   teamConfig(api, "Platform", ""),
				PlanOnly: true,
			},
			{
				PreConfig:   func() { api.Me(without(costnative.APITokenCapabilityManageTeam)) },
				Config:      teamConfig(api, "Renamed", ""),
				ExpectError: refusal("costnative_team", "updating", costnative.APITokenCapabilityManageTeam),
			},
			{
				PreConfig:   func() { api.Me(without(costnative.APITokenCapabilityDeleteTeam)) },
				Config:      teamConfig(api, "Platform", ""),
				Destroy:     true,
				ExpectError: refusal("costnative_team", "destroying", costnative.APITokenCapabilityDeleteTeam),
			},
			{
				PreConfig: func() { api.Me(without()) },
				Config:    teamConfig(api, "Platform", ""),
				Check: func(*terraform.State) error {
					if got := api.Requests(http.MethodPatch, ""); len(got) != 0 {
						return fmt.Errorf("renamed although the token could not: %+v", got)
					}
					if len(api.IDs("/v1/teams")) != 1 {
						return fmt.Errorf("teams = %v, want the one created", api.IDs("/v1/teams"))
					}
					return nil
				},
			},
		},
	})
}

// A replacement sends a delete and a create, never an update: it is checked against those, so a
// token without the update capability replaces, and one without the delete or the create one is
// refused before the old object is deleted.
func TestTokenCheckChecksAReplacementAgainstDeleteAndCreate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	// A new cadence replaces a budget.
	cadence := func(count int) string { return fmt.Sprintf("  interval_count = %d\n", count) }

	tfresource.UnitTest(t, tfresource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []tfresource.TestStep{
			{Config: budgetConfig(api, "Platform", "500", cadence(1))},
			{
				PreConfig: func() { api.Me(without(costnative.APITokenCapabilityUpdateBudget)) },
				Config:    budgetConfig(api, "Platform", "500", cadence(2)),
				Check: func(*terraform.State) error {
					if got := api.Requests(http.MethodDelete, ""); len(got) != 1 {
						return fmt.Errorf("deletes = %+v, want the replaced budget's", got)
					}
					return nil
				},
			},
			{
				PreConfig:   func() { api.Me(without(costnative.APITokenCapabilityDeleteBudget)) },
				Config:      budgetConfig(api, "Platform", "500", cadence(3)),
				ExpectError: refusal("costnative_budget", "replacing", costnative.APITokenCapabilityDeleteBudget),
			},
			{
				PreConfig:   func() { api.Me(without(costnative.APITokenCapabilityCreateBudget)) },
				Config:      budgetConfig(api, "Platform", "500", cadence(3)),
				ExpectError: refusal("costnative_budget", "replacing", costnative.APITokenCapabilityCreateBudget),
			},
			{
				PreConfig: func() {
					if got := api.Requests(http.MethodDelete, ""); len(got) != 1 {
						t.Errorf("deleted a budget although its replacement was refused: %+v", got)
					}
					api.Me(without())
				},
				Config:   budgetConfig(api, "Platform", "500", cadence(2)),
				PlanOnly: true,
			},
		},
	})
}

// A replacement forced by a change of a widget's kind is told from an update the same way, so a token
// without updateDashboard is refused each with its own verb.
func TestTokenCheckTellsAConditionalReplacementFromAnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	narrowed := func() { api.Me(without(costnative.APITokenCapabilityUpdateDashboard)) }
	refused := func(action string) *regexp.Regexp {
		return refusal("costnative_dashboard_widget", action, costnative.APITokenCapabilityUpdateDashboard)
	}

	tfresource.UnitTest(t, tfresource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []tfresource.TestStep{
			{Config: tokenWidget(api, "Spend", textWidget)},
			{PreConfig: narrowed, Config: tokenWidget(api, "Spend", reportOfWidget), ExpectError: refused("replacing")},
			{PreConfig: narrowed, Config: tokenWidget(api, "Costs", textWidget), ExpectError: refused("updating")},
			{PreConfig: func() { api.Me(without()) }, Config: tokenWidget(api, "Spend", textWidget), PlanOnly: true},
		},
	})
}

const (
	textWidget     = `text = { content = "Notes" }`
	reportOfWidget = `cost_report = { cost_report_id = "crp_0000000000000000000001" }`
)

// tokenWidget is a dashboard widget of the kind its block says.
func tokenWidget(api *fakeapi.Server, title, block string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_dashboard_widget" "w" {
  dashboard_id = %q
  title        = %q
  %s
  position     = { x = 0, y = 0, width = 6, height = 4 }
}
`, versionedDashboard, title, block)
}

// A call, or a part of one, only some configurations send is required exactly when the plan sends it: a
// dashboard created with a saved filter attaches it with updateDashboard, one created without does not.
func TestTokenCheckRequiresTheConditionalCallsThePlanSends(t *testing.T) {
	t.Parallel()
	const savedFilter = "  saved_filter_id = \"flt_0000000000000000000001\"\n"
	const cql = "costs.service = 'Amazon EC2'"
	filtered := fmt.Sprintf("  name   = \"EC2\"\n  filter = %q\n", cql)
	of := func(address, attrs string) func(*fakeapi.Server) string {
		return func(api *fakeapi.Server) string { return inWorkspace(api, address, attrs) }
	}
	access := func(attrs string) func(*fakeapi.Server) string {
		return func(api *fakeapi.Server) string {
			return grantConfig(api, "team_0000000000000000000001", "canView", attrs)
		}
	}
	widget := func(block string) func(*fakeapi.Server) string {
		return func(api *fakeapi.Server) string { return tokenWidget(api, "Costs", block) }
	}
	for name, tc := range map[string]struct {
		config  func(*fakeapi.Server) string
		lacking costnative.APITokenCapability
	}{
		"a dashboard's saved filter": {of("costnative_dashboard.d", "  name = \"Spend\"\n"+savedFilter), costnative.APITokenCapabilityUpdateDashboard},
		"a folder's saved filter":    {of("costnative_folder.f", "  name = \"Spend\"\n"+savedFilter), costnative.APITokenCapabilityUpdateFolder},
		"a link created switched off": {func(api *fakeapi.Server) string {
			return workspaceConnectionConfig(api, "  is_enabled = false\n")
		}, costnative.APITokenCapabilityRemoveWorkspaceConnection},
		"a cost report's CQL": {of("costnative_cost_report.r", filtered), costnative.APITokenCapabilityViewCosts},
		"an allocation rule's CQL": {of("costnative_allocation_rule.r", filtered+"  segment_id = \"seg_0000000000000000000001\"\n"),
			costnative.APITokenCapabilityViewCosts},
		"a saved filter's CQL": {of("costnative_saved_filter.f", filtered), costnative.APITokenCapabilityViewCosts},
		"a calculation's CQL": {of("costnative_calculation.c", fmt.Sprintf(
			"  name    = \"EC2 share\"\n  formula = \"A / B\"\n  inputs  = [{ letter = \"A\", filter = %q }, { letter = \"B\" }]\n", cql)),
			costnative.APITokenCapabilityViewCosts},
		"a budget widget": {widget(`budget = { budget_id = "bud_0000000000000000000001" }`), costnative.APITokenCapabilityViewBudgets},
		"a savings view widget": {widget(`savings_view = { savings_view_id = "svw_0000000000000000000001" }`),
			costnative.APITokenCapabilityViewSavingsFindings},
		"a default dashboard": {access(fmt.Sprintf("  default_dashboard_id = %q\n", aDefaultDashboard)), costnative.APITokenCapabilityViewDashboards},
		"a default saved filter": {access(fmt.Sprintf("  report_defaults = { saved_filter_id = %q }\n", aDefaultFilter)),
			costnative.APITokenCapabilityViewCostReports},
		"a default cost basis": {access("  report_defaults = { cost_basis = \"billed\" }\n"), costnative.APITokenCapabilityViewCostReports},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Me(without(tc.lacking))
			config := tc.config(api)
			tfresource.UnitTest(t, tfresource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []tfresource.TestStep{{
					Config: config, ExpectError: refusal(resourceName.FindStringSubmatch(config)[1], "creating", tc.lacking),
				}},
			})
			if err := noWrites(api); err != nil {
				t.Error(err)
			}
		})
	}
}

var resourceName = regexp.MustCompile(`resource "([a-z_]+)"`)

// A configuration that leaves the part out needs none of what it takes.
func TestTokenCheckDoesNotRequireWhatOnlySomeConfigurationsSend(t *testing.T) {
	t.Parallel()
	t.Run("a grant without defaults", func(t *testing.T) {
		t.Parallel()
		api, _, team, _ := grantedTeam(t)
		api.Me(without(costnative.APITokenCapabilityViewDashboards, costnative.APITokenCapabilityViewCostReports))
		tfresource.UnitTest(t, tfresource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps:                    []tfresource.TestStep{{Config: grantConfig(api, team, "canView")}},
		})
	})

	t.Run("a widget of text", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		widgetFake(api)
		api.Me(without(costnative.APITokenCapabilityViewBudgets, costnative.APITokenCapabilityViewSavingsFindings))
		tfresource.UnitTest(t, tfresource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps:                    []tfresource.TestStep{{Config: tokenWidget(api, "Notes", textWidget)}},
		})
	})

	// Turning a budget widget into a table needs viewBudgets, and neither an edit of its title nor turning
	// it back does.
	t.Run("a budget widget turned into a table", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		widgetFake(api)
		budget := func(title, display string) string {
			return tokenWidget(api, title, fmt.Sprintf(`budget = { budget_id = "bud_0000000000000000000001", display = %q }`, display))
		}
		narrowed := func() { api.Me(without(costnative.APITokenCapabilityViewBudgets)) }
		tfresource.UnitTest(t, tfresource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []tfresource.TestStep{
				{Config: budget("Cloud budget", "kpi")},
				{
					PreConfig: narrowed, Config: budget("Cloud budget", "table"),
					ExpectError: refusal("costnative_dashboard_widget", "updating", costnative.APITokenCapabilityViewBudgets),
				},
				{PreConfig: narrowed, Config: budget("Cloud costs", "kpi")},
				{PreConfig: func() { api.Me(without()) }, Config: budget("Cloud costs", "table")},
				{PreConfig: narrowed, Config: budget("Cloud budget", "table")},
				{PreConfig: narrowed, Config: budget("Cloud budget", "kpi")},
			},
		})
	})

	t.Run("a schedule without a savings block", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		scheduleFake(api)
		api.Me(without(costnative.APITokenCapabilityViewSavingsFindings))
		config := func(blocks string) string {
			return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_report_schedule" "s" {
  workspace_id   = %q
  cost_report_id = %q
  name           = "Weekly"
  frequency  = "weekly"
  channel_ids    = [%q]
%s}
`, testWorkspace, versionedReport, versionedChannel, blocks)
		}
		tfresource.UnitTest(t, tfresource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []tfresource.TestStep{
				{
					Config:      config("  blocks = [{ type = \"savings\", savings_view_id = \"svw_0000000000000000000001\" }]\n"),
					ExpectError: refusal("costnative_report_schedule", "creating", costnative.APITokenCapabilityViewSavingsFindings),
				},
				{Config: config("")},
			},
		})
	})
}

// A resource whose provider was not configured, as during validation, checks nothing.
func TestTokenCheckSkipsAnUnconfiguredProvider(t *testing.T) {
	t.Parallel()
	resp := &resource.ModifyPlanResponse{}
	resources.CheckToken(t.Context(), nil, "costnative_team", resources.Needs{Create: []costnative.APITokenCapability{costnative.APITokenCapabilityCreateTeam}},
		resource.ModifyPlanRequest{}, resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("diagnostics = %v", resp.Diagnostics)
	}
}

func TestEveryResourceChecksItsToken(t *testing.T) {
	t.Parallel()
	for _, newResource := range provider.New("test")().Resources(t.Context()) {
		if _, ok := newResource().(resource.ResourceWithModifyPlan); !ok {
			t.Errorf("%T does not check its token at plan", newResource())
		}
	}
}

// A workspace token reaches its own workspace alone, so a resource named in another one is refused at
// plan, naming both, and the same resource in the token's workspace applies.
func TestTokenCheckRefusesAnotherWorkspaceThanTheTokens(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	api.Me(workspaceToken())
	folder := func(workspace string) string {
		return strings.Replace(folderConfig(api, "Finance"), testWorkspace, workspace, 1)
	}

	tfresource.UnitTest(t, tfresource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []tfresource.TestStep{
			{
				Config: folder(otherWorkspace),
				ExpectError: regexp.MustCompile(`(?s)` + prose("The API token cannot reach the workspace of costnative_folder") + `.*` +
					prose("costnative_folder is in workspace "+otherWorkspace+"; this is a workspace token for "+testWorkspace+".")),
			},
			{
				Config: withoutWorkspace(api, folder(testWorkspace), otherWorkspace),
				ExpectError: regexp.MustCompile(`(?s)` + prose("The API token cannot reach the workspace of costnative_folder") + `.*` +
					prose("costnative_folder is in workspace "+otherWorkspace)),
			},
			{
				PreConfig: func() {
					if err := noWrites(api); err != nil {
						t.Error(err)
					}
				},
				Config: folder(testWorkspace),
			},
		},
	})
}

// A token short of several capabilities is told all of them at once, so one new token is enough.
func TestTokenCheckNamesEveryMissingCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	api.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "empty"})

	tfresource.UnitTest(t, tfresource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []tfresource.TestStep{{
			Config: folderConfig(api, "Finance"),
			ExpectError: regexp.MustCompile(`(?s)` + prose("The API token lacks `createFolder` and `viewCostReports`,") + `.*` +
				prose("create a token that carries them in Settings, API tokens.")),
		}},
	})
	if err := noWrites(api); err != nil {
		t.Error(err)
	}
}
