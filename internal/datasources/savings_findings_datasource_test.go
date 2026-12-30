package datasources_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/datasources"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const savingsFindingsPath = "/v1/savings-findings"

// savingsFindingJSON is an item a provider's engine generated and measured, one a member wrote and
// nobody has acted on, which leaves every optional field out, and one that was declined.
func savingsFindingJSON() []map[string]any {
	return []map[string]any{
		{
			"id":                     "sav_0000000000000000000001",
			"workspaceId":            testWorkspace,
			"title":                  "Rightsize i-0abc to m7i.large",
			"evidence":               "CPU under 5% for 14 days",
			"estimatedMonthlySaving": "412.50000000",
			"currency":               "EUR",
			"estimateBasis":          "Provider estimate",
			"ownerName":              "Platform",
			"ownerSegmentId":         "seg_0000000000000000000001",
			"ownerSegmentName":       "Payments",
			"confidence":             "high",
			"risk":                   "low",
			"effort":                 "medium",
			"status":                 "verified",
			"verifiedMonthlySaving":  "398.10000000",
			"source":                 "awsCostOptimizationHub",
			"type":                   "rightsizing",
			"resourceId":             "arn:aws:ec2:eu-central-1:111111111111:instance/i-0abc",
			"filterQuery":            "costs.resource_id = 'i-0abc'",
			"accountId":              "111111111111",
			"region":                 "eu-central-1",
			"lastSeenAt":             "2026-10-20T06:00:00Z",
			"lastMeasurement": map[string]any{
				"outcome": "realized", "filterQuery": "costs.resource_id = 'i-0abc'", "monthlySaving": "398.10000000",
				"measuredAt": "2026-10-21T06:00:00Z",
			},
			"acceptedAt":    "2026-10-02T09:00:00Z",
			"implementedAt": "2026-10-05T09:00:00Z",
			"verifiedAt":    "2026-10-21T06:00:00Z",
			"createdAt":     "2026-10-01T06:00:00Z",
			"updatedAt":     "2026-10-21T06:00:00Z",
		},
		{
			"id":                     "sav_0000000000000000000002",
			"workspaceId":            testWorkspace,
			"title":                  "Delete unattached volumes",
			"evidence":               "Twelve volumes attached to nothing",
			"estimatedMonthlySaving": "80.00000000",
			"currency":               "USD",
			"estimateBasis":          "Billed cost",
			"ownerName":              "Storage team",
			"confidence":             "medium",
			"risk":                   "medium",
			"effort":                 "low",
			"status":                 "open",
			"source":                 "manual",
			"createdAt":              "2026-10-03T08:00:00Z",
		},
		{
			"id":                     "sav_0000000000000000000003",
			"workspaceId":            testWorkspace,
			"title":                  "Buy a one-year Savings Plan",
			"evidence":               "Steady compute for 90 days",
			"estimatedMonthlySaving": "950.00000000",
			"currency":               "EUR",
			"estimateBasis":          "Provider estimate",
			"ownerName":              "Platform",
			"confidence":             "high",
			"risk":                   "medium",
			"effort":                 "low",
			"status":                 "declined",
			"declineReason":          "The workload moves to Azure in March",
			"savingsDeclineRuleId":   "sdr_0000000000000000000001",
			"recommendationType":     "ComputeSavingsPlans",
			"source":                 "awsCostExplorer",
			"declinedAt":             "2026-10-07T11:30:00Z",
			"createdAt":              "2026-10-04T08:00:00Z",
			"updatedAt":              "2026-10-08T06:00:00Z",
		},
	}
}

