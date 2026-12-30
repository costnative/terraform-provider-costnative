package acceptance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var costReportExists = existsByGet((*costnative.Client).GetCostReport)

// A report round-trips through the real API. It is created with the filter as the JSON document an
// import reads back. The update then says the same filter in CQL, which keeps the document in the
// state. The update sends the ETag the import's read left as If-Match, so a version the API
// answered that its next read would not match fails it.
func TestAccCostReport_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostReportConfig(rName, rName, "last30Days",
					testAccProviderAndTeam, testAccCostReportJSONFilter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_cost_report.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.#", "2"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "date_range", "last30Days"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.0.dimension", "providerName"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.1.key", "team"),
					// A report that names no measure charts cost.
					resource.TestCheckResourceAttr("costnative_cost_report.test", "measure", "cost"),
					testAccRemember("costnative_cost_report.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccCostReportConfig(rName, rName+" renamed", "last30Days",
					testAccProviderAndTeam, `"costs.provider = 'aws'"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "filter", testAccAWSFilterDocument),
					testAccCostReportVersioned("costnative_cost_report.test"),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, costReportExists),
			},
		},
	})
}

// A report saved over the three whole months before this one, then updated in place to the range
// that runs to the end of the sixth month ahead, keeps each window, and an import after either plans
// nothing.
func TestAccCostReport_completeMonths(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostReportConfig(rName, rName, "last3CompleteMonths", `[{ dimension = "serviceName" }]`, "null"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_cost_report.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "date_range", "last3CompleteMonths"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccCostReportConfig(rName, rName, "throughNext6Months", `[{ dimension = "serviceName" }]`, "null"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "date_range", "throughNext6Months"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccCostReportConfig(rName, rName, "lastWeek", `[{ dimension = "serviceName" }]`, "null"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "date_range", "lastWeek"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccCostReportConfig(rName, rName, "throughYearEnd", `[{ dimension = "serviceName" }]`, "null"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "date_range", "throughYearEnd"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
		},
	})
}

// A report grouped by commitment and filtered to one round-trips: the Public API takes the
// commitmentId dimension and the commitmentId filter field, and an import reads both back.
func TestAccCostReport_groupedByCommitment(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostReportConfig(rName, rName, "last30Days", `[{ dimension = "commitmentId" }]`,
					`jsonencode([{ field = "commitmentId", operator = "in", values = ["arn:aws:savingsplans::111122223333:savingsplan/sp-1"] }])`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.#", "1"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.0.dimension", "commitmentId"),
					resource.TestCheckResourceAttrWith("costnative_cost_report.test", "filter", func(value string) error {
						if !strings.Contains(value, "arn:aws:savingsplans::111122223333:savingsplan/sp-1") {
							return fmt.Errorf("filter %q does not name the Savings Plan", value)
						}
						return nil
					}),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
		},
	})
}

// A report grouped by the purchase option and filtered on it round-trips: the Public API takes the
// purchaseOption dimension and the purchaseOption filter field, and an import reads both back.
func TestAccCostReport_groupedByPurchaseOption(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostReportConfig(rName, rName, "last30Days", `[{ dimension = "purchaseOption" }]`,
					`jsonencode([{ field = "purchaseOption", operator = "in", values = ["Spot"] }])`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.#", "1"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.0.dimension", "purchaseOption"),
					resource.TestCheckResourceAttrWith("costnative_cost_report.test", "filter", func(value string) error {
						if !strings.Contains(value, "purchaseOption") {
							return fmt.Errorf("filter %q does not name the purchase option", value)
						}
						return nil
					}),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
		},
	})
}

// A report grouped by invoice issuer and filtered to one billing period round-trips: the Public
// API takes the invoiceIssuer dimension and the billingPeriod filter field, and an import reads both back.
func TestAccCostReport_groupedByInvoiceIssuer(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostReportConfig(rName, rName, "last30Days", `[{ dimension = "invoiceIssuer" }]`,
					`jsonencode([{ field = "billingPeriod", operator = "in", values = ["2026-03"] }])`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.#", "1"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.0.dimension", "invoiceIssuer"),
					resource.TestCheckResourceAttrWith("costnative_cost_report.test", "filter", func(value string) error {
						if !strings.Contains(value, "billingPeriod") || !strings.Contains(value, "2026-03") {
							return fmt.Errorf("filter %q does not name the billing period", value)
						}
						return nil
					}),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
		},
	})
}

// A bar chart of a grouped report keeps the group axis it was given; changed to a line chart that
// leaves the axis out, it is drawn by date, and the next plan is empty.
func TestAccCostReport_chartAxis(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(chart string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  group_by     = [{ dimension = "serviceName" }]
%s}
`, rName, chart)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("  chart        = { type = \"bar\", axis = \"group\" }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.type", "bar"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.axis", "group"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: config("  chart        = { type = \"line\" }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.type", "line"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.axis", "date"),
				),
			},
			{Config: config("  chart        = { type = \"line\" }\n"), PlanOnly: true},
		},
	})
}

