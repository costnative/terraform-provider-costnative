package resources_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	translatePath = "/v1/cost-filters/translate"
	servicesQuery = "costs.service IN ('"
)

// serviceFilter is a CQL filter over the services named, which every fake API stores as its
// serviceDocument.
func serviceFilter(services ...string) string {
	return servicesQuery + strings.Join(services, "', '") + "')"
}

// serviceDocument is the JSON document the API stores for a serviceFilter, and false for other text.
func serviceDocument(text string) (string, bool) {
	list, ok := strings.CutPrefix(text, servicesQuery)
	if !ok {
		return "", false
	}
	return serviceDocumentOf(strings.Split(strings.TrimSuffix(list, "')"), "', '")...), true
}

func serviceDocumentOf(services ...string) string {
	values, err := json.Marshal(services)
	if err != nil {
		panic(err)
	}
	return `[{"field":"ServiceName","operator":"In","values":` + string(values) + `}]`
}

// longFilter names more services than a request line holds.
func longFilter() string {
	services := make([]string, 400)
	for i := range services {
		services[i] = fmt.Sprintf("Service number %04d", i)
	}
	return serviceFilter(services...)
}

// filteredResource is one place a resource takes a cost filter, as its wire tests fake it: config
// renders the resource with filters set there, edit stores another document for the first of them, and
// several says it takes more than one.
type filteredResource struct {
	name    string
	path    string
	address string
	several bool
	fake    func(api *fakeapi.Server)
	config  func(api *fakeapi.Server, filters ...string) string
	edit    func(obj map[string]any, document string)
}

func editFilter(obj map[string]any, document string) { obj["filter"] = document }

func filteredResources() []filteredResource {
	return []filteredResource{
		{
			name: "virtual tag", path: "/v1/virtual-tags", address: "costnative_virtual_tag.t", several: true, fake: virtualTagFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				var rules strings.Builder
				for i, f := range filters {
					fmt.Fprintf(&rules, "    { value = \"team %d\", filter = %q },\n", i, f)
				}
				return api.ProviderBlock() + fmt.Sprintf(
					"resource \"costnative_virtual_tag\" \"t\" {\n  workspace_id = %q\n  key = \"team\"\n  rules = [\n%s  ]\n}\n", testWorkspace, &rules)
			},
			edit: func(obj map[string]any, document string) {
				obj["rules"].([]any)[0].(map[string]any)["filter"] = document
			},
		},
		{
			name: "cost report", path: "/v1/cost-reports", address: "costnative_cost_report.r", fake: costReportFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				return costReportConfig(api, fmt.Sprintf("  name = \"Services\"\n  filter = %q\n", filters[0]))
			},
			edit: editFilter,
		},
		{
			name: "cost report series", path: "/v1/cost-reports", address: "costnative_cost_report.r", several: true, fake: costReportFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				var series strings.Builder
				for i, f := range filters {
					fmt.Fprintf(&series, "    { letter = %q, type = \"cost\", filter = %q },\n", string(rune('B'+i)), f)
				}
				return costReportConfig(api, fmt.Sprintf(
					"  name = \"Services\"\n  series = [\n%s  ]\n  formula = \"A + B\"\n", &series))
			},
			edit: func(obj map[string]any, document string) {
				obj["settings"].(map[string]any)["series"].([]any)[0].(map[string]any)["filter"] = document
			},
		},
		{
			name: "cost alert", path: "/v1/cost-alerts", address: "costnative_cost_alert.a", fake: fakeCostAlerts,
			config: func(api *fakeapi.Server, filters ...string) string {
				return costAlertConfig(api, "Services", 10, fmt.Sprintf("  filter = %q\n", filters[0]))
			},
			edit: editFilter,
		},
		{
			name: "cost alert condition", path: "/v1/cost-alerts", address: "costnative_cost_alert.a", fake: fakeCostAlerts,
			config: func(api *fakeapi.Server, filters ...string) string {
				return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_cost_alert" "a" {
  workspace_id = %q
  name         = "Services"
  type         = "cost"
  threshold    = { percent = 10 }
  condition = {
    rolling_days      = 7
    comparison_mode   = "filter"
    comparison_filter = %q
    direction         = "increases"
    measure           = "cost"
  }
}
`, testWorkspace, filters[0])
			},
			edit: func(obj map[string]any, document string) {
				obj["condition"].(map[string]any)["comparisonFilter"] = document
			},
		},
		{
			name: "saved filter", path: "/v1/saved-filters", address: "costnative_saved_filter.f", fake: savedFilterFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				return savedFilterConfigWith(api, "Services", filters[0], "")
			},
			edit: editFilter,
		},
		{
			name: "dashboard", path: "/v1/dashboards", address: "costnative_dashboard.d", fake: dashboardFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				return dashboardConfig(api, "Services", fmt.Sprintf("  filter = %q\n", filters[0]))
			},
			edit: editFilter,
		},
		{
			name: "calculation", path: "/v1/calculations", address: "costnative_calculation.c", several: true, fake: calculationFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				var inputs strings.Builder
				letters := make([]string, len(filters))
				for i, f := range filters {
					letters[i] = string(rune('A' + i))
					fmt.Fprintf(&inputs, "    { letter = %q, filter = %q },\n", letters[i], f)
				}
				return api.ProviderBlock() + fmt.Sprintf(
					"resource \"costnative_calculation\" \"c\" {\n  workspace_id = %q\n  name = \"Services\"\n  formula = %q\n  inputs = [\n%s  ]\n}\n",
					testWorkspace, strings.Join(letters, " + "), &inputs)
			},
			edit: func(obj map[string]any, document string) {
				obj["inputs"].([]any)[0].(map[string]any)["filter"] = document
			},
		},
		{
			name: "allocation rule", path: "/v1/allocation-rules", address: "costnative_allocation_rule.r", fake: allocationRuleFake,
			config: func(api *fakeapi.Server, filters ...string) string { return allocationRuleConfig(api, filters[0], "") },
			edit:   editFilter,
		},
		{
			name: "lookup table", path: "/v1/lookup-tables", address: "costnative_lookup_table.l", fake: lookupTableFake,
			config: func(api *fakeapi.Server, filters ...string) string {
				return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_lookup_table" "l" {
  workspace_id = %q
  name         = "Services"
  key_field    = "serviceName"
  filter       = %q
  columns      = [{ name = "team", default_value = "unowned" }]
}
`, testWorkspace, filters[0])
			},
			edit: editFilter,
		},
	}
}

