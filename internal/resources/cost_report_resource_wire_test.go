package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	costReportPath    = "/v1/cost-reports"
	costReportAddress = "costnative_cost_report.r"
	costReportQuery   = "costs.provider = 'aws'"
	costReportStored  = `[{"field":"Provider","operator":"In","values":["aws"]}]`
	costReportMetric  = "bmt_0000000000000000000001"
	// The 22 characters after a virtual tag's or lookup table's prefix. A literal `key = "alk_...`
	// with them reads to the secret scan's generic-api-key rule as a key, so the ids are built from it.
	madeUpIDBody = "AbC-_09xyzAbC-_09xyzaQ"
)

// costReportDocuments is how the API stores the filter the report tests configure.
var costReportDocuments = map[string]string{costReportQuery: costReportStored}

// costReportFake serves /v1/cost-reports. Its workspace's defaults show a comparison and a forecast,
// so a report without either has to say so. Like the API, it stores a filter as its JSON document,
// trims names, answers amounts at eight decimals, replaces a comparison whole, merges a unit cost field by
// field, turns off what needs a forecast or change points with them, and splits shared cost only between segments.
func costReportFake(api *fakeapi.Server) {
	api.Collection(costReportPath, fakeapi.Collection{
		IDPrefix:  "crp_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{
				"chartType": "stackedBar", "chartAxis": "date", "chartValues": "amount", "granularity": "day", "dateRange": "thisMonth",
				"groupBy": []any{map[string]any{"dimension": "serviceName"}}, "calculations": []any{},
				"settings": map[string]any{
					"costBasis": "effective", "includeCredits": false, "includeRefunds": false, "includeTax": false, "showEstimates": true,
					"measure": "cost", "comparison": map[string]any{"mode": "previousPeriod"}, "showForecast": true, "forecastByGroup": false,
					"showChangePoints": false, "changePointsIgnoreWeekends": false, "sharedCostDisplay": "shownOnItsOwn",
				},
				"isBuiltIn": false, "isRestricted": false, "createdAt": "2026-10-05T09:00:00Z",
			}
			costReportApply(obj, body)
			settings, _ := body["settings"].(map[string]any)
			if groupsBySegment(obj) && settings["sharedCostDisplay"] == nil {
				obj["settings"].(map[string]any)["sharedCostDisplay"] = "split"
			}
			return obj
		},
		Refuse: costReportRefusal,
		Apply:  costReportApply,
	})
	translatedFilters(api, costReportDocuments)
}

func costReportApply(obj, body map[string]any) {
	bySegment := groupsBySegment(obj)
	if sent, _ := body["settings"].(map[string]any); sent != nil {
		settings := maps.Clone(obj["settings"].(map[string]any))
		for _, whole := range []string{"countOf", "comparison"} {
			if sent[whole] != nil {
				delete(settings, whole)
			}
		}
		obj["settings"] = settings
	}
	fakeapi.Merge(obj, body)
	obj["name"] = trimmed(obj["name"])
	obj["filter"] = storedFilter(costReportDocuments, obj["filter"])

	calculations := []any{}
	sentCalculations, _ := obj["calculations"].([]any)
	for _, entry := range sentCalculations {
		calculation := entry.(map[string]any)
		calculations = append(calculations, map[string]any{"calculationId": calculation["calculationId"], "isOnChart": calculation["isOnChart"] == true})
	}
	obj["calculations"] = calculations

	settings := obj["settings"].(map[string]any)
	settings["formula"] = trimmed(settings["formula"])
	if settings["showForecast"] == false {
		settings["forecastByGroup"] = false
	}
	sentSettings, _ := body["settings"].(map[string]any)
	switch {
	case !groupsBySegment(obj):
		settings["sharedCostDisplay"] = "shownOnItsOwn"
	case !bySegment && sentSettings["sharedCostDisplay"] == nil:
		settings["sharedCostDisplay"] = "split"
	}
	if settings["showChangePoints"] == false {
		settings["changePointsIgnoreWeekends"] = false
	}
	if settings["measure"] != "count" {
		settings["countOf"] = nil
	}
	if sent, ok := settings["unitCost"].(map[string]any); ok {
		unitCost := map[string]any{"method": "perUnit", "scale": 1}
		fakeapi.Merge(unitCost, sent)
		unitCost["name"] = trimmed(unitCost["name"])
		unitCost["labelFilter"] = normalizedLabelFilter(unitCost["labelFilter"])
		for _, bound := range []string{"targetMin", "targetMax"} {
			if unitCost[bound] != nil {
				unitCost[bound] = eightDecimals(unitCost[bound])
			}
		}
		settings["unitCost"] = unitCost
	}
	series := []any{}
	sentSeries, _ := settings["series"].([]any)
	for _, entry := range sentSeries {
		stored := map[string]any{"shiftBins": 0}
		fakeapi.Merge(stored, entry.(map[string]any))
		if stored["type"] == "cost" && stored["measure"] == nil {
			stored["measure"] = "cost"
		}
		stored["filter"] = storedFilter(costReportDocuments, stored["filter"])
		stored["labelFilter"] = normalizedLabelFilter(stored["labelFilter"])
		series = append(series, stored)
	}
	settings["series"] = series
}

// groupsBySegment is whether a stored report has segments to split shared cost between.
func groupsBySegment(report map[string]any) bool {
	groupings, _ := report["groupBy"].([]any)
	return slices.ContainsFunc(groupings, func(grouping any) bool { return grouping.(map[string]any)["dimension"] == "segment" })
}

