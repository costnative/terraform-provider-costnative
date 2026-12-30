package resources_test

import (
	"context"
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
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testDashboard = versionedDashboard
	testReport    = "crp_0000000000000000000001"
	otherReport   = "crp_0000000000000000000002"
	widgetAddress = "costnative_dashboard_widget.w"
)

func widgetsOf(dashboard string) string { return "/v1/dashboards/" + dashboard + "/widgets" }

// widgetOptionMembers is what each block of a report widget's options holds, in the API's names.
var widgetOptionMembers = map[string][]string{
	"kpi": {"figure", "calculationId"},
	"table": {"view", "sort", "sortDirection", "limit", "decimals", "hideEmptyRows", "showPreviousCost", "showChange",
		"showChangePercent"},
	"chart":   {"showLegend", "limit"},
	"changes": {"groupBy", "limit", "minAmount", "minPercent", "direction", "layout"},
	"range":   {"dateRange", "startDate", "endDate", "granularity", "comparisonMode"},
}

// widgetKinds are the four things a widget shows, each in a member of its name.
var widgetKinds = []string{"costReport", "budget", "savingsView", "text"}

// storedWidget is a widget of testWorkspace as the API answers it: the member of its type, null for the others.
func storedWidget(title any, kind string, shown map[string]any) map[string]any {
	widget := map[string]any{
		"workspaceId": testWorkspace, "dashboardId": testDashboard, "type": kind, "unavailableReason": nil, "title": title,
		"position": gridPosition(0, 0, 6, 4),
	}
	for _, other := range widgetKinds {
		widget[other] = nil
	}
	if shown != nil {
		widget[kind] = shown
	}
	return widget
}

// widgetFake serves the widgets of testDashboard, which is in testWorkspace. Like the API, it reads what a widget
// shows from the member of its type, answers every option of a report's widget, null where it sets none,
// draws a budget made without a display as a KPI, writes a decimal at eight places, keeps the days of a
// custom window alone, and does not make a block of an update that sets nothing in it. A stored widget that
// is notShared keeps its title and what it shows, and is answered without them.
func widgetFake(api *fakeapi.Server) {
	refusal := func(detail string) *fakeapi.Response {
		refused := fakeapi.Problem(http.StatusBadRequest, "validation_failed", detail)
		return &refused
	}
	sentKinds := func(body map[string]any) []string {
		var sent []string
		for _, kind := range widgetKinds {
			if body[kind] != nil {
				sent = append(sent, kind)
			}
		}
		return sent
	}
	api.Collection(widgetsOf(testDashboard), fakeapi.Collection{
		IDPrefix:  "wdg_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			kind := sentKinds(body)[0]
			shown, _ := body[kind].(map[string]any)
			shown = maps.Clone(shown)
			switch kind {
			case "costReport":
				shown["options"] = storedWidgetOptions(shown["options"], nil, true)
			case "budget":
				if shown["display"] == nil {
					shown["display"] = "kpi"
				}
			}
			widget := storedWidget(body["title"], kind, shown)
			widget["position"] = body["position"]
			return widget
		},
		View: func(obj map[string]any) any {
			if obj["unavailableReason"] != string(costnative.WidgetUnavailableReasonNotShared) {
				return obj
			}
			kind, _ := obj["type"].(string)
			hidden := maps.Clone(obj)
			hidden["title"], hidden[kind] = nil, nil
			return hidden
		},
		Refuse: func(obj, body map[string]any) *fakeapi.Response {
			for _, kind := range sentKinds(body) {
				if kind != obj["type"] {
					return refusal(fmt.Sprintf("Not a %v widget's field", obj["type"]))
				}
				sent, _ := body[kind].(map[string]any)
				if _, named := sent[kind+"Id"]; named {
					return refusal("A widget keeps what it shows")
				}
			}
			return nil
		},
		Apply: func(obj, body map[string]any) {
			for _, field := range []string{"title", "position"} {
				if value, sent := body[field]; sent {
					obj[field] = value
				}
			}
			kind, _ := obj["type"].(string)
			sent, _ := body[kind].(map[string]any)
			before, _ := obj[kind].(map[string]any)
			shown := maps.Clone(before)
			fakeapi.Merge(shown, sent)
			if kind == "costReport" {
				shown["options"] = storedWidgetOptions(shown["options"], before["options"], false)
			}
			obj[kind] = shown
		},
	})
}

// storedWidgetOptions is the options a write leaves on a widget that had the ones before.
func storedWidgetOptions(sent, before any, created bool) map[string]any {
	options, _ := sent.(map[string]any)
	had, _ := before.(map[string]any)
	stored := map[string]any{"palette": options["palette"], "useDashboardGrouping": options["useDashboardGrouping"]}
	for block, members := range widgetOptionMembers {
		stored[block] = nil
		set, ok := options[block].(map[string]any)
		if !ok {
			continue
		}
		held, empty := map[string]any{}, true
		for _, member := range members {
			held[member] = set[member]
			empty = empty && set[member] == nil
		}
		if empty && !created && had[block] == nil {
			continue
		}
		switch block {
		case "changes":
			if held["minAmount"] != nil {
				held["minAmount"] = eightDecimals(held["minAmount"])
			}
		case "range":
			if held["dateRange"] != "custom" {
				held["startDate"], held["endDate"] = nil, nil
			}
		}
		stored[block] = held
	}
	return stored
}

