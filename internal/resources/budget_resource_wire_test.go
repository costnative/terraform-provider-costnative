package resources_test

import (
	"cmp"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// fakeBudgets serves /v1/budgets with the BudgetResponse shape, which create and update also return. The
// API returns the actual alerts lowest threshold first, then the forecast ones, a basis left out being
// actual; sent alerts replace them in place, a threshold kept at its percent and basis keeping
// whether it fired. One amount becomes two monthly periods from the start date, which defaults to
// 2026-10-01; periods sent are stored as sent, at the API's scale. The measure defaults to cost, and a
// cost budget answers a null unit. A workspace or segment cost budget counts the cost basis sent, or
// effective; a budget over a report and a usage budget answer null and refuse one on update, and a
// move onto a report clears it.
func fakeBudgets(api *fakeapi.Server) {
	api.Collection("/v1/budgets", fakeapi.Collection{
		IDPrefix:  "bud_",
		Scope:     fakeapi.CreatedInWorkspace,
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			sent, _ := body["alerts"].([]any)
			start, _ := body["startDate"].(string)
			start = cmp.Or(start, "2026-10-01")
			obj := map[string]any{
				"workspaceId":               body["workspaceId"],
				"name":                      body["name"],
				"currency":                  body["currency"],
				"measure":                   cmp.Or(body["measure"], any("cost")),
				"usageUnit":                 body["usageUnit"],
				"startDate":                 start,
				"intervalCount":             body["intervalCount"],
				"intervalUnit":              body["intervalUnit"],
				"status":                    "onTrack",
				"currentSpend":              "125.50000000",
				"usedPercent":               25.1,
				"spendAvailability":         "computed",
				"unconverted":               []any{},
				"alerts":                    replaceAlerts(nil, sent),
				"segmentId":                 body["segmentId"],
				"costReportId":              body["costReportId"],
				"createdAt":                 "2026-10-01T00:00:00Z",
				"isOpenEnded":               body["isOpenEnded"] != false,
				"sendWeeklySummary":         body["sendWeeklySummary"] == true,
				"messageNote":               trimmed(body["messageNote"]),
				"notifyUserId":              body["notifyUserId"],
				"splitBy":                   body["splitBy"],
				"versions":                  []any{},
				"providersWithoutCostBasis": []any{},
			}
			if sent, ok := body["periods"]; ok {
				setPeriods(obj, sent)
			} else {
				obj["periods"] = []any{
					map[string]any{"startDate": start, "endDate": "2026-10-31", "amount": eightDecimals(body["amount"])},
					map[string]any{"startDate": "2026-11-01", "endDate": "2026-11-30", "amount": eightDecimals(body["amount"])},
				}
				obj["amount"] = eightDecimals(body["amount"])
			}
			setLines(obj, body["lines"])
			if obj["costReportId"] == nil && obj["measure"] == "cost" {
				obj["costBasis"] = cmp.Or(body["costBasis"], any("effective"))
			}
			return obj
		},
		Refuse: func(obj, body map[string]any) *fakeapi.Response {
			if _, sent := body["costBasis"]; !sent {
				return nil
			}
			report, moved := body["costReportId"]
			onReport := report != nil || (!moved && obj["costReportId"] != nil && body["segmentId"] == nil)
			if onReport || obj["measure"] == "usage" {
				refusal := fakeapi.Problem(http.StatusBadRequest, "validation_failed", "costBasis: A report budget counts its report's cost basis")
				return &refusal
			}
			return nil
		},
		Apply: func(obj, body map[string]any) {
			for _, k := range []string{"name", "usageUnit", "segmentId", "costReportId", "splitBy", "isOpenEnded", "notifyUserId", "sendWeeklySummary", "costBasis"} {
				if v, ok := body[k]; ok {
					obj[k] = v
				}
			}
			if note, ok := body["messageNote"]; ok {
				obj["messageNote"] = trimmed(note)
			}
			// Naming a scope replaces the other.
			switch {
			case body["segmentId"] != nil:
				obj["costReportId"] = nil
			case body["costReportId"] != nil:
				obj["segmentId"] = nil
			}
			if v, ok := body["amount"]; ok {
				obj["amount"] = eightDecimals(v)
				for _, p := range obj["periods"].([]any) {
					p.(map[string]any)["amount"] = eightDecimals(v)
				}
			}
			if sent, ok := body["periods"]; ok {
				setPeriods(obj, sent)
			}
			if sent, ok := body["alerts"].([]any); ok {
				obj["alerts"] = replaceAlerts(obj["alerts"].([]any), sent)
			}
			if lines, ok := body["lines"]; ok || obj["splitBy"] == nil {
				setLines(obj, lines)
			}
			switch {
			case obj["costReportId"] != nil || obj["measure"] == "usage":
				obj["costBasis"] = nil
			case obj["costBasis"] == nil:
				obj["costBasis"] = "effective"
			}
		},
	})
}

// setLines stores sent lines as the API answers them: ordered by value, each with one amount per
// stored period at eight decimals, a single amount repeated over every period, and the amount they
// share or null.
func setLines(obj map[string]any, sent any) {
	lines := []any{}
	items, _ := sent.([]any)
	for _, item := range items {
		line := item.(map[string]any)
		amounts := []any{}
		if given, ok := line["amounts"].([]any); ok {
			for _, a := range given {
				a := a.(map[string]any)
				amounts = append(amounts, map[string]any{"startDate": a["startDate"], "amount": eightDecimals(a["amount"])})
			}
		} else {
			for _, p := range obj["periods"].([]any) {
				amounts = append(amounts, map[string]any{"startDate": p.(map[string]any)["startDate"], "amount": eightDecimals(line["amount"])})
			}
		}
		// The API keeps a line's amounts in period order and its channels by id.
		slices.SortFunc(amounts, func(a, b any) int {
			return cmp.Compare(a.(map[string]any)["startDate"].(string), b.(map[string]any)["startDate"].(string))
		})
		channelIDs := slices.Clone(budgetChannels(line["channelIds"]))
		slices.SortFunc(channelIDs, func(a, b any) int { return cmp.Compare(a.(string), b.(string)) })
		var uniform any
		if len(amounts) > 0 && !slices.ContainsFunc(amounts, func(a any) bool {
			return a.(map[string]any)["amount"] != amounts[0].(map[string]any)["amount"]
		}) {
			uniform = amounts[0].(map[string]any)["amount"]
		}
		lines = append(lines, map[string]any{"value": line["value"], "teamId": line["teamId"], "channelIds": channelIDs,
			"amount": uniform, "amounts": amounts})
	}
	slices.SortFunc(lines, func(a, b any) int {
		return cmp.Compare(a.(map[string]any)["value"].(string), b.(map[string]any)["value"].(string))
	})
	obj["lines"] = lines
}

