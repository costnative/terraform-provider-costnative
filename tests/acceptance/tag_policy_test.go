package acceptance

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// tagPolicyHasRules is an existsFunc for a workspace's tag policy, which the API never deletes, only
// empties: it exists while it has rules. A workspace that is gone holds none.
func tagPolicyHasRules(ctx context.Context, c *costnative.Client, workspaceID string) (bool, error) {
	policy, err := c.GetTagPolicy(ctx, workspaceID)
	if costnative.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return len(policy.Rules) > 0, nil
}

// The rule limits in tag_policy_resource.go are a hand copy of the API's, and the null account list
// a rule leaves out is a reading of the API's [], so a real save and read back is what would catch
// either drifting.
func TestAccTagPolicy_lifecycle(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	var created trackedObject

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_tag_policy", tagPolicyHasRules),
		Steps: []resource.TestStep{
			{
				Config: testAccTagPolicyConfig(rName, testAccTagPolicyTwoRules),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair("costnative_tag_policy.test", "id", "costnative_workspace.fixture", "id"),
					resource.TestCheckResourceAttrPair("costnative_tag_policy.test", "workspace_id", "costnative_workspace.fixture", "id"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.#", "2"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.provider_key", "aws"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.account_ids.0", "123456789012"),
					resource.TestCheckTypeSetElemAttr("costnative_tag_policy.test", "rules.0.required_tag_keys.*", "env"),
					resource.TestCheckNoResourceAttr("costnative_tag_policy.test", "rules.1.provider_key"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.1.required_tag_keys.0", "cost-center"),
					resource.TestMatchResourceAttr("costnative_tag_policy.test", "cost_report_id", regexp.MustCompile(`^crp_`)),
					testAccRemember("costnative_tag_policy.test", &created),
				),
			},
			testAccImportPlansNothing("costnative_tag_policy.test"),
			{
				Config: testAccTagPolicyConfig(rName, `
  rules = [{ provider_key = "gcp", required_tag_keys = ["owner", "team"], allowed_tag_values = { team = ["web", "Web"] } }]
`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_tag_policy.test", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.#", "1"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.provider_key", "gcp"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.required_tag_keys.#", "2"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.allowed_tag_values.team.#", "2"),
					resource.TestMatchResourceAttr("costnative_tag_policy.test", "cost_report_id", regexp.MustCompile(`^crp_`)),
				),
			},
			{
				// Removing the resource clears the rules while the workspace still exists.
				Config: testAccWorkspaceFixture(rName),
				Check:  testAccCheckRemoved(&created, tagPolicyHasRules),
			},
			testAccDefaultWorkspaceStep(testAccWorkspaceFixture(rName), "costnative_tag_policy", `  rules = [{ required_tag_keys = ["team"] }]
`),
		},
	})
}

// Every count and length here sits at the limit tag_policy_resource.go holds, so an API that lowers
// one refuses an apply the provider's plan let through.
func TestAccTagPolicy_atTheLimits(t *testing.T) {
	rName := acctest.RandomWithPrefix("tf-acc-test")
	keys := testAccDistinctValues("key", 20, 142)
	accounts := testAccDistinctValues("acct", 50, 256)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGone("costnative_tag_policy", tagPolicyHasRules),
		Steps: []resource.TestStep{
			{
				Config: testAccTagPolicyConfig(rName, testAccTagPolicyAtTheLimits(keys, accounts)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.#", "20"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.required_tag_keys.#", "20"),
					resource.TestCheckTypeSetElemAttr("costnative_tag_policy.test", "rules.0.required_tag_keys.*", keys[19]),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.0.account_ids.#", "50"),
					resource.TestCheckResourceAttr("costnative_tag_policy.test", "rules.1.allowed_tag_values.team-01.#", "50"),
					resource.TestCheckTypeSetElemAttr("costnative_tag_policy.test", "rules.0.account_ids.*", accounts[49]),
					testAccCheckTagPolicySaved("costnative_tag_policy.test", 20, 20, 50),
				),
			},
		},
	})
}

// testAccDistinctValues returns count distinct ASCII values of exactly length characters each.
func testAccDistinctValues(prefix string, count, length int) []string {
	values := make([]string, count)
	for i := range values {
		head := fmt.Sprintf("%s-%02d-", prefix, i)
		values[i] = head + strings.Repeat("x", length-len(head))
	}
	return values
}

// testAccTagPolicyAtTheLimits is one rule with the most keys and accounts at their longest, then
// short rules up to the most a policy holds.
func testAccTagPolicyAtTheLimits(keys, accounts []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "  rules = [\n    { account_ids = %s, required_tag_keys = %s },\n", testAccHCLList(accounts), testAccHCLList(keys))
	// Ten keys of 50 values are the 500 a policy holds, short enough to leave its 32 KiB to the first rule.
	values := testAccHCLList(testAccDistinctValues("v", 50, 6))
	for i := 1; i < 20; i++ {
		allowed := ""
		if i <= 10 {
			allowed = fmt.Sprintf(", allowed_tag_values = { \"team-%02d\" = %s }", i, values)
		}
		fmt.Fprintf(&b, "    { required_tag_keys = [\"team-%02d\"]%s },\n", i, allowed)
	}
	b.WriteString("  ]\n")
	return b.String()
}

func testAccHCLList(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

// testAccCheckTagPolicySaved reads the policy back through the API, so the counts are what it
// stored, not what the provider kept in state.
func testAccCheckTagPolicySaved(address string, rules, firstRuleKeys, firstRuleAccounts int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		workspaceID := s.RootModule().Resources[address].Primary.Attributes["workspace_id"]
		policy, err := testAccClient().GetTagPolicy(context.Background(), workspaceID)
		if err != nil {
			return err
		}
		if len(policy.Rules) != rules {
			return fmt.Errorf("tag policy of %s holds %d rules, want %d", workspaceID, len(policy.Rules), rules)
		}
		first := policy.Rules[0]
		if len(first.RequiredTagKeys) != firstRuleKeys || len(first.AccountIDs) != firstRuleAccounts {
			return fmt.Errorf("tag policy of %s: first rule holds %d keys and %d accounts, want %d and %d",
				workspaceID, len(first.RequiredTagKeys), len(first.AccountIDs), firstRuleKeys, firstRuleAccounts)
		}
		return nil
	}
}

const testAccTagPolicyTwoRules = `
  rules = [
    { provider_key = "aws", account_ids = ["123456789012"], required_tag_keys = ["team", "env"] },
    { required_tag_keys = ["cost-center"] },
  ]
`

func testAccTagPolicyConfig(name, rules string) string {
	return testAccWorkspaceFixture(name) + fmt.Sprintf(`
resource "costnative_tag_policy" "test" {
  workspace_id = costnative_workspace.fixture.id
%s}
`, rules)
}
