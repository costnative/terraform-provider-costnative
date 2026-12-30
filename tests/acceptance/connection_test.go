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

var connectionExists = existsByGet((*costnative.Client).GetConnection)

// A custom connection needs no cloud, so it shows on the local stack that renaming a connection and
// removing its description update the same connection rather than replacing it.
func TestAccConnection_renamedInPlace(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(name, extra string) string {
		return fmt.Sprintf(`
resource "costnative_connection" "test" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
%s}
`, name, extra)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_connection", connectionExists),
		Steps: []resource.TestStep{
			{
				Config: config(rName, "  description = \"Billing exports\"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "name", rName),
					testAccKeepsID("costnative_connection.test", &id),
				),
			},
			{
				Config: config(rName+" renamed", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_connection.test", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "name", rName+" renamed"),
					resource.TestCheckNoResourceAttr("costnative_connection.test", "description"),
					testAccKeepsID("costnative_connection.test", &id),
				),
			},
			{Config: config(rName+" renamed", ""), PlanOnly: true},
			// The API trims the name, and the connection stays the same one.
			{
				Config: config(rName+" padded\n", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "name", rName+" padded\n"),
					testAccKeepsID("costnative_connection.test", &id),
				),
			},
			{Config: config(rName+" padded\n", ""), PlanOnly: true},
		},
	})
}

// A protected connection outlives a destroy and a block that is gone, on the API itself.
func TestAccConnection_deletionProtection(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(protected bool) string {
		return fmt.Sprintf(`
resource "costnative_connection" "test" {
  provider_key        = "custom"
  name                = %q
  deletion_protection = %t
}
`, rName, protected)
	}
	refused := regexp.MustCompile(`costnative_connection is protected from deletion`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_connection", connectionExists),
		Steps: []resource.TestStep{
			{Config: config(true), Check: testAccKeepsID("costnative_connection.test", &id)},
			{Config: config(true), Destroy: true, ExpectError: refused},
			{Config: config(false), Check: testAccKeepsID("costnative_connection.test", &id)},
			{Config: config(false), PlanOnly: true},
		},
	})
}

// A connection set to sync only when asked, on the longest schedule the API takes, reads back as
// configured from the API itself and plans clean, and turning syncing back on updates it in place.
// A custom connection is never scheduled and its connect takes neither field, so the schedule is set
// by update; the wire tests hold the create body.
func TestAccConnection_syncScheduleReadsBack(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var id string
	config := func(schedule string) string {
		return fmt.Sprintf(`
resource "costnative_connection" "test" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
%s}
`, rName, schedule)
	}
	weekly := func(syncing bool) string {
		return fmt.Sprintf("  sync_interval_minutes    = 10080\n  is_automatic_sync_enabled = %t\n", syncing)
	}
	stored := func(minutes int, syncing bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			p, err := testAccClient().GetConnection(context.Background(), id)
			if err != nil {
				return err
			}
			if p.SyncIntervalMinutes != minutes || p.IsAutomaticSyncEnabled != syncing {
				return fmt.Errorf("stored syncIntervalMinutes %d isAutomaticSyncEnabled %v, want %d and %v",
					p.SyncIntervalMinutes, p.IsAutomaticSyncEnabled, minutes, syncing)
			}
			if !syncing && p.NextSyncAt != nil {
				return fmt.Errorf("nextSyncAt = %v with automatic syncing off, want none", p.NextSyncAt)
			}
			return nil
		}
	}
	updatedInPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction("costnative_connection.test", plancheck.ResourceActionUpdate),
	}}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_connection", connectionExists),
		Steps: []resource.TestStep{
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "is_automatic_sync_enabled", "true"),
					testAccKeepsID("costnative_connection.test", &id),
					stored(1440, true),
				),
			},
			{
				Config:           config(weekly(false)),
				ConfigPlanChecks: updatedInPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "sync_interval_minutes", "10080"),
					resource.TestCheckResourceAttr("costnative_connection.test", "is_automatic_sync_enabled", "false"),
					testAccKeepsID("costnative_connection.test", &id),
					stored(10080, false),
				),
			},
			{Config: config(weekly(false)), PlanOnly: true},
			{
				Config:           config(weekly(true)),
				ConfigPlanChecks: updatedInPlace,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "is_automatic_sync_enabled", "true"),
					testAccKeepsID("costnative_connection.test", &id),
					stored(10080, true),
				),
			},
		},
	})
}

// Hourly cost reads back off by default from the API itself, and a connection whose source
// delivers days, as a custom one does, is refused it with the API's own reason. The create takes no
// hourly cost, so the refusal comes from the update right after it, which leaves the connection
// tainted; the next apply replaces it without the flag.
func TestAccConnection_hourlyCostRefusedForASourceOfDays(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(attrs string) string {
		return fmt.Sprintf(`
resource "costnative_connection" "test" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
%s}
`, rName, attrs)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_connection", connectionExists),
		Steps: []resource.TestStep{
			{
				Config:      config("  collect_hourly = true\n"),
				ExpectError: regexp.MustCompile(`has\s+no\s+hourly\s+cost\s+to\s+keep`),
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_connection.test", "collect_hourly", "false"),
					func(s *terraform.State) error {
						p, err := testAccClient().GetConnection(context.Background(), s.RootModule().Resources["costnative_connection.test"].Primary.ID)
						if err != nil {
							return err
						}
						if p.CollectHourly {
							return fmt.Errorf("stored collectHourly true, want false")
						}
						return nil
					},
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// Only an estimate can be left out of totals, so a connection that is a bill of its own is refused the
// switch with the API's reason, by the update right after the create; without it the switch reads
// back off from the API.
func TestAccConnection_repeatsConnectedBillRefusedForABill(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	config := func(attrs string) string {
		return fmt.Sprintf(`
resource "costnative_connection" "test" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
%s}
`, rName, attrs)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_connection", connectionExists),
		Steps: []resource.TestStep{
			{
				Config:      config("  repeats_connected_bill = true\n"),
				ExpectError: regexp.MustCompile(`is\s+a\s+bill\s+of\s+its\s+own`),
			},
			{
				Config: config(""),
				Check:  resource.TestCheckResourceAttr("costnative_connection.test", "repeats_connected_bill", "false"),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}
