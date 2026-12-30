package datasources_test

import (
	"cmp"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func anomalyJSON() []map[string]any {
	return []map[string]any{
		{
			"id":                   "ano_0000000000000000000001",
			"workspaceId":          "wsp_0000000000000000000001",
			"connectionId":         awsConnection,
			"anomalyDate":          "2026-10-07",
			"serviceName":          "Amazon EC2",
			"region":               "eu-central-1",
			"type":                 "spike",
			"severity":             "high",
			"expectedCost":         "120.50000000",
			"actualCost":           "410.25000000",
			"deviationPercent":     240.46,
			"description":          "EC2 spend tripled",
			"currency":             "EUR",
			"status":               "open",
			"detectedAt":           "2026-10-08T06:00:00Z",
			"attributedResourceId": "i-0abc",
			"resourceContributors": []map[string]any{
				{"accountId": "111111111111", "resourceId": "i-0abc", "increase": "250.50000000"},
				{"accountId": nil, "resourceId": "bucket-logs", "increase": "3.25000000"},
			},
			"attributedSku": "EUC1-BoxUsage:m7i.4xlarge",
			"skuContributors": []map[string]any{
				{"sku": "EUC1-BoxUsage:m7i.4xlarge", "increase": "260.00000000"},
			},
			"riseSplit": map[string]any{"usageChange": "-10.00000000", "rateChange": "300.00000000", "mixChange": "0.00000000", "unsplitChange": "0.25000000"},
			"mainPart":  map[string]any{"part": "rate", "percent": 100, "offset": "usage"},
		},
		{
			"id":               "ano_0000000000000000000002",
			"workspaceId":      "wsp_0000000000000000000002",
			"connectionId":     gcpConnection,
			"anomalyDate":      "2026-10-06",
			"serviceName":      "BigQuery",
			"type":             "spike",
			"severity":         "medium",
			"expectedCost":     "0.00000000",
			"actualCost":       "25.00000000",
			"deviationPercent": nil,
			"currency":         "EUR",
			"status":           "acknowledged",
			"acknowledgedAt":   "2026-10-07T09:00:00Z",
			"detectedAt":       "2026-10-07T06:00:00Z",
		},
		{
			"id":               "ano_0000000000000000000003",
			"workspaceId":      "wsp_0000000000000000000001",
			"connectionId":     awsConnection,
			"anomalyDate":      "2026-10-05",
			"riseStartDate":    "2026-09-14",
			"serviceName":      "Amazon RDS",
			"type":             "lastingIncrease",
			"severity":         "low",
			"expectedCost":     "20.00000000",
			"actualCost":       "28.00000000",
			"deviationPercent": 40,
			"currency":         "EUR",
			"status":           "open",
			"detectedAt":       "2026-10-07T06:00:00Z",
		},
	}
}

func TestAnomaliesDataSourceSendsFiltersAndMapsEachAnomaly(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/anomalies", func(fakeapi.Request) fakeapi.Response {
		return page("/v1/anomalies", "", anomalyJSON()...)
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_anomalies" "a" {
  workspace_id   = "` + testWorkspace + `"
  connection_ids = ["` + awsConnection + `"]
  severities     = ["critical", "high"]
  statuses       = ["acknowledged", "open"]
  start_date     = "2026-10-01"
  end_date       = "2026-10-08"
  limit          = 25
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, "/v1/anomalies", url.Values{
					"workspaceId":   {testWorkspace},
					"connectionIds": {awsConnection},
					"severities":    {"critical", "high"},
					"statuses":      {"acknowledged", "open"},
					"startDate":     {"2026-10-01"},
					"endDate":       {"2026-10-08"},
					"limit":         {"25"},
				}),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.#", "3"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.id", "ano_0000000000000000000001"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.workspace_id", "wsp_0000000000000000000001"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.connection_id", awsConnection),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.anomaly_date", "2026-10-07"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.service_name", "Amazon EC2"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.region", "eu-central-1"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.type", "spike"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.severity", "high"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.expected_cost", "120.50000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.actual_cost", "410.25000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.deviation_percent", "240.46"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.currency", "EUR"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.status", "open"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.0.acknowledged_at"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.detected_at", "2026-10-08T06:00:00Z"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.region"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.deviation_percent"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.1.status", "acknowledged"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.1.acknowledged_at", "2026-10-07T09:00:00Z"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.0.rise_start_date"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.2.type", "lastingIncrease"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.2.rise_start_date", "2026-09-14"),
			),
		}},
	})
}

