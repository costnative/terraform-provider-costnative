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

func TestAccBudget_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			// Create
			{
				Config: testAccBudgetConfig(rName, 1000),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_budget.test", "id"),
					resource.TestCheckResourceAttr("costnative_budget.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_budget.test", "amount", "1000"),
					resource.TestCheckResourceAttr("costnative_budget.test", "currency", "EUR"),
					resource.TestCheckResourceAttr("costnative_budget.test", "interval_count", "1"),
					resource.TestCheckResourceAttr("costnative_budget.test", "interval_unit", "month"),
					resource.TestCheckResourceAttrSet("costnative_budget.test", "start_date"),
					// Omitted alerts are the API's defaults.
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.#", "3"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.threshold_percent", "50"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.2.threshold_percent", "100"),
					testAccRemember("costnative_budget.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{ResourceName: "costnative_budget.test", ImportState: true, ImportStateVerify: true},
			// Update in place
			{
				Config: testAccBudgetConfig(rName, 2000),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "amount", "2000"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, budgetExists),
			},
		},
	})
}

// A budget with an amount per period on a quarterly cadence reads back its periods as configured,
// imports with nothing to change, and takes new amounts in place.
func TestAccBudget_periods(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigWithPeriods(rName, "3000"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "amount"),
					resource.TestCheckResourceAttr("costnative_budget.test", "start_date", "2026-01-01"),
					resource.TestCheckResourceAttr("costnative_budget.test", "interval_count", "3"),
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.#", "2"),
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.0.amount", "3000"),
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.1.start_date", "2026-04-01"),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config: testAccBudgetConfigWithPeriods(rName, "3500"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.0.amount", "3500"),
				),
			},
		},
	})
}

// Thresholds change in place: the same budget takes a forecast threshold and drops a spend one,
// reads them back in the API's order, and imports with nothing to change.
func TestAccBudget_withAlerts(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigWithAlerts(rName, `
    { threshold_percent = 80 },
    { threshold_percent = 100 },`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_budget.test", "id"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.#", "2"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.threshold_percent", "80"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.basis", "actual"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.1.threshold_percent", "100"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			// Configured alerts are in the order the API returns, so an import changes nothing.
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config: testAccBudgetConfigWithAlerts(rName, `
    { threshold_percent = 100 },
    { threshold_percent = 90, basis = "forecast" },`),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.#", "2"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.threshold_percent", "100"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.basis", "actual"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.1.threshold_percent", "90"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.1.basis", "forecast"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
		},
	})
}

// A threshold and a line each name a channel, an import reads both back, and removing them clears
// them on the same budget: a threshold sent without channels would keep the ones it has. The "Read
// and write" acceptance token cannot create a notification channel, so this takes an existing one of
// the organization the API key belongs to.
func TestAccBudget_channels(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of a notification channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(channels string) string {
		return testAccBudgetConfigWith(rName, fmt.Sprintf(`alerts = [{ threshold_percent = 80%[1]s }]
  split_by = { dimension = "serviceName" }
  lines  = { "Amazon EC2" = { amount = "500"%[1]s } }`, channels))
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: config(fmt.Sprintf(", channel_ids = [%q]", channelID)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.channel_ids.#", "1"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.channel_ids.0", channelID),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.Amazon EC2.channel_ids.#", "1"),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.Amazon EC2.channel_ids.0", channelID),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "alerts.0.channel_ids.#"),
					resource.TestCheckNoResourceAttr("costnative_budget.test", "lines.Amazon EC2.channel_ids.#"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
		},
	})
}

// A threshold names its own channel and another names none; moving the channel to the other
// threshold and back changes the same budget in place, and an import reads each threshold's
// channels back.
func TestAccBudget_alertChannels(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of a notification channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	onFirst := fmt.Sprintf(`alerts = [
    { threshold_percent = 80, channel_ids = [%q] },
    { threshold_percent = 100 },
  ]`, channelID)
	onSecond := fmt.Sprintf(`alerts = [
    { threshold_percent = 80 },
    { threshold_percent = 100, channel_ids = [%q] },
  ]`, channelID)
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
	}}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigWith(rName, onFirst),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.channel_ids.#", "1"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.channel_ids.0", channelID),
					resource.TestCheckNoResourceAttr("costnative_budget.test", "alerts.1.channel_ids.#"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config:           testAccBudgetConfigWith(rName, onSecond),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "alerts.0.channel_ids.#"),
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.1.channel_ids.0", channelID),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{
				Config:           testAccBudgetConfigWith(rName, onFirst),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "alerts.0.channel_ids.0", channelID),
					resource.TestCheckNoResourceAttr("costnative_budget.test", "alerts.1.channel_ids.#"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
		},
	})
}

// A budget on a saved report counts what the report counts; pointing it at another report, or at
// none, moves the same budget in place.
func TestAccBudget_onAReport(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigOnReport(rName, "first"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_budget.test", "cost_report_id", "costnative_cost_report.first", "id"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config: testAccBudgetConfigOnReport(rName, "second"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_budget.test", "cost_report_id", "costnative_cost_report.second", "id"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{
				Config: testAccBudgetConfigOnReport(rName, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "cost_report_id"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{Config: testAccBudgetConfigOnReport(rName, ""), PlanOnly: true},
		},
	})
}