// costReportWithoutUnitCost leaves a report's settings as the API does once it charts no metric.
func costReportWithoutUnitCost(settings map[string]any) {
	settings["unitCost"] = nil
}

// normalizedLabelFilter is a label filter as the API answers it: every key and value trimmed, and null
// for none.
func normalizedLabelFilter(sent any) any {
	stored := []any{}
	conditions, _ := sent.([]any)
	if len(conditions) == 0 {
		return nil
	}
	for _, entry := range conditions {
		condition := entry.(map[string]any)
		labels := []any{}
		values, _ := condition["values"].([]any)
		for _, value := range values {
			labels = append(labels, trimmed(value))
		}
		stored = append(stored, map[string]any{"key": trimmed(condition["key"]), "values": labels})
	}
	return stored
}

// costReportRefusal is the API's 400 for a report that would hold a custom window or comparison without its
// days, days sent beside a named one, or a setting without the one it needs.
func costReportRefusal(obj, body map[string]any) *fakeapi.Response {
	refuse := func(detail string) *fakeapi.Response {
		resp := fakeapi.Problem(http.StatusBadRequest, "CostReport.Invalid", detail)
		return &resp
	}
	report := maps.Clone(obj)
	fakeapi.Merge(report, body)
	settings, _ := report["settings"].(map[string]any)
	sent, _ := body["settings"].(map[string]any)
	comparison, compared := sent["comparison"].(map[string]any)
	unitCost, _ := settings["unitCost"].(map[string]any)
	counted, _ := sent["countOf"].(map[string]any)
	switch {
	case report["dateRange"] != "custom" && (body["startDate"] != nil || body["endDate"] != nil):
		return refuse("Days belong to a custom window.")
	case report["dateRange"] == "custom" && (report["startDate"] == nil || report["endDate"] == nil):
		return refuse("A custom interval needs both a start and an end date.")
	case compared && (comparison["mode"] == "custom") != (comparison["startDate"] != nil && comparison["endDate"] != nil):
		return refuse("A custom comparison has both days, and no other has one.")
	case report["chartType"] == "waterfall" && settings["comparison"].(map[string]any)["mode"] == "none":
		return refuse("A waterfall needs a comparison.")
	case report["granularity"] == "hour" && settings["showForecast"] == true:
		return refuse("An hourly report has no forecast.")
	case sent["countOf"] != nil && settings["measure"] != "count":
		return refuse("What a report counts comes with the count measure.")
	case counted["dimension"] == "resourceId":
		return refuse("Leave countOf out to count resources.")
	case sent["sharedCostDisplay"] == "split" && !groupsBySegment(report):
		return refuse("Only a report grouped by segment splits shared cost.")
	case unitCost != nil && unitCost["businessMetricId"] == nil:
		return refuse("A unit cost needs its metric.")
	case namesNull(body, "groupBy", "calculations"), namesNull(sent, "series"):
		return refuse("An empty list empties it, not null.")
	}
	return nil
}

// costReportConfig is a cost report whose attributes, its name included, are body, one per line.
func costReportConfig(api *fakeapi.Server, body string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_report" "r" {
  workspace_id = %q
%s}
`, testWorkspace, body)
}

// servicesReport is a cost report with attributes beside its name.
func servicesReport(api *fakeapi.Server, extra string) string {
	return costReportConfig(api, "  name = \"Services\"\n"+extra)
}

func costReportOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	return onlyID(t, api, costReportPath)
}

// costReportUnknownAtPlan is a resource whose output is input once applied and unknown at plan.
func costReportUnknownAtPlan(name, input string) string {
	return fmt.Sprintf("\nresource \"terraform_data\" %q {\n  input = %s\n}\n", name, input)
}

// costReportOptions sets every argument a report has beside a unit cost, which a formula excludes.
const costReportOptions = `  folder_id         = "fld_0000000000000000000007"
  filter          = "` + costReportQuery + `"
  saved_filter_id = "flt_0000000000000000000001"
  group_by        = [{ dimension = "tag", key = "team" }, { dimension = "region" }]
  date_range      = "custom"
  start_date      = "2026-01-01"
  end_date        = "2026-03-31"
  granularity     = "week"
  chart           = { type = "line", values = "percentOfTotal" }
  cost_basis      = "billed"
  include_credits = true
  show_estimates  = false
  include_refunds = true
  include_tax     = true
  measure         = "count"
  count_of        = { dimension = "subAccount" }
  formula         = "A / B"
  comparison      = { mode = "custom", start_date = "2025-01-01", end_date = "2025-03-31" }
  forecast        = { by_group = true }
  change_points   = { ignore_weekends = true }
  series = [
    { letter = "B", type = "cost", filter = "` + costReportQuery + `", measure = "usage", cost_basis = "list", shift_bins = 1 },
    { letter = "C", type = "businessMetric", business_metric_id = "` + costReportMetric + `", label_filter = [{ key = "region", values = ["eu"] }] },
    { letter = "D", type = "budget", budget_id = "bud_0000000000000000000001" },
  ]
