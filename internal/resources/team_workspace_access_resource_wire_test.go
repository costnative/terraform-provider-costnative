package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	teamWorkspace = "wsp_0000000000000000000002"
	aGrant        = "costnative_team_workspace_access.a"
)

// teamAccess is the workspace access the fake holds, team to workspace, and the workspaces the token
// cannot view. Terraform refreshes in parallel.
type teamAccess struct {
	mu     sync.Mutex
	grants map[string]map[string]map[string]any
	// unseen is what GET /v1/workspaces/{id} answers for a workspace outside the token's scope.
	unseen map[string]fakeapi.Response
}

// hide puts workspace outside the token's scope, as a token bounded by a member who is not an Owner
// sees only that member's workspaces: a read of its grants finds none, and reading the workspace
// answers with answer.
func (a *teamAccess) hide(workspace string, answer fakeapi.Response) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.unseen[workspace] = answer
}

func (a *teamAccess) show(workspace string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.unseen, workspace)
}

// level is empty for no grant.
func (a *teamAccess) level(team, workspace string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	level, _ := a.grants[team][workspace]["accessLevel"].(string)
	return level
}

func (a *teamAccess) remove(team, workspace string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.grants[team], workspace)
}

// edit is a change made to a grant in the console.
func (a *teamAccess) edit(team, workspace string, fields map[string]any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	maps.Copy(a.grants[team][workspace], fields)
}

// apply writes what a request says into the grant, its report defaults beside the rest. A PUT starts from
// a grant without defaults, a PATCH keeps what it leaves out.
func (a *teamAccess) apply(team, workspace string, body map[string]any, replaces bool) fakeapi.Response {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.grants[team] == nil {
		a.grants[team] = map[string]map[string]any{}
	}
	grant := a.grants[team][workspace]
	if grant == nil || replaces {
		grant = map[string]any{"workspaceId": workspace, "workspaceName": "Prod",
			"defaultDashboardId": nil, "reportDefaults": map[string]any{"savedFilterId": nil, "costBasis": nil}}
		a.grants[team][workspace] = grant
	}
	for _, field := range []string{"accessLevel", "defaultDashboardId"} {
		if value, ok := body[field]; ok {
			grant[field] = value
		}
	}
	if sent, ok := body["reportDefaults"].(map[string]any); ok {
		stored := maps.Clone(grant["reportDefaults"].(map[string]any))
		maps.Copy(stored, sent)
		grant["reportDefaults"] = stored
	}
	return fakeapi.JSON(maps.Clone(grant))
}

// fakeTeamAccess serves each team's workspace access. Like the API, it lists the grants only to a token
// carrying viewWorkspace, and only on the workspaces the token can view, which /v1/workspaces/{id}
// answers for.
func fakeTeamAccess(api *fakeapi.Server) *teamAccess {
	access := &teamAccess{grants: map[string]map[string]map[string]any{}, unseen: map[string]fakeapi.Response{}}
	const grant = teams + "/{id}/workspaces/{workspace}"
	api.Handle("GET "+grant, func(r fakeapi.Request) fakeapi.Response {
		if !api.Carries(costnative.APITokenCapabilityViewWorkspace) {
			return fakeapi.MissingCapability(costnative.APITokenCapabilityViewWorkspace)
		}
		if _, ok := api.Get(teams, r.PathValue("id")); !ok {
			return fakeapi.NotFound()
		}
		access.mu.Lock()
		defer access.mu.Unlock()
		stored, ok := access.grants[r.PathValue("id")][r.PathValue("workspace")]
		if _, hidden := access.unseen[r.PathValue("workspace")]; hidden || !ok {
			return fakeapi.NotFound()
		}
		return fakeapi.JSON(maps.Clone(stored))
	})
	api.Handle("GET "+workspaces+"/{id}", func(r fakeapi.Request) fakeapi.Response {
		if !api.Carries(costnative.APITokenCapabilityViewWorkspace) {
			return fakeapi.MissingCapability(costnative.APITokenCapabilityViewWorkspace)
		}
		access.mu.Lock()
		defer access.mu.Unlock()
		if answer, hidden := access.unseen[r.PathValue("id")]; hidden {
			return answer
		}
		return fakeapi.JSON(map[string]any{"id": r.PathValue("id"), "name": "Prod", "currency": "EUR"})
	})
	api.Handle("PUT "+grant, func(r fakeapi.Request) fakeapi.Response {
		if _, ok := api.Get(teams, r.PathValue("id")); !ok {
			return fakeapi.NotFound()
		}
		return access.apply(r.PathValue("id"), r.PathValue("workspace"), r.Body, true)
	})
	api.Handle("PATCH "+grant, func(r fakeapi.Request) fakeapi.Response {
		if access.level(r.PathValue("id"), r.PathValue("workspace")) == "" {
			return fakeapi.NotFound()
		}
		return access.apply(r.PathValue("id"), r.PathValue("workspace"), r.Body, false)
	})
	api.Handle("DELETE "+grant, func(r fakeapi.Request) fakeapi.Response {
		if access.level(r.PathValue("id"), r.PathValue("workspace")) == "" {
			return fakeapi.NotFound()
		}
		access.remove(r.PathValue("id"), r.PathValue("workspace"))
		return fakeapi.NoContent()
	})
	return access
}

