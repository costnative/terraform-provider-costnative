package resources_test

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	costAlertConnection = "prv_0000000000000000000042"
	costAlertChannel    = "app_0000000000000000000007"

	costAlertQuery     = "costs.service = 'Amazon EC2'"
	costAlertStored    = `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}]`
	costAlertAWSQuery  = "costs.provider = 'aws'"
	costAlertAWSStored = `[{"field":"Provider","operator":"In","values":["aws"]}]`

	// A weekly rise by a percent, which most tests watch, and a level of cost.
	costAlertRise = `  threshold = { percent = 20 }
  condition = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = "cost" }
`
	costAlertLevel = `  threshold = { amount = "20" }
  condition = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "cost" }
`
)

// costAlertDocuments is how the API stores an alert filter sent as CQL: as its JSON document.
var costAlertDocuments = map[string]string{costAlertQuery: costAlertStored, costAlertAWSQuery: costAlertAWSStored}

// fakeCostAlerts serves /v1/cost-alerts the way the API does: the filter is stored as its JSON document
// and isEnabled also as the status. It also serves the translate operation.
func fakeCostAlerts(api *fakeapi.Server) {
	api.Collection("/v1/cost-alerts", fakeapi.Collection{
		IDPrefix:  "alrt_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{
				"evaluationIntervalMinutes": 60,
				"consecutiveDays":           1,
				"groupBy":                   []any{},
				"includeUnsettledDays":      false,
				"notifyOnRecovery":          false,
				"lastEvaluatedAt":           "2026-10-01T10:00:00Z",
				"status":                    "armed",
				"isEnabled":                 true,
				"isArchived":                false,
				"createdAt":                 "2026-10-01T09:00:00Z",
			}
			storeCostAlert(obj, body)
			return obj
		},
		Apply: func(obj, body map[string]any) {
			storeCostAlert(obj, body)
			obj["updatedAt"] = "2026-10-05T11:00:00Z"
		},
	})
	translatedFilters(api, costAlertDocuments)
}

// storeCostAlert writes a create's or an update's body into the alert as the API stores it.
func storeCostAlert(obj, body map[string]any) {
	fakeapi.Merge(obj, body)
	switch {
	case body["isEnabled"] == false:
		obj["status"] = "paused"
	case body["isEnabled"] == true && obj["status"] == "paused":
		obj["status"] = "armed"
	}
	obj["name"], obj["messageNote"] = trimmed(obj["name"]), trimmed(obj["messageNote"])
	if threshold, sent := body["threshold"].(map[string]any); sent {
		obj["threshold"] = storedThreshold(threshold)
	}
	for _, floor := range []string{"minAmount", "minSpend"} {
		if obj[floor] != nil {
			obj[floor] = eightDecimals(obj[floor])
		}
	}
	obj["filter"] = storedFilter(costAlertDocuments, obj["filter"])
	if obj["type"] != "cost" {
		obj["condition"] = nil
	}
	obj["condition"] = storedCondition(obj["condition"])
	// A grouping is replaced as a whole, so one without a key does not keep the last one's.
	if grouping, sent := body["groupBy"]; sent {
		obj["groupBy"] = grouping
	}
	if channels, _ := obj["channelIds"].([]any); len(channels) == 0 {
		obj["channelIds"] = []any{}
	}
	if connections, _ := obj["connectionIds"].([]any); len(connections) == 0 {
		obj["connectionIds"] = nil
	}
	condition, _ := obj["condition"].(map[string]any)
	switch {
	case condition == nil || condition["measure"] == "commitmentCoverage" || condition["measure"] == "usage":
		obj["costBasis"] = nil
	case obj["costBasis"] == nil:
		obj["costBasis"] = "effective"
	}
	if blocks, sent := body["blocks"]; sent {
		obj["blocks"] = storedAlertBlocks(blocks)
	}
	obj["unitCost"] = storedUnitCost(condition, obj["unitCost"])
}

// storedThreshold is a threshold as the API answers it: the one unit it is set in, an amount at eight
// decimals, and null for the others.
func storedThreshold(sent map[string]any) map[string]any {
	stored := map[string]any{"amount": nil, "percent": sent["percent"], "percentagePoints": sent["percentagePoints"]}
	if sent["amount"] != nil {
		stored["amount"] = eightDecimals(sent["amount"])
	}
	return stored
}

// storedAlertBlocks is an alert's blocks as the API answers them, which have neither a text nor a savings view.
func storedAlertBlocks(sent any) any {
	stored, _ := storedBlocks(sent).([]any)
	for _, block := range stored {
		fields, _ := block.(map[string]any)
		delete(fields, "text")
		delete(fields, "savingsViewId")
	}
	return append([]any{}, stored...)
}

// storedUnitCost is a unit cost as the API answers it: a null label filter where it counts every value and
// a scale of one unless another was sent, and none for a condition that divides by no metric.
func storedUnitCost(condition map[string]any, sent any) any {
	unitCost, ok := sent.(map[string]any)
	if !ok || (condition["measure"] != "unitCost" && condition["measure"] != "grossMargin") {
		return nil
	}
	stored := maps.Clone(unitCost)
	if stored["labelFilter"] == nil {
		stored["labelFilter"] = nil
	}
	if stored["scale"] == nil {
		stored["scale"] = 1
	}
	return stored
}

// storedCondition is a condition as the API answers it: null daysOfWeek for every day,
// and a second filter sent as CQL stored as its JSON document.
func storedCondition(sent any) any {
	condition, ok := sent.(map[string]any)
	if !ok {
		return nil
	}
	stored := maps.Clone(condition)
	if stored["daysOfWeek"] == nil {
		stored["daysOfWeek"] = nil
	}
	if filter, set := stored["comparisonFilter"]; set && filter != nil {
		stored["comparisonFilter"] = storedFilter(costAlertDocuments, filter)
	}
	return stored
}

func costAlertOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/cost-alerts")
	if len(ids) != 1 {
		t.Fatalf("cost alerts = %v, want one", ids)
	}
	return ids[0]
}

// costAlertStoredAs checks the API holds the alert's filter as want.
func costAlertStoredAs(t *testing.T, api *fakeapi.Server, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		stored, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api))
		if stored["filter"] != want {
			return fmt.Errorf("stored filter = %v, want %s", stored["filter"], want)
		}
		return nil
	}
}

// sentNull reports whether a request names field with a null, which clears it.
func sentNull(request fakeapi.Request, field string) bool {
	value, sent := request.Body[field]
	return sent && value == nil
}

// costAlertConfig is an alert on a weekly rise of the cost by a percent.
func costAlertConfig(api *fakeapi.Server, name string, percent float64, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = %q
  type         = "cost"
  threshold    = { percent = %v }
  condition    = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = "cost" }
%s}
`, testWorkspace, name, percent, attrs)
}

// The registry page shows the description, so its example service is written as the AWS import stores it:
// the FOCUS ServiceName, never the service code or a short form, which match no row.
func TestCostAlertFilterExampleNamesTheServiceAsTheImportStoresIt(t *testing.T) {
	t.Parallel()

	schema := &fwresource.SchemaResponse{}
	resources.NewCostAlertResource().Schema(context.Background(), fwresource.SchemaRequest{}, schema)

	description := schema.Schema.Attributes["filter"].GetDescription()
	if !strings.Contains(description, "`costs.service = 'Amazon Elastic Compute Cloud'`") {
		t.Errorf("the filter's example names a service no AWS cost carries: %s", description)
	}
}

func TestCostAlertLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	scope := fmt.Sprintf(`  connection_ids = [%q]
  channel_ids    = [%q]
  filter         = %q
`, costAlertConnection, costAlertChannel, costAlertQuery)
	const address = "costnative_cost_alert.a"
	status := func(want string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			if stored, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api)); stored["status"] != want {
				return fmt.Errorf("stored status = %v, want %s", stored["status"], want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConfig(api, "EC2 spike", 20, scope+"  is_enabled = false\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(address, "id", regexp.MustCompile(`^alrt_.{22}$`)),
					resource.TestCheckResourceAttr(address, "threshold.percent", "20"),
					resource.TestCheckTypeSetElemAttr(address, "connection_ids.*", costAlertConnection),
					resource.TestCheckTypeSetElemAttr(address, "channel_ids.*", costAlertChannel),
					// The API answers with the filter's JSON document; the configured CQL means the same.
					resource.TestCheckResourceAttr(address, "filter", costAlertQuery),
					costAlertStoredAs(t, api, costAlertStored),
					resource.TestCheckResourceAttr(address, "evaluation_interval_minutes", "60"),
					resource.TestCheckResourceAttr(address, "is_enabled", "false"),
					status("paused"),
					resource.TestCheckResourceAttr(address, "created_at", "2026-10-01T09:00:00Z"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-alerts")
						want := map[string]any{
							"workspaceId": testWorkspace, "name": "EC2 spike", "type": "cost", "severity": "warning", "groupBy": []any{},
							"threshold": map[string]any{"percent": float64(20)},
							"condition": map[string]any{
								"rollingDays": float64(7), "comparisonMode": "shiftDays", "shiftDays": float64(7), "direction": "increases", "measure": "cost",
							},
							"filter": costAlertQuery, "connectionIds": []any{costAlertConnection}, "channelIds": []any{costAlertChannel},
							"evaluationIntervalMinutes": float64(60), "consecutiveDays": float64(1),
							"isEnabled": false, "includeUnsettledDays": false, "notifyOnRecovery": false, "costBasis": "effective",
						}
						if !reflect.DeepEqual(create.Body, want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConfig(api, "EC2 surge", 35, scope+"  evaluation_interval_minutes = 30\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", "EC2 surge"),
					resource.TestCheckResourceAttr(address, "evaluation_interval_minutes", "30"),
					resource.TestCheckResourceAttr(address, "is_enabled", "true"),
					status("armed"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						want := map[string]any{
							"name": "EC2 surge", "threshold": map[string]any{"percent": float64(35)},
							"evaluationIntervalMinutes": float64(30), "isEnabled": true,
						}
						if !reflect.DeepEqual(update.Body, want) {
							return fmt.Errorf("update body = %s, want only %v", update.Raw, want)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateVerify: true,
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["filter"]; got != costAlertStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/cost-alerts"); len(ids) != 0 {
				return fmt.Errorf("cost alerts left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestCostAlertImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	const id = "alrt_0000000000000000000099"
	obj := map[string]any{
		"workspaceId": testWorkspace, "evaluationIntervalMinutes": 60, "consecutiveDays": 1, "includeUnsettledDays": false, "notifyOnRecovery": false,
		"status": "paused", "isEnabled": false, "isArchived": false, "severity": "warning", "createdAt": "2026-10-01T09:00:00Z",
	}
	storeCostAlert(obj, map[string]any{
		"name": "Cost per request", "type": "cost", "threshold": map[string]any{"amount": "0.002"}, "costBasis": "contracted",
		"condition":     map[string]any{"rollingDays": 7, "comparisonMode": "none", "direction": "increases", "measure": "unitCost"},
		"connectionIds": []any{costAlertConnection},
		"unitCost": map[string]any{
			"businessMetricId": "bmt_requests", "scale": 1000,
			"labelFilter": []any{map[string]any{"key": "region", "values": []any{"eu"}}},
		},
	})
	api.PutIn("/v1/cost-alerts", testWorkspace, id, obj)
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id   = %q
  name           = "Cost per request"
  type           = "cost"
  threshold      = { amount = "0.002" }
  condition      = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "unitCost" }
  connection_ids = [%q]
  is_enabled     = false
  cost_basis     = "contracted"
  unit_cost      = { business_metric_id = "bmt_requests", scale = 1000, label_filter = [{ key = "region", values = ["eu"] }] }
}
`, testWorkspace, costAlertConnection)
	testImport(t, imported{address: "costnative_cost_alert.a", config: config, id: id})
	testImportRefused(t, "costnative_cost_alert.a", config, testWorkspace+":"+id, "alrt_...")
}

