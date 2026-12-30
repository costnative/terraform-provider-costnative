package datasources_test

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func fakeCosts(api *fakeapi.Server) {
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data": []map[string]any{
				{
					"date": "2026-09-01", "cost": "410.25000000", "listCost": "450.00000000", "effectiveCost": "400.10000000", "currency": "EUR",
					"dimensions": map[string]any{"serviceName": "Amazon EC2", "tag:team": "platform"},
				},
				{
					"date": "2026-09-01", "cost": "12.50000000", "listCost": "12.50000000", "effectiveCost": "12.50000000", "currency": "EUR",
					"dimensions": map[string]any{"serviceName": "Amazon S3", "tag:team": "data"},
				},
			},
			"meta": map[string]any{
				"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "month",
				"totalRowCount": 2, "totalCost": "422.75000000", "currency": "EUR",
				"costBasis": "billed", "includeCredits": true, "includeRefunds": false, "includeTax": false,
			},
		})
	})
}

func TestCostsDataSourceSendsTheQueryAndMapsRows(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCosts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_costs" "c" {
  workspace_id = %q
  start_date   = "2026-09-01"
  end_date     = "2026-09-30"
  granularity  = "month"
  group_by = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }]
  filter       = "provider = 'aws'"
  limit        = 50
}
`, testWorkspace),
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs", url.Values{
					"workspaceId": {testWorkspace},
					"startDate":   {"2026-09-01"},
					"endDate":     {"2026-09-30"},
					"granularity": {"month"},
					"groupBy":     {"serviceName", "tag:team"},
					"filter":      {"provider = 'aws'"},
					"limit":       {"50"},
				}),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.#", "2"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.date", "2026-09-01"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.cost", "410.25000000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.list_cost", "450.00000000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.effective_cost", "400.10000000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.currency", "EUR"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.dimensions.serviceName", "Amazon EC2"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.dimensions.tag:team", "platform"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.1.dimensions.serviceName", "Amazon S3"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "total_cost", "422.75000000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "total_row_count", "2"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "currency", "EUR"),
			),
		}},
	})
}

// An ungrouped query sends no groupBy and no paging, and the provider's workspace scopes it.
func TestCostsDataSourceSendsNoUnsetOption(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCosts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				// An unset limit asks for the API's largest page of cost rows.
				sentQuery(api, "/v1/costs", url.Values{"workspaceId": {testWorkspace}, "limit": {"5000"}}),
				notSent(api, "/v1/costs", "groupBy", "granularity", "filter", "page", "measure", "costBasis", "includeEstimates",
					"includeCredits", "includeRefunds", "includeTax"),
				// What the workspace's reports default to, as the API answers it.
				resource.TestCheckResourceAttr("data.costnative_costs.c", "cost_basis", "billed"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "include_credits", "true"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "include_refunds", "false"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "include_tax", "false"),
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "costs.0.quantity"),
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "costs.0.unit"),
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "costs.0.estimated_cost"),
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "total_estimated_cost"),
			),
		}},
	})
}

// include_estimates asks for the unbilled-day estimates, which reach each row and the total beside
// the billed cost; a row of estimates alone keeps its billed cost 0.
func TestCostsDataSourceReadsTheUnbilledDayEstimates(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data": []map[string]any{
				{
					"date": "2026-11-01", "cost": "5.00000000", "listCost": "5.00000000", "effectiveCost": "5.00000000",
					"estimatedCost": "0.00000000", "currency": "EUR", "dimensions": map[string]any{"serviceName": "Compute"},
				},
				{
					"date": "2026-11-01", "cost": "0.00000000", "listCost": "0.00000000", "effectiveCost": "0.00000000",
					"estimatedCost": "12.00000000", "currency": "EUR", "dimensions": map[string]any{"serviceName": "Cloud Servers"},
				},
			},
			"meta": map[string]any{
				"startDate": "2026-11-01", "endDate": "2026-11-30", "granularity": "day",
				"totalRowCount": 2, "totalCost": "5.00000000", "totalEstimatedCost": "12.00000000", "currency": "EUR",
			},
		})
	})

	config := func(include bool) string {
		return api.ProviderBlock() + fmt.Sprintf(`