`

func TestCostReportLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: servicesReport(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(costReportAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(costReportAddress, "group_by.0.dimension", "serviceName"),
					resource.TestCheckResourceAttr(costReportAddress, "chart.type", "stackedBar"),
					resource.TestCheckResourceAttr(costReportAddress, "date_range", "thisMonth"),
					resource.TestCheckResourceAttr(costReportAddress, "cost_basis", "effective"),
					resource.TestCheckResourceAttr(costReportAddress, "show_estimates", "true"),
					resource.TestCheckResourceAttr(costReportAddress, "measure", "cost"),
					resource.TestCheckResourceAttr(costReportAddress, "created_at", "2026-10-05T09:00:00Z"),
					resource.TestCheckNoResourceAttr(costReportAddress, "comparison.mode"),
					resource.TestCheckNoResourceAttr(costReportAddress, "forecast.by_group"),
					resource.TestMatchResourceAttr(costReportAddress, "id", regexp.MustCompile(`^crp_.{22}$`)),
					func(*terraform.State) error {
						// What the workspace decides is left out, and what it would turn on is sent as off.
						want := map[string]any{
							"workspaceId": testWorkspace, "name": "Services", "groupBy": []any{map[string]any{"dimension": "serviceName"}},
							"chartType": "stackedBar", "chartAxis": "date", "chartValues": "amount",
							"settings": map[string]any{
								"measure": "cost", "comparison": map[string]any{"mode": "none"}, "showForecast": false, "showChangePoints": false,
							},
						}
						if create := api.LastRequest(http.MethodPost, costReportPath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: servicesReport(api, costReportOptions),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(costReportAddress, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(costReportAddress, "filter", costReportQuery),
					resource.TestCheckResourceAttr(costReportAddress, "chart.axis", "date"),
					resource.TestCheckResourceAttr(costReportAddress, "series.0.filter", costReportQuery),
					resource.TestCheckNoResourceAttr(costReportAddress, "series.1.measure"),
					storedField(t, api, costReportPath, "filter", costReportStored),
					storedField(t, api, costReportPath, "startDate", "2026-01-01"),
					storedField(t, api, costReportPath, "granularity", "week"),
					storedField(t, api, costReportPath, "chartValues", "percentOfTotal"),
					storedField(t, api, costReportPath, "settings.costBasis", "billed"),
					storedField(t, api, costReportPath, "settings.showEstimates", false),
					storedField(t, api, costReportPath, "settings.countOf", map[string]any{"dimension": "subAccount"}),
					storedField(t, api, costReportPath, "settings.formula", "A / B"),
					storedField(t, api, costReportPath, "settings.comparison.mode", "custom"),
					storedField(t, api, costReportPath, "settings.comparison.startDate", "2025-01-01"),
					storedField(t, api, costReportPath, "settings.forecastByGroup", true),
					storedField(t, api, costReportPath, "settings.changePointsIgnoreWeekends", true),
				),
			},
			{Config: servicesReport(api, costReportOptions), PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(costReportPath); len(ids) != 0 {
				return fmt.Errorf("cost reports left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Removing an argument returns it to the API's default, and to what the report has where the
// workspace decided it.
func TestCostReportWithoutItsArgumentsReturnsToTheDefaults(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	// A window of its own stays named, since the API keeps the last one and a custom one needs its days.
	testRemoval(t, removal{
		with:    servicesReport(api, costReportOptions),
		without: servicesReport(api, "  date_range = \"last30Days\"\n"),
		reset: resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "folderId", nil),
			storedField(t, api, costReportPath, "filter", nil),
			storedField(t, api, costReportPath, "savedFilterId", nil),
			storedField(t, api, costReportPath, "groupBy", []any{map[string]any{"dimension": "serviceName"}}),
			storedField(t, api, costReportPath, "startDate", nil),
			storedField(t, api, costReportPath, "endDate", nil),
			storedField(t, api, costReportPath, "chartType", "stackedBar"),
			storedField(t, api, costReportPath, "chartValues", "amount"),
			storedField(t, api, costReportPath, "settings.measure", "cost"),
			storedField(t, api, costReportPath, "settings.countOf", nil),
			storedField(t, api, costReportPath, "settings.formula", nil),
			storedField(t, api, costReportPath, "settings.series", []any{}),
			storedField(t, api, costReportPath, "settings.comparison.mode", "none"),
			storedField(t, api, costReportPath, "settings.comparison.startDate", nil),
			storedField(t, api, costReportPath, "settings.showForecast", false),
			storedField(t, api, costReportPath, "settings.showChangePoints", false),
			storedField(t, api, costReportPath, "granularity", "week"),
			storedField(t, api, costReportPath, "settings.costBasis", "billed"),
			storedField(t, api, costReportPath, "settings.includeTax", true),
		),
	})
}

func TestCostReportGroupsByNothingAsOneTotal(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	config := servicesReport(api, "  group_by = []\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: servicesReport(api, "")},
			{Config: config, Check: storedField(t, api, costReportPath, "groupBy", []any{})},
			{Config: config, PlanOnly: true},
		},
	})
}

// A report by segment takes the workspace's way to show shared cost, keeps the one it names, and lets go of
// it when it is grouped by something else: the state's split sent along would be refused.
func TestCostReportSplitsSharedCostOnlyBySegment(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	bySegment := "  group_by = [{ dimension = \"segment\" }]\n"
	byService := servicesReport(api, "  group_by = [{ dimension = \"serviceName\" }]\n")
	stored := func(want string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "settings.sharedCostDisplay", want),
			resource.TestCheckResourceAttr(costReportAddress, "shared_cost_display", want),
		)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: servicesReport(api, bySegment), Check: stored("split")},
			{Config: servicesReport(api, bySegment+"  shared_cost_display = \"shownOnItsOwn\"\n"), Check: stored("shownOnItsOwn")},
			{Config: servicesReport(api, bySegment+"  shared_cost_display = \"split\"\n"), Check: stored("split")},
			{Config: byService, Check: stored("shownOnItsOwn")},
			{Config: byService, PlanOnly: true},
			// By segment again, it takes the workspace's default, not what it showed by service.
			{Config: servicesReport(api, bySegment), Check: stored("split")},
			{
				Config: strings.Replace(servicesReport(api, bySegment), "  group_by", "  granularity = \"week\"\n  group_by", 1),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectKnownValue(costReportAddress, tfjsonpath.New("shared_cost_display"), knownvalue.StringExact("split")),
				}},
				Check: stored("split"),
			},
		},
	})
}

func TestCostReportCalculationsAreSentKeptAndRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	const margin, trend = "clc_0000000000000000000001", "clc_0000000000000000000002"
	testRemoval(t, removal{
		with: servicesReport(api, fmt.Sprintf(
			"  calculations = [{ calculation_id = %q, is_on_chart = true }, { calculation_id = %q }]\n", margin, trend)),
		without: servicesReport(api, ""),
		reset: resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "calculations", []any{}),
			func(*terraform.State) error {
				want := []any{map[string]any{"calculationId": margin, "isOnChart": true}, map[string]any{"calculationId": trend, "isOnChart": false}}
				if create := api.LastRequest(http.MethodPost, costReportPath); fmt.Sprint(create.Body["calculations"]) != fmt.Sprint(want) {
					return fmt.Errorf("create sent calculations %v, want %v", create.Body["calculations"], want)
				}
				return nil
			},
		),
	})
}

const costReportFullUnitCost = `  unit_cost = {
    business_metric_id = "` + costReportMetric + `"
    method             = "perUnit"
    scale              = 1000
    name               = "Cost per customer"
    label_filter       = [{ key = " region ", values = ["eu", " us"] }]
    target_min         = "1.5"
    target_max         = "2.50"
  }