// Percent of total is stored and imported, and a chart the configuration drops draws amounts again.
func TestAccCostReport_chartValues(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(chart string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  group_by     = [{ dimension = "serviceName" }]
%s}
`, rName, chart)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("  chart        = { values = \"percentOfTotal\" }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.values", "percentOfTotal"),
					testAccCostReportStored("costnative_cost_report.test", "chart values",
						func(r *costnative.CostReport) string { return string(r.ChartValues) }, "percentOfTotal"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "chart.values", "amount"),
					testAccCostReportStored("costnative_cost_report.test", "chart values",
						func(r *costnative.CostReport) string { return string(r.ChartValues) }, "amount"),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// testAccCostReportStored reads the report at address back through the API and requires what read
// takes from it to be want, so a value the provider only kept in state fails.
func testAccCostReportStored(address, what string, read func(*costnative.CostReport) string, want string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		report, err := testAccClient().GetCostReport(context.Background(), s.RootModule().Resources[address].Primary.ID)
		if err != nil {
			return err
		}
		if got := read(report); got != want {
			return fmt.Errorf("%s stored %s %q, want %q", address, what, got, want)
		}
		return nil
	}
}

// testAccCostReportVersioned checks the API answers the report's read with an ETag, the version an
// update and a deletion send back as If-Match.
func testAccCostReportVersioned(name string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[name]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if report.ETag == "" {
			return fmt.Errorf("%s read without an ETag, want the stored version", name)
		}
		return nil
	}
}

// testAccCostReportJSONFilter is the CQL filter costs.provider = 'aws' as the JSON document the API
// stores it as.
const testAccCostReportJSONFilter = `jsonencode([{ field = "provider", operator = "in", values = ["aws"] }])`

// testAccProviderAndTeam is a report's grouping by provider, then by the team tag within each.
const testAccProviderAndTeam = `[{ dimension = "providerName" }, { dimension = "tag", key = "team" }]`

func testAccCostReportConfig(name, reportName, dateRange, groupBy, filter string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  date_range   = %q
  group_by     = %s
  filter       = %s
}
`, reportName, dateRange, groupBy, filter)
}

// A custom window without its dates is refused at plan. Moved to a relative window with no dates, the
// report clears both in the API, and the next plan is empty.
func TestAccCostReport_customDates(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(interval, dates string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  date_range   = %q
%s}
`, rName, interval, dates)
	}
	storedDates := func(want string) resource.TestCheckFunc {
		return testAccCostReportStored("costnative_cost_report.test", "dates", func(r *costnative.CostReport) string {
			return testAccOrNone(r.StartDate) + " " + testAccOrNone(r.EndDate)
		}, want)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("custom", "  start_date    = \"2026-01-01\"\n  end_date      = \"2026-03-31\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "start_date", "2026-01-01"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "end_date", "2026-03-31"),
					storedDates("2026-01-01 2026-03-31"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config:      config("custom", ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`date_range = "custom" needs both start_date and end_date`),
			},
			{
				Config: config("last30Days", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_report.test", "start_date"),
					resource.TestCheckNoResourceAttr("costnative_cost_report.test", "end_date"),
					storedDates("none none"),
				),
			},
			{Config: config("last30Days", ""), PlanOnly: true},
		},
	})
}

// testAccOrNone is an optional text the API answers, "none" where it answers none.
func testAccOrNone(value *string) string {
	if value == nil {
		return "none"
	}
	return *value
}

// The API keeps the folder an update leaves out, so removing folder_id has to send null: the report is
// unfiled in the API too, and the next plan is empty.
func TestAccCostReport_removingTheFolderTakesItOut(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(folder string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_folder" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, rName, rName, folder)
	}
	unfiled := resource.ComposeTestCheckFunc(
		resource.TestCheckNoResourceAttr("costnative_cost_report.test", "folder_id"),
		func(s *terraform.State) error {
			rs := s.RootModule().Resources["costnative_cost_report.test"]
			report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
			if err != nil {
				return err
			}
			if report.FolderID != nil {
				return fmt.Errorf("the API still files the report under %s", *report.FolderID)
			}
			return nil
		},
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("  folder_id    = costnative_folder.test.id\n"),
				Check: resource.TestCheckResourceAttrPair(
					"costnative_cost_report.test", "folder_id", "costnative_folder.test", "id"),
			},
			{
				Config: config(""),
				Check:  unfiled,
			},
			{
				Config: config(""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: unfiled,
			},
		},
	})
}

// What a report counts and leaves out of the configuration takes the workspace's report defaults. What
// it shows beside its cost does not: without a comparison block the report compares with nothing, also
// where the workspace's default compares. A chart left out is the stacked bar every surface creates.
func TestAccCostReport_unsetSettingsTakeTheWorkspaceDefaults(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
resource "costnative_workspace" "defaults" {
  deletion_protection = false
  name     = %q
  currency = "EUR"

  report_defaults = {
    include_tax       = true
    show_estimates = false
    comparison        = { mode = "previousPeriod" }
  }
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.defaults.id
  name         = %q
  forecast     = {}
}
`, rName+"-ws", rName),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(name, "forecast.by_group", "false"),
				resource.TestCheckResourceAttr(name, "include_tax", "true"),
				resource.TestCheckResourceAttr(name, "show_estimates", "false"),
				resource.TestCheckNoResourceAttr(name, "comparison.mode"),
				testAccCostReportComparesWith(name, costnative.ComparisonModeNone),
				resource.TestCheckResourceAttr(name, "chart.type", "stackedBar"),
			),
		}},
	})
}

