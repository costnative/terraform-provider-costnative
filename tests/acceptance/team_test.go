package acceptance

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccUseAdminKey runs the test with COSTNATIVE_ACC_ADMIN_API_KEY, an organization token that
// also administers teams and notification channels, which the "Read and write" preset in COSTNATIVE_TERRAFORM_TOKEN does not.
func testAccUseAdminKey(t *testing.T) {
	t.Helper()
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", testAccRequireEnv(t, "COSTNATIVE_ACC_ADMIN_API_KEY", "an organization token that administers teams and notification channels"))
}

var teamExists = existsByGet((*costnative.Client).GetTeam)

func TestAccTeam_withWorkspaceAccess(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var team trackedObject

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamConfig(rName, rName, "canView", "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team.test", "name", rName),
					resource.TestCheckResourceAttrSet("costnative_team.test", "created_at"),
					resource.TestCheckResourceAttr("costnative_team_workspace_access.test", "access_level", "canView"),
					resource.TestCheckResourceAttrPair("costnative_team_workspace_access.test", "default_dashboard_id",
						"costnative_dashboard.first", "id"),
					testAccCheckTeamAccess("costnative_team.test", "canView", "costnative_dashboard.first"),
					testAccRemember("costnative_team.test", &team),
				),
			},
			{
				ResourceName:      "costnative_team.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "costnative_team_workspace_access.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeamConfig(rName, rName+" renamed", "canEdit", "second"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttrPair("costnative_team_workspace_access.test", "default_dashboard_id",
						"costnative_dashboard.second", "id"),
					testAccCheckTeamAccess("costnative_team.test", "canEdit", "costnative_dashboard.second"),
				),
			},
			{
				Config: testAccTeamConfig(rName, rName+" renamed", "canEdit", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_team_workspace_access.test", "default_dashboard_id"),
					testAccCheckTeamAccess("costnative_team.test", "canEdit", ""),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&team, teamExists),
			},
		},
	})
}

// A grant's default scope and amount reach the API, survive an import and a level change, and
// removing them from the configuration clears them.
func TestAccTeam_reportDefaults(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamReportDefaultsConfig(rName, "canView", true, "billed"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_team_workspace_access.test", "report_defaults.saved_filter_id",
						"costnative_saved_filter.scope", "id"),
					resource.TestCheckResourceAttr("costnative_team_workspace_access.test", "report_defaults.cost_basis", "billed"),
					testAccCheckTeamReportDefaults(true, "billed"),
				),
			},
			{
				ResourceName:      "costnative_team_workspace_access.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeamReportDefaultsConfig(rName, "canEdit", true, "contracted"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_workspace_access.test", "access_level", "canEdit"),
					testAccCheckTeamReportDefaults(true, "contracted"),
				),
			},
			{
				Config: testAccTeamReportDefaultsConfig(rName, "canEdit", false, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_team_workspace_access.test", "report_defaults.saved_filter_id"),
					resource.TestCheckNoResourceAttr("costnative_team_workspace_access.test", "report_defaults.cost_basis"),
					testAccCheckTeamReportDefaults(false, ""),
				),
			},
		},
	})
}

