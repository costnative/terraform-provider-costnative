package acceptance

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var savingsViewExists = existsByGet((*costnative.Client).GetSavingsView)

// A savings view round-trips through the real API: the minimum, which the API answers at eight
// decimals, stays as configured, and an import plans nothing. Changing the
// accounts, regions and days stores the new ones, and removing the filters from the configuration
// clears them in the API, not only in state.
func TestAccSavingsView_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject
	var id string
	const filters = `
  sources            = ["awsCostOptimizationHub", "azureAdvisor"]
  types              = ["rightsizing"]
  min_monthly_saving = "100"
  account_ids        = ["123456789012", "sub-prod"]
  regions            = ["eu-central-1"]
  found_within_days  = 30
  owner_name         = "Platform team"
  efforts            = ["low"]
`
	const changedFilters = `
  sources            = ["awsCostOptimizationHub", "azureAdvisor"]
  types              = ["rightsizing"]
  min_monthly_saving = "100"
  account_ids        = ["123456789012", "sub-stage"]
  regions            = ["eu-central-1", "westeurope"]
  found_within_days  = 7
  without_owner      = true
  efforts            = ["low", "medium"]
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_savings_view", savingsViewExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSavingsViewConfig(rName, rName, "toReview", filters),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_savings_view.test", "id"),
					resource.TestCheckResourceAttrPair("costnative_savings_view.test", "workspace_id", "costnative_workspace.fixture", "id"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "stage", "toReview"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "sources.*", "azureAdvisor"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "types.*", "rightsizing"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "min_monthly_saving", "100"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "account_ids.*", "sub-prod"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "regions.*", "eu-central-1"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "found_within_days", "30"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "owner_name", "Platform team"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "efforts.*", "low"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "without_owner", "false"),
					resource.TestCheckResourceAttrSet("costnative_savings_view.test", "created_at"),
					testAccKeepsID("costnative_savings_view.test", &id),
					testAccRemember("costnative_savings_view.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_savings_view.test"),
			{
				// The API stores the name trimmed; the padded one stays as configured, and the plan
				// after the apply is empty.
				Config: testAccSavingsViewConfig(rName, " "+rName+" padded\n", "toReview", filters),
				Check: resource.ComposeTestCheckFunc(
					testAccKeepsID("costnative_savings_view.test", &id),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "name", " "+rName+" padded\n"),
					func(*terraform.State) error {
						stored, err := testAccClient().GetSavingsView(context.Background(), created.id)
						if err != nil {
							return err
						}
						if want := rName + " padded"; stored.Name != want {
							return fmt.Errorf("stored name = %q, want %q", stored.Name, want)
						}
						return nil
					},
				),
			},
			{
				Config: testAccSavingsViewConfig(rName, " "+rName+" padded\n", "toReview", changedFilters),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_savings_view.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccKeepsID("costnative_savings_view.test", &id),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_savings_view.test", "account_ids.*", "sub-stage"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "regions.#", "2"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "found_within_days", "7"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "owner_name"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "without_owner", "true"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "efforts.#", "2"),
					func(*terraform.State) error {
						stored, err := testAccClient().GetSavingsView(context.Background(), created.id)
						if err != nil {
							return err
						}
						if !sameValues(stored.AccountIDs, "123456789012", "sub-stage") || !sameValues(stored.Regions, "eu-central-1", "westeurope") ||
							stored.FoundWithinDays == nil || *stored.FoundWithinDays != 7 || stored.OwnerName != nil || !stored.WithoutOwner ||
							!sameValues(stored.Efforts, costnative.SavingsFindingRatingLow, costnative.SavingsFindingRatingMedium) {
							return fmt.Errorf("stored view = %+v, want the changed accounts, regions, days, owner and efforts", stored)
						}
						return nil
					},
				),
			},
			{
				Config: testAccSavingsViewConfig(rName, rName+" in progress", "inProgress", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_savings_view.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testAccKeepsID("costnative_savings_view.test", &id),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "stage", "inProgress"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "sources.#"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "types.#"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "min_monthly_saving"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "account_ids.#"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "regions.#"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "found_within_days"),
					resource.TestCheckResourceAttr("costnative_savings_view.test", "without_owner", "false"),
					resource.TestCheckNoResourceAttr("costnative_savings_view.test", "efforts.#"),
					func(*terraform.State) error {
						stored, err := testAccClient().GetSavingsView(context.Background(), created.id)
						if err != nil {
							return err
						}
						if len(stored.Sources) > 0 || len(stored.Types) > 0 || stored.MinMonthlySaving != nil ||
							len(stored.AccountIDs) > 0 || len(stored.Regions) > 0 || stored.FoundWithinDays != nil ||
							stored.OwnerSegmentID != nil || stored.OwnerName != nil || stored.WithoutOwner || len(stored.Efforts) > 0 {
							return fmt.Errorf("stored view = %+v, want the update to have cleared its filters", stored)
						}
						return nil
					},
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, savingsViewExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_savings_view",
				fmt.Sprintf("  name = %q\n  stage = \"verified\"\n", rName+" default")),
		},
	})
}

// A view filtered by a segment keeps the id the segment was created with, through an import too.
func TestAccSavingsView_ownerSegment(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_savings_view", savingsViewExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSavingsViewConfig(rName, rName, "toReview", "  owner_segment_id = costnative_segment.owner.id\n") + `
resource "costnative_segment" "owner" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
}
`,
				Check: resource.TestCheckResourceAttrPair("costnative_savings_view.test", "owner_segment_id", "costnative_segment.owner", "id"),
			},
			testAccImportPlansNothing("costnative_savings_view.test"),
		},
	})
}

func testAccSavingsViewConfig(name, viewName, stage, filters string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_savings_view" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  stage        = %q
%s}
`, viewName, stage, filters)
}

// sameValues reports whether got holds exactly want, in any order.
func sameValues[T comparable](got []T, want ...T) bool {
	return len(got) == len(want) && !slices.ContainsFunc(want, func(w T) bool { return !slices.Contains(got, w) })
}
