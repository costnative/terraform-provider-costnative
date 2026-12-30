package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var calculationExists = existsByGet((*costnative.Client).GetCalculation)

// A calculation round-trips through the real API. Input A's filter is the JSON document the API
// stores, so the import reads back what is configured; the update renames it and scales it per
// million, sending neither its inputs nor its formula, and a percentage with one input changed
// replaces the inputs whole.
func TestAccCalculation_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_calculation", calculationExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCalculationConfig(rName, rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_calculation.test", "id"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_calculation.test", "formula", "A / B"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "inputs.0.filter", testAccAWSFilterDocument),
					resource.TestCheckResourceAttr("costnative_calculation.test", "inputs.0.measure", "usage"),
					resource.TestCheckNoResourceAttr("costnative_calculation.test", "inputs.1.measure"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "display", "number"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "scale", "1"),
					testAccRemember("costnative_calculation.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_calculation.test"),
			{
				Config: testAccCalculationConfig(rName, rName+" renamed",
					"  description = \"Usage per million of cost\"\n  scale       = 1000000\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_calculation.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_calculation.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "description", "Usage per million of cost"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "scale", "1000000"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_calculation" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  formula      = "A / (A + B)"
  display      = "percent"
  inputs = [
    { letter = "A", filter = "costs.provider = 'aws'" },
    { letter = "B" },
  ]
}
`, rName+" share"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_calculation.test", "display", "percent"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "scale", "1"),
					resource.TestCheckResourceAttr("costnative_calculation.test", "inputs.0.filter", testAccAWSFilterDocument),
					resource.TestCheckNoResourceAttr("costnative_calculation.test", "inputs.0.measure"),
					resource.TestCheckNoResourceAttr("costnative_calculation.test", "description"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, calculationExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_calculation",
				fmt.Sprintf("  name    = %q\n  formula = \"A\"\n  inputs  = [{ letter = \"A\" }]\n", rName+" default")),
		},
	})
}

// testAccCalculationConfig is a calculation of AWS usage over all cost, with extra attributes.
func testAccCalculationConfig(name, calculation, extra string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_calculation" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  formula      = "A / B"
  inputs = [
    { letter = "A", measure = "usage", filter = %s },
    { letter = "B" },
  ]
%s}
`, calculation, testAccCostReportJSONFilter, extra)
}

// A report reads a calculation through the real API: it is sent on create, an import plans nothing
// whether the calculation is drawn or its is_on_chart is left unset, and removing the list removes it, after which the calculation can be deleted. Terraform destroys
// the report before the calculation it names, which the API refuses the other way round.
func TestAccCostReport_calculations(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	calculation := fmt.Sprintf(`
resource "costnative_calculation" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  formula      = "A / B"
  inputs       = [{ letter = "A", filter = "costs.provider = 'aws'" }, { letter = "B" }]
}
`, rName)
	report := func(extra string) string {
		return fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, rName, extra)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_calculation", calculationExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + calculation +
					report("  calculations = [{ calculation_id = costnative_calculation.test.id, is_on_chart = true }]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_cost_report.test", "calculations.0.calculation_id", "costnative_calculation.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "calculations.0.is_on_chart", "true"),
					// The workspace's default running total draws no line, so a report naming no granularity reads by day.
					resource.TestCheckResourceAttr("costnative_cost_report.test", "granularity", "day"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				// Left out, is_on_chart is false, and its import plans nothing.
				Config: testAccWorkspaceFixture(rName) + calculation +
					report("  calculations = [{ calculation_id = costnative_calculation.test.id }]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_cost_report.test", "calculations.0.calculation_id", "costnative_calculation.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "calculations.0.is_on_chart", "false"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccWorkspaceFixture(rName) + calculation + report(""),
				Check:  resource.TestCheckNoResourceAttr("costnative_cost_report.test", "calculations.#"),
			},
			{Config: testAccWorkspaceFixture(rName) + report("")},
		},
	})
}

func TestAccDashboardWidget_kpiCalculation(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	objects := fmt.Sprintf(`
resource "costnative_calculation" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  formula      = "A / B"
  inputs       = [{ letter = "A", filter = "costs.provider = 'aws'" }, { letter = "B" }]
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}

resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
`, rName, rName, rName)
	widget := func(kpi string) string {
		return fmt.Sprintf(`
resource "costnative_dashboard_widget" "kpi" {
  dashboard_id = costnative_dashboard.test.id
  title        = "Share"
  position     = { x = 0, y = 0, width = 3, height = 2 }
  cost_report = {
    cost_report_id = costnative_cost_report.test.id
    display        = "kpi"
    kpi            = %s
  }
}
`, kpi)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_calculation", calculationExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName) + objects +
					widget(`{ figure = "calculation", calculation_id = costnative_calculation.test.id }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard_widget.kpi", "cost_report.kpi.figure", "calculation"),
					resource.TestCheckResourceAttrPair("costnative_dashboard_widget.kpi", "cost_report.kpi.calculation_id", "costnative_calculation.test", "id"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName) + objects + widget(`{ figure = "total" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard_widget.kpi", "cost_report.kpi.figure", "total"),
					resource.TestCheckNoResourceAttr("costnative_dashboard_widget.kpi", "cost_report.kpi.calculation_id"),
				),
			},
		},
	})
}
