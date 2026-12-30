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

var savedFilterExists = existsByGet((*costnative.Client).GetSavedFilter)

// testAccAWSFilterDocument is the JSON document the API stores the filter costs.provider = 'aws' as,
// which testAccCostReportJSONFilter encodes.
const testAccAWSFilterDocument = `[{"field":"provider","operator":"in","values":["aws"]}]`

// A saved filter round-trips through the real API. It is created with the filter as the JSON
// document the API stores, which an import reads back. The same filter as CQL then plans nothing, and a
// rename beside it leaves the document in the state. A filter changed outside Terraform reads back as the
// API's document and plans an update, which writes the configured CQL back, and an import of that one
// plans nothing either.
func TestAccSavedFilter_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_saved_filter", savedFilterExists),
		Steps: []resource.TestStep{
			{
				Config: testAccSavedFilterConfig(rName, rName, testAccCostReportJSONFilter),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_saved_filter.test", "id"),
					resource.TestCheckResourceAttr("costnative_saved_filter.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_saved_filter.test", "filter", testAccAWSFilterDocument),
					testAccRemember("costnative_saved_filter.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_saved_filter.test"),
			{Config: testAccSavedFilterConfig(rName, rName, `"costs.provider = 'aws'"`), PlanOnly: true},
			{
				Config: testAccSavedFilterConfig(rName, rName+" renamed", `"costs.provider = 'aws'"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_saved_filter.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_saved_filter.test", "filter", testAccAWSFilterDocument),
				),
			},
			{
				PreConfig: func() {
					gcp := "costs.provider = 'gcp'"
					if _, err := testAccClient().UpdateSavedFilter(context.Background(), created.id,
						costnative.UpdateSavedFilterRequest{Filter: &gcp}); err != nil {
						t.Fatalf("changing the filter outside Terraform: %v", err)
					}
				},
				Config: testAccSavedFilterConfig(rName, rName+" renamed", `"costs.provider = 'aws'"`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_saved_filter.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.test", "filter", "costs.provider = 'aws'"),
					func(*terraform.State) error {
						stored, err := testAccClient().GetSavedFilter(context.Background(), created.id)
						if err != nil {
							return err
						}
						if stored.Filter != testAccAWSFilterDocument {
							return fmt.Errorf("stored filter = %s, want the apply to have written %s back", stored.Filter,
								testAccAWSFilterDocument)
						}
						return nil
					},
				),
			},
			testAccImportPlansNothing("costnative_saved_filter.test"),
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, savedFilterExists),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_saved_filter",
				fmt.Sprintf("  name   = %q\n  filter = \"costs.provider = 'aws'\"\n", rName+" default")),
		},
	})
}

// A query longer than the API's server reads a request line only ever travels in a body: it applies
// once, plans nothing after and is replaced by a shorter one. It is tried on a saved filter because a
// dashboard's own filter takes neither an OR nor this many values.
func TestAccSavedFilter_longerThanARequestLine(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	// A clause takes at most 50 values and a filter at most 10 OR groups.
	groups := make([]string, 8)
	for g := range groups {
		services := make([]string, 50)
		for i := range services {
			services[i] = fmt.Sprintf("'Service number %04d'", g*len(services)+i)
		}
		groups[g] = "costs.service IN (" + strings.Join(services, ", ") + ")"
	}
	long := strings.Join(groups, " OR ")
	const short = "costs.provider = 'aws'"
	config := func(filter string) string { return testAccSavedFilterConfig(rName, rName, fmt.Sprintf("%q", filter)) }

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_saved_filter", savedFilterExists),
		Steps: []resource.TestStep{
			{
				Config: config(long),
				Check:  resource.TestCheckResourceAttr("costnative_saved_filter.test", "filter", long),
			},
			{Config: config(long), PlanOnly: true},
			{
				Config: config(short),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_saved_filter.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("costnative_saved_filter.test", "filter", short),
			},
		},
	})
}

// testAccSavedFilterConfig is the saved filter with filter as an HCL expression: a quoted CQL
// string or a jsonencode call.
func testAccSavedFilterConfig(name, filterName, filter string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_saved_filter" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  filter       = %s
}
`, filterName, filter)
}