// eachFilteredResource runs test for every place a resource takes a filter, against a fake of its own.
func eachFilteredResource(t *testing.T, test func(t *testing.T, api *fakeapi.Server, r filteredResource)) {
	t.Helper()
	for _, r := range filteredResources() {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			test(t, api, r)
		})
	}
}

// translations checks the API was asked to translate exactly want filters.
func translations(api *fakeapi.Server, want int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := len(api.Requests(http.MethodPost, translatePath)); got != want {
			return fmt.Errorf("%d filters translated, want %d", got, want)
		}
		return nil
	}
}

// translationsOf keeps in count how many filters the API was asked to translate so far.
func translationsOf(api *fakeapi.Server, count *int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		*count = len(api.Requests(http.MethodPost, translatePath))
		return nil
	}
}

// noneSince checks the API was asked to translate nothing after count was kept.
func noneSince(api *fakeapi.Server, count *int) resource.TestCheckFunc {
	return func(state *terraform.State) error { return translations(api, *count)(state) }
}

// storedID is the id of the one object the fake holds.
func (r filteredResource) storedID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs(r.path)
	if len(ids) != 1 {
		t.Fatalf("%s = %v, want one", r.path, ids)
	}
	return ids[0]
}

// A plan asks for a text the state holds no record of, and so does the plan an apply starts with. A
// write sends the text itself, so what the API answers to it is what the text means: from then on a plan
// that finds the same document asks nothing. An import has no text to compare.
func TestAFilterThatStaysTheSameIsNotTranslatedAgain(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		var created, changed int
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: r.config(api, serviceFilter("Amazon EC2")), Check: translationsOf(api, &created)},
				{Config: r.config(api, serviceFilter("Amazon EC2")), Check: func(*terraform.State) error {
					if created == 0 {
						return errors.New("creating it asked for no translation, so a wrong filter would fail at apply")
					}
					return translations(api, created)(nil)
				}},
				{Config: r.config(api, serviceFilter("Amazon EC2", "Amazon S3")), Check: translationsOf(api, &changed)},
				{
					PreConfig: func() {
						if changed <= created {
							t.Errorf("changing it asked for %d translations after %d, want more", changed, created)
						}
					},
					Config:   r.config(api, serviceFilter("Amazon EC2", "Amazon S3")),
					PlanOnly: true,
				},
				{
					ResourceName:      r.address,
					ImportState:       true,
					ImportStateIdFunc: func(*terraform.State) (string, error) { return r.storedID(t, api), nil },
					ImportStateCheck:  func([]*terraform.InstanceState) error { return translations(api, changed)(nil) },
				},
			},
		})
	})
}

