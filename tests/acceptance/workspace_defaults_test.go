package acceptance

import (
	"context"
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A workspace, a dashboard and a saved filter in it, and both as its defaults apply in one run, which
// also renames the workspace afterwards. A default cleared in the app is set back, and removing the
// resource leaves the workspace without defaults.
func TestAccWorkspaceDefaults_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const name = "costnative_workspace_defaults.test"
	var workspace, dashboard, filter trackedObject
	config := func(workspaceName, defaults string) string {
		return testAccWorkspaceFixture(workspaceName) + `
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Overview"
}

resource "costnative_saved_filter" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "AWS"
  filter       = "costs.provider = 'aws'"
}
` + defaults
	}
	const both = `
resource "costnative_workspace_defaults" "test" {
  workspace_id         = costnative_workspace.fixture.id
  default_dashboard_id = costnative_dashboard.test.id
  report_defaults      = { saved_filter_id = costnative_saved_filter.test.id }
}
`
	stored := func(wantDefaults bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			ws, err := testAccClient().GetWorkspace(context.Background(), workspace.id)
			if err != nil {
				return err
			}
			want := "none none"
			if wantDefaults {
				want = dashboard.id + " " + filter.id
			}
			if got := testAccOrNone(ws.DefaultDashboardID) + " " + testAccOrNone(ws.ReportDefaults.SavedFilterID); got != want {
				return fmt.Errorf("workspace %s has the defaults %s, want %s", workspace.id, got, want)
			}
			return nil
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_workspace", workspaceExists),
		Steps: []resource.TestStep{
			{
				Config: config(rName, both),
				Check: resource.ComposeTestCheckFunc(
					testAccRemember("costnative_workspace.fixture", &workspace),
					testAccRemember("costnative_dashboard.test", &dashboard),
					testAccRemember("costnative_saved_filter.test", &filter),
					stored(true),
				),
			},
			testAccImportPlansNothing(name),
			{
				PreConfig: func() {
					if _, err := testAccClient().UpdateWorkspace(context.Background(), workspace.id, costnative.UpdateWorkspaceRequest{
						DefaultDashboardID: costnative.Null[string](),
					}); err != nil {
						t.Fatalf("clearing the default dashboard as the app would: %v", err)
					}
				},
				Config: config(rName+" renamed", both),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_workspace.fixture", plancheck.ResourceActionUpdate),
					plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate),
				}},
				Check: stored(true),
			},
			{Config: config(rName+" renamed", ""), Check: stored(false)},
		},
	})
}
