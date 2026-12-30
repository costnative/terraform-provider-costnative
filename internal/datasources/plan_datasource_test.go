package datasources_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestPlanDataSourceMapsLimits(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/plan", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"planCode":               "business",
			"planName":               "Business",
			"status":                 "active",
			"currency":               "EUR",
			"spendCeiling":           "250000.50000000",
			"historyDays":            730,
			"maxConnections":         25,
			"maxAllocationRules":     100,
			"maxBackfillMonths":      12,
			"maxRecordsPerMonth":     50000000000,
			"maxBytesPerMonth":       1099511627776,
			"features":               []string{"slackChannel", "sso"},
			"overriddenLimits":       []string{"maxConnections"},
			"isCollectionPaused":     true,
			"collectionPauseReason":  "trackedSpendAbovePlan",
			"collectionPauseMessage": "Spend ceiling reached",
			"spendPlanCode":          "custom",
			"currentPeriodStartDate": "2026-10-01",
			"currentPeriodEndDate":   "2026-10-31",
			"ladder":                 []any{},
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_plan" "e" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_plan.e", "plan_code", "business"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "plan_name", "Business"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "status", "active"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "currency", "EUR"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "spend_ceiling", "250000.50000000"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "history_days", "730"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "max_connections", "25"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "max_allocation_rules", "100"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "max_backfill_months", "12"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "max_records_per_month", "50000000000"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "max_bytes_per_month", "1099511627776"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "features.#", "2"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "features.0", "slackChannel"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "features.1", "sso"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "overridden_limits.0", "maxConnections"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "is_collection_paused", "true"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "collection_pause_reason", "trackedSpendAbovePlan"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "collection_pause_message", "Spend ceiling reached"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "spend_plan_code", "custom"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "current_period_start_date", "2026-10-01"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "current_period_end_date", "2026-10-31"),
			),
		}},
	})
}

// A null limit is unlimited and reads as null, never as zero, which would mean nothing is allowed.
func TestPlanDataSourceReadsUnlimitedAsNull(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/plan", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{
			"planCode":               "enterprise",
			"planName":               "Enterprise",
			"status":                 "active",
			"currency":               "EUR",
			"spendCeiling":           nil,
			"historyDays":            nil,
			"maxConnections":         nil,
			"maxAllocationRules":     nil,
			"maxBackfillMonths":      nil,
			"maxRecordsPerMonth":     nil,
			"maxBytesPerMonth":       nil,
			"features":               []string{},
			"overriddenLimits":       []string{},
			"isCollectionPaused":     false,
			"collectionPauseReason":  nil,
			"collectionPauseMessage": nil,
			"spendPlanCode":          nil,
			"currentPeriodStartDate": "2026-10-01",
			"currentPeriodEndDate":   "2026-10-31",
		})
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + `data "costnative_plan" "e" {}`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "spend_ceiling"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "history_days"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "max_connections"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "max_allocation_rules"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "max_backfill_months"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "max_records_per_month"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "max_bytes_per_month"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "spend_plan_code"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "features.#", "0"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "overridden_limits.#", "0"),
				resource.TestCheckResourceAttr("data.costnative_plan.e", "is_collection_paused", "false"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "collection_pause_reason"),
				resource.TestCheckNoResourceAttr("data.costnative_plan.e", "collection_pause_message"),
			),
		}},
	})
}

func TestPlanDataSourceSurfacesAPIErrors(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	api.Handle("GET /v1/plan", func(fakeapi.Request) fakeapi.Response {
		return fakeapi.Problem(http.StatusUnauthorized, "unauthorized", "API key revoked")
	})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_plan" "e" {}`,
			ExpectError: regexp.MustCompile(`Failed to read plan(.|\n)*API\s+key\s+revoked`),
		}},
	})
}
