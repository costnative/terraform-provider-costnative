package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var costAdjustmentExists = existsByGet((*costnative.Client).GetCostAdjustment)

// A cost adjustment round-trips through the real API: created over a provider, imported, found by its
// name, then given another end and percentage in place. Its days are in 2000, before any cost, so a
// run leaves every other test's figures as they are.
func TestAccCostAdjustment_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_adjustment", costAdjustmentExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostAdjustmentConfig(rName, "-10", "2000-01-31", `service_names = ["Amazon Simple Storage Service"]`) + `
data "costnative_cost_adjustment" "test" {
  name = costnative_cost_adjustment.test.name
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_cost_adjustment.test", "priority"),
					resource.TestCheckResourceAttr("costnative_cost_adjustment.test", "percent", "-10"),
					resource.TestCheckResourceAttr("costnative_cost_adjustment.test", "provider_key", "aws"),
					resource.TestCheckResourceAttr("costnative_cost_adjustment.test", "service_names.#", "1"),
					resource.TestCheckNoResourceAttr("costnative_cost_adjustment.test", "connection_id"),
					resource.TestCheckResourceAttrPair("data.costnative_cost_adjustment.test", "id", "costnative_cost_adjustment.test", "id"),
				),
			},
			testAccImportPlansNothing("costnative_cost_adjustment.test"),
			{
				Config: testAccCostAdjustmentConfig(rName, "7.25", "2000-02-29", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_adjustment.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_adjustment.test", "percent", "7.25"),
					resource.TestCheckResourceAttr("costnative_cost_adjustment.test", "end_date", "2000-02-29"),
					resource.TestCheckNoResourceAttr("costnative_cost_adjustment.test", "service_names.#"),
				),
			},
		},
	})
}

func testAccCostAdjustmentConfig(name, percent, endDate, narrowed string) string {
	return fmt.Sprintf(`
resource "costnative_cost_adjustment" "test" {
  name         = %q
  percent      = %s
  start_date   = "2000-01-01"
  end_date     = %q
  provider_key = "aws"
  %s
}
`, name, percent, endDate, narrowed)
}
