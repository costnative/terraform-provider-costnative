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
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	dashboardPath    = "/v1/dashboards"
	dashboardAddress = "costnative_dashboard.d"
	dashboardCreator = "usr_0000000000000000000001"
)

// dashboardFake serves /v1/dashboards and the translation of its filters. Like the API, it refuses days
// beside a named range, stores a filter as its JSON document and gives a dashboard its creator as owner.
func dashboardFake(api *fakeapi.Server) {
	store := func(obj map[string]any) {
		obj["name"], obj["description"] = trimmed(obj["name"]), trimmed(obj["description"])
		obj["tags"] = storedTags(obj["tags"])
		obj["filter"] = storedFilter(savedFilterDocuments, obj["filter"])
		if obj["dateRange"] != "custom" {
			obj["startDate"], obj["endDate"] = nil, nil
		}
		grouping, _ := obj["groupBy"].([]any)
		obj["groupBy"] = append([]any{}, grouping...)
	}
	api.Collection(dashboardPath, fakeapi.Collection{
		IDPrefix:  "dsh_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{
				"isRestricted": false, "dateRange": "last30Days", "granularity": "day", "ownerUserId": dashboardCreator,
				"widgets": []any{}, "createdAt": "2026-10-01T09:30:00Z",
			}
			fakeapi.Merge(obj, body)
			store(obj)
			return obj
		},
		Refuse: func(obj, body map[string]any) *fakeapi.Response {
			dashboard := maps.Clone(obj)
			fakeapi.Merge(dashboard, body)
			if namesNull(body, "groupBy") {
				refusal := fakeapi.Problem(http.StatusBadRequest, "Validation", "An empty list empties groupBy, not null.")
				return &refusal
			}
			custom, days := dashboard["dateRange"] == "custom", body["startDate"] != nil || body["endDate"] != nil
			if days && !custom || custom && (dashboard["startDate"] == nil || dashboard["endDate"] == nil) {
				refusal := fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Days belong to a custom window, which needs both")
				return &refusal
			}
			return nil
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			store(obj)
		},
	})
	translatedFilters(api, savedFilterTranslations)
}

// storedTags is a dashboard's sent tags as the API stores them: each trimmed, and those differing only
// in case once, in the spelling given first.
func storedTags(sent any) []any {
	stored := []any{}
	list, _ := sent.([]any)
	for _, tag := range list {
		text, _ := trimmed(tag).(string)
		if !slices.ContainsFunc(stored, func(kept any) bool { return strings.EqualFold(kept.(string), text) }) {
			stored = append(stored, text)
		}
	}
	return stored
}

func dashboardConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_dashboard" "d" {
  workspace_id = %q
  name         = %q
%s}
`, testWorkspace, name, extra)
}

func dashboardWithFilterConfig(api *fakeapi.Server, savedFilter string) string {
	if savedFilter == "" {
		return dashboardConfig(api, "Overview", "")
	}
	return dashboardConfig(api, "Overview", fmt.Sprintf("  saved_filter_id = %q\n", savedFilter))
}

func dashboardOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	return onlyID(t, api, dashboardPath)
}

// dashboardOptions sets every optional argument of a dashboard but its owner.
const dashboardOptions = `  date_range   = "custom"
  start_date      = "2026-01-01"
  end_date        = "2026-01-31"
  granularity     = "week"
  saved_filter_id = "flt_0000000000000000000001"
  filter          = "` + savedFilterQuery + `"
  description     = "For the finance review"
  tags            = ["Finance", "EU"]
  folder_id       = "fld_0000000000000000000001"
  cost_basis      = "effective"
  comparison_mode = "previousPeriod"
  group_by        = [{ dimension = "serviceName" }, { dimension = "tag", key = "team" }]