// Each optional argument that leaves the configuration returns to what the API makes of an alert
// without it, on the same alert, and the next plan is empty.
func TestCostAlertRemovedArgumentsAreReset(t *testing.T) {
	t.Parallel()
	const condition = `  threshold = { percent = 20 }
  condition = { rolling_days = 7, direction = "increases", measure = "cost", %s }
`
	part := func(field string) func(map[string]any) any {
		return func(obj map[string]any) any { held, _ := obj["condition"].(map[string]any); return held[field] }
	}
	member := func(field string) func(map[string]any) any { return func(obj map[string]any) any { return obj[field] } }
	inUnitCost := func(field string) func(map[string]any) any {
		return func(obj map[string]any) any { held, _ := obj["unitCost"].(map[string]any); return held[field] }
	}
	plain := fmt.Sprintf(condition, `comparison_mode = "sameDayLastMonth"`)
	unitCost := func(parts string) string {
		return `  threshold = { amount = "20" }
  condition = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "unitCost" }
  unit_cost = { business_metric_id = "bmt_requests"` + parts + " }\n"
	}
	grouping := []any{map[string]any{"key": "region", "values": []any{"eu"}}}
	for name, tc := range map[string]struct {
		with, without string
		stored        func(map[string]any) any
		set, reset    any
	}{
		"min_amount":      {plain + "  min_amount = \"50\"\n", plain, member("minAmount"), "50.00000000", nil},
		"min_spend":       {plain + "  min_spend = \"50\"\n", plain, member("minSpend"), "50.00000000", nil},
		"connection_ids":  {plain + fmt.Sprintf("  connection_ids = [%q]\n", costAlertConnection), plain, member("connectionIds"), []any{costAlertConnection}, nil},
		"channel_ids":     {plain + fmt.Sprintf("  channel_ids = [%q]\n", costAlertChannel), plain, member("channelIds"), []any{costAlertChannel}, []any{}},
		"filter":          {plain + fmt.Sprintf("  filter = %q\n", costAlertQuery), plain, member("filter"), costAlertStored, nil},
		"saved_filter_id": {plain + "  saved_filter_id = \"flt_ec2\"\n", plain, member("savedFilterId"), "flt_ec2", nil},
		"cost_basis":      {plain + "  cost_basis = \"list\"\n", plain, member("costBasis"), "list", "effective"},
		"evaluation_interval_minutes": {plain + "  evaluation_interval_minutes = 30\n", plain,
			member("evaluationIntervalMinutes"), float64(30), float64(60)},
		"is_enabled":             {plain + "  is_enabled = false\n", plain, member("isEnabled"), false, true},
		"severity":               {plain + "  severity = \"critical\"\n", plain, member("severity"), "critical", "warning"},
		"include_unsettled_days": {plain + "  include_unsettled_days = true\n", plain, member("includeUnsettledDays"), true, false},
		"notify_on_recovery":     {plain + "  notify_on_recovery = true\n", plain, member("notifyOnRecovery"), true, false},
		"consecutive_days":       {plain + "  consecutive_days = 3\n", plain, member("consecutiveDays"), float64(3), float64(1)},
		"message_note":           {plain + "  message_note = \"Ask Platform\"\n", plain, member("messageNote"), "Ask Platform", nil},
		"notify_user_id":         {plain + "  notify_user_id = \"usr_anna\"\n", plain, member("notifyUserId"), "usr_anna", nil},
		"group_by": {plain + "  group_by = [{ dimension = \"region\" }]\n", plain, member("groupBy"),
			[]any{map[string]any{"dimension": "region"}}, []any{}},
		"condition.days_of_week": {fmt.Sprintf(condition, `comparison_mode = "sameDayLastMonth", days_of_week = ["saturday"]`), plain, part("daysOfWeek"), []any{"saturday"}, nil},
		"condition.shift_days":   {fmt.Sprintf(condition, `comparison_mode = "shiftDays", shift_days = 7`), plain, part("shiftDays"), float64(7), nil},
		"unit_cost.scale":        {unitCost(", scale = 1000"), unitCost(""), inUnitCost("scale"), float64(1000), float64(1)},
		"unit_cost.label_filter": {unitCost(`, label_filter = [{ key = "region", values = ["eu"] }]`), unitCost(""), inUnitCost("labelFilter"), grouping, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeCostAlerts(api)
			holds := func(want any) resource.TestCheckFunc {
				return func(*terraform.State) error {
					obj, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api))
					if got := tc.stored(obj); !reflect.DeepEqual(got, want) {
						return fmt.Errorf("stored %s = %v, want %v", name, got, want)
					}
					return nil
				}
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: costAlertConditionConfig(api, tc.with), Check: holds(tc.set)},
					{
						Config: costAlertConditionConfig(api, tc.without),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate),
						}},
						Check: holds(tc.reset),
					},
					{Config: costAlertConditionConfig(api, tc.without), PlanOnly: true},
				},
			})
		})
	}
}

// The floor is sent on create, changed in place, and removed with a null. A zero is refused, since the API
// refuses it and leaving the floor out is how an alert has none.
func TestCostAlertMinAmountIsSetChangedAndRemovedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	var id string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      costAlertConfig(api, "Spike", 20, "  min_amount = \"0\"\n"),
				ExpectError: regexp.MustCompile(`must\s+be\s+a\s+decimal\s+amount\s+above\s+0`),
			},
			{
				Config: costAlertConfig(api, "Spike", 20, "  min_amount = \"50\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "min_amount", "50"),
					func(*terraform.State) error {
						id = costAlertOnlyID(t, api)
						if got := api.LastRequest(http.MethodPost, "/v1/cost-alerts").Body["minAmount"]; got != "50" {
							return fmt.Errorf("create minAmount = %v, want 50", got)
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConfig(api, "Spike", 20, "  min_amount = \"75.5\"\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "min_amount", "75.5"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+id)
						if len(update.Body) != 1 || update.Body["minAmount"] != "75.5" {
							return fmt.Errorf("update body = %s, want only minAmount 75.5", update.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConfig(api, "Spike", 20, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "min_amount"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+id)
						if len(update.Body) != 1 || !sentNull(update, "minAmount") {
							return fmt.Errorf("removal body = %s, want only a null minAmount", update.Raw)
						}
						if obj, _ := api.Get("/v1/cost-alerts", id); obj["minAmount"] != nil {
							return fmt.Errorf("stored floor = %v after removal", obj["minAmount"])
						}
						return nil
					},
				),
			},
		},
	})
}

// A minimum spend is sent as written, changed alone in place, removed with a null, and refused at 0.
func TestCostAlertMinSpendIsSetChangedAndRemovedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	const address = "costnative_cost_alert.a"
	config := func(extra string) string {
		return costAlertConfig(api, "Services that grew", 50, extra)
	}
	updated := func(want map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			body := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
			if len(body.Body) != 1 {
				return fmt.Errorf("update body = %s, want the minimum alone", body.Raw)
			}
			for field, value := range want {
				if got, sent := body.Body[field]; !sent || got != value {
					return fmt.Errorf("update sent %s = %v, want %v", field, got, value)
				}
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      config("  min_spend = \"0\"\n"),
				ExpectError: regexp.MustCompile(`must\s+be\s+a\s+decimal\s+amount\s+above\s+0`),
			},
			{
				Config: config("  min_spend = \"1000\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "min_spend", "1000"),
					func(*terraform.State) error {
						if got := api.LastRequest(http.MethodPost, "/v1/cost-alerts").Body["minSpend"]; got != "1000" {
							return fmt.Errorf("create minSpend = %v, want 1000", got)
						}
						return nil
					},
				),
			},
			{
				Config: config("  min_spend = \"1500.5\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "min_spend", "1500.5"),
					updated(map[string]any{"minSpend": "1500.5"}),
				),
			},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "min_spend"),
					updated(map[string]any{"minSpend": nil}),
				),
			},
		},
	})
}