// A workspace budget counts effective cost until it chooses another basis, which changes in place
// and imports with nothing to change; a move onto a report clears it, the report's basis counting
// instead, and a move off it takes the basis configured.
func TestAccBudget_costBasis(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
	}}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigCostBasis(rName, false, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "cost_basis", "effective"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{
				Config:           testAccBudgetConfigCostBasis(rName, false, "contracted"),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "cost_basis", "contracted"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config:           testAccBudgetConfigCostBasis(rName, true, ""),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "cost_basis"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{Config: testAccBudgetConfigCostBasis(rName, true, ""), PlanOnly: true},
			{
				Config:           testAccBudgetConfigCostBasis(rName, false, "list"),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "cost_basis", "list"),
					resource.TestCheckNoResourceAttr("costnative_budget.test", "cost_report_id"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{Config: testAccBudgetConfigCostBasis(rName, false, "list"), PlanOnly: true},
		},
	})
}

func testAccBudgetConfigCostBasis(name string, onReport bool, costBasis string) string {
	attrs := ""
	if onReport {
		attrs += "  cost_report_id = costnative_cost_report.report.id\n"
	}
	if costBasis != "" {
		attrs += fmt.Sprintf("  cost_basis     = %q\n", costBasis)
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_cost_report" "report" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s report"
}

resource "costnative_budget" "test" {
  workspace_id   = costnative_workspace.fixture.id
  name           = %[1]q
  amount         = 1000
  currency       = "EUR"
%[2]s}
`, name, attrs)
}

// A usage budget counts one unit on a saved report's rows: it plans, applies and imports with
// nothing to change, keeps the currency every budget carries, and takes a new unit in place.
func TestAccBudget_usage(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigUsage(rName, "Tokens"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "measure", "usage"),
					resource.TestCheckResourceAttr("costnative_budget.test", "usage_unit", "Tokens"),
					resource.TestCheckResourceAttr("costnative_budget.test", "amount", "5000000"),
					resource.TestCheckResourceAttr("costnative_budget.test", "currency", "EUR"),
					resource.TestCheckResourceAttrPair("costnative_budget.test", "cost_report_id", "costnative_cost_report.usage", "id"),
					// A usage budget counts quantities, not a cost basis.
					resource.TestCheckNoResourceAttr("costnative_budget.test", "cost_basis"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{ResourceName: "costnative_budget.test", ImportState: true, ImportStateVerify: true},
			{
				Config: testAccBudgetConfigUsage(rName, "GPU-Hours"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "usage_unit", "GPU-Hours"),
					resource.TestCheckResourceAttr("costnative_budget.test", "amount", "5000000"),
					testAccKeepsID("costnative_budget.test", &id),
				),
			},
			{Config: testAccBudgetConfigUsage(rName, "GPU-Hours"), PlanOnly: true},
		},
	})
}

func testAccBudgetConfigUsage(name, unit string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_cost_report" "usage" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s usage"
}

resource "costnative_budget" "test" {
  workspace_id   = costnative_workspace.fixture.id
  name           = %[1]q
  amount         = "5000000"
  currency       = "EUR"
  measure        = "usage"
  usage_unit     = %[2]q
  cost_report_id = costnative_cost_report.usage.id
}
`, name, unit)
}

// An empty list is not sent, so the API would give the budget its default thresholds.
func TestAccBudget_emptyAlertsRefused(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  amount       = 1000
  currency     = "EUR"
  alerts       = []
}
`, rName),
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(`list must contain at least 1 elements`),
		}},
	})
}

// testAccBudgetConfigOnReport is the budget on the report named first or second, or on the whole
// workspace when report is empty.
func testAccBudgetConfigOnReport(name, report string) string {
	onReport := ""
	if report != "" {
		onReport = fmt.Sprintf("  cost_report_id = costnative_cost_report.%s.id\n", report)
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_cost_report" "first" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s first"
}

resource "costnative_cost_report" "second" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s second"
}

resource "costnative_budget" "test" {
  workspace_id   = costnative_workspace.fixture.id
  name           = %[1]q
  amount         = 1000
  currency       = "EUR"
%[2]s}
`, name, onReport)
}

func testAccBudgetConfigWith(name, arguments string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  amount       = 1000
  currency     = "EUR"
  %s
}
`, name, arguments)
}

func testAccBudgetConfig(name string, amount int) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  amount       = %d
  currency     = "EUR"
}
`, name, amount)
}

func testAccBudgetConfigWithAlerts(name, alerts string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  amount       = 5000
  currency     = "EUR"

  alerts = [%s
  ]
}
`, name, alerts)
}

func testAccBudgetConfigWithPeriods(name, firstQuarter string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id   = costnative_workspace.fixture.id
  name           = %q
  currency       = "EUR"
  start_date     = "2026-01-01"
  interval_count = 3
  interval_unit  = "month"
  periods = [
    { start_date = "2026-01-01", amount = %q },
    { start_date = "2026-04-01", amount = "4000" },
  ]
}
`, name, firstQuarter)
}

