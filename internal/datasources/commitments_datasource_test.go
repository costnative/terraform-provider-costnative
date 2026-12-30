package datasources_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/datasources"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const commitmentsPath = "/v1/commitments"

// commitmentJSON is a running Savings Plan with every figure, and a reservation the provider states
// no end or term for, which leaves every optional field out.
func commitmentJSON() []map[string]any {
	return []map[string]any{
		{
			"id":                   "arn:aws:savingsplans::111111111111:savingsplan/sp-0abc",
			"connectionId":         awsConnection,
			"connectionName":       "AWS production",
			"provider":             "aws",
			"type":                 "savingsPlan",
			"description":          "Compute Savings Plan",
			"accountId":            "111111111111",
			"region":               "eu-central-1",
			"serviceName":          "Amazon EC2",
			"status":               "expiring",
			"providerStatus":       "Active",
			"startsAt":             "2023-11-01T00:00:00Z",
			"endsAt":               "2026-11-01T00:00:00Z",
			"daysUntilExpiry":      7,
			"termYears":            3,
			"paymentOption":        "noUpfront",
			"hourlyCommitment":     "1.25000000",
			"fullTermCost":         "32850.00000000",
			"utilizationPercent":   92.5,
			"unusedCost":           "67.50000000",
			"currency":             "USD",
			"utilizationStartDate": "2026-09-25",
			"utilizationEndDate":   "2026-10-24",
			"lastReadAt":           "2026-10-25T05:00:00Z",
		},
		{
			"id":                   "ri-0def",
			"connectionId":         awsConnection,
			"connectionName":       "AWS production",
			"provider":             "aws",
			"type":                 "reservation",
			"description":          "db.r6g.large",
			"accountId":            "111111111111",
			"region":               "eu-west-1",
			"serviceName":          "Amazon RDS",
			"status":               "unknown",
			"providerStatus":       "Active",
			"currency":             "USD",
			"utilizationStartDate": "2026-09-25",
			"utilizationEndDate":   "2026-10-24",
			"lastReadAt":           "2026-10-25T05:00:00Z",
		},
	}
}

func TestCommitmentsDataSourceSendsFiltersAndMapsEachCommitment(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+commitmentsPath, func(fakeapi.Request) fakeapi.Response {
		return page(commitmentsPath, "", commitmentJSON()...)
	})
	const address = "data.costnative_commitments.c"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_commitments" "c" {
  workspace_id    = "` + testWorkspace + `"
  provider_keys   = ["aws", "azure"]
  statuses        = ["active", "expiring"]
  types           = ["savingsPlan"]
  service_names   = ["Amazon EC2", "Amazon RDS"]
  account_ids     = ["111111111111", "222222222222"]
  regions         = ["eu-central-1", "eu-west-1"]
  term_years      = 3
  payment_options = ["noUpfront"]
}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				sentQuery(api, commitmentsPath, url.Values{
					"workspaceId":    {testWorkspace},
					"providers":      {"aws", "azure"},
					"statuses":       {"active", "expiring"},
					"types":          {"savingsPlan"},
					"serviceNames":   {"Amazon EC2", "Amazon RDS"},
					"accountIds":     {"111111111111", "222222222222"},
					"regions":        {"eu-central-1", "eu-west-1"},
					"termYears":      {"3"},
					"paymentOptions": {"noUpfront"},
				}),
				resource.TestCheckResourceAttr(address, "commitments.#", "2"),
				resource.TestCheckResourceAttr(address, "commitments.0.id", "arn:aws:savingsplans::111111111111:savingsplan/sp-0abc"),
				resource.TestCheckResourceAttr(address, "commitments.0.connection_id", awsConnection),
				resource.TestCheckResourceAttr(address, "commitments.0.connection_name", "AWS production"),
				resource.TestCheckResourceAttr(address, "commitments.0.provider_key", "aws"),
				resource.TestCheckResourceAttr(address, "commitments.0.type", "savingsPlan"),
				resource.TestCheckResourceAttr(address, "commitments.0.description", "Compute Savings Plan"),
				resource.TestCheckResourceAttr(address, "commitments.0.account_id", "111111111111"),
				resource.TestCheckResourceAttr(address, "commitments.0.region", "eu-central-1"),
				resource.TestCheckResourceAttr(address, "commitments.0.service_name", "Amazon EC2"),
				resource.TestCheckResourceAttr(address, "commitments.0.status", "expiring"),
				resource.TestCheckResourceAttr(address, "commitments.0.provider_status", "Active"),
				resource.TestCheckResourceAttr(address, "commitments.0.starts_at", "2023-11-01T00:00:00Z"),
				resource.TestCheckResourceAttr(address, "commitments.0.ends_at", "2026-11-01T00:00:00Z"),
				resource.TestCheckResourceAttr(address, "commitments.0.days_until_expiry", "7"),
				resource.TestCheckResourceAttr(address, "commitments.0.term_years", "3"),
				resource.TestCheckResourceAttr(address, "commitments.0.payment_option", "noUpfront"),
				resource.TestCheckResourceAttr(address, "commitments.0.hourly_commitment", "1.25000000"),
				resource.TestCheckResourceAttr(address, "commitments.0.full_term_cost", "32850.00000000"),
				resource.TestCheckResourceAttr(address, "commitments.0.utilization_percent", "92.5"),
				resource.TestCheckResourceAttr(address, "commitments.0.unused_cost", "67.50000000"),
				resource.TestCheckResourceAttr(address, "commitments.0.currency", "USD"),
				resource.TestCheckResourceAttr(address, "commitments.0.utilization_start_date", "2026-09-25"),
				resource.TestCheckResourceAttr(address, "commitments.0.utilization_end_date", "2026-10-24"),
				resource.TestCheckResourceAttr(address, "commitments.0.last_read_at", "2026-10-25T05:00:00Z"),
				resource.TestCheckResourceAttr(address, "commitments.1.status", "unknown"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.starts_at"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.ends_at"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.days_until_expiry"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.term_years"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.payment_option"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.hourly_commitment"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.full_term_cost"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.utilization_percent"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.unused_cost"),
				resource.TestCheckNoResourceAttr(address, "commitments.0.remaining_amount"),
				resource.TestCheckNoResourceAttr(address, "commitments.1.remaining_amount"),
			),
		}},
	})
}

