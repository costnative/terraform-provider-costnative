package datasources_test

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func fakeCostSummary(api *fakeapi.Server) {
	api.Handle("GET /v1/costs/summary", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"startDate":           "2026-09-01",
			"endDate":             "2026-09-30",
			"totalCost":           "1234.56000000",
			"totalListCost":       "1500.00000000",
			"totalEffectiveCost":  "1200.25000000",
			"currency":            "EUR",
			"change":              "-100.50000000",
			"changePercent":       -7.53,
			"comparedThroughDate": "2026-09-28",
			"costBasis":           "billed",
			"includeCredits":      true,
			"includeRefunds":      false,
			"includeTax":          false,
			"topServices": []map[string]any{
				{"serviceName": "Amazon EC2", "cost": "800.00000000", "percentage": 64.8},
			},
			"byConnection": []map[string]any{
				{"connectionId": "prv_0000000000000000000001", "connectionName": "AWS prod", "providerKey": "aws", "cost": "1234.56000000"},
			},
		})
	})
}

func TestCostSummaryDataSourceSendsTheRangeAndMapsTotals(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostSummary(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_cost_summary" "s" {
  workspace_id = %q
  start_date   = "2026-09-01"
  end_date     = "2026-09-30"
  filter       = "provider = 'aws'"
}
`, testWorkspace),
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs/summary", url.Values{
					"workspaceId": {testWorkspace},
					"startDate":   {"2026-09-01"},
					"endDate":     {"2026-09-30"},
					"filter":      {"provider = 'aws'"},
				}),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "total_cost", "1234.56000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "total_list_cost", "1500.00000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "total_effective_cost", "1200.25000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "currency", "EUR"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "change", "-100.50000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "change_percent", "-7.53"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "compared_through_date", "2026-09-28"),
				notSent(api, "/v1/costs/summary", "costBasis", "includeCredits", "includeRefunds", "includeTax"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "cost_basis", "billed"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "include_credits", "true"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "include_refunds", "false"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "include_tax", "false"),
			),
		}},
	})
}

// The API sends changePercent as null when the previous window was not compared, and currency
// as null when the window mixes currencies; both must be null in state, not 0 and "", while a zero
// change stays 0.
func TestCostSummaryDataSourceKeepsNullFiguresNull(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		figures map[string]any
		checks  []resource.TestCheckFunc
	}{
		"not compared, mixed currencies": {
			map[string]any{"currency": nil, "change": nil, "changePercent": nil},
			[]resource.TestCheckFunc{
				resource.TestCheckNoResourceAttr("data.costnative_cost_summary.s", "currency"),
				resource.TestCheckNoResourceAttr("data.costnative_cost_summary.s", "change"),
				resource.TestCheckNoResourceAttr("data.costnative_cost_summary.s", "change_percent"),
				resource.TestCheckNoResourceAttr("data.costnative_cost_summary.s", "compared_through_date"),
			},
		},
		"no change": {
			map[string]any{"currency": "USD", "change": "0.00000000", "changePercent": 0},
			[]resource.TestCheckFunc{
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "currency", "USD"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "change", "0.00000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "change_percent", "0"),
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/costs/summary", func(fakeapi.Request) fakeapi.Response {
				body := map[string]any{"totalCost": "1234.56000000", "totalListCost": "1500.00000000", "totalEffectiveCost": "1200.25000000"}
				maps.Copy(body, tc.figures)
				return fakeapi.JSON(body)
			})

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_cost_summary" "s" {
  workspace_id = %q
  start_date   = "2026-09-01"
  end_date     = "2026-09-30"
}
`, testWorkspace),
					Check: resource.ComposeAggregateTestCheckFunc(tc.checks...),
				}},
			})
		})
	}
}

// Without workspace_id the summary is scoped to the provider's workspace.
func TestCostSummaryDataSourceFallsBackToTheProviderWorkspace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostSummary(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_cost_summary" "s" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs/summary", url.Values{"workspaceId": {testWorkspace}}),
				notSent(api, "/v1/costs/summary", "filter", "includeEstimates"),
				resource.TestCheckNoResourceAttr("data.costnative_cost_summary.s", "total_estimated_cost"),
			),
		}},
	})
}

func TestCostSummaryDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs/summary", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "startDate is before the plan's history floor")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_cost_summary" "s" {
  start_date = "2020-01-01"
  end_date   = "2020-01-31"
}
`,
			ExpectError: regexp.MustCompile(`Failed to get cost summary(.|\n)*history\s+floor`),
		}},
	})
}

// include_estimates asks for the window's unbilled-day estimates, which reach the state beside the
// billed total.
func TestCostSummaryDataSourceReadsTheUnbilledDayEstimates(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs/summary", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"totalCost": "95.00000000", "totalListCost": "95.00000000", "totalEffectiveCost": "95.00000000",
			"totalEstimatedCost": "228.00000000", "currency": "EUR", "topServices": []any{}, "byConnection": []any{},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_cost_summary" "s" {
  workspace_id      = %q
  start_date        = "2026-11-01"
  end_date          = "2026-11-30"
  include_estimates = true
}
`, testWorkspace),
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs/summary", url.Values{"workspaceId": {testWorkspace}, "includeEstimates": {"true"}}),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "total_cost", "95.00000000"),
				resource.TestCheckResourceAttr("data.costnative_cost_summary.s", "total_estimated_cost", "228.00000000"),
			),
		}},
	})
}

// A cost basis is sent as the API names it; an unknown one is refused before any request.
func TestCostSummaryDataSourceSendsTheCostBasis(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostSummary(api)

	config := func(costBasis string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
data "costnative_cost_summary" "s" {
  workspace_id = %q
  start_date   = "2026-09-01"
  end_date     = "2026-09-30"
  cost_basis   = %q
}
`, testWorkspace, costBasis)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      config("net"),
				ExpectError: regexp.MustCompile(`Invalid Attribute Value Match`),
			},
			{
				Config: config("contracted"),
				Check: sentQuery(api, "/v1/costs/summary", url.Values{
					"workspaceId": {testWorkspace},
					"startDate":   {"2026-09-01"},
					"endDate":     {"2026-09-30"},
					"costBasis":   {"contracted"},
				}),
			},
		},
	})
}
