package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	schedulePath      = "/v1/report-schedules"
	scheduleAddress   = "costnative_report_schedule.s"
	scheduleReport    = "crp_0000000000000000000001"
	scheduleDashboard = "dsh_0000000000000000000001"
	scheduleChannel   = "app_0000000000000000000001"
)

// scheduleZones are the zones the fake knows. The API trims a zone and finds it whatever its
// case, storing its own spelling, and an alias such as US/Eastern is its own id there.
var scheduleZones = []string{"Europe/Berlin", "America/New_York", "US/Eastern"}

func scheduleZone(v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	for _, zone := range scheduleZones {
		if strings.EqualFold(zone, strings.TrimSpace(s)) {
			return zone
		}
	}
	return s
}

// scheduleFake serves /v1/report-schedules as the API does: the workspace's zone and 9 o'clock fill
// what a create leaves out, Monday and the first fill a weekly and a monthly schedule's day, and each
// channel is stored once.
func scheduleFake(api *fakeapi.Server) {
	fillDays := func(obj map[string]any) {
		switch obj["frequency"] {
		case "weekly":
			if obj["dayOfWeek"] == nil {
				obj["dayOfWeek"] = "monday"
			}
			obj["dayOfMonth"], obj["weekOfMonth"] = nil, nil
		case "monthly":
			if obj["weekOfMonth"] == nil {
				obj["dayOfWeek"] = nil
				if obj["dayOfMonth"] == nil {
					obj["dayOfMonth"] = 1
				}
			}
		default:
			obj["dayOfWeek"], obj["dayOfMonth"], obj["weekOfMonth"] = nil, nil, nil
		}
	}
	api.Collection(schedulePath, fakeapi.Collection{
		IDPrefix:  "crs_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{
				"deliveryHour": 9, "timeZone": "Europe/Berlin", "isEnabled": true, "createdAt": "2026-10-01T09:30:00Z",
			}
			fakeapi.Merge(obj, body)
			obj["name"], obj["timeZone"] = trimmed(obj["name"]), scheduleZone(obj["timeZone"])
			obj["channelIds"], obj["blocks"] = distinctApps(obj["channelIds"]), storedBlocks(obj["blocks"])
			fillDays(obj)
			return obj
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			obj["name"], obj["timeZone"] = trimmed(obj["name"]), scheduleZone(obj["timeZone"])
			obj["channelIds"] = distinctApps(obj["channelIds"])
			if blocks, sent := body["blocks"]; sent {
				obj["blocks"] = storedBlocks(blocks)
			}
			// A day of the month takes the place of a stored week, and a week that of a stored day.
			if body["dayOfMonth"] != nil {
				obj["weekOfMonth"] = nil
			}
			if body["weekOfMonth"] != nil {
				obj["dayOfMonth"] = nil
			}
			fillDays(obj)
		},
	})
}

// storedBlocks is a schedule's blocks as the API stores and answers them: every option the kind takes
// filled with its default, and amounts with eight decimals.
func storedBlocks(sent any) any {
	blocks, _ := sent.([]any)
	stored := make([]any, 0, len(blocks))
	for _, b := range blocks {
		block := map[string]any{"groupBy": []any{}}
		for k, v := range b.(map[string]any) {
			block[k] = v
		}
		switch block["type"] {
		case "topGroups":
			if _, ok := block["limit"]; !ok {
				block["limit"] = float64(5)
			}
		case "changes":
			defaults := map[string]any{"limit": float64(10), "direction": "both", "layout": "tree", "minAmount": "0", "minPercent": float64(0)}
			for k, v := range defaults {
				if _, ok := block[k]; !ok {
					block[k] = v
				}
			}
			block["minAmount"] = eightDecimals(block["minAmount"])
		}
		if text, ok := block["text"].(string); ok {
			block["text"] = storedLineBreaks.Replace(text)
		}
		stored = append(stored, block)
	}
	return stored
}

// storedLineBreaks is every line break the API reads, stored as \n.
var storedLineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\f", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