data "costnative_costs" "c" {
  workspace_id      = %q
  start_date        = "2026-11-01"
  end_date          = "2026-11-30"
  include_estimates = %t
}
`, testWorkspace, include)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					sentQuery(api, "/v1/costs", url.Values{"workspaceId": {testWorkspace}, "includeEstimates": {"true"}}),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.cost", "5.00000000"),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.estimated_cost", "0.00000000"),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.1.cost", "0.00000000"),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.1.estimated_cost", "12.00000000"),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "total_cost", "5.00000000"),
					resource.TestCheckResourceAttr("data.costnative_costs.c", "total_estimated_cost", "12.00000000"),
				),
			},
			{
				// false is sent as asked, not dropped, so the request says what the configuration does.
				Config: config(false),
				Check: func(*terraform.State) error {
					requests := api.Requests("GET", "/v1/costs")
					if got := requests[len(requests)-1].Query.Get("includeEstimates"); got != "false" {
						return fmt.Errorf("include_estimates = false sent includeEstimates=%q", got)
					}
					return nil
				},
			},
		},
	})
}

// A usage query sends its measure, and each row's quantity and unit reach the state.
func TestCostsDataSourceReadsUsageQuantityAndUnit(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data": []map[string]any{{
				"date": "2026-09-01", "cost": "410.25000000", "listCost": "450.00000000", "effectiveCost": "400.10000000", "currency": "EUR",
				"dimensions": map[string]any{"serviceName": "Amazon EC2"}, "quantity": 730.5, "unit": "Hours",
			}},
			"meta": map[string]any{
				"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "day", "measure": "usage",
				"totalRowCount": 1, "totalCost": "410.25000000", "currency": "EUR",
			},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by = [{ dimension = "serviceName" }]
  measure    = "usage"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs", url.Values{"measure": {"usage"}}),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.quantity", "730.5"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.unit", "Hours"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.cost", "410.25000000"),
			),
		}},
	})
}

func TestCostsDataSourceRefusesAnUnknownMeasure(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  measure    = "tokens"
}
`,
			ExpectError: regexp.MustCompile(`value must be one of`),
		}},
	})
}

func TestCostsDataSourceRefusesMoreThanFourGroupings(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by = [{ dimension = "provider" }, { dimension = "serviceName" }, { dimension = "region" }, { dimension = "subAccount" }, { dimension = "tag", key = "team" }]
}
`,
			ExpectError: regexp.MustCompile(`list must contain at most 4 elements`),
		}},
	})
}

// A count of a dimension sends it as a slot, its key after the first colon, beside four groupings,
// and a read that names none sends none.
func TestCostsDataSourceCountsADimension(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		countOf string
		want    []string
	}{
		"a dimension": {`count_of = { dimension = "subAccount" }`, []string{"subAccount"}},
		"a tag":       {`count_of = { dimension = "tag", key = "cost:team" }`, []string{"tag:cost:team"}},
		"resources":   {"", nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
				return fakeapi.JSON(map[string]any{
					"links": map[string]any{"self": "/v1/costs"},
					"data": []map[string]any{{
						"date": "2026-09-01", "cost": "1", "listCost": "1", "effectiveCost": "1", "currency": "EUR", "quantity": 3,
						"dimensions": map[string]any{"provider": "aws", "serviceName": "Amazon EC2", "region": "eu-west-1", "tag:team": "web"},
					}},
					"meta": map[string]any{"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "day", "measure": "count",
						"totalRowCount": 1, "totalCost": "1", "currency": "EUR"},
				})
			})

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by = [{ dimension = "provider" }, { dimension = "serviceName" }, { dimension = "region" }, { dimension = "tag", key = "team" }]
  measure    = "count"
  ` + c.countOf + `
}
`,
					Check: resource.ComposeAggregateTestCheckFunc(
						func(*terraform.State) error {
							query := api.LastRequest(http.MethodGet, "/v1/costs").Query
							if got := query["countOf"]; !slices.Equal(got, c.want) {
								return fmt.Errorf("countOf = %v, want %v", got, c.want)
							}
							if got := query["groupBy"]; len(got) != 4 {
								return fmt.Errorf("groupBy = %v, want four slots", got)
							}
							return nil
						},
						resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.quantity", "3"),
					),
				}},
			})
		})
	}
}

func TestCostsDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Segment grouping needs a workspace")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by = [{ dimension = "segment" }]
}
`,
			ExpectError: regexp.MustCompile(`Failed to query cost data(.|\n)*Segment\s+grouping\s+needs\s+a\s+workspace`),
		}},
	})
}

// A row's dimensions are keyed as the query names each grouping, a key holding a colon included.
func TestCostsDataSourceKeysDimensionsByDimensionAndKey(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data": []map[string]any{{
				"date": "2026-09-01", "cost": "1.00000000", "listCost": "1.00000000", "effectiveCost": "1.00000000", "currency": "EUR",
				"dimensions": map[string]any{"serviceName": "Amazon S3", "tag:aws:createdBy": "alice"},
			}},
			"meta": map[string]any{
				"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "day",
				"totalRowCount": 1, "totalCost": "1.00000000", "currency": "EUR",
			},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  group_by   = [{ dimension = "serviceName" }, { dimension = "tag", key = "aws:createdBy" }]
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/costs", url.Values{"groupBy": {"serviceName", "tag:aws:createdBy"}}),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.dimensions.%", "2"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.dimensions.serviceName", "Amazon S3"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.dimensions.tag:aws:createdBy", "alice"),
			),
		}},
	})
}

// A dimension is written exactly as the API names it, and segments are not counted: each is refused
// before any request.
func TestCostsDataSourceRefusesAnUnknownDimension(t *testing.T) {
	t.Parallel()
	for name, argument := range map[string]string{
		"another spelling":  `group_by = [{ dimension = "ServiceName" }]`,
		"a counted segment": `count_of = { dimension = "segment" }`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  ` + argument + `
}
`,
					ExpectError: regexp.MustCompile(`Invalid Attribute Value Match`),
				}},
			})
		})
	}
}

// A window that mixes currencies has no total: null in the state, not 0.
func TestCostsDataSourceKeepsAMissingTotalNull(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data":  []map[string]any{},
			"meta": map[string]any{
				"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "day",
				"totalRowCount": 0, "totalCost": nil, "currency": nil,
			},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "total_cost"),
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "currency"),
			),
		}},
	})
}

// An hourly read carries each row's UTC hour and the connections without hours; a daily row has no
// hour, and a read by any other granularity names no connection.
func TestCostsDataSourceReadsTheHours(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/costs", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": "/v1/costs"},
			"data": []map[string]any{
				{"date": "2026-11-27", "hour": "2026-11-27T14:00:00Z", "cost": "5.00000000", "listCost": "5.00000000", "effectiveCost": "5.00000000", "currency": "EUR"},
			},
			"meta": map[string]any{
				"startDate": "2026-11-27", "endDate": "2026-11-27", "granularity": "hour",
				"totalRowCount": 1, "totalCost": "5.00000000", "currency": "EUR", "connectionsWithoutHours": []string{"prv_aws"},
			},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date  = "2026-11-27"
  end_date    = "2026-11-27"
  granularity = "hour"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.0.hour", "2026-11-27T14:00:00Z"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "connections_without_hours.#", "1"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "connections_without_hours.0", "prv_aws"),
			),
		}},
	})
}

