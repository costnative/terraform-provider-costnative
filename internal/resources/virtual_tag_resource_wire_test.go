package resources_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	virtualTagQuery  = "costs.service = 'Amazon EC2'"
	virtualTagStored = `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}]`
)

// virtualTagStoredFilter is how the API stores a rule filter: the CQL it was sent as, as its JSON
// document.
func virtualTagStoredFilter(filter any) any { return storedFilter(virtualTagDocuments, filter) }

var virtualTagDocuments = map[string]string{virtualTagQuery: virtualTagStored}

// virtualTagStoredValueMappings is how the API stores value mappings (VirtualTagValueMapping.TryCreate): each
// spelling lowercased, and one of two that then match within an entry dropped.
func virtualTagStoredValueMappings(valueMappings any) []any {
	out := []any{}
	list, _ := valueMappings.([]any)
	for _, e := range list {
		entry, _ := e.(map[string]any)
		spellings := []any{}
		raw, _ := entry["spellings"].([]any)
		for _, s := range raw {
			spelling, _ := s.(string)
			if lowered := strings.ToLower(spelling); !slices.Contains(spellings, any(lowered)) {
				spellings = append(spellings, lowered)
			}
		}
		out = append(out, map[string]any{"spellings": spellings, "value": entry["value"]})
	}
	return out
}

func virtualTagStoredRules(rules any) []any {
	out := []any{}
	list, _ := rules.([]any)
	for _, r := range list {
		rule, _ := r.(map[string]any)
		out = append(out, map[string]any{"value": rule["value"], "filter": virtualTagStoredFilter(rule["filter"])})
	}
	return out
}

// virtualTagStoredTag makes obj what the API stores of it: the rules and the value mappings as above, and no
// list as an empty one.
func virtualTagStoredTag(obj map[string]any) {
	obj["rules"] = virtualTagStoredRules(obj["rules"])
	obj["valueMappings"] = virtualTagStoredValueMappings(obj["valueMappings"])
	if obj["providerTagKeys"] == nil {
		obj["providerTagKeys"] = []any{}
	}
}

// virtualTagFake serves /v1/virtual-tags with the VirtualTagResponse shape, and the translate operation
// the provider uses to tell whether a configured CQL filter means the stored JSON.
func virtualTagFake(api *fakeapi.Server) {
	api.Collection("/v1/virtual-tags", fakeapi.Collection{
		IDPrefix:  "vtag_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := maps.Clone(body)
			obj["createdAt"] = "2026-10-05T07:00:00Z"
			virtualTagStoredTag(obj)
			return obj
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			virtualTagStoredTag(obj)
		},
	})
	translatedFilters(api, virtualTagDocuments)
}

