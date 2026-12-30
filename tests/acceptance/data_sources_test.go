package acceptance

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The organization lists every workspace the token reaches, the one this test made among them.
func TestAccWorkspacesDataSource_listsTheFixture(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + `
data "costnative_workspaces" "all" {
  depends_on = [costnative_workspace.fixture]
}
`,
			Check: resource.TestCheckTypeSetElemNestedAttrs("data.costnative_workspaces.all", "workspaces.*", map[string]string{
				"name":      rName + "-ws",
				"currency":  "EUR",
				"time_zone": "UTC",
			}),
		}},
	})
}

// The tests running beside this one add and rename connections of their own in the acceptance
// organization, so the read is checked for its contract: it answers with a list.
func TestAccConnectionsDataSource_basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "costnative_connections" "all" {}`,
			Check:  resource.TestCheckResourceAttrSet("data.costnative_connections.all", "connections.#"),
		}},
	})
}

// The acceptance organization is on the Custom plan with no limit raised for it, so the plan
// reads the Custom rung of the published plan ladder: three years of history, thirteen months of
// backfill, EUR, and every other limit unlimited, which the provider leaves null rather than zero.
// invoiceReconciliation is a feature only Custom sells. A limit raised for the organization later
// changes these values and shows in overridden_limits.
func TestAccPlanDataSource_readsTheAccountsPlan(t *testing.T) {
	const name = "data.costnative_plan.plan"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: `data "costnative_plan" "plan" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(name, "plan_code", "custom"),
				resource.TestCheckResourceAttr(name, "plan_name", "Custom"),
				resource.TestCheckResourceAttrSet(name, "status"),
				resource.TestCheckResourceAttr(name, "currency", "EUR"),
				resource.TestCheckResourceAttr(name, "history_days", "1095"),
				resource.TestCheckResourceAttr(name, "max_backfill_months", "13"),
				resource.TestCheckResourceAttr(name, "overridden_limits.#", "0"),
				resource.TestCheckTypeSetElemAttr(name, "features.*", "auditExport"),
				resource.TestCheckTypeSetElemAttr(name, "features.*", "invoiceReconciliation"),
				resource.TestCheckResourceAttr(name, "is_collection_paused", "false"),
				resource.TestCheckResourceAttrSet(name, "current_period_start_date"),
				resource.TestCheckResourceAttrSet(name, "current_period_end_date"),
				resource.TestCheckNoResourceAttr(name, "spend_ceiling"),
				resource.TestCheckNoResourceAttr(name, "max_connections"),
				resource.TestCheckNoResourceAttr(name, "max_allocation_rules"),
				resource.TestCheckNoResourceAttr(name, "max_records_per_month"),
				resource.TestCheckNoResourceAttr(name, "max_bytes_per_month"),
			),
		}},
	})
}

// A new workspace holds no cost, so the queries are checked for their contract: the API takes the
// window, the groupings and the filter, and answers with totals and rows.
func TestAccCostDataSources_queryAWorkspace(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
data "costnative_costs" "by_provider" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[2]q
  granularity  = "month"
  group_by     = [{ dimension = "providerName" }, { dimension = "serviceName" }, { dimension = "tag", key = "team" }]
  filter       = "costs.provider = 'aws'"
  limit        = 100
}

data "costnative_costs" "usage" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[2]q
  group_by     = [{ dimension = "serviceName" }]
  measure      = "usage"
}

