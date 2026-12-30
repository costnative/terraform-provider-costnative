package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestAccFolder_nested(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFolderConfig(rName, "Child"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_folder.parent", "id"),
					resource.TestCheckResourceAttr("costnative_folder.parent", "name", rName),
					resource.TestCheckResourceAttr("costnative_folder.child", "name", "Child"),
					resource.TestCheckResourceAttrPair(
						"costnative_folder.child", "parent_folder_id", "costnative_folder.parent", "id"),
				),
			},
			{
				ResourceName:      "costnative_folder.child",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Rename in place
			{
				Config: testAccFolderConfig(rName, "Renamed"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_folder.child", "name", "Renamed"),
				),
			},
			testAccDefaultWorkspaceStep(testAccFolderConfig(rName, "Renamed"), "costnative_folder",
				fmt.Sprintf("  name = %q\n", rName+" default")),
		},
	})
}

// Removing a folder's parent moves the same folder to the top of the tree.
func TestAccFolder_movedToTopInPlace(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	topLevel := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_folder" "parent" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}

resource "costnative_folder" "child" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Child"
}
`, rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFolderConfig(rName, "Child"),
				Check:  testAccKeepsID("costnative_folder.child", &id),
			},
			{
				Config: topLevel,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_folder.child", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_folder.child", "parent_folder_id"),
					testAccKeepsID("costnative_folder.child", &id),
				),
			},
			{Config: topLevel, PlanOnly: true},
		},
	})
}

// A saved filter attached to a folder reads back on the folder, survives import, and detaches
// in place when removed from the configuration.
func TestAccFolder_savedFilter(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccFolderSavedFilterConfig(rName, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"costnative_folder.filtered", "saved_filter_id", "costnative_saved_filter.eu", "id"),
				),
			},
			{
				ResourceName:      "costnative_folder.filtered",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccFolderSavedFilterConfig(rName, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_folder.filtered", "saved_filter_id"),
				),
			},
		},
	})
}

func testAccFolderSavedFilterConfig(name string, attached bool) string {
	attr := ""
	if attached {
		attr = "  saved_filter_id = costnative_saved_filter.eu.id\n"
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_saved_filter" "eu" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  filter       = "costs.region LIKE 'eu-%%'"
}

resource "costnative_folder" "filtered" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, name+" EU", name, attr)
}

func testAccFolderConfig(name, child string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_folder" "parent" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}

resource "costnative_folder" "child" {
  workspace_id     = costnative_workspace.fixture.id
  name             = %q
  parent_folder_id = costnative_folder.parent.id
}
`, name, child)
}

// testAccDefaultWorkspaceStep adds a resourceType "defaulted" with body and no workspace_id, created
// through a provider whose default workspace is the fixture's, and requires state to record that
// workspace. base must already hold the fixture from an earlier step, so the provider's workspace
// is known when Terraform configures it.
func testAccDefaultWorkspaceStep(base, resourceType, body string) resource.TestStep {
	return resource.TestStep{
		Config: base + fmt.Sprintf(`
provider "costnative" {
  alias        = "fixture_default"
  workspace_id = costnative_workspace.fixture.id
}

resource %q "defaulted" {
  provider = costnative.fixture_default
%s}
`, resourceType, body),
		Check: resource.TestCheckResourceAttrPair(
			resourceType+".defaulted", "workspace_id", "costnative_workspace.fixture", "id"),
	}
}