func virtualTagConfig(api *fakeapi.Server, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_virtual_tag" "t" {
  workspace_id      = %q
  key               = "team"
  provider_tag_keys = ["team", "Team"]
%s
  rules = [{ value = "compute", filter = %q }]
}
`, testWorkspace, extra, virtualTagQuery)
}

func virtualTagOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/virtual-tags")
	if len(ids) != 1 {
		t.Fatalf("virtual tags = %v, want one", ids)
	}
	return ids[0]
}

func TestVirtualTagLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: virtualTagConfig(api, "  default_value = \"unassigned\"\n  description = \"Owning team\""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "description", "Owning team"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "key", "team"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "default_value", "unassigned"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "provider_tag_keys.#", "2"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "provider_tag_keys.1", "Team"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "rules.0.value", "compute"),
					// The API stores the JSON; the configured CQL means the same, so it stays.
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "rules.0.filter", virtualTagQuery),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "created_at", "2026-10-05T07:00:00Z"),
					resource.TestMatchResourceAttr("costnative_virtual_tag.t", "id", regexp.MustCompile(`^vtag_.{22}$`)),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/virtual-tags")
						var body struct {
							WorkspaceID     string              `json:"workspaceId"`
							Key             string              `json:"key"`
							Description     string              `json:"description"`
							DefaultValue    string              `json:"defaultValue"`
							ProviderTagKeys []string            `json:"providerTagKeys"`
							Rules           []map[string]string `json:"rules"`
						}
						if err := json.Unmarshal(create.Raw, &body); err != nil {
							return err
						}
						if body.WorkspaceID != testWorkspace || body.Key != "team" || body.DefaultValue != "unassigned" ||
							body.Description != "Owning team" ||
							fmt.Sprint(body.ProviderTagKeys) != "[team Team]" || len(body.Rules) != 1 ||
							body.Rules[0]["value"] != "compute" || body.Rules[0]["filter"] != virtualTagQuery {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				// Removing default_value and description empties both, and sends nothing else.
				Config: virtualTagConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.t", "default_value"),
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.t", "description"),
					lastUpdate(t, api, "/v1/virtual-tags", map[string]any{"defaultValue": nil, "description": nil}),
				),
			},
			{
				ResourceName:      "costnative_virtual_tag.t",
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"rules.0.filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["rules.0.filter"]; got != virtualTagStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/virtual-tags"); len(ids) != 0 {
				return fmt.Errorf("virtual tags left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Value mappings are sent as configured; the API lowercases their spellings, which plans no change, and
// removing the mappings clears the stored ones.
func TestVirtualTagValueMappingsAreSentKeptAsConfiguredAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	mapped := virtualTagConfig(api, `  value_mappings = [{ spellings = ["Prod", "prd"], value = "production" }]`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: mapped,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "value_mappings.#", "1"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "value_mappings.0.spellings.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_virtual_tag.t", "value_mappings.0.spellings.*", "Prod"),
					resource.TestCheckTypeSetElemAttr("costnative_virtual_tag.t", "value_mappings.0.spellings.*", "prd"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "value_mappings.0.value", "production"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/virtual-tags")
						entries, _ := create.Body["valueMappings"].([]any)
						if len(entries) != 1 || fmt.Sprint(entries[0]) != "map[spellings:[Prod prd] value:production]" {
							return fmt.Errorf("create valueMappings = %s", create.Raw)
						}
						stored, _ := api.Get("/v1/virtual-tags", virtualTagOnlyID(t, api))
						if fmt.Sprint(stored["valueMappings"]) != "[map[spellings:[prod prd] value:production]]" {
							return fmt.Errorf("stored valueMappings = %v, want the spellings lowercased", stored["valueMappings"])
						}
						return nil
					},
				),
			},
			{Config: mapped, PlanOnly: true},
			{
				Config: virtualTagConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.t", "value_mappings.#"),
					lastUpdate(t, api, "/v1/virtual-tags", map[string]any{"valueMappings": []any{}}),
				),
			},
		},
	})
}

// owner_user_id goes out on create and on a change, plans clean while the API answers it, and removing it
// leaves the tag without an owner.
func TestVirtualTagOwnerIsSentChangedAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	const first, second = "usr_0000000000000000000001", "usr_0000000000000000000002"
	owned := func(owner string) string { return virtualTagConfig(api, fmt.Sprintf("  owner_user_id = %q\n", owner)) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: owned(first),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "owner_user_id", first),
					func(*terraform.State) error {
						if create := api.LastRequest(http.MethodPost, "/v1/virtual-tags"); create.Body["ownerUserId"] != first {
							return fmt.Errorf("create body = %s, want ownerUserId %s", create.Raw, first)
						}
						return nil
					},
				),
			},
			{Config: owned(first), PlanOnly: true},
			{
				Config: owned(second),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "owner_user_id", second),
					lastUpdate(t, api, "/v1/virtual-tags", map[string]any{"ownerUserId": second}),
				),
			},
			{
				Config: virtualTagConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.t", "owner_user_id"),
					lastUpdate(t, api, "/v1/virtual-tags", map[string]any{"ownerUserId": nil}),
				),
			},
			{Config: virtualTagConfig(api, ""), PlanOnly: true},
		},
	})
}

// A virtual tag may read provider tag keys alone, with no rules. The plan looks for a CQL
// filter among the rules, and a null rule list must read as none rather than as a filter.
func TestVirtualTagWithoutRulesApplies(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_virtual_tag" "t" {
  workspace_id      = %q
  key               = "environment"
  provider_tag_keys = ["env", "Env"]
}
`, testWorkspace)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_virtual_tag.t", "rules.#"),
					resource.TestCheckResourceAttr("costnative_virtual_tag.t", "provider_tag_keys.#", "2"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// A rule may read another virtual tag one level deep: the filter names the read tag's id as its
// tagKey, is sent as configured, and reads back with nothing to plan.
func TestVirtualTagRuleReadingAnotherTagIsSentAndPlansNothing(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_virtual_tag" "environment" {
  workspace_id      = %[1]q
  key               = "environment"
  provider_tag_keys = ["env"]
}

resource "costnative_virtual_tag" "tier" {
  workspace_id = %[1]q
  key          = "tier"

  rules = [{
    value = "critical"
    filter = jsonencode([{
      field = "VirtualTag", operator = "In", values = ["production"], tagKey = costnative_virtual_tag.environment.id
    }])
  }]
}
`, testWorkspace)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(st *terraform.State) error {
					environment := st.RootModule().Resources["costnative_virtual_tag.environment"].Primary.ID
					create := api.LastRequest(http.MethodPost, "/v1/virtual-tags")
					rules, _ := create.Body["rules"].([]any)
					want := fmt.Sprintf(`[{"field":"VirtualTag","operator":"In","tagKey":%q,"values":["production"]}]`, environment)
					if len(rules) != 1 || rules[0].(map[string]any)["filter"] != want {
						return fmt.Errorf("tier's create = %s, want its rule's filter %s", create.Raw, want)
					}
					return nil
				},
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// The API keeps one of two spellings that match without case, so value mappings listing both could only
// fail its apply as an inconsistent result, or be refused there; the plan refuses it instead.
func TestVirtualTagRefusesASpellingTwiceAtPlan(t *testing.T) {
	t.Parallel()
	for name, mappings := range map[string]string{
		"case only, one entry": `  value_mappings = [{ spellings = ["Prod", "prod"], value = "production" }]`,
		"case only, two entries": `  value_mappings = [
    { spellings = ["prd", "PROD"], value = "production" },
    { spellings = ["Prod"], value = "prod" },
  ]`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			virtualTagFake(api)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      virtualTagConfig(api, mappings),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(`Duplicate spelling(.|\n)*are\s+one\s+spelling`),
					},
				},
			})
			if sent := api.Requests("", ""); len(sent) != 0 {
				t.Fatalf("plan sent %s %s, want no request", sent[0].Method, sent[0].Path)
			}
		})
	}
}

func TestVirtualTagDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: virtualTagConfig(api, "")},
			{
				PreConfig:          func() { api.Remove("/v1/virtual-tags", virtualTagOnlyID(t, api)) },
				Config:             virtualTagConfig(api, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// A rule filter edited outside Terraform no longer means the configured CQL, so the plan shows it.
func TestVirtualTagRuleFilterChangedOutsideTerraformPlansAnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: virtualTagConfig(api, "")},
			{
				PreConfig: func() {
					api.Update("/v1/virtual-tags", virtualTagOnlyID(t, api), func(obj map[string]any) {
						obj["rules"] = []any{map[string]any{"value": "compute",
							"filter": `[{"field":"ServiceName","operator":"In","values":["Amazon RDS"]}]`}}
					})
				},
				Config:             virtualTagConfig(api, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			// Applied, so the destroy after the test, which does not refresh, deletes the version the
			// edit left rather than being refused for it.
			{Config: virtualTagConfig(api, "")},
		},
	})
}

func TestVirtualTagFilterTranslationFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: virtualTagConfig(api, "")},
			{
				PreConfig: func() {
					// Only a stored filter that changed is translated again.
					api.Update("/v1/virtual-tags", virtualTagOnlyID(t, api), func(obj map[string]any) {
						obj["rules"].([]any)[0].(map[string]any)["filter"] = serviceDocumentOf("Amazon S3")
					})
					api.FailNext(http.MethodPost, "/v1/cost-filters/translate",
						fakeapi.Problem(http.StatusBadRequest, "CostFilter.Invalid", "Unknown field costs.servce"))
				},
				Config:      virtualTagConfig(api, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Failed to compare a virtual tag rule filter(.|\n)*Unknown\s+field\s+costs.servce`),
			},
			// Applied, so the destroy after the test deletes the version the edit left.
			{Config: virtualTagConfig(api, "")},
		},
	})
}

func TestVirtualTagCreateFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	api.FailNext(http.MethodPost, "/v1/virtual-tags",
		fakeapi.Problem(http.StatusConflict, "conflict", "A virtual tag with key team already exists"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      virtualTagConfig(api, ""),
				ExpectError: regexp.MustCompile(`Failed to create virtual tag(.|\n)*A\s+virtual\s+tag\s+with\s+key\s+team\s+already\s+exists`),
			},
		},
	})
}

// The API stores a blank description as none and refuses one over 1,000 characters, counted in UTF-16
// code units, so a plan that let either through would save the tag and then fail the apply as an
// inconsistent result, or fail it on the API's refusal. Both are refused at plan, before any request.
func TestVirtualTagRefusesABlankOrOverlongDescriptionAtPlan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, description, want string
	}{
		{"empty", "", `must\s+not\s+be\s+blank`},
		{"spaces", "  ", `must\s+not\s+be\s+blank`},
		{"tab and newline", "\t\n", `must\s+not\s+be\s+blank`},
		{"no-break space", " ", `must\s+not\s+be\s+blank`},
		{"ideographic space", "　", `must\s+not\s+be\s+blank`},
		{"vertical tab", "\v", `must\s+not\s+be\s+blank`},
		{"next line", "\u0085", `must\s+not\s+be\s+blank`},
		{"line separator", "\u2028", `must\s+not\s+be\s+blank`},
		{"over the limit", strings.Repeat("x", 1001), `must\s+be\s+1\s+to\s+1000\s+characters\s+\(UTF-16\s+code\s+units\),\s+got:\s+1001`},
		{"astral letters over the limit", strings.Repeat("😀", 501), `must\s+be\s+1\s+to\s+1000\s+characters\s+\(UTF-16\s+code\s+units\),\s+got:\s+1002`},
		{"one astral letter over the limit", strings.Repeat("a", 999) + "😀", `must\s+be\s+1\s+to\s+1000\s+characters\s+\(UTF-16\s+code\s+units\),\s+got:\s+1001`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			virtualTagFake(api)
			// HCL has no \v escape, which %q writes for a vertical tab; \u000b is the escape HCL reads.
			quoted := strings.ReplaceAll(fmt.Sprintf("%q", tc.description), `\v`, `\u000b`)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      virtualTagConfig(api, "  description = "+quoted+"\n"),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(`Attribute\s+description\s+` + tc.want),
					},
				},
			})
			if sent := api.Requests("", ""); len(sent) != 0 {
				t.Fatalf("plan sent %s %s, want no request", sent[0].Method, sent[0].Path)
			}
		})
	}
}