data "costnative_cost_summary" "window" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[2]q
}
`, "2026-09-01", "2026-09-30"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_costs.by_provider", "total_row_count", "0"),
				resource.TestCheckResourceAttr("data.costnative_costs.by_provider", "costs.#", "0"),
				resource.TestCheckResourceAttrSet("data.costnative_costs.by_provider", "total_cost"),
				resource.TestCheckResourceAttrSet("data.costnative_cost_summary.window", "total_cost"),
				resource.TestCheckResourceAttr("data.costnative_costs.usage", "total_row_count", "0"),
			),
		}},
	})
}

// The amounts of the two rows the cost test writes. Each one round-trips through float64, but their
// sum through float64 renders 8888889.000000011, not the exact 8888889.00000001, so a total added up
// in floating point is told from the API's.
const (
	testAccCostA     = "1234567.12345678"
	testAccListCostA = "1300000.00000001"
	testAccCostB     = "7654321.87654323"
	testAccListCostB = "7700000.00000001"
	testAccCostTotal = "8888889.00000001"
)

// Two rows written through a connection of the test's own are read back exactly, grouped, filtered,
// by usage and by month, through the workspace that reads the connection, and not at all through
// one that does not.
func TestAccCostDataSources_readTheRowsWritten(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	day := testAccCostDay(time.Now())
	date := day.Format(time.DateOnly)
	monthStart := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	serviceA, serviceB := rName+"-a", rName+"-b"
	var connectionID string

	resources := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_workspace" "other" {
  deletion_protection = false
  name     = %[1]q
  currency = "EUR"
}

resource "costnative_connection" "custom" {
  deletion_protection = false
  provider_key = "custom"
  name         = %[2]q
}

resource "costnative_workspace_connection" "custom" {
  workspace_id  = costnative_workspace.fixture.id
  connection_id = costnative_connection.custom.id
}
`, rName+"-other", rName)

	reads := fmt.Sprintf(`
data "costnative_costs" "by_service" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[1]q
  granularity  = "day"
  group_by     = [{ dimension = "serviceName" }]
}

data "costnative_costs" "filtered" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[1]q
  granularity  = "day"
  group_by     = [{ dimension = "serviceName" }]
  filter       = "costs.service = '%[3]s'"
}

data "costnative_costs" "usage" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[1]q
  group_by     = [{ dimension = "serviceName" }]
  measure      = "usage"
}

data "costnative_costs" "by_month" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[2]q
  end_date     = %[1]q
  granularity  = "month"
  group_by     = [{ dimension = "serviceName" }]
}

data "costnative_cost_summary" "reads" {
  workspace_id = costnative_workspace.fixture.id
  start_date   = %[1]q
  end_date     = %[1]q
}

data "costnative_costs" "other" {
  workspace_id = costnative_workspace.other.id
  start_date   = %[1]q
  end_date     = %[1]q
  group_by     = [{ dimension = "serviceName" }]
}

data "costnative_cost_summary" "other" {
  workspace_id = costnative_workspace.other.id
  start_date   = %[1]q
  end_date     = %[1]q
}
`, date, monthStart, serviceA)

	rowA := func(extra map[string]string) map[string]string {
		return testAccWith(map[string]string{"dimensions.serviceName": serviceA}, extra)
	}
	rowB := func(extra map[string]string) map[string]string {
		return testAccWith(map[string]string{"dimensions.serviceName": serviceB}, extra)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: resources,
				Check: func(s *terraform.State) error {
					rs, ok := s.RootModule().Resources["costnative_connection.custom"]
					if !ok {
						return fmt.Errorf("costnative_connection.custom not in state")
					}
					connectionID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					row := func(service string, billed, list costnative.Decimal, quantity float64) costnative.CostEntry {
						unit := "Hrs"
						return costnative.CostEntry{ChargePeriodStart: date, ChargeCategory: "Usage", ServiceName: service,
							BilledCost: billed, ListCost: &list, ConsumedQuantity: &quantity, ConsumedUnit: &unit,
							BillingCurrency: "EUR", LineItemID: &service}
					}
					testAccSubmitCosts(t, connectionID, []costnative.CostEntry{
						row(serviceA, testAccCostA, testAccListCostA, 3.5),
						row(serviceB, testAccCostB, testAccListCostB, 2),
					})
				},
				Config: resources + reads,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.costnative_costs.by_service", "total_row_count", "2"),
					resource.TestCheckResourceAttr("data.costnative_costs.by_service", "costs.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.by_service", "costs.*", rowA(map[string]string{
						"cost": testAccCostA, "list_cost": testAccListCostA, "currency": "EUR", "date": date,
					})),
					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.by_service", "costs.*", rowB(map[string]string{
						"cost": testAccCostB, "list_cost": testAccListCostB, "currency": "EUR", "date": date,
					})),
					resource.TestCheckResourceAttr("data.costnative_costs.by_service", "total_cost", testAccCostTotal),

					resource.TestCheckResourceAttr("data.costnative_costs.filtered", "total_row_count", "1"),
					resource.TestCheckResourceAttr("data.costnative_costs.filtered", "costs.#", "1"),
					resource.TestCheckResourceAttr("data.costnative_costs.filtered", "costs.0.dimensions.serviceName", serviceA),
					resource.TestCheckResourceAttr("data.costnative_costs.filtered", "costs.0.cost", testAccCostA),

					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.usage", "costs.*", rowA(map[string]string{
						"quantity": "3.5", "unit": "Hrs",
					})),
					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.usage", "costs.*", rowB(map[string]string{
						"quantity": "2", "unit": "Hrs",
					})),

					resource.TestCheckResourceAttr("data.costnative_costs.by_month", "costs.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.by_month", "costs.*", rowA(map[string]string{
						"date": monthStart, "cost": testAccCostA,
					})),
					resource.TestCheckTypeSetElemNestedAttrs("data.costnative_costs.by_month", "costs.*", rowB(map[string]string{
						"date": monthStart, "cost": testAccCostB,
					})),

					resource.TestCheckResourceAttr("data.costnative_cost_summary.reads", "total_cost", testAccCostTotal),

					resource.TestCheckResourceAttr("data.costnative_costs.other", "total_row_count", "0"),
					resource.TestCheckResourceAttr("data.costnative_costs.other", "costs.#", "0"),
					resource.TestCheckResourceAttr("data.costnative_cost_summary.other", "total_cost", "0.00000000"),
				),
			},
		},
	})
}