// grantConfig is a grant of level on a team Terraform does not manage, so removing or destroying it
// reaches only the grant and the team outlives it.
func grantConfig(api *fakeapi.Server, team, level string, attrs ...string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team_workspace_access" "a" {
  team_id      = %q
  workspace_id = %q
  access_level = %q
%s}
`, team, teamWorkspace, level, strings.Join(attrs, ""))
}

// grantedTeam is a fake holding one team, its ID and the path of its grant on teamWorkspace.
func grantedTeam(t *testing.T) (api *fakeapi.Server, access *teamAccess, team, grant string) {
	t.Helper()
	api = fakeapi.New(t)
	access = teamFake(api)
	team = api.NextID("team_")
	api.Put(teams, team, map[string]any{"name": "Platform", "visibility": "organization", "isSystemTeam": false, "memberCount": 0,
		"anomalyChannelIds": []any{}, "createdAt": "2026-10-01T09:30:00Z"})
	return api, access, team, teams + "/" + team + "/workspaces/" + teamWorkspace
}

// sentOnce checks how many requests of method the grant has had and what the last one sent.
func sentOnce(api *fakeapi.Server, method, grant string, count int, want map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		calls := api.Requests(method, grant)
		if len(calls) != count {
			return fmt.Errorf("%s %s sent %d times, want %d", method, grant, len(calls), count)
		}
		if last := calls[count-1]; !reflect.DeepEqual(last.Body, want) {
			return fmt.Errorf("%s sent %s, want %v", method, last.Raw, want)
		}
		return nil
	}
}

const (
	aDefaultDashboard = "dsh_0000000000000000000001"
	aDefaultFilter    = "flt_0000000000000000000001"
)

// The level and every default go in one request, on the create and on each change, which sends only what
// changed.
func TestTeamWorkspaceAccessLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api, access, team, grant := grantedTeam(t)
	defaults := []string{
		fmt.Sprintf("  default_dashboard_id = %q\n", aDefaultDashboard),
		fmt.Sprintf("  report_defaults = { saved_filter_id = %q, cost_basis = \"billed\" }\n", aDefaultFilter),
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: grantConfig(api, team, "canView", defaults...),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aGrant, "id", team+":"+teamWorkspace),
					sentOnce(api, http.MethodPut, grant, 1, map[string]any{
						"accessLevel": "canView", "defaultDashboardId": aDefaultDashboard,
						"reportDefaults": map[string]any{"savedFilterId": aDefaultFilter, "costBasis": "billed"},
					}),
				),
			},
			{Config: grantConfig(api, team, "canView", defaults...), PlanOnly: true},
			{ResourceName: aGrant, ImportState: true, ImportStateId: team + ":" + teamWorkspace, ImportStateVerify: true},
			{
				Config: grantConfig(api, team, "canEdit", defaults...), ConfigPlanChecks: updatesInPlace(aGrant),
				Check: sentOnce(api, http.MethodPatch, grant, 1, map[string]any{"accessLevel": "canEdit"}),
			},
			{
				// Changed in the console: the refresh reads it, and the apply sets that default back alone.
				PreConfig: func() {
					access.edit(team, teamWorkspace, map[string]any{
						"reportDefaults": map[string]any{"savedFilterId": aDefaultFilter, "costBasis": "list"},
					})
				},
				Config:           grantConfig(api, team, "canEdit", defaults...),
				ConfigPlanChecks: updatesInPlace(aGrant),
				Check: sentOnce(api, http.MethodPatch, grant, 2, map[string]any{
					"reportDefaults": map[string]any{"costBasis": "billed"},
				}),
			},
			{
				Config: grantConfig(api, team, "canEdit"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr(aGrant, "default_dashboard_id"),
					resource.TestCheckNoResourceAttr(aGrant, "report_defaults.saved_filter_id"),
					resource.TestCheckNoResourceAttr(aGrant, "report_defaults.cost_basis"),
					sentOnce(api, http.MethodPatch, grant, 3, map[string]any{
						"defaultDashboardId": nil, "reportDefaults": map[string]any{"savedFilterId": nil, "costBasis": nil},
					}),
				),
			},
			{Config: grantConfig(api, team, "canEdit"), PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error {
			if level := access.level(team, teamWorkspace); level != "" {
				return fmt.Errorf("the team keeps %s after destroy", level)
			}
			return nil
		},
	})
}

// Each default removed is cleared by its own field and leaves the others alone.
func TestTeamWorkspaceAccessDefaultRemovedIsCleared(t *testing.T) {
	t.Parallel()
	reports := func(attributes string) string { return "  report_defaults = { " + attributes + " }\n" }
	filter, basis := fmt.Sprintf("saved_filter_id = %q", aDefaultFilter), `cost_basis = "effective"`
	for name, c := range map[string]struct {
		with, without string
		want          map[string]any
	}{
		"the dashboard":          {fmt.Sprintf("  default_dashboard_id = %q\n", aDefaultDashboard), "", map[string]any{"defaultDashboardId": nil}},
		"the saved filter alone": {reports(filter), "", map[string]any{"reportDefaults": map[string]any{"savedFilterId": nil}}},
		"the cost basis alone":   {reports(basis), "", map[string]any{"reportDefaults": map[string]any{"costBasis": nil}}},
		"the saved filter beside a cost basis": {reports(filter + ", " + basis), reports(basis),
			map[string]any{"reportDefaults": map[string]any{"savedFilterId": nil}}},
		"the cost basis beside a saved filter": {reports(filter + ", " + basis), reports(filter),
			map[string]any{"reportDefaults": map[string]any{"costBasis": nil}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, _, team, grant := grantedTeam(t)
			testRemoval(t, removal{
				with:    grantConfig(api, team, "canView", c.with),
				without: grantConfig(api, team, "canView", c.without),
				reset:   sentOnce(api, http.MethodPatch, grant, 1, c.want),
			})
		})
	}
}

// The API refuses a default on a noAccess grant, so the plan does, before the grant is written.
func TestTeamWorkspaceAccessRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api, _, team, _ := grantedTeam(t)
	step := func(level, attr, want string) resource.TestStep {
		return resource.TestStep{Config: grantConfig(api, team, level, attr), PlanOnly: true, ExpectError: regexp.MustCompile(want)}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			step("noAccess", fmt.Sprintf("  default_dashboard_id = %q\n", aDefaultDashboard), `No default dashboard without access`),
			step("noAccess", fmt.Sprintf("  report_defaults = { saved_filter_id = %q }\n", aDefaultFilter), `No report defaults without access`),
			step("noAccess", "  report_defaults = { cost_basis = \"billed\" }\n", `No report defaults without access`),
			step("canView", "  report_defaults = { cost_basis = \"amortized\" }\n", `value must be one of`),
			step("canView", "  report_defaults = {}\n", `At least one attribute out of`),
			step("admin", "", `value must be one of`),
		},
	})
	testImportRefused(t, aGrant, grantConfig(api, team, "canView"), team, "team_...:wsp_...")
}

// A refused request leaves the grant as it was, since the level and its defaults go together.
func TestTeamWorkspaceAccessRefusedChangeChangesNothing(t *testing.T) {
	t.Parallel()
	api, access, team, grant := grantedTeam(t)
	changed := grantConfig(api, team, "canEdit", fmt.Sprintf("  default_dashboard_id = %q\n", aDefaultDashboard))
	missing := fakeapi.Problem(http.StatusNotFound, "not_found", "The dashboard was not found")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() { api.FailNext(http.MethodPut, grant, missing) }, Config: changed,
				ExpectError: regexp.MustCompile(`Failed to set team workspace access(.|\n)*was\s+not\s+found`),
			},
			{
				PreConfig: func() {
					if level := access.level(team, teamWorkspace); level != "" {
						t.Errorf("access = %q, want none", level)
					}
				},
				Config: grantConfig(api, team, "canView"),
			},
			{
				PreConfig: func() { api.FailNext(http.MethodPatch, grant, missing) }, Config: changed,
				ExpectError: regexp.MustCompile(`Failed to change team workspace access(.|\n)*was\s+not\s+found`),
			},
			{Config: grantConfig(api, team, "canView"), PlanOnly: true},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, grant, fakeapi.Problem(http.StatusConflict, "conflict", "Access is being rebuilt"))
				},
				Config:      grantConfig(api, team, "canView"),
				ExpectError: regexp.MustCompile(`Failed to read team workspace access(.|\n)*being\s+rebuilt`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, grant, fakeapi.Problem(http.StatusConflict, "conflict", "Access is in use"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to remove team workspace access(.|\n)*in\s+use`),
			},
		},
	})
}

