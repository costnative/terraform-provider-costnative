package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccPartnerConnection is the AWS connection seeded into the acceptance organization, with its two member accounts.
const testAccPartnerConnection = "AWS E2E Partner"

var workspaceConnectionExists = existsByGet((*costnative.Client).GetWorkspaceConnection)

// The seeded connection is enabled in a workspace of the test's own for one account, widened to
// both, imported, paused, respelled with padding the API trims, and removed while the workspace
// stays. It runs on the "Read and write" token a customer is offered, which carries the workspace
// connections.
func TestAccWorkspaceConnection_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_workspace_connection", workspaceConnectionExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConnectionConfig(rName, `["333333333333"]`, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_workspace_connection.test", "id"),
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "connection_name", testAccPartnerConnection),
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "provider_key", "aws"),
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "account_ids.#", "1"),
					resource.TestCheckTypeSetElemAttr("costnative_workspace_connection.test", "account_ids.*", "333333333333"),
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "is_enabled", "true"),
					resource.TestCheckResourceAttrSet("costnative_workspace_connection.test", "created_at"),
					testAccRemember("costnative_workspace_connection.test", &created),
				),
			},
			{
				ResourceName:      "costnative_workspace_connection.test",
				ImportState:       true,
				ImportStateIdFunc: workspaceConnectionImportID("costnative_workspace_connection.test"),
				ImportStateVerify: true,
			},
			{
				Config: testAccWorkspaceConnectionConfig(rName, `["333333333333", "444444444444"]`, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_workspace_connection.test", "account_ids.*", "444444444444"),
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "is_enabled", "false"),
				),
			},
			{
				Config: testAccWorkspaceConnectionConfig(rName, `[" 333333333333", "444444444444 "]`, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace_connection.test", "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_workspace_connection.test", "account_ids.*", " 333333333333"),
					resource.TestCheckTypeSetElemAttr("costnative_workspace_connection.test", "account_ids.*", "444444444444 "),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, workspaceConnectionExists),
			},
		},
	})
}

func testAccWorkspaceConnectionConfig(name, accounts string, enabled bool) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
data "costnative_connection" "partner" {
  name = %q
}

resource "costnative_workspace_connection" "test" {
  workspace_id  = costnative_workspace.fixture.id
  connection_id = data.costnative_connection.partner.id
  account_ids   = %s
  is_enabled    = %t
}
`, testAccPartnerConnection, accounts, enabled)
}

// workspaceConnectionImportID builds the "<workspace ID>:<ID>" a workspace connection is imported by.
func workspaceConnectionImportID(address string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return "", fmt.Errorf("%s not in state", address)
		}
		return rs.Primary.Attributes["workspace_id"] + ":" + rs.Primary.ID, nil
	}
}
