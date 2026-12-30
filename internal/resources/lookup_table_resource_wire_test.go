package resources_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	lookupTableAWSQuery  = "costs.provider = 'aws'"
	lookupTableAWSStored = `[{"field":"Provider","operator":"In","values":["aws"]}]`
)

// lookupTableStored makes obj what the API stores of it: the name and the column names trimmed, the
// CQL filter as its JSON document, and no list as an empty one.
func lookupTableStored(obj map[string]any) {
	obj["name"] = trimmed(obj["name"])
	columns := []any{}
	for _, c := range obj["columns"].([]any) {
		column := maps.Clone(c.(map[string]any))
		column["name"] = trimmed(column["name"])
		columns = append(columns, column)
	}
	obj["columns"] = columns
	obj["filter"] = storedFilter(lookupTableFilterDocuments, obj["filter"])
	for _, list := range []string{"entries", "patterns"} {
		if obj[list] == nil {
			obj[list] = []any{}
		}
	}
	obj["entryCount"] = len(obj["entries"].([]any))
}

// lookupTableFake serves /v1/lookup-tables with the LookupTableResponse shape and
// the translate operation the provider uses to tell whether a configured CQL filter means the
// stored JSON.
func lookupTableFake(api *fakeapi.Server) {
	api.Collection("/v1/lookup-tables", fakeapi.Collection{
		IDPrefix:  "alk_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := maps.Clone(body)
			obj["createdAt"] = "2026-12-10T12:00:00Z"
			lookupTableStored(obj)
			return obj
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			lookupTableStored(obj)
		},
	})
	translatedFilters(api, lookupTableFilterDocuments)
}

// lookupTableFilterDocuments is how the API stores the filter the lookup tests configure.
var lookupTableFilterDocuments = map[string]string{lookupTableAWSQuery: lookupTableAWSStored}

const lookupTableDatedEntries = `  entries = [
    { key = "Amazon EC2", values = { team = "platform", cost_center = "CC-100" }, end_date = "2026-10-31" },
    { key = "Amazon EC2", values = { team = "data", cost_center = "CC-300" }, start_date = "2026-11-01" },
  ]
`

const lookupTablePatterns = `  patterns = [
    { pattern = "(?i)^amazon rds", values = { team = "data", cost_center = "CC-300" }, end_date = "2026-10-31" },
    { pattern = "^Amazon", values = { team = "platform", cost_center = "CC-100" } },
  ]
`

func lookupTableConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = %q
  key_field    = "serviceName"
  filter       = %q
  columns = [
    { name = "team", default_value = "unowned", prefer_tag_key = "team" },
    { name = "cost_center", default_value = "none" },
  ]