const misspelledFilter = "costs.servce = 'Amazon EC2'"

// The error stands at the filter and not at the resource: Terraform quotes the line it names.
func TestAMisspelledFilterFailsThePlanAtItsAttribute(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{
					Config:      r.config(api, misspelledFilter),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`Invalid cost filter(.|\n)*filter\s+= "costs\.servce(.|\n)*The\s+filter\s+does\s+not\s+parse`),
				},
				{Config: r.config(api, serviceFilter("Amazon EC2"))},
				{
					Config:      r.config(api, misspelledFilter),
					PlanOnly:    true,
					ExpectError: regexp.MustCompile(`Invalid cost filter(.|\n)*filter\s+= "costs\.servce`),
				},
			},
		})
	})
}

func TestAPlanAsksOnceForATextUsedTwice(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		if !r.several {
			t.Skip("it takes one filter")
		}
		ec2, s3 := serviceFilter("Amazon EC2"), serviceFilter("Amazon S3")
		var perPlan int
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: r.config(api, ec2), PlanOnly: true, ExpectNonEmptyPlan: true},
				{
					PreConfig: func() { perPlan = len(api.Requests(http.MethodPost, translatePath)) },
					Config:    r.config(api, ec2, ec2), PlanOnly: true, ExpectNonEmptyPlan: true,
				},
				{
					PreConfig: func() {
						if got := len(api.Requests(http.MethodPost, translatePath)); perPlan == 0 || got != 2*perPlan {
							t.Errorf("the same text twice brought the translations from %d to %d, want %d", perPlan, got, 2*perPlan)
						}
					},
					Config: r.config(api, ec2, s3), PlanOnly: true, ExpectNonEmptyPlan: true,
				},
			},
		})
		if got := len(api.Requests(http.MethodPost, translatePath)); got != 4*perPlan {
			t.Errorf("two texts brought the translations to %d, want %d", got, 4*perPlan)
		}
	})
}

// A token may send a limited number of requests, so what a plan asks must not grow with the resources it
// plans, and must leave requests for the apply.
func TestAPlanSharesItsTranslationsAndEndsThem(t *testing.T) {
	t.Parallel()
	configs := func(api *fakeapi.Server, count int, filter func(i int) string) string {
		config := api.ProviderBlock()
		for i := range count {
			config += fmt.Sprintf(`
resource "costnative_saved_filter" "f%d" {
  workspace_id = %q
  name         = "Filter %d"
  filter       = %q
}
`, i, testWorkspace, i, filter(i))
		}
		return config
	}
	perPlan := func(t *testing.T, count int, filter func(i int) string) int {
		t.Helper()
		api := fakeapi.New(t)
		savedFilterFake(api)
		var one int
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: configs(api, 1, filter), PlanOnly: true, ExpectNonEmptyPlan: true},
				{
					PreConfig: func() { one = len(api.Requests(http.MethodPost, translatePath)) },
					Config:    configs(api, count, filter), PlanOnly: true, ExpectNonEmptyPlan: true,
				},
			},
		})
		if one == 0 {
			t.Fatal("a plan asked for no translation")
		}
		return (len(api.Requests(http.MethodPost, translatePath)) - one) / one
	}
	if got := perPlan(t, 10, func(int) string { return serviceFilter("Amazon EC2") }); got != 1 {
		t.Errorf("ten resources with one text asked %d times in a plan, want once", got)
	}
	if got := perPlan(t, 30, func(i int) string { return serviceFilter(fmt.Sprintf("Service %d", i)) }); got != 20 {
		t.Errorf("thirty resources asked %d times in a plan, want 20", got)
	}
}

// A rule list only known after the apply holds no filter to read yet.
func TestAPlanSkipsAListOfFiltersItDoesNotKnowYet(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: savedFilterConfigWith(api, "Services", serviceDocumentOf("Amazon EC2"), "") + fmt.Sprintf(`
resource "costnative_virtual_tag" "unknown" {
  workspace_id = %q
  key          = "team"
  rules        = costnative_saved_filter.f.id == "" ? [] : [{ value = "a", filter = %q }]
}
`, testWorkspace, misspelledFilter),
			PlanOnly: true, ExpectNonEmptyPlan: true,
		}},
	})
	if got := len(api.Requests(http.MethodPost, translatePath)); got != 0 {
		t.Errorf("%d filters translated, want none", got)
	}
}

