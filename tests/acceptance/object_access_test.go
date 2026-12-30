package acceptance

import (
	"context"
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// accessIs checks what the API says of the access of the object in object's state, read through get.
func accessIs(
	object string,
	get func(*costnative.Client, context.Context, string, ...costnative.RequestOption) (*costnative.ObjectAccess, error),
	restricted bool, grants int,
) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[object]
		if !ok {
			return fmt.Errorf("%s not in state", object)
		}
		access, err := get(testAccClient(), context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("reading the access of %s: %w", object, err)
		}
		if access.IsRestricted != restricted || len(access.Grants) != grants {
			return fmt.Errorf("%s: restricted %t with %d grants, want %t with %d", object, access.IsRestricted,
				len(access.Grants), restricted, grants)
		}
		return nil
	}
}

func testAccDashboardAccessConfig(name, grants string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
%s`, name, grants)
}

func dashboardAccessBlock(grants string) string {
	return fmt.Sprintf(`
resource "costnative_dashboard_access" "test" {
  dashboard_id = costnative_dashboard.test.id
  grants       = [%s]
}
`, grants)
}

// A dashboard restricted to the organization at Can view, imported, raised to Can edit, the
// restriction lifted when the resource goes while the dashboard stays, and then both destroyed.
// Teams and people are granted in the wire tests: the token this suite runs with may not create a
// team, and the admin key that may carries no dashboard capability.
func TestAccDashboardAccess_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const dashboard, access = "costnative_dashboard.test", "costnative_dashboard_access.test"
	org := func(level string) string {
		return fmt.Sprintf(`{ principal_type = "organization", access_level = %q }`, level)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardAccessConfig(rName, dashboardAccessBlock(org("canView"))),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(access, "id", dashboard, "id"),
					resource.TestCheckTypeSetElemNestedAttrs(access, "grants.*", map[string]string{
						"principal_type": "organization", "access_level": "canView",
					}),
					accessIs(dashboard, (*costnative.Client).GetDashboardAccess, true, 1),
				),
			},
			testAccImportPlansNothing(access),
			{
				Config: testAccDashboardAccessConfig(rName, dashboardAccessBlock(org("canEdit"))),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemNestedAttrs(access, "grants.*", map[string]string{
						"principal_type": "organization", "access_level": "canEdit",
					}),
					accessIs(dashboard, (*costnative.Client).GetDashboardAccess, true, 1),
				),
			},
			{
				Config: testAccDashboardAccessConfig(rName, ""),
				Check:  accessIs(dashboard, (*costnative.Client).GetDashboardAccess, false, 0),
			},
		},
	})
}

// A cost report and a cost alert restricted to the organization's Owners alone, each through its own
// resource, and lifted when they go.
func TestAccReportAndAlertAccess_ownersOnly(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	base := testAccCostAlertConfig(rName, 20, false, "") + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  date_range   = "last30Days"
}
`, rName)
	restricted := base + `
resource "costnative_cost_report_access" "test" {
  cost_report_id = costnative_cost_report.test.id
  grants         = []
}

resource "costnative_cost_alert_access" "test" {
  cost_alert_id = costnative_cost_alert.test.id
  grants        = []
}
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: restricted,
				Check: resource.ComposeTestCheckFunc(
					accessIs("costnative_cost_report.test", (*costnative.Client).GetCostReportAccess, true, 0),
					accessIs("costnative_cost_alert.test", (*costnative.Client).GetCostAlertAccess, true, 0),
				),
			},
			testAccImportPlansNothing("costnative_cost_report_access.test"),
			testAccImportPlansNothing("costnative_cost_alert_access.test"),
			{
				Config: base,
				Check: resource.ComposeTestCheckFunc(
					accessIs("costnative_cost_report.test", (*costnative.Client).GetCostReportAccess, false, 0),
					accessIs("costnative_cost_alert.test", (*costnative.Client).GetCostAlertAccess, false, 0),
				),
			},
		},
	})
}

// A folder restricted to the organization at Can view, imported, and lifted when the resource goes
// while the folder stays and is renamed in the same apply; the folder then reads back unrestricted
// through its own GET too. Each change to the restriction moves the folder's version, which neither
// the rename nor the destroy that follows may refuse.
func TestAccFolderAccess_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const folder, access = "costnative_folder.test", "costnative_folder_access.test"
	folderConfig := func(name string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_folder" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
`, name)
	}
	restricted := folderConfig(rName) + `
resource "costnative_folder_access" "test" {
  folder_id = costnative_folder.test.id
  grants    = [{ principal_type = "organization", access_level = "canView" }]
}
`
	folderIsRestricted := func(want bool) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			rs, ok := s.RootModule().Resources[folder]
			if !ok {
				return fmt.Errorf("%s not in state", folder)
			}
			read, err := testAccClient().GetFolder(context.Background(), rs.Primary.ID)
			if err != nil {
				return fmt.Errorf("reading %s: %w", folder, err)
			}
			if read.IsRestricted != want {
				return fmt.Errorf("%s: isRestricted %t, want %t", folder, read.IsRestricted, want)
			}
			return nil
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: restricted,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(access, "id", folder, "id"),
					accessIs(folder, (*costnative.Client).GetFolderAccess, true, 1),
					folderIsRestricted(true),
				),
			},
			testAccImportPlansNothing(access),
			{
				Config: folderConfig(rName + "-renamed"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(folder, "name", rName+"-renamed"),
					accessIs(folder, (*costnative.Client).GetFolderAccess, false, 0),
					folderIsRestricted(false),
				),
			},
		},
	})
}