func TestCostsDataSourceDailyRowsHaveNoHour(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCosts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckNoResourceAttr("data.costnative_costs.c", "costs.0.hour"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "connections_without_hours.#", "0"),
			),
		}},
	})
}

// A cost basis is sent as the API names it.
func TestCostsDataSourceSendsTheCostBasis(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCosts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `
data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
  cost_basis = "list"
}
`,
			Check: sentQuery(api, "/v1/costs", url.Values{
				"workspaceId": {testWorkspace}, "limit": {"5000"}, "costBasis": {"list"},
			}),
		}},
	})
}

// costDay is one row of a read that asked for days.
func costDay(day int) map[string]any {
	return map[string]any{
		"date": fmt.Sprintf("2026-09-%02d", day%30+1), "cost": "1.00000000", "listCost": "1.00000000", "effectiveCost": "1.00000000",
		"currency": "EUR", "dimensions": map[string]any{},
	}
}

// pagedCosts answers total rows in pages of the asked size. changesAfter, when not zero, is the request that finds
// the data changed, which the API refuses while the version of an earlier page is sent.
func pagedCosts(api *fakeapi.Server, total, changesAfter int) {
	asked, version := 0, "v1"
	api.Handle("GET /v1/costs", func(r fakeapi.Request) fakeapi.Response {
		if asked++; asked == changesAfter {
			version = "v2"
		}
		if sent := r.Query.Get("dataVersion"); sent != "" && sent != version {
			return fakeapi.Problem(http.StatusConflict, "data_changed", "The data changed since that page.")
		}
		limit, _ := strconv.Atoi(r.Query.Get("limit"))
		number, _ := strconv.Atoi(cmp.Or(r.Query.Get("page"), "1"))
		rows := []map[string]any{}
		for i := (number - 1) * limit; i < min(number*limit, total); i++ {
			rows = append(rows, costDay(i))
		}
		links := map[string]any{"self": "/v1/costs"}
		if number*limit < total {
			links["next"] = fmt.Sprintf("/v1/costs?page=%d", number+1)
		}
		return fakeapi.JSON(map[string]any{
			"links": links, "data": rows,
			"meta": map[string]any{
				"startDate": "2026-09-01", "endDate": "2026-09-30", "granularity": "day", "totalRowCount": total,
				"totalCost": fmt.Sprintf("%d.00000000", total), "currency": "EUR", "costBasis": "billed", "dataVersion": version,
				"historyStartDate": "2026-06-01",
			},
		})
	})
}

const everyCost = `data "costnative_costs" "c" {}`

func TestCostsDataSourceReadsEveryPage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	pagedCosts(api, 7000, 0)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_costs" "c" { date_range = "last30Days" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.#", "7000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "total_row_count", "7000"),
				resource.TestCheckResourceAttr("data.costnative_costs.c", "history_start_date", "2026-06-01"),
				func(*terraform.State) error {
					requests := api.Requests(http.MethodGet, "/v1/costs")
					if first, second := requests[0].Query, requests[1].Query; first.Has("dataVersion") || second.Get("dataVersion") != "v1" || second.Get("page") != "2" {
						return fmt.Errorf("asked %v and then %v, want the second page of the first one's data", first, second)
					} else if first.Get("dateRange") != "last30Days" || second.Has("dateRange") ||
						second.Get("startDate") != "2026-09-01" || second.Get("endDate") != "2026-09-30" {
						return fmt.Errorf("asked %v and then %v, want the second page of the first one's days", first, second)
					}
					return nil
				},
			),
		}},
	})
}

func TestCostsDataSourceCapsTheRowsAtLimit(t *testing.T) {
	t.Parallel()
	for limit, pages := range map[int]int{3: 1, 5000: 1, 5001: 2} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			pagedCosts(api, 7000, 0)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + fmt.Sprintf(`data "costnative_costs" "c" { limit = %d }`, limit),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.#", strconv.Itoa(limit)),
						resource.TestCheckResourceAttr("data.costnative_costs.c", "total_row_count", "7000"),
						func(*terraform.State) error {
							if last := api.LastRequest(http.MethodGet, "/v1/costs").Query.Get("page"); cmp.Or(last, "1") != strconv.Itoa(pages) {
								return fmt.Errorf("last asked page %q, want %d", last, pages)
							}
							return nil
						},
					),
				}},
			})
		})
	}
}