// The days a new value is told after are left out of a create that does not set them, changed alone in
// place, removed with a null, and put right when the console changed them.
func TestCostAlertNewValueDaysAreSetChangedAndRemovedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(extra string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "New accounts"
  type         = "anomaly"
  threshold    = { amount = "0" }
  group_by     = [{ dimension = "subAccount" }]
%s}
`, testWorkspace, extra)
	}
	sent := func(method string, want map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			path := "/v1/cost-alerts"
			if method == http.MethodPatch {
				path += "/" + costAlertOnlyID(t, api)
			}
			body := api.LastRequest(method, path)
			got, named := body.Body["newValueDays"]
			if days, wanted := want["newValueDays"]; named != wanted || got != days {
				return fmt.Errorf("%s body = %s, want %v", method, body.Raw, want)
			}
			if method == http.MethodPatch && len(body.Body) != 1 {
				return fmt.Errorf("update body = %s, want the days alone", body.Raw)
			}
			return nil
		}
	}
	const address = "costnative_cost_alert.a"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      config("  new_value_days = 6\n"),
				ExpectError: regexp.MustCompile(`between 7 and 90`),
			},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "new_value_days"),
					sent(http.MethodPost, map[string]any{}),
				),
			},
			{
				Config: config("  new_value_days = 30\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "new_value_days", "30"),
					sent(http.MethodPatch, map[string]any{"newValueDays": float64(30)}),
				),
			},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) { obj["newValueDays"] = 90 })
				},
				Config: config("  new_value_days = 30\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
				}},
				Check: sent(http.MethodPatch, map[string]any{"newValueDays": float64(30)}),
			},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "new_value_days"),
					sent(http.MethodPatch, map[string]any{"newValueDays": nil}),
				),
			},
			{Config: config(""), PlanOnly: true},
		},
	})
}

// Removing the filter clears it on the same alert, with a null.
func TestCostAlertRemovingTheFilterClearsItInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	var id string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConfig(api, "EC2 spike", 20, fmt.Sprintf("  filter = %q\n", costAlertAWSQuery)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "filter", costAlertAWSQuery),
					func(*terraform.State) error { id = costAlertOnlyID(t, api); return nil },
				),
			},
			{
				Config: costAlertConfig(api, "EC2 spike", 20, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "filter"),
					func(*terraform.State) error {
						if got := costAlertOnlyID(t, api); got != id {
							return fmt.Errorf("alert id = %s, want the same %s", got, id)
						}
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+id)
						if len(update.Body) != 1 || !sentNull(update, "filter") {
							return fmt.Errorf("update body = %s, want only a null filter", update.Raw)
						}
						return nil
					},
				),
			},
			{Config: costAlertConfig(api, "EC2 spike", 20, ""), PlanOnly: true},
		},
	})
}

// Changing or removing connection_ids or channel_ids updates the same alert: a removed
// connection_ids is sent as null, which is every connection, a removed channel_ids as an empty list,
// and one left as it was is not sent at all. Neither has an order.
func TestCostAlertSetsAreChangedAndRemovedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	const address, otherConnection, otherChannel = "costnative_cost_alert.a", "prv_0000000000000000000043", "app_0000000000000000000008"
	sets := func(attrs string) string { return costAlertConfig(api, "Spike", 20, attrs) }
	var id string
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}}
	sent := func(want string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			if got := costAlertOnlyID(t, api); got != id {
				return fmt.Errorf("alert id = %s, want the same %s", got, id)
			}
			if update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+id); string(update.Raw) != want {
				return fmt.Errorf("update body = %s, want %s", update.Raw, want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: sets(fmt.Sprintf("  connection_ids = [%q]\n  channel_ids = [%q, %q]\n", costAlertConnection, costAlertChannel, otherChannel)),
				Check:  func(*terraform.State) error { id = costAlertOnlyID(t, api); return nil },
			},
			{
				Config:   sets(fmt.Sprintf("  connection_ids = [%q]\n  channel_ids = [%q, %q]\n", costAlertConnection, otherChannel, costAlertChannel)),
				PlanOnly: true,
			},
			{
				Config:           sets(fmt.Sprintf("  connection_ids = [%q]\n  channel_ids = [%q, %q]\n", otherConnection, costAlertChannel, otherChannel)),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckTypeSetElemAttr(address, "connection_ids.*", otherConnection),
					sent(`{"connectionIds":["`+otherConnection+`"]}`),
				),
			},
			{
				Config:           sets(fmt.Sprintf("  channel_ids = [%q]\n", otherChannel)),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "connection_ids.#"),
					resource.TestCheckTypeSetElemAttr(address, "channel_ids.*", otherChannel),
					sent(`{"connectionIds":null,"channelIds":["`+otherChannel+`"]}`),
				),
			},
			{
				Config:           sets(""),
				ConfigPlanChecks: inPlace,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "channel_ids.#"),
					sent(`{"channelIds":[]}`),
				),
			},
			{Config: sets(""), PlanOnly: true},
		},
	})
}

func TestCostAlertDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConfig(api, "EC2 spike", 20, "")},
			{
				PreConfig:          func() { api.Remove("/v1/cost-alerts", costAlertOnlyID(t, api)) },
				Config:             costAlertConfig(api, "EC2 spike", 20, ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestCostAlertRejectsInvalidConfigurationAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	// A cost alert with a threshold and what its condition adds to a rolling window.
	cost := func(threshold, condition string) string {
		return "type = \"cost\"\n  threshold = { " + threshold + " }\n  condition = { rolling_days = 7, " + condition + " }\n  "
	}
	const (
		level = `comparison_mode = "none", direction = "increases", measure = `
		shift = `comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = `

		tagCoverage = "type = \"tagCoverage\"\n  threshold = { percent = 80 }\n  "
		anomaly     = "type = \"anomaly\"\n  threshold = { amount = \"0\" }\n  "
		grouping    = "group_by = [{ dimension = \"serviceName\" }]\n  "
		metric      = "unit_cost = { business_metric_id = \"bmt_requests\" }\n  "
	)
	valid := cost("percent = 20", shift+`"cost"`)
	unitCost := cost(`amount = "0.002"`, level+`"unitCost"`)

	for name, tc := range map[string]struct {
		attrs string
		want  string
	}{
		"a type outside the enum":                     {"type = \"relative\"\n  threshold = { percent = 20 }", `value must be one of`},
		"an enum in another case":                     {"type = \"Cost\"\n  threshold = { percent = 20 }", `value must be one of`},
		"evaluation more often than every 15 minutes": {valid + `evaluation_interval_minutes = 5`, `must be between 15 and 1440`},
		// An empty filter is no filter to the API, which would answer none and fail the apply as an
		// inconsistent result. Leaving filter out is how an alert has none.
		"empty filter":                    {valid + `filter = ""`, `string length must be at least 1`},
		"a blank name":                    {valid, `name is blank`},
		"no connections":                  {valid + `connection_ids = []`, `at least 1`},
		"no channels":                     {valid + `channel_ids = []`, `at least 1`},
		"a connection of another kind":    {valid + `connection_ids = ["app_1"]`, `prv_`},
		"an unknown severity":             {valid + `severity = "urgent"`, `value must be one of`},
		"an unknown cost basis":           {valid + `cost_basis = "amortized"`, `value must be one of`},
		"a cost alert without condition":  {"type = \"cost\"\n  threshold = { percent = 20 }", `needs a condition`},
		"a condition on a tag coverage":   {tagCoverage + "condition = { rolling_days = 7, " + level + `"cost" }`, `Only a cost alert of type cost takes`},
		"a condition on an anomaly alert": {anomaly + grouping + "condition = { rolling_days = 7, " + level + `"cost" }`, `Only a cost alert of type cost takes`},

		"a grouping on a tag coverage":        {tagCoverage + grouping, `evaluated\s+per\s+group`},
		"an anomaly alert without a grouping": {anomaly, `needs group_by`},
		"an anomaly alert with an empty list": {anomaly + `group_by = []`, `needs group_by`},
		"two groupings":                       {anomaly + `group_by = [{ dimension = "serviceName" }, { dimension = "region" }]`, `at most 1`},
		"a grouping by tag without its key":   {anomaly + `group_by = [{ dimension = "tag" }]`, `Invalid grouping`},

		"no unit":                                  {cost("", shift+`"cost"`), `Set exactly one of`},
		"two units":                                {cost(`amount = "20", percent = 20`, shift+`"cost"`), `Set exactly one of`},
		"a level of cost in percent":               {cost("percent = 20", level+`"cost"`), `set\s+as\s+amount,\s+not\s+percent`},
		"a rise of the cost in points":             {cost("percentage_points = 5", shift+`"cost"`), `set\s+as\s+amount\s+or\s+percent,\s+not\s+percentage_points`},
		"a level of margin in points":              {cost("percentage_points = 5", level+`"grossMargin"`) + metric, `set\s+as\s+percent,\s+not\s+percentage_points`},
		"a change of margin in an amount":          {cost(`amount = "5"`, shift+`"grossMargin"`) + metric, `set\s+as\s+percentage_points\s+or\s+percent,\s+not\s+amount`},
		"usage without its unit":                   {cost(`amount = "5000"`, level+`"usage"`), `needs\s+usage_unit`},
		"usage in a blank unit":                    {cost(`amount = "5000"`, level+`"usage", usage_unit = " "`), `must\s+not\s+be\s+blank`},
		"a usage unit on a cost":                   {cost(`amount = "5000"`, level+`"cost", usage_unit = "Tokens"`), `takes\s+usage_unit`},
		"a level of usage in percent":              {cost("percent = 20", level+`"usage", usage_unit = "Tokens"`), `set\s+as\s+amount,\s+not\s+percent`},
		"a cost basis on usage":                    {cost(`amount = "5000"`, level+`"usage", usage_unit = "Tokens"`) + `cost_basis = "list"`, `measures\s+no\s+cost`},
		"a commitment coverage in an amount":       {cost(`amount = "5"`, level+`"commitmentCoverage"`), `set\s+as\s+percent,\s+not\s+amount`},
		"a tag coverage in an amount":              {"type = \"tagCoverage\"\n  threshold = { amount = \"80\" }", `set\s+as\s+percent,\s+not\s+amount`},
		"an anomaly in percent":                    {"type = \"anomaly\"\n  threshold = { percent = 20 }\n  " + grouping, `set\s+as\s+amount,\s+not\s+percent`},
		"a threshold of 0 percent":                 {cost("percent = 0", shift+`"cost"`), `must\s+be\s+above\s+0`},
		"a threshold of a zero amount":             {cost(`amount = "0.00"`, level+`"cost"`), `must\s+be\s+above\s+0`},
		"a threshold that is no decimal":           {cost(`amount = "twenty"`, level+`"cost"`), `Invalid`},
		"an unknown comparison":                    {cost("percent = 20", `comparison_mode = "previousWeek", direction = "increases", measure = "cost"`), `value must be one of`},
		"an unknown weekday":                       {cost("percent = 20", `days_of_week = ["funday"], `+shift+`"cost"`), `value must be one of`},
		"every weekday":                            {cost("percent = 20", `days_of_week = ["monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"], `+shift+`"cost"`), `at\s+most\s+6`},
		"91 rolling days":                          {"type = \"cost\"\n  threshold = { amount = \"20\" }\n  condition = { rolling_days = 91, " + level + `"cost" }`, `must be between 1 and 90`},
		"a window from the start of the year":      {"type = \"cost\"\n  threshold = { amount = \"20\" }\n  condition = { period_to_date = \"year\", " + level + `"cost" }`, `value must be one of`},
		"a unit cost condition without its metric": {unitCost, `needs\s+unit_cost`},
		"a margin condition without its metric":    {cost("percent = 20", level+`"grossMargin"`), `needs\s+unit_cost`},
		"a metric on a cost condition":             {valid + metric, `takes\s+unit_cost`},
		"a metric on a coverage condition":         {cost("percent = 70", level+`"commitmentCoverage"`) + metric, `takes\s+unit_cost`},
		"a metric on a tag coverage":               {tagCoverage + metric, `takes\s+unit_cost`},
		"a cost basis on a tag coverage":           {tagCoverage + `cost_basis = "list"`, `measures\s+no\s+cost`},
		"a cost basis on an anomaly alert":         {anomaly + grouping + `cost_basis = "list"`, `measures\s+no\s+cost`},
		"a cost basis on a commitment coverage":    {cost("percent = 70", level+`"commitmentCoverage"`) + `cost_basis = "list"`, `measures\s+no\s+cost`},
		"new values on a cost alert":               {valid + `new_value_days = 30`, `Only\s+an\s+alert\s+of\s+type\s+anomaly`},
		"new values on a tag coverage":             {tagCoverage + `new_value_days = 30`, `Only\s+an\s+alert\s+of\s+type\s+anomaly`},
		"a smallest change of a level":             {cost(`amount = "20"`, level+`"cost"`) + `min_amount = "5"`, `threshold\s+in\s+percent`},
		"a smallest change of an amount":           {cost(`amount = "20"`, shift+`"cost"`) + `min_amount = "5"`, `threshold\s+in\s+percent`},
		"a smallest change of a commitment level":  {cost("percent = 70", level+`"commitmentCoverage"`) + `min_amount = "5"`, `threshold\s+in\s+percent`},
		"a smallest change on a tag coverage":      {tagCoverage + `min_amount = "5"`, `threshold\s+in\s+percent`},
		"a smallest cost of an amount":             {cost(`amount = "20"`, shift+`"cost"`) + `min_spend = "5"`, `threshold\s+in\s+percent`},
		"a smallest cost of a unit cost":           {cost("percent = 20", shift+`"unitCost"`) + metric + `min_spend = "5"`, `condition\s+on\s+cost`},
		"a smallest cost on an anomaly alert":      {anomaly + grouping + `min_spend = "5"`, `threshold\s+in\s+percent`},
		"a tag coverage above 100 percent":         {"type = \"tagCoverage\"\n  threshold = { percent = 100.5 }", `at\s+most\s+100\s+percent`},
		"a scale of 7":                             {unitCost + `unit_cost = { business_metric_id = "bmt_requests", scale = 7 }`, `value must be one of`},
		"a metric that is no metric id":            {unitCost + `unit_cost = { business_metric_id = "rpt_1" }`, `bmt_`},
		"a label column twice": {unitCost + `unit_cost = {
    business_metric_id = "bmt_requests"
    label_filter       = [{ key = "region", values = ["eu"] }, { key = "Region", values = ["us"] }]
  }`, `repeats the label column`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  name = %q
  %s
}
`, map[bool]string{true: " ", false: "a"}[name == "a blank name"], tc.attrs),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(tc.want),
					},
				},
			})
		})
	}
}

func TestCostAlertAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	// As the API's command validator answers: a detail that names nothing, beside the field it refused.
	refused := fakeapi.Problem(http.StatusBadRequest, "validation_failed", "One or more validation errors occurred")
	refused.Body.(map[string]any)["errors"] = []any{map[string]any{
		"field": "condition.shiftDays", "reason": "A comparison this far back has no data yet.",
	}}
	api.FailNext(http.MethodPost, "/v1/cost-alerts", refused)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      costAlertConfig(api, "EC2 spike", 20, ""),
				ExpectError: regexp.MustCompile(`Failed to create cost alert(.|\n)*condition\.shift_days:\s+A\s+comparison\s+this\s+far\s+back`),
			},
			{Config: costAlertConfig(api, "EC2 spike", 20, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api),
						fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Unknown app"))
				},
				Config:      costAlertConfig(api, "EC2 surge", 20, ""),
				ExpectError: regexp.MustCompile(`Failed to update cost alert(.|\n)*Unknown\s+app`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, "/v1/cost-alerts/"+costAlertOnlyID(t, api),
						fakeapi.Problem(http.StatusForbidden, "forbidden", "Alerts are not in this plan"))
				},
				Config:      costAlertConfig(api, "EC2 spike", 20, ""),
				ExpectError: regexp.MustCompile(`Failed to read cost alert(.|\n)*Alerts\s+are\s+not\s+in\s+this\s+plan`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, "/v1/cost-alerts/"+costAlertOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "conflict", "Alert is evaluating"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete cost alert(.|\n)*Alert\s+is\s+evaluating`),
			},
		},
	})
}

// An update changing only the scale of the threshold has nothing to send, so the alert is read back
// rather than sent an empty update. A pause is an update like any other, sent alone with the ETag of
// the last read.
func TestCostAlertUpdateWithNothingToSendReadsBackAndAPauseCarriesTheVersion(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(threshold, attrs string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "Spend"
  type         = "cost"
  threshold    = { amount = %q }
  condition    = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = "cost" }
%s}
`, testWorkspace, threshold, attrs)
	}
	var readTag string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config("10", "")},
			{
				Config: config("10.00", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					func(*terraform.State) error {
						if sent := api.Requests(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api)); len(sent) != 0 {
							return fmt.Errorf("sent %d updates, want none", len(sent))
						}
						return nil
					},
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "threshold.amount", "10.00"),
				),
			},
			{
				PreConfig: func() { readTag = api.ETag("/v1/cost-alerts", costAlertOnlyID(t, api)) },
				Config:    config("10.00", "  is_enabled = false\n"),
				Check: func(*terraform.State) error {
					pause := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
					if string(pause.Raw) != `{"isEnabled":false}` {
						return fmt.Errorf("pause body = %s, want isEnabled alone", pause.Raw)
					}
					if got := pause.Header.Get("If-Match"); got == "" || got != readTag {
						return fmt.Errorf("pause sent If-Match %q, want the ETag of the last read %q", got, readTag)
					}
					return nil
				},
			},
		},
	})
}

// A token without viewCosts is answered an update with the status withheld, which is no pause.
func TestCostAlertUpdateAnsweringAWithheldStatusIsNotAPause(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConfig(api, "EC2 spike", 20, "")},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) { obj["status"] = "withheld" })
				},
				Config: costAlertConfig(api, "EC2 spend", 20, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "is_enabled", "true"),
				),
			},
		},
	})
}

// A filter edited outside Terraform no longer means the configured CQL, so a refresh takes the
// API's document into state and the plan shows an update, which writes the configuration back.
func TestCostAlertFilterChangedOutsideTerraformShowsInStateAndPlansAnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := costAlertConfig(api, "EC2 spike", 20, fmt.Sprintf("  filter = %q\n", costAlertQuery))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) {
						obj["filter"] = costAlertAWSStored
					})
				},
				RefreshState:       true,
				Check:              resource.TestCheckResourceAttr("costnative_cost_alert.a", "filter", costAlertAWSStored),
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{PostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_cost_alert.a", plancheck.ResourceActionUpdate),
				}},
			},
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "filter", costAlertQuery),
					costAlertStoredAs(t, api, costAlertStored),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if string(update.Raw) != `{"filter":"`+costAlertQuery+`"}` {
							return fmt.Errorf("update body = %s, want only the configured filter", update.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}

// A filter written as the JSON document is kept as written while it means the stored one.
func TestCostAlertJSONFilterInAnotherKeyOrderPlansNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	reordered := `[{"values":["Amazon EC2"],"operator":"In","field":"ServiceName"}]`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConfig(api, "EC2 spike", 20, fmt.Sprintf("  filter = %q\n", reordered)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "filter", reordered),
					costAlertStoredAs(t, api, costAlertStored),
				),
			},
		},
	})
}

func costAlertConditionConfig(api *fakeapi.Server, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "Any service up"
  type         = "cost"
%s}
`, testWorkspace, attrs)
}

// A condition on unit cost or margin sends the metric, label filter and scale it divides by, changes them
// in place, keeps them across the two measures, and a condition on cost clears them.
func TestCostAlertUnitCostIsSentChangedAndClearedByItsMeasure(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(measure, unitCost string) string {
		return costAlertConditionConfig(api, fmt.Sprintf(`  threshold = { percent = 20 }
  condition = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = %q }