`

func TestDashboardLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: dashboardConfig(api, "Overview", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(dashboardAddress, "date_range", "last30Days"),
					resource.TestCheckResourceAttr(dashboardAddress, "granularity", "day"),
					resource.TestCheckResourceAttr(dashboardAddress, "owner_user_id", dashboardCreator),
					resource.TestCheckResourceAttr(dashboardAddress, "created_at", "2026-10-01T09:30:00Z"),
					resource.TestCheckNoResourceAttr(dashboardAddress, "comparison_mode"),
					resource.TestMatchResourceAttr(dashboardAddress, "id", regexp.MustCompile(`^dsh_.{22}$`)),
					func(*terraform.State) error {
						want := map[string]any{
							"workspaceId": testWorkspace, "name": "Overview", "dateRange": "last30Days", "granularity": "day",
						}
						if create := api.LastRequest(http.MethodPost, dashboardPath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: dashboardConfig(api, "Finance", dashboardOptions),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(dashboardAddress, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(dashboardAddress, "filter", savedFilterQuery),
					resource.TestCheckResourceAttr(dashboardAddress, "comparison_mode", "previousPeriod"),
					storedField(t, api, dashboardPath, "name", "Finance"),
					storedField(t, api, dashboardPath, "startDate", "2026-01-01"),
					storedField(t, api, dashboardPath, "savedFilterId", "flt_0000000000000000000001"),
					storedField(t, api, dashboardPath, "filter", savedFilterStored),
					storedField(t, api, dashboardPath, "folderId", "fld_0000000000000000000001"),
					storedField(t, api, dashboardPath, "comparisonMode", "previousPeriod"),
					storedField(t, api, dashboardPath, "costBasis", "effective"),
					storedField(t, api, dashboardPath, "groupBy", []any{
						map[string]any{"dimension": "serviceName"}, map[string]any{"dimension": "tag", "key": "team"},
					}),
					func(*terraform.State) error {
						if got := writes(api); len(got) != 2 {
							return fmt.Errorf("writes = %v, want one create and one update", got)
						}
						return nil
					},
				),
			},
			{
				// What stays the same is not sent, but for the name.
				Config: dashboardConfig(api, "Finance", strings.Replace(dashboardOptions, "effective", "billed", 1)),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, dashboardPath+"/"+dashboardOnlyID(t, api))
					if update.Body["costBasis"] != "billed" || len(update.Body) != 2 {
						return fmt.Errorf("update body = %s, want the name and the cost basis", update.Raw)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(dashboardPath); len(ids) != 0 {
				return fmt.Errorf("dashboards left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestDashboardWithoutItsArgumentsReturnsToTheDefaults(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	testRemoval(t, removal{
		with:    dashboardConfig(api, "Finance", dashboardOptions),
		without: dashboardConfig(api, "Finance", ""),
		reset: resource.ComposeAggregateTestCheckFunc(
			storedField(t, api, dashboardPath, "dateRange", "last30Days"),
			storedField(t, api, dashboardPath, "startDate", nil),
			storedField(t, api, dashboardPath, "endDate", nil),
			storedField(t, api, dashboardPath, "granularity", "day"),
			storedField(t, api, dashboardPath, "savedFilterId", nil),
			storedField(t, api, dashboardPath, "filter", nil),
			storedField(t, api, dashboardPath, "description", nil),
			storedField(t, api, dashboardPath, "tags", []any{}),
			storedField(t, api, dashboardPath, "folderId", nil),
			storedField(t, api, dashboardPath, "comparisonMode", nil),
			storedField(t, api, dashboardPath, "costBasis", nil),
			storedField(t, api, dashboardPath, "groupBy", []any{}),
		),
	})
}

func TestDashboardComparisonIsAddedChangedAndRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	step := func(extra string, want any) resource.TestStep {
		return resource.TestStep{
			Config: dashboardConfig(api, "Overview", extra),
			Check:  storedField(t, api, dashboardPath, "comparisonMode", want),
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			step("", nil),
			step("  comparison_mode = \"previousPeriod\"\n", "previousPeriod"),
			step("  comparison_mode = \"samePeriodLastYear\"\n", "samePeriodLastYear"),
			step("", nil),
		},
	})
}

func TestDashboardIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	const id = "dsh_0000000000000000000099"
	api.PutIn(dashboardPath, testWorkspace, id, map[string]any{
		"name": "Finance", "dateRange": "custom", "startDate": "2026-01-01", "endDate": "2026-01-31",
		"granularity": "week", "filter": savedFilterStored, "tags": []any{"EU"}, "ownerUserId": dashboardCreator,
		"comparisonMode": "previousPeriod", "groupBy": []any{map[string]any{"dimension": "region"}},
		"createdAt": "2026-10-01T09:30:00Z",
	})
	testImport(t, imported{address: dashboardAddress, id: id, config: dashboardConfig(api, "Finance", fmt.Sprintf(`
  date_range      = "custom"
  start_date      = "2026-01-01"
  end_date        = "2026-01-31"
  granularity     = "week"
  filter          = %q
  tags            = ["EU"]
  comparison_mode = "previousPeriod"
  group_by        = [{ dimension = "region" }]
