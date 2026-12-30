package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	workspaces  = "/v1/workspaces"
	aWorkspace  = "costnative_workspace.w"
	storedZones = "UTC Europe/Berlin Europe/London"
)

// workspaceDefaults is what a new workspace has for everything its create leaves out.
func workspaceDefaults() map[string]any {
	return map[string]any{
		"timeZone":                       "UTC",
		"isCurrencyConversionEnabled":    true,
		"conversionMethod":               "monthlyAverage",
		"isCollectionEnabled":            true,
		"spreadCommitmentDiscounts":      false,
		"idleCapacitySpread":             "off",
		"anomaliesExcludeMarketplace":    true,
		"anomaliesExcludeCommitmentFees": true,
		"anomalyNotificationThreshold":   "0.00000000",
		"isAnomalyNotificationEnabled":   true,
		"anomalyChannelIds":              []any{},
		"commitmentExpiryNoticeDays":     30,
		"commitmentExpiryChannelIds":     []any{},
		"recordDay":                      16,
		"defaultDashboardId":             nil,
		"reportDefaults": map[string]any{
			"dateRange": "throughMonthEnd", "granularity": "cumulative", "includeCredits": false, "includeRefunds": false,
			"includeTax": true, "costBasis": "billed", "showForecast": true, "comparisonMode": "previousPeriod", "showEstimates": true,
			"sharedCostDisplay": "split",
			"savedFilterId":     nil,
		},
		"connectionCount": 0,
		"createdAt":       "2026-10-01T09:30:00Z",
	}
}

// storeWorkspace writes what a request says, a zone trimmed and under its own spelling.
func storeWorkspace(obj, body map[string]any) {
	fakeapi.Merge(obj, body)
	if zone, ok := obj["timeZone"].(string); ok {
		for _, stored := range strings.Fields(storedZones) {
			if strings.EqualFold(strings.TrimSpace(zone), stored) {
				obj["timeZone"] = stored
			}
		}
	}
	for _, channels := range []string{"anomalyChannelIds", "commitmentExpiryChannelIds"} {
		if obj[channels] == nil {
			obj[channels] = []any{}
		}
	}
	if threshold, ok := body["anomalyNotificationThreshold"]; ok {
		obj["anomalyNotificationThreshold"] = eightDecimals(threshold)
	}
}

// refusedByWorkspace is what the API refuses in a workspace's update: a currency that is no ISO code in
// capitals, the rate only an operator picks, and a field the request does not have.
func refusedByWorkspace(_, body map[string]any) *fakeapi.Response {
	refuse := func(detail string) *fakeapi.Response {
		refusal := fakeapi.Problem(http.StatusBadRequest, "validation_failed", detail)
		return &refusal
	}
	if currency, ok := body["currency"].(string); ok && !regexp.MustCompile(`^[A-Z]{3}$`).MatchString(currency) {
		return refuse("Currency must be an ISO 4217 code in capitals")
	}
	if body["conversionMethod"] == "monthEndRate" {
		return refuse("Pick monthlyAverage or transactionDate")
	}
	known := append(slices.Collect(maps.Keys(workspaceDefaults())), "name", "currency")
	for field := range body {
		if !slices.Contains(known, field) {
			return refuse(field + " is not a field of the request")
		}
	}
	return nil
}

// workspaceFake serves /v1/workspaces. A currency changes whatever the conversion is, since a workspace
// has one.
func workspaceFake(api *fakeapi.Server) {
	api.Collection(workspaces, fakeapi.Collection{
		IDPrefix:  "wsp_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			obj := workspaceDefaults()
			storeWorkspace(obj, body)
			return obj
		},
		Refuse: refusedByWorkspace,
		Apply: func(obj, body map[string]any) {
			storeWorkspace(obj, body)
			obj["updatedAt"] = "2026-10-02T10:00:00Z"
		},
	})
}

func workspaceConfig(api *fakeapi.Server, name, attrs string) string {
	return workspaceConfigIn(api, name, "EUR", attrs)
}