`

func TestCostReportWithoutItsUnitCostChartsNoMetric(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	testRemoval(t, removal{
		with:    servicesReport(api, costReportFullUnitCost),
		without: servicesReport(api, ""),
		reset: resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "settings.unitCost", nil),
			func(*terraform.State) error {
				update := api.LastRequest(http.MethodPatch, costReportPath+"/"+costReportOnlyID(t, api))
				settings, _ := update.Body["settings"].(map[string]any)
				if unitCost, sent := settings["unitCost"]; !sent || unitCost != nil {
					return fmt.Errorf("update sent %s, want unitCost null", update.Raw)
				}
				return nil
			},
		),
	})
}

// The API trims labels and a name and answers bounds at eight decimals, which the configured spelling
// already says. An option removed on its own returns to its default.
func TestCostReportUnitCostKeepsItsConfiguredSpellingAndResetsItsOptions(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	metricAlone := servicesReport(api, fmt.Sprintf("  unit_cost = { business_metric_id = %q }\n", costReportMetric))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: servicesReport(api, costReportFullUnitCost),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(costReportAddress, "unit_cost.target_max", "2.50"),
					resource.TestCheckResourceAttr(costReportAddress, "unit_cost.label_filter.0.key", " region "),
					storedField(t, api, costReportPath, "settings.unitCost.targetMax", "2.50000000"),
					storedField(t, api, costReportPath, "settings.unitCost.scale", 1000),
				),
			},
			{Config: servicesReport(api, costReportFullUnitCost), PlanOnly: true},
			{
				Config: metricAlone,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(costReportAddress, "unit_cost.scale", "1"),
					storedField(t, api, costReportPath, "settings.unitCost.businessMetricId", costReportMetric),
					storedField(t, api, costReportPath, "settings.unitCost.scale", 1),
					storedField(t, api, costReportPath, "settings.unitCost.name", nil),
					storedField(t, api, costReportPath, "settings.unitCost.labelFilter", nil),
					storedField(t, api, costReportPath, "settings.unitCost.targetMin", nil),
				),
			},
			{Config: metricAlone, PlanOnly: true},
		},
	})
}

// A formula and a unit cost exclude each other, so each takes the other's place in one update.
func TestCostReportMovesBetweenAFormulaAndAUnitCost(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	formula := servicesReport(api, "  formula = \"A * 2\"\n")
	unitCost := servicesReport(api, fmt.Sprintf("  unit_cost = { business_metric_id = %q }\n", costReportMetric))
	charts := func(formula, metric any) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "settings.formula", formula),
			storedField(t, api, costReportPath, "settings.unitCost.businessMetricId", metric),
		)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: formula, Check: charts("A * 2", nil)},
			{Config: unitCost, Check: charts(nil, costReportMetric)},
			{Config: formula, Check: charts("A * 2", nil)},
		},
	})
}

// A count without a count_of counts resources, also after it counted something else: the update says so
// with null.
func TestCostReportCountWithoutADimensionCountsResources(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	testRemoval(t, removal{
		with:    servicesReport(api, "  measure = \"count\"\n  count_of = { dimension = \"tag\", key = \"team\" }\n"),
		without: servicesReport(api, "  measure = \"count\"\n"),
		reset: resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, costReportPath, "settings.countOf", nil),
			func(*terraform.State) error {
				update := api.LastRequest(http.MethodPatch, costReportPath+"/"+costReportOnlyID(t, api))
				settings, _ := update.Body["settings"].(map[string]any)
				if counted, sent := settings["countOf"]; !sent || counted != nil {
					return fmt.Errorf("update sent %s, want countOf null", update.Raw)
				}
				return nil
			},
		),
	})
}

// Each of these is on with an empty block, whose options take their defaults.
func TestCostReportEmptyBlocksTurnTheirPartOn(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	config := servicesReport(api, "  comparison = { mode = \"previousPeriod\" }\n  forecast = {}\n  change_points = {}\n  chart = {}\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(costReportAddress, "comparison.mode", "previousPeriod"),
					storedField(t, api, costReportPath, "settings.comparison.mode", "previousPeriod"),
					storedField(t, api, costReportPath, "settings.showForecast", true),
					storedField(t, api, costReportPath, "settings.showChangePoints", true),
					storedField(t, api, costReportPath, "chartType", "stackedBar"),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestCostReportIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	const id = "crp_0000000000000000000099"
	for name, config := range map[string]string{"with every argument": costReportOptions, "with a unit cost": costReportFullUnitCost, "bare": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costReportFake(api)
			config = strings.NewReplacer(costReportQuery, strings.ReplaceAll(costReportStored, `"`, `\"`),
				`" region "`, `"region"`, `" us"`, `"us"`, `"2.50"`, `"2.5"`).Replace(config)
			report := map[string]any{
				"name": "Services", "chartType": "stackedBar", "chartAxis": "date", "chartValues": "amount", "granularity": "day",
				"dateRange": "thisMonth", "groupBy": []any{map[string]any{"dimension": "serviceName"}}, "createdAt": "2026-10-05T09:00:00Z",
				"settings": map[string]any{
					"costBasis": "billed", "measure": "cost", "comparison": map[string]any{"mode": "none"}, "showForecast": false, "showChangePoints": false,
					"includeCredits": false, "includeRefunds": false, "includeTax": false, "showEstimates": true,
				},
			}
			label := []any{map[string]any{"key": "region", "values": []any{"eu"}}}
			switch name {
			case "with every argument":
				fakeapi.Merge(report, map[string]any{
					"folderId": "fld_0000000000000000000007", "filter": costReportStored, "savedFilterId": "flt_0000000000000000000001",
					"groupBy":   []any{map[string]any{"dimension": "tag", "key": "team"}, map[string]any{"dimension": "region"}},
					"dateRange": "custom", "startDate": "2026-01-01", "endDate": "2026-03-31", "granularity": "week",
					"chartType": "line", "chartValues": "percentOfTotal",
					"settings": map[string]any{
						"includeCredits": true, "showEstimates": false, "includeRefunds": true, "includeTax": true,
						"measure": "count", "countOf": map[string]any{"dimension": "subAccount"}, "formula": "A / B",
						"comparison":   map[string]any{"mode": "custom", "startDate": "2025-01-01", "endDate": "2025-03-31"},
						"showForecast": true, "forecastByGroup": true, "showChangePoints": true, "changePointsIgnoreWeekends": true,
						"series": []any{
							map[string]any{"letter": "B", "type": "cost", "filter": costReportStored, "measure": "usage", "costBasis": "list", "shiftBins": 1},
							map[string]any{"letter": "C", "type": "businessMetric", "businessMetricId": costReportMetric, "labelFilter": label},
							map[string]any{"letter": "D", "type": "budget", "budgetId": "bud_0000000000000000000001"},
						},
					},
				})
			case "with a unit cost":
				fakeapi.Merge(report, map[string]any{"settings": map[string]any{"unitCost": map[string]any{
					"businessMetricId": costReportMetric, "method": "perUnit", "scale": 1000,
					"name": "Cost per customer", "targetMin": "1.50000000", "targetMax": "2.50000000",
					"labelFilter": []any{map[string]any{"key": "region", "values": []any{"eu", "us"}}},
				}}})
			}
			costReportApply(report, nil)
			api.PutIn(costReportPath, testWorkspace, id, report)
			testImport(t, imported{address: costReportAddress, id: id, config: servicesReport(api, config)})
		})
	}
}

