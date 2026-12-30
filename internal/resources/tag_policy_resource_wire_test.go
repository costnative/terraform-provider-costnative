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
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	tagPolicyAddress = "costnative_tag_policy.p"
	// tagPolicies is where the fake keeps each workspace's policy, by workspace ID.
	tagPolicies = "tag-policies"
	// tagPolicyWorkspaces is where the fake keeps the workspaces that exist.
	tagPolicyWorkspaces = "/v1/workspaces"
)

// tagPolicyStoredRules is a save's rules as the API answers them: a rule sent without accounts
// or a provider answers null for it, and one without allowed values an empty list.
func tagPolicyStoredRules(sent []any) []any {
	stored := []any{}
	for _, r := range sent {
		rule := maps.Clone(r.(map[string]any))
		for _, unset := range []string{"accountIds", "provider"} {
			if rule[unset] == nil {
				rule[unset] = nil
			}
		}
		if rule["allowedTagValues"] == nil {
			rule["allowedTagValues"] = []any{}
		}
		stored = append(stored, rule)
	}
	return stored
}

func tagPolicyPath(workspace string) string { return "/v1/workspaces/" + workspace + "/tag-policy" }

// tagPolicyFake serves GET and PUT /v1/workspaces/{workspaceId}/tag-policy for testWorkspace and
// otherWorkspace as the API does: a workspace that never saved a policy reads as one without rules,
// a save replaces the rules whole and answers the policy as stored, and the first rules create the
// report, which clearing the rules keeps. A workspace removed from tagPolicyWorkspaces answers 404.
func tagPolicyFake(api *fakeapi.Server) {
	for _, workspace := range []string{testWorkspace, otherWorkspace} {
		api.Put(tagPolicyWorkspaces, workspace, map[string]any{})
	}
	stored := func(workspace string) map[string]any {
		policy, ok := api.Get(tagPolicies, workspace)
		if !ok {
			return map[string]any{"rules": []any{}, "costReportId": nil, "updatedAt": nil}
		}
		delete(policy, "id")
		return policy
	}
	exists := func(r fakeapi.Request) bool {
		_, ok := api.Get(tagPolicyWorkspaces, r.PathValue("workspaceId"))
		return ok
	}
	api.Handle("GET /v1/workspaces/{workspaceId}/tag-policy", func(r fakeapi.Request) fakeapi.Response {
		if !exists(r) {
			return fakeapi.NotFound()
		}
		return fakeapi.JSON(stored(r.PathValue("workspaceId")))
	})
	api.Handle("PUT /v1/workspaces/{workspaceId}/tag-policy", func(r fakeapi.Request) fakeapi.Response {
		if !exists(r) {
			return fakeapi.NotFound()
		}
		rules, ok := r.Body["rules"].([]any)
		if !ok {
			return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Name the policy's rules; an empty list clears the policy.")
		}
		workspace := r.PathValue("workspaceId")
		policy := stored(workspace)
		if len(rules) > 0 && policy["costReportId"] == nil {
			policy["costReportId"] = api.NextID("crp_")
		}
		policy["rules"] = tagPolicyStoredRules(rules)
		policy["updatedAt"] = "2026-10-20T07:00:00Z"
		api.Put(tagPolicies, workspace, policy)
		return fakeapi.JSON(stored(workspace))
	})
}

func tagPolicyConfig(api *fakeapi.Server, rules string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_tag_policy" "p" {
  workspace_id = %q
%s}
`, testWorkspace, rules)
}

const (
	// tagPolicyTwoRules names a provider and accounts in one rule and leaves both out of the other.
	tagPolicyTwoRules = `
  rules = [
    { provider_key = "aws", account_ids = ["123456789012"], required_tag_keys = ["team", "env"] },
    { required_tag_keys = ["cost-center"] },
  ]
`
	tagPolicyOneRule = `
  rules = [{ provider_key = "gcp", required_tag_keys = ["owner"] }]