func widgetConfig(api *fakeapi.Server, body string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_dashboard_widget" "w" {
  dashboard_id = %q
%s}
`, testDashboard, body)
}

// widgetOf is the body of a widget with the title that shows what block says.
func widgetOf(title, block string) string {
	return fmt.Sprintf("  title    = %q\n  position = { x = 0, y = 0, width = 6, height = 4 }\n  %s\n", title, block)
}

// reportWidget is the body of a widget showing the report, with extra inside its cost_report block.
func reportWidget(report, title, extra string) string {
	return widgetOf(title, fmt.Sprintf("cost_report = {\n    cost_report_id = %q\n%s  }", report, extra))
}

func budgetWidget(budget, title, extra string) string {
	return widgetOf(title, fmt.Sprintf("budget = {\n    budget_id = %q\n%s  }", budget, extra))
}

func savingsWidget(view, title, extra string) string {
	return widgetOf(title, fmt.Sprintf("savings_view = {\n    savings_view_id = %q\n%s  }", view, extra))
}

func notesWidget(content string) string {
	return widgetOf("Notes", fmt.Sprintf("text = { content = %q }", content))
}

func widgetOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	return onlyID(t, api, widgetsOf(testDashboard))
}

func noWidgetsLeft(api *fakeapi.Server) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if ids := api.IDs(widgetsOf(testDashboard)); len(ids) != 0 {
			return fmt.Errorf("widgets left after destroy: %v", ids)
		}
		return nil
	}
}

// widgetCreated checks the body of the last create beside the title and the position, which every
// widget has.
func widgetCreated(api *fakeapi.Server, title string, want map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		whole := map[string]any{"title": title, "position": gridPosition(0, 0, 6, 4)}
		maps.Copy(whole, want)
		create := api.LastRequest(http.MethodPost, widgetsOf(testDashboard))
		if !reflect.DeepEqual(create.Body, whole) {
			return fmt.Errorf("create sent %s, want %v", create.Raw, whole)
		}
		return nil
	}
}

// widgetUpdated checks the whole body of the last update.
func widgetUpdated(t *testing.T, api *fakeapi.Server, want map[string]any) resource.TestCheckFunc {
	return lastUpdate(t, api, widgetsOf(testDashboard), want)
}

// optionsUpdated checks that the last update sent these options and nothing else.
func optionsUpdated(t *testing.T, api *fakeapi.Server, want map[string]any) resource.TestCheckFunc {
	return widgetUpdated(t, api, map[string]any{"costReport": map[string]any{"options": want}})
}

// reportCreated is the create body of a widget showing testReport with the display and the options.
func reportCreated(display string, options map[string]any) map[string]any {
	report := map[string]any{"costReportId": testReport, "display": display}
	if options != nil {
		report["options"] = options
	}
	return map[string]any{"costReport": report}
}

func gridPosition(x, y, w, h float64) map[string]any {
	return map[string]any{"x": x, "y": y, "width": w, "height": h}
}

// withNulls is a block as an update sends it: every member, null where it is not among those set.
func withNulls(block string, set map[string]any) map[string]any {
	whole := map[string]any{}
	for _, member := range widgetOptionMembers[block] {
		whole[member] = nil
	}
	maps.Copy(whole, set)
	return whole
}

func replacesWidget() resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(widgetAddress, plancheck.ResourceActionDestroyBeforeCreate),
	}}
}

func TestDashboardWidgetReportLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	var firstID string
	moved := func(report string) string {
		return fmt.Sprintf(`  title       = "Spend by service"
  position    = { x = 6, y = 0, width = 6, height = 4 }
  cost_report = { cost_report_id = %q, display = "table" }
