package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testSourceConnection = "prv_0000000000000000000001"
	businessMetricsPath  = "/v1/business-metrics"
)

// sourceStore holds each metric's source apart from the metric, as the API keeps it in a table of
// its own: setting or removing a source leaves the metric's version, its ETag, alone.
type sourceStore struct {
	mu      sync.Mutex
	sources map[string]map[string]any
}

func (s *sourceStore) get(id string) map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sources[id]
}

func (s *sourceStore) set(id string, source map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if source == nil {
		delete(s.sources, id)
		return
	}
	s.sources[id] = source
}

// businessMetricSourceFake serves PUT and DELETE /v1/business-metrics/{id}/source beside the metric
// collection, whose reads carry the source as the API's BusinessMetricResponse does. A connection's
// query is stored as the API stores Metronome's, with groupBy filled in, and the workspace's AI usage
// with the members it takes.
func businessMetricSourceFake(api *fakeapi.Server) *sourceStore {
	store := &sourceStore{sources: map[string]map[string]any{}}
	metrics := businessMetricCollection()
	metrics.View = func(obj map[string]any) any {
		view := maps.Clone(obj)
		if id, _ := obj["id"].(string); store.get(id) != nil {
			view["source"] = store.get(id)
		}
		return view
	}
	api.Collection(businessMetricsPath, metrics)
	api.Handle("PUT "+businessMetricsPath+"/{id}/source", func(r fakeapi.Request) fakeapi.Response {
		id := r.PathValue("id")
		if _, ok := api.Get(businessMetricsPath, id); !ok {
			return fakeapi.Problem(http.StatusNotFound, "not_found", "Business metric not found")
		}
		name := "aiUsage"
		if r.Body["connectionId"] != nil {
			name = "metronome"
		}
		form, _ := r.Body["query"].(map[string]any)
		query, _ := form[name].(map[string]any)
		if len(form) != 1 || query == nil {
			return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "query takes "+name)
		}
		if query["billableMetricId"] == "slow" {
			select {
			case <-r.Context.Done():
			case <-time.After(1500 * time.Millisecond):
			}
		}
		if query["billableMetricId"] == "refused" {
			return fakeapi.Problem(http.StatusUnprocessableEntity, "query_refused", "Metronome refused the query")
		}
		if (r.Body["type"] == "connection") != (r.Body["connectionId"] != nil) || r.Body["type"] == nil {
			return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "connectionId belongs to the type connection")
		}
		source := map[string]any{"type": r.Body["type"], "status": "pending", "readFromDate": "2025-11-19"}
		stored := map[string]any{"groupBy": []any{}, "filters": map[string]any{}}
		if r.Body["connectionId"] != nil {
			source["connectionId"], source["connectionName"], source["provider"] = r.Body["connectionId"], "Metronome", "metronome"
			stored = map[string]any{"groupBy": []any{}}
		}
		maps.Copy(stored, query)
		source["query"] = map[string]any{name: stored}
		store.set(id, source)
		return fakeapi.JSON(source)
	})
	api.Handle("DELETE "+businessMetricsPath+"/{id}/source", func(r fakeapi.Request) fakeapi.Response {
		id := r.PathValue("id")
		if _, ok := api.Get(businessMetricsPath, id); !ok {
			return fakeapi.Problem(http.StatusNotFound, "not_found", "Business metric not found")
		}
		store.set(id, nil)
		return fakeapi.NoContent()
	})
	return store
}

func businessMetricSourceConfig(api *fakeapi.Server, query string) string {
	return businessMetricConfig(api, "Customers", "") + fmt.Sprintf(`
resource "costnative_business_metric_source" "s" {
  business_metric_id = costnative_business_metric.m.id
  connection_id      = %q
  query              = %s
}
`, testSourceConnection, query)
}

// aiUsageSourceConfig is a source without a connection, which reads the workspace's AI usage.
func aiUsageSourceConfig(api *fakeapi.Server, query string) string {
	return businessMetricConfig(api, "Customers", "") + fmt.Sprintf(`
resource "costnative_business_metric_source" "s" {
  business_metric_id = costnative_business_metric.m.id
  query              = jsonencode(%s)
}
`, query)
}