// testAccTeamReportDefaultsConfig grants the team level on the fixture workspace, with the
// workspace's saved filter as its default scope when scoped, and amount as its default amount when
// not empty.
func testAccTeamReportDefaultsConfig(name, level string, scoped bool, amount string) string {
	attrs := ""
	if scoped {
		attrs += "    saved_filter_id = costnative_saved_filter.scope.id\n"
	}
	if amount != "" {
		attrs += fmt.Sprintf("    cost_basis      = %q\n", amount)
	}
	if attrs != "" {
		attrs = "  report_defaults = {\n" + attrs + "  }\n"
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_saved_filter" "scope" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s scope"
  filter       = "costs.provider = 'aws'"
}

resource "costnative_team" "test" {
  name = %[1]q
}

resource "costnative_team_workspace_access" "test" {
  team_id      = costnative_team.test.id
  workspace_id = costnative_workspace.fixture.id
  access_level = %[2]q
%[3]s}
`, name, level, attrs)
}

// testAccTeamAccess is the workspaces a team reads, as its own list answers them.
func testAccTeamAccess(ctx context.Context, client *costnative.Client, teamID string) ([]costnative.TeamWorkspaceAccess, error) {
	var held []costnative.TeamWorkspaceAccess
	for access, err := range client.AllTeamWorkspaceAccess(ctx, teamID, costnative.ListTeamWorkspaceAccessParams{}) {
		if err != nil {
			return nil, err
		}
		held = append(held, access)
	}
	return held, nil
}

// testAccCheckTeamReportDefaults reads the team's access back through the API and finds the fixture
// workspace with the saved filter as its scope when scoped, and amount, or none when empty.
func testAccCheckTeamReportDefaults(scoped bool, amount string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		team := s.RootModule().Resources["costnative_team.test"].Primary.ID
		workspace := s.RootModule().Resources["costnative_workspace.fixture"].Primary.ID
		filter := s.RootModule().Resources["costnative_saved_filter.scope"].Primary.ID
		held, err := testAccTeamAccess(context.Background(), testAccClient(), team)
		if err != nil {
			return err
		}
		for _, a := range held {
			if a.WorkspaceID != workspace {
				continue
			}
			gotFilter, gotAmount := "", ""
			if a.ReportDefaults.SavedFilterID != nil {
				gotFilter = *a.ReportDefaults.SavedFilterID
			}
			if a.ReportDefaults.CostBasis != nil {
				gotAmount = string(*a.ReportDefaults.CostBasis)
			}
			if (gotFilter == filter) != scoped || (!scoped && gotFilter != "") || gotAmount != amount {
				return fmt.Errorf("team %s defaults on %s = %q, %q, want scoped=%v, %q", team, workspace, gotFilter, gotAmount, scoped, amount)
			}
			return nil
		}
		return fmt.Errorf("team %s has no access to %s", team, workspace)
	}
}

// A team's description and visibility reach the API, survive an import, and removing them from the
// configuration clears the description and opens the team to the organization again.
func TestAccTeam_descriptionAndVisibility(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamSettingsConfig(rName, "Owns the card processor", "members"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team.test", "description", "Owns the card processor"),
					resource.TestCheckResourceAttr("costnative_team.test", "visibility", "members"),
					testAccCheckTeamSettings("costnative_team.test", "Owns the card processor", "members"),
				),
			},
			{
				ResourceName:      "costnative_team.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccTeamSettingsConfig(rName, "", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_team.test", "description"),
					resource.TestCheckResourceAttr("costnative_team.test", "visibility", "organization"),
					testAccCheckTeamSettings("costnative_team.test", "", "organization"),
				),
			},
		},
	})
}

// testAccTeamSettingsConfig is a team with the description and visibility given, each left out
// when empty.
func testAccTeamSettingsConfig(name, description, visibility string) string {
	attrs := ""
	if description != "" {
		attrs += fmt.Sprintf("  description = %q\n", description)
	}
	if visibility != "" {
		attrs += fmt.Sprintf("  visibility  = %q\n", visibility)
	}
	return fmt.Sprintf(`
resource "costnative_team" "test" {
  name = %q
%s}
`, name, attrs)
}

// testAccCheckTeamSettings reads the team back through the API and finds the description, none
// when empty, and the visibility.
func testAccCheckTeamSettings(address, description, visibility string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		detail, err := testAccClient().GetTeam(context.Background(), s.RootModule().Resources[address].Primary.ID)
		if err != nil {
			return err
		}
		got := ""
		if detail.Description != nil {
			got = *detail.Description
		}
		if got != description || string(detail.Visibility) != visibility {
			return fmt.Errorf("team description = %q, visibility = %q; want %q, %q", got, detail.Visibility, description, visibility)
		}
		return nil
	}
}

// The "Read and write" preset leaves team administration out, so the provider refuses a team with
// it at plan, naming the capability, before anything is created.
func TestAccTeam_readAndWriteTokenIsRefused(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
resource "costnative_team" "test" {
  name = %q
}
`, rName),
			ExpectError: regexp.MustCompile("lacks\\s+`createTeam`"),
		}},
	})
}

