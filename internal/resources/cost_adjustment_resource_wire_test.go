package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// costAdjustmentStored makes obj what the API stores of it: the name trimmed, and a list it is not narrowed by as null.
func costAdjustmentStored(obj map[string]any) {
	obj["name"] = trimmed(obj["name"])
	for _, list := range []string{"serviceNames", "accountIds"} {
		if _, sent := obj[list]; !sent {
			obj[list] = nil
		}
	}
}

// costAdjustmentFake serves /v1/cost-adjustments as the API does: one created without a priority is
// last, and any other keeps the priority it is given. It refuses an update that leaves the adjustment without a provider or a connection to cover, or with both.
func costAdjustmentFake(api *fakeapi.Server) {
	api.Collection("/v1/cost-adjustments", fakeapi.Collection{
		IDPrefix:  "cad_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			obj := maps.Clone(body)
			if obj["priority"] == nil {
				last := 0
				for _, id := range api.IDs("/v1/cost-adjustments") {
					stored, _ := api.Get("/v1/cost-adjustments", id)
					last = max(last, int(asFloat(stored["priority"])))
				}
				obj["priority"] = float64(last + 1)
			}
			obj["createdAt"], obj["updatedAt"] = "2026-12-22T09:30:00Z", nil
			costAdjustmentStored(obj)
			return obj
		},
		Refuse: func(obj, body map[string]any) *fakeapi.Response {
			fakeapi.Merge(obj, body)
			if (obj["provider"] == nil) == (obj["connectionId"] == nil) {
				refusal := fakeapi.Problem(http.StatusBadRequest, "validation_error", "Name a provider or a connection.")
				return &refusal
			}
			return nil
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			costAdjustmentStored(obj)
		},
	})
}

// asFloat is a stored number, 0 for none.
func asFloat(value any) float64 {
	number, _ := value.(float64)
	return number
}

func costAdjustmentConfig(api *fakeapi.Server, terms string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_adjustment" "a" {
  start_date = "2026-07-01"
%s
}
`, terms)
}

func TestCostAdjustmentLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costAdjustmentFake(api)

	const name = "costnative_cost_adjustment.a"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAdjustmentConfig(api, `  name = " Reseller "
  percent = -12.5
  provider_key = "aws"
  end_date = "2026-12-31"
  service_names = ["Amazon EC2", "Amazon S3"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(name, "id", regexp.MustCompile(`^cad_.{22}$`)),
					resource.TestCheckResourceAttr(name, "name", " Reseller "),
					resource.TestCheckResourceAttr(name, "percent", "-12.5"),
					resource.TestCheckResourceAttr(name, "service_names.#", "2"),
					resource.TestCheckNoResourceAttr(name, "account_ids"),
					resource.TestCheckNoResourceAttr(name, "connection_id"),
					resource.TestCheckResourceAttr(name, "priority", "1"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-adjustments")
						if create.Body["provider"] != "aws" || create.Body["percent"] != -12.5 || create.Body["endDate"] != "2026-12-31" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						for _, unset := range []string{"connectionId", "accountIds", "priority"} {
							if _, sent := create.Body[unset]; sent {
								return fmt.Errorf("create sent an unset %s: %s", unset, create.Raw)
							}
						}
						return nil
					},
				),
			},
			{ResourceName: name, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"name"}},
			{
				// The connection takes the provider's place, and what the configuration drops is emptied.
				Config: costAdjustmentConfig(api, `  name = "Support"
  percent = 8
  connection_id = "prv_0000000000000000000001"`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(name, "end_date"),
					resource.TestCheckNoResourceAttr(name, "service_names.#"),
					resource.TestCheckNoResourceAttr(name, "provider_key"),
					lastUpdate(t, api, "/v1/cost-adjustments", map[string]any{
						"name": "Support", "percent": float64(8), "connectionId": "prv_0000000000000000000001",
						"provider": nil, "endDate": nil, "serviceNames": nil,
					}),
				),
			},
			{
				// An update names only the term that changed.
				Config: costAdjustmentConfig(api, `  name = "Support"
  percent = 8.25
  connection_id = "prv_0000000000000000000001"`),
				Check: lastUpdate(t, api, "/v1/cost-adjustments", map[string]any{"percent": 8.25}),
			},
		},
	})
	if ids := api.IDs("/v1/cost-adjustments"); len(ids) != 0 {
		t.Errorf("destroy left %v", ids)
	}
}

func TestCostAdjustmentRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()

	for name, refused := range map[string]struct{ terms, message string }{
		"nothing covered":  {`name = "A"` + "\n" + `percent = -10`, `(?s)Exactly one|exactly one|one \(and only one\)`},
		"both covered":     {`name = "A"` + "\n" + `percent = -10` + "\n" + `provider_key = "aws"` + "\n" + `connection_id = "prv_0000000000000000000001"`, `(?s)one \(and only one\)|exactly one|Invalid Attribute Combination`},
		"no change":        {`name = "A"` + "\n" + `percent = 0` + "\n" + `provider_key = "aws"`, `percent`},
		"more than ninety": {`name = "A"` + "\n" + `percent = -90.01` + "\n" + `provider_key = "aws"`, `percent`},
		"no first place":   {`name = "A"` + "\n" + `percent = -10` + "\n" + `provider_key = "aws"` + "\n" + `priority = 0`, `priority`},
		"ends first":       {`name = "A"` + "\n" + `percent = -10` + "\n" + `provider_key = "aws"` + "\n" + `end_date = "2026-06-30"`, `before it starts`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costAdjustmentFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      costAdjustmentConfig(api, refused.terms),
					ExpectError: regexp.MustCompile(refused.message),
				}},
			})
			if ids := api.IDs("/v1/cost-adjustments"); len(ids) != 0 {
				t.Errorf("a refused plan created %v", ids)
			}
		})
	}
}

// A priority is sent and read back as set, gaps and all, moves the adjustment alone, and stays where it
// is once the configuration leaves it out.
func TestCostAdjustmentPositionIsSentMovedAndKept(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costAdjustmentFake(api)
	const name = "costnative_cost_adjustment.a"
	const path = "/v1/cost-adjustments"
	config := func(priority string) string {
		return costAdjustmentConfig(api, `  name = "Reseller"
  percent = -10
  provider_key = "aws"
`+priority)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("  priority = 20"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(name, "priority", "20"),
					storedField(t, api, path, "priority", float64(20)),
				),
			},
			{Config: config("  priority = 5"), Check: lastUpdate(t, api, path, map[string]any{"priority": float64(5)})},
			{Config: config(""), PlanOnly: true},
			{
				PreConfig: func() {
					api.Update(path, onlyID(t, api, path), func(obj map[string]any) { obj["priority"] = float64(9) })
				},
				Config: config("  priority = 5"),
				Check:  lastUpdate(t, api, path, map[string]any{"priority": float64(5)}),
			},
		},
	})
}

// Removing an optional term widens the adjustment again.
func TestCostAdjustmentRemovedTermsAreReset(t *testing.T) {
	t.Parallel()
	const kept = `  name = "Reseller"
  percent = -10
  provider_key = "aws"
`
	for field, term := range map[string]string{
		"endDate":      `end_date = "2026-12-31"`,
		"serviceNames": `service_names = ["Amazon EC2"]`,
		"accountIds":   `account_ids = ["123456789012"]`,
	} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costAdjustmentFake(api)
			testRemoval(t, removal{
				with: costAdjustmentConfig(api, kept+"  "+term), without: costAdjustmentConfig(api, kept),
				reset: lastUpdate(t, api, "/v1/cost-adjustments", map[string]any{field: nil}),
			})
		})
	}
}

func TestCostAdjustmentImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costAdjustmentFake(api)
	const id = "cad_0000000000000000000009"
	api.Put("/v1/cost-adjustments", id, map[string]any{
		"name": "Reseller", "percent": -10, "startDate": "2026-07-01", "provider": "aws", "serviceNames": nil,
		"accountIds": []any{"210987654321", "123456789012"}, "priority": 1, "createdAt": "2026-12-22T09:30:00Z",
	})
	config := costAdjustmentConfig(api, `  name = "Reseller"
  percent = -10
  provider_key = "aws"
  account_ids = ["123456789012", "210987654321"]`)
	testImport(t, imported{address: "costnative_cost_adjustment.a", config: config, id: id})
	testImportRefused(t, "costnative_cost_adjustment.a", config, "prv_0000000000000000000001", "cad_...")
}