`, report)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			{
				Config: widgetConfig(api, reportWidget(testReport, "Spend", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(widgetAddress, "id", regexp.MustCompile(`^wdg_.{22}$`)),
					resource.TestCheckResourceAttr(widgetAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.cost_report_id", testReport),
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.display", "chart"),
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.use_dashboard_grouping", "false"),
					resource.TestCheckNoResourceAttr(widgetAddress, "text.content"),
					resource.TestCheckResourceAttr(widgetAddress, "position.width", "6"),
					widgetCreated(api, "Spend", reportCreated("chart", nil)),
					func(*terraform.State) error {
						firstID = widgetOnlyID(t, api)
						return nil
					},
				),
			},
			{
				Config:           widgetConfig(api, moved(testReport)),
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.display", "table"),
					resource.TestCheckResourceAttr(widgetAddress, "position.x", "6"),
					widgetUpdated(t, api, map[string]any{
						"title": "Spend by service", "costReport": map[string]any{"display": "table"}, "position": gridPosition(6, 0, 6, 4),
					}),
				),
			},
			{
				ResourceName:      widgetAddress,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: widgetImportIDOf(t, api),
			},
			{
				// A different report is a new widget: the API cannot change a widget's report.
				Config:           widgetConfig(api, moved(otherReport)),
				ConfigPlanChecks: replacesWidget(),
				Check: func(*terraform.State) error {
					if id := widgetOnlyID(t, api); id == firstID {
						return fmt.Errorf("widget %s was updated in place, want replaced", id)
					}
					create := api.LastRequest(http.MethodPost, widgetsOf(testDashboard))
					report, _ := create.Body["costReport"].(map[string]any)
					if report["costReportId"] != otherReport || report["display"] != "table" {
						return fmt.Errorf("create body = %s", create.Raw)
					}
					return nil
				},
			},
		},
	})
}

func widgetImportIDOf(t *testing.T, api *fakeapi.Server) resource.ImportStateIdFunc {
	return func(*terraform.State) (string, error) { return testDashboard + ":" + widgetOnlyID(t, api), nil }
}

func TestDashboardWidgetTextLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			{
				Config: widgetConfig(api, notesWidget("Spend is *up* this month")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "text.content", "Spend is *up* this month"),
					resource.TestCheckNoResourceAttr(widgetAddress, "cost_report.cost_report_id"),
					widgetCreated(api, "Notes", map[string]any{"text": map[string]any{"content": "Spend is *up* this month"}}),
				),
			},
			{
				Config:           widgetConfig(api, notesWidget("Spend is flat")),
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check:            widgetUpdated(t, api, map[string]any{"text": map[string]any{"content": "Spend is flat"}}),
			},
		},
	})
}

// An umlaut is one character to the API and two bytes of UTF-8, so a title and a text at their limits
// apply whatever letters they are written in.
func TestDashboardWidgetTitleAndTextCountCharacters(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	title, content := strings.Repeat("ü", 200), strings.Repeat("ü", 10000)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{{
			Config: widgetConfig(api, widgetOf(title, fmt.Sprintf("text = { content = %q }", content))),
			Check:  widgetCreated(api, title, map[string]any{"text": map[string]any{"content": content}}),
		}},
	})
}

func TestDashboardWidgetBudgetLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const table = "    display = \"table\"\n"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			{
				Config: widgetConfig(api, budgetWidget("bud_cloud", "Cloud budget", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "budget.budget_id", "bud_cloud"),
					resource.TestCheckResourceAttr(widgetAddress, "budget.display", "kpi"),
					resource.TestCheckNoResourceAttr(widgetAddress, "cost_report.cost_report_id"),
					widgetCreated(api, "Cloud budget", map[string]any{"budget": map[string]any{"budgetId": "bud_cloud", "display": "kpi"}}),
				),
			},
			{
				Config:           widgetConfig(api, budgetWidget("bud_cloud", "Cloud this month", "")),
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check:            widgetUpdated(t, api, map[string]any{"title": "Cloud this month"}),
			},
			{
				Config:           widgetConfig(api, budgetWidget("bud_cloud", "Cloud this month", table)),
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "budget.display", "table"),
					widgetUpdated(t, api, map[string]any{"budget": map[string]any{"display": "table"}}),
				),
			},
			{
				Config: widgetConfig(api, budgetWidget("bud_cloud", "Cloud this month", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "budget.display", "kpi"),
					widgetUpdated(t, api, map[string]any{"budget": map[string]any{"display": "kpi"}}),
				),
			},
			{
				// Another budget is another widget, and one made as a table is a table from its create.
				Config:           widgetConfig(api, budgetWidget("bud_other", "Cloud this month", table)),
				ConfigPlanChecks: replacesWidget(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "budget.budget_id", "bud_other"),
					widgetCreated(api, "Cloud this month", map[string]any{"budget": map[string]any{"budgetId": "bud_other", "display": "table"}}),
				),
			},
		},
	})
}

// A budget widget made without a display, as in the app, is answered as the KPI it draws.
func TestDashboardWidgetBudgetMadeWithoutADisplayPlansNothing(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const id = "wdg_0000000000000000000009"
	api.Put(widgetsOf(testDashboard), id,
		storedWidget("Cloud budget", "budget", map[string]any{"budgetId": "bud_cloud", "display": "kpi"}))
	testImport(t, imported{
		address: widgetAddress, id: testDashboard + ":" + id, config: widgetConfig(api, budgetWidget("bud_cloud", "Cloud budget", "")),
	})
}

// A widget whose report is not shared with the token is answered without its title and without the
// report, which must not fail the read.
func TestDashboardWidgetOfAReportNotSharedIsRead(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const id = "wdg_0000000000000000000009"
	hidden := storedWidget(nil, "costReport", nil)
	hidden["unavailableReason"] = "notShared"
	api.Put(widgetsOf(testDashboard), id, hidden)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			ResourceName: widgetAddress, Config: widgetConfig(api, reportWidget(testReport, "Spend", "")),
			ImportState: true, ImportStateId: testDashboard + ":" + id,
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				if len(states) != 1 {
					return fmt.Errorf("imported %d widgets, want one", len(states))
				}
				for _, name := range []string{"title", "cost_report.cost_report_id", "cost_report.palette"} {
					if got, ok := states[0].Attributes[name]; ok && got != "" {
						return fmt.Errorf("imported %s = %q, want none", name, got)
					}
				}
				return nil
			},
		}},
	})
}

// setUnavailable makes the API answer the one widget with the reason, nil for none.
func setUnavailable(t *testing.T, api *fakeapi.Server, reason any) {
	t.Helper()
	api.Update(widgetsOf(testDashboard), widgetOnlyID(t, api), func(obj map[string]any) { obj["unavailableReason"] = reason })
}

// hiddenWidgets are the widgets the API answers as notShared: one of a report restricted to other members, and
// one of a savings view under a token that may not view savings.
func hiddenWidgets() map[string]hiddenWidget {
	const options = `    display = "table"
    palette = "vivid"
    table   = { limit = 5 }
    changes = { min_amount = "10.5" }