var budgetExists = existsByGet((*costnative.Client).GetBudget)

// The provider copies the API's rule for a budget amount: above zero, to the cent, at most 16
// integer digits. The smallest and largest amounts it accepts are stored and read back as
// configured, and an amount finer than the cent is refused at plan. If the API's rule narrows
// below the provider's copy, the applies here fail on its refusal.
func TestAccBudget_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const largest = "9999999999999999.99"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigQuarterly(rName, `amount = "0.01"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "amount", "0.01"),
					testAccCheckBudgetStored("costnative_budget.test", "0.01"),
				),
			},
			// Not the last step: the post-test destroy plans the last step's configuration, and
			// this one is refused at plan.
			{
				Config:      testAccBudgetConfigQuarterly(rName, `amount = "1250.125"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`(?s)Invalid amount.*amount\s*=\s*"1250\.125"`),
			},
			{
				Config: testAccBudgetConfigQuarterly(rName, `periods = [
    { start_date = "2026-01-01", amount = "1250.50" },
    { start_date = "2026-04-01", amount = "`+largest+`" },
  ]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.test", plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.0.amount", "1250.50"),
					resource.TestCheckResourceAttr("costnative_budget.test", "periods.1.amount", largest),
					testAccCheckBudgetStored("costnative_budget.test", "", "1250.50", largest),
				),
			},
		},
	})
}

// testAccCheckBudgetStored reads the budget back through the API and compares, as numbers, its
// amount (none when amount is "") and its periods' amounts with what was configured, so a value
// the API rounded or cut would fail although the provider keeps the configured string in state.
func testAccCheckBudgetStored(address, amount string, periods ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		budget, err := testAccClient().GetBudget(context.Background(), s.RootModule().Resources[address].Primary.ID)
		if err != nil {
			return err
		}
		if amount != "" {
			if budget.Amount == nil {
				return fmt.Errorf("budget holds no amount, want %s", amount)
			}
			if err := testAccSameAmount("amount", *budget.Amount, amount); err != nil {
				return err
			}
		}
		if len(periods) == 0 {
			return nil
		}
		if len(budget.Periods) != len(periods) {
			return fmt.Errorf("budget holds %d periods, want %d", len(budget.Periods), len(periods))
		}
		for i, want := range periods {
			if err := testAccSameAmount(fmt.Sprintf("period %d", i), budget.Periods[i].Amount, want); err != nil {
				return err
			}
		}
		return nil
	}
}

func testAccSameAmount(what string, got costnative.Decimal, want string) error {
	gotRat, err := got.Rat()
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	wantRat, err := costnative.Decimal(want).Rat()
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	if gotRat.Cmp(wantRat) != 0 {
		return fmt.Errorf("%s stored as %s, want %s", what, got, want)
	}
	return nil
}

func testAccBudgetConfigQuarterly(name, amounts string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_budget" "test" {
  workspace_id   = costnative_workspace.fixture.id
  name           = %q
  currency       = "EUR"
  start_date     = "2026-01-01"
  interval_count = 3
  interval_unit  = "month"
  %s
}
`, name, amounts)
}

// A budget split by service reads back its split and its lines by their values, imports with nothing
// to change, replaces its lines in place and ends when is_open_ended turns off, and loses its lines with
// its split.
func TestAccBudget_lines(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_budget", budgetExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBudgetConfigWith(rName, `split_by = { dimension = "serviceName" }
  lines = {
    "Amazon S3"  = { amount = "200" }
    "Amazon EC2" = { amount = "500" }
  }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "split_by.dimension", "serviceName"),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.%", "2"),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.Amazon S3.amount", "200"),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.Amazon EC2.amount", "500"),
					resource.TestCheckResourceAttr("costnative_budget.test", "is_open_ended", "true"),
					resource.TestCheckResourceAttr("costnative_budget.test", "send_weekly_summary", "false"),
				),
			},
			testAccImportPlansNothing("costnative_budget.test"),
			{
				Config: testAccBudgetConfigWith(rName, `split_by = { dimension = "serviceName" }
  is_open_ended = false
  send_weekly_summary = true
  lines = { "Amazon EC2" = { amount = "600" } }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.%", "1"),
					resource.TestCheckResourceAttr("costnative_budget.test", "lines.Amazon EC2.amount", "600"),
					resource.TestCheckResourceAttr("costnative_budget.test", "is_open_ended", "false"),
					resource.TestCheckResourceAttr("costnative_budget.test", "send_weekly_summary", "true"),
				),
			},
			{
				Config: testAccBudgetConfigWith(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.test", "lines.%"),
					resource.TestCheckNoResourceAttr("costnative_budget.test", "split_by.dimension"),
				),
			},
			{
				Config: testAccBudgetConfigWith(rName, `split_by = { dimension = "serviceName" }
  lines = { "Amazon EC2" = { amount = "1001" } }`),
				ExpectError: regexp.MustCompile(`add up to 1001`),
			},
		},
	})
}