func TestSavingsFindingsDataSourceSendsFiltersAndMapsEachFinding(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+savingsFindingsPath, func(fakeapi.Request) fakeapi.Response {
		return page(savingsFindingsPath, "", savingsFindingJSON()...)
	})
	const address = "data.costnative_savings_findings.s"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_savings_findings" "s" {
  workspace_id       = "` + testWorkspace + `"
  stages             = ["closed", "verified"]
  sources            = ["awsCostOptimizationHub", "manual"]
  types              = ["idle", "rightsizing"]
  connection_ids     = ["` + awsConnection + `"]
  min_monthly_saving = "100.5"
  account_ids        = ["111111111111", "222222222222"]
  regions            = ["eu-central-1", "eu-west-1"]
  found_within_days  = 30
  efforts            = ["low", "medium"]
  sort               = "largestSaving"
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, savingsFindingsPath, url.Values{
					"workspaceId":      {testWorkspace},
					"stages":           {"closed", "verified"},
					"sources":          {"awsCostOptimizationHub", "manual"},
					"types":            {"idle", "rightsizing"},
					"connectionIds":    {awsConnection},
					"minMonthlySaving": {"100.5"},
					"accountIds":       {"111111111111", "222222222222"},
					"regions":          {"eu-central-1", "eu-west-1"},
					"foundWithinDays":  {"30"},
					"efforts":          {"low", "medium"},
					"sort":             {"largestSaving"},
				}),
				resource.TestCheckResourceAttr(address, "savings_findings.#", "3"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.id", "sav_0000000000000000000001"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.title", "Rightsize i-0abc to m7i.large"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.evidence", "CPU under 5% for 14 days"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.estimated_monthly_saving", "412.50000000"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.currency", "EUR"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.estimate_basis", "Provider estimate"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.owner_name", "Platform"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.owner_segment_id", "seg_0000000000000000000001"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.owner_segment_name", "Payments"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.confidence", "high"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.risk", "low"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.effort", "medium"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.status", "verified"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.verified_monthly_saving", "398.10000000"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.source", "awsCostOptimizationHub"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.type", "rightsizing"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.resource_id", "arn:aws:ec2:eu-central-1:111111111111:instance/i-0abc"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.filter_query", "costs.resource_id = 'i-0abc'"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.account_id", "111111111111"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.region", "eu-central-1"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.last_seen_at", "2026-10-20T06:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.last_measurement.outcome", "realized"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.last_measurement.filter_query", "costs.resource_id = 'i-0abc'"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.last_measurement.monthly_saving", "398.10000000"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.last_measurement.measured_at", "2026-10-21T06:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.accepted_at", "2026-10-02T09:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.implemented_at", "2026-10-05T09:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.verified_at", "2026-10-21T06:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.created_at", "2026-10-01T06:00:00Z"),
				resource.TestCheckResourceAttr(address, "savings_findings.0.updated_at", "2026-10-21T06:00:00Z"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.0.declined_at"),
				resource.TestCheckResourceAttr(address, "savings_findings.1.status", "open"),
				resource.TestCheckResourceAttr(address, "savings_findings.1.source", "manual"),
				resource.TestCheckResourceAttr(address, "savings_findings.1.currency", "USD"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.type"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.owner_segment_id"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.owner_segment_name"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.decline_reason"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.savings_decline_rule_id"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.recommendation_type"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.verified_monthly_saving"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.resource_id"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.account_id"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.region"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.last_measurement.outcome"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.last_seen_at"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.accepted_at"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.1.updated_at"),
				resource.TestCheckResourceAttr(address, "savings_findings.2.status", "declined"),
				resource.TestCheckResourceAttr(address, "savings_findings.2.decline_reason", "The workload moves to Azure in March"),
				resource.TestCheckResourceAttr(address, "savings_findings.2.savings_decline_rule_id", "sdr_0000000000000000000001"),
				resource.TestCheckResourceAttr(address, "savings_findings.2.recommendation_type", "ComputeSavingsPlans"),
				resource.TestCheckResourceAttr(address, "savings_findings.2.declined_at", "2026-10-07T11:30:00Z"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.2.accepted_at"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.2.implemented_at"),
				resource.TestCheckNoResourceAttr(address, "savings_findings.2.verified_at"),
			),
		}},
	})
}