`, measure)+unitCost)
	}
	const (
		address  = "costnative_cost_alert.a"
		metric   = "  unit_cost = { business_metric_id = \"bmt_requests\" }\n"
		labelled = "  unit_cost = { business_metric_id = \"bmt_requests\", label_filter = [{ key = \"region\", values = [\"eu\"] }] }\n"
		scaled   = "  unit_cost = { business_metric_id = \"bmt_requests\", label_filter = [{ key = \"region\", values = [\"eu\"] }], scale = 1000 }\n"
	)
	labels := []any{map[string]any{"key": "region", "values": []any{"eu"}}}
	unitCost := func(scale float64, labels any) map[string]any {
		return map[string]any{"businessMetricId": "bmt_requests", "scale": scale, "labelFilter": labels}
	}
	// updated checks the last update sent this unit cost alone, or beside a condition on the measure.
	updated := func(measure string, want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
			condition, sent := update.Body["condition"].(map[string]any)
			if sent != (measure != "") || (sent && condition["measure"] != measure) {
				return fmt.Errorf("update body = %s, want a condition on %q", update.Raw, measure)
			}
			if got, named := update.Body["unitCost"]; !named || !reflect.DeepEqual(got, want) {
				return fmt.Errorf("update body = %s, want unitCost %v", update.Raw, want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("unitCost", scaled),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "condition.measure", "unitCost"),
					resource.TestCheckResourceAttr(address, "unit_cost.business_metric_id", "bmt_requests"),
					resource.TestCheckResourceAttr(address, "unit_cost.label_filter.0.key", "region"),
					resource.TestCheckResourceAttr(address, "unit_cost.scale", "1000"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-alerts")
						if want := unitCost(1000, labels); !reflect.DeepEqual(create.Body["unitCost"], want) {
							return fmt.Errorf("create body = %s, want unitCost %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{ResourceName: address, ImportState: true, ImportStateVerify: true},
			{
				Config:           config("unitCost", labelled),
				ConfigPlanChecks: updatesInPlace(address),
				Check:            updated("", unitCost(1, labels)),
			},
			{
				Config:           config("grossMargin", scaled),
				ConfigPlanChecks: updatesInPlace(address),
				Check:            updated("grossMargin", unitCost(1000, labels)),
			},
			{
				Config:           config("grossMargin", metric),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "unit_cost.label_filter.#"),
					updated("", unitCost(1, nil)),
				),
			},
			{
				Config:           config("cost", ""),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "unit_cost.business_metric_id"),
					updated("cost", nil),
				),
			},
			{
				Config:           config("unitCost", metric),
				ConfigPlanChecks: updatesInPlace(address),
				Check:            updated("unitCost", unitCost(1, nil)),
			},
			{Config: config("unitCost", metric), PlanOnly: true},
		},
	})
}

// A condition on usage sends the one unit it counts, changes it in place, and gives it up with the measure, which
// brings the cost basis back.
func TestCostAlertUsageUnitIsSentChangedAndClearedByItsMeasure(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(measure string) string {
		return costAlertConditionConfig(api, fmt.Sprintf(`  threshold = { percent = 50 }
  condition = { rolling_days = 7, comparison_mode = "shiftDays", shift_days = 7, direction = "increases", measure = %s }
`, measure))
	}
	const (
		address = "costnative_cost_alert.a"
		tokens  = `"usage", usage_unit = "Tokens"`
		hours   = `"usage", usage_unit = "Hours"`
	)
	// sent checks the condition a request carried measures this, in this unit.
	sent := func(method, measure string, unit any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			at := "/v1/cost-alerts"
			if method == http.MethodPatch {
				at += "/" + costAlertOnlyID(t, api)
			}
			request := api.LastRequest(method, at)
			condition, _ := request.Body["condition"].(map[string]any)
			if got, named := condition["usageUnit"]; !named || got != unit || condition["measure"] != measure {
				return fmt.Errorf("%s body = %s, want %s in %v", method, request.Raw, measure, unit)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config(tokens),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "condition.usage_unit", "Tokens"),
					resource.TestCheckNoResourceAttr(address, "cost_basis"),
					sent(http.MethodPost, "usage", "Tokens"),
				),
			},
			{ResourceName: address, ImportState: true, ImportStateVerify: true},
			{
				Config:           config(hours),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "condition.usage_unit", "Hours"),
					sent(http.MethodPatch, "usage", "Hours"),
				),
			},
			{
				Config:           config(`"cost"`),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "condition.usage_unit"),
					resource.TestCheckResourceAttr(address, "cost_basis", "effective"),
					sent(http.MethodPatch, "cost", nil),
				),
			},
			{
				Config:           config(tokens),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "cost_basis"),
					sent(http.MethodPatch, "usage", "Tokens"),
				),
			},
			{Config: config(tokens), PlanOnly: true},
		},
	})
}

// Another kind is an update of the same alert, sent with its threshold and with nulls for the condition
// and the cost basis the new kind does not take.
func TestCostAlertKindChangesInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	const address = "costnative_cost_alert.a"
	coverage := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "Any service up"
  type         = "tagCoverage"
  threshold    = { percent = 80 }
}
`, testWorkspace)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConditionConfig(api, costAlertLevel+"  cost_basis = \"list\"\n")},
			{
				Config:           coverage,
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "threshold.percent", "80"),
					resource.TestCheckNoResourceAttr(address, "threshold.amount"),
					resource.TestCheckNoResourceAttr(address, "condition.measure"),
					resource.TestCheckNoResourceAttr(address, "cost_basis"),
					lastUpdate(t, api, "/v1/cost-alerts", map[string]any{
						"type": "tagCoverage", "threshold": map[string]any{"percent": float64(80)}, "condition": nil, "costBasis": nil,
					}),
				),
			},
			{Config: coverage, PlanOnly: true},
			{
				Config:           costAlertConditionConfig(api, costAlertLevel),
				ConfigPlanChecks: updatesInPlace(address),
				Check: lastUpdate(t, api, "/v1/cost-alerts", map[string]any{
					"type": "cost", "threshold": map[string]any{"amount": "20"}, "costBasis": "effective",
					"condition": map[string]any{
						"rollingDays": float64(7), "periodToDate": nil, "daysOfWeek": nil, "comparisonMode": "none", "shiftDays": nil,
						"comparisonFilter": nil, "direction": "increases", "measure": "cost", "usageUnit": nil,
					},
				}),
			},
			{Config: costAlertConditionConfig(api, costAlertLevel), PlanOnly: true},
		},
	})
}

// The unit alone changes on a margin that is compared, and the update sends the one unit.
func TestCostAlertThresholdUnitChangesInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	const address = "costnative_cost_alert.a"
	config := func(threshold string) string {
		return costAlertConditionConfig(api, `  threshold = { `+threshold+` }
  condition = { rolling_days = 30, comparison_mode = "sameDayLastMonth", direction = "decreases", measure = "grossMargin" }
  unit_cost = { business_metric_id = "bmt_revenue" }
`)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("percentage_points = 2.5"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "threshold.percentage_points", "2.5"),
					resource.TestCheckResourceAttr(address, "condition.comparison_mode", "sameDayLastMonth"),
				),
			},
			{ResourceName: address, ImportState: true, ImportStateVerify: true},
			{
				Config:           config("percent = 10"),
				ConfigPlanChecks: updatesInPlace(address),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "threshold.percentage_points"),
					lastUpdate(t, api, "/v1/cost-alerts", map[string]any{"threshold": map[string]any{"percent": float64(10)}}),
				),
			},
			{Config: config("percent = 10"), PlanOnly: true},
		},
	})
}