%s}
`, testWorkspace, name, lookupTableAWSQuery, extra)
}

func lookupTableOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/lookup-tables")
	if len(ids) != 1 {
		t.Fatalf("lookup tables = %v, want one", ids)
	}
	return ids[0]
}

func TestLookupTableLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)
	const r = "costnative_lookup_table.l"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// The API answers with the filter's JSON document; the configured CQL means the same, so
				// state keeps it and the refresh plan the step runs after apply stays empty.
				Config: lookupTableConfig(api, "Owners", lookupTableDatedEntries),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(r, "id", regexp.MustCompile(`^alk_.{22}$`)),
					resource.TestCheckResourceAttr(r, "filter", lookupTableAWSQuery),
					resource.TestCheckResourceAttr(r, "columns.0.prefer_tag_key", "team"),
					resource.TestCheckNoResourceAttr(r, "columns.1.prefer_tag_key"),
					resource.TestCheckResourceAttr(r, "entries.#", "2"),
					resource.TestCheckResourceAttr(r, "entries.0.end_date", "2026-10-31"),
					resource.TestCheckNoResourceAttr(r, "entries.0.start_date"),
					resource.TestCheckResourceAttr(r, "entries.1.values.team", "data"),
					resource.TestCheckResourceAttr(r, "created_at", "2026-12-10T12:00:00Z"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/lookup-tables")
						if create.Body["workspaceId"] != testWorkspace || create.Body["name"] != "Owners" ||
							create.Body["keyField"] != "serviceName" || create.Body["filter"] != lookupTableAWSQuery {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						if _, sent := create.Body["keyTagKey"]; sent {
							return fmt.Errorf("create sent an unset keyTagKey: %s", create.Raw)
						}
						var body struct {
							Columns []map[string]any `json:"columns"`
							Entries []map[string]any `json:"entries"`
						}
						if err := json.Unmarshal(create.Raw, &body); err != nil {
							return err
						}
						if len(body.Columns) != 2 || body.Columns[0]["preferTagKey"] != "team" || body.Columns[1]["preferTagKey"] != nil {
							return fmt.Errorf("create columns = %v", body.Columns)
						}
						if len(body.Entries) != 2 || fmt.Sprint(body.Entries[0]["values"]) != "map[cost_center:CC-100 team:platform]" ||
							body.Entries[0]["endDate"] != "2026-10-31" || body.Entries[1]["startDate"] != "2026-11-01" {
							return fmt.Errorf("create entries = %v", body.Entries)
						}
						return nil
					},
				),
			},
			{
				// Leaving the entries out of the configuration leaves them out of the update, which keeps them.
				Config: lookupTableConfig(api, "Service owners", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "name", "Service owners"),
					resource.TestCheckNoResourceAttr(r, "entries.#"),
					func(*terraform.State) error {
						stored, _ := api.Get("/v1/lookup-tables", lookupTableOnlyID(t, api))
						if stored["entryCount"] != 2 {
							return fmt.Errorf("stored %v, want its two entries kept", stored)
						}
						return lastUpdate(t, api, "/v1/lookup-tables", map[string]any{"name": "Service owners"})(nil)
					},
				),
			},
			{
				// Entries changed outside Terraform stay out of a plan that does not manage them.
				PreConfig: func() {
					api.Update("/v1/lookup-tables", lookupTableOnlyID(t, api), func(obj map[string]any) {
						obj["entries"] = []any{map[string]any{"key": "Amazon S3", "values": map[string]any{"team": "data", "cost_center": "CC-300"}}}
						obj["entryCount"] = 1
					})
				},
				Config:             lookupTableConfig(api, "Service owners", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
			{
				// An empty list removes every entry.
				Config: lookupTableConfig(api, "Service owners", "  entries = []\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "entries.#", "0"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/lookup-tables/"+lookupTableOnlyID(t, api))
						if entries, ok := update.Body["entries"].([]any); !ok || len(entries) != 0 {
							return fmt.Errorf("update entries = %s", update.Raw)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["filter"]; got != lookupTableAWSStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/lookup-tables"); len(ids) != 0 {
				return fmt.Errorf("lookup tables left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Managed entries changed outside Terraform show as a change to put back.
func TestLookupTableManagedEntriesChangedOutsideTerraformArePlannedBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: lookupTableConfig(api, "Owners", lookupTableDatedEntries)},
			{
				PreConfig: func() {
					api.Update("/v1/lookup-tables", lookupTableOnlyID(t, api), func(obj map[string]any) {
						obj["entries"] = []any{map[string]any{"key": "Amazon S3", "values": map[string]any{"team": "data", "cost_center": "CC-300"}}}
						obj["entryCount"] = 1
					})
				},
				Config: lookupTableConfig(api, "Owners", lookupTableDatedEntries),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_lookup_table.l", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.TestCheckResourceAttr("costnative_lookup_table.l", "entries.0.key", "Amazon EC2"),
			},
		},
	})
}

// A name and a column name the API trims, and an empty default value it keeps, plan no change
// after apply.
func TestLookupTablePaddedNamesAndAnEmptyDefaultPlanNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "  Owners\n"
  key_field    = "tag"
  key_tag_key  = "environment"
  columns      = [{ name = " team ", default_value = "" }]
  entries      = [{ key = "prod", values = { " team " = "platform" } }]
}
`, testWorkspace),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("costnative_lookup_table.l", "name", "  Owners\n"),
				resource.TestCheckResourceAttr("costnative_lookup_table.l", "columns.0.name", " team "),
				resource.TestCheckResourceAttr("costnative_lookup_table.l", "columns.0.default_value", ""),
				resource.TestCheckResourceAttr("costnative_lookup_table.l", "entries.0.values. team ", "platform"),
			),
		}},
	})
	sent := api.Requests(http.MethodPost, "/v1/lookup-tables")
	if len(sent) != 1 {
		t.Fatalf("sent %d creates, want one", len(sent))
	}
	if column := sent[0].Body["columns"].([]any)[0].(map[string]any); column["defaultValue"] != "" {
		t.Fatalf("defaultValue = %v, want the empty value configured", column["defaultValue"])
	}
	// The API stores the column's name trimmed and takes a value only under that name.
	if values := sent[0].Body["entries"].([]any)[0].(map[string]any)["values"]; fmt.Sprint(values) != "map[team:platform]" {
		t.Fatalf("values = %v, want them under the trimmed column name", values)
	}
}

