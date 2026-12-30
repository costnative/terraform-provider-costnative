package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	allocationRuleSegment = "seg_0000000000000000000042"

	allocationRuleEC2Query  = "costs.service = 'AmazonEC2' AND costs.region = 'eu-central-1'"
	allocationRuleEC2Stored = `[{"field":"ServiceName","operator":"In","values":["AmazonEC2"]},` +
		`{"field":"Region","operator":"In","values":["eu-central-1"]}]`
	allocationRuleRDSQuery  = "costs.service = 'AmazonRDS' AND costs.region = 'eu-central-1'"
	allocationRuleRDSStored = `[{"field":"ServiceName","operator":"In","values":["AmazonRDS"]},` +
		`{"field":"Region","operator":"In","values":["eu-central-1"]}]`
	// It reads as a filter, and no rule takes it.
	allocationRuleVirtualTagQuery  = "virtual_tags->>'team' = 'checkout'"
	allocationRuleVirtualTagStored = `[{"field":"VirtualTag","key":"team","operator":"In","values":["checkout"]}]`
)

// allocationRuleStoredFilters is how the API stores a rule filter sent as CQL: as its JSON document.
// A filter sent as JSON is stored re-serialised, which here means in sorted key order.
var allocationRuleStoredFilters = map[string]string{
	allocationRuleEC2Query: allocationRuleEC2Stored,
	allocationRuleRDSQuery: allocationRuleRDSStored,

	allocationRuleVirtualTagQuery: allocationRuleVirtualTagStored,
}

// allocationRuleFake serves /v1/allocation-rules with the AllocationRuleResponse shape, resolving the
// segment's name and cost center and storing a CQL filter as its JSON document as the API does, and the
// translate operation the provider uses to tell whether a configured CQL filter means the stored JSON.
func allocationRuleFake(api *fakeapi.Server) {
	api.Collection("/v1/allocation-rules", fakeapi.Collection{
		IDPrefix:  "alr_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := maps.Clone(body)
			obj["name"] = trimmed(body["name"])
			obj["filter"] = storedFilter(allocationRuleStoredFilters, body["filter"])
			obj["costKind"], obj["segmentName"], obj["costCenter"] = "direct", "Platform", "CC-100"
			obj["createdAt"] = "2026-10-03T12:00:00Z"
			return obj
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			obj["name"] = trimmed(obj["name"])
			obj["filter"] = storedFilter(allocationRuleStoredFilters, obj["filter"])
		},
	})
	translatedFilters(api, allocationRuleStoredFilters)
}