func workspaceConfigIn(api *fakeapi.Server, name, currency, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_workspace" "w" {
  deletion_protection = false
  name     = %q
  currency = %q
%s}
`, name, currency, attrs)
}

func TestWorkspaceLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: workspaceConfig(api, "Platform", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(aWorkspace, "id", regexp.MustCompile(`^wsp_.{22}$`)),
					resource.TestCheckResourceAttr(aWorkspace, "name", "Platform"),
					resource.TestCheckResourceAttr(aWorkspace, "currency", "EUR"),
					resource.TestCheckResourceAttr(aWorkspace, "is_currency_conversion_enabled", "true"),
					resource.TestCheckResourceAttr(aWorkspace, "conversion_method", "monthlyAverage"),
					resource.TestCheckResourceAttr(aWorkspace, "is_collection_enabled", "true"),
					resource.TestCheckResourceAttr(aWorkspace, "spread_commitment_discounts", "false"),
					resource.TestCheckResourceAttr(aWorkspace, "idle_capacity_spread", "off"),
					resource.TestCheckResourceAttr(aWorkspace, "time_zone", "UTC"),
					resource.TestCheckResourceAttr(aWorkspace, "record_day", "16"),
					resource.TestCheckResourceAttr(aWorkspace, "anomaly_notification_threshold", "0"),
					resource.TestCheckResourceAttr(aWorkspace, "is_anomaly_notification_enabled", "true"),
					resource.TestCheckNoResourceAttr(aWorkspace, "anomaly_channel_ids.#"),
					resource.TestCheckResourceAttr(aWorkspace, "commitment_expiry_notice_days", "30"),
					resource.TestCheckNoResourceAttr(aWorkspace, "commitment_expiry_channel_ids.#"),
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.date_range", "throughMonthEnd"),
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.granularity", "cumulative"),
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.comparison_mode", "previousPeriod"),
					resource.TestCheckResourceAttr(aWorkspace, "created_at", "2026-10-01T09:30:00Z"),
				),
			},
			{Config: workspaceConfig(api, "Platform", ""), PlanOnly: true},
			{
				Config: workspaceConfig(api, "Platform EU", "  is_collection_enabled = false\n  conversion_method = \"transactionDate\"\n"),
				Check: lastUpdate(t, api, workspaces, map[string]any{
					"name": "Platform EU", "isCollectionEnabled": false, "conversionMethod": "transactionDate",
				}),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(workspaces); len(ids) != 0 {
				return fmt.Errorf("workspaces left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// The create carries every setting, so a refused one leaves no half-made workspace and no update follows.
func TestWorkspaceCreateSendsEverySettingAtOnce(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	config := workspaceConfig(api, "Platform", `  time_zone                         = "Europe/Berlin"
  is_currency_conversion_enabled    = false
  conversion_method                 = "transactionDate"
  is_collection_enabled             = false
  spread_commitment_discounts       = true
  idle_capacity_spread              = "byNode"
  anomalies_exclude_marketplace     = false
  anomalies_exclude_commitment_fees = false
  anomaly_notification_threshold    = "250"
  is_anomaly_notification_enabled   = false
  anomaly_channel_ids               = ["app_0000000000000000000001"]
  commitment_expiry_notice_days     = 60
  commitment_expiry_channel_ids     = ["app_0000000000000000000002"]
  record_day                        = 3
  report_defaults = {
    cost_basis      = "effective"
    comparison_mode = "none"
  }
