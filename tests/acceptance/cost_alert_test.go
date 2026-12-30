package acceptance

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var costAlertExists = existsByGet((*costnative.Client).GetCostAlert)

// testAccCostAlertRise is an alert on a weekly rise of the cost by a fifth.
const testAccCostAlertRise = `  type      = "cost"
  threshold = { percent = 20 }
  condition = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = "cost" }
`

func TestAccCostAlert_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject
	defaulted := fmt.Sprintf("  name = %q\n"+testAccCostAlertRise, rName+" default")
	// The alert in the default workspace stays, so its provider configuration is still there when
	// the post-test destroy needs it.
	removed := testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_cost_alert", defaulted)
	removed.Check = resource.ComposeTestCheckFunc(removed.Check, testAccCheckRemoved(&created, costAlertExists))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: testAccCostAlertConfig(rName, 20, true, "50"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_cost_alert.test", "id"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "type", "cost"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.percent", "20"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "threshold.amount"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.comparison_mode", "shiftDays"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "min_amount", "50"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "evaluation_interval_minutes", "360"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "is_enabled", "true"),
					testAccRemember("costnative_cost_alert.test", &created),
				),
			},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			// Update the threshold, remove the floor and pause the alert, all in place
			{
				Config: testAccCostAlertConfig(rName, 35, false, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.percent", "35"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "min_amount"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "is_enabled", "false"),
				),
			},
			testAccDefaultWorkspaceStep(testAccCostAlertConfig(rName, 35, false, ""), "costnative_cost_alert", defaulted),
			removed,
		},
	})
}

// testAccCostAlertConfig is the alert with a minimum amount, or with none when floor is empty.
func testAccCostAlertConfig(name string, threshold int, enabled bool, floor string) string {
	minAmount := ""
	if floor != "" {
		minAmount = fmt.Sprintf("  min_amount                   = %q\n", floor)
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id                 = costnative_workspace.fixture.id
  name                         = %q
  type                         = "cost"
  threshold                    = { percent = %d }
  condition                    = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = "cost" }
  evaluation_interval_minutes = 360
  is_enabled                   = %t
%s}
`, name, threshold, enabled, minAmount)
}

// A window that changes and a filter that is removed keep the same alert.
func TestAccCostAlert_clearsInPlace(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(extra string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { percent = 20 }
%s}
`, rName, extra)
	}
	const (
		periodToDate = "  condition = { period_to_date = \"month\", comparison_mode = \"previousPeriod\", direction = \"increases\", measure = \"cost\" }\n"
		rolling      = "  condition = { rolling_days = 30, comparison_mode = \"sameDayLastMonth\", direction = \"increases\", measure = \"cost\" }\n"
		filter       = "  filter = " + testAccCostReportJSONFilter + "\n"
	)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config(periodToDate + filter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.period_to_date", "month"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{
				Config: config(rolling + filter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.comparison_mode", "sameDayLastMonth"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "condition.period_to_date"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_cost_alert.test"),
			{
				Config: config(rolling),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "filter"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{Config: config(rolling), PlanOnly: true},
		},
	})
}

// An alert on a level takes no minimum amount, which the plan says before the API is asked.
func TestAccCostAlert_refusalNamesTheField(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { amount = "100" }
  condition    = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "cost" }
  min_amount   = "50"
}
`, rName),
			ExpectError: regexp.MustCompile(`Option of another alert(.|\n)*min_amount`),
		}},
	})
}

// An alert's filter round-trips through the real API as a saved filter's does: created as the JSON
// document the API stores, so an import plans nothing, then written as the same filter in CQL, which
// plans nothing either. A filter changed outside Terraform reads
// back as the API's document and plans an update, which writes the configured filter back.
func TestAccCostAlert_filter(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var alert trackedObject
	var id string
	config := func(filter string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
`+testAccCostAlertRise+`  filter = %s
}
`, rName, filter)
	}
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate),
	}}
	const cql = `"costs.provider = 'aws'"`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config(testAccCostReportJSONFilter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "filter", testAccAWSFilterDocument),
					testAccRemember("costnative_cost_alert.test", &alert),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_cost_alert.test"),
			{
				// The same filter as CQL says what the API stored.
				Config:   config(cql),
				PlanOnly: true,
			},
			{
				PreConfig: func() {
					gcp := "costs.provider = 'gcp'"
					if _, err := testAccClient().UpdateCostAlert(context.Background(), alert.id,
						costnative.UpdateCostAlertRequest{Filter: costnative.Value(gcp)}); err != nil {
						t.Fatalf("changing the filter outside Terraform: %v", err)
					}
				},
				Config:           config(cql),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "filter", "costs.provider = 'aws'"),
					func(*terraform.State) error {
						stored, err := testAccClient().GetCostAlert(context.Background(), alert.id)
						if err != nil {
							return err
						}
						if stored.Filter == nil || *stored.Filter != testAccAWSFilterDocument {
							return fmt.Errorf("stored filter = %v, want the apply to have written %s back", stored.Filter,
								testAccAWSFilterDocument)
						}
						return nil
					},
				),
			},
		},
	})
}