// Without workspace_id the provider's workspace is read, and unset filters are left off the query,
// so the API applies its own defaults: every status, newest first.
func TestSavingsFindingsDataSourceReadsTheProviderWorkspaceAndSendsNoUnsetFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+savingsFindingsPath, func(fakeapi.Request) fakeapi.Response { return page(savingsFindingsPath, "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `data "costnative_savings_findings" "s" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_savings_findings.s", "savings_findings.#", "0"),
				sentQuery(api, savingsFindingsPath, url.Values{"workspaceId": {testWorkspace}}),
				notSent(api, savingsFindingsPath, "stages", "sources", "types", "connectionIds", "minMonthlySaving",
					"accountIds", "regions", "foundWithinDays", "ownerSegmentId", "ownerName", "withoutOwner", "efforts", "sort"),
			),
		}},
	})
}

// The queue is read to its last page, not only its first.
func TestSavingsFindingsDataSourceReadsEveryPage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	items := make([]any, 101)
	for i := range items {
		item := savingsFindingJSON()[1]
		item["id"] = fmt.Sprintf("sav_%022d", i+1)
		items[i] = item
	}
	api.Handle("GET "+savingsFindingsPath, func(r fakeapi.Request) fakeapi.Response {
		return fakeapi.Page(r, savingsFindingsPath, items)
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_savings_findings" "s" { workspace_id = "` + testWorkspace + `" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_savings_findings.s", "savings_findings.#", "101"),
				resource.TestCheckResourceAttr("data.costnative_savings_findings.s", "savings_findings.100.id", "sav_0000000000000000000101"),
			),
		}},
	})
}

// What the API refuses is the read's error.
func TestSavingsFindingsDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+savingsFindingsPath, func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusNotFound, "not_found", "The workspace was not found")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_savings_findings" "s" {
  workspace_id = "` + testWorkspace + `"
}
`,
			ExpectError: regexp.MustCompile(`Failed to list savings findings(.|\n)*The\s+workspace\s+was\s+not\s+found`),
		}},
	})
}

func TestSavingsFindingsDataSourceWithoutAWorkspaceIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_savings_findings" "s" {}`,
			ExpectError: regexp.MustCompile(`No workspace for the savings queue`),
		}},
	})
	if requests := api.Requests(http.MethodGet, savingsFindingsPath); len(requests) != 0 {
		t.Errorf("sent %d requests without a workspace", len(requests))
	}
}

// An empty set filters by none, as an omitted one does.
func TestSavingsFindingsDataSourceSendsNoFilterForAnEmptySet(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+savingsFindingsPath, func(fakeapi.Request) fakeapi.Response { return page(savingsFindingsPath, "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_savings_findings" "s" {
  workspace_id   = "` + testWorkspace + `"
  sources        = []
  types          = []
  connection_ids = []
  account_ids    = []
  regions        = []
  efforts        = []
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_savings_findings.s", "account_ids.#", "0"),
				sentQuery(api, savingsFindingsPath, url.Values{"workspaceId": {testWorkspace}}),
				notSent(api, savingsFindingsPath, "sources", "types", "connectionIds", "accountIds", "regions", "efforts"),
			),
		}},
	})
}

