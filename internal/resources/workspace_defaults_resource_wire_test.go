package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	someDefaults     = "costnative_workspace_defaults.d"
	firstDashboard   = "dsh_0000000000000000000001"
	secondDashboard  = "dsh_0000000000000000000002"
	openingFilter    = "flt_0000000000000000000001"
	defaultDashboard = "  default_dashboard_id = \"" + firstDashboard + "\"\n"
	defaultFilter    = "  report_defaults = { saved_filter_id = \"" + openingFilter + "\" }\n"
)

// workspaceDefaultsFake serves /v1/workspaces with testWorkspace in it, which Terraform does not manage.
func workspaceDefaultsFake(api *fakeapi.Server) {
	workspaceFake(api)
	stored := workspaceDefaults()
	stored["name"], stored["currency"] = "Platform", "EUR"
	api.Put(workspaces, testWorkspace, stored)
}

func workspaceDefaultsConfig(api *fakeapi.Server, attrs string) string {
	return inWorkspace(api, someDefaults, attrs)
}

// holdsDefaults checks the dashboard and the saved filter the API holds for the only workspace, nil for
// none.
func holdsDefaults(t *testing.T, api *fakeapi.Server, dashboard, filter any) resource.TestCheckFunc {
	t.Helper()
	return resource.ComposeAggregateTestCheckFunc(
		storedField(t, api, workspaces, "defaultDashboardId", dashboard),
		storedField(t, api, workspaces, "reportDefaults.savedFilterId", filter),
	)
}

func sentFilter(id any) map[string]any {
	return map[string]any{"reportDefaults": map[string]any{"savedFilterId": id}}
}

// The create names both defaults, one left out as null, and an update names only what changed. The rest of
// the workspace is never sent. Destroying clears both and leaves the workspace.
func TestWorkspaceDefaultsLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: workspaceDefaultsConfig(api, defaultDashboard),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(someDefaults, "id", testWorkspace),
					resource.TestCheckResourceAttr(someDefaults, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(someDefaults, "default_dashboard_id", firstDashboard),
					resource.TestCheckNoResourceAttr(someDefaults, "report_defaults.saved_filter_id"),
					lastUpdate(t, api, workspaces, map[string]any{
						"defaultDashboardId": firstDashboard, "reportDefaults": map[string]any{"savedFilterId": nil},
					}),
				),
			},
			{
				Config:           workspaceDefaultsConfig(api, defaultDashboard+defaultFilter),
				ConfigPlanChecks: updatesInPlace(someDefaults),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(someDefaults, "report_defaults.saved_filter_id", openingFilter),
					lastUpdate(t, api, workspaces, sentFilter(openingFilter)),
				),
			},
			{
				Config: workspaceDefaultsConfig(api, "  default_dashboard_id = \""+secondDashboard+"\"\n"+defaultFilter),
				Check:  lastUpdate(t, api, workspaces, map[string]any{"defaultDashboardId": secondDashboard}),
			},
			{Config: workspaceDefaultsConfig(api, "  default_dashboard_id = \""+secondDashboard+"\"\n"+defaultFilter), PlanOnly: true},
		},
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(
			holdsDefaults(t, api, nil, nil),
			storedField(t, api, workspaces, "name", "Platform"),
			storedField(t, api, workspaces, "reportDefaults.granularity", "cumulative"),
			lastUpdate(t, api, workspaces, map[string]any{
				"defaultDashboardId": nil, "reportDefaults": map[string]any{"savedFilterId": nil},
			}),
		),
	})
}

// Each default removed from the configuration leaves the workspace without it and keeps the other.
func TestWorkspaceDefaultRemovedIsCleared(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		kept              string
		dashboard, filter any
		sent              map[string]any
	}{
		"the dashboard":    {defaultFilter, nil, openingFilter, map[string]any{"defaultDashboardId": nil}},
		"the saved filter": {defaultDashboard, firstDashboard, nil, sentFilter(nil)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceDefaultsFake(api)
			testRemoval(t, removal{
				with:    workspaceDefaultsConfig(api, defaultDashboard+defaultFilter),
				without: workspaceDefaultsConfig(api, c.kept),
				reset: resource.ComposeAggregateTestCheckFunc(
					holdsDefaults(t, api, c.dashboard, c.filter), lastUpdate(t, api, workspaces, c.sent)),
			})
		})
	}
}