// A report compares with a fixed window, which an import reads back. A window changed in the app is
// planned back to the configured one, and naming the period before drops its days.
func TestAccCostReport_comparisonWindow(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var report trackedObject
	config := func(comparison string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  comparison   = %s
}
`, rName, comparison)
	}
	const (
		name   = "costnative_cost_report.test"
		window = `{ mode = "custom", start_date = "2026-09-01", end_date = "2026-09-30" }`
	)
	storedWindow := func(want string) resource.TestCheckFunc {
		return testAccCostReportStored(name, "comparison window", func(r *costnative.CostReport) string {
			return testAccOrNone(r.Settings.Comparison.StartDate) + " " + testAccOrNone(r.Settings.Comparison.EndDate)
		}, want)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(window),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "comparison.start_date", "2026-09-01"),
					resource.TestCheckResourceAttr(name, "comparison.end_date", "2026-09-30"),
					storedWindow("2026-09-01 2026-09-30"),
					testAccRemember(name, &report),
				),
			},
			testAccImportPlansNothing(name),
			{
				PreConfig: func() {
					if _, err := testAccClient().UpdateCostReport(context.Background(), report.id, costnative.UpdateCostReportRequest{
						Settings: &costnative.UpdateCostReportSettingsRequest{
							Comparison: &costnative.CostReportComparisonRequest{
								Mode: costnative.ComparisonModeCustom, StartDate: costnative.Ptr("2026-08-01"), EndDate: costnative.Ptr("2026-08-31"),
							},
						},
					}); err != nil {
						t.Fatalf("changing the comparison window as the app would: %v", err)
					}
				},
				Config: config(window),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: storedWindow("2026-09-01 2026-09-30"),
			},
			{
				Config: config(`{ mode = "previousPeriod" }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "comparison.start_date"),
					resource.TestCheckNoResourceAttr(name, "comparison.end_date"),
					storedWindow("none none"),
					testAccCostReportComparesWith(name, costnative.ComparisonModePreviousPeriod),
				),
			},
			{Config: config(`{ mode = "previousPeriod" }`), PlanOnly: true},
		},
	})
}

