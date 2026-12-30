package acceptance

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// A tag key is known once a cost carries it: refused before, adopted after a row with the tag was
// written, changed in place, and offered and readable as before once the resource is gone.
func TestAccTagKey_lifecycle(t *testing.T) {
	key := strings.ToLower(acctest.RandomWithPrefix("tf-acc-test"))
	var connectionID, tagKeyID string
	connection := fmt.Sprintf(`
resource "costnative_connection" "custom" {
  deletion_protection = false
  provider_key = "custom"
  name         = %q
}
`, key)
	config := func(attrs string) string {
		return connection + fmt.Sprintf(`
resource "costnative_tag_key" "test" {
  key = %q
%s}
`, key, attrs)
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: connection, Check: testAccKeepsID("costnative_connection.custom", &connectionID)},
			{Config: config(""), ExpectError: regexp.MustCompile(`Tag key not found`)},
			{
				PreConfig: func() {
					testAccSubmitCosts(t, connectionID, []costnative.CostEntry{{
						ChargePeriodStart: testAccCostDay(time.Now()).Format(time.DateOnly), ChargeCategory: "Usage", ServiceName: key,
						BilledCost: "0.00000001", BillingCurrency: "EUR", LineItemID: &key, Tags: &map[string]string{key: "yes"},
					}})
				},
				Config: config("  visibility    = \"hidden\"\n  is_restricted = true\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_tag_key.test", "visibility", "hidden"),
					resource.TestCheckResourceAttr("costnative_tag_key.test", "is_restricted", "true"),
					testAccKeepsID("costnative_tag_key.test", &tagKeyID),
				),
			},
			testAccImportPlansNothing("costnative_tag_key.test"),
			{
				Config: config("  visibility    = \"preferred\"\n  is_restricted = true\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_tag_key.test", plancheck.ResourceActionUpdate),
				}},
				Check: testAccKeepsID("costnative_tag_key.test", &tagKeyID),
			},
			{
				Config: connection,
				Check: func(*terraform.State) error {
					stored, err := testAccClient().GetTagKey(context.Background(), tagKeyID)
					if err != nil {
						return err
					}
					if stored.Visibility != costnative.TagKeyVisibilityShown || stored.IsRestricted {
						return fmt.Errorf("tag key after the destroy = %+v, want it normal and unrestricted", stored)
					}
					return nil
				},
			},
		},
	})
}
