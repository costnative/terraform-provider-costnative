package datasources_test

import (
	"fmt"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The budget resource holds no figure that moves without an apply, so the data source is where a
// configuration reads them, found by ID and by name alike.
func TestBudgetLookupReadsWhereThePeriodStands(t *testing.T) {
	t.Parallel()
	const id, address = "bud_0000000000000000000001", "data.costnative_budget.b"
	budget := func(figures map[string]any) map[string]any {
		stored := map[string]any{
			"name": "Platform", "currency": "EUR", "measure": "cost", "amount": "1000.00", "startDate": "2026-12-01",
			"intervalCount": 1, "intervalUnit": "month", "createdAt": "2026-12-01T00:00:00Z",
		}
		for name, value := range figures {
			stored[name] = value
		}
		return stored
	}

	for name, tc := range map[string]struct {
		figures map[string]any
		check   resource.TestCheckFunc
	}{
		"a computed spend": {
			figures: map[string]any{
				"status": "over", "currentSpend": "1234.50", "usedPercent": 123.45, "spendAvailability": "computed",
				"unconverted": []any{map[string]any{"currency": "SEK", "amount": "80.10"}}, "historyStartDate": "2026-12-05",
			},
			check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "status", "over"),
				resource.TestCheckResourceAttr(address, "current_spend", "1234.50"),
				resource.TestCheckResourceAttr(address, "used_percent", "123.45"),
				resource.TestCheckResourceAttr(address, "spend_availability", "computed"),
				resource.TestCheckResourceAttr(address, "unconverted.#", "1"),
				resource.TestCheckResourceAttr(address, "unconverted.0.currency", "SEK"),
				resource.TestCheckResourceAttr(address, "unconverted.0.amount", "80.10"),
				resource.TestCheckResourceAttr(address, "history_start_date", "2026-12-05"),
			),
		},
		"a spend of zero": {
			figures: map[string]any{
				"status": "onTrack", "currentSpend": "0", "usedPercent": 0, "spendAvailability": "computed", "unconverted": []any{},
			},
			check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "current_spend", "0"),
				resource.TestCheckResourceAttr(address, "used_percent", "0"),
				resource.TestCheckNoResourceAttr(address, "history_start_date"),
			),
		},
		"a token that may not read costs": {
			figures: map[string]any{
				"status": "unknown", "currentSpend": nil, "usedPercent": nil, "spendAvailability": "restricted", "unconverted": []any{},
			},
			check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "status", "unknown"),
				resource.TestCheckResourceAttr(address, "spend_availability", "restricted"),
				resource.TestCheckNoResourceAttr(address, "current_spend"),
				resource.TestCheckNoResourceAttr(address, "used_percent"),
				resource.TestCheckResourceAttr(address, "unconverted.#", "0"),
			),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Collection("/v1/budgets", fakeapi.Collection{IDPrefix: "bud_", Scope: fakeapi.WorkspaceScoped})
			api.PutIn("/v1/budgets", testWorkspace, id, budget(tc.figures))
			lookup := func(by string) resource.TestStep {
				return resource.TestStep{
					Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) +
						fmt.Sprintf("data \"costnative_budget\" \"b\" {\n  %s\n}\n", by),
					Check: resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(address, "id", id), tc.check),
				}
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps:                    []resource.TestStep{lookup(fmt.Sprintf("id = %q", id)), lookup(`name = "Platform"`)},
			})
		})
	}
}