// replaceAlerts is the sent thresholds in the API's order: a basis left out is actual, and one kept at
// the same percent and basis keeps whether it fired. A threshold sent without channels keeps its own.
func replaceAlerts(prior, sent []any) []any {
	alerts := make([]any, 0, len(sent))
	for _, a := range sent {
		a := a.(map[string]any)
		basis := cmp.Or(a["basis"], any("actual"))
		alert := map[string]any{
			"thresholdPercent": a["thresholdPercent"], "basis": basis, "channelIds": []any{}, "hasFired": false,
		}
		for _, p := range prior {
			if p := p.(map[string]any); p["thresholdPercent"] == a["thresholdPercent"] && p["basis"] == basis {
				alert["hasFired"], alert["channelIds"] = p["hasFired"], p["channelIds"]
			}
		}
		if own, ok := a["channelIds"]; ok {
			alert["channelIds"] = budgetChannels(own)
		}
		alerts = append(alerts, alert)
	}
	slices.SortFunc(alerts, func(x, y any) int {
		a, b := x.(map[string]any), y.(map[string]any)
		return cmp.Or(cmp.Compare(a["basis"].(string), b["basis"].(string)),
			cmp.Compare(a["thresholdPercent"].(float64), b["thresholdPercent"].(float64)))
	})
	return alerts
}

// setPeriods stores sent periods at the API's scale, each with its last day, and the amount they share or none.
func setPeriods(obj map[string]any, sent any) {
	periods := []any{}
	amounts := map[any]bool{}
	for _, p := range sent.([]any) {
		p := p.(map[string]any)
		amount := eightDecimals(p["amount"])
		amounts[amount] = true
		start, _ := time.Parse(time.DateOnly, fmt.Sprint(p["startDate"]))
		end := start.AddDate(0, 1, -1).Format(time.DateOnly)
		periods = append(periods, map[string]any{"startDate": p["startDate"], "endDate": end, "amount": amount})
	}
	obj["periods"] = periods
	obj["amount"] = nil
	if len(amounts) == 1 {
		obj["amount"] = periods[0].(map[string]any)["amount"]
	}
}

// budgetChannels is a sent channelIds list as the API answers it, an absent one as none.
func budgetChannels(sent any) []any {
	if ids, ok := sent.([]any); ok {
		return ids
	}
	return []any{}
}

func budgetOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/budgets")
	if len(ids) != 1 {
		t.Fatalf("budgets = %v, want one", ids)
	}
	return ids[0]
}

func budgetConfig(api *fakeapi.Server, name, amount, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_budget" "b" {
  workspace_id = %q
  name         = %q
  amount       = %q
  currency     = "EUR"
%s}
`, testWorkspace, name, amount, attrs)
}

// importedBudget is a budget nobody created through Terraform, as budgetConfig describes it.
func importedBudget() map[string]any {
	return map[string]any{
		"workspaceId": testWorkspace,
		"name":        "Platform", "currency": "EUR", "measure": "cost",
		"startDate": "2026-10-01", "intervalCount": 1, "intervalUnit": "month", "status": "onTrack",
		"currentSpend": "0.00000000", "usedPercent": 0, "spendAvailability": "computed", "unconverted": []any{},
		"alerts": replaceAlerts(nil, []any{
			map[string]any{"thresholdPercent": 50.0}, map[string]any{"thresholdPercent": 80.0}, map[string]any{"thresholdPercent": 100.0},
		}),
		"createdAt": "2026-10-01T00:00:00Z", "amount": "500.00000000",
		"periods":     []any{map[string]any{"startDate": "2026-10-01", "endDate": "2026-10-31", "amount": "500.00000000"}},
		"isOpenEnded": true, "sendWeeklySummary": false, "lines": []any{}, "versions": []any{},
		"costBasis": "effective", "providersWithoutCostBasis": []any{},
	}
}

func TestBudgetLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	alerts := "  alerts = [{ threshold_percent = 75 }, { threshold_percent = 90 }]\n"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", alerts),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("costnative_budget.b", "id", regexp.MustCompile(`^bud_.{22}$`)),
					resource.TestCheckResourceAttr("costnative_budget.b", "amount", "500"),
					resource.TestCheckResourceAttr("costnative_budget.b", "start_date", "2026-10-01"),
					resource.TestCheckResourceAttr("costnative_budget.b", "interval_unit", "month"),
					resource.TestCheckResourceAttr("costnative_budget.b", "measure", "cost"),
					resource.TestCheckNoResourceAttr("costnative_budget.b", "usage_unit"),
					resource.TestCheckNoResourceAttr("costnative_budget.b", "periods.#"),
					resource.TestCheckResourceAttr("costnative_budget.b", "created_at", "2026-10-01T00:00:00Z"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.0.threshold_percent", "75"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.1.threshold_percent", "90"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						sent, _ := create.Body["alerts"].([]any)
						switch {
						case create.Body["workspaceId"] != testWorkspace, create.Body["name"] != "Platform",
							create.Body["amount"] != "500", create.Body["currency"] != "EUR",
							create.Body["intervalUnit"] != "month", create.Body["intervalCount"] != float64(1),
							create.Body["measure"] != "cost":
							return fmt.Errorf("create body = %s", create.Raw)
						case len(sent) != 2:
							return fmt.Errorf("create alerts = %v", sent)
						}
						for _, unset := range []string{"segmentId", "usageUnit"} {
							if _, ok := create.Body[unset]; ok {
								return fmt.Errorf("create sent an unset %s: %s", unset, create.Raw)
							}
						}
						return nil
					},
				),
			},
			{
				Config: budgetConfig(api, "Platform EU", "750", alerts+"  segment_id = \"seg_0000000000000000000009\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "name", "Platform EU"),
					resource.TestCheckResourceAttr("costnative_budget.b", "amount", "750"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
						want := map[string]any{"name": "Platform EU", "amount": "750", "segmentId": "seg_0000000000000000000009"}
						if len(update.Body) != len(want) {
							return fmt.Errorf("update body = %s, want %v", update.Raw, want)
						}
						for k, v := range want {
							if update.Body[k] != v {
								return fmt.Errorf("update %s = %v, want %v", k, update.Body[k], v)
							}
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_budget.b",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/budgets"); len(ids) != 0 {
				return fmt.Errorf("budgets left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// An alert that fires, or is armed again for a new period, moves the budget's version and nothing
// Terraform manages, so an update and a destroy that meet one apply on one retry. A change to the budget
// itself is refused, and kept.
func TestBudgetWritesAreRetriedOverAVersionOnlyAnAlertMoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var object string
	movedBy := func(method string, change func(obj map[string]any)) func() {
		return func() {
			id := budgetOnlyID(t, api)
			object = "/v1/budgets/" + id
			api.BeforeNext(method, object, func() { api.Update("/v1/budgets", id, change) })
		}
	}
	fired := func(map[string]any) {}
	sent := func(method string, want int) error {
		if got := len(api.Requests(method, object)); got != want {
			return fmt.Errorf("sent %d %s, want %d", got, method, want)
		}
		return nil
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: budgetConfig(api, "Platform", "500", "")},
			{
				PreConfig: movedBy(http.MethodPatch, fired),
				Config:    budgetConfig(api, "Platform", "600", ""),
				Check:     func(*terraform.State) error { return sent(http.MethodPatch, 2) },
			},
			{
				PreConfig:   movedBy(http.MethodDelete, func(obj map[string]any) { obj["name"] = "Renamed in the console" }),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile("Budget changed outside Terraform"),
			},
			{
				PreConfig: func() {
					if err := sent(http.MethodDelete, 1); err != nil {
						t.Error(err)
					}
					movedBy(http.MethodDelete, fired)()
				},
				Config: api.ProviderBlock(),
				Check:  func(*terraform.State) error { return sent(http.MethodDelete, 3) },
			},
		},
	})
}

func budgetPeriodsConfig(api *fakeapi.Server, unit, octoberAmount string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_budget" "b" {
  workspace_id  = %q
  name          = "Ramp"
  currency      = "EUR"
  start_date    = "2026-10-01"
  interval_unit = %q
  periods = [
    { start_date = "2026-10-01", amount = %q },
    { start_date = "2026-11-01", amount = "600.0" },
  ]
}
`, testWorkspace, unit, octoberAmount)
}