// The client sends a request again once a rate limit is over, which would hold a plan up for a minute.
func TestAPlanDoesNotWaitOutARateLimitForAFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	limited := fakeapi.Problem(http.StatusTooManyRequests, "rate_limited", "Too many requests")
	limited.Header = http.Header{"Retry-After": {"20"}}
	for range 40 {
		api.FailNext(http.MethodPost, translatePath, limited)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: filteredResources()[0].config(api, misspelledFilter), PlanOnly: true, ExpectNonEmptyPlan: true},
		},
	})
	// Each run reads the token once.
	runs, asked := len(api.Requests(http.MethodGet, "/v1/me")), len(api.Requests(http.MethodPost, translatePath))
	if asked == 0 || asked > runs {
		t.Errorf("%d runs sent %d translations, want at most one each", runs, asked)
	}
}

func TestAPlanNeverAsksForAFilterWrittenAsJSON(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps:                    []resource.TestStep{{Config: r.config(api, serviceDocumentOf("Amazon EC2")), Check: translations(api, 0)}},
		})
	})
}

func TestAPlanSkipsAFilterItDoesNotKnowYet(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: savedFilterConfigWith(api, "Services", serviceDocumentOf("Amazon EC2"), "") + fmt.Sprintf(`
resource "costnative_saved_filter" "unknown" {
  workspace_id = %q
  name         = "Unknown"
  filter       = "costs.servce = '${costnative_saved_filter.f.id}'"
}
`, testWorkspace),
			PlanOnly: true, ExpectNonEmptyPlan: true,
		}},
	})
	if got := len(api.Requests(http.MethodPost, translatePath)); got != 0 {
		t.Errorf("%d filters translated, want none", got)
	}
}

// Only the API's word that a filter is wrong fails a plan. The apply still checks it, so an answer that
// says nothing about the filter leaves the plan as it is, and the plan asks for no further one.
func TestAPlanPassesWhenTheAPIDoesNotAnswerAboutTheFilter(t *testing.T) {
	t.Parallel()
	for name, answer := range map[string]fakeapi.Response{
		"refused":   fakeapi.Problem(http.StatusForbidden, "missing_capability", "API token lacks capability: viewCosts"),
		"not found": fakeapi.Problem(http.StatusNotFound, "not_found", "No such operation"),
		"a proxy":   {Status: http.StatusBadRequest, Body: "<html>Bad Request</html>"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			virtualTagFake(api)
			for range 20 {
				api.FailNext(http.MethodPost, translatePath, answer)
			}
			one, three := filteredResources()[0].config(api, "costs.a = '1'"), filteredResources()[0].config(api, "costs.a = '1'", "costs.b = '1'", "costs.c = '1'")
			var perPlan int
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: one, PlanOnly: true, ExpectNonEmptyPlan: true},
					{
						PreConfig: func() { perPlan = len(api.Requests(http.MethodPost, translatePath)) },
						Config:    three, PlanOnly: true, ExpectNonEmptyPlan: true,
					},
				},
			})
			if got := len(api.Requests(http.MethodPost, translatePath)); perPlan == 0 || got != 2*perPlan {
				t.Errorf("three filters brought the requests from %d to %d, want %d", perPlan, got, 2*perPlan)
			}
		})
	}
}

func TestARefreshOfFiftyRulesIsOneRequest(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	virtualTagFake(api)
	filters := make([]string, 50)
	for i := range filters {
		filters[i] = serviceFilter(fmt.Sprintf("Service %d", i))
	}
	var before int
	countBefore := func() { before = len(api.Requests("", "")) }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: filteredResources()[0].config(api, filters...)},
			{
				PreConfig:    countBefore,
				RefreshState: true,
				Check: func(*terraform.State) error {
					// Each run also reads the token once, at configure.
					var asked []string
					for _, r := range api.Requests("", "")[before:] {
						if r.Path != "/v1/me" {
							asked = append(asked, r.Method+" "+r.Path)
						}
					}
					read := "GET /v1/virtual-tags/" + virtualTagOnlyID(t, api)
					if len(asked) == 0 || strings.Count(strings.Join(asked, "\n"), read) != len(asked) || len(asked) > 2 {
						return fmt.Errorf("the refresh asked %v, want only %s", asked, read)
					}
					return nil
				},
			},
		},
	})
}

