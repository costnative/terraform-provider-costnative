package acceptance

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

var dashboardScheduleExists = existsByGet((*costnative.Client).GetReportSchedule)

func TestAccReportSchedule_dashboardLifecycle(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	const address = "costnative_report_schedule.test"
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_report_schedule", dashboardScheduleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccDashboardScheduleConfig(rName, channelID, "weekly", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(address, "dashboard_id", "costnative_dashboard.test", "id"),
					resource.TestCheckResourceAttr(address, "delivery_hour", "9"),
					resource.TestCheckResourceAttr(address, "time_zone", "UTC"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
					testAccRemember(address, &created),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: testAccDashboardScheduleConfig(rName, channelID, "weekly",
					"delivery_hour = 7\n  time_zone = \"Europe/Berlin\"\n  day_of_week = \"friday\"\n  is_enabled = false"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "delivery_hour", "7"),
					resource.TestCheckResourceAttr(address, "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr(address, "day_of_week", "friday"),
					resource.TestCheckResourceAttr(address, "is_enabled", "false"),
				),
			},
			{
				// The first Tuesday of each month.
				Config: testAccDashboardScheduleConfig(rName, channelID, "monthly", "day_of_week   = \"tuesday\"\n  week_of_month = \"first\""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "week_of_month", "first"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
				),
			},
			testAccImportPlansNothing(address),
			{
				Config: testAccDashboardScheduleConfig(rName, channelID, "onDemand", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "frequency", "onDemand"),
					resource.TestCheckNoResourceAttr(address, "week_of_month"),
				),
			},
			{
				Config: testAccDashboardConfig(rName, rName, "thisMonth", "day"),
				Check:  testAccCheckRemoved(&created, dashboardScheduleExists),
			},
			testAccDefaultWorkspaceStep(testAccDashboardConfig(rName, rName, "thisMonth", "day"),
				"costnative_report_schedule", fmt.Sprintf(`  dashboard_id  = costnative_dashboard.test.id
  name          = %q
  frequency = "weekly"
  channel_ids   = [%q]
`, rName+" default", channelID)),
		},
	})
}

func testAccDashboardScheduleConfig(name, channelID, frequency, extra string) string {
	return testAccDashboardConfig(name, name, "thisMonth", "day") + fmt.Sprintf(`
resource "costnative_report_schedule" "test" {
  workspace_id  = costnative_workspace.fixture.id
  dashboard_id  = costnative_dashboard.test.id
  name          = %q
  frequency = %q
  channel_ids   = [%q]
  %s
}
`, name, frequency, channelID, extra)
}
