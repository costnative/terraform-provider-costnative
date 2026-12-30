package acceptance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var businessMetricExists = existsByGet((*costnative.Client).GetBusinessMetric)

func TestAccBusinessMetric_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: testAccBusinessMetricConfig(rName, rName, "customer"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_business_metric.test", "id"),
					resource.TestCheckResourceAttr("costnative_business_metric.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_business_metric.test", "unit", "customer"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.test", "label_columns.*", "region"),
					resource.TestCheckResourceAttrPair(
						"costnative_cost_report.test", "unit_cost.business_metric_id", "costnative_business_metric.test", "id"),
					resource.TestCheckTypeSetElemAttr("costnative_cost_report.test", "unit_cost.label_filter.0.values.*", "eu"),
					testAccRemember("costnative_business_metric.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_business_metric.test"),
			{
				Config: testAccBusinessMetricConfig(rName, rName+" renamed", "account"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_business_metric.test", "unit", "account"),
				),
			},
			// The API trims both, and the plan after the apply is empty.
			{Config: testAccBusinessMetricConfig(rName, rName+" padded\n", "account ")},
			{Config: testAccBusinessMetricConfig(rName, rName+" padded\n", "account "), PlanOnly: true},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, businessMetricExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_business_metric",
				fmt.Sprintf("  name = %q\n  unit = \"customer\"\n", rName+" default")),
		},
	})
}

// A metric by the hour is kept by the hour, imports as it is, and is replaced when it turns to days.
func TestAccBusinessMetric_byTheHour(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(granularity string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "hourly" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit         = "request"
  granularity  = %q
}
`, rName, granularity)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: config("hour"),
				Check:  resource.TestCheckResourceAttr("costnative_business_metric.hourly", "granularity", "hour"),
			},
			testAccImportPlansNothing("costnative_business_metric.hourly"),
			{
				Config: config("day"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.hourly", plancheck.ResourceActionReplace),
					},
				},
				Check: resource.TestCheckResourceAttr("costnative_business_metric.hourly", "granularity", "day"),
			},
		},
	})
}

// testAccBusinessMetricConfig also saves a report charting cost per unit of the metric's European
// values, so the report's reference to it and its label filter are applied against the API.
func testAccBusinessMetricConfig(name, metricName, unit string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = %q
  label_columns = ["region"]
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%s per unit"
  unit_cost = {
    business_metric_id = costnative_business_metric.test.id
    label_filter       = [{ key = "region", values = ["eu"] }]
  }
}
`, metricName, unit, name)
}

// Changing a metric's label columns replaces it. Deleting the old one resets the report charting it
// to cost alone, per unit, per 1 and without its target band, a change to the report the customer's
// own apply made, so the report's update that follows in the same apply charts the new metric with
// its label filter, scale and band rather than being refused as a change made outside Terraform.
func TestAccBusinessMetric_replacedUnderAReport(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var replaced trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: testAccMetricUnderAReportConfig(rName, `["region"]`),
				Check:  testAccRemember("costnative_business_metric.charted", &replaced),
			},
			{
				Config: testAccMetricUnderAReportConfig(rName, `["region", "customer"]`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.charted", plancheck.ResourceActionReplace),
						plancheck.ExpectResourceAction("costnative_cost_report.charting", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.charted", "label_columns.*", "customer"),
					testAccCheckRemoved(&replaced, businessMetricExists),
					testAccCheckReportChartsMetric("costnative_cost_report.charting", "costnative_business_metric.charted",
						[]costnative.UnitCostLabelCondition{{Key: "region", Values: []string{"eu"}}}),
					testAccCheckReportTargetBand("costnative_cost_report.charting", "0.05000000", "0.10000000"),
				),
			},
		},
	})
}

// testAccCheckReportTargetBand reads the report address holds back from the API and requires its
// target band to run from low to high.
func testAccCheckReportTargetBand(address string, low, high costnative.Decimal) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		got := report.Settings.UnitCost
		if got == nil || got.TargetMin == nil || *got.TargetMin != low || got.TargetMax == nil || *got.TargetMax != high {
			return fmt.Errorf("cost report %s unit cost = %+v, want a target band of %s to %s", rs.Primary.ID, got, low, high)
		}
		return nil
	}
}

func testAccMetricUnderAReportConfig(name, columns string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_business_metric" "charted" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "customer"
  label_columns = %s
}