// A token whose creator is no longer an Owner holds viewWorkspace but is answered not found for whatever is
// in a workspace that creator cannot view, so a refresh under it must keep a team's grant and a dashboard there
// rather than drop them from state, and the destroy, back under a token that sees everything, must still send
// both DELETEs. The other fixtures are made through the API, not in the configuration, because only these two
// are what the refresh under the bounded token is asked to keep.
func TestAccTeam_accessKeptUnderATokenThatCannotViewItsWorkspace(t *testing.T) {
	testAccUseAdminKey(t)
	bounded := testAccRequireEnv(t, "COSTNATIVE_ACC_BOUNDED_API_KEY",
		"a token with viewUsers and viewWorkspace whose creator is an Editor")
	admin := os.Getenv("COSTNATIVE_TERRAFORM_TOKEN")
	ctx := context.Background()
	rName := acctest.RandomWithPrefix("tf-acc-test")

	// testAccClient reads COSTNATIVE_TERRAFORM_TOKEN when it is called, so each client is built once, on its key.
	adminClient := testAccClient()
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", bounded)
	boundedClient := testAccClient()
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", admin)

	workspace, err := adminClient.CreateWorkspace(ctx, costnative.CreateWorkspaceRequest{Name: rName + "-ws", Currency: "EUR"})
	if err != nil {
		t.Fatalf("creating the fixture workspace: %v", err)
	}
	t.Cleanup(func() {
		if err := adminClient.DeleteWorkspace(ctx, workspace.ID); err != nil && !costnative.IsNotFound(err) {
			t.Errorf("deleting the fixture workspace %s: %v", workspace.ID, err)
		}
	})
	// Visible to the organization: a Members-only team answers the Editor's token 404, which would
	// take the deleted-team path instead.
	visibility := costnative.TeamVisibilityOrganization
	team, err := adminClient.CreateTeam(ctx, costnative.CreateTeamRequest{Name: rName, Visibility: &visibility})
	if err != nil {
		t.Fatalf("creating the fixture team: %v", err)
	}
	t.Cleanup(func() {
		if err := adminClient.DeleteTeam(ctx, team.ID); err != nil && !costnative.IsNotFound(err) {
			t.Errorf("deleting the fixture team %s: %v", team.ID, err)
		}
	})
	// A new workspace grants Everyone the organization's default level, through which the Editor
	// would see it.
	everyone := ""
	for candidate, err := range adminClient.AllTeams(ctx, costnative.ListTeamsParams{}) {
		if err != nil {
			t.Fatalf("listing teams: %v", err)
		}
		if candidate.IsSystemTeam {
			everyone = candidate.ID
			break
		}
	}
	if everyone == "" {
		t.Fatal("the organization lists no Everyone team")
	}
	if _, err := adminClient.SetTeamWorkspaceAccess(ctx, everyone, workspace.ID,
		costnative.SetTeamWorkspaceAccessRequest{AccessLevel: costnative.WorkspaceAccessLevelNoAccess}); err != nil {
		t.Fatalf("taking Everyone's access to the fixture workspace: %v", err)
	}

	// The case passes vacuously unless the bounded token gets the scoped listing on this workspace.
	me, err := boundedClient.GetMe(ctx)
	if err != nil {
		t.Fatalf("reading the bounded token: %v", err)
	}
	for _, needed := range []costnative.APITokenCapability{costnative.APITokenCapabilityViewWorkspace, costnative.APITokenCapabilityViewUsers} {
		if !slices.Contains(me.Capabilities, needed) {
			t.Fatalf("the bounded token lacks %s, so it would not get the scoped listing", needed)
		}
	}
	if _, err := boundedClient.GetWorkspace(ctx, workspace.ID); !costnative.IsNotFound(err) {
		t.Fatalf("the bounded token read the fixture workspace %s with %v, want not found, as for one that is gone", workspace.ID, err)
	}

	config := fmt.Sprintf(`
resource "costnative_team_workspace_access" "test" {
  team_id      = %[1]q
  workspace_id = %[2]q
  access_level = "canView"
}

resource "costnative_dashboard" "test" {
  workspace_id = %[2]q
  name         = %[3]q
}
`, team.ID, workspace.ID, rName)
	const dashboard = "costnative_dashboard.test"
	var dashboardID string
	dashboardHeld := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			_, err := adminClient.GetDashboard(ctx, dashboardID)
			if err != nil && !costnative.IsNotFound(err) {
				return err
			}
			if got := err == nil; got != want {
				return fmt.Errorf("dashboard %s exists: %t, want %t", dashboardID, got, want)
			}
			return nil
		}
	}
	granted := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			held, err := testAccTeamAccess(ctx, adminClient, team.ID)
			if err != nil {
				return err
			}
			got := slices.ContainsFunc(held, func(a costnative.TeamWorkspaceAccess) bool {
				return a.WorkspaceID == workspace.ID && (!want || a.AccessLevel == "canView")
			})
			if got != want {
				return fmt.Errorf("team %s access = %s, want canView on %s: %t",
					team.ID, describeTeamAccess(held), workspace.ID, want)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             resource.ComposeTestCheckFunc(granted(false), dashboardHeld(false)),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_workspace_access.test", "access_level", "canView"),
					granted(true),
					func(s *terraform.State) error {
						dashboardID = s.RootModule().Resources[dashboard].Primary.ID
						return nil
					},
				),
			},
			{
				PreConfig: func() {
					t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", bounded)
					if _, err := boundedClient.GetDashboard(ctx, dashboardID); !costnative.IsNotFound(err) {
						t.Fatalf("the bounded token read dashboard %s with %v, want not found, as for one that is gone", dashboardID, err)
					}
					for access, err := range boundedClient.AllTeamWorkspaceAccess(ctx, team.ID, costnative.ListTeamWorkspaceAccessParams{}) {
						if err != nil {
							t.Fatalf("listing the team's access with the bounded token: %v", err)
						}
						if access.WorkspaceID == workspace.ID {
							t.Fatalf("the bounded token is listed the grant on %s, so the case would not reach the scoped listing", workspace.ID)
						}
					}
				},
				RefreshState: true,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_workspace_access.test", "access_level", "canView"),
					resource.TestCheckResourceAttr(dashboard, "name", rName),
				),
			},
			{
				PreConfig: func() { t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", admin) },
				Config:    config,
				Check:     resource.ComposeTestCheckFunc(granted(true), dashboardHeld(true)),
			},
		},
	})
}

