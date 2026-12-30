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

var lookupTableExists = existsByGet((*costnative.Client).GetLookupTable)

// A table is created with dated entries and its filter as the JSON document the API returns, which
// an import reads back. The update renames it, says the same filter in CQL, which keeps
// the document, and leaves the entries out
// of the configuration, which keeps them on the table and out of state.
func TestAccLookupTable_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_lookup_table", lookupTableExists),
		Steps: []resource.TestStep{
			{
				Config: testAccLookupTableConfig(rName, rName, testAccLookupTableJSONFilter, testAccLookupTableEntries),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("costnative_lookup_table.test", "id"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "name", rName),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "columns.0.prefer_tag_key", "team"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "entries.#", "2"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "entries.1.start_date", "2026-11-01"),
					testAccCheckLookupTableEntries("costnative_lookup_table.test", 2),
					testAccRemember("costnative_lookup_table.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_lookup_table.test"),
			{
				Config: testAccLookupTableConfig(rName, rName+" renamed", fmt.Sprintf("%q", "costs.provider = 'aws'"), ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_lookup_table.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "name", rName+" renamed"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "filter", testAccAWSFilterDocument),
					resource.TestCheckNoResourceAttr("costnative_lookup_table.test", "entries.#"),
					testAccCheckLookupTableEntries("costnative_lookup_table.test", 2),
				),
			},
			{
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, lookupTableExists),
			},
		},
	})
}

// A tag-keyed table whose name and column name the API trims and whose default is empty plans no
// change after apply.
func TestAccLookupTable_paddedNamesAndAnEmptyDefault(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_lookup_table", lookupTableExists),
		Steps: []resource.TestStep{{
			Config: testAccWorkspaceFixture(rName) + fmt.Sprintf(`
resource "costnative_lookup_table" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = "  %s\n"
  key_field    = "tag"
  key_tag_key  = "environment"
  columns      = [{ name = " team ", default_value = "" }]
  entries      = [{ key = "prod", values = { " team " = "platform" } }]
}
`, rName),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("costnative_lookup_table.test", "key_tag_key", "environment"),
				resource.TestCheckResourceAttr("costnative_lookup_table.test", "columns.0.default_value", ""),
			),
		}},
	})
}

// Patterns are applied in their order and import as applied, one the API refuses fails the apply
// with its words, and leaving them out of the configuration clears them.
func TestAccLookupTable_patterns(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_lookup_table", lookupTableExists),
		Steps: []resource.TestStep{
			{
				Config: testAccLookupTableConfig(rName, rName, testAccLookupTableJSONFilter, testAccLookupTableEntries+`  patterns = [
    { pattern = "(?i)^amazon rds", values = { team = "data", cost_center = "CC-300" }, end_date = "2026-10-31" },
    { pattern = "^Amazon", values = { team = "platform", cost_center = "CC-100" } },
  ]
`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "patterns.#", "2"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "patterns.0.pattern", "(?i)^amazon rds"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "patterns.0.end_date", "2026-10-31"),
					resource.TestCheckResourceAttr("costnative_lookup_table.test", "patterns.1.values.team", "platform"),
				),
			},
			testAccImportPlansNothing("costnative_lookup_table.test"),
			{
				// No plan check holds an expression listed twice for the same days, so the API refuses it.
				Config: testAccLookupTableConfig(rName, rName, testAccLookupTableJSONFilter, testAccLookupTableEntries+`  patterns = [
    { pattern = "^Amazon", values = { team = "platform", cost_center = "CC-100" } },
    { pattern = "^Amazon", values = { team = "data", cost_center = "CC-300" } },
  ]
`),
				ExpectError: regexp.MustCompile(`listed\s+twice`),
			},
			{
				Config: testAccLookupTableConfig(rName, rName, testAccLookupTableJSONFilter, testAccLookupTableEntries),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_lookup_table.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckNoResourceAttr("costnative_lookup_table.test", "patterns.#"),
			},
		},
	})
}

// testAccCheckLookupTableEntries reads the table back through the API and wants that many entries,
// which state leaves out while the configuration does.
func testAccCheckLookupTableEntries(address string, want int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[address].Primary
		lookup, err := testAccClient().GetLookupTable(context.Background(), rs.ID)
		if err != nil {
			return err
		}
		if len(lookup.Entries) != want {
			return fmt.Errorf("lookup table %s holds %d entries, want %d", rs.ID, len(lookup.Entries), want)
		}
		return nil
	}
}

// testAccLookupTableJSONFilter is the CQL filter costs.provider = 'aws' as the JSON document the
// API stores it as.
const testAccLookupTableJSONFilter = `jsonencode([{ field = "provider", operator = "in", values = ["aws"] }])`

const testAccLookupTableEntries = `  entries = [
    { key = "Amazon EC2", values = { team = "platform", cost_center = "CC-100" }, end_date = "2026-10-31" },
    { key = "Amazon EC2", values = { team = "data", cost_center = "CC-300" }, start_date = "2026-11-01" },
  ]
`

// testAccLookupTableConfig takes the filter as an HCL expression, so a test can pass jsonencode.
func testAccLookupTableConfig(name, lookupName, filter, entries string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_lookup_table" "test" {
  workspace_id = costnative_workspace.fixture.id
  name         = %q
  key_field    = "serviceName"
  filter       = %s
  columns = [
    { name = "team", default_value = "unowned", prefer_tag_key = "team" },
    { name = "cost_center", default_value = "none" },
  ]
%s}
`, lookupName, filter, entries)
}