// An Azure consumption commitment states what remains of it to spend, and names no account or hourly rate.
func TestCommitmentsDataSourceMapsAConsumptionCommitmentsRemainder(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+commitmentsPath, func(fakeapi.Request) fakeapi.Response {
		return page(commitmentsPath, "", map[string]any{
			"id":                   "/providers/Microsoft.Billing/billingAccounts/a:b_2019-05-31/providers/Microsoft.Consumption/lots/lot1",
			"connectionId":         awsConnection,
			"connectionName":       "Azure billing",
			"provider":             "azure",
			"type":                 "consumptionCommitment",
			"description":          "",
			"accountId":            "",
			"region":               "",
			"serviceName":          "",
			"status":               "active",
			"providerStatus":       "Active",
			"fullTermCost":         "500000.00000000",
			"utilizationPercent":   75,
			"remainingAmount":      "125000.50000000",
			"currency":             "EUR",
			"utilizationStartDate": "2026-09-25",
			"utilizationEndDate":   "2026-10-24",
			"lastReadAt":           "2026-10-25T05:00:00Z",
		})
	})
	const address = "data.costnative_commitments.c"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_commitments" "c" { workspace_id = "` + testWorkspace + `" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "commitments.0.type", "consumptionCommitment"),
				resource.TestCheckResourceAttr(address, "commitments.0.account_id", ""),
				resource.TestCheckResourceAttr(address, "commitments.0.full_term_cost", "500000.00000000"),
				resource.TestCheckResourceAttr(address, "commitments.0.remaining_amount", "125000.50000000"),
				resource.TestCheckNoResourceAttr(address, "commitments.0.hourly_commitment"),
			),
		}},
	})
}