// A measure still unknown at plan leaves the metric it may need, or may not take, to the API.
func TestCostAlertUnitCostMeasureUnknownAtPlanIsLeftToTheAPI(t *testing.T) {
	t.Parallel()
	for name, unitCost := range map[string]string{
		"without a metric": "",
		"with a metric":    "  unit_cost = { business_metric_id = \"bmt_requests\" }\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeCostAlerts(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: costAlertConditionConfig(api, `  threshold = { amount = "0.002" }
  condition = { rolling_days = 7, comparison_mode = "none", direction = "increases", measure = terraform_data.m.output }
`+unitCost) + "resource \"terraform_data\" \"m\" {\n  input = \"unitCost\"\n}\n",
					PlanOnly:           true,
					ExpectNonEmptyPlan: true,
				}},
			})
		})
	}
}

// A window from the start of a period is sent and switched in place to a rolling window, whose update
// clears the period, since the API keeps each part of a condition an update leaves out.
func TestCostAlertToDateConditionIsSentAndSwitchedToARollingWindow(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	condition := func(window string) string {
		return costAlertConditionConfig(api, `  threshold = { percent = 20 }
  condition = {
    `+window+`
    direction = "increases"
    measure   = "cost"
  }
`)
	}
	sends := func(method string, window map[string]any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			path := "/v1/cost-alerts"
			if method == http.MethodPatch {
				path += "/" + costAlertOnlyID(t, api)
			}
			request := api.LastRequest(method, path)
			want := map[string]any{"direction": "increases", "measure": "cost"}
			maps.Copy(want, window)
			if !reflect.DeepEqual(request.Body["condition"], want) {
				return fmt.Errorf("%s body = %s, want condition %v", method, request.Raw, want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: condition("period_to_date = \"month\"\n    comparison_mode = \"previousPeriod\""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "condition.period_to_date", "month"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "condition.rolling_days"),
					sends(http.MethodPost, map[string]any{"periodToDate": "month", "comparisonMode": "previousPeriod"}),
				),
			},
			{
				Config: condition("rolling_days = 30\n    comparison_mode = \"sameDayLastMonth\""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "condition.rolling_days", "30"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "condition.period_to_date"),
					sends(http.MethodPatch, map[string]any{
						"rollingDays": float64(30), "comparisonMode": "sameDayLastMonth", "periodToDate": nil, "daysOfWeek": nil, "shiftDays": nil, "comparisonFilter": nil, "usageUnit": nil,
					}),
				),
			},
		},
	})
}

// An option is created at its default, changed alone in place, sent on a create that sets it, and back at its default when it leaves the configuration.
func TestCostAlertOptionIsSentAloneAndBackAtItsDefaultWhenItLeavesTheConfiguration(t *testing.T) {
	t.Parallel()
	for _, option := range []costAlertOption{
		{attribute: "include_unsettled_days", field: "includeUnsettledDays", unset: false, set: true},
		{attribute: "notify_on_recovery", field: "notifyOnRecovery", unset: false, set: true},
		{attribute: "consecutive_days", field: "consecutiveDays", unset: float64(1), set: float64(3)},
		{attribute: "is_enabled", field: "isEnabled", unset: true, set: false},
	} {
		t.Run(option.attribute, func(t *testing.T) {
			t.Parallel()
			testCostAlertOption(t, option)
		})
	}
}

// costAlertOption is a setting with a default, its two values as the API's JSON decodes.
type costAlertOption struct {
	attribute, field string
	unset, set       any
}

func testCostAlertOption(t *testing.T, option costAlertOption) {
	t.Helper()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	attribute, field := option.attribute, option.field
	unset, set := fmt.Sprint(option.unset), fmt.Sprint(option.set)
	updated := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
			if update.Body[field] != want || len(update.Body) != 1 {
				return fmt.Errorf("update body = %s, want %s %v alone", update.Raw, field, want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConditionConfig(api, costAlertRise),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", attribute, unset),
					func(*terraform.State) error {
						if create := api.LastRequest(http.MethodPost, "/v1/cost-alerts"); create.Body[field] != option.unset {
							return fmt.Errorf("create body = %s, want %s %v", create.Raw, field, option.unset)
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConditionConfig(api, costAlertRise+"  "+attribute+" = "+set+"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", attribute, set), updated(option.set)),
			},
			{
				ResourceName:      "costnative_cost_alert.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: costAlertConditionConfig(api, costAlertRise),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", attribute, unset), updated(option.unset)),
			},
			{Config: costAlertConditionConfig(api, costAlertRise+"  "+attribute+" = "+set+"\n"), Taint: []string{"costnative_cost_alert.a"},
				Check: func(*terraform.State) error {
					if create := api.LastRequest(http.MethodPost, "/v1/cost-alerts"); create.Body[field] != option.set {
						return fmt.Errorf("create body = %s, want %s", create.Raw, field)
					}
					return nil
				}},
		},
	})
}

// A condition, its grouping and a severity are sent as the contract spells them, changed in
// place, and the grouping removed with an empty list.
func TestCostAlertConditionGroupingAndSeverityAreSentAndChangedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	weekly := `  threshold = { percent = 20 }
  condition = {
    rolling_days    = 7
    comparison_mode = "shiftDays"
    shift_days      = %d
    direction       = "increases"
    measure         = "cost"
  }
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConditionConfig(api, fmt.Sprintf(weekly, 7)+"  group_by = [{ dimension = \"serviceName\" }]\n  severity = \"critical\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "condition.shift_days", "7"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "condition.days_of_week"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "group_by.0.dimension", "serviceName"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "severity", "critical"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-alerts")
						condition, _ := create.Body["condition"].(map[string]any)
						switch {
						case create.Body["type"] != "cost", create.Body["severity"] != "critical",
							condition["rollingDays"] != float64(7), condition["comparisonMode"] != "shiftDays",
							condition["shiftDays"] != float64(7), condition["measure"] != "cost",
							!reflect.DeepEqual(create.Body["groupBy"], []any{map[string]any{"dimension": "serviceName"}}):
							return fmt.Errorf("create body = %s", create.Raw)
						}
						if _, sent := condition["daysOfWeek"]; sent {
							return fmt.Errorf("create sent unset daysOfWeek: %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConditionConfig(api, fmt.Sprintf(weekly, 14)+"  severity = \"critical\"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "condition.shift_days", "14"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "group_by.#", "0"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						condition, _ := update.Body["condition"].(map[string]any)
						if !reflect.DeepEqual(update.Body["groupBy"], []any{}) || condition["shiftDays"] != float64(14) {
							return fmt.Errorf("update body = %s, want the new condition and an empty list of groupings", update.Raw)
						}
						for _, key := range []string{"severity", "name", "threshold", "type"} {
							if _, sent := update.Body[key]; sent {
								return fmt.Errorf("update sent unchanged %s: %s", key, update.Raw)
							}
						}
						return nil
					},
				),
			},
			{
				Config: costAlertConditionConfig(api, fmt.Sprintf(weekly, 14)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "severity", "warning"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if update.Body["severity"] != "warning" || len(update.Body) != 1 {
							return fmt.Errorf("update body = %s, want severity back to warning alone", update.Raw)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_cost_alert.a",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// group_by takes one dimension or none: an empty list, a list left out and a list emptied later all
// check one figure, and writing the empty list out plans nothing.
func TestCostAlertGroupByTakesOneDimensionOrNone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	condition := `  threshold = { percent = 20 }
  condition = {
    rolling_days    = 7
    comparison_mode = "previousPeriod"
    direction       = "increases"
    measure         = "cost"
  }
`
	groupedBy := func(count string, method string, want []any) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("costnative_cost_alert.a", "group_by.#", count),
			func(*terraform.State) error {
				path := "/v1/cost-alerts"
				if method == http.MethodPatch {
					path += "/" + costAlertOnlyID(t, api)
				}
				request := api.LastRequest(method, path)
				if !reflect.DeepEqual(request.Body["groupBy"], want) {
					return fmt.Errorf("%s body = %s, want groupBy %v", method, request.Raw, want)
				}
				if method == http.MethodPatch && len(request.Body) != 1 {
					return fmt.Errorf("update body = %s, want groupBy alone", request.Raw)
				}
				return nil
			},
		)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: costAlertConditionConfig(api, condition+"  group_by = []\n"),
				Check:  groupedBy("0", http.MethodPost, []any{}),
			},
			{Config: costAlertConditionConfig(api, condition), PlanOnly: true},
			{
				Config: costAlertConditionConfig(api, condition+"  group_by = [{ dimension = \"tag\", key = \"team\" }]\n"),
				Check:  groupedBy("1", http.MethodPatch, []any{map[string]any{"dimension": "tag", "key": "team"}}),
			},
			{
				Config: costAlertConditionConfig(
					api, condition+"  group_by = [{ dimension = \"serviceName\" }, { dimension = \"region\" }]\n",
				),
				ExpectError: regexp.MustCompile(`at most 1`),
			},
			{ResourceName: "costnative_cost_alert.a", ImportState: true, ImportStateVerify: true},
			{
				Config: costAlertConditionConfig(api, condition+"  group_by = []\n"),
				Check:  groupedBy("0", http.MethodPatch, []any{}),
			},
		},
	})
}

// An anomaly alert is sent with its grouping and a minimum increase of 0, which tells every value
// that stands out, and its minimum increase and grouping change in place.
func TestCostAlertAnomalyIsSentAtZeroAndChangedInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(amount, grouping string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "Teams standing out"
  type         = "anomaly"
  threshold    = { amount = %q }
  group_by     = %s
}
`, testWorkspace, amount, grouping)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("0", `[{ dimension = "tag", key = "team" }]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "type", "anomaly"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "threshold.amount", "0"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "group_by.0.key", "team"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-alerts")
						if create.Body["type"] != "anomaly" || !reflect.DeepEqual(create.Body["threshold"], map[string]any{"amount": "0"}) ||
							!reflect.DeepEqual(create.Body["groupBy"], []any{map[string]any{"dimension": "tag", "key": "team"}}) {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						if _, sent := create.Body["condition"]; sent {
							return fmt.Errorf("create sent a condition: %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: config("25", `[{ dimension = "subAccount" }]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "threshold.amount", "25"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "group_by.0.dimension", "subAccount"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if !reflect.DeepEqual(update.Body["threshold"], map[string]any{"amount": "25"}) ||
							!reflect.DeepEqual(update.Body["groupBy"], []any{map[string]any{"dimension": "subAccount"}}) {
							return fmt.Errorf("update body = %s, want the new minimum increase and grouping", update.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}

// A second filter written as CQL, which the API stores as its JSON document, and days of the week the API
// answers in another order, plan no change once applied.
func TestCostAlertSecondFilterAndDaysOfWeekAsConfiguredPlanNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := costAlertConditionConfig(api, fmt.Sprintf(`  filter    = %q
  threshold = { amount = "20" }
  condition = {
    rolling_days      = 7
    days_of_week      = ["saturday", "sunday"]
    comparison_mode   = "filter"
    comparison_filter = %q
    direction         = "increases"
    measure           = "cost"
  }
`, costAlertAWSQuery, costAlertQuery))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "condition.comparison_filter", costAlertQuery),
					resource.TestCheckTypeSetElemAttr("costnative_cost_alert.a", "condition.days_of_week.*", "saturday"),
					func(*terraform.State) error {
						stored, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api))
						condition, _ := stored["condition"].(map[string]any)
						if condition["comparisonFilter"] != costAlertStored {
							return fmt.Errorf("stored second filter = %v, want its JSON document", condition["comparisonFilter"])
						}
						return nil
					},
				),
			},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) {
						condition, _ := obj["condition"].(map[string]any)
						condition["daysOfWeek"] = []any{"sunday", "saturday"}
					})
				},
				Config:   config,
				PlanOnly: true,
			},
			// Applied, so the destroy carries the version the change outside Terraform made.
			{Config: config},
		},
	})
}

// An alert archived in the console plans nothing.
func TestCostAlertArchivedOutsideTerraformPlansNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := costAlertConfig(api, "Kept", 20, "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) {
						obj["isArchived"], obj["archivedAt"] = true, "2026-12-01T10:00:00Z"
					})
				},
				Config:   config,
				PlanOnly: true,
			},
			// Applied, so the destroy carries the version the change outside Terraform made.
			{Config: config},
		},
	})
}

