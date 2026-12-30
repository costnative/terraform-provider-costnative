package acceptance

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A direct segment names the channels its anomalies go to, imports with them, and clears them when
// the attribute is removed.
func TestAccSegment_anomalyChannels(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(channels string) string {
		return testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_segment" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "Checkout team"
  product      = "Checkout"
  cost_center  = "CC-1001"
  %s
}
`, channels)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_segment", segmentExists),
		Steps: []resource.TestStep{
			{
				Config: config(fmt.Sprintf("anomaly_channel_ids = [%q]", channelID)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_segment.test", "anomaly_channel_ids.#", "1"),
					resource.TestCheckTypeSetElemAttr("costnative_segment.test", "anomaly_channel_ids.*", channelID),
				),
			},
			testAccImportPlansNothing("costnative_segment.test"),
			{
				Config: config(""),
				Check:  resource.TestCheckNoResourceAttr("costnative_segment.test", "anomaly_channel_ids.#"),
			},
		},
	})
}

// A team names the channels an anomaly of its segments goes to, read back through the API.
func TestAccTeam_anomalyChannels(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	testAccUseAdminKey(t)
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(channels string) string {
		return fmt.Sprintf(`
resource "costnative_team" "test" {
  name = %q
  %s
}
`, rName, channels)
	}
	stored := func(want int) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			team, err := testAccClient().GetTeam(context.Background(), s.RootModule().Resources["costnative_team.test"].Primary.ID)
			if err != nil {
				return err
			}
			if len(team.AnomalyChannelIDs) != want {
				return fmt.Errorf("the team's anomaly channels = %v, want %d", team.AnomalyChannelIDs, want)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_team", teamExists),
		Steps: []resource.TestStep{
			{
				Config: config(fmt.Sprintf("anomaly_channel_ids = [%q]", channelID)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemAttr("costnative_team.test", "anomaly_channel_ids.*", channelID),
					stored(1),
				),
			},
			{
				ResourceName:      "costnative_team.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_team.test", "anomaly_channel_ids.#"),
					stored(0),
				),
			},
		},
	})
}

// laterString is a configuration variable whose value a step sets before it runs: a savings view
// exists only once the workspace fixture does, which the configuration creates.
type laterString struct{ value *string }

func (v laterString) MarshalJSON() ([]byte, error) { return json.Marshal(*v.value) }

// A report schedule lists a savings view of its workspace in a savings block, imports with it and
// plans nothing.
func TestAccReportSchedule_savingsBlock(t *testing.T) {
	channelID := testAccRequireEnv(t, "COSTNATIVE_ACC_APP_ID", "the id of an email channel of the acceptance organization")
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var view string
	variables := config.Variables{"savings_view_id": laterString{&view}}
	withView := "variable \"savings_view_id\" {\n  type = string\n}\n" + testAccReportScheduleConfig(rName, channelID, "weekly",
		"blocks = [{ type = \"summary\" }, { type = \"savings\", savings_view_id = var.savings_view_id }]")
	imported := testAccImportPlansNothing("costnative_report_schedule.test")
	imported.Config, imported.ConfigVariables = withView, variables

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_report_schedule", reportScheduleExists),
		Steps: []resource.TestStep{
			{
				Config: testAccReportScheduleConfig(rName, channelID, "weekly", ""),
				Check: func(s *terraform.State) error {
					created, err := testAccClient().CreateSavingsView(context.Background(), costnative.CreateSavingsViewRequest{
						WorkspaceID: s.RootModule().Resources["costnative_workspace.fixture"].Primary.ID, Name: rName, Stage: costnative.SavingsFindingStageToReview,
					})
					if err != nil {
						return fmt.Errorf("creating the savings view: %w", err)
					}
					view = created.ID
					return nil
				},
			},
			{
				Config:          withView,
				ConfigVariables: variables,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_report_schedule.test", "blocks.1.type", "savings"),
					func(s *terraform.State) error {
						got := s.RootModule().Resources["costnative_report_schedule.test"].Primary.Attributes["blocks.1.savings_view_id"]
						if got != view {
							return fmt.Errorf("blocks.1.savings_view_id = %q, want %q", got, view)
						}
						return nil
					},
				),
			},
			imported,
		},
	})
}