// A report compares with the same days a year earlier, which an import reads back. Another
// mode takes its place, and a report without the block compares with nothing.
func TestAccCostReport_comparisonMode(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(comparison string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  group_by     = [{ dimension = "serviceName" }]
%s}
`, rName, comparison)
	}
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("  comparison   = { mode = \"samePeriodLastYear\" }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "comparison.mode", "samePeriodLastYear"),
					testAccCostReportComparesWith(name, costnative.ComparisonModeSamePeriodLastYear),
				),
			},
			testAccImportPlansNothing(name),
			{
				Config: config("  comparison   = { mode = \"previousPeriod\" }\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(name, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "comparison.mode", "previousPeriod"),
					testAccCostReportComparesWith(name, costnative.ComparisonModePreviousPeriod),
				),
			},
			{Config: config("  comparison   = { mode = \"previousPeriod\" }\n"), PlanOnly: true},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "comparison.mode"),
					testAccCostReportComparesWith(name, costnative.ComparisonModeNone),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// testAccCostReportComparesWith checks the API stores mode on the report, not only the state.
func testAccCostReportComparesWith(name string, mode costnative.ComparisonMode) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[name]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if report.Settings.Comparison.Mode != mode {
			return fmt.Errorf("%s stored comparison mode %q, want %q", name, report.Settings.Comparison.Mode, mode)
		}
		return nil
	}
}

// A report shows unbilled-day estimates unless turned off, as its workspace's default has them on;
// turned off it is stored off, which an import reads back, and an update that leaves the setting
// out keeps the report's own, as the API does.
func TestAccCostReport_showEstimates(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(reportName, estimates string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  include_tax  = true
%s}
`, reportName, estimates)
	}
	off := "  show_estimates = false\n"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(rName, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "show_estimates", "true"),
					testAccCostReportIncludesEstimates("costnative_cost_report.test", true),
				),
			},
			{
				Config: config(rName, off),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "show_estimates", "false"),
					testAccCostReportIncludesEstimates("costnative_cost_report.test", false),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: config(rName+" renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "show_estimates", "false"),
					testAccCostReportIncludesEstimates("costnative_cost_report.test", false),
				),
			},
			{Config: config(rName+" renamed", ""), PlanOnly: true},
		},
	})
}

// Change points are off until set; on, the API stores both switches, an import reads them back, and
// a report without the block has neither.
func TestAccCostReport_changePoints(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(changePoints string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, rName, changePoints)
	}
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "change_points.ignore_weekends"),
					testAccCostReportChangePoints(name, false, false),
				),
			},
			{
				Config: config("  change_points = { ignore_weekends = true }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "change_points.ignore_weekends", "true"),
					testAccCostReportChangePoints(name, true, true),
				),
			},
			testAccImportPlansNothing(name),
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "change_points.ignore_weekends"),
					testAccCostReportChangePoints(name, false, false),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// The forecast is off until set; with one per group the API stores both switches, an import reads them
// back, and a report without the block has neither.
func TestAccCostReport_forecastByGroup(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(forecast string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  chart        = { type = "line" }
%s}
`, rName, forecast)
	}
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "forecast.by_group"),
					testAccCostReportForecast(name, false, false),
				),
			},
			{
				Config: config("  forecast     = { by_group = true }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "forecast.by_group", "true"),
					testAccCostReportForecast(name, true, true),
				),
			},
			testAccImportPlansNothing(name),
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "forecast.by_group"),
					testAccCostReportForecast(name, false, false),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// testAccCostReportForecast checks the API stores the report's forecast switches, not only the state.
func testAccCostReportForecast(name string, show, byGroup bool) resource.TestCheckFunc {
	return testAccCostReportStored(name, "forecast and forecast by group", func(r *costnative.CostReport) string {
		return fmt.Sprintf("%t %t", r.Settings.ShowForecast, r.Settings.ForecastByGroup)
	}, fmt.Sprintf("%t %t", show, byGroup))
}

// What a count counts is stored as configured, reads back on an import, changes in place, and returns
// to resources when the configuration drops it. A report that drops the measure too measures cost and
// counts nothing. A report of normalized usage stores its measure, and its series may read one too.
func TestAccCostReport_countOfAndNormalizedUsage(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(measure string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  granularity  = "day"
%s}
`, rName, measure)
	}
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("  measure      = \"count\"\n  count_of     = { dimension = \"subAccount\" }\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "count_of.dimension", "subAccount"),
					testAccCostReportCounts(name, costnative.CostMeasureCount, "subAccount"),
				),
			},
			testAccImportPlansNothing(name),
			{
				Config: config("  measure      = \"count\"\n  count_of     = { dimension = \"tag\", key = \"team\" }\n"),
				Check:  testAccCostReportCounts(name, costnative.CostMeasureCount, "tag team"),
			},
			{
				Config: config("  measure      = \"count\"\n"),
				Check:  testAccCostReportCounts(name, costnative.CostMeasureCount, "resources"),
			},
			{
				Config: config("  measure      = \"count\"\n  count_of     = { dimension = \"region\" }\n"),
				Check:  testAccCostReportCounts(name, costnative.CostMeasureCount, "region"),
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "measure", "cost"),
					resource.TestCheckNoResourceAttr(name, "count_of.dimension"),
					testAccCostReportCounts(name, costnative.CostMeasureCost, "resources"),
				),
			},
			{
				Config: config("  measure      = \"normalizedUsage\"\n  series       = [{ letter = \"B\", type = \"cost\", measure = \"normalizedUsage\", shift_bins = 1 }]\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "series.0.measure", "normalizedUsage"),
					testAccCostReportCounts(name, costnative.CostMeasureNormalizedUsage, "resources"),
				),
			},
			testAccImportPlansNothing(name),
		},
	})
}

