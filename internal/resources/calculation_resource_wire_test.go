package resources_test

import (
	"cmp"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// storedCalculationInputs is a create or update's inputs as the API stores them: each filter as its
// JSON document, no filter as none, and an unset measure as cost.
func storedCalculationInputs(sent any) []any {
	list, _ := sent.([]any)
	stored := make([]any, 0, len(list))
	for _, item := range list {
		input, _ := item.(map[string]any)
		measure := input["measure"]
		if measure == nil {
			measure = "cost"
		}
		var filter any
		if f, ok := input["filter"]; ok && f != nil {
			filter = storedFilter(savedFilterDocuments, f)
		}
		stored = append(stored, map[string]any{"letter": input["letter"], "filter": filter, "measure": measure})
	}
	return stored
}

// trimmedOrNil is a text the API trims, a blank one stored as none.
func trimmedOrNil(sent any) any {
	text, _ := sent.(string)
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return strings.TrimSpace(text)
}

// calculationFake serves /v1/calculations with the CalculationResponse shape, trimming the name,
// description and formula and storing each input's filter as its JSON document as the API does,
// and the translate operation.
func calculationFake(api *fakeapi.Server) {
	api.Collection("/v1/calculations", fakeapi.Collection{
		IDPrefix:  "clc_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"workspaceId": body["workspaceId"],
				"name":        trimmedOrNil(body["name"]),
				"description": trimmedOrNil(body["description"]),
				"inputs":      storedCalculationInputs(body["inputs"]),
				"formula":     trimmedOrNil(body["formula"]),
				"display":     cmp.Or(body["display"], any("number")),
				"scale":       cmp.Or(body["scale"], any(1)),
				"createdAt":   "2026-12-19T09:30:00Z",
			}
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			if inputs, sent := body["inputs"]; sent {
				obj["inputs"] = storedCalculationInputs(inputs)
			}
			for _, text := range []string{"name", "description", "formula"} {
				obj[text] = trimmedOrNil(obj[text])
			}
		},
	})
	translatedFilters(api, savedFilterTranslations)
}

const calculationInputsConfig = `  inputs = [
    { letter = "A", measure = "usage", filter = "costs.provider = 'aws' AND costs.service = 'Amazon EC2'" },
    { letter = "B" },
  ]
`

func calculationConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_calculation" "c" {
  workspace_id = %q
  name         = %q
  formula      = " A / B "