// A tag key on a table not keyed on a tag, a tag table without its key, and an empty preferred
// tag key are refused at plan, as the API refuses them at apply.
func TestLookupTableRefusesTagKeysTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)

	config := func(keyed, preferred string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
%s
  columns      = [{ name = "team", default_value = "unowned"%s }]
}
`, testWorkspace, keyed, preferred)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      config("  key_field = \"serviceName\"\n  key_tag_key = \"environment\"", ""),
				ExpectError: regexp.MustCompile(`key_tag_key`),
			},
			{
				Config:      config("  key_field = \"tag\"", ""),
				ExpectError: regexp.MustCompile(`key_tag_key`),
			},
			{
				Config:      config("  key_field = \"tag\"\n  key_tag_key = \" \"", ""),
				ExpectError: regexp.MustCompile(`key_tag_key`),
			},
			{
				Config:      config("  key_field = \"serviceName\"", ", prefer_tag_key = \"\""),
				ExpectError: regexp.MustCompile(`prefer_tag_key`),
			},
		},
	})
	if n := len(api.Requests(http.MethodPost, "/v1/lookup-tables")); n != 0 {
		t.Fatalf("sent %d creates for a configuration the provider refuses", n)
	}
}

// The key field, the filter and the dates are checked before any request.
func TestLookupTableRefusesAnUnknownKeyFieldABlankFilterAndAMalformedDate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
  key_field    = "ResourceName"
  columns      = [{ name = "team", default_value = "unowned" }]
}
`, testWorkspace),
				ExpectError: regexp.MustCompile(`key_field`),
			},
			{
				Config:      lookupTableConfig(api, "Owners", "  entries = [{ key = \"Amazon EC2\", values = { team = \"a\", cost_center = \"b\" }, start_date = \"01.11.2026\" }]\n"),
				ExpectError: regexp.MustCompile(`must be a date as YYYY-MM-DD`),
			},
			{
				Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
  key_field    = "serviceName"
  columns      = [{ name = "team", default_value = "unowned" }]
  filter       = " "
}
`, testWorkspace),
				ExpectError: regexp.MustCompile(`must name at least one clause`),
			},
		},
	})
	if n := len(api.Requests(http.MethodPost, "/v1/lookup-tables")); n != 0 {
		t.Fatalf("sent %d creates for a configuration the provider refuses", n)
	}
}

// Patterns are sent and read in their order with their dates, and plan nothing once applied; a
// table's patterns changed outside Terraform are planned back; and leaving them out of the
// configuration clears them, whether Terraform or another writer set them.
func TestLookupTablePatternsAreOrderedAndAlwaysManaged(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)
	const r = "costnative_lookup_table.l"
	update := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(r, plancheck.ResourceActionUpdate)}}
	setOutside := func() {
		api.Update("/v1/lookup-tables", lookupTableOnlyID(t, api), func(obj map[string]any) {
			obj["patterns"] = []any{map[string]any{"pattern": "S3$", "values": map[string]any{"team": "data", "cost_center": "CC-300"}}}
		})
	}
	clears := lastUpdate(t, api, "/v1/lookup-tables", map[string]any{"patterns": []any{}})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: lookupTableConfig(api, "Owners", "  entries = []\n"+lookupTablePatterns),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "patterns.#", "2"),
					resource.TestCheckResourceAttr(r, "patterns.0.pattern", "(?i)^amazon rds"),
					resource.TestCheckResourceAttr(r, "patterns.0.end_date", "2026-10-31"),
					resource.TestCheckNoResourceAttr(r, "patterns.0.start_date"),
					resource.TestCheckResourceAttr(r, "patterns.1.values.cost_center", "CC-100"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/lookup-tables")
						patterns, _ := create.Body["patterns"].([]any)
						if len(patterns) != 2 || patterns[0].(map[string]any)["pattern"] != "(?i)^amazon rds" ||
							patterns[0].(map[string]any)["endDate"] != "2026-10-31" || patterns[1].(map[string]any)["pattern"] != "^Amazon" {
							return fmt.Errorf("create patterns = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      r,
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"filter"},
			},
			{
				PreConfig:        setOutside,
				Config:           lookupTableConfig(api, "Owners", lookupTablePatterns),
				ConfigPlanChecks: update,
				Check:            resource.TestCheckResourceAttr(r, "patterns.0.pattern", "(?i)^amazon rds"),
			},
			{
				Config:           lookupTableConfig(api, "Owners", ""),
				ConfigPlanChecks: update,
				Check:            resource.ComposeAggregateTestCheckFunc(resource.TestCheckNoResourceAttr(r, "patterns.#"), clears),
			},
			{
				PreConfig:        setOutside,
				Config:           lookupTableConfig(api, "Owners", ""),
				ConfigPlanChecks: update,
				Check:            resource.ComposeAggregateTestCheckFunc(resource.TestCheckNoResourceAttr(r, "patterns.#"), clears),
			},
			{
				// An empty list is the same table as none, kept as written.
				Config: lookupTableConfig(api, "Owners", "  patterns = []\n"),
				Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(r, "patterns.#", "0"),
					lastUpdate(t, api, "/v1/lookup-tables", map[string]any{"patterns": []any{}})),
			},
		},
	})
}

// An expression Go's regexp refuses, an empty one and one past the API's length are refused at
// plan; one only the API refuses fails the apply with the API's words, which name its position.
func TestLookupTableRefusesPatternsThatDoNotCompile(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	translatedFilters(api, lookupTableFilterDocuments)
	api.Handle("POST /v1/lookup-tables", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusBadRequest, "validation_error", "Pattern 1 '^refused': the store refused it")
	})
	config := func(pattern string) string {
		return lookupTableConfig(api, "Owners", fmt.Sprintf("  patterns = [{ pattern = %q, values = { team = \"data\", cost_center = \"CC-300\" } }]\n", pattern))
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config("(?<=a)b"), PlanOnly: true, ExpectError: regexp.MustCompile(`Invalid regular expression`)},
			{Config: config("a{2000}"), PlanOnly: true, ExpectError: regexp.MustCompile(`Invalid regular expression`)},
			{Config: config(""), PlanOnly: true, ExpectError: regexp.MustCompile(`1 to 256\s+characters`)},
			{Config: config(strings.Repeat("a", 257)), PlanOnly: true, ExpectError: regexp.MustCompile(`1 to 256\s+characters`)},
			{Config: config("^refused"), ExpectError: regexp.MustCompile(`Pattern 1 '\^refused'`)},
		},
	})
}

// A value is held by its column's name. A column added in front of the others sends every entry and pattern
// beside it, each with a value for the new column, and columns that trade places send none.
func TestLookupTableValuesFollowTheirColumn(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)
	const r = "costnative_lookup_table.l"
	config := func(columns, values string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
  key_field    = "subAccount"
  columns      = [%s]
  entries      = [{ key = "123456789012", values = { %[3]s } }]
  patterns     = [{ pattern = "^1", values = { %[3]s } }]
}
`, testWorkspace, columns, values)
	}
	const team, costCenter = `{ name = "team", default_value = "unowned" }`, `{ name = "cost_center", default_value = "none" }`
	column := func(name, value string) map[string]any { return map[string]any{"name": name, "defaultValue": value} }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config(team, `team = "platform"`)},
			{
				Config:           config(costCenter+", "+team, `team = "platform", cost_center = "CC-100"`),
				ConfigPlanChecks: updatesInPlace(r),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(r, "entries.0.values.team", "platform"),
					resource.TestCheckResourceAttr(r, "entries.0.values.cost_center", "CC-100"),
					lastUpdate(t, api, "/v1/lookup-tables", map[string]any{
						"columns":  []any{column("cost_center", "none"), column("team", "unowned")},
						"entries":  []any{map[string]any{"key": "123456789012", "values": map[string]any{"cost_center": "CC-100", "team": "platform"}}},
						"patterns": []any{map[string]any{"pattern": "^1", "values": map[string]any{"cost_center": "CC-100", "team": "platform"}}},
					}),
				),
			},
			{
				// The columns trade places while every value is written as it was.
				Config:           config(team+", "+costCenter, `team = "platform", cost_center = "CC-100"`),
				ConfigPlanChecks: updatesInPlace(r),
				Check: lastUpdate(t, api, "/v1/lookup-tables", map[string]any{
					"columns": []any{column("team", "unowned"), column("cost_center", "none")},
				}),
			},
		},
	})
}