// A grouped condition alert with a severity that waits for days in a row round-trips, changes its
// condition in place, drops its grouping and its days in place, and imports as configured.
func TestAccCostAlert_conditionPerGroup(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(shift int, grouped bool) string {
		group := ""
		if grouped {
			group = "  group_by    = [{ dimension = \"serviceName\" }]\n  consecutive_days = 3\n"
		}
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { percent = 20 }
  severity     = "critical"
  condition = {
    rolling_days    = 7
    comparison_mode = "shiftDays"
    shift_days      = %d
    direction       = "increases"
    measure         = "cost"
  }
%s}
`, rName, shift, group)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config(7, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.shift_days", "7"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "group_by.0.dimension", "serviceName"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "severity", "critical"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "consecutive_days", "3"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(14, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.shift_days", "14"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "consecutive_days", "1"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "group_by.#", "0"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
		},
	})
}

// A condition on usage counts one unit and has no cost basis, imports as configured, counts another unit in
// place, and gives its unit up for a cost.
func TestAccCostAlert_usage(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const address = "costnative_cost_alert.test"
	var id string
	config := func(measure string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { percent = 50 }
  condition    = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = %s }
}
`, rName, measure)
	}
	inPlace := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config(`"usage", usage_unit = "Tokens"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "condition.usage_unit", "Tokens"),
					resource.TestCheckNoResourceAttr(address, "cost_basis"),
					testAccKeepsID(address, &id),
				),
			},
			{ResourceName: address, ImportState: true, ImportStateVerify: true},
			{
				Config:           config(`"usage", usage_unit = "Hours"`),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "condition.usage_unit", "Hours"),
					testAccKeepsID(address, &id),
				),
			},
			{
				Config:           config(`"cost"`),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "condition.usage_unit"),
					resource.TestCheckResourceAttr(address, "cost_basis", "effective"),
					testAccKeepsID(address, &id),
				),
			},
		},
	})
}

// An anomaly alert over each value of a tag is created at a minimum increase of 0, which the API
// takes only from an anomaly alert, imports as configured, and changes its minimum increase and
// grouping in place, and also checks yesterday and today, says when it is back, tells no new
// values any more and adds a note to its messages, once asked to.
func TestAccCostAlert_anomalyPerValue(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(threshold, grouping string, includeUnsettledDays bool) string {
		newValues := "  new_value_days = 30\n"
		note := "null"
		if includeUnsettledDays {
			newValues = ""
			note = `"Ask Platform first"`
		}
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "anomaly"
  threshold    = { amount = %q }
  group_by     = %s
  include_unsettled_days     = %t

  notify_on_recovery = %t
  message_note       = %s
%s}
`, rName, threshold, grouping, includeUnsettledDays, includeUnsettledDays, note, newValues)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config("0", `[{ dimension = "tag", key = "team" }]`, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "type", "anomaly"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.amount", "0"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "group_by.0.dimension", "tag"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "group_by.0.key", "team"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "new_value_days", "30"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config("25", `[{ dimension = "serviceName" }]`, true),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.amount", "25"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "include_unsettled_days", "true"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "notify_on_recovery", "true"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "message_note", "Ask Platform first"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "group_by.0.dimension", "serviceName"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "group_by.0.key"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "new_value_days"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
		},
	})
}