// testAccCostReportCounts checks the API stores the report's measure and what a count counts: a
// dimension, followed by its key where it has one, or "resources", which it answers as none.
func testAccCostReportCounts(name string, measure costnative.CostMeasure, countOf string) resource.TestCheckFunc {
	return testAccCostReportStored(name, "measure and count", func(r *costnative.CostReport) string {
		counted := "resources"
		if of := r.Settings.CountOf; of != nil {
			counted = string(of.Dimension)
			if of.Key != nil {
				counted += " " + *of.Key
			}
		}
		return string(r.Settings.Measure) + ": " + counted
	}, string(measure)+": "+countOf)
}

// A report's series and formula are stored as configured, kept as configured on a second plan and
// an import, and removed when the configuration drops them.
func TestAccCostReport_seriesAndFormula(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(series string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "customer"
  label_columns = ["region"]
}

resource "costnative_budget" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  amount       = 1000
  currency     = "EUR"
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  granularity  = "day"
%s}
`, rName, rName, rName, series)
	}
	lettered := `  series = [
    { letter = "B", type = "cost", filter = ` + testAccCostReportJSONFilter + `, shift_bins = 1 },
    {
      letter             = "C"
      type               = "businessMetric"
      business_metric_id = costnative_business_metric.test.id
      label_filter       = [{ key = "region", values = ["eu"] }]
    },
    { letter = "D", type = "budget", budget_id = costnative_budget.test.id },
  ]
  formula = "(A - B) / C"
`
	const name = "costnative_cost_report.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(lettered),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "formula", "(A - B) / C"),
					resource.TestCheckResourceAttr(name, "series.#", "3"),
					resource.TestCheckResourceAttr(name, "series.0.filter", testAccAWSFilterDocument),
					resource.TestCheckResourceAttrPair(name, "series.2.budget_id", "costnative_budget.test", "id"),
					testAccCostReportSeries(name, 3, "(A - B) / C"),
				),
			},
			{Config: config(lettered), PlanOnly: true},
			testAccImportPlansNothing(name),
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "formula"),
					testAccCostReportSeries(name, 0, ""),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// testAccCostReportSeries checks the API stores the report's series and formula, not only the state.
func testAccCostReportSeries(name string, series int, formula string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[name]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		stored := ""
		if report.Settings.Formula != nil {
			stored = *report.Settings.Formula
		}
		if len(report.Settings.Series) != series || stored != formula {
			return fmt.Errorf("%s stored %d series and formula %q, want %d and %q", name, len(report.Settings.Series), stored, series, formula)
		}
		return nil
	}
}

// testAccCostReportChangePoints checks the API stores both change point switches on the report.
func testAccCostReportChangePoints(name string, show, ignoreWeekends bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[name]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if report.Settings.ShowChangePoints != show || report.Settings.ChangePointsIgnoreWeekends != ignoreWeekends {
			return fmt.Errorf("%s stored showChangePoints %t and changePointsIgnoreWeekends %t, want %t and %t", name,
				report.Settings.ShowChangePoints, report.Settings.ChangePointsIgnoreWeekends, show, ignoreWeekends)
		}
		return nil
	}
}

// testAccCostReportIncludesEstimates checks the API stores the setting on the report, not only the
// state.
func testAccCostReportIncludesEstimates(name string, want bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[name]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if report.Settings.ShowEstimates != want {
			return fmt.Errorf("%s stored showEstimates %t, want %t", name, report.Settings.ShowEstimates, want)
		}
		return nil
	}
}

// A report filtered to a segment names the segment by the id Terraform knows only after the
// segment is created. The API stores the filter as its JSON document with a segment clause, and
// the provider keeps the CQL as written while it means what is stored, so a second apply plans
// nothing.
func TestAccCostReport_filteredToASegment(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := testAccSegmentConfig(rName, "Checkout", "CC-1001") + fmt.Sprintf(`
resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  group_by     = [{ dimension = "serviceName" }]
  filter       = "costs.segment = '${costnative_segment.test.id}'"
}
`, rName)
	filteredToTheSegment := func(s *terraform.State) error {
		segment := s.RootModule().Resources["costnative_segment.test"].Primary.ID
		rs := s.RootModule().Resources["costnative_cost_report.test"]
		if got, want := rs.Primary.Attributes["filter"], "costs.segment = '"+segment+"'"; got != want {
			return fmt.Errorf("filter in state = %q, want %q", got, want)
		}
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if report.Filter == nil {
			return fmt.Errorf("the API stored no filter, want a segment clause naming %s", segment)
		}
		var clauses []struct {
			Field    string   `json:"field"`
			Operator string   `json:"operator"`
			Values   []string `json:"values"`
		}
		if err := json.Unmarshal([]byte(*report.Filter), &clauses); err != nil {
			return fmt.Errorf("reading the stored filter %s: %w", *report.Filter, err)
		}
		if len(clauses) != 1 || clauses[0].Field != "segment" || clauses[0].Operator != "in" ||
			len(clauses[0].Values) != 1 || clauses[0].Values[0] != segment {
			return fmt.Errorf("stored filter = %s, want one segment in clause naming %s", *report.Filter, segment)
		}
		return nil
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check:  filteredToTheSegment,
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: filteredToTheSegment,
			},
		},
	})
}

// The API trims every label key and value of a unit cost filter, so a padded key and padded values
// apply as configured, on create and on update, and the plan after each apply is empty, while the
// API stores the trimmed filter. No label is listed twice once trimmed, which the plan refuses.
func TestAccCostReport_paddedUnitCostLabelFilterIsKept(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(filter string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "customer"
  label_columns = ["region"]
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
    label_filter       = %s
  }
}
`, rName, rName, filter)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(`[{ key = " region", values = [" us", "eu "] }]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.0.key", " region"),
					resource.TestCheckTypeSetElemAttr("costnative_cost_report.test", "unit_cost.label_filter.0.values.*", "eu "),
					testAccCheckReportChartsMetric("costnative_cost_report.test", "costnative_business_metric.test",
						[]costnative.UnitCostLabelCondition{{Key: "region", Values: []string{"us", "eu"}}}),
				),
			},
			{
				Config: config(`[{ key = "region ", values = [" eu", "us"] }]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.0.key", "region "),
					resource.TestCheckTypeSetElemAttr("costnative_cost_report.test", "unit_cost.label_filter.0.values.*", " eu"),
					testAccCheckReportChartsMetric("costnative_cost_report.test", "costnative_business_metric.test",
						[]costnative.UnitCostLabelCondition{{Key: "region", Values: []string{"eu", "us"}}}),
				),
			},
		},
	})
}