// Values that leave a column out, name one the table lacks or are empty are refused before any request,
// with the row they are in.
func TestLookupTableRefusesValuesThatDoNotMatchTheColumns(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ rows, want string }{
		"a column left out": {
			`entries = [{ key = "Amazon EC2", values = { team = "data", cost_center = "CC-300" } }, { key = "Amazon S3", values = { team = "data" } }]`,
			`it has no value for the column "cost_center"`,
		},
		"a column the table lacks": {
			`entries = [{ key = "Amazon EC2", values = { team = "data", cost_center = "CC-300", owner = "ada" } }]`,
			`the table has no column "owner"`,
		},
		"a pattern's column in another case": {
			`patterns = [{ pattern = "S3$", values = { Team = "data", cost_center = "CC-300" } }]`,
			`it has no value for the column "team", the table has no column "Team"`,
		},
		"an empty value": {
			`entries = [{ key = "Amazon EC2", values = { team = "", cost_center = "CC-300" } }]`,
			`1 to 256 characters`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			lookupTableFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: lookupTableConfig(api, "Owners", "  "+tc.rows+"\n"), PlanOnly: true, ExpectError: regexp.MustCompile(prose(tc.want)),
				}},
			})
			if n := len(api.Requests(http.MethodPost, "/v1/lookup-tables")); n != 0 {
				t.Fatalf("sent %d creates for a configuration the provider refuses", n)
			}
		})
	}
}