resource "costnative_cost_report" "charting" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%s per unit"
  unit_cost = {
    business_metric_id = costnative_business_metric.charted.id
    label_filter       = [{ key = "region", values = ["eu"] }]
    scale              = 1000
    target_min         = "0.05"
    target_max         = "0.1"
  }
}
`, name, columns, name)
}

// testAccCheckReportChartsMetric reads the report reportAddress holds back from the API and requires
// it to chart the metric metricAddress holds, counting the values filter chooses.
func testAccCheckReportChartsMetric(reportAddress, metricAddress string, filter []costnative.UnitCostLabelCondition) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[reportAddress]
		if !ok {
			return fmt.Errorf("%s not in state", reportAddress)
		}
		metric, ok := s.RootModule().Resources[metricAddress]
		if !ok {
			return fmt.Errorf("%s not in state", metricAddress)
		}
		report, err := testAccClient().GetCostReport(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		got := report.Settings.UnitCost
		if got == nil || got.BusinessMetricID != metric.Primary.ID {
			return fmt.Errorf("cost report %s charts unit cost %+v, want metric %s", rs.Primary.ID, got, metric.Primary.ID)
		}
		if !slices.EqualFunc(got.LabelFilter, filter, func(a, b costnative.UnitCostLabelCondition) bool {
			return a.Key == b.Key && slices.Equal(a.Values, b.Values)
		}) {
			return fmt.Errorf("cost report %s label filter = %+v, want %+v", rs.Primary.ID, got.LabelFilter, filter)
		}
		return nil
	}
}

// A gross margin divides revenue less cost by revenue, so its metric is counted in the workspace's
// currency. A rename keeps the margin, and without its method the report turns to cost per unit,
// which takes a scale.
func TestAccBusinessMetric_unitCostCalculation(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_cost_report", costReportExists),
		Steps: []resource.TestStep{
			{
				Config: testAccUnitCostMethodConfig(rName, "Margin", `method = "grossMargin"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"costnative_business_metric.revenue", "unit", "costnative_workspace.fixture", "currency"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.method", "grossMargin"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.scale", "1"),
				),
			},
			testAccImportPlansNothing("costnative_cost_report.test"),
			{
				Config: testAccUnitCostMethodConfig(rName, "Margin renamed", `method = "grossMargin"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_cost_report.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "name", "Margin renamed"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.method", "grossMargin"),
				),
			},
			{
				Config: testAccUnitCostMethodConfig(rName, "Cost per thousand euros of revenue", "scale = 1000"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.method", "perUnit"),
					resource.TestCheckResourceAttr("costnative_cost_report.test", "unit_cost.scale", "1000"),
				),
			},
		},
	})
}

// testAccUnitCostMethodConfig is a revenue metric in the workspace's currency and a cost report
// charting it, with unitCost added beside the metric.
func testAccUnitCostMethodConfig(name, reportName, unitCost string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_business_metric" "revenue" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%s revenue"
  unit         = costnative_workspace.fixture.currency
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit_cost = {
    business_metric_id = costnative_business_metric.revenue.id
    %s
  }
}
`, name, reportName, unitCost)
}

// The provider's label column rule held to the API's from both sides: the most columns at their
// longest apply and read back, the API itself refuses a reserved column and a repeat ignoring case,
// and the provider refuses the same at plan, before a replacement would destroy the metric.
func TestAccBusinessMetric_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	columns := testAccDistinctValues("col", 5, 100)
	atTheLimits := testAccBusinessMetricColumnsConfig(rName, testAccHCLList(columns))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: atTheLimits,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.limits", "label_columns.#", "5"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.limits", "label_columns.*", columns[4]),
					testAccCheckBusinessMetricColumns("costnative_business_metric.limits", columns),
					testAccCheckAPIRefusesLabelColumns("costnative_business_metric.limits", rName, []string{"Date"}),
					testAccCheckAPIRefusesLabelColumns("costnative_business_metric.limits", rName, []string{"region", "Region"}),
				),
			},
			{
				// The provider's message, not the API's: the plan is refused before the replacement.
				Config:      testAccBusinessMetricColumnsConfig(rName, `["region", "Date"]`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`label_columns:\s+"Date"\s+is\s+reserved`),
			},
			// The post-test destroy plans the last step's configuration, which the validator refuses.
			{
				Config:   atTheLimits,
				PlanOnly: true,
			},
		},
	})
}