// A unit cost's target band applies and reads back as configured, not at the API's eight decimals,
// plans nothing after, and a bound left out of the configuration is open, so an API that keeps a
// report's band across an update that leaves it out fails the last step.
func TestAccCostReport_unitCostTarget(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(band string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit         = "customer"
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
%s  }
}
`, rName, rName, band)
	}
	const name = "costnative_cost_report.test"
	band := "    target_min         = \"0.05\"\n    target_max         = \"0.1\"\n"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(band),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "unit_cost.target_min", "0.05"),
					resource.TestCheckResourceAttr(name, "unit_cost.target_max", "0.1"),
				),
			},
			{Config: config(band), PlanOnly: true},
			{
				Config: config("    target_max         = \"0.2\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "unit_cost.target_min"),
					resource.TestCheckResourceAttr(name, "unit_cost.target_max", "0.2"),
				),
			},
			{Config: config(""), Check: resource.TestCheckNoResourceAttr(name, "unit_cost.target_max")},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// A unit cost line's name applies and reads back as configured, plans nothing after, follows a
// rename, and is gone once the configuration drops it, so an API that keeps the name across an update
// that leaves it out fails the last steps.
func TestAccCostReport_unitCostName(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(line string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit         = "order"
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
%s  }
}
`, rName, rName, line)
	}
	const name = "costnative_cost_report.test"
	named := func(value string) string { return fmt.Sprintf("    name               = %q\n", value) }

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{Config: config(named("Cost per order")), Check: resource.TestCheckResourceAttr(name, "unit_cost.name", "Cost per order")},
			{Config: config(named("Cost per order")), PlanOnly: true},
			{Config: config(named("Kosten pro Bestellung")), Check: resource.TestCheckResourceAttr(name, "unit_cost.name", "Kosten pro Bestellung")},
			{Config: config(""), Check: resource.TestCheckNoResourceAttr(name, "unit_cost.name")},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// A report at every grouping and label filter limit applies and reads back as configured, so a