func allocationRuleConfig(api *fakeapi.Server, filter, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_allocation_rule" "r" {
  workspace_id = %q
  name         = "Checkout compute"
  filter       = %q
  segment_id   = %q
%s}
`, testWorkspace, filter, allocationRuleSegment, extra)
}

func allocationRuleOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/allocation-rules")
	if len(ids) != 1 {
		t.Fatalf("allocation rules = %v, want one", ids)
	}
	return ids[0]
}

func TestAllocationRuleLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// The API answers with the filter's JSON document; the configured CQL means the same, so
				// state keeps it and the refresh plan the step runs after apply stays empty.
				Config: allocationRuleConfig(api, allocationRuleEC2Query, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "filter", allocationRuleEC2Query),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "priority", "100"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "is_enabled", "true"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "created_at", "2026-10-03T12:00:00Z"),
					resource.TestMatchResourceAttr("costnative_allocation_rule.r", "id", regexp.MustCompile(`^alr_.{22}$`)),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/allocation-rules")
						want := map[string]any{
							"workspaceId": testWorkspace, "name": "Checkout compute", "priority": float64(100),
							"filter": allocationRuleEC2Query, "segmentId": allocationRuleSegment, "isEnabled": true,
						}
						for k, v := range want {
							if create.Body[k] != v {
								return fmt.Errorf("create %s = %v, want %v: %s", k, create.Body[k], v, create.Raw)
							}
						}
						if len(create.Body) != len(want) {
							return fmt.Errorf("create sent fields outside the contract: %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: allocationRuleConfig(api, allocationRuleRDSQuery, "  priority = 10\n  is_enabled = false\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "filter", allocationRuleRDSQuery),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "priority", "10"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "is_enabled", "false"),
					lastUpdate(t, api, "/v1/allocation-rules", map[string]any{
						"filter": allocationRuleRDSQuery, "priority": float64(10), "isEnabled": false,
					}),
				),
			},
			{
				ResourceName:      "costnative_allocation_rule.r",
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["filter"]; got != allocationRuleRDSStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
			{
				// Removing the arguments puts both back to their defaults.
				Config: allocationRuleConfig(api, allocationRuleRDSQuery, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "priority", "100"),
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "is_enabled", "true"),
					lastUpdate(t, api, "/v1/allocation-rules", map[string]any{"priority": float64(100), "isEnabled": true}),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/allocation-rules"); len(ids) != 0 {
				return fmt.Errorf("allocation rules left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// A filter written as the JSON document in another key order means the stored one, so it plans
// nothing either.
// The API trims a name, so a padded one is stored without the space and still means what is configured.
func TestAllocationRuleNameKeepsItsConfiguredSpace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)
	config := strings.Replace(allocationRuleConfig(api, allocationRuleEC2Query, ""), `"Checkout compute"`, `"Checkout compute "`, 1)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, Check: resource.TestCheckResourceAttr("costnative_allocation_rule.r", "name", "Checkout compute ")},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestAllocationRuleJSONFilterInAnotherKeyOrderPlansNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)
	reordered := `[{"values":["AmazonEC2"],"operator":"In","field":"ServiceName"},` +
		`{"field":"Region","values":["eu-central-1"],"operator":"In"}]`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: allocationRuleConfig(api, reordered, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_allocation_rule.r", "filter", reordered),
					func(*terraform.State) error {
						rule, _ := api.Get("/v1/allocation-rules", allocationRuleOnlyID(t, api))
						if rule["filter"] != allocationRuleEC2Stored {
							return fmt.Errorf("stored filter = %v, want the API's own spelling", rule["filter"])
						}
						return nil
					},
				),
			},
		},
	})
}

// A filter edited outside Terraform no longer means the configured CQL, so the plan shows it.
func TestAllocationRuleFilterChangedOutsideTerraformPlansAnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{
				PreConfig: func() {
					api.Update("/v1/allocation-rules", allocationRuleOnlyID(t, api), func(obj map[string]any) {
						obj["filter"] = allocationRuleRDSStored
					})
				},
				Config:             allocationRuleConfig(api, allocationRuleEC2Query, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			// The apply restores the configured filter. Without it the post-test destroy, which does
			// not refresh, would send the version from before the edit and be refused with 412.
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
		},
	})
}

func TestAllocationRuleFilterTranslationFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{
				PreConfig: func() {
					// Only a stored filter that changed is translated again.
					api.Update("/v1/allocation-rules", allocationRuleOnlyID(t, api), func(obj map[string]any) {
						obj["filter"] = serviceDocumentOf("Amazon S3")
					})
					api.FailNext(http.MethodPost, "/v1/cost-filters/translate",
						fakeapi.Problem(http.StatusBadRequest, "CostFilter.Invalid", "Unknown field costs.servce"))
				},
				Config:      allocationRuleConfig(api, allocationRuleEC2Query, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Failed to compare the allocation rule filter(.|\n)*Unknown\s+field\s+costs.servce`),
			},
			// Applied, so the destroy after the test deletes the version the edit left.
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
		},
	})
}

// The API refuses a rule filter that constrains nothing or reads a virtual tag; the provider
// surfaces its answer rather than second-guessing the grammar it does not own.
func TestAllocationRuleCreateFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)
	api.FailNext(http.MethodPost, "/v1/allocation-rules",
		fakeapi.Problem(http.StatusBadRequest, "Validation", "An allocation rule cannot match on a virtual tag."))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      allocationRuleConfig(api, allocationRuleVirtualTagQuery, ""),
				ExpectError: regexp.MustCompile(`Failed to create allocation rule(.|\n)*cannot\s+match\s+on\s+a\s+virtual\s+tag`),
			},
		},
	})
}

func TestAllocationRuleDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{
				PreConfig:          func() { api.Remove("/v1/allocation-rules", allocationRuleOnlyID(t, api)) },
				Config:             allocationRuleConfig(api, allocationRuleEC2Query, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// A refresh reads the one rule, however many the workspace has.
func TestAllocationRuleIsReadByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{RefreshState: true},
		},
	})
	if lists := api.Requests(http.MethodGet, "/v1/allocation-rules"); len(lists) != 0 {
		t.Errorf("listed the workspace's rules %d times", len(lists))
	}
}

func TestAllocationRuleReadFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, "/v1/allocation-rules/"+allocationRuleOnlyID(t, api),
						fakeapi.Problem(http.StatusForbidden, "forbidden", "Cost allocation is not on this plan"))
				},
				Config:      allocationRuleConfig(api, allocationRuleEC2Query, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Failed to read allocation rule(.|\n)*Cost\s+allocation\s+is\s+not\s+on\s+this\s+plan`),
			},
		},
	})
}

func TestAllocationRuleImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)
	const id = "alr_0000000000000000000009"
	api.PutIn("/v1/allocation-rules", testWorkspace, id, map[string]any{
		"name": "Checkout compute", "priority": 100, "filter": allocationRuleEC2Stored, "costKind": "direct",
		"segmentId": allocationRuleSegment, "isEnabled": true, "createdAt": "2026-10-03T12:00:00Z",
	})
	config := allocationRuleConfig(api, allocationRuleEC2Stored, "")
	testImport(t, imported{address: "costnative_allocation_rule.r", config: config, id: id})
	testImportRefused(t, "costnative_allocation_rule.r", config, testWorkspace+":"+id, "alr_...")
}

func TestAllocationRuleUpdateFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	allocationRuleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: allocationRuleConfig(api, allocationRuleEC2Query, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/allocation-rules/"+allocationRuleOnlyID(t, api),
						fakeapi.Problem(http.StatusBadRequest, "conflict",
							"A rule cannot move cost onto a shared segment"))
				},
				Config:      allocationRuleConfig(api, allocationRuleRDSQuery, ""),
				ExpectError: regexp.MustCompile(`Failed to update allocation rule(.|\n)*A\s+rule\s+cannot\s+move\s+cost\s+onto\s+a\s+shared\s+segment`),
			},
		},
	})
}

// The segment must be a segment token.
func TestAllocationRuleRefusesAForeignSegmentTokenAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_allocation_rule" "r" {
  workspace_id = %q
  name         = "Checkout compute"
  filter       = %q
  segment_id   = "wsp_0000000000000000000001"
}
`, testWorkspace, allocationRuleEC2Query)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      config,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Expected token starting with "seg_"`),
			},
		},
	})
}

// The schema holds a rule's name and priority to the API's limits: a value past one is refused at
// plan with nothing sent, and a value at either end of a limit plans.
func TestAllocationRuleRefusesANameOrPriorityPastTheAPIsLimitAtPlan(t *testing.T) {
	t.Parallel()
	config := func(name string, priority int) string {
		return fmt.Sprintf(`
resource "costnative_allocation_rule" "r" {
  workspace_id = %q
  name         = %q
  priority     = %d
  filter       = %q
  segment_id   = %q
}
`, testWorkspace, name, priority, allocationRuleEC2Query, allocationRuleSegment)
	}
	// The API counts UTF-16 code units: "é" is two bytes and one unit, "😀" one rune and two units.
	atLimit := strings.Repeat("a", 200)
	nameLength := func(got int) string {
		return fmt.Sprintf(`name\s+must\s+be\s+1\s+to\s+200\s+characters\s+\(UTF-16\s+code\s+units\),\s+got:\s+%d`, got)
	}

	for name, tc := range map[string]struct{ config, want string }{
		"name past the limit":                 {config(strings.Repeat("a", 201), 10), nameLength(201)},
		"name past the limit in UTF-16 units": {config(strings.Repeat("a", 199)+"😀", 10), nameLength(201)},
		"empty name":                          {config("", 10), nameLength(0)},
		"blank name":                          {config("   ", 10), `name\s+is\s+blank`},
		"name of Unicode spaces":              {config("\u00a0\u3000", 10), `name\s+is\s+blank`},
		"accented name under the limit":       {config(strings.Repeat("é", 101), 10), ``},
		"astral name at the limit":            {config(strings.Repeat("a", 198)+"😀", 10), ``},
		"priority above the limit":            {config("Checkout compute", 1_000_001), `priority value must be between -1000000 and 1000000, got: 1000001`},
		"priority below the limit":            {config("Checkout compute", -1_000_001), `priority value must be between -1000000 and 1000000, got: -1000001`},
		"highest priority":                    {config(atLimit, 1_000_000), ``},
		"lowest priority":                     {config(atLimit, -1_000_000), ``},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			allocationRuleFake(api)

			step := resource.TestStep{Config: api.ProviderBlock() + tc.config, PlanOnly: true}
			if tc.want == "" {
				step.ExpectNonEmptyPlan = true
			} else {
				step.ExpectError = regexp.MustCompile(tc.want)
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: []resource.TestStep{step}})
			// A plan that passes validation reads the token's capabilities; one refused stops first.
			sent := api.Requests("", "")
			if tc.want == "" {
				sent = api.Requests(http.MethodPost, "/v1/allocation-rules")
			}
			if len(sent) != 0 {
				t.Fatalf("plan sent %s %s, want none", sent[0].Method, sent[0].Path)
			}
		})
	}
}