// The region, resource and SKU an anomaly is attributed to, and their parts, are mapped; an anomaly
// with none, as one stored before the stack attributed SKUs, lists none.
func TestAnomaliesDataSourceMapsTheAttribution(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/anomalies", func(fakeapi.Request) fakeapi.Response {
		return page("/v1/anomalies", "", anomalyJSON()...)
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_anomalies" "a" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.region", "eu-central-1"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.attributed_resource_id", "i-0abc"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.#", "2"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.0.account_id", "111111111111"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.0.resource_id", "i-0abc"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.0.increase", "250.50000000"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.1.account_id"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.resource_contributors.1.resource_id", "bucket-logs"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.attributed_sku", "EUC1-BoxUsage:m7i.4xlarge"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.sku_contributors.#", "1"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.sku_contributors.0.sku", "EUC1-BoxUsage:m7i.4xlarge"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.sku_contributors.0.increase", "260.00000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.rise_split.usage_change", "-10.00000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.rise_split.rate_change", "300.00000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.rise_split.mix_change", "0.00000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.rise_split.unsplit_change", "0.25000000"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.main_part.part", "rate"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.main_part.percent", "100"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.0.main_part.offset", "usage"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.rise_split.usage_change"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.main_part.part"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.attributed_resource_id"),
				resource.TestCheckNoResourceAttr("data.costnative_anomalies.a", "anomalies.1.attributed_sku"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.1.resource_contributors.#", "0"),
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.1.sku_contributors.#", "0"),
			),
		}},
	})
}

// Unset filters are left off the query, so the API applies its own defaults.
func TestAnomaliesDataSourceSendsNoUnsetFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/anomalies", func(fakeapi.Request) fakeapi.Response { return page("/v1/anomalies", "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_anomalies" "a" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.#", "0"),
				sentQuery(api, "/v1/anomalies", url.Values{"limit": {"100"}}),
				notSent(api, "/v1/anomalies",
					"workspaceId", "connectionIds", "severities", "statuses", "startDate", "endDate", "page"),
			),
		}},
	})
}

func TestAnomaliesDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/anomalies", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "endDate must not be before startDate")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_anomalies" "a" {
  start_date = "2026-10-08"
  end_date   = "2026-10-01"
}
`,
			ExpectError: regexp.MustCompile(`Failed to list anomalies(.|\n)*endDate\s+must\s+not\s+be\s+before\s+startDate`),
		}},
	})
}

// Without workspace_id the provider's workspace is read.
func TestAnomaliesDataSourceReadsTheProviderWorkspace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/anomalies", func(fakeapi.Request) fakeapi.Response { return page("/v1/anomalies", "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `data "costnative_anomalies" "a" {}`,
			Check:  sentQuery(api, "/v1/anomalies", url.Values{"workspaceId": {testWorkspace}}),
		}},
	})
}

// A value the API refuses, or would answer with an empty list or a shorter page, is refused at plan.
func TestAnomaliesDataSourceRefusesAnInvalidFilter(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ attribute, want string }{
		"an unknown status":          {`statuses = ["Open"]`, `value must be one of`},
		"an unknown severity":        {`severities = ["high", "severe"]`, `value must be one of`},
		"an empty severity":          {`severities = [""]`, `value must be one of`},
		"a severity in capitals":     {`severities = ["High"]`, `value must be one of`},
		"a workspace for connection": {`connection_ids = ["` + testWorkspace + `"]`, `prv_`},
		"an empty workspace":         {`workspace_id = ""`, `wsp_`},
		"no anomaly":                 {`limit = 0`, `must be at least 1`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + `data "costnative_anomalies" "a" { ` + tc.attribute + ` }`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

func TestAnomaliesDataSourceReadsEveryAnomaly(t *testing.T) {
	t.Parallel()
	const total = 145
	for name, tc := range map[string]struct {
		config string
		want   int
	}{
		"every one without a limit": {``, total},
		"a cap within a page":       {`limit = 45`, 45},
		"a cap past a page":         {`limit = 120`, 120},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET /v1/anomalies", func(r fakeapi.Request) fakeapi.Response {
				limit, err := strconv.Atoi(r.Query.Get("limit"))
				if err != nil {
					limit = 20
				}
				number, _ := strconv.Atoi(cmp.Or(r.Query.Get("page"), "1"))
				var found []map[string]any
				for i := (number - 1) * limit; i < min(number*limit, total); i++ {
					anomaly := maps.Clone(anomalyJSON()[0])
					anomaly["id"] = fmt.Sprintf("anm_%d", i)
					found = append(found, anomaly)
				}
				next := ""
				if number*limit < total {
					next = fmt.Sprintf("/v1/anomalies?limit=%d&page=%d", limit, number+1)
				}
				return page("/v1/anomalies", next, found...)
			})
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + `data "costnative_anomalies" "a" { ` + tc.config + ` }`,
					Check:  resource.TestCheckResourceAttr("data.costnative_anomalies.a", "anomalies.#", strconv.Itoa(tc.want)),
				}},
			})
		})
	}
}