`
	return map[string]hiddenWidget{
		"cost report": {
			kind: "costReport", id: "cost_report.cost_report_id", shown: testReport, me: without(),
			block:   fmt.Sprintf("cost_report = {\n    cost_report_id = %q\n%s  }", testReport, options),
			another: fmt.Sprintf("cost_report = {\n    cost_report_id = %q\n%s  }", otherReport, options),
			drawn:   fmt.Sprintf("cost_report = {\n    cost_report_id = %q\n%s  }", testReport, strings.Replace(options, `"table"`, `"kpi"`, 1)),
		},
		"savings view": {
			kind: "savingsView", id: "savings_view.savings_view_id", shown: "svw_team",
			me:      without(costnative.APITokenCapabilityViewSavingsFindings),
			block:   `savings_view = { savings_view_id = "svw_team" }`,
			another: `savings_view = { savings_view_id = "svw_other" }`,
			drawn:   `savings_view = { savings_view_id = "svw_team", display = "kpi" }`,
		},
	}
}

// hiddenWidget is a widget by its block, the block naming another object, and the block drawn as a KPI. id is
// the attribute that names what it shows, and me the token it is hidden from.
type hiddenWidget struct {
	kind, id, shown       string
	block, another, drawn string
	me                    costnative.Me
}

// The API answers a widget whose report was restricted after Terraform made it with neither its title nor the
// report. Read as a change, that plans a replacement, which deletes the widget for everyone and cannot make it
// again.
func TestDashboardWidgetNoLongerSharedIsKept(t *testing.T) {
	t.Parallel()
	for name, w := range hiddenWidgets() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			widgetFake(api)
			config := widgetConfig(api, widgetOf("Spend", w.block))
			moved := func(title, block string) string {
				return widgetConfig(api, fmt.Sprintf("  title    = %q\n  position = { x = 6, y = 0, width = 6, height = 4 }\n  %s\n", title, block))
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				CheckDestroy:             noWidgetsLeft(api),
				Steps: []resource.TestStep{
					{Config: config},
					{
						PreConfig: func() {
							api.Me(w.me)
							setUnavailable(t, api, "notShared")
						},
						Config: config, PlanOnly: true,
					},
					{
						Config: moved("Spend", w.block), ConfigPlanChecks: updatesInPlace(widgetAddress),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(widgetAddress, "title", "Spend"),
							resource.TestCheckResourceAttr(widgetAddress, w.id, w.shown),
							resource.TestCheckResourceAttr(widgetAddress, "position.x", "6"),
							widgetUpdated(t, api, map[string]any{"position": gridPosition(6, 0, 6, 4)}),
						),
					},
					{
						Config: moved("Total", w.drawn), ConfigPlanChecks: updatesInPlace(widgetAddress),
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(widgetAddress, "title", "Total"),
							widgetUpdated(t, api, map[string]any{"title": "Total", w.kind: map[string]any{"display": "kpi"}}),
							func(*terraform.State) error { return deletes(api, widgetsOf(testDashboard), 0) },
						),
					},
					{
						// Shared again, it reads what the API holds by then.
						PreConfig: func() {
							api.Me(without())
							api.Update(widgetsOf(testDashboard), widgetOnlyID(t, api), func(obj map[string]any) {
								obj["unavailableReason"], obj["title"] = nil, "Renamed in the console"
							})
						},
						RefreshState: true, ExpectNonEmptyPlan: true,
						Check: resource.ComposeAggregateTestCheckFunc(
							resource.TestCheckResourceAttr(widgetAddress, "title", "Renamed in the console"),
							resource.TestCheckResourceAttr(widgetAddress, w.id, w.shown),
						),
					},
				},
			})
		})
	}
}

// Keeping a hidden widget hides neither a configuration that names another object nor the deletion of the one shown.
func TestDashboardWidgetNoLongerSharedIsReplacedForAnotherOrADeletedObject(t *testing.T) {
	t.Parallel()
	for name, w := range hiddenWidgets() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			widgetFake(api)
			config, another := widgetConfig(api, widgetOf("Spend", w.block)), widgetConfig(api, widgetOf("Spend", w.another))
			hide := func() { setUnavailable(t, api, "notShared") }
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				CheckDestroy:             noWidgetsLeft(api),
				Steps: []resource.TestStep{
					{Config: config},
					{PreConfig: hide, Config: config, PlanOnly: true},
					{Config: another, ConfigPlanChecks: replacesWidget()},
					{PreConfig: hide, Config: another, PlanOnly: true},
					{
						PreConfig: func() {
							api.Update(widgetsOf(testDashboard), widgetOnlyID(t, api), func(obj map[string]any) {
								shown, _ := obj[w.kind].(map[string]any)
								shown = maps.Clone(shown)
								shown[w.kind+"Id"] = nil
								obj["unavailableReason"], obj[w.kind] = "deleted", shown
							})
						},
						Config: another, ConfigPlanChecks: replacesWidget(),
					},
				},
			})
		})
	}
}

// The refresh that keeps a hidden widget names what is hidden, and one of a widget the token reads says nothing.
func TestDashboardWidgetNoLongerSharedIsWarnedOf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const id = "wdg_0000000000000000000009"
	all := workspaceScopedResources(t)
	stored := all[slices.IndexFunc(all, func(r storedResource) bool { return r.name == "costnative_dashboard_widget" })]
	for name, w := range hiddenWidgets() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			widgetFake(api)
			api.Put(widgetsOf(testDashboard), id, storedWidget("Spend", w.kind, map[string]any{w.kind + "Id": w.shown, "display": "table"}))
			client, err := costnative.New("cf_org_test", costnative.WithBaseURL(api.URL), costnative.WithMaxRetries(0))
			if err != nil {
				t.Fatal(err)
			}
			widget := stored
			widget.state.Raw = tftypes.NewValue(stored.state.Raw.Type(), nil)
			block, attribute, _ := strings.Cut(w.id, ".")
			for _, held := range []struct {
				at    path.Path
				value string
			}{
				{path.Root("id"), id}, {path.Root("dashboard_id"), testDashboard}, {path.Root("workspace_id"), testWorkspace},
				{path.Root("title"), "Spend"}, {path.Root(block).AtName(attribute), w.shown},
			} {
				if diags := widget.state.SetAttribute(ctx, held.at, held.value); diags.HasError() {
					t.Fatal(diags)
				}
			}
			if _, diags := widget.read(t, client, w.me); len(diags) != 0 {
				t.Errorf("the refresh of a widget the token reads said %v, want nothing", diags)
			}
			setUnavailable(t, api, "notShared")
			if _, diags := widget.read(t, client, w.me); diags.HasError() || !says(diags, diag.SeverityWarning, w.shown) {
				t.Errorf("the refresh said %v, want a warning naming %s", diags, w.shown)
			}
		})
	}
}

func TestDashboardWidgetSavingsViewLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const kpi = "    display = \"kpi\"\n"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			{
				Config: widgetConfig(api, savingsWidget("svw_team", "Team savings", "")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "savings_view.savings_view_id", "svw_team"),
					resource.TestCheckResourceAttr(widgetAddress, "savings_view.display", "table"),
					resource.TestCheckNoResourceAttr(widgetAddress, "budget.budget_id"),
					widgetCreated(api, "Team savings", map[string]any{"savingsView": map[string]any{"savingsViewId": "svw_team", "display": "table"}}),
				),
			},
			{
				Config:           widgetConfig(api, savingsWidget("svw_team", "Team total", kpi)),
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "savings_view.display", "kpi"),
					widgetUpdated(t, api, map[string]any{"title": "Team total", "savingsView": map[string]any{"display": "kpi"}}),
				),
			},
			{
				// Another view is another widget.
				Config:           widgetConfig(api, savingsWidget("svw_other", "Team total", kpi)),
				ConfigPlanChecks: replacesWidget(),
				Check:            resource.TestCheckResourceAttr(widgetAddress, "savings_view.savings_view_id", "svw_other"),
			},
		},
	})
}

// What kind of thing a widget shows cannot change, so another block is another widget, whichever two
// kinds it goes between.
func TestDashboardWidgetOfAnotherKindIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	step := func(body, kind string, replaced bool) resource.TestStep {
		s := resource.TestStep{
			Config: widgetConfig(api, body),
			Check: func(*terraform.State) error {
				widget, _ := api.Get(widgetsOf(testDashboard), widgetOnlyID(t, api))
				if widget["type"] != kind {
					return fmt.Errorf("the API holds a %v widget, want %s", widget["type"], kind)
				}
				return nil
			},
		}
		if replaced {
			s.ConfigPlanChecks = replacesWidget()
		}
		return s
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			step(notesWidget("Spend is flat"), "text", false),
			step(reportWidget(testReport, "Notes", ""), "costReport", true),
			step(budgetWidget("bud_cloud", "Notes", ""), "budget", true),
			step(savingsWidget("svw_team", "Notes", ""), "savingsView", true),
			step(notesWidget("Spend is flat"), "text", true),
			step(budgetWidget("bud_cloud", "Notes", ""), "budget", true),
			step(reportWidget(testReport, "Notes", ""), "costReport", true),
			step(savingsWidget("svw_team", "Notes", ""), "savingsView", true),
		},
	})
}

func TestDashboardWidgetRefusesWhatTheAPIWould(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const (
		oneOf    = "value must be one of"
		only     = "one (and only one) of"
		text     = `text = { content = "x" }`
		budget   = `budget = { budget_id = "bud_1" }`
		savings  = `savings_view = { savings_view_id = "svw_1" }`
		position = "  title = \"W\"\n  position = { x = 0, y = 0, width = 1, height = 1 }\n"
	)
	report := fmt.Sprintf("cost_report = { cost_report_id = %q }", testReport)
	refusals := map[string]refusedConfig{}
	add := func(name, body, want string) { refusals[name] = refusedConfig{widgetConfig(api, body), want} }

	add("nothing to show", position, only)
	for name, two := range map[string][2]string{
		"a report and a budget": {report, budget}, "a report and savings": {report, savings}, "a report and text": {report, text},
		"a budget and savings": {budget, savings}, "a budget and text": {budget, text}, "savings and text": {savings, text},
	} {
		add(name, position+"  "+two[0]+"\n  "+two[1]+"\n", only)
	}
	for name, c := range map[string]struct{ block, want string }{
		"a report without its ID":      {`cost_report = {}`, "cost_report_id"},
		"a budget without its ID":      {`budget = {}`, "budget_id"},
		"savings without a view":       {`savings_view = {}`, "savings_view_id"},
		"text without content":         {`text = {}`, "content"},
		"text with nothing in it":      {`text = { content = "" }`, "must be 1 to 10000 characters"},
		"text of too many characters":  {fmt.Sprintf("text = { content = %q }", strings.Repeat("ü", 10001)), "must be 1 to 10000 characters"},
		"a budget as a chart":          {`budget = { budget_id = "bud_1", display = "chart" }`, oneOf},
		"a budget as its changes":      {`budget = { budget_id = "bud_1", display = "changes" }`, oneOf},
		"savings as a chart":           {`savings_view = { savings_view_id = "svw_1", display = "chart" }`, oneOf},
		"savings as its changes":       {`savings_view = { savings_view_id = "svw_1", display = "changes" }`, oneOf},
		"a budget's ID for a view's":   {`savings_view = { savings_view_id = "bud_1" }`, "svw_"},
		"a view's ID for a budget's":   {`budget = { budget_id = "svw_1" }`, "bud_"},
		"a budget's ID for a report's": {`cost_report = { cost_report_id = "bud_1" }`, "crp_"},
	} {
		add(name, position+"  "+c.block+"\n", c.want)
	}
	for name, c := range map[string]struct{ extra, want string }{
		"an unknown display":                {`display = "pie"`, oneOf},
		"a display in another case":         {`display = "Table"`, oneOf},
		"an unknown palette":                {`palette = "neon"`, oneOf},
		"an unknown figure":                 {`kpi = { figure = "median" }`, oneOf},
		"a KPI without a figure":            {`kpi = {}`, "figure"},
		"a calculation figure without one":  {`kpi = { figure = "calculation" }`, "Missing calculation_id"},
		"a calculation beside a figure":     {`kpi = { figure = "total", calculation_id = "clc_1" }`, "Unexpected calculation_id"},
		"an unknown table view":             {`table = { view = "pivot" }`, oneOf},
		"no rows of a table":                {`table = { limit = 0 }`, "must be between 1 and 100"},
		"too many rows of a table":          {`table = { limit = 101 }`, "must be between 1 and 100"},
		"too many decimals":                 {`table = { decimals = 5 }`, "must be between 0 and 4"},
		"no groups of a chart":              {`chart = { limit = 0 }`, "must be between 1 and 8"},
		"too many groups of a chart":        {`chart = { limit = 9 }`, "must be between 1 and 8"},
		"an unknown bin":                    {`range = { granularity = "fortnight" }`, oneOf},
		"a custom range without days":       {`range = { date_range = "custom" }`, `date_range = "custom" needs both start_date and end_date`},
		"days beside a named range":         {`range = { date_range = "lastMonth", start_date = "2026-01-01" }`, `start_date belongs to date_range = "custom"`},
		"days without a range":              {`range = { end_date = "2026-01-31" }`, `end_date belongs to date_range = "custom"`},
		"an unknown comparison mode":        {`range = { comparison_mode = "none" }`, "value must be one of"},
		"too few changes":                   {`changes = { limit = 4 }`, "must be between 5 and 20"},
		"too many changes":                  {`changes = { limit = 21 }`, "must be between 5 and 20"},
		"changes by no level":               {`changes = { group_by = [] }`, "must contain at least 1"},
		"changes by an unknown level":       {`changes = { group_by = [{ dimension = "colour" }] }`, oneOf},
		"changes by a tag without its key":  {`changes = { group_by = [{ dimension = "tag" }] }`, "key"},
		"changes of a negative amount":      {`changes = { min_amount = "-1" }`, "non-negative decimal"},
		"changes of a negative percentage":  {`changes = { min_percent = -1 }`, "must be at least 0"},
		"changes in an unknown arrangement": {`changes = { layout = "grid" }`, oneOf},
	} {
		add(name, position+fmt.Sprintf("  cost_report = {\n    cost_report_id = %q\n    %s\n  }\n", testReport, c.extra), c.want)
	}
	add("no width", "  title = \"W\"\n  position = { x = 0, y = 0, width = 0, height = 1 }\n  "+text+"\n", "must be between 1 and 12")
	add("no height", "  title = \"W\"\n  position = { x = 0, y = 0, width = 1, height = 0 }\n  "+text+"\n", "must be at least 1")
	add("a column left of the grid", "  title = \"W\"\n  position = { x = -1, y = 0, width = 1, height = 1 }\n  "+text+"\n", "must be between 0 and 11")
	add("a row above the grid", "  title = \"W\"\n  position = { x = 0, y = -1, width = 1, height = 1 }\n  "+text+"\n", "must be at least 0")
	add("a widget past the grid", "  title = \"W\"\n  position = { x = 8, y = 0, width = 6, height = 1 }\n  "+text+"\n", "ends past the dashboard's 12 columns")
	add("no title", "  title = \"\"\n  position = { x = 0, y = 0, width = 1, height = 1 }\n  "+text+"\n", "must be 1 to 200 characters")
	add("a title of too many characters", widgetOf(strings.Repeat("ü", 201), text), "must be 1 to 200 characters")
	refusedAtPlan(t, api, refusals)
}

func TestDashboardWidgetIsImportedThroughItsDashboard(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const id = "wdg_0000000000000000000009"
	api.Put(widgetsOf(testDashboard), id, storedWidget("Movers", "costReport", map[string]any{
		"costReportId": testReport, "display": "changes",
		"options": storedWidgetOptions(map[string]any{
			"palette": "vivid", "useDashboardGrouping": true,
			"kpi":     map[string]any{"figure": "calculation", "calculationId": "clc_1"},
			"chart":   map[string]any{"limit": 3},
			"changes": map[string]any{"minAmount": "12.5", "minPercent": 2.5},
			"range":   map[string]any{"dateRange": "lastMonth", "comparisonMode": "previousPeriod"},
		}, nil, true),
	}))
	config := widgetConfig(api, reportWidget(testReport, "Movers", `    display                = "changes"
    palette                = "vivid"
    use_dashboard_grouping = true
    kpi                    = { figure = "calculation", calculation_id = "clc_1" }
    chart                  = { limit = 3 }
    changes                = { min_amount = "12.5", min_percent = 2.5 }
    range                  = { date_range = "lastMonth", comparison_mode = "previousPeriod" }