%s%s}
`, testWorkspace, name, calculationInputsConfig, extra)
}

func calculationOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/calculations")
	if len(ids) != 1 {
		t.Fatalf("calculations = %v, want one", ids)
	}
	return ids[0]
}

func TestCalculationLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	calculationFake(api)

	const name = "costnative_calculation.c"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// The API trims the formula and stores input A's CQL as its JSON document; both mean
				// what is configured, so state keeps them and the refresh plan stays empty.
				Config: calculationConfig(api, "EC2 hours per dollar", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^clc_.{22}$`)),
					resource.TestCheckResourceAttr(name, "formula", " A / B "),
					resource.TestCheckResourceAttr(name, "inputs.0.filter", savedFilterQuery),
					resource.TestCheckResourceAttr(name, "inputs.0.measure", "usage"),
					resource.TestCheckNoResourceAttr(name, "inputs.1.measure"),
					resource.TestCheckNoResourceAttr(name, "inputs.1.filter"),
					resource.TestCheckResourceAttr(name, "display", "number"),
					resource.TestCheckResourceAttr(name, "scale", "1"),
					resource.TestCheckNoResourceAttr(name, "description"),
					resource.TestCheckResourceAttr(name, "created_at", "2026-12-19T09:30:00Z"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/calculations")
						if create.Body["workspaceId"] != testWorkspace || create.Body["name"] != "EC2 hours per dollar" ||
							create.Body["formula"] != " A / B " || create.Body["display"] != "number" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						if _, sent := create.Body["description"]; sent {
							return fmt.Errorf("create sent an unset description: %s", create.Raw)
						}
						inputs, _ := create.Body["inputs"].([]any)
						want := `[map[filter:` + savedFilterQuery + ` letter:A measure:usage] map[letter:B]]`
						if fmt.Sprint(inputs) != want {
							return fmt.Errorf("create inputs = %v, want %s", inputs, want)
						}
						stored, _ := api.Get("/v1/calculations", calculationOnlyID(t, api))
						if stored["formula"] != "A / B" {
							return fmt.Errorf("stored formula = %v", stored["formula"])
						}
						return nil
					},
				),
			},
			{
				// A new name, a description and a scale send only those.
				Config: calculationConfig(api, "EC2 hours per million dollars",
					"  description = \"Usage over cost\"\n  scale       = 1000000\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "description", "Usage over cost"),
					resource.TestCheckResourceAttr(name, "scale", "1000000"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/calculations/"+calculationOnlyID(t, api))
						if update.Body["name"] != "EC2 hours per million dollars" ||
							update.Body["description"] != "Usage over cost" || update.Body["scale"] != float64(1_000_000) {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						for _, unchanged := range []string{"inputs", "formula", "display"} {
							if _, sent := update.Body[unchanged]; sent {
								return fmt.Errorf("update sent unchanged %s: %s", unchanged, update.Raw)
							}
						}
						return nil
					},
				),
			},
			{
				// Removing the description sends null, which clears it, and changing an input sends them all.
				Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_calculation" "c" {
  workspace_id = %q
  name         = "EC2 share of cost"
  formula      = "A / B"
  display      = "percent"
  inputs = [
    { letter = "A", filter = "costs.provider = 'aws' AND costs.service = 'Amazon EC2'" },
    { letter = "B" },
  ]
}
`, testWorkspace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "description"),
					resource.TestCheckResourceAttr(name, "display", "percent"),
					resource.TestCheckResourceAttr(name, "scale", "1"),
					resource.TestCheckNoResourceAttr(name, "inputs.0.measure"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/calculations/"+calculationOnlyID(t, api))
						if cleared, sent := update.Body["description"]; !sent || cleared != nil || update.Body["display"] != "percent" ||
							update.Body["scale"] != float64(1) {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						inputs, _ := update.Body["inputs"].([]any)
						if len(inputs) != 2 {
							return fmt.Errorf("update inputs = %v, want both", inputs)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"inputs.0.filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["inputs.0.filter"]; got != savedFilterStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/calculations"); len(ids) != 0 {
				return fmt.Errorf("calculations left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestCalculationImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	calculationFake(api)
	const id = "clc_0000000000000000000099"
	api.PutIn("/v1/calculations", testWorkspace, id, map[string]any{
		"workspaceId": testWorkspace, "name": "Cache hit rate", "description": nil, "formula": "A / B", "display": "percent",
		"scale": 1, "createdAt": "2026-12-19T09:30:00Z",
		"inputs": []any{
			map[string]any{"letter": "A", "filter": nil, "measure": "usage"},
			map[string]any{"letter": "B", "filter": nil, "measure": "cost"},
		},
	})
	config := api.ProviderBlock() + `
resource "costnative_calculation" "c" {
  name    = "Cache hit rate"
  formula = "A / B"
  display = "percent"
  inputs  = [{ letter = "A", measure = "usage" }, { letter = "B" }]
}
`
	testImport(t, imported{address: "costnative_calculation.c", config: config, id: id})
	testImportRefused(t, "costnative_calculation.c", config, testWorkspace+":"+id, "clc_...")
}

func TestCalculationRemovedArgumentsAreReset(t *testing.T) {
	t.Parallel()
	inputs := func(first string) string {
		return "  formula = \"A / B\"\n  inputs  = [{ letter = \"A\"" + first + " }, { letter = \"B\" }]\n"
	}
	firstInput := func(field string) func(map[string]any) any {
		return func(obj map[string]any) any {
			list, _ := obj["inputs"].([]any)
			input, _ := list[0].(map[string]any)
			return input[field]
		}
	}
	member := func(field string) func(map[string]any) any { return func(obj map[string]any) any { return obj[field] } }
	for name, tc := range map[string]struct {
		with   string
		stored func(map[string]any) any
		reset  any
	}{
		"description":    {inputs("") + "  description = \"Usage over cost\"\n", member("description"), nil},
		"display":        {inputs("") + "  display = \"percent\"\n", member("display"), "number"},
		"scale":          {inputs("") + "  scale = 1000\n", member("scale"), float64(1)},
		"inputs.measure": {inputs(", measure = \"usage\""), firstInput("measure"), "cost"},
		"inputs.filter":  {inputs(fmt.Sprintf(", filter = %q", savedFilterQuery)), firstInput("filter"), nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			calculationFake(api)
			config := func(body string) string {
				return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_calculation" "c" {
  workspace_id = %q
  name         = "Cost per call"
%s}
`, testWorkspace, body)
			}
			testRemoval(t, removal{
				with: config(tc.with), without: config(inputs("")),
				reset: func(*terraform.State) error {
					obj, _ := api.Get("/v1/calculations", calculationOnlyID(t, api))
					if got := tc.stored(obj); got != tc.reset {
						return fmt.Errorf("%s = %v, want %v", name, got, tc.reset)
					}
					return nil
				},
			})
		})
	}
}

func TestCalculationDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	calculationFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: calculationConfig(api, "EC2", "")},
			{
				PreConfig:          func() { api.Remove("/v1/calculations", calculationOnlyID(t, api)) },
				Config:             calculationConfig(api, "EC2", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestCalculationUpdateFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	calculationFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: calculationConfig(api, "EC2", "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/calculations/"+calculationOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "Calculation.NameTaken", "Another calculation is named EC2 renamed"))
				},
				Config:      calculationConfig(api, "EC2 renamed", ""),
				ExpectError: regexp.MustCompile(`Failed to update calculation(.|\n)*Another\s+calculation\s+is\s+named\s+EC2\s+renamed`),
			},
		},
	})
}

// What the API refuses and an attribute validator cannot see is refused at plan, before any request.
func TestCalculationRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, body string
		want       *regexp.Regexp
	}{
		{"inputs out of letter order", `  formula = "A / B"
  inputs  = [{ letter = "B" }, { letter = "A" }]
`, regexp.MustCompile(`Input A follows input B`)},
		{"a letter twice", `  formula = "A / A"
  inputs  = [{ letter = "A" }, { letter = "A" }]
`, regexp.MustCompile(`Input A follows input A`)},
		{"a percentage scaled", `  formula   = "A / B"
  display   = "percent"
  scale = 1000
  inputs    = [{ letter = "A" }, { letter = "B" }]
`, regexp.MustCompile(`A percentage reads per 1`)},
		{"a fifth input", `  formula = "A + B + C + D"
  inputs  = [{ letter = "A" }, { letter = "B" }, { letter = "C" }, { letter = "D" }, { letter = "D" }]
`, regexp.MustCompile(`(?s)inputs.*list must contain at least 1 elements and at most 4`)},
		{"a letter past D", `  formula = "E"
  inputs  = [{ letter = "E" }]
`, regexp.MustCompile(`(?s)must be\s+A,\s+B,\s+C\s+or\s+D`)},
		{"a blank input filter", `  formula = "A"
  inputs  = [{ letter = "A", filter = "  " }]
`, regexp.MustCompile(`filter is blank`)},
		{"a scale the API does not read", `  formula   = "A"
  scale = 10
  inputs    = [{ letter = "A" }]
`, regexp.MustCompile(`(?s)scale.*value must be one of`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			calculationFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_calculation" "c" {
  workspace_id = %q
  name         = "Refused"
%s}
`, testWorkspace, tc.body),
					PlanOnly:    true,
					ExpectError: tc.want,
				}},
			})
			if requests := api.Requests(http.MethodPost, "/v1/calculations"); len(requests) != 0 {
				t.Fatalf("a refused configuration sent %d creates", len(requests))
			}
		})
	}
}

// A name and description keep the spaces inside them, which the API keeps too, and an input filter
// written as a JSON document the API stores spelled otherwise keeps its configured spelling: the
// refresh plan stays empty.
func TestCalculationKeepsInnerSpacesAndAnEqualJSONFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	calculationFake(api)

	const name = "costnative_calculation.c"
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_calculation" "c" {
  workspace_id = %q
  name         = "EC2  hours   per dollar"
  description  = " Usage  over  cost "
  formula      = "A"
  inputs       = [{ letter = "A", filter = %q }]
}
`, testWorkspace, savedFilterLowerCase)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "EC2  hours   per dollar"),
					resource.TestCheckResourceAttr(name, "description", " Usage  over  cost "),
					resource.TestCheckResourceAttr(name, "inputs.0.filter", savedFilterLowerCase),
					func(*terraform.State) error {
						stored, _ := api.Get("/v1/calculations", calculationOnlyID(t, api))
						if stored["name"] != "EC2  hours   per dollar" || stored["description"] != "Usage  over  cost" {
							return fmt.Errorf("stored name and description = %q, %q", stored["name"], stored["description"])
						}
						inputs, _ := stored["inputs"].([]any)
						if input, _ := inputs[0].(map[string]any); input["filter"] != savedFilterEC2Stored {
							return fmt.Errorf("stored filter = %v, want %s", input["filter"], savedFilterEC2Stored)
						}
						return nil
					},
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}