func testAccBusinessMetricColumnsConfig(name, columns string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_business_metric" "limits" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "customer"
  label_columns = %s
}
`, name, columns)
}

// testAccCheckBusinessMetricColumns reads the metric address holds back from the API and compares
// its label columns to want, whatever their order.
func testAccCheckBusinessMetricColumns(address string, want []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		metric, err := testAccClient().GetBusinessMetric(context.Background(), rs.Primary.ID)
		if err != nil {
			return err
		}
		if !slices.Equal(slices.Sorted(slices.Values(metric.LabelColumns)), slices.Sorted(slices.Values(want))) {
			return fmt.Errorf("business metric %s label columns = %q, want %q", rs.Primary.ID, metric.LabelColumns, want)
		}
		return nil
	}
}

// testAccCheckAPIRefusesLabelColumns creates a metric with columns directly through the API, in the
// workspace of the metric address holds, and expects a 400 naming labelColumns. A metric the API
// accepts instead is deleted before the check fails.
func testAccCheckAPIRefusesLabelColumns(address, name string, columns []string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%s not in state", address)
		}
		ctx := context.Background()
		created, err := testAccClient().CreateBusinessMetric(ctx, costnative.CreateBusinessMetricRequest{
			WorkspaceID:  rs.Primary.Attributes["workspace_id"],
			Name:         name + " refused",
			Unit:         "customer",
			LabelColumns: &columns,
		})
		if err == nil {
			if deleteErr := testAccClient().DeleteBusinessMetric(ctx, created.ID); deleteErr != nil {
				return fmt.Errorf("the API created a metric with label columns %q; deleting %s: %w", columns, created.ID, deleteErr)
			}
			return fmt.Errorf("the API created a metric with label columns %q, want a refusal on labelColumns", columns)
		}
		var apiErr *costnative.CostnativeError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest {
			return fmt.Errorf("creating a metric with label columns %q: %w, want a 400", columns, err)
		}
		for _, fe := range apiErr.FieldErrors {
			if fe.Field == "labelColumns" {
				return nil
			}
		}
		return fmt.Errorf("creating a metric with label columns %q was refused without naming labelColumns: %w", columns, err)
	}
}

// A metric's source goes through the real contract on the local stack: a custom connection needs no
// cloud, and the API refuses it as a source, so the apply fails with the API's reason, leaves no
// source in state and leaves the metric alone.
func TestAccBusinessMetricSource_refusedConnectionLeavesTheMetric(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	metric := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_connection" "custom" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
}

resource "costnative_business_metric" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit         = "customer"
}
`, rName, rName)
	source := metric + `
resource "costnative_business_metric_source" "test" {
  business_metric_id = costnative_business_metric.test.id
  connection_id      = costnative_connection.custom.id
  query              = jsonencode({ cursor = { metric = "ai.requests" } })
}
`

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{Config: metric},
			{
				Config:      source,
				ExpectError: regexp.MustCompile(`cannot\s+fill\s+a\s+business\s+metric`),
			},
			{
				Config: metric,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: func(state *terraform.State) error {
					id := state.RootModule().Resources["costnative_business_metric.test"].Primary.ID
					got, err := testAccClient().GetBusinessMetric(context.Background(), id)
					if err != nil {
						return err
					}
					if got.Source != nil {
						return fmt.Errorf("a refused source was saved: %+v", got.Source)
					}
					return nil
				},
			},
		},
	})
}

// testAccMetricSourceConnection is the seeded connection a metric can be filled from without a real
// account: a Cursor source reads the usage Costnative stores, so the API's check of it calls no provider.
const testAccMetricSourceConnection = "E2E Cursor"

// testAccUseMetricSourceKey runs the test with COSTNATIVE_ACC_METRIC_SOURCE_API_KEY, a "Read and
// write" token of the organization that holds testAccMetricSourceConnection.
func testAccUseMetricSourceKey(t *testing.T) {
	t.Helper()
	t.Setenv("COSTNATIVE_TERRAFORM_TOKEN", testAccRequireEnv(t, "COSTNATIVE_ACC_METRIC_SOURCE_API_KEY",
		`a "Read and write" token of the organization that holds the seeded metric source connection`))
}

// businessMetricSourceExists reports whether the metric is still filled from a connection: a source
// has its metric's ID and no read of its own.
func businessMetricSourceExists(ctx context.Context, c *costnative.Client, id string) (bool, error) {
	metric, err := c.GetBusinessMetric(ctx, id)
	if costnative.IsNotFound(err) {
		return false, nil
	}
	return err == nil && metric.Source != nil, err
}

// A source the API's check accepts is saved against the real contract, imported, changed in place
// and removed while its metric stays.
func TestAccBusinessMetricSource_savedChangedAndRemoved(t *testing.T) {
	testAccUseMetricSourceKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")
	metric := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  unit         = "request"
}
`, rName)
	source := func(query string) string {
		return metric + fmt.Sprintf(`
