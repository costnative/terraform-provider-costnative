package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// olderStateServer hands the provider the state an older version of it wrote: the one stored, with the
// attributes since removed put back by older.
type olderStateServer struct {
	tfprotov6.ProviderServer
	older func(state map[string]any)
}

func (s olderStateServer) UpgradeResourceState(
	ctx context.Context, req *tfprotov6.UpgradeResourceStateRequest,
) (*tfprotov6.UpgradeResourceStateResponse, error) {
	var state map[string]any
	if err := json.Unmarshal(req.RawState.JSON, &state); err != nil {
		return nil, err
	}
	s.older(state)
	raw, err := json.Marshal(state)
	if err != nil {
		return nil, err
	}
	return s.ProviderServer.UpgradeResourceState(ctx, &tfprotov6.UpgradeResourceStateRequest{
		TypeName: req.TypeName, Version: req.Version, RawState: &tfprotov6.RawState{JSON: raw},
	})
}

// each calls set with every object of a list in the state.
func each(list any, set func(int, map[string]any)) {
	items, _ := list.([]any)
	for i, item := range items {
		if object, ok := item.(map[string]any); ok {
			set(i, object)
		}
	}
}

// What an older version of the provider applied plans nothing under this one, and an object it wrote is
// changed without touching the parts whose arguments it no longer has.
func TestStateOfAnOlderProviderPlansNothing(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		serve  func(api *fakeapi.Server)
		config func(api *fakeapi.Server) string
		older  func(state map[string]any)
	}{
		"an alert's blocks with a text and a savings view": {
			serve: fakeCostAlerts,
			config: func(api *fakeapi.Server) string {
				return costAlertConfig(api, "Spend", 20, `  blocks = [
    { type = "topGroups", limit = 10, group_by = [{ dimension = "serviceName" }] },
    { type = "changes", min_amount = "12.5", group_by = [{ dimension = "tag", key = "team" }] },
  ]
`)
			},
			older: func(state map[string]any) {
				each(state["blocks"], func(_ int, block map[string]any) { block["text"], block["savings_view_id"] = nil, nil })
			},
		},
		"a budget's periods with their last days": {
			serve:  fakeBudgets,
			config: func(api *fakeapi.Server) string { return budgetPeriodsConfig(api, "month", "500") },
			older: func(state map[string]any) {
				each(state["periods"], func(i int, period map[string]any) {
					period["end_date"] = []string{"2026-10-31", "2026-11-30"}[i]
				})
			},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			c.serve(api)
			read := false
			older := map[string]func() (tfprotov6.ProviderServer, error){
				"costnative": func() (tfprotov6.ProviderServer, error) {
					server, err := providerserver.NewProtocol6WithError(provider.New("test")())()
					if err != nil {
						return nil, err
					}
					return olderStateServer{server, func(state map[string]any) {
						read = true
						c.older(state)
					}}, nil
				},
			}
			config := c.config(api)
			resource.UnitTest(t, resource.TestCase{
				Steps: []resource.TestStep{
					{ProtoV6ProviderFactories: factories, Config: config},
					{ProtoV6ProviderFactories: older, Config: config, PlanOnly: true},
				},
			})
			if !read {
				t.Error("the older state was never read")
			}
			if sent := writes(api); len(sent) != 2 {
				t.Errorf("writes = %v, want the create and the delete alone", sent)
			}
		})
	}
}

// A configuration written for an older provider still names a period's last day. Terraform drops an
// argument a nested object does not have, so the configuration keeps planning nothing until it is rewritten.
func TestBudgetPeriodsThatStillNameTheirLastDayPlanNothing(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeBudgets(api)
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_budget" "b" {
  workspace_id  = %q
  name          = "Ramp"
  currency      = "EUR"
  start_date    = "2026-10-01"
  interval_unit = "month"
  periods = [{ start_date = "2026-10-01", end_date = "2026-10-31", amount = "500" }]
}
`, testWorkspace)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps:                    []resource.TestStep{{Config: config}, {Config: config, PlanOnly: true}},
	})
}

// A source an older version of the provider applied held its query without the name of what it reads. With
// that name written into the configuration, the first plan reads the source and plans nothing.
func TestSourceOfAnOlderProviderPlansNothing(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		config                func(api *fakeapi.Server, query string) string
		query, held, heldFull string
	}{
		"a connection's query": {
			func(api *fakeapi.Server, query string) string {
				return businessMetricSourceConfig(api, "jsonencode("+query+")")
			},
			`{ metronome = { type = "usage", billableMetricId = "8deed800-1b7a-495d-a207-6c52bac54dc9" } }`,
			`{"billableMetricId":"8deed800-1b7a-495d-a207-6c52bac54dc9","kind":"usage"}`,
			`{"billableMetricId":"8deed800-1b7a-495d-a207-6c52bac54dc9","byCustomer":false,"kind":"usage"}`,
		},
		"the workspace's AI usage": {
			aiUsageSourceConfig,
			`{ aiUsage = { metric = "ai.tokens", groupBy = ["customer"] } }`,
			`{"groupBy":["customer"],"metric":"ai.tokens"}`,
			`{"filters":{},"groupBy":["customer"],"metric":"ai.tokens"}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			businessMetricSourceFake(api)
			reads := func() int {
				return len(api.Requests(http.MethodGet, businessMetricsPath+"/"+businessMetricOnlyID(t, api)))
			}
			var before int
			held := false
			older := map[string]func() (tfprotov6.ProviderServer, error){
				"costnative": func() (tfprotov6.ProviderServer, error) {
					server, err := providerserver.NewProtocol6WithError(provider.New("test")())()
					if err != nil {
						return nil, err
					}
					return olderStateServer{server, func(state map[string]any) {
						// The metric and its source each read the metric once. From then on the state is this version's own.
						if _, isSource := state["stored_query"]; isSource && reads() < before+2 {
							state["query"], state["stored_query"] = c.held, c.heldFull
							held = true
						}
					}}, nil
				},
			}
			config := c.config(api, c.query)
			resource.UnitTest(t, resource.TestCase{
				Steps: []resource.TestStep{
					{ProtoV6ProviderFactories: factories, Config: config},
					{
						PreConfig:                func() { before = reads() },
						ProtoV6ProviderFactories: older, Config: config,
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
					},
				},
			})
			if !held {
				t.Error("the older state was never read")
			}
			if sent := writes(api); len(sent) != 4 {
				t.Errorf("writes = %v, want the creates and the deletes alone", sent)
			}
		})
	}
}
