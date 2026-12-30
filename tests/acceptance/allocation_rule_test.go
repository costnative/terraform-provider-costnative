package acceptance

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var allocationRuleExists = existsByGet((*costnative.Client).GetAllocationRule)

// A rule is created with its filter as the JSON document the API returns, which an import reads
// back. The update then narrows the filter in CQL, which the provider keeps while it means what the API stored.
func TestAccAllocationRule_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_allocation_rule", allocationRuleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccAllocationRuleConfig(rName, rName, testAccAllocationRuleJSONFilter, 10),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_allocation_rule.test", "id"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_allocation_rule.test", "priority", "10"),
					resource.TestCheckResourceAttrPair("costnative_allocation_rule.test", "segment_id", "costnative_segment.test", "id"),
					testAccRemember("costnative_allocation_rule.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_allocation_rule.test"),
			{
				Config: testAccAllocationRuleConfig(rName, rName+" renamed", fmt.Sprintf("%q", testAccAllocationRuleCQLFilter), 20),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_allocation_rule.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.test", "filter", testAccAllocationRuleCQLFilter),
					resource.TestCheckResourceAttr("costnative_allocation_rule.test", "priority", "20"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName) + testAccAllocationSegment,
				Check:  testAccCheckRemoved(&created, allocationRuleExists),
			},
		},
	})
}

// testAccAllocationSegment is the segment the rule assigns cost to, kept when the rule is removed.
const testAccAllocationSegment = `
resource "costnative_segment" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
}
`

// testAccAllocationRuleJSONFilter is the CQL filter costs.service = 'AmazonEC2' as the JSON document
// the API stores it as.
const testAccAllocationRuleJSONFilter = `jsonencode([{ field = "serviceName", operator = "in", values = ["AmazonEC2"] }])`

const testAccAllocationRuleCQLFilter = "costs.service = 'AmazonEC2' AND costs.region = 'eu-central-1'"

// testAccAllocationRuleConfig takes the filter as an HCL expression, so a test can pass jsonencode.
func testAccAllocationRuleConfig(name, ruleName, filter string, priority int) string {
	return testAccWorkspaceFixture(name) + testAccAllocationSegment + fmt.Sprintf(`
resource "costnative_allocation_rule" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  priority     = %d
  filter       = %s
  segment_id   = costnative_segment.test.id
}
`, ruleName, priority, filter)
}

// Both rules sit at the API's limits: the longest name, one at the highest priority and one at the
// lowest. An API that narrows either limit refuses an apply the provider's plan let through. The
// second name is 200 UTF-16 code units, as the API counts them, in more than 200 bytes.
func TestAccAllocationRule_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	names := testAccDistinctValues("rule", 2, 200)
	names[1] = "rule-01-" + strings.Repeat("é", 190) + "😀"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_allocation_rule", allocationRuleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + testAccAllocationSegment + fmt.Sprintf(`
resource "costnative_allocation_rule" "last" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  priority     = 1000000
  filter       = %s
  segment_id   = costnative_segment.test.id
}

resource "costnative_allocation_rule" "first" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  priority     = -1000000
  filter       = %s
  segment_id   = costnative_segment.test.id
}
`, names[0], testAccAllocationRuleJSONFilter, names[1], testAccAllocationRuleJSONFilter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.last", "name", names[0]),
					resource.TestCheckResourceAttr("costnative_allocation_rule.last", "priority", "1000000"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.first", "name", names[1]),
					resource.TestCheckResourceAttr("costnative_allocation_rule.first", "priority", "-1000000"),
					testAccCheckAllocationRuleSaved("costnative_allocation_rule.last", names[0], 1_000_000),
					testAccCheckAllocationRuleSaved("costnative_allocation_rule.first", names[1], -1_000_000),
				),
			},
		},
	})
}

// testAccCheckAllocationRuleSaved reads the rule back through the API, so its name and priority are
// what it stored, not what the provider kept in state.
func testAccCheckAllocationRuleSaved(address, name string, priority int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[address].Primary
		rule, err := testAccClient().GetAllocationRule(context.Background(), rs.ID)
		if err != nil {
			return err
		}
		if rule.Name != name || rule.Priority != priority {
			return fmt.Errorf("allocation rule %s holds name %q and priority %d, want %q and %d",
				rs.ID, rule.Name, rule.Priority, name, priority)
		}
		return nil
	}
}