// A filter past the limits the API refuses with a 400 is refused at plan time.
func TestSavingsFindingsDataSourceRefusesAnInvalidFilter(t *testing.T) {
	t.Parallel()
	const tooMany = `[for i in range(51) : "account-${i}"]`
	const tooLong = `[join("", [for i in range(257) : "a"])]`
	for name, tc := range map[string]struct{ attribute, want string }{
		"a minimum that is no amount": {`min_monthly_saving = "100 EUR"`, `Invalid amount`},
		"an unknown sort":             {`sort = "oldest"`, `value must be one of`},
		"an unknown stage":            {`stages = ["pending"]`, `value must be one of`},
		"an unknown source":           {`sources = ["awsAdvisor"]`, `value must be one of`},
		"an unknown type":             {`types = ["resize"]`, `value must be one of`},
		"an effort in capitals":       {`efforts = ["Low"]`, `value must be one of`},
		"a connection that is none":   {`connection_ids = ["111111111111"]`, `prv_`},
		"no day":                      {`found_within_days = 0`, `must be between 1 and 365`},
		"more than a year":            {`found_within_days = 366`, `must be between 1 and 365`},
		"a segment and a name":        {"\n  owner_segment_id = \"seg_1\"\n  owner_name = \"Dana\"\n", `(?s)owner_name.*cannot\s+be\s+specified`},
		"an empty owner":              {`owner_name = ""`, `must be 1 to 200\s+characters`},
		"an empty segment":            {`owner_segment_id = ""`, `Invalid token format`},
		"a segment and nobody":        {"\n  owner_segment_id = \"seg_1\"\n  without_owner = true\n", `(?s)without_owner.*cannot\s+be\s+specified`},
		"a name and nobody":           {"\n  owner_name = \"Dana\"\n  without_owner = true\n", `(?s)without_owner.*cannot\s+be\s+specified`},
		"an unknown effort":           {`efforts = ["tiny"]`, `value must be one of`},
		"51 accounts":                 {`account_ids = ` + tooMany, `at most 50\s+elements`},
		"51 connections":              {`connection_ids = [for i in range(51) : "prv_${i}"]`, `at most 50\s+elements`},
		"51 regions":                  {`regions = ` + tooMany, `at most 50\s+elements`},
		"an account that is too long": {`account_ids = ` + tooLong, `must be 1 to 256\s+characters`},
		"an empty region":             {`regions = [""]`, `must be 1 to 256\s+characters`},
		"an account that is null":     {`account_ids = [null]`, `Null Set Value`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + `data "costnative_savings_findings" "s" { ` + tc.attribute + ` }`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

func TestSavingsFindingsDataSourceRefusesProviderDataOfAnotherType(t *testing.T) {
	t.Parallel()
	configureRefusesOtherProviderData(t, datasources.NewSavingsFindingsDataSource())
}

// configureRefusesOtherProviderData checks that a data source handed provider data other than the
// session, as the bare SDK client a wiring slip would hand it, says so rather than reading with no client later, and that one handed none, as Terraform's validation pass does, configures nothing.
func configureRefusesOtherProviderData(t *testing.T, ds datasource.DataSource) {
	t.Helper()
	configurable, ok := ds.(datasource.DataSourceWithConfigure)
	if !ok {
		t.Fatalf("%T has no Configure", ds)
	}
	var none datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{}, &none)
	if none.Diagnostics.HasError() {
		t.Errorf("configured without provider data: %v", none.Diagnostics)
	}
	var other datasource.ConfigureResponse
	configurable.Configure(context.Background(), datasource.ConfigureRequest{ProviderData: &costnative.Client{}}, &other)
	if !other.Diagnostics.HasError() || other.Diagnostics[0].Summary() != "Unexpected DataSource Configure Type" {
		t.Errorf("configured with a client: %v, want the unexpected type refused", other.Diagnostics)
	}
}

// A without_owner of false filters nothing, so it goes beside either owner and is not sent.
func TestSavingsFindingsDataSourceSendsTheOwnerFilterItIsGiven(t *testing.T) {
	t.Parallel()
	for name, filter := range map[string]struct{ config, param, value string }{
		"segment":              {`owner_segment_id = "seg_1"`, "ownerSegmentId", "seg_1"},
		"name":                 {`owner_name = "Dana"`, "ownerName", "Dana"},
		"nobody":               {`without_owner = true`, "withoutOwner", "true"},
		"segment beside false": {"owner_segment_id = \"seg_1\"\n  without_owner = false", "ownerSegmentId", "seg_1"},
		"name beside false":    {"owner_name = \"Dana\"\n  without_owner = false", "ownerName", "Dana"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			unsent := slices.DeleteFunc([]string{"ownerSegmentId", "ownerName", "withoutOwner"}, func(p string) bool { return p == filter.param })
			api := fakeapi.New(t)
			api.Handle("GET "+savingsFindingsPath, func(fakeapi.Request) fakeapi.Response { return page(savingsFindingsPath, "") })
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) +
						fmt.Sprintf("data \"costnative_savings_findings\" \"s\" {\n  %s\n}", filter.config),
					Check: resource.ComposeAggregateTestCheckFunc(
						sentQuery(api, savingsFindingsPath, url.Values{"workspaceId": {testWorkspace}, filter.param: {filter.value}}),
						notSent(api, savingsFindingsPath, unsent...)),
				}},
			})
		})
	}
}