// The API may check a connection's query for longer than the provider's timeout, which bounds every other call.
func TestBusinessMetricSourceOutlastsTheProvidersTimeout(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricSourceFake(api)
	config := strings.Replace(businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "slow" } })`),
		"provider \"costnative\" {", "provider \"costnative\" {\n  timeout = 1", 1)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: config,
			Check:  resource.TestCheckResourceAttr("costnative_business_metric_source.s", "connection_id", testSourceConnection),
		}},
	})
}

// The lifecycle of a source: a create sends the PUT with the query as written; the API's key order
// and the groupBy it fills in plan nothing; a query changed in the console is drift that the next
// apply sets back; a source removed in the console is planned again; an import reads the query as
// jsonencode writes it; and a destroy removes the source and keeps the metric.
func TestBusinessMetricSourceLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	sources := businessMetricSourceFake(api)
	written := `jsonencode({ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } })`
	// Keys out of jsonencode's order, other whitespace, and the default the API fills in.
	reordered := `"{ \"metronome\": { \"groupBy\": [], \"type\": \"usage\", \"billableMetricId\": \"8deed800-1b7a-495d-a207-6c52bac54dc9\" } }"`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: businessMetricSourceConfig(api, written),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric_source.s", "query",
						`{"metronome":{"billableMetricId":"8deed800-1b7a-495d-a207-6c52bac54dc9","type":"usage"}}`),
					resource.TestCheckResourceAttr("costnative_business_metric_source.s", "stored_query",
						`{"metronome":{"billableMetricId":"8deed800-1b7a-495d-a207-6c52bac54dc9","groupBy":[],"type":"usage"}}`),
					resource.TestCheckResourceAttr("costnative_business_metric_source.s", "connection_id", testSourceConnection),
					resource.TestCheckResourceAttr("costnative_business_metric_source.s", "workspace_id", testWorkspace),
					resource.TestMatchResourceAttr("costnative_business_metric_source.s", "id", regexp.MustCompile(`^bmt_`)),
					resource.TestCheckResourceAttrPair("costnative_business_metric_source.s", "id",
						"costnative_business_metric.m", "id"),
					func(*terraform.State) error {
						put := api.LastRequest(http.MethodPut, businessMetricsPath+"/"+businessMetricOnlyID(t, api)+"/source")
						form, _ := put.Body["query"].(map[string]any)
						query, _ := form["metronome"].(map[string]any)
						if put.Body["type"] != "connection" || put.Body["connectionId"] != testSourceConnection ||
							len(form) != 1 || len(query) != 2 || query["type"] != "usage" || query["billableMetricId"] != "8deed800-1b7a-495d-a207-6c52bac54dc9" {
							return fmt.Errorf("set source = %s", put.Raw)
						}
						return nil
					},
				),
			},
			{
				// The same query with its keys in another order, other whitespace and a default written out
				// plans nothing, so no connection check is spent on it.
				Config: businessMetricSourceConfig(api, reordered),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
			{
				// A query changed in the console is planned back to the configuration's.
				PreConfig: func() {
					id := businessMetricOnlyID(t, api)
					drifted := maps.Clone(sources.get(id))
					drifted["query"] = map[string]any{"metronome": map[string]any{
						"type": "usage", "billableMetricId": "11111111-1b7a-495d-a207-6c52bac54dc9", "groupBy": []any{},
					}}
					sources.set(id, drifted)
				},
				Config: businessMetricSourceConfig(api, written),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric_source.s", plancheck.ResourceActionUpdate),
					},
				},
				Check: func(*terraform.State) error {
					form, _ := sources.get(businessMetricOnlyID(t, api))["query"].(map[string]any)
					query, _ := form["metronome"].(map[string]any)
					if query["billableMetricId"] != "8deed800-1b7a-495d-a207-6c52bac54dc9" {
						return fmt.Errorf("drift was not set back: %v", query)
					}
					return nil
				},
			},
			{
				// A source removed in the console is set again.
				PreConfig: func() {
					sources.set(businessMetricOnlyID(t, api), nil)
				},
				Config: businessMetricSourceConfig(api, written),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric_source.s", plancheck.ResourceActionCreate),
					},
				},
				Check: func(*terraform.State) error {
					if sources.get(businessMetricOnlyID(t, api)) == nil {
						return fmt.Errorf("the removed source was not set again")
					}
					return nil
				},
			},
			{
				ResourceName:            "costnative_business_metric_source.s",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"query"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if len(states) != 1 {
						return fmt.Errorf("imported %d states, want one", len(states))
					}
					want := `{"metronome":{"billableMetricId":"8deed800-1b7a-495d-a207-6c52bac54dc9","groupBy":[],"type":"usage"}}`
					if got := states[0].Attributes["query"]; got != want {
						return fmt.Errorf("imported query = %s, want the API's as jsonencode writes it, %s", got, want)
					}
					if got := states[0].Attributes["business_metric_id"]; got != businessMetricOnlyID(t, api) {
						return fmt.Errorf("imported business_metric_id = %s", got)
					}
					return nil
				},
			},
			{
				// Destroying the source alone removes it and keeps the metric.
				Config: businessMetricConfig(api, "Customers", ""),
				Check: func(*terraform.State) error {
					if source := sources.get(businessMetricOnlyID(t, api)); source != nil {
						return fmt.Errorf("source left after destroy: %v", source)
					}
					if len(api.Requests(http.MethodDelete, businessMetricsPath+"/"+businessMetricOnlyID(t, api)+"/source")) != 1 {
						return fmt.Errorf("destroy did not send one DELETE of the source")
					}
					return nil
				},
			},
		},
	})
}

// A query the connection refuses fails the apply, leaves no source in state, and leaves the metric
// alone rather than tainting it.
func TestBusinessMetricSourceRefusedQueryLeavesNoResource(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricSourceFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "refused" } })`),
				ExpectError: regexp.MustCompile(`Metronome refused the query`),
			},
			{
				Config: businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "refused" } })`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.m", plancheck.ResourceActionNoop),
						plancheck.ExpectResourceAction("costnative_business_metric_source.s", plancheck.ResourceActionCreate),
					},
				},
				ExpectError: regexp.MustCompile(`Metronome refused the query`),
			},
		},
	})
}

// A query that is not one JSON object is refused at plan.
func TestBusinessMetricSourceRefusesAQueryThatIsNoObject(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	for _, query := range []string{`"[1]"`, `"not json"`, `"{} {}"`, `"null"`} {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric_source" "s" {
  business_metric_id = "bmt_0000000000000000000001"
  connection_id      = %q
  query              = %s
}
`, testSourceConnection, query),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`must be one JSON object`),
			}},
		})
	}
}