`
)

// sentRules is the rules of the latest PUT to workspace's tag policy, as JSON with sorted keys.
func sentRules(api *fakeapi.Server, workspace string) (string, error) {
	rs := api.Requests(http.MethodPut, tagPolicyPath(workspace))
	if len(rs) == 0 {
		return "", fmt.Errorf("no PUT %s received", tagPolicyPath(workspace))
	}
	rules, ok := rs[len(rs)-1].Body["rules"]
	if !ok {
		return "", fmt.Errorf("PUT body %s carries no rules", rs[len(rs)-1].Raw)
	}
	raw, err := json.Marshal(rules)
	return string(raw), err
}

func checkSentRules(api *fakeapi.Server, workspace, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got, err := sentRules(api, workspace)
		if err == nil && got != want {
			err = fmt.Errorf("sent rules %s, want %s", got, want)
		}
		return err
	}
}

func TestTagPolicyLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	var reportID string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: tagPolicyConfig(api, tagPolicyTwoRules),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagPolicyAddress, "id", testWorkspace),
					resource.TestCheckResourceAttr(tagPolicyAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.#", "2"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.0.provider_key", "aws"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.0.account_ids.0", "123456789012"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.0.required_tag_keys.#", "2"),
					resource.TestCheckTypeSetElemAttr(tagPolicyAddress, "rules.0.required_tag_keys.*", "env"),
					resource.TestCheckNoResourceAttr(tagPolicyAddress, "rules.1.provider_key"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.1.required_tag_keys.0", "cost-center"),
					resource.TestMatchResourceAttr(tagPolicyAddress, "cost_report_id", regexp.MustCompile(`^crp_.{22}$`)),
					resource.TestCheckResourceAttrWith(tagPolicyAddress, "cost_report_id", func(id string) error {
						reportID = id
						return nil
					}),
					// A rule leaves out what it does not narrow: its accounts and its provider.
					checkSentRules(api, testWorkspace,
						`[{"accountIds":["123456789012"],"provider":"aws","requiredTagKeys":["env","team"]},`+
							`{"requiredTagKeys":["cost-center"]}]`),
				),
				// The API answers the omitted account_ids as null, which must read back unset rather
				// than plan a change on every run.
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(tagPolicyAddress,
						tfjsonpath.New("rules").AtSliceIndex(1).AtMapKey("account_ids"), knownvalue.Null()),
				},
			},
			{
				Config:   tagPolicyConfig(api, tagPolicyTwoRules),
				PlanOnly: true,
			},
			{
				// The update replaces the rules whole and keeps the report the first rules created.
				Config: tagPolicyConfig(api, tagPolicyOneRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tagPolicyAddress, plancheck.ResourceActionUpdate),
						plancheck.ExpectKnownValue(tagPolicyAddress, tfjsonpath.New("cost_report_id"),
							knownvalue.StringRegexp(regexp.MustCompile(`^crp_`))),
					},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.#", "1"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.0.provider_key", "gcp"),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.0.required_tag_keys.0", "owner"),
					resource.TestCheckResourceAttrWith(tagPolicyAddress, "cost_report_id", func(id string) error {
						if id != reportID {
							return fmt.Errorf("cost_report_id = %s, want the first rules' %s", id, reportID)
						}
						return nil
					}),
					checkSentRules(api, testWorkspace, `[{"provider":"gcp","requiredTagKeys":["owner"]}]`),
				),
			},
			{
				// The import ID is the workspace ID.
				ResourceName:      tagPolicyAddress,
				ImportState:       true,
				ImportStateId:     testWorkspace,
				ImportStateVerify: true,
			},
		},
		// Destroying clears the rules: the policy belongs to the workspace and is never deleted.
		CheckDestroy: func(*terraform.State) error {
			got, err := sentRules(api, testWorkspace)
			if err != nil {
				return fmt.Errorf("destroy sent no rules: %w", err)
			}
			if got != "[]" {
				return fmt.Errorf("destroy sent rules %s, want []", got)
			}
			if policy, _ := api.Get(tagPolicies, testWorkspace); len(policy["rules"].([]any)) != 0 {
				return fmt.Errorf("rules left after destroy: %v", policy["rules"])
			}
			return nil
		},
	})
}

// A configuration without rules is a valid, empty policy. Its first rules create the report, so the
// plan that adds them cannot know cost_report_id yet.
func TestTagPolicyWithoutRulesPlansTheReportItsFirstRulesCreate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: tagPolicyConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(tagPolicyAddress, "rules.#"),
					resource.TestCheckNoResourceAttr(tagPolicyAddress, "cost_report_id"),
					checkSentRules(api, testWorkspace, "[]"),
				),
			},
			{
				Config: tagPolicyConfig(api, tagPolicyOneRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectUnknownValue(tagPolicyAddress, tfjsonpath.New("cost_report_id")),
					},
				},
				Check: resource.TestMatchResourceAttr(tagPolicyAddress, "cost_report_id", regexp.MustCompile(`^crp_.{22}$`)),
			},
		},
	})
}

func TestTagPolicyOfAVanishedWorkspaceIsRemovedFromState(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: tagPolicyConfig(api, tagPolicyOneRule)},
			{
				PreConfig: func() { api.Remove(tagPolicyWorkspaces, testWorkspace) },
				Config:    tagPolicyConfig(api, tagPolicyOneRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tagPolicyAddress, plancheck.ResourceActionCreate),
					},
				},
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// Rules removed outside Terraform are drift: the policy still exists, empty, and the plan puts the
// configured rules back.
func TestTagPolicyClearedOutsideTerraformPlansTheRulesBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: tagPolicyConfig(api, tagPolicyOneRule)},
			{
				PreConfig: func() {
					api.Update(tagPolicies, testWorkspace, func(policy map[string]any) { policy["rules"] = []any{} })
				},
				Config: tagPolicyConfig(api, tagPolicyOneRule),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(tagPolicyAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: checkSentRules(api, testWorkspace, `[{"provider":"gcp","requiredTagKeys":["owner"]}]`),
			},
		},
	})
}

// A policy created in the provider's default workspace records that workspace, so a later run whose
// default is another workspace still manages the original policy instead of moving it.
func TestTagPolicyKeepsTheWorkspaceItWasCreatedIn(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: withoutWorkspace(api, tagPolicyConfig(api, tagPolicyOneRule), testWorkspace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagPolicyAddress, "id", testWorkspace),
					resource.TestCheckResourceAttr(tagPolicyAddress, "workspace_id", testWorkspace),
				),
			},
			{
				Config:   withoutWorkspace(api, tagPolicyConfig(api, tagPolicyOneRule), otherWorkspace),
				PlanOnly: true,
			},
			{
				Config: withoutWorkspace(api, tagPolicyConfig(api, tagPolicyTwoRules), otherWorkspace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagPolicyAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(tagPolicyAddress, "rules.#", "2"),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			got, err := sentRules(api, testWorkspace)
			if err != nil {
				return fmt.Errorf("destroy sent no rules to the original workspace: %w", err)
			}
			if got != "[]" {
				return fmt.Errorf("destroy sent rules %s to the original workspace, want []", got)
			}
			if sent := api.Requests(http.MethodPut, tagPolicyPath(otherWorkspace)); len(sent) != 0 {
				return fmt.Errorf("the provider's later default workspace received %d saves, want none", len(sent))
			}
			return nil
		},
	})
}

// AWS writes a 128-character tag key behind a prefix of up to 14 characters (userAttribute/), and
// keys behind iamPrincipal/ already reach cost rows, so a policy requiring one is sent and one
// character more is refused at plan with nothing sent.
func TestTagPolicy_KeyBehindAwsLongestPrefix(t *testing.T) {
	t.Parallel()
	awsKey := "userAttribute/" + strings.Repeat("k", 128)
	rule := func(key string) string { return fmt.Sprintf("  rules = [{ required_tag_keys = [%q] }]\n", key) }

	t.Run("142 characters are sent", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		tagPolicyFake(api)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config: tagPolicyConfig(api, rule(awsKey)),
				Check:  checkSentRules(api, testWorkspace, `[{"requiredTagKeys":["`+awsKey+`"]}]`),
			}},
		})
	})

	t.Run("143 characters are refused at plan", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		tagPolicyFake(api)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config:      tagPolicyConfig(api, rule(awsKey+"k")),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`1\s+to\s+142\s+characters`),
			}},
		})
		if sent := api.Requests(http.MethodPut, tagPolicyPath(testWorkspace)); len(sent) != 0 {
			t.Fatalf("a refused key sent %d saves, want none", len(sent))
		}
	})
}

func TestTagPolicyWithoutAWorkspaceIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      explicitWorkspaceLine.ReplaceAllString(tagPolicyConfig(api, tagPolicyOneRule), ""),
				ExpectError: regexp.MustCompile(`No workspace to create it in`),
			},
		},
	})
}

func TestTagPolicySaveFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	api.FailNext(http.MethodPut, tagPolicyPath(testWorkspace),
		fakeapi.Problem(http.StatusBadRequest, "validation_failed", "A tag policy holds at most 20 rules."))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      tagPolicyConfig(api, tagPolicyOneRule),
				ExpectError: regexp.MustCompile(`Failed to create tag policy(.|\n)*A\s+tag\s+policy\s+holds\s+at\s+most\s+20\s+rules`),
			},
			{Config: tagPolicyConfig(api, tagPolicyOneRule)},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPut, tagPolicyPath(testWorkspace),
						fakeapi.Problem(http.StatusBadRequest, "validation_failed", "A required tag key must not be blank."))
				},
				Config:      tagPolicyConfig(api, tagPolicyTwoRules),
				ExpectError: regexp.MustCompile(`Failed to update tag policy(.|\n)*A\s+required\s+tag\s+key\s+must\s+not\s+be\s+blank`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, tagPolicyPath(testWorkspace), fakeapi.MissingCapability("viewTags"))
				},
				Config:      tagPolicyConfig(api, tagPolicyOneRule),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Failed to read tag policy(.|\n)*viewTags`),
			},
		},
	})
}

func TestTagPolicyDestroyFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: tagPolicyConfig(api, tagPolicyOneRule)},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPut, tagPolicyPath(testWorkspace), fakeapi.MissingCapability("manageTags"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to clear tag policy(.|\n)*manageTags`),
			},
		},
	})
}

// The limits the schema holds a rule to are the API's, so a plan breaking one is refused before
// anything is sent.
func TestTagPolicyRuleOutsideTheLimitsIsRefusedAtPlan(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ rule, want string }{
		"provider not a key": {
			rule: `provider_key = "AWS", required_tag_keys = ["team"]`,
			want: `rules[0].provider_key value must be one of`,
		},
		"no required keys": {
			rule: `required_tag_keys = []`,
			want: `rules[0].required_tag_keys set must contain at least 1 elements`,
		},
		"a blank account": {
			rule: `account_ids = [" "], required_tag_keys = ["team"]`,
			want: `is blank`,
		},
		// Sent, it would widen the rule to every account.
		"no accounts": {
			rule: `account_ids = [], required_tag_keys = ["team"]`,
			want: `rules[0].account_ids set must contain at least 1 elements`,
		},
		// The API answers it as none, so it would never read back as configured.
		"an empty map of values": {
			rule: `required_tag_keys = ["team"], allowed_tag_values = {}`,
			want: `rules[0].allowed_tag_values map must contain at least 1 elements`,
		},
		"a key with no values": {
			rule: `required_tag_keys = ["team"], allowed_tag_values = { team = [] }`,
			want: `set must contain at least 1 elements`,
		},
		"a key with 51 values": {
			rule: `required_tag_keys = ["team"], allowed_tag_values = { team = [for i in range(51) : "v${i}"] }`,
			want: `set must contain at least 1 elements and at most 50 elements`,
		},
		"a value of 257 characters": {
			rule: `required_tag_keys = ["team"], allowed_tag_values = { team = [join("", [for i in range(257) : "x"])] }`,
			want: `256`,
		},
		"a blank value": {
			rule: `required_tag_keys = ["team"], allowed_tag_values = { team = [" "] }`,
			want: `is blank`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			tagPolicyFake(api)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      tagPolicyConfig(api, "  rules = [{ "+tc.rule+" }]\n"),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(prose(tc.want)),
					},
				},
			})
		})
	}
}

// Accounts and keys have no order, so writing them in another one plans no change.
func TestTagPolicyAccountsAndKeysHaveNoOrder(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	config := func(accounts, keys string) string {
		return tagPolicyConfig(api, fmt.Sprintf("  rules = [{ account_ids = [%s], required_tag_keys = [%s] }]\n", accounts, keys))
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config(`"123456789012", "210987654321"`, `"team", "env"`)},
			{Config: config(`"210987654321", "123456789012"`, `"env", "team"`), PlanOnly: true},
		},
	})
}

// Leaving the rules out of the configuration clears them, and an empty list says the same.
func TestTagPolicyRemovedRulesAreCleared(t *testing.T) {
	t.Parallel()
	for name, without := range map[string]string{"left out": "", "empty": "  rules = []\n"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			tagPolicyFake(api)
			testRemoval(t, removal{
				with: tagPolicyConfig(api, tagPolicyOneRule), without: tagPolicyConfig(api, without),
				reset: checkSentRules(api, testWorkspace, "[]"),
			})
		})
	}
}

// The values of a key are sent in key order, read back as configured in any order, and cleared when
// the configuration drops them, because the API replaces the policy whole.
func TestTagPolicyAllowedValuesAreSetReorderedAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	config := func(values string) string {
		return tagPolicyConfig(api, "  rules = [{ required_tag_keys = [\"team\", \"env\"]"+values+" }]\n")
	}
	const values = "rules.0.allowed_tag_values"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config(`, allowed_tag_values = { team = ["web"], env = ["staging", "prod"] }`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagPolicyAddress, values+".%", "2"),
					resource.TestCheckTypeSetElemAttr(tagPolicyAddress, values+".env.*", "prod"),
					checkSentRules(api, testWorkspace,
						`[{"allowedTagValues":[{"tagKey":"env","values":["prod","staging"]},{"tagKey":"team","values":["web"]}],`+
							`"requiredTagKeys":["env","team"]}]`),
				),
			},
			{
				Config:   config(`, allowed_tag_values = { env = ["prod", "staging"], team = ["web"] }`),
				PlanOnly: true,
			},
			{
				ResourceName:      tagPolicyAddress,
				ImportState:       true,
				ImportStateId:     testWorkspace,
				ImportStateVerify: true,
			},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(tagPolicyAddress, values+".%"),
					checkSentRules(api, testWorkspace, `[{"requiredTagKeys":["env","team"]}]`),
				),
			},
		},
	})
}

// Values added to a policy outside Terraform are drift the next plan takes back.
func TestTagPolicyAllowedValuesSetOutsideTerraformPlanTheirRemoval(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	config := tagPolicyConfig(api, "  rules = [{ required_tag_keys = [\"team\"] }]\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					policy, _ := api.Get(tagPolicies, testWorkspace)
					policy["rules"].([]any)[0].(map[string]any)["allowedTagValues"] = []any{
						map[string]any{"tagKey": "team", "values": []any{"web"}},
					}
					api.Put(tagPolicies, testWorkspace, policy)
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// A restricted key's values are answered null to a token that may not read them. Configured as null
// they plan no change, and a save sends the key without values, which keeps the stored ones.
func TestTagPolicyValuesOfARestrictedKeyAreKeptAsNull(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagPolicyFake(api)
	config := func(keys string) string {
		return tagPolicyConfig(api, "  rules = [{ required_tag_keys = ["+keys+"], allowed_tag_values = { customer = null } }]\n")
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config(`"customer"`),
				Check: checkSentRules(api, testWorkspace,
					`[{"allowedTagValues":[{"tagKey":"customer"}],"requiredTagKeys":["customer"]}]`),
			},
			{Config: config(`"customer"`), PlanOnly: true},
			{
				Config: config(`"customer", "team"`),
				Check: checkSentRules(api, testWorkspace,
					`[{"allowedTagValues":[{"tagKey":"customer"}],"requiredTagKeys":["customer","team"]}]`),
			},
		},
	})
}
