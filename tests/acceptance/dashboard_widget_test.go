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

// widgetExists reports whether the API still has a widget, which it reads through its dashboard.
// A dashboard that is gone holds no widgets.
func widgetExists(ctx context.Context, w trackedWidget) (bool, error) {
	_, err := testAccClient().GetDashboardWidget(ctx, w.dashboardID, w.id)
	if costnative.IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

// trackedWidget is one widget's address in the API, remembered from an earlier step's state.
type trackedWidget struct {
	dashboardID, id string
}

func trackedWidgetOf(s *terraform.State, address string) (trackedWidget, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return trackedWidget{}, fmt.Errorf("%s not in state", address)
	}
	return trackedWidget{rs.Primary.Attributes["dashboard_id"], rs.Primary.ID}, nil
}

// testAccCheckWidgetsGone is a CheckDestroy for costnative_dashboard_widget.
func testAccCheckWidgetsGone(s *terraform.State) error {
	for address, rs := range s.RootModule().Resources {
		if rs.Type != "costnative_dashboard_widget" {
			continue
		}
		w, err := trackedWidgetOf(s, address)
		if err != nil {
			return err
		}
		if err := testAccCheckWidgetGone(w); err != nil {
			return err
		}
	}
	return nil
}

func testAccCheckWidgetGone(w trackedWidget) error {
	found, err := widgetExists(context.Background(), w)
	if err != nil {
		return fmt.Errorf("looking up widget %s: %w", w.id, err)
	}
	if found {
		return fmt.Errorf("widget %s still exists", w.id)
	}
	return nil
}

// widgetImportID builds the "<dashboard ID>:<widget ID>" import identifier.
func widgetImportID(address string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		w, err := trackedWidgetOf(s, address)
		return w.dashboardID + ":" + w.id, err
	}
}

// A dashboard with a saved filter, a report, a text, a savings and a budget widget: created, imported, changed
// in place, the filter detached, the report widget's options removed, and the widgets deleted while the
// dashboard stays.
func TestAccDashboardWidget_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var report, text, savings, budget trackedWidget
	// The API counts characters, so a title and a text at their limits hold umlauts of two bytes each.
	longestTitle, longestText := strings.Repeat("ü", 200), strings.Repeat("ü", 10000)
	remember := func(address string, into *trackedWidget) resource.TestCheckFunc {
		return func(s *terraform.State) (err error) {
			*into, err = trackedWidgetOf(s, address)
			return err
		}
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckWidgetsGone,
			testAccCheckGone("costnative_dashboard", dashboardExists),
		),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardWidgetConfig(rName, true, testAccWidgets("Spend", "", "Spend is *up* this month", "", "table")),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(
						"costnative_dashboard.test", "saved_filter_id", "costnative_saved_filter.eu", "id"),
					resource.TestCheckResourceAttrPair(
						"costnative_dashboard_widget.report", "workspace_id", "costnative_workspace.fixture", "id"),
					resource.TestCheckResourceAttrPair(
						"costnative_dashboard_widget.report", "cost_report.cost_report_id", "costnative_cost_report.test", "id"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.display", "chart"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "position.width", "6"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.text", "text.content", "Spend is *up* this month"),
					resource.TestCheckNoResourceAttr("costnative_dashboard_widget.text", "cost_report.display"),
					resource.TestCheckResourceAttrPair(
						"costnative_dashboard_widget.savings", "savings_view.savings_view_id", "costnative_savings_view.test", "id"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.savings", "savings_view.display", "table"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.budget", "budget.display", "table"),
					remember("costnative_dashboard_widget.savings", &savings),
					remember("costnative_dashboard_widget.budget", &budget),
					remember("costnative_dashboard_widget.report", &report),
					remember("costnative_dashboard_widget.text", &text),
				),
			},
			{
				ResourceName:      "costnative_dashboard_widget.report",
				ImportState:       true,
				ImportStateIdFunc: widgetImportID("costnative_dashboard_widget.report"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      "costnative_dashboard_widget.text",
				ImportState:       true,
				ImportStateIdFunc: widgetImportID("costnative_dashboard_widget.text"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      "costnative_dashboard_widget.savings",
				ImportState:       true,
				ImportStateIdFunc: widgetImportID("costnative_dashboard_widget.savings"),
				ImportStateVerify: true,
			},
			{
				ResourceName:      "costnative_dashboard_widget.budget",
				ImportState:       true,
				ImportStateIdFunc: widgetImportID("costnative_dashboard_widget.budget"),
				ImportStateVerify: true,
			},
			testAccImportPlansNothing("costnative_dashboard.test"),
			{
				Config: testAccDashboardWidgetConfig(rName, false, testAccWidgets(longestTitle, "kpi", longestText, "kpi", "kpi")),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard.test", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("costnative_dashboard_widget.report", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("costnative_dashboard_widget.text", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("costnative_dashboard_widget.savings", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("costnative_dashboard_widget.budget", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_dashboard.test", "saved_filter_id"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "title", longestTitle),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.display", "kpi"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.palette", "muted"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.kpi.figure", "forecast"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.table.view", "period"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.table.limit", "5"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.chart.show_legend", "false"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.chart.limit", "3"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.changes.group_by.0.dimension", "serviceName"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.changes.min_amount", "12.5"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.changes.min_percent", "2.5"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.range.date_range", "last7Days"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.range.granularity", "hour"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.use_dashboard_grouping", "true"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.text", "text.content", longestText),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.savings", "savings_view.display", "kpi"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.budget", "budget.display", "kpi"),
				),
			},
			{
				ResourceName:      "costnative_dashboard_widget.report",
				ImportState:       true,
				ImportStateIdFunc: widgetImportID("costnative_dashboard_widget.report"),
				ImportStateVerify: true,
			},
			{
				Config: testAccDashboardWidgetConfig(rName, false, testAccWidgets(longestTitle, "", longestText, "kpi", "kpi")),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_dashboard_widget.report", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.display", "chart"),
					resource.TestCheckResourceAttr("costnative_dashboard_widget.report", "cost_report.use_dashboard_grouping", "false"),
					testAccWidgetHasNoOptions("costnative_dashboard_widget.report"),
				),
			},
			{
				Config: testAccDashboardWidgetConfig(rName, false, ""),
				Check: func(*terraform.State) error {
					for _, w := range []trackedWidget{report, text, savings, budget} {
						if err := testAccCheckWidgetGone(w); err != nil {
							return fmt.Errorf("after its resource was removed: %w", err)
						}
					}
					return nil
				},
			},
		},
	})
}