// A saved filter is sent on create, left out of an edit that keeps it, and removed in place with
// a null.
func TestCostAlertSavedFilterIsSentKeptAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	scoped := costAlertConfig(api, "Scoped", 20, "  saved_filter_id = \"flt_ec2\"\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: scoped,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "saved_filter_id", "flt_ec2"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/cost-alerts")
						if create.Body["savedFilterId"] != "flt_ec2" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: scoped, PlanOnly: true},
			{
				Config: costAlertConfig(api, "Scoped, renamed", 20, "  saved_filter_id = \"flt_ec2\"\n"),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
					if _, sent := update.Body["savedFilterId"]; sent {
						return fmt.Errorf("a rename sent savedFilterId: %s", update.Raw)
					}
					return nil
				},
			},
			{
				Config: costAlertConfig(api, "Scoped, renamed", 20, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "saved_filter_id"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if !sentNull(update, "savedFilterId") {
							return fmt.Errorf("removing saved_filter_id sent %s, want it null", update.Raw)
						}
						return nil
					},
				),
			},
			{Config: costAlertConfig(api, "Scoped, renamed", 20, ""), PlanOnly: true},
		},
	})
}

// The note and the member of an alert's messages are sent on create, left out of an edit that keeps
// them, and cleared in place once they leave the configuration.
func TestCostAlertMessageNoteAndMemberAreSentKeptAndCleared(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	testMessageNoteAndMember(t, messageResource{
		address: "costnative_cost_alert.a", path: "/v1/cost-alerts", api: api,
		config: func(name, attrs string) string { return costAlertConfig(api, name, 20, attrs) },
		id:     func() string { return costAlertOnlyID(t, api) },
	})
}

func TestCostAlertCostBasisIsSentKeptChangedAndClearedToEffective(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	withCostBasis := func(name, basis string) string {
		attrs := ""
		if basis != "" {
			attrs = fmt.Sprintf("  cost_basis = %q\n", basis)
		}
		return costAlertConfig(api, name, 20, attrs)
	}
	stored := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			obj, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api))
			if obj["costBasis"] != want {
				return fmt.Errorf("stored cost basis = %v, want %v", obj["costBasis"], want)
			}
			return nil
		}
	}
	lastUpdate := func() map[string]any {
		return api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api)).Body
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: withCostBasis("Contracted", "contracted"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "cost_basis", "contracted"),
					stored("contracted"),
					func(*terraform.State) error {
						if create := api.LastRequest(http.MethodPost, "/v1/cost-alerts"); create.Body["costBasis"] != "contracted" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{Config: withCostBasis("Contracted", "contracted"), PlanOnly: true},
			{
				Config: withCostBasis("Contracted, renamed", "contracted"),
				Check: func(*terraform.State) error {
					if _, sent := lastUpdate()["costBasis"]; sent {
						return fmt.Errorf("a rename sent the cost basis: %v", lastUpdate())
					}
					return nil
				},
			},
			{
				Config: withCostBasis("Contracted, renamed", "list"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "cost_basis", "list"),
					stored("list"),
				),
			},
			{
				Config: withCostBasis("Contracted, renamed", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "cost_basis", "effective"),
					stored("effective"),
					func(*terraform.State) error {
						if basis := lastUpdate()["costBasis"]; basis != "effective" {
							return fmt.Errorf("removing cost_basis sent %v, want the default", lastUpdate())
						}
						return nil
					},
				),
			},
			{Config: withCostBasis("Contracted, renamed", ""), PlanOnly: true},
			{Config: withCostBasis("Contracted, renamed", "effective"), PlanOnly: true},
		},
	})
}

func TestCostAlertCostBasisChangedOutsideTerraformPlansItBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := costAlertConfig(api, "Spend", 20, "")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() {
					api.Update("/v1/cost-alerts", costAlertOnlyID(t, api), func(obj map[string]any) { obj["costBasis"] = "billed" })
				},
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "cost_basis", "effective"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if update.Body["costBasis"] != "effective" {
							return fmt.Errorf("the drift's correction sent %s, want the default cost basis", update.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}

// costAlertEvaluatedBefore makes Costnative evaluate the only alert just before the next request
// for method, as the evaluator does on its schedule: it stamps the evaluation, moves the
// status of an alert that is not paused, and with them the alert's version. It returns the version
// the evaluation leaves.
func costAlertEvaluatedBefore(t *testing.T, api *fakeapi.Server, method string) *string {
	t.Helper()
	id := costAlertOnlyID(t, api)
	var evaluatedTag string
	api.BeforeNext(method, "/v1/cost-alerts/"+id, func() {
		api.Update("/v1/cost-alerts", id, func(obj map[string]any) {
			obj["lastEvaluatedAt"] = "2026-10-05T12:00:00Z"
			obj["updatedAt"] = "2026-10-05T12:00:00Z"
			if obj["status"] != "paused" {
				obj["status"] = "firing"
			}
		})
		evaluatedTag = api.ETag("/v1/cost-alerts", id)
	})
	return &evaluatedTag
}

// An evaluation between Terraform's read and its write moves the alert's version but changes nothing
// Terraform manages, so an update, a pause and the destroy each apply on their one retry, which carries
// the version the evaluation left.
func TestCostAlertUpdateAndDeleteApplyOverABackgroundEvaluation(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	var evaluatedTag *string
	var deleted string
	sent := 0
	updates := func() []fakeapi.Request {
		return api.Requests(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
	}
	evaluated := func() {
		sent = len(updates())
		evaluatedTag = costAlertEvaluatedBefore(t, api, http.MethodPatch)
	}
	retried := func(*terraform.State) error {
		writes := updates()[sent:]
		if len(writes) != 2 {
			return fmt.Errorf("sent %d updates, want the refused one and one retry", len(writes))
		}
		if got := writes[1].Header.Get("If-Match"); got == "" || got != *evaluatedTag {
			return fmt.Errorf("retry sent If-Match %q, want the version the evaluation left %q", got, *evaluatedTag)
		}
		return nil
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConfig(api, "Spend", 10, "")},
			{PreConfig: evaluated, Config: costAlertConfig(api, "Renamed", 10, ""), Check: retried},
			{PreConfig: evaluated, Config: costAlertConfig(api, "Renamed", 10, "  is_enabled = false\n"), Check: retried},
			{
				PreConfig: func() {
					deleted = costAlertOnlyID(t, api)
					evaluatedTag = costAlertEvaluatedBefore(t, api, http.MethodDelete)
				},
				Config: api.ProviderBlock(),
				Check: func(*terraform.State) error {
					if ids := api.IDs("/v1/cost-alerts"); len(ids) != 0 {
						return fmt.Errorf("cost alerts = %v, want the destroy to delete it", ids)
					}
					deletes := api.Requests(http.MethodDelete, "/v1/cost-alerts/"+deleted)
					if len(deletes) != 2 {
						return fmt.Errorf("sent %d deletes, want the refused one and one retry", len(deletes))
					}
					if got := deletes[1].Header.Get("If-Match"); got == "" || got != *evaluatedTag {
						return fmt.Errorf("retry sent If-Match %q, want the version the evaluation left %q", got, *evaluatedTag)
					}
					return nil
				},
			},
		},
	})
}

// An edit to what Terraform manages still stops the apply when an evaluation lands beside it, and
// an evaluation landing again before the retry stops it too: the write is retried once, not looped.
func TestCostAlertChangedOutsideTerraformStillRefusesBesideABackgroundEvaluation(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	refused := regexp.MustCompile(`Cost alert changed outside Terraform`)
	editedBefore := func(method string, percent float64) func() {
		return func() {
			id := costAlertOnlyID(t, api)
			api.BeforeNext(method, "/v1/cost-alerts/"+id, func() {
				api.Update("/v1/cost-alerts", id, func(obj map[string]any) {
					obj["threshold"] = storedThreshold(map[string]any{"percent": percent})
					obj["lastEvaluatedAt"] = "2026-10-05T12:00:00Z"
				})
			})
		}
	}
	var patches int
	countPatches := func() int { return len(api.Requests(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConfig(api, "Spend", 10, "")},
			{
				PreConfig: func() {
					patches = countPatches()
					editedBefore(http.MethodPatch, 25)()
				},
				Config:      costAlertConfig(api, "Renamed", 10, ""),
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if sent := countPatches() - patches; sent != 1 {
						t.Errorf("sent %d updates over the edit, want the refused one alone", sent)
					}
					if obj, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api)); obj["name"] != "Spend" ||
						!reflect.DeepEqual(obj["threshold"], storedThreshold(map[string]any{"percent": float64(25)})) {
						t.Errorf("alert = %v, want the edit kept and the update not applied", obj)
					}
					patches = countPatches()
					costAlertEvaluatedBefore(t, api, http.MethodPatch)
					costAlertEvaluatedBefore(t, api, http.MethodPatch)
				},
				Config:      costAlertConfig(api, "Renamed", 10, ""),
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if sent := countPatches() - patches; sent != 2 {
						t.Errorf("sent %d updates over two evaluations, want the refused one and one retry", sent)
					}
					editedBefore(http.MethodDelete, 30)()
				},
				Config:      api.ProviderBlock(),
				ExpectError: refused,
			},
			{
				PreConfig: func() {
					if ids := api.IDs("/v1/cost-alerts"); len(ids) != 1 {
						t.Errorf("cost alerts = %v, want the refused destroy to keep it", ids)
					}
				},
				Config: api.ProviderBlock(),
			},
		},
	})
}

// An alert deleted elsewhere after its destroy was refused as stale is gone when read again, so the
// destroy succeeds rather than retrying or reporting a change.
func TestCostAlertDestroyRefusedAsStaleSucceedsWhenTheAlertIsGone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	var deleted string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: costAlertConfig(api, "Spend", 10, "")},
			{
				PreConfig: func() {
					deleted = costAlertOnlyID(t, api)
					api.FailNext(http.MethodDelete, "/v1/cost-alerts/"+deleted,
						fakeapi.Problem(http.StatusPreconditionFailed, "precondition_failed", "The resource changed since it was read"))
					api.BeforeNext(http.MethodDelete, "/v1/cost-alerts/"+deleted, func() { api.Remove("/v1/cost-alerts", deleted) })
				},
				Config: api.ProviderBlock(),
				Check: func(*terraform.State) error {
					if deletes := api.Requests(http.MethodDelete, "/v1/cost-alerts/"+deleted); len(deletes) != 1 {
						return fmt.Errorf("sent %d deletes, want the refused one alone", len(deletes))
					}
					return nil
				},
			},
		},
	})
}

