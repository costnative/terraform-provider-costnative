package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

var reportScheduleExists = existsByGet((*costnative.Client).GetReportSchedule)

func TestAccReportSchedule_costReport(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const address = "costnative_report_schedule.test"
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_report_schedule", reportScheduleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccReportScheduleConfig(rName, channelID, "weekly", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "cost_report_id", "costnative_cost_report.test", "id"),
					resource.TestCheckNoResourceAttr(address, "dashboard_id"),
					resource.TestCheckResourceAttr(address, "delivery_hour", "9"),
					resource.TestCheckResourceAttr(address, "time_zone", "UTC"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
					testAccRemember(address, &created),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: testAccReportScheduleConfig(rName, channelID, "weekly", "delivery_hour = 7\n  time_zone = \"Europe/Berlin\"\n  is_enabled = false"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "delivery_hour", "7"),
					resource.TestCheckResourceAttr(address, "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr(address, "is_enabled", "false"),
				),
			},
			{
				// The API stores the zone trimmed; state keeps the configured spelling.
				Config: testAccReportScheduleConfig(rName, channelID, "weekly", "delivery_hour = 7\n  time_zone = \" Europe/Berlin \"\n  is_enabled = false"),
				Check:  resource.TestCheckResourceAttr(address, "time_zone", " Europe/Berlin "),
			},
			{
				// The first Tuesday of each month, composed of a summary, a change tree and a text.
				Config: testAccReportScheduleConfig(rName, channelID, "monthly", `day_of_week   = "tuesday"
  week_of_month = "first"
  blocks = [
    { type = "summary" },
    { type = "changes", group_by = [{ dimension = "serviceName" }, { dimension = "subAccount" }], min_amount = "25.5" },
    { type = "text", text = "Spend for {report}" },
  ]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "week_of_month", "first"),
					resource.TestCheckResourceAttr(address, "blocks.#", "3"),
					resource.TestCheckResourceAttr(address, "blocks.1.min_amount", "25.5"),
					resource.TestCheckResourceAttr(address, "blocks.1.limit", "10"),
				),
			},
			testAccImportPlansNothing(address),
			{
				// The API stores every line break as \n, and the configured ones are kept.
				Config: testAccReportScheduleConfig(rName, channelID, "monthly", `day_of_week   = "tuesday"
  week_of_month = "first"
  blocks        = [{ type = "text", text = "Spend for {report}\r\nby week\u000cby group\u2028by day" }]`),
				Check: resource.TestCheckResourceAttr(address, "blocks.0.text",
					"Spend for {report}\r\nby week\fby group\u2028by day"),
			},
			{
				// On request only: no next send, and taking the blocks out goes back to the standard message.
				Config: testAccReportScheduleConfig(rName, channelID, "onDemand", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "frequency", "onDemand"),
					resource.TestCheckNoResourceAttr(address, "blocks.#"),
					resource.TestCheckNoResourceAttr(address, "week_of_month"),
				),
			},
			{
				Config: testAccScheduledReportConfig(rName),
				Check:  testAccCheckRemoved(&created, reportScheduleExists),
			},
			testAccDefaultWorkspaceStep(testAccScheduledReportConfig(rName), "costnative_report_schedule",
				fmt.Sprintf(`  cost_report_id = costnative_cost_report.test.id
  name           = %q
  frequency  = "weekly"
  channel_ids    = [%q]
`, rName+" default", channelID)),
		},
	})
}

func TestAccReportSchedule_dashboard(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const address = "costnative_report_schedule.test"
	var created trackedObject
	dashboard := testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_dashboard" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
}
`, rName)
	config := func(frequency, extra string) string {
		return dashboard + testAccReportScheduleBlock("dashboard_id   = costnative_dashboard.test.id", rName, channelID, frequency, extra)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_report_schedule", reportScheduleExists),
		Steps: []resource.TestStep{
			{
				Config: config("weekly", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "dashboard_id", "costnative_dashboard.test", "id"),
					resource.TestCheckNoResourceAttr(address, "cost_report_id"),
					resource.TestCheckResourceAttr(address, "delivery_hour", "9"),
					resource.TestCheckResourceAttr(address, "time_zone", "UTC"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
					testAccRemember(address, &created),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: config("weekly", "delivery_hour = 7\n  time_zone = \"Europe/Berlin\"\n  day_of_week = \"friday\"\n  is_enabled = false"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "delivery_hour", "7"),
					resource.TestCheckResourceAttr(address, "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr(address, "day_of_week", "friday"),
					resource.TestCheckResourceAttr(address, "is_enabled", "false"),
				),
			},
			{
				// The first Tuesday of each month.
				Config: config("monthly", "day_of_week   = \"tuesday\"\n  week_of_month = \"first\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "week_of_month", "first"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: config("onDemand", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "frequency", "onDemand"),
					resource.TestCheckNoResourceAttr(address, "week_of_month"),
				),
			},
			{
				Config: dashboard,
				Check:  testAccCheckRemoved(&created, reportScheduleExists),
			},
			testAccDefaultWorkspaceStep(dashboard, "costnative_report_schedule", fmt.Sprintf(`  dashboard_id  = costnative_dashboard.test.id
  name          = %q
  frequency = "weekly"
  channel_ids   = [%q]
`, rName+" default", channelID)),
		},
	})
}

// testAccReportScheduleConfig is a cost report and the schedule that sends it, with extra as further
// arguments of the schedule.
func testAccReportScheduleConfig(name, channelID, frequency, extra string) string {
	return testAccScheduledReportConfig(name) +
		testAccReportScheduleBlock("cost_report_id = costnative_cost_report.test.id", name, channelID, frequency, extra)
}

func testAccScheduledReportConfig(name string) string {
	return testAccCostReportConfig(name, name, "last30Days", "null", "null")
}

// testAccReportScheduleBlock is the schedule alone, sending what the argument sent names.
func testAccReportScheduleBlock(sent, name, channelID, frequency, extra string) string {
	return fmt.Sprintf(`
resource "costnative_report_schedule" "test" {
  workspace_id   = costnative_workspace.fixture.id
  %s
  name           = %q
  frequency  = %q
  channel_ids    = [%q]
  %s
}
`, sent, name, frequency, channelID, extra)
}