// Creating the resource takes the place of what the workspace has, and a default moved in the console
// afterwards is planned back, by an update that sends it alone.
func TestWorkspaceDefaultsReplaceWhatTheWorkspaceHas(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	moved := func() {
		api.Update(workspaces, testWorkspace, func(obj map[string]any) { obj["defaultDashboardId"] = secondDashboard })
	}
	moved()
	config := workspaceDefaultsConfig(api, defaultFilter)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config, Check: holdsDefaults(t, api, nil, openingFilter)},
			{
				PreConfig: moved, Config: config, ConfigPlanChecks: updatesInPlace(someDefaults),
				Check: lastUpdate(t, api, workspaces, map[string]any{"defaultDashboardId": nil}),
			},
		},
	})
}

func TestWorkspaceDefaultsAreImportedByTheWorkspacesID(t *testing.T) {
	t.Parallel()
	for name, attrs := range map[string]string{"with both": defaultDashboard + defaultFilter, "with none": ""} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceDefaultsFake(api)
			if attrs != "" {
				api.Update(workspaces, testWorkspace, func(obj map[string]any) {
					fakeapi.Merge(obj, map[string]any{
						"defaultDashboardId": firstDashboard, "reportDefaults": map[string]any{"savedFilterId": openingFilter},
					})
				})
			}
			config := workspaceDefaultsConfig(api, attrs)
			testImport(t, imported{address: someDefaults, config: config, id: testWorkspace})
			testImportRefused(t, someDefaults, config, firstDashboard, "wsp_...")
		})
	}
}

// The version is the whole workspace's. A change to another part of it between the plan and the write is
// not one to the defaults, so the write goes on. A default moved then is not overwritten.
func TestWorkspaceDefaultsUpdateRacingAnotherChange(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change  func(obj map[string]any)
		refused *regexp.Regexp
	}{
		"the workspace's name": {func(obj map[string]any) { obj["name"] = "Platform EU" }, nil},
		"the default changed":  {func(obj map[string]any) { obj["defaultDashboardId"] = "dsh_0000000000000000000003" }, regexp.MustCompile(`Workspace defaults changed outside Terraform`)},
		"the default kept": {
			func(obj map[string]any) { obj["reportDefaults"].(map[string]any)["savedFilterId"] = nil }, regexp.MustCompile(`Workspace defaults changed outside Terraform`),
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceDefaultsFake(api)
			next := workspaceDefaultsConfig(api, "  default_dashboard_id = \""+secondDashboard+"\"\n"+defaultFilter)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: workspaceDefaultsConfig(api, defaultDashboard+defaultFilter)},
					{
						PreConfig: func() {
							api.BeforeNext(http.MethodPatch, workspaces+"/"+testWorkspace, func() { api.Update(workspaces, testWorkspace, c.change) })
						},
						Config: next, ExpectError: c.refused,
					},
					// The next run reads what changed, and applies over it.
					{Config: next, Check: holdsDefaults(t, api, secondDashboard, openingFilter)},
				},
			})
		})
	}
}

// managedDefaultsConfig is a workspace, a dashboard in it that another version replaces, and that
// dashboard as the workspace's default.
func managedDefaultsConfig(api *fakeapi.Server, workspace, version, defaults string) string {
	return workspaceConfig(api, workspace, "") + fmt.Sprintf(`
resource "terraform_data" "version" {
  input = %q
}

resource "costnative_dashboard" "d" {
  workspace_id = costnative_workspace.w.id
  name         = "Overview"

  lifecycle {
    replace_triggered_by = [terraform_data.version]
  }
}

resource "costnative_workspace_defaults" "d" {
  workspace_id = costnative_workspace.w.id
%s}
`, version, defaults)
}