// The workspace's All costs report refuses its name, filter and folders, so an update of anything
// else does not name them.
func TestCostReportUpdateNamesTheFilterAndFolderOnlyWhenTheyChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: servicesReport(api, "")},
			{
				Config: servicesReport(api, "  chart = { type = \"line\" }\n"),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, costReportPath+"/"+costReportOnlyID(t, api))
					for _, field := range []string{"name", "filter", "folderId", "savedFilterId"} {
						if _, sent := update.Body[field]; sent {
							return fmt.Errorf("update sent an unchanged %s: %s", field, update.Raw)
						}
					}
					return nil
				},
			},
		},
	})
}

// costReportPerThousand is the unit cost costReportChartingMetricConfig draws in most tests.
const costReportPerThousand = `scale = 1000`

// costReportChartingMetricConfig is a business metric and a report showing it as a unit cost, as
// charting sets it, counting the metric's eu values. columns are the metric's label columns, which
// replace it when they change.
func costReportChartingMetricConfig(api *fakeapi.Server, name, columns, charting string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric" "m" {
  workspace_id  = %[1]q
  name          = "Customers"
  unit          = "customer"
  label_columns = %[3]s
}

resource "costnative_cost_report" "r" {
  workspace_id = %[1]q
  name         = %[2]q
  unit_cost = {
    business_metric_id = costnative_business_metric.m.id
    label_filter       = [{ key = "region", values = ["eu"] }]
    %[4]s
  }
}
`, testWorkspace, name, columns, charting)
}

// costReportResetOnMetricDelete lands, as the deletion of the report's metric is served, what the API
// does to a report showing it, and elsewhere, a further change made outside Terraform at that moment.
// The ETag after both is returned through tag.
func costReportResetOnMetricDelete(t *testing.T, api *fakeapi.Server, elsewhere func(obj map[string]any), tag *string) func() {
	return func() {
		t.Helper()
		report := costReportOnlyID(t, api)
		api.BeforeNext(http.MethodDelete, "/v1/business-metrics/"+onlyID(t, api, "/v1/business-metrics"), func() {
			api.Update(costReportPath, report, func(obj map[string]any) {
				costReportWithoutUnitCost(obj["settings"].(map[string]any))
				if elsewhere != nil {
					elsewhere(obj)
				}
			})
			*tag = api.ETag(costReportPath, report)
		})
	}
}

// Replacing the metric a report shows deletes the old metric before the report's update, and the API's
// reset of the report under that deletion is the apply's own doing. Any other change made at that
// moment is not, and is refused.
func TestCostReportWhoseMetricIsReplaced(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		charting  string
		elsewhere func(obj map[string]any)
		refused   *regexp.Regexp
	}{
		"per thousand": {charting: costReportPerThousand},
		"with a name and a band": {
			charting: costReportPerThousand + "\n    name = \"Cost per EU customer\"\n    target_max = \"2.5\"",
		},
		"renamed in Costnative at that moment": {
			charting:  costReportPerThousand,
			elsewhere: func(obj map[string]any) { obj["name"] = "Changed in Costnative" },
			refused:   regexp.MustCompile(`Cost report changed outside Terraform`),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costReportFake(api)
			businessMetricFake(api)
			var resetTag string
			replaced := costReportChartingMetricConfig(api, "Cost per customer", `["region", "plan"]`, c.charting)
			steps := []resource.TestStep{
				{Config: costReportChartingMetricConfig(api, "Cost per customer", `["region"]`, c.charting)},
				{
					PreConfig: costReportResetOnMetricDelete(t, api, c.elsewhere, &resetTag),
					Config:    replaced,
					ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.m", plancheck.ResourceActionReplace),
						plancheck.ExpectResourceAction(costReportAddress, plancheck.ResourceActionUpdate),
					}},
					ExpectError: c.refused,
				},
			}
			if c.refused == nil {
				steps[1].Check = func(*terraform.State) error {
					report := costReportOnlyID(t, api)
					update := api.LastRequest(http.MethodPatch, costReportPath+"/"+report)
					if got := update.Header.Get("If-Match"); resetTag == "" || got != resetTag {
						return fmt.Errorf("update sent If-Match %q, want the version the reset left %q", got, resetTag)
					}
					return storedField(t, api, costReportPath, "settings.unitCost.businessMetricId",
						onlyID(t, api, "/v1/business-metrics"))(nil)
				}
				steps = append(steps, resource.TestStep{Config: replaced, PlanOnly: true})
			} else {
				// The refused change stays unread until a refresh, and the destroy that ends the test reads nothing.
				steps = append(steps, resource.TestStep{RefreshState: true, ExpectNonEmptyPlan: true})
			}
			resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
		})
	}
}

// A unit cost someone removed in Costnative reads as the reset does, and only the metric still being
// there tells the two apart.
func TestCostReportWhoseUnitCostWasRemovedElsewhereIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	const other = "bmt_0000000000000000000002"
	api.Handle("GET /v1/business-metrics/"+costReportMetric, func(fakeapi.Request) fakeapi.Response {
		return fakeapi.JSON(map[string]any{"id": costReportMetric, "workspaceId": testWorkspace, "name": "Customers", "unit": "customer"})
	})
	config := func(metric string) string {
		return servicesReport(api, fmt.Sprintf("  unit_cost = { business_metric_id = %q }\n", metric))
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config(costReportMetric)},
			{
				PreConfig: func() {
					id := costReportOnlyID(t, api)
					api.BeforeNext(http.MethodPatch, costReportPath+"/"+id, func() {
						api.Update(costReportPath, id, func(obj map[string]any) { costReportWithoutUnitCost(obj["settings"].(map[string]any)) })
					})
				},
				Config:      config(other),
				ExpectError: regexp.MustCompile(`Cost report changed outside Terraform`),
			},
			// The destroy that ends the test reads nothing, so the change has to be read here.
			{RefreshState: true, ExpectNonEmptyPlan: true},
		},
	})
}

func TestCostReportDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: servicesReport(api, "")},
			{
				PreConfig: func() { api.Remove(costReportPath, costReportOnlyID(t, api)) },
				Config:    servicesReport(api, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(costReportAddress, plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestCostReportAPIErrorsSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					api.FailNext(http.MethodPost, costReportPath, fakeapi.Problem(http.StatusNotFound, "not_found", "The folder was not found"))
				},
				Config:      servicesReport(api, "  folder_id = \"fld_0000000000000000000009\"\n"),
				ExpectError: regexp.MustCompile(`Failed to create cost report(.|\n)*The\s+folder\s+was\s+not\s+found`),
			},
			{Config: servicesReport(api, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, costReportPath+"/"+costReportOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "CostReport.InUse", "A budget counts this report"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete cost report(.|\n)*A\s+budget\s+counts\s+this\s+report`),
			},
		},
	})
}