// Periods are sent as configured and kept at their configured scale; an edit sends the periods
// alone, the same numbers at another scale send nothing, and a new cadence recreates the budget.
func TestBudgetWithPeriodsSendsThemAndKeepsTheirScale(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var firstID string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetPeriodsConfig(api, "month", "500"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.b", "amount"),
					resource.TestCheckResourceAttr("costnative_budget.b", "periods.#", "2"),
					resource.TestCheckResourceAttr("costnative_budget.b", "periods.1.amount", "600.0"),
					func(*terraform.State) error {
						firstID = budgetOnlyID(t, api)
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						periods, _ := create.Body["periods"].([]any)
						if _, sent := create.Body["amount"]; sent || len(periods) != 2 ||
							create.Body["startDate"] != "2026-10-01" ||
							!reflect.DeepEqual(periods[1], map[string]any{"startDate": "2026-11-01", "amount": "600.0"}) {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: budgetPeriodsConfig(api, "month", "550"),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
					periods, _ := update.Body["periods"].([]any)
					if len(update.Body) != 1 || len(periods) != 2 || periods[0].(map[string]any)["amount"] != "550" {
						return fmt.Errorf("update body = %s, want the periods alone", update.Raw)
					}
					return nil
				},
			},
			{
				Config: budgetPeriodsConfig(api, "month", "550.00"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "periods.0.amount", "550.00"),
					func(*terraform.State) error {
						if puts := api.Requests(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api)); len(puts) != 1 {
							return fmt.Errorf("the same periods at another scale sent %d more updates", len(puts)-1)
						}
						return nil
					},
				),
			},
			{
				Config: budgetPeriodsConfig(api, "week", "550"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: func(*terraform.State) error {
					if id := budgetOnlyID(t, api); id == firstID {
						return fmt.Errorf("a new cadence kept budget %s", id)
					}
					return nil
				},
			},
		},
	})
}

// Without alerts in the configuration, the budget is created with the 50, 80 and 100 percent
// defaults.
func TestBudgetDefaultAlertsAreSent(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.#", "3"),
					func(*terraform.State) error {
						sent, _ := api.LastRequest(http.MethodPost, "/v1/budgets").Body["alerts"].([]any)
						var got []any
						for _, a := range sent {
							got = append(got, a.(map[string]any)["thresholdPercent"])
						}
						if fmt.Sprint(got) != "[50 80 100]" {
							return fmt.Errorf("default alerts sent = %v", got)
						}
						return nil
					},
				),
			},
			{Config: budgetConfig(api, "Platform", "500", ""), PlanOnly: true},
		},
	})
}

// Changing the thresholds updates the same budget in place, sending the whole new list with each
// basis, and a forecast threshold reads back, plans nothing more and imports as configured.
func TestBudgetAlertsChangeInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var id string
	spendOnly := budgetConfig(api, "Platform", "500", "  alerts = [{ threshold_percent = 80 }, { threshold_percent = 100 }]\n")
	withForecast := budgetConfig(api, "Platform", "500", "  alerts = [\n    { threshold_percent = 80 },\n"+
		"    { threshold_percent = 90, basis = \"forecast\" },\n    { threshold_percent = 100, basis = \"forecast\" },\n  ]\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: spendOnly,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.0.basis", "actual"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.1.basis", "actual"),
					func(*terraform.State) error {
						id = budgetOnlyID(t, api)
						return nil
					},
				),
			},
			{
				Config: withForecast,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.#", "3"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.0.threshold_percent", "80"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.0.basis", "actual"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.1.threshold_percent", "90"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.1.basis", "forecast"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.2.basis", "forecast"),
					func(*terraform.State) error {
						if got := budgetOnlyID(t, api); got != id {
							return fmt.Errorf("an alerts change replaced budget %s with %s", id, got)
						}
						update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+id)
						sent, _ := update.Body["alerts"].([]any)
						if len(update.Body) != 1 || len(sent) != 3 {
							return fmt.Errorf("update body = %s, want the three thresholds alone", update.Raw)
						}
						var got []string
						for _, a := range sent {
							a := a.(map[string]any)
							got = append(got, fmt.Sprint(a["basis"], " ", a["thresholdPercent"]))
						}
						if want := "[actual 80 forecast 90 forecast 100]"; fmt.Sprint(got) != want {
							return fmt.Errorf("update alerts = %v, want %s", got, want)
						}
						return nil
					},
				),
			},
			{Config: withForecast, PlanOnly: true},
			{
				ResourceName:      "costnative_budget.b",
				ImportState:       true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return id, nil },
				ImportStateVerify: true,
			},
			// Back to the defaults, still in place.
			{
				Config: budgetConfig(api, "Platform", "500", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.#", "3"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.2.threshold_percent", "100"),
					resource.TestCheckResourceAttr("costnative_budget.b", "alerts.2.basis", "actual"),
					func(*terraform.State) error {
						if got := budgetOnlyID(t, api); got != id {
							return fmt.Errorf("returning to the default alerts replaced budget %s with %s", id, got)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestBudgetOnAReportSendsIt(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)

	report := "  cost_report_id = \"crp_0000000000000000000001\"\n"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", report),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "cost_report_id", "crp_0000000000000000000001"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						if create.Body["costReportId"] != "crp_0000000000000000000001" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						if _, ok := create.Body["segmentId"]; ok {
							return fmt.Errorf("create sent an unset segmentId: %s", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: budgetConfig(api, "Platform", "500", report), PlanOnly: true},
		},
	})
}

func usageBudgetAttrs(unit string) string {
	return fmt.Sprintf("  measure = \"usage\"\n  usage_unit = %q\n  cost_report_id = \"crp_0000000000000000000001\"\n", unit)
}