// testAccWidgetHasNoOptions checks that the API holds none of a report widget's options, once the
// configuration has none.
func testAccWidgetHasNoOptions(address string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		w, err := trackedWidgetOf(s, address)
		if err != nil {
			return err
		}
		widget, err := testAccClient().GetDashboardWidget(context.Background(), w.dashboardID, w.id)
		if err != nil {
			return err
		}
		if widget.CostReport == nil {
			return fmt.Errorf("widget %s shows no cost report", w.id)
		}
		options := widget.CostReport.Options
		if options.Palette != nil || options.KPI != nil || options.Table != nil || options.Chart != nil ||
			options.Changes != nil || options.Range != nil || options.UseDashboardGrouping != nil && *options.UseDashboardGrouping {
			return fmt.Errorf("widget %s still has options: %+v", w.id, options)
		}
		return nil
	}
}

// testAccWidgets is a widget of each kind. A report widget with a display sets every option as well, so
// an update that adds or removes the display takes them all at once. Its range is by the UTC hour,
// which the API stores.
func testAccWidgets(reportTitle, display, content, savingsDisplay, budgetDisplay string) string {
	savingsAttr := ""
	if savingsDisplay != "" {
		savingsAttr = fmt.Sprintf("    display         = %q\n", savingsDisplay)
	}
	options := ""
	if display != "" {
		options = fmt.Sprintf(`    display                = %q
    palette                = "muted"
    use_dashboard_grouping = true
    kpi                    = { figure = "forecast" }
    table                  = { view = "period", limit = 5 }
    chart                  = { show_legend = false, limit = 3 }
    changes                = { group_by = [{ dimension = "serviceName" }], limit = 5, min_amount = "12.5", min_percent = 2.5 }
    range                  = { date_range = "last7Days", granularity = "hour" }
`, display)
	}
	return fmt.Sprintf(`
resource "costnative_dashboard_widget" "report" {
  dashboard_id = costnative_dashboard.test.id
  title        = %q
  position     = { x = 0, y = 0, width = 6, height = 4 }
  cost_report = {
    cost_report_id = costnative_cost_report.test.id
%s  }
}

resource "costnative_dashboard_widget" "text" {
  dashboard_id = costnative_dashboard.test.id
  title        = "Notes"
  position     = { x = 6, y = 0, width = 6, height = 2 }
  text         = { content = %q }
}

resource "costnative_savings_view" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Team savings"
  stage          = "toReview"
}

resource "costnative_dashboard_widget" "savings" {
  dashboard_id = costnative_dashboard.test.id
  title        = "Team savings"
  position     = { x = 0, y = 4, width = 6, height = 4 }
  savings_view = {
    savings_view_id = costnative_savings_view.test.id
%s  }
}

resource "costnative_budget" "split" {
  workspace_id  = costnative_workspace.fixture.id
  name          = "Teams"
  amount        = "1000"
  currency      = "EUR"
  interval_unit = "month"
  split_by      = { dimension = "serviceName" }
  lines         = { "Amazon EC2" = { amount = "400" } }
}

resource "costnative_dashboard_widget" "budget" {
  dashboard_id = costnative_dashboard.test.id
  title        = "Teams"
  position     = { x = 6, y = 4, width = 6, height = 4 }
  budget       = { budget_id = costnative_budget.split.id, display = %q }
}
`, reportTitle, options, content, savingsAttr, budgetDisplay)
}

func testAccDashboardWidgetConfig(name string, filtered bool, widgets string) string {
	filterAttr := ""
	if filtered {
		filterAttr = "  saved_filter_id = costnative_saved_filter.eu.id\n"
	}
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_saved_filter" "eu" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  filter       = "costs.region LIKE 'eu-%%'"
}

resource "costnative_cost_report" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}

resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
%s}
`, name+" EU", name+" report", name, filterAttr) + widgets
}