data "costnative_connection" "source" {
  name = %q
}

resource "costnative_business_metric_source" "test" {
  business_metric_id = costnative_business_metric.test.id
  connection_id      = data.costnative_connection.source.id
  query              = jsonencode(%s)
}
`, testAccMetricSourceConnection, query)
	}
	var saved trackedObject

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: source(`{ cursor = { metric = "ai.requests" } }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_business_metric_source.test", "id",
						"costnative_business_metric.test", "id"),
					resource.TestCheckResourceAttr("costnative_business_metric_source.test", "query", `{"cursor":{"metric":"ai.requests"}}`),
					resource.TestCheckResourceAttr("costnative_business_metric_source.test", "stored_query",
						`{"cursor":{"filters":{},"groupBy":[],"metric":"ai.requests"}}`),
					testAccRemember("costnative_business_metric_source.test", &saved),
					testAccCheckMetricSourceQuery("ai.requests"),
				),
			},
			{
				// The import reads the query as the API stores it, with the defaults it filled in.
				ResourceName:            "costnative_business_metric_source.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"query"},
			},
			testAccImportPlansNothing("costnative_business_metric_source.test"),
			{
				Config: source(`{ cursor = { metric = "ai.tokens", filters = { "ai:model" = "claude-sonnet-4-5" } } }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric_source.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric_source.test", "stored_query",
						`{"cursor":{"filters":{"ai:model":"claude-sonnet-4-5"},"groupBy":[],"metric":"ai.tokens"}}`),
					testAccCheckMetricSourceQuery("ai.tokens"),
				),
			},
			{
				Config: metric,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckRemoved(&saved, businessMetricSourceExists),
					resource.TestCheckResourceAttrSet("costnative_business_metric.test", "id"),
				),
			},
		},
	})
}

// testAccCheckMetricSourceQuery checks that the API holds the test metric's source on the seeded
// connection, reading the business metric want.
func testAccCheckMetricSourceQuery(want string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		source := state.RootModule().Resources["costnative_business_metric_source.test"].Primary
		metric, err := testAccClient().GetBusinessMetric(context.Background(), source.ID)
		if err != nil {
			return err
		}
		if metric.Source == nil {
			return fmt.Errorf("the API holds no source for %s", source.ID)
		}
		query := metric.Source.Query.Cursor
		if query == nil {
			return fmt.Errorf("source reads %+v, want a Cursor query", metric.Source.Query)
		}
		connection := source.Attributes["connection_id"]
		if metric.Source.ConnectionID == nil || *metric.Source.ConnectionID != connection || query.Metric != want {
			return fmt.Errorf("source reads %s with %v, want %s with %s", query.Metric, metric.Source.ConnectionID, want, connection)
		}
		return nil
	}
}

// A metric filled from the workspace's own AI usage is saved against the real contract with no
// connection, imported, changed in place and removed while the metric stays.
func TestAccBusinessMetricAIUsageSource_savedChangedAndRemoved(t *testing.T) {
	const address = "costnative_business_metric_source.test"
	rName := acctest.RandomWithPrefix("tf-acc-test")
	metric := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_business_metric" "test" {
  workspace_id  = costnative_workspace.fixture.id
  name          = %q
  unit          = "token"
  label_columns = ["team"]
}
`, rName)
	source := func(query string) string {
		return metric + fmt.Sprintf(`
resource "costnative_business_metric_source" "test" {
  business_metric_id = costnative_business_metric.test.id
  query              = jsonencode(%s)
}
`, query)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_business_metric", businessMetricExists),
		Steps: []resource.TestStep{
			{
				Config: source(`{ aiUsage = { metric = "ai.tokens", groupBy = ["team"] } }`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "id", "costnative_business_metric.test", "id"),
					resource.TestCheckNoResourceAttr(address, "connection_id"),
					resource.TestCheckResourceAttr(address, "stored_query", `{"aiUsage":{"filters":{},"groupBy":["team"],"metric":"ai.tokens"}}`),
				),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"query"},
			},
			{
				Config: source(`{ aiUsage = { metric = "ai.tokens", groupBy = ["team"], filters = { repository = "shop" } } }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.TestCheckResourceAttr(address, "stored_query",
					`{"aiUsage":{"filters":{"repository":"shop"},"groupBy":["team"],"metric":"ai.tokens"}}`),
			},
			{
				Config: metric,
				Check:  resource.TestCheckResourceAttrSet("costnative_business_metric.test", "id"),
			},
		},
	})
}