`, savedFilterStored))})
}

func TestDashboardWithoutItsOwnerKeepsIt(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	const owner = "usr_0000000000000000000002"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: dashboardConfig(api, "Overview", fmt.Sprintf("  owner_user_id = %q\n", owner)),
				Check:  storedField(t, api, dashboardPath, "ownerUserId", owner),
			},
			{Config: dashboardConfig(api, "Overview", ""), PlanOnly: true},
			{
				Config: dashboardConfig(api, "Spend", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					lastUpdate(t, api, dashboardPath, map[string]any{"name": "Spend"}),
					storedField(t, api, dashboardPath, "ownerUserId", owner),
				),
			},
			{
				Config: dashboardConfig(api, "Spend", fmt.Sprintf("  owner_user_id = %q\n", dashboardCreator)),
				Check:  storedField(t, api, dashboardPath, "ownerUserId", dashboardCreator),
			},
		},
	})
}

// The API trims a tag and keeps one of two that differ only in case, which the configured spelling
// already says.
func TestDashboardTagsKeepTheirConfiguredSpelling(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	config := dashboardConfig(api, "Overview", "  tags = [\" Finance \", \"finance\", \"EU\"]\n")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, Check: resource.TestCheckResourceAttr(dashboardAddress, "tags.#", "3")},
			{Config: config, PlanOnly: true},
		},
	})
}

// Restricting the dashboard between the plan and the update changes nothing Terraform manages, so the
// update goes on. Any other change made there is refused.
func TestDashboardUpdateRacingAnotherChange(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change  func(obj map[string]any)
		refused *regexp.Regexp
	}{
		"the restriction": {func(obj map[string]any) { obj["isRestricted"] = true }, nil},
		"the description": {
			func(obj map[string]any) { obj["description"] = "Changed in Costnative" }, regexp.MustCompile(`Dashboard changed outside Terraform`),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			dashboardFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: dashboardConfig(api, "Overview", "")},
					{
						PreConfig: func() {
							id := dashboardOnlyID(t, api)
							api.BeforeNext(http.MethodPatch, dashboardPath+"/"+id, func() { api.Update(dashboardPath, id, c.change) })
						},
						Config:      dashboardConfig(api, "Renamed", ""),
						ExpectError: c.refused,
					},
					// The next run reads what changed, and applies over it.
					{
						Config: dashboardConfig(api, "Renamed", ""),
						Check:  storedField(t, api, dashboardPath, "name", "Renamed"),
					},
				},
			})
		})
	}
}

func TestDashboardDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: dashboardConfig(api, "Overview", "")},
			{
				PreConfig: func() { api.Remove(dashboardPath, dashboardOnlyID(t, api)) },
				Config:    dashboardConfig(api, "Overview", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(dashboardAddress, plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestDashboardAPIErrorsSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					api.FailNext(http.MethodPost, dashboardPath, fakeapi.Problem(http.StatusNotFound, "not_found", "The saved filter was not found"))
				},
				Config:      dashboardWithFilterConfig(api, "flt_0000000000000000000009"),
				ExpectError: regexp.MustCompile(`Failed to create dashboard(.|\n)*The\s+saved\s+filter\s+was\s+not\s+found`),
			},
			{Config: dashboardWithFilterConfig(api, "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, dashboardPath+"/"+dashboardOnlyID(t, api),
						fakeapi.Problem(http.StatusNotFound, "not_found", "The saved filter was not found"))
				},
				Config:      dashboardWithFilterConfig(api, "flt_0000000000000000000009"),
				ExpectError: regexp.MustCompile(`Failed to update dashboard(.|\n)*The\s+saved\s+filter\s+was\s+not\s+found`),
			},
		},
	})
}

func TestDashboardRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	dashboardFake(api)
	with := func(extra string) string { return dashboardConfig(api, "Overview", "  "+extra+"\n") }
	refusedAtPlan(t, api, map[string]refusedConfig{
		"an empty name":                {dashboardConfig(api, "", ""), "must be 1 to 200 characters"},
		"a range in another case":      {with(`date_range = "LastMonth"`), "value must be one of"},
		"a custom window without days": {with(`date_range = "custom"`), `date_range = "custom" needs both start_date and end_date`},
		"days beside a named window":   {with("date_range = \"lastMonth\"\n  end_date = \"2026-01-31\""), `end_date belongs to date_range = "custom"`},
		"an unknown granularity":       {with(`granularity = "year"`), "value must be one of"},
		"an unknown cost basis":        {with(`cost_basis = "net"`), "value must be one of"},
		"an unknown comparison mode":   {with(`comparison_mode = "none"`), "value must be one of"},
		"an owner of a team":           {with(`owner_user_id = "team_0000000000000000000001"`), "usr_"},
		"a blank filter":               {with(`filter = " "`), "must name at least one clause"},
		"no tag":                       {with(`tags = []`), "at least 1"},
		"no grouping":                  {with(`group_by = []`), "at least 1"},
		"a tag without its key":        {with(`group_by = [{ dimension = "tag" }]`), "needs the key it groups on"},
		"a key on a service":           {with(`group_by = [{ dimension = "serviceName", key = "x" }]`), "only tag, virtualTag and lookupColumn take a key"},
		"a dimension twice":            {with(`group_by = [{ dimension = "region" }, { dimension = "region" }]`), "cost is grouped by each dimension and key once"},
		"an empty key":                 {with(`group_by = [{ dimension = "tag", key = "" }]`), "at least 1"},
	})
}