`))
	testImport(t, imported{address: widgetAddress, id: testDashboard + ":" + id, config: config})
	for _, malformed := range []string{id, testWorkspace + ":" + testDashboard + ":" + id, id + ":" + testDashboard, testDashboard + ":"} {
		testImportRefused(t, widgetAddress, config, malformed, "dsh_...:wdg_...")
	}
}

func TestDashboardWidgetDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	config := widgetConfig(api, reportWidget(testReport, "Spend", ""))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:          func() { api.Remove(widgetsOf(testDashboard), widgetOnlyID(t, api)) },
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestDashboardWidgetReadFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	config := widgetConfig(api, reportWidget(testReport, "Spend", ""))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, widgetsOf(testDashboard)+"/"+widgetOnlyID(t, api),
						fakeapi.Problem(http.StatusForbidden, "forbidden", "The token cannot read this workspace"))
				},
				Config:      config,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Failed to read dashboard widget(.|\n)*` + prose("The token cannot read this workspace")),
			},
		},
	})
}

// A widget whose answer the provider cannot read is kept as tainted with its dashboard, so the next
// apply deletes it through that dashboard and creates its replacement rather than leaving a stray widget.
func TestDashboardWidgetCreatedButUnreadableIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const first = "wdg_0000000000000000000099"
	widget := storedWidget("Notes", "text", map[string]any{"content": "Notes"})
	widget["id"] = first
	unknown := maps.Clone(widget)
	unknown["type"] = "map"
	api.Put(widgetsOf(testDashboard), first, widget)
	api.FailNext(http.MethodPost, widgetsOf(testDashboard), fakeapi.Response{Status: http.StatusCreated, Body: unknown})
	config := widgetConfig(api, notesWidget("Notes"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             noWidgetsLeft(api),
		Steps: []resource.TestStep{
			{Config: config, ExpectError: regexp.MustCompile(prose(`The API answered a widget of type "map"`))},
			{
				Config:           config,
				ConfigPlanChecks: replacesWidget(),
				Check: func(*terraform.State) error {
					if id := widgetOnlyID(t, api); id == first {
						return fmt.Errorf("widget %s was kept, want it replaced", id)
					}
					return nil
				},
			},
		},
	})
}