// A usage budget sends its measure and unit beside its report and reads them back with the
// currency it still carries; its unit changes on the same budget, sending the unit alone; it
// imports with nothing to change; and turning it back into a cost budget recreates it, because the
// API fixes the measure at creation.
func TestBudgetUsageMeasure(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var id string
	importID := func(*terraform.State) (string, error) { return budgetOnlyID(t, api), nil }
	tokens := budgetConfig(api, "AI tokens", "5000000", usageBudgetAttrs("Tokens"))
	gpuHours := budgetConfig(api, "AI tokens", "5000000", usageBudgetAttrs("GPU-Hours"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: tokens,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "measure", "usage"),
					resource.TestCheckResourceAttr("costnative_budget.b", "usage_unit", "Tokens"),
					resource.TestCheckResourceAttr("costnative_budget.b", "amount", "5000000"),
					resource.TestCheckResourceAttr("costnative_budget.b", "currency", "EUR"),
					resource.TestCheckResourceAttr("costnative_budget.b", "cost_report_id", "crp_0000000000000000000001"),
					func(*terraform.State) error {
						id = budgetOnlyID(t, api)
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						if create.Body["measure"] != "usage" || create.Body["usageUnit"] != "Tokens" ||
							create.Body["costReportId"] != "crp_0000000000000000000001" || create.Body["currency"] != "EUR" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: tokens, PlanOnly: true},
			{
				Config: gpuHours,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "usage_unit", "GPU-Hours"),
					func(*terraform.State) error {
						if got := budgetOnlyID(t, api); got != id {
							return fmt.Errorf("budget id = %s, want the same %s", got, id)
						}
						update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+id)
						if len(update.Body) != 1 || update.Body["usageUnit"] != "GPU-Hours" {
							return fmt.Errorf("update body = %s, want the unit alone", update.Raw)
						}
						return nil
					},
				),
			},
			{
				Config:            gpuHours,
				ResourceName:      "costnative_budget.b",
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: importID,
				ImportPlanChecks: resource.ImportPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				ResourceName:      "costnative_budget.b",
				ImportState:       true,
				ImportStateIdFunc: importID,
				ImportStateVerify: true,
			},
			{
				Config: budgetConfig(api, "AI tokens", "5000000", "  cost_report_id = \"crp_0000000000000000000001\"\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "measure", "cost"),
					resource.TestCheckNoResourceAttr("costnative_budget.b", "usage_unit"),
					func(*terraform.State) error {
						if got := budgetOnlyID(t, api); got == id {
							return fmt.Errorf("budget id = %s, want a new budget", got)
						}
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						if _, sent := create.Body["usageUnit"]; sent || create.Body["measure"] != "cost" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}

// A usage budget's report is usually created in the same apply, so its ID is unknown when the
// configuration is validated: that is not a missing report.
func TestBudgetUsageOnAReportKnownOnlyAtApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + fmt.Sprintf(`
resource "terraform_data" "report" {
  input = "crp_0000000000000000000001"
}

resource "costnative_budget" "b" {
  workspace_id   = %q
  name           = "AI tokens"
  amount         = "5000000"
  currency       = "EUR"
  measure        = "usage"
  usage_unit     = "Tokens"
  cost_report_id = terraform_data.report.output
}
`, testWorkspace),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("costnative_budget.b", "measure", "usage"),
				resource.TestCheckResourceAttr("costnative_budget.b", "cost_report_id", "crp_0000000000000000000001"),
			),
		}},
	})
}

// A budget's scope moves between reports, a segment and the whole workspace in place: each step is
// an update of the same budget, sending the scope it names, or null for the one removed.
func TestBudgetScopeMovesInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var id string

	steps := []struct {
		attrs string
		want  map[string]any
	}{
		{"  cost_report_id = \"crp_0000000000000000000002\"\n", map[string]any{"costReportId": "crp_0000000000000000000002"}},
		{"  segment_id = \"seg_0000000000000000000009\"\n", map[string]any{"segmentId": "seg_0000000000000000000009"}},
		{"", map[string]any{"segmentId": nil}},
		{"  cost_report_id = \"crp_0000000000000000000001\"\n", map[string]any{"costReportId": "crp_0000000000000000000001"}},
		{"", map[string]any{"costReportId": nil}},
	}

	testSteps := []resource.TestStep{{
		Config: budgetConfig(api, "Platform", "500", "  cost_report_id = \"crp_0000000000000000000001\"\n"),
		Check:  func(*terraform.State) error { id = budgetOnlyID(t, api); return nil },
	}}
	for _, step := range steps {
		testSteps = append(testSteps, resource.TestStep{
			Config: budgetConfig(api, "Platform", "500", step.attrs),
			ConfigPlanChecks: resource.ConfigPlanChecks{
				PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate),
				},
			},
			Check: func(*terraform.State) error {
				if got := budgetOnlyID(t, api); got != id {
					return fmt.Errorf("budget id = %s, want the same %s", got, id)
				}
				update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+id)
				for _, key := range []string{"segmentId", "costReportId"} {
					want, named := step.want[key]
					if got, sent := update.Body[key]; sent != named || got != want {
						return fmt.Errorf("update %s = %v (sent %v), want %v (sent %v): %s", key, got, sent, want, named, update.Raw)
					}
				}
				return nil
			},
		}, resource.TestStep{Config: budgetConfig(api, "Platform", "500", step.attrs), PlanOnly: true})
	}

	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: testSteps})
}

// The API returns alerts lowest threshold first, so a configuration in another order could never
// match the state. It is refused at plan instead, and an ascending one imports with nothing to
// change.
func TestBudgetImportWithAlertsOutOfOrder(t *testing.T) {
	t.Parallel()
	t.Run("descending is refused at plan", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		fakeBudgets(api)

		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config:      budgetConfig(api, "Platform", "500", "  alerts = [{ threshold_percent = 100 }, { threshold_percent = 50 }]\n"),
				ExpectError: regexp.MustCompile(`(?s)threshold_percent\s+lowest\s+first.*\[actual\s+50,\s+actual\s+100\]`),
			}},
		})
		if ids := api.IDs("/v1/budgets"); len(ids) != 0 {
			t.Fatalf("budgets created = %v, want none", ids)
		}
	})

	t.Run("ascending imports with an empty plan", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		fakeBudgets(api)
		config := budgetConfig(api, "Platform", "500", "  alerts = [{ threshold_percent = 50 }, { threshold_percent = 100 }]\n")

		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config},
				{
					ResourceName:    "costnative_budget.b",
					ImportState:     true,
					ImportStateKind: resource.ImportBlockWithID,
					ImportStateIdFunc: func(*terraform.State) (string, error) {
						return budgetOnlyID(t, api), nil
					},
					ImportPlanChecks: resource.ImportPlanChecks{
						PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
					},
				},
			},
		})
	})
}

func TestBudgetDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: budgetConfig(api, "Platform", "500", "")},
			{
				PreConfig:          func() { api.Remove("/v1/budgets", budgetOnlyID(t, api)) },
				Config:             budgetConfig(api, "Platform", "500", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestBudgetRejectsInvalidConfigurationAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	for name, tc := range map[string]struct {
		config string
		want   string
	}{
		"workspace without wsp_ prefix": {
			config: `workspace_id = "fld_0000000000000000000001"
  name = "b"
  amount = 1
  currency = "EUR"`,
			want: `Expected token starting with "wsp_"`,
		},
		"currency not three letters": {
			config: `name = "b"
  amount = 1
  currency = "EURO"`,
			want: `must be an ISO 4217 code in capitals`,
		},
		"interval unit outside the enum": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  interval_unit = "Quarter"`,
			want: `value must be one of`,
		},
		"interval count of zero": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  interval_count = 0`,
			want: `must be between 1 and 366`,
		},
		"start date not a date": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  start_date = "1 October 2026"`,
			want: `must be a date as YYYY-MM-DD`,
		},
		"neither amount nor periods": {
			config: `name = "b"
  currency = "EUR"`,
			want: `No attribute specified when one \(and only one\) of \[periods\] is required`,
		},
		"amount beside periods": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  periods = [{ start_date = "2026-10-01", amount = "1" }]`,
			want: `(?s)2 attributes specified`,
		},
		"segment and report together": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  segment_id = "seg_0000000000000000000009"
  cost_report_id = "crp_0000000000000000000001"`,
			want: `cannot be specified when`,
		},
		// An empty list is not sent, so the API would apply its default thresholds.
		"empty alerts": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = []`,
			want: `list must contain at least 1 elements`,
		},
		"threshold above 200": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = [{ threshold_percent = 201 }]`,
			want: `must be between 1 and 200`,
		},
		// The API returns alerts lowest first, so no other order matches the state.
		"alerts out of order": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = [{ threshold_percent = 80 }, { threshold_percent = 50 }]`,
			want: `(?s)lowest\s+first.*\[actual\s+50,\s+actual\s+80\]`,
		},
		"repeated threshold": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = [{ threshold_percent = 80 }, { threshold_percent = 80 }]`,
			want: `(?s)lowest\s+first.*\[actual\s+80\]`,
		},
		// The API returns the actual thresholds before the forecast ones.
		"forecast before actual": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = [{ threshold_percent = 100, basis = "forecast" }, { threshold_percent = 80 }]`,
			want: `(?s)lowest\s+first.*\[actual\s+80,\s+forecast\s+100\]`,
		},
		"basis outside the enum": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  alerts = [{ threshold_percent = 80, basis = "Forecast" }]`,
			want: `value must be one of`,
		},
		"forecast threshold on a usage budget": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "Tokens"
  cost_report_id = "crp_0000000000000000000001"
  alerts = [{ threshold_percent = 80 }, { threshold_percent = 100, basis = "forecast" }]`,
			want: `Unexpected forecast threshold`,
		},
		"measure outside the enum": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "Usage"`,
			want: `value must be one of`,
		},
		"usage without a unit": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  cost_report_id = "crp_0000000000000000000001"`,
			want: `Missing usage_unit`,
		},
		"usage without a report": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "Tokens"`,
			want: `Missing cost_report_id`,
		},
		"usage on a segment": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "Tokens"
  segment_id = "seg_0000000000000000000009"`,
			want: `Unexpected segment_id`,
		},
		"unit on a default cost budget": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  usage_unit = "Tokens"`,
			want: `Unexpected usage_unit`,
		},
		"unit on a cost budget": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "cost"
  usage_unit = "Tokens"
  cost_report_id = "crp_0000000000000000000001"`,
			want: `Unexpected usage_unit`,
		},
		"empty unit": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = ""
  cost_report_id = "crp_0000000000000000000001"`,
			want: `must\s+be\s+1\s+to\s+64\s+characters`,
		},
		"blank unit": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "   "
  cost_report_id = "crp_0000000000000000000001"`,
			want: `must not be blank`,
		},
		"unit of 65 characters": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "` + strings.Repeat("u", 65) + `"
  cost_report_id = "crp_0000000000000000000001"`,
			want: `must\s+be\s+1\s+to\s+64\s+characters`,
		},
		"cost basis outside the enum": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  cost_basis = "amortized"`,
			want: `value must be one of`,
		},
		"cost basis on a report budget": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  cost_report_id = "crp_0000000000000000000001"
  cost_basis = "billed"`,
			want: `counts its report's cost basis`,
		},
		"cost basis on a usage budget": {
			config: `name = "b"
  amount = 1
  currency = "EUR"
  measure = "usage"
  usage_unit = "Tokens"
  cost_report_id = "crp_0000000000000000000001"
  cost_basis = "effective"`,
			want: `A usage budget counts quantities`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      api.ProviderBlock() + "resource \"costnative_budget\" \"b\" {\n  " + tc.config + "\n}\n",
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(tc.want),
					},
				},
			})
		})
	}
}

// A workspace or segment budget counts effective cost until its configuration chooses another basis,
// which is sent alone when it changes. Removing it returns to effective, a move onto a report clears it
// without sending it, and a move off a report sends the basis planned. Each step plans nothing more.
func TestBudgetCostBasis(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	report := "  cost_report_id = \"crp_0000000000000000000001\"\n"
	basis := func(want string) resource.TestCheckFunc {
		return resource.TestCheckResourceAttr("costnative_budget.b", "cost_basis", want)
	}
	none := resource.TestCheckNoResourceAttr("costnative_budget.b", "cost_basis")
	updated := func(want map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
			if !reflect.DeepEqual(update.Body, want) {
				return fmt.Errorf("update body = %s, want %v", update.Raw, want)
			}
			return nil
		}
	}
	step := func(attrs string, checks ...resource.TestCheckFunc) []resource.TestStep {
		config := budgetConfig(api, "Platform", "500", attrs)
		return []resource.TestStep{
			{Config: config, Check: resource.ComposeAggregateTestCheckFunc(checks...)},
			{Config: config, PlanOnly: true},
		}
	}

	steps := slices.Concat(
		step("", basis("effective")),
		step("  cost_basis = \"contracted\"\n", basis("contracted"), updated(map[string]any{"costBasis": "contracted"})),
		step("", basis("effective"), updated(map[string]any{"costBasis": "effective"})),
		step(report, none, updated(map[string]any{"costReportId": "crp_0000000000000000000001"})),
		step("  cost_basis = \"list\"\n", basis("list"), updated(map[string]any{"costReportId": nil, "costBasis": "list"})),
		step(report, none, updated(map[string]any{"costReportId": "crp_0000000000000000000001"})),
		step("", basis("effective"), updated(map[string]any{"costReportId": nil, "costBasis": "effective"})),
		[]resource.TestStep{{ResourceName: "costnative_budget.b", ImportState: true, ImportStateVerify: true}},
	)
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