// testAccWith is base with extra's keys added.
func testAccWith(base, extra map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(extra))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// testAccCostDay is the day the cost test writes its rows on: six days back in UTC, and a day
// further when that is the 1st, so a month's row, dated the 1st, is told from the day's. The client
// smoke tests that run after this suite on the same organization add up every row of three and four
// days back, so this day stays clear of theirs.
func testAccCostDay(now time.Time) time.Time {
	day := now.UTC().AddDate(0, 0, -6)
	if day.Day() == 1 {
		day = day.AddDate(0, 0, -1)
	}
	return time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
}

// testAccSubmitCosts writes rows to the custom connection connectionID and fails the test unless the
// API accepts every one. The provider has nothing that writes cost rows, so the test writes them
// through the SDK the provider embeds, which waits out a quota refusal as the provider's own calls
// do; the timeout leaves room for a minute's wait. It needs COSTNATIVE_BASE_URL, so the write never
// falls back to the production API.
func testAccSubmitCosts(t *testing.T, connectionID string, rows []costnative.CostEntry) {
	t.Helper()
	if os.Getenv("COSTNATIVE_BASE_URL") == "" {
		t.Fatal("COSTNATIVE_BASE_URL must name the API the cost rows are written to")
	}
	if connectionID == "" {
		t.Fatal("no custom connection was remembered to write the cost rows to")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	submitted, err := testAccClient().SubmitCustomCosts(ctx, connectionID, costnative.SubmitCustomCostsRequest{Costs: rows})
	if err != nil {
		t.Fatalf("writing the cost rows: %v", err)
	}
	if submitted.AcceptedRowCount != len(rows) || submitted.RejectedRowCount != 0 {
		t.Fatalf("the cost write accepted %d and rejected %d of %d rows: %+v",
			submitted.AcceptedRowCount, submitted.RejectedRowCount, len(rows), submitted.Errors)
	}
}

// Each name-lookup data source reads back by its name the object its resource made, and answers
// that object's ID. The team lookup is TestAccTeamNameLookupDataSource, because the "Read and
// write" preset this test's token carries cannot create a team.
func TestAccNameLookupDataSources(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	lookups := []struct{ kind, resource string }{
		{"folder", "folder"}, {"cost_report", "cost_report"}, {"dashboard", "dashboard"}, {"saved_filter", "saved_filter"},
		{"segment", "shared_segment"}, {"budget", "budget"}, {"business_metric", "business_metric"},
	}
	config := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_folder" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s folder"
}

resource "costnative_cost_report" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s report"
}

resource "costnative_dashboard" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s dashboard"
}

resource "costnative_saved_filter" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s filter"
  filter       = "costs.region LIKE 'eu-%%'"
}

resource "costnative_segment" "direct" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
}

resource "costnative_segment" "direct_two" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Payments team"
  product      = "Payments"
  cost_center  = "CC-1002"
}

resource "costnative_shared_segment" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s segment"
  split = {
    method  = "even"
    targets = [{ segment_id = costnative_segment.direct.id }, { segment_id = costnative_segment.direct_two.id }]
  }
}

resource "costnative_budget" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s budget"
  amount       = 1000
  currency     = "EUR"
}

resource "costnative_business_metric" "lookup" {
  workspace_id = costnative_workspace.fixture.id
  name         = "%[1]s metric"
  unit         = "request"
}
`, rName)
	checks := []resource.TestCheckFunc{}
	for _, l := range lookups {
		config += fmt.Sprintf(`
data "costnative_%[1]s" "lookup" {
  name         = costnative_%[2]s.lookup.name
  workspace_id = costnative_workspace.fixture.id
}
`, l.kind, l.resource)
		checks = append(checks, resource.TestCheckResourceAttrPair("data.costnative_"+l.kind+".lookup", "id", "costnative_"+l.resource+".lookup", "id"))
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(append(checks,
				// The API stores and answers the filter as its JSON document, so the lookup answers that,
				// not the CQL text the resource was configured with.
				resource.TestCheckResourceAttr("data.costnative_saved_filter.lookup", "filter",
					`[{"field":"region","operator":"startsWith","values":["eu-"]}]`),
				resource.TestCheckNoResourceAttr("data.costnative_folder.lookup", "parent_folder_id"),
			)...),
		}},
	})
}

// The team lookup reads back by its name the team its resource made, with the administration token
// that may create one.
func TestAccTeamNameLookupDataSource(t *testing.T) {
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
resource "costnative_team" "lookup" {
  name = "%s team"
}

data "costnative_team" "lookup" {
  name = costnative_team.lookup.name
}
`, rName),
			Check: resource.TestCheckResourceAttrPair("data.costnative_team.lookup", "id", "costnative_team.lookup", "id"),
		}},
	})
}