// A query the API would refuse for its shape is refused at plan.
func TestBusinessMetricSourceRefusesAQueryTheAPIDoesNotTake(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	for query, refusal := range map[string]string{
		`{ type = "usage", groupBy = ["customer"] }`:                             `exactly\s+one\s+member`,
		`{ metric = "ai.tokens" }`:                                               `named\s+after\s+what\s+it\s+reads`,
		`{ metronome = { type = "usage" }, aiUsage = { metric = "ai.tokens" } }`: `exactly\s+one\s+member`,
		`{ metronome = { type = "usage", byCustomer = true } }`:                  `unknown\s+field\s+"byCustomer"`,
	} {
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config:      businessMetricSourceConfig(api, "jsonencode("+query+")"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(refusal),
			}},
		})
	}
}

// A metric deleted outside Terraform takes its source with it: the refresh drops both from state and
// the next apply creates them again, the source on the new metric.
func TestBusinessMetricSourceOfADeletedMetricIsPlannedAgain(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	sources := businessMetricSourceFake(api)
	config := businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } })`)
	var first string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(*terraform.State) error {
					first = businessMetricOnlyID(t, api)
					return nil
				},
			},
			{
				PreConfig: func() {
					api.Remove(businessMetricsPath, first)
					sources.set(first, nil)
				},
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("costnative_business_metric.m", plancheck.ResourceActionCreate),
						plancheck.ExpectResourceAction("costnative_business_metric_source.s", plancheck.ResourceActionCreate),
					},
				},
				Check: func(*terraform.State) error {
					id := businessMetricOnlyID(t, api)
					if id == first || sources.get(id) == nil {
						return fmt.Errorf("the source was not set on a new metric: metric %s, source %v", id, sources.get(id))
					}
					return nil
				},
			},
		},
	})
}

// A metric has one source, so one of a connection becomes the workspace's AI usage and back in place:
// each sends one PUT, without a connection for the AI usage, and each plans nothing more.
func TestBusinessMetricSourceMovesBetweenAConnectionAndAIUsage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	sources := businessMetricSourceFake(api)
	const address = "costnative_business_metric_source.s"
	connection := businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } })`)
	tokens := aiUsageSourceConfig(api, `{ aiUsage = { metric = "ai.tokens" } }`)
	filtered := aiUsageSourceConfig(api, `{ aiUsage = { metric = "ai.tokens", groupBy = ["customer"], filters = { team = "platform" } } }`)
	inPlace := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: tokens,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(address, "connection_id"),
					resource.TestCheckResourceAttr(address, "query", `{"aiUsage":{"metric":"ai.tokens"}}`),
					resource.TestCheckResourceAttr(address, "stored_query", `{"aiUsage":{"filters":{},"groupBy":[],"metric":"ai.tokens"}}`),
					func(*terraform.State) error {
						put := api.LastRequest(http.MethodPut, businessMetricsPath+"/"+businessMetricOnlyID(t, api)+"/source")
						if len(put.Body) != 2 || put.Body["type"] != "aiUsage" || put.Body["query"] == nil {
							return fmt.Errorf("sent %s, want the type and the query alone", put.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: filtered, ConfigPlanChecks: inPlace,
				Check: resource.TestCheckResourceAttr(address, "stored_query",
					`{"aiUsage":{"filters":{"team":"platform"},"groupBy":["customer"],"metric":"ai.tokens"}}`),
			},
			{
				Config: connection, ConfigPlanChecks: inPlace,
				Check: resource.TestCheckResourceAttr(address, "connection_id", testSourceConnection),
			},
			{
				Config: tokens, ConfigPlanChecks: inPlace,
				Check: func(*terraform.State) error {
					if source := sources.get(businessMetricOnlyID(t, api)); source["connectionId"] != nil {
						return fmt.Errorf("the source still reads a connection: %v", source)
					}
					return nil
				},
			},
			{Config: tokens, PlanOnly: true},
			{ResourceName: address, ImportState: true, ImportStateVerify: true, ImportStateVerifyIgnore: []string{"query"}},
			{
				// A connection's source set in the console is drift.
				PreConfig: func() {
					sources.set(businessMetricOnlyID(t, api), map[string]any{
						"type": "connection", "connectionId": testSourceConnection, "query": map[string]any{"metronome": map[string]any{"type": "usage", "groupBy": []any{}}}, "status": "pending", "readFromDate": "2025-11-19",
					})
				},
				Config: tokens, ConfigPlanChecks: inPlace,
			},
		},
	})
}