// testAccTeamConfig grants the team level on the fixture workspace, which holds two dashboards, and
// makes the one named by defaultDashboard ("first" or "second") the team's default there, or none
// when it is empty.
func testAccTeamConfig(name, teamName, level, defaultDashboard string) string {
	defaultAttr := ""
	if defaultDashboard != "" {
		defaultAttr = fmt.Sprintf("  default_dashboard_id = costnative_dashboard.%s.id\n", defaultDashboard)
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_dashboard" "first" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s first"
}

resource "costnative_dashboard" "second" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s second"
}

resource "costnative_team" "test" {
  name = %[2]q
}

resource "costnative_team_workspace_access" "test" {
  team_id      = costnative_team.test.id
  workspace_id = costnative_workspace.fixture.id
  access_level = %[3]q
%[4]s}
`, name, teamName, level, defaultAttr)
}

// testAccCheckTeamAccess reads the team back through the API and finds the fixture workspace at
// level, with the dashboard at dashboardAddress as its default, or none when that is empty.
func testAccCheckTeamAccess(address, level, dashboardAddress string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		team := s.RootModule().Resources[address].Primary.ID
		workspace := s.RootModule().Resources["costnative_workspace.fixture"].Primary.ID
		var dashboard *string
		if dashboardAddress != "" {
			id := s.RootModule().Resources[dashboardAddress].Primary.ID
			dashboard = &id
		}
		held, err := testAccTeamAccess(context.Background(), testAccClient(), team)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(held, func(a costnative.TeamWorkspaceAccess) bool {
			return a.WorkspaceID == workspace && string(a.AccessLevel) == level &&
				(a.DefaultDashboardID == nil) == (dashboard == nil) && (dashboard == nil || *a.DefaultDashboardID == *dashboard)
		}) {
			return fmt.Errorf("team %s access = %s, want %s on %s with default dashboard %s",
				team, describeTeamAccess(held), level, workspace, testAccOrNone(dashboard))
		}
		return nil
	}
}

func describeTeamAccess(grants []costnative.TeamWorkspaceAccess) string {
	described := make([]string, len(grants))
	for i, g := range grants {
		described[i] = fmt.Sprintf("%s at %s with default dashboard %s", g.WorkspaceID, g.AccessLevel, testAccOrNone(g.DefaultDashboardID))
	}
	return "[" + strings.Join(described, "; ") + "]"
}
