package acceptance

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

var workspaceExists = existsByGet((*costnative.Client).GetWorkspace)

func TestAccWorkspace_basic(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_workspace", workspaceExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceConfig(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_workspace.test", "id"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_workspace.test", "currency", "USD"),

					// A new workspace converts into its own currency from the start.
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "is_currency_conversion_enabled", "true"),
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "conversion_method", "monthlyAverage"),

					// A new workspace has its cost collected until somebody turns that off.
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "is_collection_enabled", "true"),

					// Its amortized figures keep each commitment discount where AWS applied it until an
					// Owner turns blending on.
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "spread_commitment_discounts", "false"),

					// Its calendar runs in UTC unless a zone is configured.
					resource.TestCheckResourceAttr("costnative_workspace.test", "time_zone", "UTC"),

					// Each saved report keeps a copy of the previous month on the 16th until an Owner moves it.
					resource.TestCheckResourceAttr("costnative_workspace.test", "record_day", "16"),

					// New reports start on the product's defaults: the whole month as a running total with the
					// forecast, refunds out, compared.
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.date_range", "throughMonthEnd"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.granularity", "cumulative"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.show_forecast", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.include_refunds", "false"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.comparison_mode", "previousPeriod"),
					// New reports show the unbilled-day estimates of a source billed by the month until
					// someone turns them off.
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.show_estimates", "true"),

					// Anomaly detection leaves out marketplace charges and commitment fees and notifies every anomaly.
					resource.TestCheckResourceAttr("costnative_workspace.test", "anomalies_exclude_marketplace", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "anomalies_exclude_commitment_fees", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "anomaly_notification_threshold", "0"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "is_anomaly_notification_enabled", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "commitment_expiry_notice_days", "30"),
				),
			},
			{
				ResourceName:      "costnative_workspace.test",
				ImportState:       true,
				ImportStateVerify: true,
				// Terraform's own switch: the API holds none, so an import turns it on.
				ImportStateVerifyIgnore: []string{"deletion_protection"},
			},
			{
				Config: testAccWorkspaceConfigUpdated(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace.test", "name", rName+"-updated"),
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "currency", "EUR"),
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "conversion_method", "transactionDate"),
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "is_collection_enabled", "false"),
					resource.TestCheckResourceAttr(
						"costnative_workspace.test", "spread_commitment_discounts", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "record_day", "3"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.date_range", "lastMonth"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.cost_basis", "billed"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.include_tax", "true"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "report_defaults.show_estimates", "false"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "anomalies_exclude_marketplace", "false"),
					resource.TestCheckResourceAttr("costnative_workspace.test", "anomaly_notification_threshold", "250"),
				),
			},
			{
				Config:   testAccWorkspaceConfigUpdated(rName),
				PlanOnly: true,
			},
		},
	})
}

func testAccWorkspaceConfig(name string) string {
	return fmt.Sprintf(`
resource "costnative_workspace" "test" {
  deletion_protection = false
  name     = %q
  currency = "USD"
}
`, name)
}

func testAccWorkspaceConfigUpdated(name string) string {
	return fmt.Sprintf(`
resource "costnative_workspace" "test" {
  deletion_protection = false
  name              = %q
  currency          = "EUR"
  conversion_method = "transactionDate"

  is_collection_enabled       = false
  spread_commitment_discounts = true
  time_zone                   = "Europe/Berlin"
  record_day                  = 3

  report_defaults = {
    date_range     = "lastMonth"
    cost_basis     = "billed"
    show_estimates = false
  }

  anomalies_exclude_marketplace  = false
  anomaly_notification_threshold = "250"
}
`, name+"-updated")
}

// TestAccWorkspace_basic applies both conversion methods the provider accepts, so it fails when the
// API stops taking one. This holds the other side: the API refuses monthEndRate, which the
// contract's FxMethod declares but only an operator-set policy picks, and the provider refuses it
// at plan instead of passing it to that refusal at apply.
func TestAccWorkspace_conversionMethods(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_workspace", workspaceExists),
		Steps: []resource.TestStep{
			{
				Config: testAccWorkspaceFixture(rName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_workspace.fixture", "is_currency_conversion_enabled", "true"),
					func(s *terraform.State) error {
						id := s.RootModule().Resources["costnative_workspace.fixture"].Primary.ID
						c := testAccClient()
						method := costnative.WorkspaceConversionMethod(costnative.ExchangeRateMethodMonthEndRate)
						_, err := c.UpdateWorkspace(context.Background(), id,
							costnative.UpdateWorkspaceRequest{ConversionMethod: &method})
						if err == nil {
							return fmt.Errorf("the API took conversionMethod %q, which the provider refuses at plan", method)
						}
						if !refusalNamesField(err, "conversionMethod") {
							return fmt.Errorf("conversionMethod %q answered %w, want a 400 naming conversionMethod", method, err)
						}
						ws, err := c.GetWorkspace(context.Background(), id)
						if err != nil {
							return err
						}
						if ws.ConversionMethod != "monthlyAverage" {
							return fmt.Errorf("conversion method after the refused update = %q, want monthlyAverage", ws.ConversionMethod)
						}
						return nil
					},
				),
			},
			{
				Config:      testAccWorkspaceFixtureWith(rName, `  conversion_method = "monthEndRate"`),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Attribute conversion_method value must be one of`),
			},
			// The post-test destroy plans the last step's configuration, which the validator would
			// refuse; ending on the valid one also holds that the refused update left no drift.
			{
				Config:   testAccWorkspaceFixture(rName),
				PlanOnly: true,
			},
		},
	})
}

// refusalNamesField reports whether err is a 400 with a field error on field.
func refusalNamesField(err error, field string) bool {
	var apiErr *costnative.CostnativeError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest {
		return false
	}
	for _, fe := range apiErr.FieldErrors {
		if strings.EqualFold(fe.Field, field) {
			return true
		}
	}
	return false
}

// testAccWorkspaceFixtureWith is testAccWorkspaceFixture with attrs added to the workspace.
func testAccWorkspaceFixtureWith(name, attrs string) string {
	return fmt.Sprintf(`
resource "costnative_workspace" "fixture" {
  deletion_protection = false
  name     = %q
  currency = "EUR"
%s
}
`, name+"-ws", attrs)
}