// Filters are matched to their records by text, so two that trade places are both still known.
func TestFiltersThatSwapPlacesAreNotTranslated(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		if !r.several {
			return
		}
		ec2, s3 := serviceFilter("Amazon EC2"), serviceFilter("Amazon S3")
		var created int
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: r.config(api, ec2, s3), Check: translationsOf(api, &created)},
				{Config: r.config(api, s3, ec2), Check: noneSince(api, &created)},
				{Config: r.config(api, s3, ec2), PlanOnly: true},
			},
		})
	})
}

// A filter changed in the console is drift, for a short text and for one longer than an address may be.
func TestAFilterChangedInTheConsolePlansAnUpdate(t *testing.T) {
	t.Parallel()
	for name, filter := range map[string]string{"short": serviceFilter("Amazon EC2"), "long": longFilter()} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: factories,
					Steps: []resource.TestStep{
						{Config: r.config(api, filter)},
						{
							PreConfig: func() {
								api.Update(r.path, r.storedID(t, api), func(obj map[string]any) {
									r.edit(obj, serviceDocumentOf("Amazon S3"))
								})
							},
							Config: r.config(api, filter),
							ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction(r.address, plancheck.ResourceActionUpdate),
							}},
						},
						{Config: r.config(api, filter), PlanOnly: true},
					},
				})
			})
		})
	}
}

// A write that a new version refuses is compared with what the object now reads as before its one
// retry, and the filter's record answers that comparison without a translation.
func TestALongFilterIsRecognisedAfterAWriteRefusedAsStale(t *testing.T) {
	t.Parallel()
	retriedOnce := []string{"cost alert", "dashboard", "cost report", "saved filter"}
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		if !slices.Contains(retriedOnce, r.name) {
			t.Skip("its writes are not retried over a new version")
		}
		config := func(name string) string {
			return strings.Replace(r.config(api, longFilter()), `"Services"`, fmt.Sprintf("%q", name), 1)
		}
		newVersionBefore := func(method string) func() {
			return func() {
				id := r.storedID(t, api)
				api.BeforeNext(method, r.path+"/"+id, func() { api.Update(r.path, id, func(map[string]any) {}) })
			}
		}
		var created int
		retried := func(*terraform.State) error {
			if sent := len(api.Requests(http.MethodPatch, r.path+"/"+r.storedID(t, api))); sent != 2 {
				return fmt.Errorf("sent %d updates, want the refused one and its retry", sent)
			}
			return noneSince(api, &created)(nil)
		}

		resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: []resource.TestStep{
			{Config: config("Services"), Check: translationsOf(api, &created)},
			{PreConfig: newVersionBefore(http.MethodPatch), Config: config("Renamed"), Check: retried},
			{
				PreConfig: newVersionBefore(http.MethodDelete),
				Config:    api.ProviderBlock(),
				Check: func(*terraform.State) error {
					if ids := api.IDs(r.path); len(ids) != 0 {
						return fmt.Errorf("%s = %v, want the destroy to delete it", r.path, ids)
					}
					return noneSince(api, &created)(nil)
				},
			},
		}})
	})
}

// Replacing the metric a report charts makes the API reset the report under the apply, which is
// told from a change made elsewhere by comparing the rest of the report, its filter included.
func TestALongFilterIsRecognisedWhenAReportsMetricIsReplaced(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	costReportFake(api)
	businessMetricFake(api)
	report := regexp.MustCompile(`resource "costnative_cost_report" "\w+" \{\n`)
	config := func(columns string) string {
		charting := costReportChartingMetricConfig(api, "Cost per customer", columns, costReportPerThousand)
		at := report.FindStringIndex(charting)[1]
		return charting[:at] + fmt.Sprintf("  filter = %q\n", longFilter()) + charting[at:]
	}
	var resetTag string
	var created int
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config(`["region"]`), Check: translationsOf(api, &created)},
			{
				PreConfig: costReportResetOnMetricDelete(t, api, nil, &resetTag),
				Config:    config(`["region", "plan"]`),
				Check:     noneSince(api, &created),
			},
			{Config: config(`["region", "plan"]`), PlanOnly: true},
		},
	})
}