// The API answers 414 to a request line past 8,192 bytes, which a filter naming a few hundred values
// passes once it is escaped into an address. A write carries the filter in its body.
func TestAFilterLongerThanARequestLineApplies(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	filter := longFilter()
	config := servicesReport(api, fmt.Sprintf("  filter = %q\n", filter))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, Check: resource.TestCheckResourceAttr(costReportAddress, "filter", filter)},
			{Config: config, PlanOnly: true},
		},
	})
}

// What is not known until apply is left to the API rather than refused.
func TestCostReportTakesValuesUnknownAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	config := servicesReport(api, `  measure  = terraform_data.measure.output
  count_of = { dimension = "tag", key = terraform_data.key.output }
  group_by = [{ dimension = "virtualTag", key = terraform_data.virtual_tag.output }]
`) + costReportUnknownAtPlan("measure", `"count"`) + costReportUnknownAtPlan("key", `"team"`) +
		costReportUnknownAtPlan("virtual_tag", fmt.Sprintf("%q", "vtag_"+madeUpIDBody))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					storedField(t, api, costReportPath, "settings.countOf", map[string]any{"dimension": "tag", "key": "team"}),
					storedField(t, api, costReportPath, "groupBy", []any{map[string]any{"dimension": "virtualTag", "key": "vtag_" + madeUpIDBody}}),
				),
			},
			{Config: config, PlanOnly: true},
		},
	})
}