// Only a source that reads a connection needs the right over connections, which only an organization
// token holds: to set it, to replace it and to remove it. The workspace's AI usage needs none.
func TestBusinessMetricSourceNeedsConnectionRightsOnlyForAConnection(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricSourceFake(api)
	connection := businessMetricSourceConfig(api, `jsonencode({ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } })`)
	tokens := aiUsageSourceConfig(api, `{ aiUsage = { metric = "ai.tokens" } }`)
	withoutConnections := func() {
		workspace := testWorkspace
		api.Me(costnative.Me{TokenType: costnative.APITokenTypeWorkspace, TokenName: "workspace", WorkspaceID: &workspace,
			Capabilities: []costnative.APITokenCapability{
				costnative.APITokenCapabilityManageBusinessMetrics, costnative.APITokenCapabilityViewCostReports, costnative.APITokenCapabilityViewCosts,
			}})
	}
	withConnections := func() {
		api.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "organization", Capabilities: fakeapi.Capabilities()})
	}
	refused := regexp.MustCompile(`needs\s+an\s+organization\s+token`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{PreConfig: withoutConnections, Config: tokens},
			{Config: connection, ExpectError: refused},
			{PreConfig: withConnections, Config: connection},
			{PreConfig: withoutConnections, Config: tokens, ExpectError: refused},
			{Config: businessMetricConfig(api, "Customers", ""), ExpectError: refused},
			{PreConfig: withConnections, Config: businessMetricConfig(api, "Customers", "")},
		},
	})
}

// A source without a connection needs viewCosts, since the tokens it counts are cost data.
func TestBusinessMetricSourceOfAIUsageNeedsViewCosts(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricSourceFake(api)
	api.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "narrow", Capabilities: []costnative.APITokenCapability{
		costnative.APITokenCapabilityManageBusinessMetrics, costnative.APITokenCapabilityViewCostReports,
	}})

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      aiUsageSourceConfig(api, `{ aiUsage = { metric = "ai.tokens" } }`),
			ExpectError: regexp.MustCompile("lacks\\s+`viewCosts`"),
		}},
	})
}

// A source's metric is read before the source is set, so a metric that cannot be read leaves no source
// behind. A refused refresh or removal keeps the source, and a metric gone before the removal took its
// source with it.
func TestBusinessMetricSourceRefusedByTheAPIKeepsTheSource(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	sources := businessMetricSourceFake(api)
	id := api.NextID("bmt_")
	api.PutIn(businessMetricsPath, testWorkspace, id, map[string]any{"name": "Customers", "unit": "customers"})
	metric := businessMetricsPath + "/" + id
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric_source" "s" {
  business_metric_id = %q
  connection_id      = %q
  query              = jsonencode({ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } })
}
`, id, testSourceConnection)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   func() { refuseAs(api, http.MethodGet, metric, "Not readable now") },
				Config:      config,
				ExpectError: failedTo("read the business metric to set a source for", "Not readable now"),
			},
			{
				PreConfig: func() {
					if sent := writes(api); len(sent) != 0 {
						t.Errorf("sent %v for a metric that could not be read, want no write", sent)
					}
				},
				Config: config,
			},
			{
				PreConfig:   func() { refuseAs(api, http.MethodGet, metric, "Not readable now") },
				Config:      config,
				ExpectError: failedTo("read business metric source", "Not readable now"),
			},
			{
				PreConfig:   func() { refuseAs(api, http.MethodDelete, metric+"/source", "It is being read") },
				Config:      api.ProviderBlock(),
				ExpectError: failedTo("remove business metric source", "It is being read"),
			},
			{
				PreConfig: func() {
					if sources.get(id) == nil {
						t.Error("the source is gone after the refused removal")
					}
					api.BeforeNext(http.MethodDelete, metric+"/source", func() { api.Remove(businessMetricsPath, id) })
				},
				Config: api.ProviderBlock(),
			},
		},
	})
}