// After an import the state holds the API's JSON. A CQL filter that means it plans nothing, one that means something
// else plans the change, and a plan the API gives no answer to stops: apply plans again, and an answer it got only
// then would change what Terraform was told, which it calls a bug of the provider.
func TestACQLFilterThatMeansTheHeldDocumentPlansNothing(t *testing.T) {
	t.Parallel()
	for _, r := range filteredResources() {
		t.Run(r.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			unanswered := fakeapi.Problem(http.StatusServiceUnavailable, "Unavailable", "The API is being upgraded")
			acts := func(want plancheck.ResourceActionType) resource.ConfigPlanChecks {
				return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(r.address, want)}}
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: r.config(api, serviceDocumentOf("Amazon EC2"))},
					{Config: r.config(api, serviceFilter("Amazon EC2")), ConfigPlanChecks: acts(plancheck.ResourceActionNoop)},
					{Config: r.config(api, serviceFilter("Amazon S3")), ConfigPlanChecks: acts(plancheck.ResourceActionUpdate)},
					{Config: r.config(api, serviceDocumentOf("Amazon S3")), ConfigPlanChecks: acts(plancheck.ResourceActionNoop)},
					{Config: r.config(api, serviceDocumentOf("Amazon RDS"))},
					{
						PreConfig: func() {
							for range 20 {
								api.FailNext(http.MethodPost, translatePath, unanswered)
							}
						},
						Config: r.config(api, serviceFilter("Amazon RDS")), PlanOnly: true,
						ExpectError: regexp.MustCompile(`Cost filter not compared(.|\n)*being\s+upgraded`),
					},
				},
			})
		})
	}
}

// Terraform plans each changed object again in the apply, by a process that asks anew, and refuses a second plan
// that differs from the first.
func TestAnApplyPlansTheImportedFiltersItsPlanDid(t *testing.T) {
	t.Parallel()
	config := func(api *fakeapi.Server, count int, name string, filter func(services ...string) string) string {
		config := api.ProviderBlock()
		for i := range count {
			config += fmt.Sprintf(`
resource "costnative_saved_filter" "f%d" {
  workspace_id = %q
  name         = "%s %d"
  filter       = %q
}
`, i, testWorkspace, name, i, filter(fmt.Sprintf("Service %d", i)))
		}
		return config
	}
	t.Run("more filters than a plan checks", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		savedFilterFake(api)
		const count = 25
		resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: []resource.TestStep{
			{Config: config(api, count, "Filter", serviceDocumentOf)},
			{Config: config(api, count, "Filter", serviceFilter), PlanOnly: true},
			{Config: config(api, count, "Renamed", serviceFilter)},
			{Config: config(api, count, "Renamed", serviceFilter), PlanOnly: true},
		}})
	})
	t.Run("an answer lost after the plan", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		savedFilterFake(api)
		unanswered := fakeapi.Problem(http.StatusServiceUnavailable, "Unavailable", "The API is being upgraded")
		var id string
		resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: []resource.TestStep{
			{Config: config(api, 1, "Filter", serviceDocumentOf)},
			{
				Config: config(api, 1, "Renamed", serviceFilter),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{afterPlan(func() {
					id = api.IDs("/v1/saved-filters")[0]
					for range 20 {
						api.FailNext(http.MethodPost, translatePath, unanswered)
					}
				})}},
				ExpectError: regexp.MustCompile(`Cost filter not compared(.|\n)*Run\s+it\s+again`),
			},
		}})
		if sent := len(api.Requests(http.MethodPatch, "/v1/saved-filters/"+id)); id == "" || sent != 0 {
			t.Errorf("sent %d updates, want none", sent)
		}
	})
}

// The API translates a filter only for a token that may view costs, and running again gives it no such right.
func TestATokenThatMayNotCompareAFilterIsToldWhatItLacks(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)
	config := func(filter string) string {
		return fmt.Sprintf("%s\nresource \"costnative_saved_filter\" \"f\" {\n  workspace_id = %q\n  name = \"Filter\"\n  filter = %q\n}\n",
			api.ProviderBlock(), testWorkspace, filter)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: []resource.TestStep{
		{Config: config(serviceDocumentOf("Amazon EC2"))},
		{
			PreConfig: func() {
				api.Me(without(costnative.APITokenCapabilityViewCosts))
				for range 20 {
					api.FailNext(http.MethodPost, translatePath, fakeapi.Problem(http.StatusForbidden, "missing_capability", "The token lacks viewCosts"))
				}
			},
			Config: config(serviceFilter("Amazon EC2")), PlanOnly: true,
			ExpectError: refusal("costnative_saved_filter", "updating", costnative.APITokenCapabilityViewCosts),
		},
	}})
}

// afterPlan runs between a step's plan and its apply.
type afterPlan func()

func (f afterPlan) CheckPlan(context.Context, plancheck.CheckPlanRequest, *plancheck.CheckPlanResponse) {
	f()
}