// costAlertEvaluationWrites is what an evaluation writes to an alert, field by field. None of it is an
// attribute.
var costAlertEvaluationWrites = map[string]func(obj map[string]any){
	"status":          func(obj map[string]any) { obj["status"] = "firing" },
	"lastEvaluatedAt": func(obj map[string]any) { obj["lastEvaluatedAt"] = "2026-10-05T12:00:00Z" },
	"updatedAt":       func(obj map[string]any) { obj["updatedAt"] = "2026-10-05T12:00:00Z" },
}

// A stale destroy is retried over a change to any one field an evaluation writes, and refused
// over a change to any other attribute the API returns, even with a whole evaluation landing beside
// it. Every attribute of the resource must be listed here, so a new one is classified before it
// ships.
func TestCostAlertStaleDestroyIsRetriedOnlyOverWhatAnEvaluationWrites(t *testing.T) {
	t.Parallel()
	edits := map[string]func(obj map[string]any){
		"name":                        func(obj map[string]any) { obj["name"] = "Edited elsewhere" },
		"type":                        func(obj map[string]any) { obj["type"] = "tagCoverage" },
		"threshold":                   func(obj map[string]any) { obj["threshold"] = storedThreshold(map[string]any{"percent": 25}) },
		"min_amount":                  func(obj map[string]any) { obj["minAmount"] = "5.00000000" },
		"connection_ids":              func(obj map[string]any) { obj["connectionIds"] = []any{costAlertConnection} },
		"filter":                      func(obj map[string]any) { obj["filter"] = costAlertStored },
		"channel_ids":                 func(obj map[string]any) { obj["channelIds"] = []any{costAlertChannel} },
		"evaluation_interval_minutes": func(obj map[string]any) { obj["evaluationIntervalMinutes"] = 1440 },
		"is_enabled":                  func(obj map[string]any) { obj["isEnabled"] = false },
		"created_at":                  func(obj map[string]any) { obj["createdAt"] = "2026-09-01T09:00:00Z" },
		"condition": func(obj map[string]any) {
			obj["condition"] = storedCondition(map[string]any{"periodToDate": "month", "comparisonMode": "previousPeriod", "direction": "increases", "measure": "cost"})
		},
		"group_by": func(obj map[string]any) { obj["groupBy"] = []any{map[string]any{"dimension": "serviceName"}} },
		"severity": func(obj map[string]any) { obj["severity"] = "critical" },
		"unit_cost": func(obj map[string]any) {
			obj["unitCost"] = map[string]any{"businessMetricId": "bmt_0000000000000000000005", "scale": 1, "labelFilter": nil}
		},
		"saved_filter_id":        func(obj map[string]any) { obj["savedFilterId"] = "flt_0000000000000000000003" },
		"cost_basis":             func(obj map[string]any) { obj["costBasis"] = "list" },
		"include_unsettled_days": func(obj map[string]any) { obj["includeUnsettledDays"] = true },
		"notify_on_recovery":     func(obj map[string]any) { obj["notifyOnRecovery"] = true },
		"consecutive_days":       func(obj map[string]any) { obj["consecutiveDays"] = 3 },
		"new_value_days":         func(obj map[string]any) { obj["newValueDays"] = 30 },
		"min_spend":              func(obj map[string]any) { obj["minSpend"] = "250.00000000" },
		"message_note":           func(obj map[string]any) { obj["messageNote"] = "Ask Platform first" },
		"notify_user_id":         func(obj map[string]any) { obj["notifyUserId"] = "usr_0000000000000000000006" },
		"blocks": func(obj map[string]any) {
			obj["blocks"] = []any{map[string]any{"type": "topGroups", "limit": 5, "groupBy": []any{map[string]any{"dimension": "region"}}}}
		},
	}
	// The read again addresses the alert by its ID, and no alert changes its workspace.
	unread := []string{"id", "workspace_id"}
	requireEveryAttributeListed(t, resources.CostAlertResourceModel{}, edits, nil, unread)

	refused := regexp.MustCompile(`Cost alert changed outside Terraform`)
	for attribute, edit := range edits {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeCostAlerts(api)
			destroyChangedBefore(t, api, "/v1/cost-alerts", costAlertConfig(api, "Spend", 10, ""), func(obj map[string]any) {
				for _, evaluation := range costAlertEvaluationWrites {
					evaluation(obj)
				}
				edit(obj)
			}, refused)
		})
	}
	for field, evaluation := range costAlertEvaluationWrites {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			fakeCostAlerts(api)
			destroyChangedBefore(t, api, "/v1/cost-alerts", costAlertConfig(api, "Spend", 10, ""), evaluation, nil)
		})
	}
}

func TestCostAlertBlocksAreSentKeptChangedAndRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	withBlocks := func(name, blocks string) string {
		return costAlertConfig(api, name, 20, blocks)
	}
	twoBlocks := `  blocks = [
    { type = "topGroups", group_by = [{ dimension = "serviceName" }] },
    { type = "changes", limit = 20, group_by = [{ dimension = "region" }], direction = "increases" },
  ]
`
	oneBlock := `  blocks = [{ type = "topGroups", limit = 10, group_by = [{ dimension = "region" }] }]
`
	stored := func(kinds ...string) resource.TestCheckFunc {
		return func(*terraform.State) error {
			obj, _ := api.Get("/v1/cost-alerts", costAlertOnlyID(t, api))
			blocks, _ := obj["blocks"].([]any)
			if len(blocks) != len(kinds) {
				return fmt.Errorf("stored blocks = %v, want %v", obj["blocks"], kinds)
			}
			for i, kind := range kinds {
				if blocks[i].(map[string]any)["type"] != kind {
					return fmt.Errorf("stored blocks = %v, want %v", obj["blocks"], kinds)
				}
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: withBlocks("Spend", twoBlocks),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.#", "2"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.limit", "20"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.0.limit", "5"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "blocks.0.direction"),
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "blocks.0.min_amount"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.layout", "tree"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.min_amount", "0"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.min_percent", "0"),
					stored("topGroups", "changes"),
				),
			},
			// The API fills each block's defaults; the configuration that left them out plans nothing.
			{Config: withBlocks("Spend", twoBlocks), PlanOnly: true},
			// An option taken out of the configuration goes back to its default.
			{
				Config: withBlocks("Spend", strings.Replace(twoBlocks, "limit = 20, ", "", 1)),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.limit", "10"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.1.direction", "increases"),
				),
			},
			{
				Config: withBlocks("Spend", oneBlock),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.#", "1"),
					resource.TestCheckResourceAttr("costnative_cost_alert.a", "blocks.0.limit", "10"),
					stored("topGroups"),
				),
			},
			{
				Config: withBlocks("Spend", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("costnative_cost_alert.a", "blocks.#"),
					stored(),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
						if blocks, listed := update.Body["blocks"].([]any); !listed || len(blocks) != 0 {
							return fmt.Errorf("removing the blocks sent %s, want an empty list", update.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: withBlocks("Spend, renamed", ""),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, "/v1/cost-alerts/"+costAlertOnlyID(t, api))
					if _, sent := update.Body["blocks"]; sent {
						return fmt.Errorf("a rename of an alert without blocks sent blocks: %s", update.Raw)
					}
					return nil
				},
			},
		},
	})
}

func TestCostAlertBlocksTheAPIRefusesAreRefusedAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)

	for blocks, refusal := range map[string]string{
		`[{ type = "text", group_by = [{ dimension = "serviceName" }] }]`: `value must be one of`,
		`[{ type = "topGroups" }]`: `attribute "group_by" is required`,
		`[{ type = "topGroups", limit = 21, group_by = [{ dimension = "serviceName" }] }]`:                   `must be between 5 and 20`,
		`[{ type = "topGroups", direction = "both", group_by = [{ dimension = "serviceName" }] }]`:           `A topGroups block takes no direction`,
		`[{ type = "changes", group_by = [{ dimension = "tag" }] }]`:                                         `Invalid grouping`,
		`[` + strings.Repeat(`{ type = "topGroups", group_by = [{ dimension = "serviceName" }] },`, 4) + `]`: `at most 3`,
	} {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config:      costAlertConfig(api, "Spend", 20, "  blocks = "+blocks+"\n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(strings.ReplaceAll(regexp.QuoteMeta(refusal), " ", `\s+`)),
			}},
		})
	}
}

// An alert's top groups block takes one grouping fewer than its changes block, so the size both
// kinds share in the schema cannot hold it.
func TestCostAlertBlockGroupingsAreHeldToTheirKindAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeCostAlerts(api)
	config := func(kind string, groupings int) string {
		slots := []string{"provider", "serviceName", "region", "subAccount", "chargeCategory"}[:groupings]
		return costAlertConfig(api, "Spend", 20, fmt.Sprintf("  blocks = [{ type = %q, group_by = [{ dimension = \"%s\" }] }]\n",
			kind, strings.Join(slots, `" }, { dimension = "`)))
	}

	for kind, most := range map[string]int{"topGroups": 3, "changes": 4} {
		t.Run(fmt.Sprintf("%d groupings of a %s block", most, kind), func(t *testing.T) {
			t.Parallel()
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps:                    []resource.TestStep{{Config: config(kind, most), PlanOnly: true, ExpectNonEmptyPlan: true}},
			})
		})
	}
	refusedAtPlan(t, api, map[string]refusedConfig{
		"4 groupings of a topGroups block": {config("topGroups", 4), "A topGroups block groups by at most 3 dimensions"},
		"5 groupings of a changes block":   {config("changes", 5), "at most 4 elements"},
	})
}