func TestTeamWorkspaceAccessRemovedOutsideTerraformIsSetAgain(t *testing.T) {
	t.Parallel()
	api, access, team, _ := grantedTeam(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: grantConfig(api, team, "canView")},
			{
				PreConfig: func() { access.remove(team, teamWorkspace) },
				Config:    grantConfig(api, team, "canView"), PlanOnly: true, ExpectNonEmptyPlan: true,
			},
		},
	})
}

// cannotReadGrants matches the refresh refused because the token cannot see a team's grants.
var cannotReadGrants = lacksCapability("Failed to read team workspace access", costnative.APITokenCapabilityViewWorkspace)

// grantHeld checks the DELETEs the grant has had and the level it is at, empty for none.
func grantHeld(api *fakeapi.Server, access *teamAccess, team, grant string, deletes int, level string) error {
	if sent := len(api.Requests(http.MethodDelete, grant)); sent != deletes {
		return fmt.Errorf("DELETE %s sent %d times, want %d", grant, sent, deletes)
	}
	if got := access.level(team, teamWorkspace); got != level {
		return fmt.Errorf("access = %q, want %q", got, level)
	}
	return nil
}

// A token without viewWorkspace is listed none of a team's grants, so a grant missing from the list is
// not one removed. A refresh, an import, a removal and a destroy each fail naming the capability, rather
// than succeed without a DELETE while the team keeps its access. With the capability, both revoke.
func TestTeamWorkspaceAccessIsNotSilentlyKeptUnderATokenWithoutViewWorkspace(t *testing.T) {
	t.Parallel()
	api, access, team, grant := grantedTeam(t)
	held := func(deletes int, level string) error { return grantHeld(api, access, team, grant, deletes, level) }
	narrow := func() { api.Me(without(costnative.APITokenCapabilityViewWorkspace)) }
	// wide checks the narrow step kept the grant, then goes back to a token carrying viewWorkspace.
	wide := func(deletes int, level string) func() {
		return func() {
			if err := held(deletes, level); err != nil {
				t.Error(err)
			}
			api.Me(without())
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: grantConfig(api, team, "canEdit")},
			{PreConfig: narrow, Config: grantConfig(api, team, "canEdit"), PlanOnly: true, ExpectError: cannotReadGrants},
			{ResourceName: aGrant, ImportState: true, ImportStateId: team + ":" + teamWorkspace, ExpectError: cannotReadGrants},
			{Config: api.ProviderBlock(), ExpectError: cannotReadGrants},
			{
				PreConfig: wide(0, "canEdit"), Config: api.ProviderBlock(),
				Check: func(*terraform.State) error { return held(1, "") },
			},
			{Config: grantConfig(api, team, "canView")},
			{PreConfig: narrow, Config: grantConfig(api, team, "canView"), Destroy: true, ExpectError: cannotReadGrants},
			{PreConfig: wide(1, "canView"), Config: grantConfig(api, team, "canView"), PlanOnly: true},
		},
		CheckDestroy: func(*terraform.State) error { return held(2, "") },
	})
}