// lower limit in the API fails the apply. The second step spells the same report as the API does not
// store it, with a padded label column and value, so a provider that reads back the API's spelling fails
// it. Direct calls hold two of the API's refusals the provider copies, a tag slot with no key and a
// virtualTag slot naming a plain key, so an API that stops refusing either fails them, and a provider
// that stops refusing a keyless tag slot fails the plan-only step.
func TestAccCostReport_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	tagKey := testAccDistinctValues("team", 1, 142)[0]
	columns := testAccDistinctValues("column", 5, 100)
	values := testAccDistinctValues("value", 100, 100)
	// spelled writes the second condition as the API does not store it, its key and value padded, which
	// the API stores as the unspelled condition.
	config := func(groupBy string, spelled bool) string {
		var conditions strings.Builder
		for i, column := range columns {
			key, labels := column, []string{values[0]}
			if i == 0 {
				labels = values
			}
			if i == 1 && spelled {
				key, labels = " "+column+" ", []string{" " + values[0] + " "}
			}
			fmt.Fprintf(&conditions, "\n      { key = %q, values = %s },", key, testAccHCLList(labels))
		}
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_virtual_tag" "test" {
  workspace_id = costnative_workspace.fixture.id
  key          = "owner"

  rules = [{
    value  = "compute"
    filter = jsonencode([{ field = "serviceName", operator = "in", values = ["Amazon EC2"] }])
  }]
}

resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "customer"
  label_columns = %s
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  group_by     = %s
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
    label_filter = [%s
    ]
  }
}
`, rName, testAccHCLList(columns), rName, groupBy, conditions.String())
	}
	atTheLimits := fmt.Sprintf(`[
    { dimension = "tag", key = %q },
    { dimension = "virtualTag", key = costnative_virtual_tag.test.id },
    { dimension = "segment" },
    { dimension = "subAccount" },
  ]`, tagKey)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(atTheLimits, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.#", "4"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "group_by.0.key", tagKey),
					resource.TestCheckResourceAttrPair("costnative_cost_report.test", "group_by.1.key", "costnative_virtual_tag.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.#", "5"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.0.values.#", "100"),
					testAccCheckCostReportAtTheLimitsSaved("costnative_cost_report.test", "costnative_virtual_tag.test", tagKey, columns, values),
					testAccCheckAPIRefusesGrouping("costnative_cost_report.test", rName, costnative.ReportGroupingRequest{Dimension: costnative.CostGroupDimensionTag}),
					testAccCheckAPIRefusesGrouping("costnative_cost_report.test", rName, costnative.ReportGroupingRequest{Dimension: costnative.CostGroupDimensionVirtualTag, Key: &tagKey}),
				),
			},
			// What the API stores the same as step 1 applies, reads back as configured and then
			// plans nothing, so the provider keeps a spelling the API normalizes.
			{
				Config: config(atTheLimits, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.1.key", " "+columns[1]+" "),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.label_filter.1.values.0", " "+values[0]+" "),
					testAccCheckCostReportAtTheLimitsSaved("costnative_cost_report.test", "costnative_virtual_tag.test", tagKey, columns, values),
				),
			},
			{
				Config:      config(`[{ dimension = "tag" }]`, false),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`group_by\[0\]: grouping by tag needs the key it groups on`),
			},
			// The post-test destroy plans the last step's configuration, which the provider refuses,
			// so the last step returns to what step 2 applied.
			{Config: config(atTheLimits, true), PlanOnly: true},
		},
	})
}

// testAccCheckCostReportAtTheLimitsSaved reads the report back through the API, so the slots and the
// label filter are what it stored, not what the provider kept in state.
func testAccCheckCostReportAtTheLimitsSaved(address, virtualTag, tagKey string, columns, values []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[address]
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		tagID := s.RootModule().Resources[virtualTag].Primary.ID
		want := []struct{ dimension, key string }{{"tag", tagKey}, {"virtualTag", tagID}, {"segment", ""}, {"subAccount", ""}}
		if len(report.GroupBy) != len(want) {
			return fmt.Errorf("the API stored groupBy %v, want %v", report.GroupBy, want)
		}
		for i, slot := range report.GroupBy {
			key := ""
			if slot.Key != nil {
				key = *slot.Key
			}
			if string(slot.Dimension) != want[i].dimension || key != want[i].key {
				return fmt.Errorf("the API stored slot %d as %s with key %q, want %v", i, slot.Dimension, key, want[i])
			}
		}
		if report.Settings.UnitCost == nil {
			return fmt.Errorf("the API stored no unit cost")
		}
		filter := report.Settings.UnitCost.LabelFilter
		if len(filter) != 5 || !sameValues(filter[0].Values, values...) {
			return fmt.Errorf("the API stored the label filter %v, want 5 conditions, the first with %d values", filter, len(values))
		}
		for i, condition := range filter {
			if condition.Key != columns[i] || (i > 0 && !slices.Equal(condition.Values, values[:1])) {
				return fmt.Errorf("the API stored label condition %d as %v, want key %s and, after the first, the one value %s", i, condition, columns[i], values[0])
			}
		}
		return nil
	}
}

// testAccCheckAPIRefusesGrouping creates a report grouped by slot directly, so the API's own rule is
// what is held: a 400 naming groupBy. A report the API takes instead is deleted before the check
// fails.
func testAccCheckAPIRefusesGrouping(address, name string, slot costnative.ReportGroupingRequest) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		created, err := testAccClient().CreateCostReport(ctx, costnative.CreateCostReportRequest{
			WorkspaceID: s.RootModule().Resources[address].Primary.Attributes["workspace_id"],
			Name:        name + " refused",
			GroupBy:     &[]costnative.ReportGroupingRequest{slot},
		})
		if err == nil {
			if deleteErr := testAccClient().DeleteCostReport(ctx, created.ID); deleteErr != nil {
				return fmt.Errorf("the API created a report grouped by %s; deleting %s: %w", slot.Dimension, created.ID, deleteErr)
			}
			return fmt.Errorf("the API created a report grouped by %s, want a refusal on groupBy", slot.Dimension)
		}
		var apiErr *costnative.CostnativeError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest {
			return fmt.Errorf("creating a report grouped by %s: %w, want a 400", slot.Dimension, err)
		}
		if !slices.ContainsFunc(apiErr.FieldErrors, func(fe costnative.FieldError) bool { return fe.Field == "groupBy" }) {
			return fmt.Errorf("creating a report grouped by %s was refused without naming groupBy: %w", slot.Dimension, err)
		}
		return nil
	}
}

// Reports by segment in a workspace that shows shared cost on its own: one takes the workspace's way, and one
// splits until it is grouped by service, where there is nothing to split between.
func TestAccCostReport_sharedCostDisplay(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-shared-cost")
	config := func(own string) string {
		return fmt.Sprintf(`