// distinctApps is a list of channel IDs as the API stores it: each once, in the order first sent.
func distinctApps(sent any) any {
	apps, ok := sent.([]any)
	if !ok {
		return sent
	}
	stored := []any{}
	for _, app := range apps {
		if !slices.Contains(stored, app) {
			stored = append(stored, app)
		}
	}
	return stored
}

// scheduleConfig is a weekly schedule of a cost report with attributes beside it, one per line.
func scheduleConfig(api *fakeapi.Server, extra string) string {
	return scheduleConfigOf(api, "weekly", extra)
}

func scheduleConfigOf(api *fakeapi.Server, frequency, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_report_schedule" "s" {
  workspace_id   = %q
  cost_report_id = %q
  name           = "Weekly spend"
  frequency  = %q
  channel_ids    = [%q]
%s}
`, testWorkspace, scheduleReport, frequency, scheduleChannel, extra)
}

// dashboardScheduleConfig is scheduleConfig for a dashboard.
func dashboardScheduleConfig(api *fakeapi.Server, extra string) string {
	return strings.Replace(scheduleConfig(api, extra),
		fmt.Sprintf("cost_report_id = %q", scheduleReport), fmt.Sprintf("dashboard_id   = %q", scheduleDashboard), 1)
}

// scheduleBlocks is a block of three kinds, the changes one leaving out what the API fills.
const scheduleBlocks = `  blocks = [
    { type = "summary" },
    { type = "changes", group_by = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }], min_amount = "25.5", min_percent = 12.5 },
    { type = "text", text = "Spend for {report}" },
  ]