// boundedTokens is the tokens that see only some of the organization's workspaces, and are answered not
// found for the rest: one whose creator is no Owner, which cannot manage workspace access, and one of
// another workspace.
func boundedTokens() map[string]costnative.Me {
	return map[string]costnative.Me{
		"member":    without(costnative.APITokenCapabilityManageWorkspaceAccess),
		"workspace": workspaceToken(),
	}
}

// A token bounded by a member who is not an Owner, or a workspace token, is listed only the grants on
// the workspaces it can view, so a grant missing from the list on any other workspace is not one removed:
// a refresh keeps it with its level, and removing it from configuration and destroying it, back under a
// token that sees every workspace, each send the DELETE.
func TestTeamWorkspaceAccessOnAWorkspaceTheTokenCannotViewIsKept(t *testing.T) {
	t.Parallel()
	for name, me := range boundedTokens() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, access, team, grant := grantedTeam(t)
			bounded := func() { api.Me(me); access.hide(teamWorkspace, fakeapi.NotFound()) }
			unbounded := func() { api.Me(without()); access.show(teamWorkspace) }
			kept := func(deletes int, level string) resource.TestCheckFunc {
				return resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(aGrant, "access_level", level),
					func(*terraform.State) error { return grantHeld(api, access, team, grant, deletes, level) },
				)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: grantConfig(api, team, "canEdit")},
					{PreConfig: bounded, RefreshState: true, Check: kept(0, "canEdit")},
					{Config: grantConfig(api, team, "canEdit"), PlanOnly: true},
					{
						PreConfig: unbounded, Config: api.ProviderBlock(),
						Check: func(*terraform.State) error { return grantHeld(api, access, team, grant, 1, "") },
					},
					{Config: grantConfig(api, team, "canView")},
					{PreConfig: bounded, RefreshState: true, Check: kept(1, "canView")},
					{PreConfig: unbounded, RefreshState: true, Check: kept(1, "canView")},
				},
				CheckDestroy: func(*terraform.State) error { return grantHeld(api, access, team, grant, 2, "") },
			})
		})
	}
}