// The workspace and its defaults have one version, which each moves for the other when both change in one
// run or are destroyed together. Neither takes that for a change made outside Terraform.
func TestWorkspaceAndItsDefaultsChangeInOneRun(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	dashboardFake(api)
	const managed = "  default_dashboard_id = costnative_dashboard.d.id\n"
	both := managedDefaultsConfig(api, "Platform EU", "1", managed+defaultFilter)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: managedDefaultsConfig(api, "Platform", "1", managed)},
			{
				Config: both,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(aWorkspace, plancheck.ResourceActionUpdate),
					plancheck.ExpectResourceAction(someDefaults, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					storedField(t, api, workspaces, "name", "Platform EU"),
					storedField(t, api, workspaces, "reportDefaults.savedFilterId", openingFilter),
				),
			},
			{Config: both, PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(workspaces); len(ids) != 0 {
				return fmt.Errorf("workspaces left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Replacing the default dashboard deletes the old one first, which takes it out of the defaults and moves
// the workspace's version. The update that names the new one goes on.
func TestWorkspaceDefaultsFollowAReplacedDashboard(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceFake(api)
	dashboardFake(api)
	const managed = "  default_dashboard_id = costnative_dashboard.d.id\n"
	var first string
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: managedDefaultsConfig(api, "Platform", "1", managed),
				Check: func(*terraform.State) error {
					first = dashboardOnlyID(t, api)
					return nil
				},
			},
			{
				PreConfig: func() {
					api.BeforeNext(http.MethodDelete, dashboardPath+"/"+first, func() {
						api.Update(workspaces, onlyID(t, api, workspaces), func(obj map[string]any) { obj["defaultDashboardId"] = nil })
					})
				},
				Config: managedDefaultsConfig(api, "Platform", "2", managed),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(dashboardAddress, plancheck.ResourceActionReplace),
					plancheck.ExpectResourceAction(someDefaults, plancheck.ResourceActionUpdate),
				}},
				Check: func(s *terraform.State) error {
					second := dashboardOnlyID(t, api)
					if second == first {
						return fmt.Errorf("the dashboard is still %s, want it replaced", first)
					}
					return storedField(t, api, workspaces, "defaultDashboardId", second)(s)
				},
			},
		},
	})
}

func TestWorkspaceDefaultsOfADeletedWorkspaceArePlannedAgain(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	config := workspaceDefaultsConfig(api, defaultDashboard)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() { api.Remove(workspaces, testWorkspace) },
				Config:    config, PlanOnly: true, ExpectNonEmptyPlan: true,
			},
		},
	})
}

// A default is named, changed and cleared with the right to change what it names, and a resource naming
// none needs only the workspace's. A workspace token has neither.
func TestWorkspaceDefaultsNeedTheRightOverWhatTheyName(t *testing.T) {
	t.Parallel()
	with := func(api *fakeapi.Server, capabilities ...costnative.APITokenCapability) func() {
		return func() {
			api.Me(costnative.Me{TokenType: costnative.APITokenTypeOrganization, TokenName: "narrow", Capabilities: append(
				[]costnative.APITokenCapability{costnative.APITokenCapabilityViewWorkspace, costnative.APITokenCapabilityUpdateWorkspace}, capabilities...)})
		}
	}
	for name, c := range map[string]struct {
		attrs      string
		capability costnative.APITokenCapability
	}{
		"a dashboard":    {defaultDashboard, costnative.APITokenCapabilityUpdateDashboard},
		"a saved filter": {defaultFilter, costnative.APITokenCapabilityUpdateSavedFilter},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			workspaceDefaultsFake(api)
			lacks := regexp.MustCompile("lacks\\s+`" + string(c.capability) + "`")
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{PreConfig: with(api), Config: workspaceDefaultsConfig(api, "")},
					{Config: workspaceDefaultsConfig(api, c.attrs), ExpectError: lacks},
					{PreConfig: with(api, c.capability), Config: workspaceDefaultsConfig(api, c.attrs)},
					{PreConfig: with(api), Config: workspaceDefaultsConfig(api, ""), ExpectError: lacks},
					{Config: api.ProviderBlock(), ExpectError: lacks},
					{PreConfig: with(api, c.capability), Config: api.ProviderBlock()},
				},
			})
		})
	}
	t.Run("a workspace token", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		workspaceDefaultsFake(api)
		api.Me(workspaceToken())
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{{
				Config: workspaceDefaultsConfig(api, defaultDashboard), ExpectError: regexp.MustCompile(`needs\s+an\s+organization\s+token`),
			}},
		})
	})
}

func TestWorkspaceDefaultsCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	workspace := func() string { return workspaces + "/" + testWorkspace }
	refused := func(capability costnative.APITokenCapability) func() {
		return refuseNext(api, http.MethodPatch, workspace, capability)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   refused(costnative.APITokenCapabilityUpdateDashboard),
				Config:      workspaceDefaultsConfig(api, defaultDashboard),
				ExpectError: lacksCapability("Failed to set workspace defaults", costnative.APITokenCapabilityUpdateDashboard),
			},
			{Config: workspaceDefaultsConfig(api, defaultDashboard)},
			{
				PreConfig:   refused(costnative.APITokenCapabilityUpdateSavedFilter),
				Config:      workspaceDefaultsConfig(api, defaultDashboard+defaultFilter),
				ExpectError: lacksCapability("Failed to update workspace defaults", costnative.APITokenCapabilityUpdateSavedFilter),
			},
			{
				PreConfig:   refused(costnative.APITokenCapabilityUpdateWorkspace),
				Config:      workspaceDefaultsConfig(api, defaultDashboard),
				Destroy:     true,
				ExpectError: lacksCapability("Failed to clear workspace defaults", costnative.APITokenCapabilityUpdateWorkspace),
			},
		},
	})
}

func TestWorkspaceDefaultsRefuseAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	refusedAtPlan(t, api, map[string]refusedConfig{
		"a dashboard of another kind":    {workspaceDefaultsConfig(api, "  default_dashboard_id = \""+openingFilter+"\"\n"), "dsh_"},
		"a saved filter of another kind": {workspaceDefaultsConfig(api, "  report_defaults = { saved_filter_id = \""+firstDashboard+"\" }\n"), "flt_"},
		"report defaults naming nothing": {workspaceDefaultsConfig(api, "  report_defaults = {}\n"), `"saved_filter_id" is required`},
	})
}

// A refused refresh keeps the defaults managed, and an update refused as stale whose workspace cannot be
// read again overwrites nothing.
func TestWorkspaceDefaultsOfAWorkspaceThatCannotBeReadAreKept(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	workspace := workspaces + "/" + testWorkspace
	next := workspaceDefaultsConfig(api, "  default_dashboard_id = \""+secondDashboard+"\"\n"+defaultFilter)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: workspaceDefaultsConfig(api, defaultDashboard+defaultFilter)},
			{
				PreConfig:   func() { refuseAs(api, http.MethodGet, workspace, "Not readable now") },
				Config:      next,
				ExpectError: failedTo("read workspace defaults", "Not readable now"),
			},
			{
				PreConfig: func() {
					api.BeforeNext(http.MethodPatch, workspace, func() {
						api.Update(workspaces, testWorkspace, func(map[string]any) {})
						refuseAs(api, http.MethodGet, workspace, "Not readable now")
					})
				},
				Config:      next,
				ExpectError: failedTo("update workspace defaults", rereadRefused),
			},
			{
				PreConfig: func() {
					if err := holdsDefaults(t, api, firstDashboard, openingFilter)(nil); err != nil {
						t.Error(err)
					}
				},
				Config:           next,
				ConfigPlanChecks: updatesInPlace(someDefaults),
				Check:            holdsDefaults(t, api, secondDashboard, openingFilter),
			},
		},
	})
}

// It has a plan of its own, which names the workspace as every other resource's does.
func TestWorkspaceDefaultsPlanTheWorkspaceTheyGoTo(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	workspaceDefaultsFake(api)
	config := workspaceDefaultsConfig(api, defaultDashboard)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: noWorkspace(api, config), PlanOnly: true, ExpectError: regexp.MustCompile(`No workspace to create it in`)},
			{Config: withoutWorkspace(api, config, testWorkspace), ConfigPlanChecks: plansWorkspace(someDefaults, testWorkspace)},
		},
	})
}