// widgetOptionStep is one state of a report widget's options: the arguments that configure it, and what
// the update that leads to it sends.
type widgetOptionStep struct {
	extra string
	sent  map[string]any
	attrs map[string]string
}

// testWidgetOptions creates a report widget with the first step's options and moves it through the
// others, each followed by an empty plan. The first step's sent is what the create sends.
func testWidgetOptions(t *testing.T, display string, steps ...widgetOptionStep) {
	t.Helper()
	api := fakeapi.New(t)
	widgetFake(api)
	var out []resource.TestStep
	for i, step := range steps {
		config := widgetConfig(api, reportWidget(testReport, "Spend", fmt.Sprintf("    display = %q\n%s", display, step.extra)))
		sent := optionsUpdated(t, api, step.sent)
		if i == 0 {
			sent = widgetCreated(api, "Spend", reportCreated(display, step.sent))
		}
		checks := []resource.TestCheckFunc{sent}
		for attribute, want := range step.attrs {
			if want == "" {
				checks = append(checks, resource.TestCheckNoResourceAttr(widgetAddress, "cost_report."+attribute))
				continue
			}
			checks = append(checks, resource.TestCheckResourceAttr(widgetAddress, "cost_report."+attribute, want))
		}
		out = append(out,
			resource.TestStep{Config: config, Check: resource.ComposeAggregateTestCheckFunc(checks...)},
			resource.TestStep{Config: config, PlanOnly: true})
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, CheckDestroy: noWidgetsLeft(api), Steps: out})
}