`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(*terraform.State) error {
					want := map[string]any{
						"name": "Platform", "currency": "EUR", "timeZone": "Europe/Berlin", "isCurrencyConversionEnabled": false,
						"conversionMethod": "transactionDate", "isCollectionEnabled": false, "spreadCommitmentDiscounts": true,
						"idleCapacitySpread": "byNode", "anomaliesExcludeMarketplace": false, "anomaliesExcludeCommitmentFees": false,
						"anomalyNotificationThreshold": "250", "recordDay": float64(3),
						"isAnomalyNotificationEnabled": false, "anomalyChannelIds": []any{"app_0000000000000000000001"},
						"commitmentExpiryNoticeDays": float64(60), "commitmentExpiryChannelIds": []any{"app_0000000000000000000002"},
						"reportDefaults": map[string]any{"costBasis": "effective", "comparisonMode": "none"},
					}
					if create := api.LastRequest(http.MethodPost, workspaces); !reflect.DeepEqual(create.Body, want) {
						return fmt.Errorf("create sent %s, want %v", create.Raw, want)
					}
					if sent := writes(api); len(sent) != 1 {
						return fmt.Errorf("writes = %v, want the create alone", sent)
					}
					return nil
				},
			},
			{Config: config, PlanOnly: true},
		},
	})
}

// A workspace has one currency, so another one applies in place with everything else at its default,
// conversion on included.
func TestWorkspaceCurrencyChangesInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceConfigIn(api, "Platform", "EUR", "")},
			{
				Config:           workspaceConfigIn(api, "Platform", "GBP", ""),
				ConfigPlanChecks: updatesInPlace(aWorkspace),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aWorkspace, "currency", "GBP"),
					lastUpdate(t, api, workspaces, map[string]any{"currency": "GBP"}),
				),
			},
			{Config: workspaceConfigIn(api, "Platform", "GBP", ""), PlanOnly: true},
		},
	})
}

// Each optional argument, once removed, goes back to what a new workspace has, by an update that sends
// that field alone. Only report_defaults keeps what the workspace has, since the console sets it too.
func TestWorkspaceArgumentRemovedIsReset(t *testing.T) {
	t.Parallel()
	for attribute, c := range map[string]struct {
		set, field string
		reset      any
	}{
		"is_currency_conversion_enabled":    {`false`, "isCurrencyConversionEnabled", true},
		"conversion_method":                 {`"transactionDate"`, "conversionMethod", "monthlyAverage"},
		"is_collection_enabled":             {`false`, "isCollectionEnabled", true},
		"spread_commitment_discounts":       {`true`, "spreadCommitmentDiscounts", false},
		"idle_capacity_spread":              {`"byCluster"`, "idleCapacitySpread", "off"},
		"time_zone":                         {`"Europe/London"`, "timeZone", "UTC"},
		"anomalies_exclude_marketplace":     {`false`, "anomaliesExcludeMarketplace", true},
		"anomalies_exclude_commitment_fees": {`false`, "anomaliesExcludeCommitmentFees", true},
		"anomaly_notification_threshold":    {`"250"`, "anomalyNotificationThreshold", "0"},
		"is_anomaly_notification_enabled":   {`false`, "isAnomalyNotificationEnabled", true},
		"anomaly_channel_ids":               {`["app_0000000000000000000001"]`, "anomalyChannelIds", []any{}},
		"commitment_expiry_notice_days":     {`60`, "commitmentExpiryNoticeDays", float64(30)},
		"commitment_expiry_channel_ids":     {`["app_0000000000000000000001"]`, "commitmentExpiryChannelIds", []any{}},
		"record_day":                        {`3`, "recordDay", float64(16)},
	} {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceFake(api)
			testRemoval(t, removal{
				with:    workspaceConfig(api, "Platform", fmt.Sprintf("  %s = %s\n", attribute, c.set)),
				without: workspaceConfig(api, "Platform", ""),
				reset:   lastUpdate(t, api, workspaces, map[string]any{c.field: c.reset}),
			})
		})
	}
}

// A value the API would refuse at apply, or read in another way, is refused at plan, before any request.
func TestWorkspaceRefusesAtPlanWhatTheAPIDoesNotTake(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ currency, attrs, refusal string }{
		"a rate only an operator picks": {"EUR", "  conversion_method = \"monthEndRate\"\n", `conversion_method value must be one of`},
		"a method in another casing":    {"EUR", "  conversion_method = \"MonthlyAverage\"\n", `conversion_method value must be one of`},
		"an unknown spread":             {"EUR", "  idle_capacity_spread = \"byPod\"\n", `idle_capacity_spread value must be one of`},
		"a day before the first":        {"EUR", "  record_day = 0\n", `record_day value must be between 1 and 28`},
		"a day February may lack":       {"EUR", "  record_day = 29\n", `record_day value must be between 1 and 28`},
		"a notice too short":            {"EUR", "  commitment_expiry_notice_days = 6\n", `commitment_expiry_notice_days value must be between 7 and 180`},
		"a notice too long":             {"EUR", "  commitment_expiry_notice_days = 181\n", `commitment_expiry_notice_days value must be between 7 and 180`},
		"no anomaly channel":            {"EUR", "  anomaly_channel_ids = []\n", `at least 1`},
		"a channel that is a team":      {"EUR", "  commitment_expiry_channel_ids = [\"team_1\"]\n", `app_`},
		"fixed dates as a default":      {"EUR", "  report_defaults = { date_range = \"custom\" }\n", `date_range value must be one of`},
		"a currency in small letters":   {"eur", "", `must be an ISO 4217 code in capitals`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: workspaceConfigIn(api, "Platform", c.currency, c.attrs), PlanOnly: true,
					ExpectError: regexp.MustCompile(strings.ReplaceAll(c.refusal, " ", `\s+`)),
				}},
			})
		})
	}
}

// The API trims a zone and answers it under its own spelling, so state keeps the configured one.
func TestWorkspaceKeepsTheConfiguredSpellingOfItsZone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: workspaceConfig(api, "Platform", "  time_zone = \"europe/berlin\"\n"),
				Check:  resource.TestCheckResourceAttr(aWorkspace, "time_zone", "europe/berlin"),
			},
			{
				Config: workspaceConfig(api, "Platform", "  time_zone = \" Europe/London \"\n"),
				Check:  resource.TestCheckResourceAttr(aWorkspace, "time_zone", " Europe/London "),
			},
			{Config: workspaceConfig(api, "Platform", "  time_zone = \" Europe/London \"\n"), PlanOnly: true},
		},
	})
}

// The API answers a threshold with eight decimals, and the configuration's spelling stays.
func TestWorkspaceAnomalyThresholdKeepsItsScale(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	config := workspaceConfig(api, "Platform", "  anomaly_notification_threshold = \"250\"\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceConfig(api, "Platform", "")},
			{Config: config, Check: lastUpdate(t, api, workspaces, map[string]any{"anomalyNotificationThreshold": "250"})},
			{Config: config, PlanOnly: true},
		},
	})
}

// A report default the configuration leaves out keeps what the workspace has, removing the whole block
// included.
func TestWorkspaceReportDefaultsSendOnlyWhatTheConfigurationNames(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: workspaceConfig(api, "Platform", "  report_defaults = { date_range = \"lastMonth\" }\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.date_range", "lastMonth"),
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.granularity", "cumulative"),
					resource.TestCheckResourceAttr(aWorkspace, "report_defaults.include_tax", "true"),
				),
			},
			{
				Config:           workspaceConfig(api, "Platform", "  report_defaults = {\n    date_range = \"lastMonth\"\n    granularity = \"week\"\n  }\n"),
				ConfigPlanChecks: updatesInPlace(aWorkspace),
				Check: lastUpdate(t, api, workspaces, map[string]any{
					"reportDefaults": map[string]any{"dateRange": "lastMonth", "granularity": "week"},
				}),
			},
			{
				Config: workspaceConfig(api, "Platform", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aWorkspace, plancheck.ResourceActionNoop),
				}},
			},
		},
	})
}

// A rename says nothing of the defaults the configuration leaves to the workspace, so the plan shows them as they are.
func TestWorkspaceRenamePlansNoOtherReportDefault(t *testing.T) {
	t.Parallel()
	for name, defaults := range map[string]string{
		"one named":      `{ granularity = "day" }`,
		"the comparison": `{ comparison_mode = "none" }`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceFake(api)
			attrs := "  report_defaults = " + defaults + "\n"
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: workspaceConfig(api, "Platform", attrs)},
					{
						Config: workspaceConfig(api, "Finance", attrs),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(aWorkspace, plancheck.ResourceActionUpdate),
							nothingUnknown(aWorkspace),
						}},
						Check: lastUpdate(t, api, workspaces, map[string]any{"name": "Finance"}),
					},
				},
			})
		})
	}
}

// Each report default travels under its own field both ways: turned away from the workspace's own one at
// a time, one sent as, or read from, another's field shows in the request or in state.
func TestWorkspaceReportDefaultsSendAndReadEachByItsOwnField(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		config, attribute, state, field string
		sent                            any
	}{
		{`include_credits = true`, "include_credits", "true", "includeCredits", true},
		{`include_refunds = true`, "include_refunds", "true", "includeRefunds", true},
		{`include_tax = false`, "include_tax", "false", "includeTax", false},
		{`show_forecast = false`, "show_forecast", "false", "showForecast", false},
		{`show_estimates = false`, "show_estimates", "false", "showEstimates", false},
		{`cost_basis = "contracted"`, "cost_basis", "contracted", "costBasis", "contracted"},
		{`shared_cost_display = "shownOnItsOwn"`, "shared_cost_display", "shownOnItsOwn", "sharedCostDisplay", "shownOnItsOwn"},
		{`granularity = "day"`, "granularity", "day", "granularity", "day"},
		{`date_range = "last7Days"`, "date_range", "last7Days", "dateRange", "last7Days"},
		{`comparison_mode = "samePeriodLastYear"`, "comparison_mode", "samePeriodLastYear", "comparisonMode", "samePeriodLastYear"},
	} {
		t.Run(c.attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceFake(api)
			config := workspaceConfig(api, "Platform", "  report_defaults = { "+c.config+" }\n")
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: workspaceConfig(api, "Platform", "")},
					{
						Config: config,
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(aWorkspace, "report_defaults."+c.attribute, c.state),
							lastUpdate(t, api, workspaces, map[string]any{"reportDefaults": map[string]any{c.field: c.sent}}),
						),
					},
					{Config: config, PlanOnly: true},
					{
						// A change in the console shows as drift, which the apply sets back.
						PreConfig: func() {
							api.Update(workspaces, onlyID(t, api, workspaces), func(obj map[string]any) {
								obj["reportDefaults"].(map[string]any)[c.field] = workspaceDefaults()["reportDefaults"].(map[string]any)[c.field]
							})
						},
						Config:           config,
						ConfigPlanChecks: updatesInPlace(aWorkspace),
					},
				},
			})
		})
	}
}

func TestWorkspaceIsImportedByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	const id = "wsp_0000000000000000000042"
	stored := workspaceDefaults()
	stored["name"], stored["currency"] = "Platform", "EUR"
	api.Put(workspaces, id, stored)
	config := protectedWorkspace(api, "")
	testImport(t, imported{address: aWorkspace, config: config, id: id, last: protectedWorkspace(api, unprotected)})
	testImportRefused(t, aWorkspace, config, "prv_0000000000000000000042", "wsp_...")
}

func TestWorkspaceDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceConfig(api, "Platform", "")},
			{
				PreConfig:          func() { api.Remove(workspaces, onlyID(t, api, workspaces)) },
				Config:             workspaceConfig(api, "Platform", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestWorkspaceAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	api.FailNext(http.MethodPost, workspaces, fakeapi.Problem(http.StatusBadRequest, "Validation", "Another workspace has this name"))
	fail := func(method string, status int, detail string) func() {
		return func() {
			api.FailNext(method, workspaces+"/"+onlyID(t, api, workspaces), fakeapi.Problem(status, "Validation", detail))
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      workspaceConfig(api, "Platform", ""),
				ExpectError: regexp.MustCompile(`Failed to create workspace(.|\n)*Another\s+workspace\s+has\s+this\s+name`),
			},
			{Config: workspaceConfig(api, "Platform", "")},
			{
				PreConfig:   fail(http.MethodPatch, http.StatusBadRequest, "The name is taken"),
				Config:      workspaceConfig(api, "Platform EU", ""),
				ExpectError: regexp.MustCompile(`Failed to update workspace(.|\n)*The\s+name\s+is\s+taken`),
			},
			{
				PreConfig:   fail(http.MethodGet, http.StatusForbidden, "The token cannot read this workspace"),
				Config:      workspaceConfig(api, "Platform", ""),
				ExpectError: regexp.MustCompile(`Failed to read workspace(.|\n)*The\s+token\s+cannot\s+read\s+this\s+workspace`),
			},
		},
	})
}

func TestWorkspaceCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	collection := func() string { return workspaces }
	workspace := func() string { return workspaces + "/" + onlyID(t, api, workspaces) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   refuseNext(api, http.MethodPost, collection, costnative.APITokenCapabilityCreateWorkspace),
				Config:      workspaceConfig(api, "Finance", ""),
				ExpectError: lacksCapability("Failed to create workspace", costnative.APITokenCapabilityCreateWorkspace),
			},
			{Config: workspaceConfig(api, "Finance", "")},
			{
				PreConfig:   refuseNext(api, http.MethodPatch, workspace, costnative.APITokenCapabilityUpdateWorkspace),
				Config:      workspaceConfig(api, "Finance EU", ""),
				ExpectError: lacksCapability("Failed to update workspace", costnative.APITokenCapabilityUpdateWorkspace),
			},
			{
				PreConfig:   refuseNext(api, http.MethodDelete, workspace, costnative.APITokenCapabilityDeleteWorkspace),
				Config:      workspaceConfig(api, "Finance", ""),
				Destroy:     true,
				ExpectError: lacksCapability("Failed to delete workspace", costnative.APITokenCapabilityDeleteWorkspace),
			},
		},
	})
}