`

func TestReportScheduleLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: scheduleConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scheduleAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(scheduleAddress, "delivery_hour", "9"),
					resource.TestCheckResourceAttr(scheduleAddress, "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr(scheduleAddress, "is_enabled", "true"),
					resource.TestCheckNoResourceAttr(scheduleAddress, "dashboard_id"),
					resource.TestCheckNoResourceAttr(scheduleAddress, "day_of_week"),
					resource.TestCheckTypeSetElemAttr(scheduleAddress, "channel_ids.*", scheduleChannel),
					resource.TestMatchResourceAttr(scheduleAddress, "id", regexp.MustCompile(`^crs_.{22}$`)),
					func(*terraform.State) error {
						want := map[string]any{
							"workspaceId": testWorkspace, "costReportId": scheduleReport, "name": "Weekly spend", "frequency": "weekly",
							"channelIds": []any{scheduleChannel}, "deliveryHour": 9, "isEnabled": true,
						}
						if create := api.LastRequest(http.MethodPost, schedulePath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: scheduleConfig(api, "  delivery_hour = 7\n  is_enabled = false\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(scheduleAddress, plancheck.ResourceActionUpdate),
				}},
				// The pause is a part of the one update.
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, schedulePath+"/"+onlyID(t, api, schedulePath))
					if want := map[string]any{"deliveryHour": 7, "isEnabled": false}; fmt.Sprint(update.Body) != fmt.Sprint(want) {
						return fmt.Errorf("update body = %s, want only %v", update.Raw, want)
					}
					if got := writes(api); len(got) != 2 {
						return fmt.Errorf("writes = %v, want one create and one update", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(schedulePath); len(ids) != 0 {
				return fmt.Errorf("report schedules left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// A schedule created paused never has a delivery planned, so the create itself says so.
func TestReportScheduleIsCreatedPaused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: scheduleConfig(api, "  is_enabled = false\n"),
			Check: func(*terraform.State) error {
				if create := api.LastRequest(http.MethodPost, schedulePath); create.Body["isEnabled"] != false {
					return fmt.Errorf("create body = %s", create.Raw)
				}
				if got := writes(api); len(got) != 1 {
					return fmt.Errorf("writes = %v, want the create alone", got)
				}
				return nil
			},
		}},
	})
}

func TestReportScheduleOfAnotherObjectIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	replaced := func(config string) resource.TestStep {
		return resource.TestStep{
			Config: config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(scheduleAddress, plancheck.ResourceActionDestroyBeforeCreate),
			}},
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: scheduleConfig(api, "")},
			replaced(strings.Replace(scheduleConfig(api, ""), scheduleReport, "crp_0000000000000000000002", 1)),
			replaced(dashboardScheduleConfig(api, "")),
			{
				Config: dashboardScheduleConfig(api, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					storedField(t, api, schedulePath, "dashboardId", scheduleDashboard),
					storedField(t, api, schedulePath, "costReportId", nil),
					resource.TestCheckNoResourceAttr(scheduleAddress, "cost_report_id"),
				),
			},
		},
	})
}

// A day and blocks are imported as a configuration that leaves out their defaults spells them.
func TestReportScheduleIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	const id = "crs_0000000000000000000099"
	stored := map[string]any{
		"name": "Weekly spend", "frequency": "weekly", "deliveryHour": 9, "timeZone": "Europe/Berlin", "isEnabled": true,
		"channelIds": []any{scheduleChannel}, "dayOfWeek": "monday", "createdAt": "2026-10-01T09:30:00Z",
	}
	t.Run("a report", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		scheduleFake(api)
		api.PutIn(schedulePath, testWorkspace, id, stored)
		api.Update(schedulePath, id, func(obj map[string]any) {
			obj["costReportId"] = scheduleReport
			obj["blocks"] = storedBlocks([]any{
				map[string]any{"type": "summary"},
				map[string]any{
					"type": "changes", "minAmount": "25.5", "minPercent": 12.5,
					"groupBy": []any{map[string]any{"dimension": "serviceName"}, map[string]any{"dimension": "tag", "key": "team"}},
				},
				map[string]any{"type": "text", "text": "Spend for {report}"},
			})
		})
		testImport(t, imported{address: scheduleAddress, config: scheduleConfig(api, scheduleBlocks+"  time_zone = \"Europe/Berlin\"\n"), id: id})
	})
	t.Run("a dashboard", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		scheduleFake(api)
		api.PutIn(schedulePath, testWorkspace, id, stored)
		api.Update(schedulePath, id, func(obj map[string]any) { obj["dashboardId"] = scheduleDashboard })
		testImport(t, imported{address: scheduleAddress, config: dashboardScheduleConfig(api, ""), id: id})
	})
}

func TestReportScheduleWithoutAnArgumentReturnsToItsDefault(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		frequency, with, field string
		want                   any
	}{
		"the hour":            {"weekly", "  delivery_hour = 17\n", "deliveryHour", 9},
		"a pause":             {"weekly", "  is_enabled = false\n", "isEnabled", true},
		"the weekday":         {"weekly", "  day_of_week = \"wednesday\"\n", "dayOfWeek", "monday"},
		"the day of a month":  {"monthly", "  day_of_month = 15\n", "dayOfMonth", 1},
		"the week of a month": {"monthly", "  day_of_week = \"tuesday\"\n  week_of_month = \"first\"\n", "weekOfMonth", nil},
		"the blocks":          {"weekly", scheduleBlocks, "blocks", []any{}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			scheduleFake(api)
			testRemoval(t, removal{
				with:    scheduleConfigOf(api, c.frequency, c.with),
				without: scheduleConfigOf(api, c.frequency, ""),
				reset:   storedField(t, api, schedulePath, c.field, c.want),
			})
		})
	}
}

// The zone a schedule was created with stays when the argument goes, and one written in another
// spelling than the API's plans nothing.
func TestReportScheduleKeepsItsZone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: scheduleConfig(api, "  time_zone = \" america/new_york \"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scheduleAddress, "time_zone", " america/new_york "),
					storedField(t, api, schedulePath, "timeZone", "America/New_York"),
				),
			},
			{Config: scheduleConfig(api, "  time_zone = \" america/new_york \"\n"), PlanOnly: true},
			{Config: scheduleConfig(api, ""), PlanOnly: true},
		},
	})
}

func TestReportScheduleBlocksRoundTrip(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: scheduleConfig(api, scheduleBlocks),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(scheduleAddress, "blocks.1.min_amount", "25.5"),
					resource.TestCheckResourceAttr(scheduleAddress, "blocks.1.min_percent", "12.5"),
					resource.TestCheckResourceAttr(scheduleAddress, "blocks.1.limit", "10"),
					resource.TestCheckResourceAttr(scheduleAddress, "blocks.1.direction", "both"),
					resource.TestCheckNoResourceAttr(scheduleAddress, "blocks.0.limit"),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, schedulePath)
						want := []any{
							map[string]any{"type": "summary"},
							map[string]any{
								"type": "changes", "minAmount": "25.5", "minPercent": 12.5, "limit": 10, "direction": "both", "layout": "tree",
								"groupBy": []any{map[string]any{"dimension": "serviceName"}, map[string]any{"dimension": "tag", "key": "team"}},
							},
							map[string]any{"type": "text", "text": "Spend for {report}"},
						}
						if fmt.Sprint(create.Body["blocks"]) != fmt.Sprint(want) {
							return fmt.Errorf("create sent blocks %v, want %v", create.Body["blocks"], want)
						}
						return nil
					},
				),
			},
			{Config: scheduleConfig(api, scheduleBlocks), PlanOnly: true},
			{
				// Every line break the API reads as one is stored as \n, and the configured ones stay.
				Config: scheduleConfig(api, `  blocks = [{ type = "text", text = "a\r\nb\rc\u000cd\u0085e\u2028f\u2029g" }]`+"\n"),
				Check:  resource.TestCheckResourceAttr(scheduleAddress, "blocks.0.text", "a\r\nb\rc\fd\u0085e\u2028f\u2029g"),
			},
			{Config: scheduleConfig(api, `  blocks = [{ type = "text", text = "a\r\nb\rc\u000cd\u0085e\u2028f\u2029g" }]`+"\n"), PlanOnly: true},
		},
	})
}

// A block naming a savings view needs a capability of its own, so an update of anything else leaves
// the blocks out.
func TestReportScheduleSendsASavingsBlockOnlyWhenItChanges(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	block := func(view string) string {
		return fmt.Sprintf("  blocks = [{ type = \"savings\", savings_view_id = %q }]\n", view)
	}
	const first, second = "svw_0000000000000000000001", "svw_0000000000000000000002"
	sent := func(want any) resource.TestCheckFunc {
		return func(*terraform.State) error {
			update := api.LastRequest(http.MethodPatch, schedulePath+"/"+onlyID(t, api, schedulePath))
			if fmt.Sprint(update.Body["blocks"]) != fmt.Sprint(want) {
				return fmt.Errorf("update body = %s, want blocks %v", update.Raw, want)
			}
			return nil
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: scheduleConfig(api, block(first))},
			{Config: scheduleConfig(api, block(first)+"  delivery_hour = 7\n"), Check: sent(nil)},
			{
				Config: scheduleConfig(api, block(second)+"  delivery_hour = 7\n"),
				Check:  sent([]any{map[string]any{"type": "savings", "savingsViewId": second}}),
			},
		},
	})
}

func TestReportScheduleMonthlyDaysMoveInPlace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	step := func(frequency, extra string, weekday, day, week any) resource.TestStep {
		return resource.TestStep{
			Config: scheduleConfigOf(api, frequency, extra),
			Check: resource.ComposeAggregateTestCheckFunc(
				storedField(t, api, schedulePath, "dayOfWeek", weekday),
				storedField(t, api, schedulePath, "dayOfMonth", day),
				storedField(t, api, schedulePath, "weekOfMonth", week),
				func(*terraform.State) error {
					if creates := api.Requests(http.MethodPost, schedulePath); len(creates) != 1 {
						return fmt.Errorf("creates = %d, want the schedule changed in place", len(creates))
					}
					return nil
				},
			),
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			step("monthly", "  day_of_week = \"tuesday\"\n  week_of_month = \"first\"\n", "tuesday", nil, "first"),
			step("monthly", "  day_of_month = 15\n", nil, 15, nil),
			step("monthly", "  day_of_week = \"friday\"\n  week_of_month = \"last\"\n", "friday", nil, "last"),
			step("monthly", "", nil, 1, nil),
			step("weekly", "", "monday", nil, nil),
			step("onDemand", "", nil, nil, nil),
		},
	})
}

func TestReportScheduleDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: scheduleConfig(api, "")},
			{
				PreConfig: func() { api.Remove(schedulePath, onlyID(t, api, schedulePath)) },
				Config:    scheduleConfig(api, ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(scheduleAddress, plancheck.ResourceActionCreate),
				}},
			},
			{
				// A deletion that races another one has nothing left to do.
				PreConfig: func() {
					id := onlyID(t, api, schedulePath)
					api.BeforeNext(http.MethodDelete, schedulePath+"/"+id, func() { api.Remove(schedulePath, id) })
				},
				Config: api.ProviderBlock(),
			},
		},
	})
}

// Each delivery moves the schedule's version and nothing Terraform manages, so an update and a destroy
// that meet a report just sent apply on one retry. A change to the schedule itself is refused, and kept.
func TestReportScheduleWritesAreRetriedOverAVersionOnlyADeliveryMoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	var object string
	movedBy := func(method string, change func(obj map[string]any)) func() {
		return func() {
			id := onlyID(t, api, schedulePath)
			object = schedulePath + "/" + id
			api.BeforeNext(method, object, func() { api.Update(schedulePath, id, change) })
		}
	}
	delivered := func(obj map[string]any) { obj["lastSentAt"] = "2026-10-05T07:00:00Z" }
	sent := func(method string, want int) error {
		if got := len(api.Requests(method, object)); got != want {
			return fmt.Errorf("sent %d %s, want %d", got, method, want)
		}
		return nil
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: scheduleConfig(api, "")},
			{
				PreConfig: movedBy(http.MethodPatch, delivered),
				Config:    scheduleConfig(api, "  delivery_hour = 11\n"),
				Check:     func(*terraform.State) error { return sent(http.MethodPatch, 2) },
			},
			{
				PreConfig:   movedBy(http.MethodDelete, func(obj map[string]any) { obj["name"] = "Renamed in the console" }),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile("Report schedule changed outside Terraform"),
			},
			{
				PreConfig: func() {
					if err := sent(http.MethodDelete, 1); err != nil {
						t.Error(err)
					}
					movedBy(http.MethodDelete, delivered)()
				},
				Config: api.ProviderBlock(),
				Check:  func(*terraform.State) error { return sent(http.MethodDelete, 3) },
			},
		},
	})
}

func TestReportScheduleAPIErrorsSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	fail := func(method, detail string) func() {
		return func() {
			path := schedulePath
			if method != http.MethodPost {
				path += "/" + onlyID(t, api, schedulePath)
			}
			api.FailNext(method, path, fakeapi.Problem(http.StatusBadRequest, "Validation", detail))
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   fail(http.MethodPost, "The time zone is unknown"),
				Config:      scheduleConfig(api, ""),
				ExpectError: regexp.MustCompile(`Failed to create report schedule(.|\n)*The\s+time\s+zone\s+is\s+unknown`),
			},
			{Config: scheduleConfig(api, "")},
			{
				PreConfig:   fail(http.MethodPatch, "The channel is not found"),
				Config:      scheduleConfig(api, "  delivery_hour = 7\n"),
				ExpectError: regexp.MustCompile(`Failed to update report schedule(.|\n)*The\s+channel\s+is\s+not\s+found`),
			},
		},
	})
}

func TestReportScheduleRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	scheduleFake(api)
	weekly := func(extra string) string { return scheduleConfig(api, "  "+extra+"\n") }
	monthly := func(extra string) string { return scheduleConfigOf(api, "monthly", "  "+extra+"\n") }
	const changes = `{ type = "changes", group_by = [{ dimension = "serviceName" }] }`
	refusedAtPlan(t, api, map[string]refusedConfig{
		"a report and a dashboard": {
			scheduleConfig(api, fmt.Sprintf("  dashboard_id = %q\n", scheduleDashboard)), "Invalid Attribute Combination",
		},
		"neither": {
			strings.Replace(scheduleConfig(api, ""), fmt.Sprintf("cost_report_id = %q", scheduleReport), "", 1), "Invalid Attribute Combination",
		},
		"blocks for a dashboard":       {dashboardScheduleConfig(api, "  blocks = [{ type = \"summary\" }]\n"), "Only a cost report's schedule takes blocks"},
		"no channel":                   {strings.Replace(weekly(""), `["`+scheduleChannel+`"]`, "[]", 1), "at least 1 elements"},
		"an unknown type":              {scheduleConfigOf(api, "Weekly", ""), "value must be one of"},
		"an hour past the day":         {weekly(`delivery_hour = 24`), "between 0 and 23"},
		"a week on a weekly schedule":  {weekly(`week_of_month = "first"`), "Only a monthly schedule takes week_of_month"},
		"a day on a weekly schedule":   {weekly(`day_of_month = 3`), "takes day_of_week, not day_of_month"},
		"a week without its weekday":   {monthly(`week_of_month = "first"`), "needs the day_of_week"},
		"a weekday without its week":   {monthly(`day_of_week = "monday"`), "only with week_of_month"},
		"a week and a day":             {monthly("day_of_week = \"monday\"\n  week_of_month = \"last\"\n  day_of_month = 2"), "not both"},
		"a day on a daily schedule":    {scheduleConfigOf(api, "daily", "  day_of_week = \"monday\"\n"), "takes no day"},
		"the 29th":                     {monthly(`day_of_month = 29`), "between 1 and 28"},
		"a limit on a summary":         {weekly(`blocks = [{ type = "summary", limit = 5 }]`), "A summary block takes no limit"},
		"changes without a level":      {weekly(`blocks = [{ type = "changes" }]`), "groups by at least one dimension"},
		"a tag level without its key":  {weekly(`blocks = [{ type = "changes", group_by = [{ dimension = "tag" }] }]`), "needs the key it groups on"},
		"five levels":                  {weekly(`blocks = [{ type = "changes", group_by = [` + strings.Repeat(`{ dimension = "region" }, `, 5) + `] }]`), "at most 4"},
		"a text block without a text":  {weekly(`blocks = [{ type = "text" }]`), "needs its text"},
		"a text too long":              {weekly(fmt.Sprintf(`blocks = [{ type = "text", text = %q }]`, strings.Repeat("x", 1001))), "at most 1000 characters"},
		"a text of 21 lines":           {weekly(`blocks = [{ type = "text", text = "` + strings.Repeat(`x\u2028`, 20) + `x" }]`), "at most 20 lines"},
		"four changes blocks":          {weekly(`blocks = [` + strings.Repeat(changes+", ", 4) + `]`), "at most 3 changes blocks"},
		"a savings block without view": {weekly(`blocks = [{ type = "savings" }]`), "A savings block names its savings view"},
		"a view on a text block":       {weekly(`blocks = [{ type = "text", text = "Hi", savings_view_id = "svw_0000000000000000000001" }]`), "A text block takes no savings_view_id"},
		"a view of another kind":       {weekly(`blocks = [{ type = "savings", savings_view_id = "flt_0000000000000000000001" }]`), "svw_"},
		"51 rows":                      {weekly(`blocks = [{ type = "topGroups", limit = 51 }]`), "between 5 and 50"},
		"a negative amount":            {weekly(strings.Replace(`blocks = [`+changes+`]`, ` }]`, ` }], min_amount = "-1"`, 1)), "non-negative decimal"},
		"a negative percent":           {weekly(strings.Replace(`blocks = [`+changes+`]`, ` }]`, ` }], min_percent = -1`, 1)), "at least 0"},
	})
}