resource "costnative_workspace" "defaults" {
  deletion_protection = false
  name            = %q
  currency        = "EUR"
  report_defaults = { shared_cost_display = "shownOnItsOwn" }
}

resource "costnative_cost_report" "inherits" {
  workspace_id = costnative_workspace.defaults.id
  name         = %q
  group_by     = [{ dimension = "segment" }]
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.defaults.id
  name         = %q
  %s
}
`, rName+"-ws", rName+"-inherits", rName, own)
	}
	const split = `group_by = [{ dimension = "segment" }]
  shared_cost_display = "split"`
	const byService = `group_by = [{ dimension = "serviceName" }]`
	shows := func(address string, display costnative.SharedCostDisplay) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(address, "shared_cost_display", string(display)),
			testAccCostReportStored(address, "shared cost display",
				func(r *costnative.CostReport) string { return string(r.Settings.SharedCostDisplay) }, string(display)),
		)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config(split),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace.defaults", "report_defaults.shared_cost_display", "shownOnItsOwn"),
					shows("costnative_cost_report.inherits", costnative.SharedCostDisplayShownOnItsOwn),
					shows("costnative_cost_report.test", costnative.SharedCostDisplaySplit),
				),
			},
			{Config: config(split), PlanOnly: true},
			{Config: config(byService), Check: shows("costnative_cost_report.test", costnative.SharedCostDisplayShownOnItsOwn)},
			{Config: config(byService), PlanOnly: true},
		},
	})
}

// A report on the contracted cost, from a workspace whose defaults read list cost: the report's own
// cost basis wins, an update to another one is stored, and the plan after each is empty.
func TestAccCostReport_costBasis(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-basis")
	config := func(costBasis string) string {
		return fmt.Sprintf(`
resource "costnative_workspace" "defaults" {
  deletion_protection = false
  name            = %q
  currency        = "EUR"
  report_defaults = { cost_basis = "list" }
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.defaults.id
  name         = %q
  cost_basis   = %q
}
`, rName+"-ws", rName, costBasis)
	}
	counts := func(costBasis costnative.CostBasis) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("costnative_cost_report.test", "cost_basis", string(costBasis)),
			testAccCostReportStored("costnative_cost_report.test", "cost basis",
				func(r *costnative.CostReport) string { return string(r.Settings.CostBasis) }, string(costBasis)),
		)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: config("contracted"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace.defaults", "report_defaults.cost_basis", "list"),
					counts(costnative.CostBasisContracted),
				),
			},
			{Config: config("contracted"), PlanOnly: true},
			{Config: config("effective"), Check: counts(costnative.CostBasisEffective)},
			{Config: config("effective"), PlanOnly: true},
		},
	})
}
