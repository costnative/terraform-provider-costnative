package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var savingsDeclineRuleExists = existsByGet((*costnative.Client).GetSavingsDeclineRule)

// A decline rule round-trips through the real API, an import plans nothing, a changed attribute replaces the
// rule, and removing it from the configuration deletes it.
func TestAccSavingsDeclineRule_basic(t *testing.T) {
	const address = "costnative_savings_decline_rule.test"
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var replacement trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_savings_decline_rule", savingsDeclineRuleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSavingsDeclineRuleConfig(rName, "  account_id = \"123456789012\"\n  end_date   = \"2099-12-31\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(address, "id"),
					resource.TestCheckResourceAttrPair(address, "workspace_id", "costnative_workspace.fixture", "id"),
					resource.TestCheckResourceAttr(address, "source", "awsCostOptimizationHub"),
					resource.TestCheckResourceAttr(address, "recommendation_type", "Rightsize/Ec2Instance"),
					resource.TestCheckResourceAttr(address, "account_id", "123456789012"),
					resource.TestCheckResourceAttr(address, "end_date", "2099-12-31"),
					resource.TestCheckResourceAttrSet(address, "created_at"),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: testAccSavingsDeclineRuleConfig(rName, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "account_id"),
					resource.TestCheckNoResourceAttr(address, "end_date"),
					testAccRemember(address, &replacement),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&replacement, savingsDeclineRuleExists),
			},
		},
	})
}

func testAccSavingsDeclineRuleConfig(name, extra string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_savings_decline_rule" "test" {
  workspace_id        = costnative_workspace.fixture.id
  source              = "awsCostOptimizationHub"
  recommendation_type = "Rightsize/Ec2Instance"
  reason              = "The platform team resizes these itself"
%s}
`, extra)
}
