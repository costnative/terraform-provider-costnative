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

var segmentExists = existsByGet((*costnative.Client).GetSegment)

func TestAccSegment_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSegmentConfig(rName, "Checkout", "CC-1001"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_segment.test", "id"),
					resource.TestCheckResourceAttr("costnative_segment.test", "name", "Checkout team"),
					resource.TestCheckResourceAttr("costnative_segment.test", "product", "Checkout"),
					resource.TestCheckResourceAttr("costnative_segment.test", "cost_center", "CC-1001"),
					testAccRemember("costnative_segment.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_segment.test"),
			{
				Config: testAccSegmentConfig(rName, "Payments", "CC-1002"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_segment.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_segment.test", "product", "Payments"),
					resource.TestCheckResourceAttr("costnative_segment.test", "cost_center", "CC-1002"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, segmentExists),
			},
		},
	})
}

func testAccSegmentConfig(name, product, costCenter string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_segment" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = %q
  cost_center  = %q
}
`, product, costCenter)
}

// Every length here sits at the limit the provider holds, which is the API's, so an API that lowers
// one refuses an apply the provider's plan let through. The product is 200 UTF-16 code units, as the
// API counts them, in 199 runes and 400 bytes, so a provider counting bytes or runes instead stops at
// plan or lets through what the API refuses.
func TestAccSegment_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	name := testAccDistinctValues("team", 1, 200)[0]
	product := strings.Repeat("é", 198) + "😀"
	costCenter := testAccDistinctValues("cc", 1, 200)[0]

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_segment", segmentExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_segment" "long" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  product      = %q
  cost_center  = %q
}
`, name, product, costCenter),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("costnative_segment.long", "name", name),
				resource.TestCheckResourceAttr("costnative_segment.long", "product", product),
				resource.TestCheckResourceAttr("costnative_segment.long", "cost_center", costCenter),
				// Read back through the API, so the values are what it stored, not what the provider
				// kept in state.
				func(s *terraform.State) error {
					stored, err := testAccClient().GetSegment(context.Background(), s.RootModule().Resources["costnative_segment.long"].Primary.ID)
					if err != nil {
						return err
					}
					if testAccOrNone(stored.Name) != name || testAccOrNone(stored.Product) != product || testAccOrNone(stored.CostCenter) != costCenter {
						return fmt.Errorf("segment %s holds name %q, product %q and cost center %q, want the configured ones",
							stored.ID, testAccOrNone(stored.Name), testAccOrNone(stored.Product), testAccOrNone(stored.CostCenter))
					}
					return nil
				},
			),
		}},
	})
}