// A create over access given in the console replaces it whole, the defaults the configuration leaves out
// cleared, so the next plan has nothing left to do.
func TestTeamWorkspaceAccessCreatedOverExistingAccessReplacesIt(t *testing.T) {
	t.Parallel()
	api, access, team, _ := grantedTeam(t)
	access.apply(team, teamWorkspace, map[string]any{"accessLevel": "canView", "defaultDashboardId": aDefaultDashboard,
		"reportDefaults": map[string]any{"costBasis": "list"}}, true)
	config := grantConfig(api, team, "canEdit")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps:                    []resource.TestStep{{Config: config}, {Config: config, PlanOnly: true}},
	})
}

// A deleted workspace, or a deleted team even on a workspace the token cannot view, took the grant with
// it, so the grant leaves state and nothing sends a DELETE for it.
func TestTeamWorkspaceAccessGoneWithItsWorkspaceOrTeamLeavesState(t *testing.T) {
	t.Parallel()
	for name, gone := range map[string]func(api *fakeapi.Server, access *teamAccess, team string){
		"workspace": func(_ *fakeapi.Server, access *teamAccess, team string) {
			access.remove(team, teamWorkspace)
			access.hide(teamWorkspace, fakeapi.NotFound())
		},
		"team": func(api *fakeapi.Server, access *teamAccess, team string) {
			api.Me(without(costnative.APITokenCapabilityManageWorkspaceAccess))
			access.hide(teamWorkspace, fakeapi.NotFound())
			api.Remove(teams, team)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, access, team, grant := grantedTeam(t)
			noDelete := func(*terraform.State) error {
				if sent := len(api.Requests(http.MethodDelete, grant)); sent != 0 {
					return fmt.Errorf("DELETE %s sent %d times, want none", grant, sent)
				}
				return nil
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: grantConfig(api, team, "canEdit")},
					{
						PreConfig: func() { gone(api, access, team) },
						// Out of the configuration: a grant the refresh kept would be destroyed here.
						Config: api.ProviderBlock(),
						Check: func(s *terraform.State) error {
							if _, ok := s.RootModule().Resources[aGrant]; ok {
								return fmt.Errorf("%s is still in state", aGrant)
							}
							return nil
						},
					},
				},
				CheckDestroy: noDelete,
			})
		})
	}
}