// A description the API stores as written plans clean: one at the limit in UTF-16 code units, where a
// two-byte letter counts one and a letter outside the Basic Multilingual Plane two, and one with
// surrounding spaces, which the API keeps.
func TestVirtualTagAcceptsTheDescriptionsTheAPIStores(t *testing.T) {
	t.Parallel()
	for name, description := range map[string]string{
		"ASCII at the limit":                   strings.Repeat("x", 1000),
		"two-byte letters at the limit":        strings.Repeat("é", 1000),
		"one astral letter reaching the limit": strings.Repeat("a", 998) + "😀",
		"surrounding spaces":                   " Owning team ",
		"one character":                        "x",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			virtualTagFake(api)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: virtualTagConfig(api, fmt.Sprintf("  description = %q\n", description)),
						Check:  resource.TestCheckResourceAttr("costnative_virtual_tag.t", "description", description),
					},
				},
			})
		})
	}
}

// The order of spellings means nothing, so writing them in another one plans no change, and a spelling
// added outside Terraform does.
func TestVirtualTagSpellingsHaveNoOrder(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	config := func(spellings string) string {
		return virtualTagConfig(api, "  value_mappings = [{ spellings = ["+spellings+"], value = \"production\" }]")
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config(`"Prod", "prd", "live"`)},
			{Config: config(`"live", "prd", "Prod"`), PlanOnly: true},
			{
				PreConfig: func() {
					api.Update("/v1/virtual-tags", virtualTagOnlyID(t, api), func(obj map[string]any) {
						obj["valueMappings"] = []any{map[string]any{"spellings": []any{"prod", "prd", "live", "main"}, "value": "production"}}
					})
				},
				Config:           config(`"Prod", "prd", "live"`),
				ConfigPlanChecks: updatesInPlace("costnative_virtual_tag.t"),
				Check:            resource.TestCheckResourceAttr("costnative_virtual_tag.t", "value_mappings.0.spellings.#", "3"),
			},
		},
	})
}

// A tag keeps reading its provider tag keys when its rules go, and its rules when the keys go.
func TestVirtualTagRemovedListsAreEmptied(t *testing.T) {
	t.Parallel()
	const keys, rules = `  provider_tag_keys = ["team"]
`, `  rules = [{ value = "compute", filter = "costs.service = 'Amazon EC2'" }]
`
	for name, tc := range map[string]struct {
		kept  string
		field string
	}{
		"rules":             {keys, "rules"},
		"provider_tag_keys": {rules, "providerTagKeys"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			virtualTagFake(api)
			config := func(lists string) string {
				return api.ProviderBlock() + fmt.Sprintf(
					"resource \"costnative_virtual_tag\" \"t\" {\n  workspace_id = %q\n  key = \"team\"\n%s}\n", testWorkspace, lists)
			}
			testRemoval(t, removal{
				with: config(keys + rules), without: config(tc.kept),
				reset: lastUpdate(t, api, "/v1/virtual-tags", map[string]any{tc.field: []any{}}),
			})
		})
	}
}

func TestVirtualTagImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	const id = "vtag_0000000000000000000009"
	api.PutIn("/v1/virtual-tags", testWorkspace, id, map[string]any{
		"key": "team", "providerTagKeys": []any{"team"}, "rules": []any{}, "valueMappings": []any{}, "createdAt": "2026-10-05T07:00:00Z",
	})
	config := api.ProviderBlock() + fmt.Sprintf(
		"resource \"costnative_virtual_tag\" \"t\" {\n  workspace_id = %q\n  key = \"team\"\n  provider_tag_keys = [\"team\"]\n}\n", testWorkspace)
	testImport(t, imported{address: "costnative_virtual_tag.t", config: config, id: id})
	testImportRefused(t, "costnative_virtual_tag.t", config, testWorkspace+":"+id, "vtag_...")
}