// A sync between two pages would repeat rows or leave some out, so the read starts over.
func TestCostsDataSourceReadsAgainWhenTheDataChanges(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	pagedCosts(api, 7000, 2)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + everyCost,
			Check:  resource.TestCheckResourceAttr("data.costnative_costs.c", "costs.#", "7000"),
		}},
	})
}

// The API pages no further than 100,000 rows, so a longer read says what to ask instead.
func TestCostsDataSourceRefusesMoreRowsThanTheAPIPages(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	pagedCosts(api, 100_001, 0)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + everyCost,
			ExpectError: regexp.MustCompile(`(?s)Too many cost rows.*100001\s+rows.*granularity`),
		}},
	})
	if asked := len(api.Requests(http.MethodGet, "/v1/costs")); asked > 4 {
		t.Errorf("sent %d reads before refusing, want the first page to decide", asked)
	}
}

func TestCostReadsTakeTheContractsWindowAndFilters(t *testing.T) {
	t.Parallel()
	for name, path := range map[string]string{"costs": "/v1/costs", "cost_summary": "/v1/costs/summary"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeCosts(api)
			fakeCostSummary(api)
			address := "data.costnative_" + name + ".c"
			unset := []string{"dateRange", "startDate", "endDate", "connectionIds", "savedFilterId", "dataVersion"}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: api.ProviderBlock() + fmt.Sprintf("data \"costnative_%s\" \"c\" {}", name),
						Check: resource.ComposeAggregateTestCheckFunc(
							notSent(api, path, unset...),
							resource.TestCheckResourceAttrSet(address, "start_date"),
							resource.TestCheckNoResourceAttr(address, "history_start_date"),
						),
					},
					{
						Config: api.ProviderBlock() + fmt.Sprintf(`
data "costnative_%s" "c" {
  workspace_id    = %q
  date_range      = "lastMonth"
  connection_ids  = ["prv_0000000000000000000001"]
  saved_filter_id = "flt_0000000000000000000001"
}`, name, testWorkspace),
						Check: func(*terraform.State) error {
							sent := api.LastRequest(http.MethodGet, path).Query
							for key, want := range map[string]string{
								"dateRange": "lastMonth", "connectionIds": "prv_0000000000000000000001", "savedFilterId": "flt_0000000000000000000001",
							} {
								if sent.Get(key) != want {
									return fmt.Errorf("sent %s=%q, want %q", key, sent.Get(key), want)
								}
							}
							return nil
						},
					},
				},
			})
		})
	}
}

func TestCostReadsRefuseAWindowTheAPIWould(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ window, want string }{
		"one date alone":        {`start_date = "2026-09-01"`, `end_date`},
		"a range and its days":  {"date_range = \"lastMonth\"\n start_date = \"2026-09-01\"\n end_date = \"2026-09-30\"", `date_range`},
		"custom without a date": {`date_range = "custom"`, `value must be one of`},
		"two filters":           {"filter = \"costs.provider = 'aws'\"\n saved_filter_id = \"flt_1\"", `saved_filter_id`},
	} {
		for _, read := range []string{"costs", "cost_summary"} {
			t.Run(read+"/"+name, func(t *testing.T) {
				t.Parallel()
				api := fakeapi.New(t)
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: factories,
					Steps: []resource.TestStep{{
						Config:      api.ProviderBlock() + fmt.Sprintf("data \"costnative_%s\" \"c\" {\n %s\n}", read, tc.window),
						ExpectError: regexp.MustCompile(tc.want),
					}},
				})
			})
		}
	}
}