// A basis chosen outside Terraform is drift: the next apply returns the budget to the configured one, or
// to effective when the configuration names none.
func TestBudgetCostBasisChosenOutsideTerraformIsReset(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	config := budgetConfig(api, "Platform", "500", "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update("/v1/budgets", budgetOnlyID(t, api), func(obj map[string]any) { obj["costBasis"] = "contracted" })
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate),
				}},
				Check: resource.TestCheckResourceAttr("costnative_budget.b", "cost_basis", "effective"),
			},
		},
	})
}

// A budget imported by its ID alone plans nothing, whether or not its configuration names the
// workspace.
func TestBudgetImportsByItsID(t *testing.T) {
	t.Parallel()
	for name, configure := range map[string]func(string) string{
		"with workspace_id": func(config string) string { return config },
		"without workspace_id": func(config string) string {
			return strings.Replace(config, fmt.Sprintf("  workspace_id = %q\n", testWorkspace), "", 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeBudgets(api)
			id := api.NextID("bud_")
			api.PutIn("/v1/budgets", testWorkspace, id, importedBudget())
			testImport(t, imported{address: "costnative_budget.b", config: configure(budgetConfig(api, "Platform", "500", "")), id: id})
		})
	}
}

func TestBudgetImportRefusesAnotherObjectsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	testImportRefused(t, "costnative_budget.b", budgetConfig(api, "Platform", "500", ""), testWorkspace+":bud_1", "bud_...")
}

// Leaving workspace_id out keeps the workspace the budget is in, and naming another one replaces it.
func TestBudgetWorkspaceIsKeptUntilAnotherIsNamed(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	config := budgetConfig(api, "Platform", "500", "")
	planned := func(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
		return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.b", action)}}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				Config:           strings.Replace(config, fmt.Sprintf("  workspace_id = %q\n", testWorkspace), "", 1),
				ConfigPlanChecks: planned(plancheck.ResourceActionNoop),
				Check:            resource.TestCheckResourceAttr("costnative_budget.b", "workspace_id", testWorkspace),
			},
			{
				Config:           strings.Replace(config, testWorkspace, otherWorkspace, 1),
				ConfigPlanChecks: planned(plancheck.ResourceActionReplace),
			},
		},
	})
}

// Every optional argument that is taken out of the configuration resets the budget in place.
func TestBudgetRemovedArgumentsAreReset(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		attrs string
		field string
		reset any
	}{
		"alerts": {
			"  alerts = [{ threshold_percent = 75 }]\n", "alerts",
			replaceAlerts(nil, []any{
				map[string]any{"thresholdPercent": 50.0}, map[string]any{"thresholdPercent": 80.0}, map[string]any{"thresholdPercent": 100.0},
			}),
		},
		"alerts.channel_ids": {
			"  alerts = [{ threshold_percent = 50, channel_ids = [\"app_email\"] }, { threshold_percent = 80 }, { threshold_percent = 100 }]\n",
			"alerts",
			replaceAlerts(nil, []any{
				map[string]any{"thresholdPercent": 50.0}, map[string]any{"thresholdPercent": 80.0}, map[string]any{"thresholdPercent": 100.0},
			}),
		},
		"is_open_ended":       {"  is_open_ended = false\n", "isOpenEnded", true},
		"cost_basis":          {"  cost_basis = \"billed\"\n", "costBasis", "effective"},
		"cost_report_id":      {"  cost_report_id = \"crp_0000000000000000000001\"\n", "costReportId", nil},
		"message_note":        {"  message_note = \"Ask finance\"\n", "messageNote", nil},
		"notify_user_id":      {"  notify_user_id = \"usr_0000000000000000000001\"\n", "notifyUserId", nil},
		"segment_id":          {"  segment_id = \"seg_0000000000000000000001\"\n", "segmentId", nil},
		"split_by":            {"  split_by = { dimension = \"serviceName\" }\n", "splitBy", nil},
		"send_weekly_summary": {"  send_weekly_summary = true\n", "sendWeeklySummary", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeBudgets(api)
			testRemoval(t, removal{
				with: budgetConfig(api, "Platform", "500", tc.attrs), without: budgetConfig(api, "Platform", "500", ""),
				reset: func(*terraform.State) error {
					obj, _ := api.Get("/v1/budgets", budgetOnlyID(t, api))
					if !reflect.DeepEqual(obj[tc.field], tc.reset) {
						return fmt.Errorf("%s = %v, want %v", tc.field, obj[tc.field], tc.reset)
					}
					if posts := api.Requests(http.MethodPost, "/v1/budgets"); len(posts) != 1 {
						return fmt.Errorf("%d creates, want the budget changed in place", len(posts))
					}
					return nil
				},
			})
		})
	}
}

// A configured cost basis is sent on create, and a usage budget, like a report budget, holds none.
func TestBudgetCostBasisOnCreate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", "  cost_basis = \"billed\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "cost_basis", "billed"),
					func(*terraform.State) error {
						if create := api.LastRequest(http.MethodPost, "/v1/budgets"); create.Body["costBasis"] != "billed" {
							return fmt.Errorf("create body = %s, want costBasis billed", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: budgetConfig(api, "Platform", "500", "  cost_basis = \"billed\"\n"), PlanOnly: true},
			{
				Config: budgetConfig(api, "Tokens", "5000000", usageBudgetAttrs("Tokens")),
				Check:  resource.TestCheckNoResourceAttr("costnative_budget.b", "cost_basis"),
			},
			{Config: budgetConfig(api, "Tokens", "5000000", usageBudgetAttrs("Tokens")), PlanOnly: true},
		},
	})
}

// A cost basis beside a report whose ID is known only at apply passes the plan and is refused at
// apply, once the ID is known, before the budget is sent: the API would refuse it too, and the
// budget keeps the basis it counts.
func TestBudgetCostBasisOnAReportKnownOnlyAtApplyIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	budget := `
resource "costnative_budget" "b" {
  workspace_id   = %q
  name           = "Platform"
  amount         = "500"
  currency       = "EUR"
  cost_basis    = "billed"
%s}
`
	var id string
	// The report is created in the same apply, so its ID is unknown when the plan is made.
	onNewReport := api.ProviderBlock() + `
resource "terraform_data" "report" {
  input = "crp_0000000000000000000001"
}
` + fmt.Sprintf(budget, testWorkspace, "  cost_report_id = terraform_data.report.output\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + fmt.Sprintf(budget, testWorkspace, ""),
				Check:  func(*terraform.State) error { id = budgetOnlyID(t, api); return nil },
			},
			{
				Config:      onNewReport,
				ExpectError: regexp.MustCompile(`Unexpected cost_basis(.|\n)*counts\s+its\s+report's\s+cost\s+basis`),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if puts := api.Requests(http.MethodPatch, "/v1/budgets/"+id); len(puts) != 0 {
				return fmt.Errorf("sent %d updates, want none", len(puts))
			}
			return nil
		},
	})
}

func TestBudgetAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	api.FailNext(http.MethodPost, "/v1/budgets",
		fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Amount must be greater than zero"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      budgetConfig(api, "Platform", "500", ""),
				ExpectError: regexp.MustCompile(`Failed to create budget(.|\n)*Amount\s+must\s+be\s+greater\s+than\s+zero`),
			},
			{Config: budgetConfig(api, "Platform", "500", "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api),
						fakeapi.Problem(http.StatusNotFound, "not_found", "Segment not found"))
				},
				Config:      budgetConfig(api, "Platform", "600", ""),
				ExpectError: regexp.MustCompile(`Failed to update budget(.|\n)*Segment\s+not\s+found`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, "/v1/budgets/"+budgetOnlyID(t, api),
						fakeapi.Problem(http.StatusForbidden, "forbidden", "Budgets are not in this plan"))
				},
				Config:      budgetConfig(api, "Platform", "500", ""),
				ExpectError: regexp.MustCompile(`Failed to read budget(.|\n)*Budgets\s+are\s+not\s+in\s+this\s+plan`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, "/v1/budgets/"+budgetOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "conflict", "Budget is locked"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete budget(.|\n)*Budget\s+is\s+locked`),
			},
		},
	})
}

// An update sends back, as If-Match, the ETag of the read the plan was made from, so an edit made
// in the product between that read and the apply is refused rather than overwritten, and reads
// as a change outside Terraform. "500" stays "500" in state although the API answers it at eight
// decimals, so the scale never plans an update.
func TestBudgetUpdateSendsTheVersionItReadAndStopsOnAnOutsideChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	var readTag string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "amount", "500"),
					func(*terraform.State) error {
						readTag = api.ETag("/v1/budgets", budgetOnlyID(t, api))
						return nil
					},
				),
			},
			{
				Config: budgetConfig(api, "Platform", "500.00", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_budget.b", plancheck.ResourceActionUpdate)},
				},
				Check: func(*terraform.State) error {
					if puts := api.Requests(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api)); len(puts) != 0 {
						return fmt.Errorf("the same amount at another scale sent %d updates", len(puts))
					}
					return nil
				},
			},
			{
				Config: budgetConfig(api, "Platform EU", "500.00", ""),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
					if got := update.Header.Get("If-Match"); got == "" || got != readTag {
						return fmt.Errorf("update sent If-Match %q, want the ETag of the last read %q", got, readTag)
					}
					return nil
				},
			},
			{
				PreConfig: func() {
					id := budgetOnlyID(t, api)
					api.BeforeNext(http.MethodPatch, "/v1/budgets/"+id, func() {
						api.Update("/v1/budgets", id, func(obj map[string]any) { obj["name"] = "Renamed in the console" })
					})
				},
				Config:      budgetConfig(api, "Platform US", "500.00", ""),
				ExpectError: regexp.MustCompile(`Budget changed outside Terraform`),
			},
			// The next plan reads the edit, and applying it writes over what it showed.
			{
				Config: budgetConfig(api, "Platform US", "500.00", ""),
				Check:  resource.TestCheckResourceAttr("costnative_budget.b", "name", "Platform US"),
			},
		},
	})
}

// The API stores a budget amount to the cent and refuses one that is not above zero, is finer
// than the cent or has more than 16 integer digits. The provider refuses the same amounts at plan,
// as amount and as a period's amount, on create and on update, so none of them reaches the API.
func TestBudgetAmountOutsideTheAPIsRuleIsRefusedAtPlan(t *testing.T) {
	t.Parallel()

	for _, amount := range []string{"0", "-5", "1250.125", "10000000000000000"} {
		t.Run(amount, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeBudgets(api)
			want := regexp.MustCompile(`(?s)Invalid amount.*amount\s*=\s*"` + regexp.QuoteMeta(amount) + `".*must\s+be\s+a\s+decimal\s+amount\s+above\s+0\s+with\s+at\s+most\s+two\s+decimals\s+and\s+16\s+integer\s+digits`)
			refused := func(config string) resource.TestStep {
				return resource.TestStep{Config: config, ExpectError: want}
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					refused(budgetConfig(api, "Platform", amount, "")),
					refused(budgetPeriodsConfig(api, "month", amount)),
					{Config: budgetConfig(api, "Platform", "500", "")},
					refused(budgetConfig(api, "Platform", amount, "")),
					refused(budgetPeriodsConfig(api, "month", amount)),
					{
						PreConfig: func() {
							if posts := api.Requests(http.MethodPost, ""); len(posts) != 1 {
								t.Errorf("refused amounts sent creates: %d creates, want the valid one alone", len(posts))
							}
							if puts := api.Requests(http.MethodPatch, ""); len(puts) != 0 {
								t.Errorf("refused amounts sent %d updates", len(puts))
							}
						},
						Config:   budgetConfig(api, "Platform", "500", ""),
						PlanOnly: true,
					},
				},
			})
		})
	}
}

func TestBudgetMessageNoteAndMemberAreSentKeptAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	testMessageNoteAndMember(t, messageResource{
		address: "costnative_budget.b", path: "/v1/budgets", api: api,
		config: func(name, attrs string) string { return budgetConfig(api, name, "500", attrs) },
		id:     func() string { return budgetOnlyID(t, api) },
	})
}

// An update sends the weekly summary only when it changes.
func TestBudgetWeeklySummary(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	wantSent := func(body map[string]any, want any) error {
		if body["sendWeeklySummary"] != want {
			return fmt.Errorf("sendWeeklySummary sent = %v, want %v", body["sendWeeklySummary"], want)
		}
		return nil
	}
	created := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			return wantSent(api.LastRequest(http.MethodPost, "/v1/budgets").Body, want)
		}
	}
	updated := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			return wantSent(api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api)).Body, want)
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "send_weekly_summary", "false"), created(false)),
			},
			{
				Config: budgetConfig(api, "Platform", "500", "  send_weekly_summary = true\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "send_weekly_summary", "true"), updated(true)),
			},
			{
				Config: budgetConfig(api, "Renamed", "500", "  send_weekly_summary = true\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "send_weekly_summary", "true"), updated(nil)),
			},
			{
				// Taken out of the configuration, it goes back to the default.
				Config: budgetConfig(api, "Renamed", "500", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "send_weekly_summary", "false"), updated(false)),
			},
		},
	})
}

// A split budget sends its split, its lines and carry on; state keeps the
// amount a line was written with; an edit sends the lines whole, a removed split clears them, and
// an import plans nothing.
func TestBudgetSplitLinesAndCarryOn(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	lastUpdate := func() fakeapi.Request {
		return api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
	}
	split := `  split_by = { dimension = "tag", key = "team" }
  is_open_ended = false
  lines = {
    search = { amount = "100", team_id = "team_0000000000000000000001", channel_ids = ["app_email"] }
    payments = { amounts = [
      { start_date = "2026-10-01", amount = "200.0" },
      { start_date = "2026-11-01", amount = "250" },
    ] }
  }
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: budgetConfig(api, "Platform", "500", split),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "split_by.dimension", "tag"),
					resource.TestCheckResourceAttr("costnative_budget.b", "split_by.key", "team"),
					resource.TestCheckResourceAttr("costnative_budget.b", "is_open_ended", "false"),
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.search.amount", "100"),
					resource.TestCheckNoResourceAttr("costnative_budget.b", "lines.search.amounts.#"),
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.search.team_id", "team_0000000000000000000001"),
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.search.channel_ids.0", "app_email"),
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.payments.amounts.0.amount", "200.0"),
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.payments.amounts.1.amount", "250"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/budgets")
						lines, _ := create.Body["lines"].([]any)
						sentSplit, _ := create.Body["splitBy"].(map[string]any)
						switch {
						case sentSplit["dimension"] != "tag" || sentSplit["key"] != "team":
							return fmt.Errorf("create split = %s", create.Raw)
						case create.Body["isOpenEnded"] != false || len(lines) != 2:
							return fmt.Errorf("create body = %s", create.Raw)
						case lines[1].(map[string]any)["amount"] != "100" || lines[0].(map[string]any)["amounts"] == nil:
							return fmt.Errorf("create lines = %v", lines)
						}
						return nil
					},
				),
			},
			{
				// The same configuration plans nothing: the scales hold.
				Config:   budgetConfig(api, "Platform", "500", split),
				PlanOnly: true,
			},
			{
				Config: budgetConfig(api, "Platform", "500", `  split_by = { dimension = "tag", key = "team" }
  lines = { search = { amount = "150" } }
`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_budget.b", "lines.%", "1"),
					resource.TestCheckResourceAttr("costnative_budget.b", "is_open_ended", "true"),
					func(*terraform.State) error {
						update := lastUpdate()
						lines, _ := update.Body["lines"].([]any)
						if len(lines) != 1 || update.Body["isOpenEnded"] != true || update.Body["splitBy"] == nil {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_budget.b",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: budgetConfig(api, "Platform", "500", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.b", "split_by.dimension"),
					resource.TestCheckNoResourceAttr("costnative_budget.b", "lines.%"),
					func(*terraform.State) error {
						update := lastUpdate()
						if split, sent := update.Body["splitBy"]; !sent || split != nil || len(update.Body) != 1 {
							return fmt.Errorf("update body = %s, want only a null split", update.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}

func TestBudgetLinesRefusedAtPlan(t *testing.T) {
	t.Parallel()

	for name, attrs := range map[string]string{
		"lines without a split":     "  lines = { search = { amount = \"1\" } }\n",
		"a line with both amounts":  "  split_by = { dimension = \"serviceName\" }\n  lines = { EC2 = { amount = \"1\", amounts = [{ start_date = \"2026-10-01\", amount = \"1\" }] } }\n",
		"a line with no amount":     "  split_by = { dimension = \"serviceName\" }\n  lines = { EC2 = {} }\n",
		"a blank value":             "  split_by = { dimension = \"serviceName\" }\n  lines = { \" \" = { amount = \"1\" } }\n",
		"no lines":                  "  split_by = { dimension = \"serviceName\" }\n  lines = {}\n",
		"a tag split without a key": "  split_by = { dimension = \"tag\" }\n",
		"a key no dimension takes":  "  split_by = { dimension = \"serviceName\", key = \"team\" }\n",
		"an unknown dimension":      "  split_by = { dimension = \"ServiceName\" }\n",
		"a split on a usage budget": usageBudgetAttrs("Tokens") + "  split_by = { dimension = \"serviceName\" }\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeBudgets(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      budgetConfig(api, "Platform", "500", attrs),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`(?i)split|amount|lines|value`),
				}},
			})
		})
	}
}

