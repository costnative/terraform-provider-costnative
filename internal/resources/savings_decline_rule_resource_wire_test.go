package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	savingsDeclineRulePath    = "/v1/savings-decline-rules"
	savingsDeclineRuleAddress = "costnative_savings_decline_rule.r"
)

// savingsDeclineRuleFake serves /v1/savings-decline-rules as the API does: it trims every text and keeps no
// version, because no rule is changed.
func savingsDeclineRuleFake(api *fakeapi.Server) {
	api.Collection(savingsDeclineRulePath, fakeapi.Collection{
		IDPrefix: "sdr_",
		Scope:    fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{"accountId": nil, "endDate": nil, "createdAt": "2026-12-27T09:30:00Z"}
			fakeapi.Merge(obj, body)
			for _, text := range []string{"recommendationType", "accountId", "reason"} {
				obj[text] = trimmed(obj[text])
			}
			return obj
		},
	})
}

func savingsDeclineRuleConfig(api *fakeapi.Server, reason, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_savings_decline_rule" "r" {
  workspace_id        = %q
  source              = "awsCostOptimizationHub"
  recommendation_type = "Rightsize/Ec2Instance"
  reason              = %q
%s}
`, testWorkspace, reason, extra)
}

func TestSavingsDeclineRuleLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsDeclineRuleFake(api)
	replaces := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(savingsDeclineRuleAddress, plancheck.ResourceActionDestroyBeforeCreate),
	}}
	const narrowed = "  account_id = \"123456789012\"\n  end_date   = \"2099-12-31\"\n"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: savingsDeclineRuleConfig(api, " They resize these themselves ", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(savingsDeclineRuleAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(savingsDeclineRuleAddress, "reason", " They resize these themselves "),
					resource.TestCheckNoResourceAttr(savingsDeclineRuleAddress, "account_id"),
					resource.TestCheckNoResourceAttr(savingsDeclineRuleAddress, "end_date"),
					resource.TestCheckResourceAttr(savingsDeclineRuleAddress, "created_at", "2026-12-27T09:30:00Z"),
					func(*terraform.State) error {
						want := map[string]any{"workspaceId": testWorkspace, "source": "awsCostOptimizationHub",
							"recommendationType": "Rightsize/Ec2Instance", "reason": " They resize these themselves "}
						if create := api.LastRequest(http.MethodPost, savingsDeclineRulePath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				ResourceName: savingsDeclineRuleAddress, ImportState: true, ImportStateVerify: true,
				// An import has no configured spelling to keep, so it reads the text as the API stores it.
				ImportStateVerifyIgnore: []string{"reason"},
			},
			{
				Config:           savingsDeclineRuleConfig(api, "They resize these themselves", narrowed),
				ConfigPlanChecks: replaces,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(savingsDeclineRuleAddress, "account_id", "123456789012"),
					resource.TestCheckResourceAttr(savingsDeclineRuleAddress, "end_date", "2099-12-31"),
					storedField(t, api, savingsDeclineRulePath, "accountId", "123456789012"),
					storedField(t, api, savingsDeclineRulePath, "endDate", "2099-12-31"),
				),
			},
			{
				Config:           savingsDeclineRuleConfig(api, "Another reason", narrowed),
				ConfigPlanChecks: replaces,
				Check:            storedField(t, api, savingsDeclineRulePath, "reason", "Another reason"),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(savingsDeclineRulePath); len(ids) != 0 {
				return fmt.Errorf("decline rules left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// A rule somebody removed in the product is planned again, not reported as an error.
func TestSavingsDeclineRuleRemovedOutsideTerraformIsCreatedAgain(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsDeclineRuleFake(api)
	config := savingsDeclineRuleConfig(api, "They resize these themselves", "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					for _, id := range api.IDs(savingsDeclineRulePath) {
						api.Remove(savingsDeclineRulePath, id)
					}
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(savingsDeclineRuleAddress, plancheck.ResourceActionCreate),
				}},
				Check: func(*terraform.State) error {
					if ids := api.IDs(savingsDeclineRulePath); len(ids) != 1 {
						return fmt.Errorf("decline rules = %v, want the one created again", ids)
					}
					return nil
				},
			},
		},
	})
}

// A source whose savings findings a person writes is refused at plan, before any request.
func TestSavingsDeclineRuleRefusesAuthoredSourcesAtPlan(t *testing.T) {
	t.Parallel()
	for _, source := range []string{"manual", "curated"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			savingsDeclineRuleFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_savings_decline_rule" "r" {
  workspace_id        = %q
  source              = %q
  recommendation_type = "Rightsize/Ec2Instance"
  reason              = "No"
}
`, testWorkspace, source),
					ExpectError: regexp.MustCompile(`(?s)source.*awsCostOptimizationHub`),
				}},
			})
		})
	}
}