// A unit cost alert divides by a business metric of its workspace: created on a level with a label filter
// and a scale, imported as stored, its scale changed and its label filter taken away in place, turned
// into a comparison of unit costs and then of margins, and switched to cost, which clears the unit cost
// in place.
func TestAccCostAlert_unitCost(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	metric := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "request"
  label_columns = ["region"]
}
`, rName)
	const labelFilter = "    label_filter       = [{ key = \"region\", values = [\"eu\"] }]\n"
	unitCost := func(scale int) string {
		return metric + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { amount = "0.002" }
  condition    = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "unitCost" }
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
%s    scale              = %d
  }
}
`, rName, labelFilter, scale)
	}
	condition := func(measure string) string {
		return metric + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { percent = 10 }
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
%s  }
  condition = {
    rolling_days    = 7
    comparison_mode = "shiftDays"
    shift_days      = 7
    direction       = "increases"
    measure         = %q
  }
}
`, rName, labelFilter, measure)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: unitCost(1000),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.amount", "0.002"),
					resource.TestCheckResourceAttrPair("costnative_cost_alert.test", "unit_cost.business_metric_id", "costnative_business_metric.test", "id"),
					resource.TestCheckTypeSetElemAttr("costnative_cost_alert.test", "unit_cost.label_filter.0.values.*", "eu"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "unit_cost.scale", "1000"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			{
				Config: unitCost(1_000_000),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "unit_cost.scale", "1000000"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{
				Config: strings.Replace(unitCost(1_000_000), labelFilter, "", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "unit_cost.label_filter.#"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{
				Config: condition("unitCost"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.measure", "unitCost"),
					resource.TestCheckTypeSetElemAttr("costnative_cost_alert.test", "unit_cost.label_filter.0.values.*", "eu"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			testAccImportPlansNothing("costnative_cost_alert.test"),
			{
				Config: condition("grossMargin"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "condition.measure", "grossMargin"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
			{
				Config: metric + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { amount = "100" }
  condition    = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "cost" }
}
`, rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "threshold.amount", "100"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "unit_cost.business_metric_id"),
					testAccKeepsID("costnative_cost_alert.test", &id),
				),
			},
		},
	})
}

// An alert's cost basis round-trips through the real API: created on contracted cost, imported with
// nothing to plan, changed to list in place, and removed back to effective cost. A tag coverage
// alert, which measures no cost, is refused naming costBasis.
func TestAccCostAlert_costBasis(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(costBasis string) string {
		line := ""
		if costBasis != "" {
			line = fmt.Sprintf("  cost_basis   = %q\n", costBasis)
		}
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "cost"
  threshold    = { amount = "500" }
  condition    = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "cost" }
%s}
`, rName, line)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config("contracted"),
				Check:  resource.TestCheckResourceAttr("costnative_cost_alert.test", "cost_basis", "contracted"),
			},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config("list"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.TestCheckResourceAttr("costnative_cost_alert.test", "cost_basis", "list"),
			},
			{
				Config: config(""),
				Check:  resource.TestCheckResourceAttr("costnative_cost_alert.test", "cost_basis", "effective"),
			},
			testAccImportPlansNothing("costnative_cost_alert.test"),
			{Config: config(""), PlanOnly: true},
		},
	})
}

func TestAccCostAlert_costBasisOnTagCoverageIsRefused(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "tagCoverage"
  threshold    = { percent = 80 }
  cost_basis   = "contracted"
}
`, rName),
			ExpectError: regexp.MustCompile(`Option of another alert(.|\n)*cost_basis`),
		}},
	})
}

// An alert's breakdowns round-trip through the real API: created with a top groups and a changes
// block, each with the most groupings it takes, imported with nothing to plan, cut to one block in
// place and removed. A changes block on a tag coverage alert, which compares no two windows, is
// refused naming the block.
func TestAccCostAlert_blocks(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(blocks string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
`+testAccCostAlertRise+`%s}
`, rName, blocks)
	}
	both := `  blocks = [
    { type = "topGroups", limit = 10, group_by = [{ dimension = "provider" }, { dimension = "serviceName" }, { dimension = "region" }] },
    { type = "changes", group_by = [{ dimension = "provider" }, { dimension = "subAccount" }, { dimension = "serviceName" }, { dimension = "region" }] },
  ]
`
	one := `  blocks = [{ type = "topGroups", limit = 10, group_by = [{ dimension = "serviceName" }] }]
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{
			{
				Config: config(both),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "blocks.#", "2"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "blocks.0.limit", "10"),
					resource.TestCheckResourceAttr("costnative_cost_alert.test", "blocks.1.type", "changes"),
				),
			},
			{Config: config(both), PlanOnly: true},
			{ResourceName: "costnative_cost_alert.test", ImportState: true, ImportStateVerify: true},
			{
				Config: config(one),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.TestCheckResourceAttr("costnative_cost_alert.test", "blocks.#", "1"),
			},
			{
				Config: config(""),
				Check:  resource.TestCheckNoResourceAttr("costnative_cost_alert.test", "blocks.#"),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

func TestAccCostAlert_changesBlockOnTagCoverageIsRefused(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_alert", costAlertExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_cost_alert" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  type         = "tagCoverage"
  threshold    = { percent = 80 }
  blocks       = [{ type = "changes", group_by = [{ dimension = "serviceName" }] }]
}
`, rName),
			ExpectError: regexp.MustCompile(`Failed to create cost alert(.|\n)*A\s+changes\s+block\s+needs\s+an\s+alert\s+that\s+compares\s+two\s+windows`),
		}},
	})
}