// Removing an optional argument resets it: the table then applies to every row, or prefers no tag.
func TestLookupTableRemovedArgumentsAreReset(t *testing.T) {
	t.Parallel()
	config := func(api *fakeapi.Server, filter, preferred string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
  key_field    = "serviceName"
  columns      = [{ name = "team", default_value = "unowned"%s }]
%s}
`, testWorkspace, preferred, filter)
	}
	for name, tc := range map[string]struct {
		filter, preferred string
		sent              map[string]any
	}{
		"filter": {filter: fmt.Sprintf("  filter = %q\n", lookupTableAWSQuery), sent: map[string]any{"filter": nil}},
		"prefer_tag_key": {
			preferred: `, prefer_tag_key = "team"`,
			sent:      map[string]any{"columns": []any{map[string]any{"name": "team", "defaultValue": "unowned"}}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			lookupTableFake(api)
			testRemoval(t, removal{
				with:    config(api, tc.filter, tc.preferred),
				without: config(api, "", ""),
				reset:   lastUpdate(t, api, "/v1/lookup-tables", tc.sent),
			})
		})
	}
}

// A table keyed on a tag drops its tag key with the field.
func TestLookupTableLeavingTheTagFieldDropsTheTagKey(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)
	config := func(keyed string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
%s
  columns      = [{ name = "team", default_value = "unowned" }]
}
`, testWorkspace, keyed)
	}
	testRemoval(t, removal{
		with:    config("  key_field = \"tag\"\n  key_tag_key = \"environment\""),
		without: config("  key_field = \"region\""),
		reset:   lastUpdate(t, api, "/v1/lookup-tables", map[string]any{"keyField": "region", "keyTagKey": nil}),
	})
}

func TestLookupTableImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	lookupTableFake(api)
	const id = "alk_0000000000000000000009"
	api.PutIn("/v1/lookup-tables", testWorkspace, id, map[string]any{
		"name": "Owners", "keyField": "serviceName", "createdAt": "2026-12-10T12:00:00Z",
		"columns": []any{map[string]any{"name": "team", "defaultValue": "unowned"}},
		"entries": []any{map[string]any{"key": "Amazon EC2", "values": map[string]any{"team": "platform"}, "endDate": "2026-10-31"}}, "patterns": []any{},
	})
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Owners"
  key_field    = "serviceName"
  columns      = [{ name = "team", default_value = "unowned" }]
  entries      = [{ key = "Amazon EC2", values = { team = "platform" }, end_date = "2026-10-31" }]
}
`, testWorkspace)
	testImport(t, imported{address: "costnative_lookup_table.l", config: config, id: id})
	testImportRefused(t, "costnative_lookup_table.l", config, testWorkspace+":"+id, "alk_...")
}