func TestDashboardWidgetPaletteIsSentChangedAndRemoved(t *testing.T) {
	t.Parallel()
	testWidgetOptions(t, "chart",
		widgetOptionStep{"    palette = \"muted\"\n", map[string]any{"palette": "muted"}, map[string]string{"palette": "muted"}},
		widgetOptionStep{"    palette = \"vivid\"\n", map[string]any{"palette": "vivid"}, map[string]string{"palette": "vivid"}},
		widgetOptionStep{"", map[string]any{"palette": nil}, map[string]string{"palette": ""}},
	)
}

func TestDashboardWidgetKPIIsSentChangedAndRemoved(t *testing.T) {
	t.Parallel()
	kpi := func(figure string) widgetOptionStep {
		return widgetOptionStep{
			fmt.Sprintf("    kpi = { figure = %q }\n", figure),
			map[string]any{"kpi": withNulls("kpi", map[string]any{"figure": figure})},
			map[string]string{"kpi.figure": figure, "kpi.calculation_id": ""},
		}
	}
	calculation := func(id string) widgetOptionStep {
		return widgetOptionStep{
			fmt.Sprintf("    kpi = { figure = \"calculation\", calculation_id = %q }\n", id),
			map[string]any{"kpi": map[string]any{"figure": "calculation", "calculationId": id}},
			map[string]string{"kpi.figure": "calculation", "kpi.calculation_id": id},
		}
	}
	created := kpi("average")
	created.sent = map[string]any{"kpi": map[string]any{"figure": "average"}}
	removed := widgetOptionStep{"", map[string]any{"kpi": nil}, map[string]string{"kpi.figure": ""}}
	t.Run("made with a figure", func(t *testing.T) {
		t.Parallel()
		testWidgetOptions(t, "kpi", created, kpi("unitCost"), kpi("forecast"), calculation("clc_1"), removed)
	})
	t.Run("made with a calculation", func(t *testing.T) {
		t.Parallel()
		testWidgetOptions(t, "kpi", calculation("clc_1"), calculation("clc_2"), kpi("total"), removed)
	})
}

// An update that leaves the KPI as it is sends no options, so the stored figure and calculation stay as
// the API holds them rather than being written again beside the change.
func TestDashboardWidgetOptionsUnchangedAreNotSentOnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	const kpi = "    display = \"kpi\"\n    kpi = { figure = \"calculation\", calculation_id = \"clc_1\" }\n"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: widgetConfig(api, reportWidget(testReport, "Hit rate", kpi))},
			{
				Config: widgetConfig(api, reportWidget(testReport, "Cache hit rate", kpi)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.kpi.calculation_id", "clc_1"),
					widgetUpdated(t, api, map[string]any{"title": "Cache hit rate"}),
				),
			},
		},
	})
}

// A figure known only at apply, here from a resource created in the same apply, is not refused at plan
// for the calculation it may need, and clears the stored one.
func TestDashboardWidgetFigureKnownOnlyAtApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	savedFilterFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: widgetConfig(api, reportWidget(testReport, "Hit rate",
					"    display = \"kpi\"\n    kpi = { figure = \"calculation\", calculation_id = \"clc_1\" }\n")),
			},
			{
				Config: savedFilterConfig(api, "EC2", "") + strings.TrimPrefix(widgetConfig(api, reportWidget(testReport, "Hit rate",
					"    display = \"kpi\"\n    kpi = { figure = costnative_saved_filter.f.id == \"\" ? \"calculation\" : \"total\" }\n")),
					api.ProviderBlock()),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(widgetAddress, "cost_report.kpi.figure", "total"),
					resource.TestCheckNoResourceAttr(widgetAddress, "cost_report.kpi.calculation_id"),
					optionsUpdated(t, api, map[string]any{"kpi": map[string]any{"figure": "total", "calculationId": nil}}),
				),
			},
		},
	})
}

// Each of the nine members is sent and read back under its own name. The flags take a value each over
// the two steps that no other flag takes in both, so a swap between any two shows in one of them.
func TestDashboardWidgetTableIsSentReplacedWholeAndRemoved(t *testing.T) {
	t.Parallel()
	every := func(sort, direction string, limit, decimals int, previous, change bool) widgetOptionStep {
		return widgetOptionStep{
			fmt.Sprintf(`    table = {
      view                = "group"
      sort                = %q
      sort_direction      = %q
      limit               = %d
      decimals            = %d
      hide_empty_rows     = true
      show_previous_cost  = %t
      show_change         = %t
      show_change_percent = false
    }
`, sort, direction, limit, decimals, previous, change),
			map[string]any{"table": map[string]any{
				"view": "group", "sort": sort, "sortDirection": direction, "limit": float64(limit), "decimals": float64(decimals),
				"hideEmptyRows": true, "showPreviousCost": previous, "showChange": change, "showChangePercent": false,
			}},
			map[string]string{
				"table.view": "group", "table.sort": sort, "table.sort_direction": direction, "table.limit": fmt.Sprint(limit),
				"table.decimals": fmt.Sprint(decimals), "table.hide_empty_rows": "true", "table.show_previous_cost": fmt.Sprint(previous),
				"table.show_change": fmt.Sprint(change), "table.show_change_percent": "false",
			},
		}
	}
	testWidgetOptions(t, "table",
		every("changePercent", "ascending", 10, 0, true, false),
		every("name", "descending", 20, 2, false, true),
		widgetOptionStep{"    table = { view = \"period\" }\n",
			map[string]any{"table": withNulls("table", map[string]any{"view": "period"})},
			map[string]string{"table.view": "period", "table.limit": "", "table.show_change": ""}},
		widgetOptionStep{"", map[string]any{"table": nil}, map[string]string{"table.view": ""}},
	)
}

func TestDashboardWidgetChartIsSentReplacedWholeAndRemoved(t *testing.T) {
	t.Parallel()
	testWidgetOptions(t, "chart",
		widgetOptionStep{"    chart = { show_legend = false, limit = 5 }\n",
			map[string]any{"chart": map[string]any{"showLegend": false, "limit": float64(5)}},
			map[string]string{"chart.show_legend": "false", "chart.limit": "5"}},
		widgetOptionStep{"    chart = { limit = 3 }\n",
			map[string]any{"chart": map[string]any{"showLegend": nil, "limit": float64(3)}},
			map[string]string{"chart.show_legend": "", "chart.limit": "3"}},
		widgetOptionStep{"", map[string]any{"chart": nil}, map[string]string{"chart.limit": ""}},
	)
}

