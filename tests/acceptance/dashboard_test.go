package acceptance

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var dashboardExists = existsByGet((*costnative.Client).GetDashboard)

func TestAccDashboard_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardConfig(rName, rName, "thisMonth", "day"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_dashboard.test", "id"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "thisMonth"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "granularity", "day"),
					testAccRemember("costnative_dashboard.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardConfig(rName, rName+" renamed", "thisMonth", "week"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "granularity", "week"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, dashboardExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_dashboard",
				fmt.Sprintf("  name = %q\n", rName+" default")),
		},
	})
}

// A dashboard saved over the range that runs to the end of next month, then updated in place to the
// three whole months before this one and to the four whole weeks before this one, keeps each window:
// the API stores and reads back each member in the spelling written, so an import after any plans
// nothing.
func TestAccDashboard_forwardRange(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardConfig(rName, rName, "throughNextMonth", "day"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_dashboard.test", "id"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "throughNextMonth"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardConfig(rName, rName, "last3CompleteMonths", "day"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "last3CompleteMonths"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardConfig(rName, rName, "last4CompleteWeeks", "day"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "last4CompleteWeeks"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardConfig(rName, rName, "throughQuarterEnd", "month"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "throughQuarterEnd"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
		},
	})
}

// The days belong to a custom range: beside a preset they are refused at plan. A dashboard moved from
// a preset to a custom range stores its days, and moved back clears both in the API, on the same
// dashboard, and the next plan is empty.
func TestAccDashboard_customDates(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const days = "  start_date    = \"2026-08-01\"\n  end_date      = \"2026-08-31\"\n"
	var dashboard trackedObject
	var id string
	config := func(interval, dates string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  date_range   = %q
%s}
`, rName, interval, dates)
	}
	storedDates := func(want string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			stored, err := testAccClient().GetDashboard(context.Background(), dashboard.id)
			if err != nil {
				return err
			}
			if got := testAccOrNone(stored.StartDate) + " " + testAccOrNone(stored.EndDate); got != want {
				return fmt.Errorf("the API stored the dates %s, want %s", got, want)
			}
			return nil
		}
	}
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
	}}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: config("lastMonth", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "lastMonth"),
					testAccRemember("costnative_dashboard.test", &dashboard),
					testAccKeepsID("costnative_dashboard.test", &id),
					storedDates("none none"),
				),
			},
			{
				Config:      config("lastMonth", days),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`start_date belongs to date_range = "custom"`),
			},
			{
				Config:           config("custom", days),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "custom"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "start_date", "2026-08-01"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "end_date", "2026-08-31"),
					testAccKeepsID("costnative_dashboard.test", &id),
					storedDates("2026-08-01 2026-08-31"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config:           config("lastMonth", ""),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "date_range", "lastMonth"),
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "start_date"),
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "end_date"),
					testAccKeepsID("costnative_dashboard.test", &id),
					storedDates("none none"),
				),
			},
			{Config: config("lastMonth", ""), PlanOnly: true},
		},
	})
}

// A description and tags round trip, are read back on import, and removing them clears both.
func TestAccDashboard_descriptionAndTags(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	described := `
  description = "What each team spends"
  tags        = ["finance", "platform"]
`
	spelled := `
  description = <<-EOT
    What each team spends a month
  EOT
  tags        = ["finance ", "Platform", "platform"]
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardWith(rName, described),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "description", "What each team spends"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "tags.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_dashboard.test", "tags.*", "platform"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			// The API trims the text and takes the two spellings of a tag as one.
			{
				Config: testAccDashboardWith(rName, spelled),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "description", "What each team spends a month\n"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "tags.#", "3"),
				),
			},
			{Config: testAccDashboardWith(rName, spelled), PlanOnly: true},
			{
				Config: testAccDashboardWith(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "description"),
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "tags.#"),
				),
			},
		},
	})
}

// A dashboard is filed in a folder, read back on import, and removing the folder from its
// configuration takes it out to the top level.
func TestAccDashboard_folder(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	withFolder := func(attributes string) string {
		return testAccDashboardWith(rName, attributes) + `
resource "costnative_folder" "finance" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Finance"
}
`
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: withFolder("  folder_id = costnative_folder.finance.id\n"),
				Check: resource.TestCheckResourceAttrPair(
					"costnative_dashboard.test", "folder_id", "costnative_folder.finance", "id"),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: withFolder(""),
				Check:  resource.TestCheckNoResourceAttr("costnative_dashboard.test", "folder_id"),
			},
		},
	})
}

// A filter round trips as configured, is read back on import planning nothing, is replaced by CQL
// meaning another, and removing it clears it.
func TestAccDashboard_filter(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const cql = "costs.region = 'eu-west-1'"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardWith(rName, "  filter = "+testAccCostReportJSONFilter+"\n"),
				Check:  resource.TestCheckResourceAttrSet("costnative_dashboard.test", "filter"),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardWith(rName, fmt.Sprintf("  filter = %q\n", cql)),
				Check:  resource.TestCheckResourceAttr("costnative_dashboard.test", "filter", cql),
			},
			{
				Config:   testAccDashboardWith(rName, fmt.Sprintf("  filter = %q\n", cql)),
				PlanOnly: true,
			},
			{
				Config: testAccDashboardWith(rName, ""),
				Check:  resource.TestCheckNoResourceAttr("costnative_dashboard.test", "filter"),
			},
		},
	})
}

// A comparison and a grouping round trip, are read back on import, are replaced together, and
// removing them clears both.
func TestAccDashboard_context(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	grouped := `
  comparison_mode = "previousPeriod"
  group_by        = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }, { dimension = "region" }, { dimension = "subAccount" }]
`
	regrouped := `
  comparison_mode = "samePeriodLastYear"
  group_by        = [{ dimension = "region" }]
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_dashboard", dashboardExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardWith(rName, grouped),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "comparison_mode", "previousPeriod"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "group_by.#", "4"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "group_by.1.dimension", "tag"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "group_by.1.key", "team"),
				),
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardWith(rName, regrouped),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard.test", "comparison_mode", "samePeriodLastYear"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "group_by.#", "1"),
					resource.TestCheckResourceAttr("costnative_dashboard.test", "group_by.0.dimension", "region"),
				),
			},
			{
				Config: testAccDashboardWith(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "comparison_mode"),
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "group_by.#"),
				),
			},
		},
	})
}

func testAccDashboardWith(name, attributes string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, name, attributes)
}

func testAccDashboardConfig(name, title, dateRange, granularity string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  date_range   = %q
  granularity  = %q
}
`, title, dateRange, granularity)
}