// Without workspace_id the provider's workspace is read, and unset filters are left off the query,
// so the API lists every commitment.
func TestCommitmentsDataSourceReadsTheProviderWorkspaceAndSendsNoUnsetFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+commitmentsPath, func(fakeapi.Request) fakeapi.Response { return page(commitmentsPath, "") })

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock(fmt.Sprintf("workspace_id = %q", testWorkspace)) + `data "costnative_commitments" "c" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_commitments.c", "commitments.#", "0"),
				sentQuery(api, commitmentsPath, url.Values{"workspaceId": {testWorkspace}}),
				notSent(api, commitmentsPath,
					"providers", "statuses", "types", "serviceNames", "accountIds", "regions", "termYears", "paymentOptions"),
			),
		}},
	})
}

// A connection whose vendor refused its commitments is named beside the list, on every page alike, so an
// empty list is not read as no commitment.
func TestCommitmentsDataSourceNamesTheConnectionsItCouldNotRead(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+commitmentsPath, func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"links": map[string]any{"self": commitmentsPath}, "data": []any{},
			"meta": map[string]any{"unreadConnections": []any{
				map[string]any{"connectionId": awsConnection, "connectionName": "AWS production", "provider": "aws",
					"detail": "Grant savingsplans:DescribeSavingsPlans"},
				map[string]any{"connectionId": gcpConnection, "connectionName": "GCP", "provider": "gcp", "detail": nil},
			}},
		})
	})
	const address = "data.costnative_commitments.c"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_commitments" "c" { workspace_id = "` + testWorkspace + `" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(address, "commitments.#", "0"),
				resource.TestCheckResourceAttr(address, "unread_connections.#", "2"),
				resource.TestCheckResourceAttr(address, "unread_connections.0.connection_id", awsConnection),
				resource.TestCheckResourceAttr(address, "unread_connections.0.connection_name", "AWS production"),
				resource.TestCheckResourceAttr(address, "unread_connections.0.provider_key", "aws"),
				resource.TestCheckResourceAttr(address, "unread_connections.0.detail", "Grant savingsplans:DescribeSavingsPlans"),
				resource.TestCheckResourceAttr(address, "unread_connections.1.connection_id", gcpConnection),
				resource.TestCheckNoResourceAttr(address, "unread_connections.1.detail"),
			),
		}},
	})
}

// The list is read to its last page, not only its first.
func TestCommitmentsDataSourceReadsEveryPage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	commitments := make([]any, 101)
	for i := range commitments {
		commitment := commitmentJSON()[1]
		commitment["id"] = fmt.Sprintf("ri-%d", i+1)
		commitments[i] = commitment
	}
	api.Handle("GET "+commitmentsPath, func(r fakeapi.Request) fakeapi.Response {
		return fakeapi.Page(r, commitmentsPath, commitments)
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_commitments" "c" { workspace_id = "` + testWorkspace + `" }`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_commitments.c", "commitments.#", "101"),
				resource.TestCheckResourceAttr("data.costnative_commitments.c", "commitments.100.id", "ri-101"),
				resource.TestCheckResourceAttr("data.costnative_commitments.c", "unread_connections.#", "0"),
			),
		}},
	})
}

// What the API refuses is the read's error.
func TestCommitmentsDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET "+commitmentsPath, func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "The provider 'amazon' is unknown")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `
data "costnative_commitments" "c" {
  workspace_id  = "` + testWorkspace + `"
  provider_keys = ["aws"]
}
`,
			ExpectError: regexp.MustCompile(`Failed to list commitments(.|\n)*The\s+provider\s+'amazon'\s+is\s+unknown`),
		}},
	})
}

func TestCommitmentsDataSourceWithoutAWorkspaceIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_commitments" "c" {}`,
			ExpectError: regexp.MustCompile(`No workspace for the commitments`),
		}},
	})
	if requests := api.Requests(http.MethodGet, commitmentsPath); len(requests) != 0 {
		t.Errorf("sent %d requests without a workspace", len(requests))
	}
}

// A value the API does not name is refused at plan, a term of no years included, which left off the
// query would list every term.
func TestCommitmentsDataSourceRefusesAnInvalidFilter(t *testing.T) {
	t.Parallel()
	const tooMany = `[for i in range(51) : "value-${i}"]`
	const tooLong = `[join("", [for i in range(257) : "a"])]`
	for name, tc := range map[string]struct{ attribute, want string }{
		"51 services":                {`service_names = ` + tooMany, `at most 50\s+elements`},
		"51 accounts":                {`account_ids = ` + tooMany, `at most 50\s+elements`},
		"51 regions":                 {`regions = ` + tooMany, `at most 50\s+elements`},
		"a service that is too long": {`service_names = ` + tooLong, `must be 1 to 256\s+characters`},
		"an account that is empty":   {`account_ids = [""]`, `must be 1 to 256\s+characters`},
		"a region that is null":      {`regions = [null]`, `Null Set Value`},
		"one service by itself":      {`service_name = "Amazon EC2"`, `Unsupported argument`},
		"one account by itself":      {`account_id = "111111111111"`, `Unsupported argument`},
		"one region by itself":       {`region = "eu-central-1"`, `Unsupported argument`},
		"an unknown status":          {`statuses = ["retired"]`, `value must be one of`},
		"the old spelling of a type": {`types = ["SavingsPlan"]`, `value must be one of`},
		"the vendor's payment words": {`payment_options = ["No Upfront"]`, `value must be one of`},
		"a status that is null":      {`statuses = [null]`, `Null Set Value`},
		"no years":                   {`term_years = 0`, `value must be one of`},
		"two years":                  {`term_years = 2`, `value must be one of`},
		"a workspace that is none":   {`workspace_id = "prv_1"`, `wsp_`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + `data "costnative_commitments" "c" { ` + tc.attribute + ` }`,
					ExpectError: regexp.MustCompile(tc.want),
				}},
			})
		})
	}
}

func TestCommitmentsDataSourceRefusesProviderDataOfAnotherType(t *testing.T) {
	t.Parallel()
	configureRefusesOtherProviderData(t, datasources.NewCommitmentsDataSource())
}