func TestDashboardWidgetChangesAreSentReplacedWholeAndRemoved(t *testing.T) {
	t.Parallel()
	level := func(dimension string) map[string]any { return map[string]any{"dimension": dimension} }
	testWidgetOptions(t, "changes",
		widgetOptionStep{
			`    changes = {
      group_by    = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }]
      limit       = 5
      min_amount  = "12.5"
      min_percent = 2.5
      direction   = "increases"
    }
`,
			map[string]any{"changes": map[string]any{
				"groupBy": []any{level("serviceName"), map[string]any{"dimension": "tag", "key": "team"}},
				"limit":   float64(5), "minAmount": "12.5", "minPercent": 2.5, "direction": "increases",
			}},
			map[string]string{
				"changes.group_by.1.key": "team", "changes.min_amount": "12.5", "changes.min_percent": "2.5", "changes.layout": "",
			},
		},
		widgetOptionStep{"    changes = { group_by = [{ dimension = \"provider\" }], layout = \"table\" }\n",
			map[string]any{"changes": withNulls("changes", map[string]any{"groupBy": []any{level("provider")}, "layout": "table"})},
			map[string]string{"changes.layout": "table", "changes.limit": "", "changes.min_amount": "", "changes.min_percent": ""}},
		widgetOptionStep{"    changes = { min_percent = 0 }\n",
			map[string]any{"changes": withNulls("changes", map[string]any{"minPercent": float64(0)})},
			map[string]string{"changes.group_by.#": "", "changes.min_percent": "0"}},
		widgetOptionStep{"", map[string]any{"changes": nil}, map[string]string{"changes.layout": ""}},
	)
}

func TestDashboardWidgetRangeIsSentReplacedWholeAndRemoved(t *testing.T) {
	t.Parallel()
	custom := map[string]any{"dateRange": "custom", "startDate": "2025-09-01", "endDate": "2026-08-31", "granularity": "month"}
	testWidgetOptions(t, "chart",
		widgetOptionStep{
			"    range = { date_range = \"custom\", start_date = \"2025-09-01\", end_date = \"2026-08-31\", granularity = \"month\" }\n",
			map[string]any{"range": custom},
			map[string]string{"range.date_range": "custom", "range.end_date": "2026-08-31", "range.comparison_mode": ""},
		},
		widgetOptionStep{"    range = { date_range = \"last7Days\", granularity = \"hour\" }\n",
			map[string]any{"range": withNulls("range", map[string]any{"dateRange": "last7Days", "granularity": "hour"})},
			map[string]string{"range.granularity": "hour", "range.start_date": ""}},
		widgetOptionStep{"    range = { comparison_mode = \"samePeriodLastYear\" }\n",
			map[string]any{"range": withNulls("range", map[string]any{"comparisonMode": "samePeriodLastYear"})},
			map[string]string{"range.comparison_mode": "samePeriodLastYear", "range.date_range": ""}},
		widgetOptionStep{"", map[string]any{"range": nil}, map[string]string{"range.comparison_mode": ""}},
	)
}

func TestDashboardWidgetUseDashboardGroupingIsSentChangedAndRemoved(t *testing.T) {
	t.Parallel()
	const using = "    use_dashboard_grouping = true\n"
	on := map[string]any{"useDashboardGrouping": true}
	off := map[string]any{"useDashboardGrouping": false}
	testWidgetOptions(t, "chart",
		widgetOptionStep{using, on, map[string]string{"use_dashboard_grouping": "true"}},
		widgetOptionStep{"    use_dashboard_grouping = false\n", off, map[string]string{"use_dashboard_grouping": "false"}},
		widgetOptionStep{using, on, map[string]string{"use_dashboard_grouping": "true"}},
		widgetOptionStep{"", off, map[string]string{"use_dashboard_grouping": "false"}},
	)
}

// A block that sets nothing is one the API holds nothing for. It stays as configured, whether the
// widget was made with it, had it emptied or gained it, and planning it again changes nothing.
func TestDashboardWidgetEmptyBlockPlansNothing(t *testing.T) {
	t.Parallel()
	for block, set := range map[string]struct {
		argument string
		sent     map[string]any
	}{
		"table":   {`view = "rows"`, map[string]any{"view": "rows"}},
		"chart":   {`limit = 3`, map[string]any{"limit": float64(3)}},
		"changes": {`limit = 5`, map[string]any{"limit": float64(5)}},
		"range":   {`granularity = "week"`, map[string]any{"granularity": "week"}},
	} {
		t.Run(block, func(t *testing.T) {
			t.Parallel()
			empty := "    " + block + " = {}\n"
			nothing := map[string]any{block: withNulls(block, nil)}
			testWidgetOptions(t, "chart",
				widgetOptionStep{empty, map[string]any{block: map[string]any{}}, nil},
				widgetOptionStep{"    " + block + " = { " + set.argument + " }\n", map[string]any{block: withNulls(block, set.sent)}, nil},
				widgetOptionStep{empty, nothing, nil},
				widgetOptionStep{"", map[string]any{block: nil}, nil},
				widgetOptionStep{empty, nothing, nil},
			)
		})
	}
}

// An option someone sets in the app where the configuration has none is drift the next apply takes back.
func TestDashboardWidgetOptionSetOutsideTerraformIsRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	widgetFake(api)
	config := widgetConfig(api, reportWidget(testReport, "Spend", "    table = {}\n"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update(widgetsOf(testDashboard), widgetOnlyID(t, api), func(obj map[string]any) {
						report, _ := obj["costReport"].(map[string]any)
						report["options"] = storedWidgetOptions(map[string]any{
							"palette": "vivid", "table": map[string]any{"limit": 3}, "chart": map[string]any{"limit": 2},
						}, nil, true)
					})
				},
				Config:           config,
				ConfigPlanChecks: updatesInPlace(widgetAddress),
				Check: optionsUpdated(t, api, map[string]any{
					"palette": nil, "table": withNulls("table", nil), "chart": nil,
				}),
			},
		},
	})
}