func TestCostReportTakesEveryKindOfGroupingKey(t *testing.T) {
	t.Parallel()
	for dimension, key := range map[string]string{
		"tag": "userAttribute/team", "virtualTag": "vtag_" + madeUpIDBody, "lookupColumn": "alk_" + madeUpIDBody + ".cost.center",
	} {
		t.Run(dimension, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costReportFake(api)
			config := servicesReport(api, fmt.Sprintf("  group_by = [{ dimension = %q, key = %q }]\n", dimension, key))
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: config, Check: resource.TestCheckResourceAttr(costReportAddress, "group_by.0.key", key)},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}

func TestCostReportRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	with := func(extra string) string { return servicesReport(api, "  "+extra+"\n") }
	series := func(body string) string { return with("series = [{ letter = \"B\", " + body + " }]") }
	unitCost := func(body string) string {
		return with("unit_cost = { business_metric_id = \"" + costReportMetric + "\", " + body + " }")
	}
	refusedAtPlan(t, api, map[string]refusedConfig{
		"an empty name":                  {costReportConfig(api, "  name = \"\"\n"), "must be 1 to 200 characters"},
		"a blank filter":                 {with(`filter = " "`), "must name at least one clause"},
		"a range in another case":        {with(`date_range = "LastMonth"`), "value must be one of"},
		"a custom window without days":   {with(`date_range = "custom"`), `date_range = "custom" needs both start_date and end_date`},
		"days beside a named window":     {with("date_range = \"lastMonth\"\n  start_date = \"2026-01-01\""), `start_date belongs to date_range = "custom"`},
		"days without a window":          {with(`end_date = "2026-01-01"`), `end_date belongs to date_range = "custom"`},
		"an unknown granularity":         {with(`granularity = "year"`), "value must be one of"},
		"an hourly forecast":             {with("granularity = \"hour\"\n  forecast = {}"), "An hourly report has no forecast"},
		"an unknown chart":               {with(`chart = { type = "donut" }`), "value must be one of"},
		"an unknown axis":                {with(`chart = { axis = "time" }`), "value must be one of"},
		"a waterfall of one window":      {with(`chart = { type = "waterfall" }`), "A waterfall draws the change from an earlier window"},
		"an unknown cost basis":          {with(`cost_basis = "net"`), "value must be one of"},
		"an unknown shared cost display": {with(`shared_cost_display = "hidden"`), "value must be one of"},
		"an unknown measure":             {with(`measure = "hours"`), "value must be one of"},
		"no comparison by its mode":      {with(`comparison = { mode = "none" }`), "value must be one of"},
		"one comparison day":             {with(`comparison = { mode = "custom", start_date = "2026-01-01" }`), `mode = "custom" needs both start_date and end_date`},
		"days beside another comparison": {with(`comparison = { mode = "previousPeriod", start_date = "2026-01-01", end_date = "2026-01-31" }`), `start_date belongs to mode = "custom"`},
		"a comparison without its mode":  {with(`comparison = {}`), `"mode" is required`},
		"a dimension twice":              {with(`group_by = [{ dimension = "region" }, { dimension = "region" }]`), "cost is grouped by each dimension and key once"},
		"a tag without its key":          {with(`group_by = [{ dimension = "tag" }]`), "needs the key it groups on"},
		"a virtual tag by its key":       {with(`group_by = [{ dimension = "virtualTag", key = "team" }]`), "names the virtual tag's id"},
		"a lookup without a column":      {with(`group_by = [{ dimension = "lookupColumn", key = "alk_` + madeUpIDBody + `" }]`), "names a lookup table's id and one of its columns"},
		"count_of beside a cost":         {with(`count_of = { dimension = "region" }`), "needs measure = \"count\""},
		"a count of segments":            {with("measure = \"count\"\n  count_of = { dimension = \"segment\" }"), "a report does not count segments"},
		"a count of resources by name":   {with("measure = \"count\"\n  count_of = { dimension = \"resourceId\" }"), "leave count_of out to count resources"},
		"no series":                      {with(`series = []`), "at least 1"},
		"a series named A":               {with(`series = [{ letter = "A", type = "cost" }]`), "value must be one of"},
		"a letter twice":                 {with(`series = [{ letter = "B", type = "cost" }, { letter = "B", type = "cost" }]`), "each series has a letter of its own"},
		"a metric series without one":    {series(`type = "businessMetric"`), "a businessMetric series names its business metric"},
		"a budget series without one":    {series(`type = "budget"`), "a budget series names its budget"},
		"a filter of a metric series":    {series(`type = "businessMetric", business_metric_id = "` + costReportMetric + `", filter = "x"`), "a businessMetric series has no filter"},
		"a cost basis of a budget":       {series(`type = "budget", budget_id = "bud_0000000000000000000001", cost_basis = "list"`), "a budget series has no cost_basis"},
		"a shift past twelve":            {series(`type = "cost", shift_bins = 13`), "between 0 and 12"},
		"a formula beside a unit cost":   {with("formula = \"A\"\n  unit_cost = { business_metric_id = \"" + costReportMetric + "\" }"), "a formula or a unit cost, not both"},
		"a blank formula":                {with(`formula = " "`), "blank"},
		"a unit cost without a metric":   {with(`unit_cost = { scale = 100 }`), `"business_metric_id" is required`},
		"an unknown method":              {unitCost(`method = "ratio"`), "value must be one of"},
		"a scale of ten":                 {unitCost(`scale = 10`), "value must be one of"},
		"a bound that is no decimal":     {unitCost(`target_min = "1e3"`), "must be a decimal"},
		"a name past a hundred":          {unitCost(`name = "` + strings.Repeat("x", 101) + `"`), "must be 1 to 100 characters"},
		"a label column twice":           {unitCost(`label_filter = [{ key = "region", values = ["eu"] }, { key = "Region", values = ["us"] }]`), "repeats the label column"},
		"a label filter without values":  {unitCost(`label_filter = [{ key = "region", values = [] }]`), "at least 1"},
		"a blank label column":           {unitCost(`label_filter = [{ key = " ", values = ["eu"] }]`), "a label column is named in 1 to 100 characters"},
		"a label column too long":        {unitCost(`label_filter = [{ key = "` + strings.Repeat("k", 101) + `", values = ["eu"] }]`), "a label column is named in 1 to 100 characters"},
		"a blank label":                  {unitCost(`label_filter = [{ key = "region", values = ["eu", " "] }]`), `a label is 1 to 100 characters, not " "`},
		"a label too long":               {unitCost(`label_filter = [{ key = "region", values = ["` + strings.Repeat("v", 101) + `"] }]`), "a label is 1 to 100 characters"},
		"more labels than a condition":   {unitCost(`label_filter = [{ key = "region", values = [for i in range(101) : "eu-${i}"] }]`), "a condition counts at most 100 labels"},
		"a label twice":                  {unitCost(`label_filter = [{ key = "region", values = ["eu", " eu"] }]`), `lists the label "eu" twice`},
		"a series' label twice":          {series(`type = "businessMetric", business_metric_id = "` + costReportMetric + `", label_filter = [{ key = "region", values = ["eu", " eu"] }]`), `lists the label "eu" twice`},
		"a blank name":                   {unitCost(`name = " "`), "is blank"},
		"no calculation":                 {with(`calculations = []`), "at least 1"},
		"a calculation of a metric":      {with(`calculations = [{ calculation_id = "` + costReportMetric + `" }]`), "clc_"},
	})
}