// Configuration names a line's channels and amounts in any order; the API answers them in its own
// order, which state must not take over, or the apply is inconsistent. Removing the lines keeps the
// split.
func TestBudgetLinesKeepTheConfiguredOrder(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	unordered := budgetConfig(api, "Platform", "500", `  split_by = { dimension = "serviceName" }
  lines = { "Amazon EC2" = { channel_ids = ["app_b", "app_a"], amounts = [
    { start_date = "2026-11-01", amount = "20" },
    { start_date = "2026-10-01", amount = "10" },
  ] } }
`)
	splitAlone := budgetConfig(api, "Platform", "500", "  split_by = { dimension = \"serviceName\" }\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: unordered,
				Check:  resource.TestCheckResourceAttr("costnative_budget.b", "lines.Amazon EC2.amounts.0.start_date", "2026-11-01"),
			},
			{Config: unordered, PlanOnly: true},
			{
				Config: splitAlone,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_budget.b", "lines.%"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
						lines, listed := update.Body["lines"].([]any)
						if !listed || len(lines) != 0 || update.Body["splitBy"] == nil {
							return fmt.Errorf("update body = %s, want an empty list of lines beside the split", update.Raw)
						}
						return nil
					},
				),
			},
			{Config: splitAlone, PlanOnly: true},
		},
	})
}

// Every threshold sends its own channels, one naming none an empty list, so it keeps none of what it
// held and takes none of the others'. They change in place and import as configured.
func TestBudgetAlertsNameTheirOwnChannels(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	const address = "costnative_budget.b"
	config := func(first, second string) string {
		return budgetConfig(api, "Platform", "500", fmt.Sprintf(
			"  alerts = [{ threshold_percent = 80%s }, { threshold_percent = 100%s }]\n", first, second))
	}
	sent := func(request func() fakeapi.Request, want string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			var got []any
			alerts, _ := request().Body["alerts"].([]any)
			for _, a := range alerts {
				got = append(got, a.(map[string]any)["channelIds"])
			}
			if fmt.Sprint(got) != want {
				return fmt.Errorf("channels sent = %v, want %s", got, want)
			}
			return nil
		}
	}
	created := func() fakeapi.Request { return api.LastRequest(http.MethodPost, "/v1/budgets") }
	updated := func() fakeapi.Request {
		return api.LastRequest(http.MethodPatch, "/v1/budgets/"+budgetOnlyID(t, api))
	}
	email, both := `, channel_ids = ["app_email"]`, `, channel_ids = ["app_slack", "app_email"]`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config(email, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemAttr(address, "alerts.0.channel_ids.*", "app_email"),
					resource.TestCheckNoResourceAttr(address, "alerts.1.channel_ids.#"),
					sent(created, "[[app_email] []]"),
				),
			},
			{Config: config(both, email), Check: sent(updated, "[[app_email app_slack] [app_email]]")},
			{Config: config(both, email), PlanOnly: true},
			{ResourceName: address, ImportState: true, ImportStateVerify: true},
			{Config: config("", ""), Check: sent(updated, "[[] []]")},
			{Config: config("", ""), PlanOnly: true},
		},
	})
}