// Under a member's token, a grant not found whose workspace cannot be read for another reason fails the refresh
// rather than guessing either way, and keeps the grant.
func TestTeamWorkspaceAccessFailsWhenItsWorkspaceCannotBeRead(t *testing.T) {
	t.Parallel()
	api, access, team, grant := grantedTeam(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: grantConfig(api, team, "canEdit")},
			{
				PreConfig: func() {
					api.Me(without(costnative.APITokenCapabilityManageWorkspaceAccess))
					access.hide(teamWorkspace, fakeapi.Problem(http.StatusBadRequest, "bad_request", "The workspace ID is malformed"))
				},
				Config: grantConfig(api, team, "canEdit"), PlanOnly: true,
				ExpectError: regexp.MustCompile(`Failed to read team workspace access`),
			},
			{
				PreConfig: func() {
					if err := grantHeld(api, access, team, grant, 0, "canEdit"); err != nil {
						t.Error(err)
					}
					api.Me(without())
					access.show(teamWorkspace)
				},
				Config: grantConfig(api, team, "canEdit"), PlanOnly: true,
			},
		},
	})
}

// Importing a grant on a workspace the token cannot view names the workspace, rather than importing a
// grant whose level it cannot read or calling it a non-existent remote object. For a token that sees every
// workspace, one the API does not find is gone with its grants, and Terraform says so.
func TestTeamWorkspaceAccessImportOnAWorkspaceTheTokenCannotViewNamesIt(t *testing.T) {
	t.Parallel()
	type token struct {
		me   costnative.Me
		want string
	}
	tokens := map[string]token{"every workspace": {without(), "Cannot import non-existent remote object"}}
	for name, me := range boundedTokens() {
		tokens[name] = token{me, "not found for workspace " + teamWorkspace}
	}
	for name, run := range tokens {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api, access, team, _ := grantedTeam(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: grantConfig(api, team, "canView")},
					{
						PreConfig:    func() { api.Me(run.me); access.hide(teamWorkspace, fakeapi.NotFound()) },
						ResourceName: aGrant, ImportState: true, ImportStateId: team + ":" + teamWorkspace,
						ExpectError: regexp.MustCompile(prose(run.want)),
					},
					// The destroy that ends the case needs a token that may send it.
					{PreConfig: func() { api.Me(without()); access.show(teamWorkspace) }, Config: grantConfig(api, team, "canView"), PlanOnly: true},
				},
			})
		})
	}
}

func TestTeamWorkspaceAccessCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api, _, team, grant := grantedTeam(t)
	path := func() string { return grant }
	const lacking = costnative.APITokenCapabilityManageWorkspaceAccess
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: refuseNext(api, http.MethodPut, path, lacking), Config: grantConfig(api, team, "canView"),
				ExpectError: lacksCapability("Failed to set team workspace access", lacking),
			},
			{Config: grantConfig(api, team, "canView")},
			{
				PreConfig: refuseNext(api, http.MethodPatch, path, lacking), Config: grantConfig(api, team, "canEdit"),
				ExpectError: lacksCapability("Failed to change team workspace access", lacking),
			},
			{
				PreConfig: refuseNext(api, http.MethodDelete, path, lacking), Config: api.ProviderBlock(),
				ExpectError: lacksCapability("Failed to remove team workspace access", lacking),
			},
		},
	})
}