// The configured label filter is kept only while it is the stored one trimmed: another column, another
// set of labels or another condition is a change made in the console, planned back.
func TestCostReportLabelFilterChangedInTheConsoleIsPlannedBack(t *testing.T) {
	t.Parallel()
	condition := func(key string, values ...any) map[string]any { return map[string]any{"key": key, "values": values} }
	for name, stored := range map[string][]any{
		"another label column":  {condition("plan", "eu", "us")},
		"another label":         {condition("region", "eu", "apac")},
		"one label fewer":       {condition("region", "eu")},
		"another condition too": {condition("region", "eu", "us"), condition("plan", "pro")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			costReportFake(api)
			config := servicesReport(api, costReportFullUnitCost)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: config},
					{
						PreConfig: func() {
							api.Update(costReportPath, costReportOnlyID(t, api), func(obj map[string]any) {
								obj["settings"].(map[string]any)["unitCost"].(map[string]any)["labelFilter"] = stored
							})
						},
						Config:           config,
						ConfigPlanChecks: updatesInPlace(costReportAddress),
						Check: func(*terraform.State) error {
							report, _ := api.Get(costReportPath, costReportOnlyID(t, api))
							held, _ := report["settings"].(map[string]any)["unitCost"].(map[string]any)["labelFilter"].([]any)
							// The labels are a set, sent in no order the configuration chose.
							eu, us := fmt.Sprint([]any{condition("region", "eu", "us")}), fmt.Sprint([]any{condition("region", "us", "eu")})
							if got := fmt.Sprint(held); got != eu && got != us {
								return fmt.Errorf("label filter = %s, want %s back", got, eu)
							}
							return nil
						},
					},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}
