package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	accessWorkspace = "wsp_0000000000000000000003"
	accessDashboard = "dsh_0000000000000000000001"
	accessReport    = "crp_0000000000000000000001"
	accessAlert     = "alrt_0000000000000000000001"
	accessFolder    = "fld_0000000000000000000001"
	accessTeam      = "team_0000000000000000000001"
	accessUser      = "usr_0000000000000000000001"
)

// unrestricted is the access of an object the whole workspace reaches.
func unrestricted() map[string]any {
	return map[string]any{"workspaceId": accessWorkspace, "isRestricted": false, "grants": []any{}}
}

// objectAccessFake keeps each object's access list as the API stores it, keyed by its path, and
// answers a GET or PUT on the access of the objects it was given; any other object is not found.
type objectAccessFake struct {
	mu   sync.Mutex
	live map[string]map[string]any
	// actor is the member a token acts for: as the API does, a restriction it applies is refused
	// unless the grants sent name that member at canManage. Empty is a service token's or an Owner's.
	actor string
	// open answers for every object, unrestricted until a write, where a test does not know the IDs beforehand.
	open bool
}

func (f *objectAccessFake) at(path string) (map[string]any, bool) {
	access, ok := f.live[path]
	if !ok && f.open {
		return unrestricted(), true
	}
	return access, ok
}

func newObjectAccessFake(api *fakeapi.Server, paths ...string) *objectAccessFake {
	fake := &objectAccessFake{live: map[string]map[string]any{}}
	for _, p := range paths {
		fake.live[p] = unrestricted()
	}
	for _, collection := range []string{"dashboards", "cost-reports", "cost-alerts", "folders"} {
		pattern := "/v1/" + collection + "/{id}/access"
		api.Handle("GET "+pattern, func(r fakeapi.Request) fakeapi.Response {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			access, ok := fake.at(r.Path)
			if !ok {
				return fakeapi.NotFound()
			}
			return fakeapi.JSON(access)
		})
		api.Handle("PUT "+pattern, func(r fakeapi.Request) fakeapi.Response {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			if _, ok := fake.at(r.Path); !ok {
				return fakeapi.NotFound()
			}
			grants, _ := r.Body["grants"].([]any)
			if r.Body["isRestricted"] == false && len(grants) > 0 {
				return fakeapi.Problem(http.StatusBadRequest, "validation_failed", "An unrestricted object takes no grants.")
			}
			if fake.actor != "" && r.Body["isRestricted"] == true && !names(grants, fake.actor) {
				return ownGrantMissing(fake.actor)
			}
			// The API answers the grants in an order of its own, which the set must not mistake for a change.
			sorted := append([]any(nil), grants...)
			sort.Slice(sorted, func(i, j int) bool { return fmt.Sprint(sorted[i]) > fmt.Sprint(sorted[j]) })
			fake.live[r.Path] = map[string]any{"workspaceId": accessWorkspace, "isRestricted": r.Body["isRestricted"], "grants": sorted}
			return fakeapi.JSON(fake.live[r.Path])
		})
	}
	return fake
}

// ownGrantMissing is the API's refusal of a restriction that leaves out the member the token acts for.
func ownGrantMissing(user string) fakeapi.Response {
	resp := fakeapi.Problem(http.StatusBadRequest, "validation_failed", "Whoever restricts it keeps canManage on it.")
	resp.Body.(map[string]any)["errors"] = []any{map[string]any{
		"field": "grants", "reason": "Whoever restricts it keeps canManage on it.",
		"code": "object_access_own_grant_missing", "params": map[string]any{"userId": user},
	}}
	return resp
}

// names reports whether the grants name the user at canManage.
func names(grants []any, user string) bool {
	return slices.ContainsFunc(grants, func(g any) bool {
		grant, _ := g.(map[string]any)
		principal, _ := grant["principal"].(map[string]any)
		return principal["type"] == "user" && principal["id"] == user && grant["accessLevel"] == "canManage"
	})
}

func (f *objectAccessFake) restricted(path string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.live[path]["isRestricted"] == true
}

// lift is a restriction lifted outside Terraform, in the console.
func (f *objectAccessFake) lift(path string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.live[path] = unrestricted()
}

// objectAccessConfig restricts one object through the access resource of its kind, such as
// "dashboard_access".
func objectAccessConfig(api *fakeapi.Server, kind, objectID, grants string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_%s" "a" {
  %s = %q
  grants = [%s]
}
`, kind, strings.TrimSuffix(kind, "_access")+"_id", objectID, grants)
}

func grant(principalType, principalID, level string) string {
	if principalID == "" {
		return fmt.Sprintf("{ principal_type = %q, access_level = %q }", principalType, level)
	}
	return fmt.Sprintf("{ principal_type = %q, principal_id = %q, access_level = %q }", principalType, principalID, level)
}

// sentGrants checks the last PUT to path restricted the object to exactly want, in any order.
func sentGrants(api *fakeapi.Server, path string, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		last := api.LastRequest(http.MethodPut, path)
		if last.Body["isRestricted"] != true {
			return fmt.Errorf("last PUT %s sent %s, want restricted", path, last.Raw)
		}
		grants, _ := last.Body["grants"].([]any)
		var got []string
		for _, g := range grants {
			entry, _ := g.(map[string]any)
			principal, _ := entry["principal"].(map[string]any)
			id, _ := principal["id"].(string)
			got = append(got, fmt.Sprintf("%v %s %v", principal["type"], id, entry["accessLevel"]))
		}
		sort.Strings(got)
		sort.Strings(want)
		if strings.Join(got, "|") != strings.Join(want, "|") {
			return fmt.Errorf("last PUT %s sent grants %v, want %v", path, got, want)
		}
		return nil
	}
}

func TestObjectAccessRestrictsChangesImportsAndLiftsOnDestroy(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	access := newObjectAccessFake(api, path)
	const a = "costnative_dashboard_access.a"
	team := grant("team", accessTeam, "canEdit")
	org := grant("organization", "", "canView")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy: func(*terraform.State) error {
			last := api.LastRequest(http.MethodPut, path)
			if last.Body["isRestricted"] != false || access.restricted(path) {
				return fmt.Errorf("destroy sent %s, want the restriction lifted", last.Raw)
			}
			if grants, _ := last.Body["grants"].([]any); grants == nil || len(grants) != 0 {
				return fmt.Errorf("destroy sent %s, want an empty grants array the API requires", last.Raw)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: objectAccessConfig(api, "dashboard_access", accessDashboard, team+", "+org),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(a, "id", accessDashboard),
					resource.TestCheckResourceAttr(a, "dashboard_id", accessDashboard),
					resource.TestCheckResourceAttr(a, "workspace_id", accessWorkspace),
					resource.TestCheckResourceAttr(a, "grants.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs(a, "grants.*", map[string]string{
						"principal_type": "team", "principal_id": accessTeam, "access_level": "canEdit",
					}),
					resource.TestCheckTypeSetElemNestedAttrs(a, "grants.*", map[string]string{
						"principal_type": "organization", "access_level": "canView",
					}),
					sentGrants(api, path, "team "+accessTeam+" canEdit", "organization  canView"),
				),
			},
			{
				// The API's own order of the same grants is no change.
				Config:   objectAccessConfig(api, "dashboard_access", accessDashboard, org+", "+team),
				PlanOnly: true,
			},
			{
				Config: objectAccessConfig(api, "dashboard_access", accessDashboard,
					grant("team", accessTeam, "canManage")+", "+grant("user", accessUser, "canView")),
				Check: sentGrants(api, path, "team "+accessTeam+" canManage", "user "+accessUser+" canView"),
			},
			{
				ResourceName:      a,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     accessDashboard,
			},
			{
				// Restricted to the Owners alone.
				Config: objectAccessConfig(api, "dashboard_access", accessDashboard, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(a, "grants.#", "0"),
					sentGrants(api, path),
				),
			},
		},
	})
}

// Each kind reaches its own access path, by the ID of its object alone.
func TestObjectAccessReachesEachKindsOwnPath(t *testing.T) {
	t.Parallel()
	for kind, object := range map[string][2]string{
		"cost_report_access": {accessReport, "/v1/cost-reports/" + accessReport + "/access"},
		"cost_alert_access":  {accessAlert, "/v1/cost-alerts/" + accessAlert + "/access"},
		"folder_access":      {accessFolder, "/v1/folders/" + accessFolder + "/access"},
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			access := newObjectAccessFake(api, object[1])
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				CheckDestroy: func(*terraform.State) error {
					return boolError(!access.restricted(object[1]), object[1]+" still restricted after destroy")
				},
				Steps: []resource.TestStep{
					{
						Config: objectAccessConfig(api, kind, object[0], grant("team", accessTeam, "canView")),
						Check: resource.ComposeAggregateTestCheckFunc(
							sentGrants(api, object[1], "team "+accessTeam+" canView"),
							func(*terraform.State) error {
								return boolError(access.restricted(object[1]), object[1]+" is not restricted")
							},
						),
					},
					{
						// Changing the grants updates the restriction in place through the same path.
						Config: objectAccessConfig(api, kind, object[0],
							grant("team", accessTeam, "canEdit")+", "+grant("user", accessUser, "canView")),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								plancheck.ExpectResourceAction("costnative_"+kind+".a", plancheck.ResourceActionUpdate),
							},
						},
						Check: sentGrants(api, object[1], "team "+accessTeam+" canEdit", "user "+accessUser+" canView"),
					},
					{
						ResourceName:      "costnative_" + kind + ".a",
						ImportState:       true,
						ImportStateVerify: true,
						ImportStateId:     object[0],
					},
				},
			})
		})
	}
}

// A restriction lifted in the console, or an object deleted, is a restriction gone: the next plan
// puts it back rather than failing.
func TestObjectAccessPlansARestrictionLiftedOutsideTerraformBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	access := newObjectAccessFake(api, path)
	config := objectAccessConfig(api, "dashboard_access", accessDashboard, grant("team", accessTeam, "canView"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:          func() { access.lift(path) },
				Config:             config,
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: config,
				Check:  func(*terraform.State) error { return boolError(access.restricted(path), "restriction not put back") },
			},
		},
	})
}

func boolError(ok bool, message string) error {
	if ok {
		return nil
	}
	return fmt.Errorf("%s", message)
}

func TestObjectAccessRefusesWhatTheAPIWouldOnlyAtApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	newObjectAccessFake(api)

	var steps []resource.TestStep
	for config, want := range map[string]string{
		objectAccessConfig(api, "dashboard_access", accessReport, ""):                                           `Expected token starting with "dsh_"`,
		objectAccessConfig(api, "folder_access", accessDashboard, ""):                                           `Expected token starting with "fld_"`,
		objectAccessConfig(api, "cost_alert_access", accessAlert, grant("organization", accessTeam, "canView")): `A grant to the organization names no principal_id`,
		objectAccessConfig(api, "cost_alert_access", accessAlert, grant("user", "", "canView")):                 `A user grant names the user's ID in principal_id`,
		objectAccessConfig(api, "cost_alert_access", accessAlert, grant("user", accessTeam, "canView")):         `A user's ID starts with "usr_"`,
		objectAccessConfig(api, "cost_alert_access", accessAlert, grant("team", accessTeam, "owner")):           `value must be one of`,
	} {
		steps = append(steps, resource.TestStep{Config: config, PlanOnly: true, ExpectError: regexp.MustCompile(regexp.QuoteMeta(want))})
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

// Each kind needs its own capability: a token without manageCostAlerts is refused a cost alert's
// restriction at plan, one without updateFolder a folder's, and may still restrict a dashboard and lift that restriction again.
func TestObjectAccessPlanNeedsTheCapabilityOfItsKind(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	access := newObjectAccessFake(api, path)
	api.Me(without(costnative.APITokenCapabilityManageCostAlerts, costnative.APITokenCapabilityUpdateFolder))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy: func(*terraform.State) error {
			return boolError(!access.restricted(path), "the dashboard is still restricted after destroy")
		},
		Steps: []resource.TestStep{
			{
				Config:      objectAccessConfig(api, "cost_alert_access", accessAlert, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("lacks `manageCostAlerts`"),
			},
			{
				Config:      objectAccessConfig(api, "folder_access", accessFolder, ""),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("lacks `updateFolder`"),
			},
			{Config: objectAccessConfig(api, "dashboard_access", accessDashboard, "")},
		},
	})
}

// Restricting a report, a dashboard or a folder, or changing who it is shared with, moves its
// version and nothing Terraform manages, as a destroy that lifts the restriction before deleting the
// object does. Its update and its destroy each apply on their one retry, carrying the version the
// restriction left, rather than stopping as changed outside Terraform.
func TestRestrictingAReportDashboardOrFolderDoesNotStopItsUpdateOrDestroy(t *testing.T) {
	t.Parallel()
	for _, r := range versionedResources() {
		if r.kind != "Cost report" && r.kind != "Dashboard" && r.kind != "Folder" {
			continue
		}
		t.Run(r.kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			var id, restrictedTag string
			restrictBefore := func(method string) func() {
				return func() {
					id = onlyID(t, api, r.path)
					api.BeforeNext(method, r.path+"/"+id, func() {
						api.Update(r.path, id, func(obj map[string]any) { obj["isRestricted"] = true })
						restrictedTag = api.ETag(r.path, id)
					})
				}
			}
			retried := func(method string) resource.TestCheckFunc {
				return func(*terraform.State) error {
					writes := api.Requests(method, r.path+"/"+id)
					if len(writes) < 2 {
						return fmt.Errorf("sent %d %s, want the refused one and one retry", len(writes), method)
					}
					if got := writes[len(writes)-1].Header.Get("If-Match"); got == "" || got != restrictedTag {
						return fmt.Errorf("retry sent If-Match %q, want the version the restriction left %q", got, restrictedTag)
					}
					return nil
				}
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: r.config(api, "First")},
					{
						PreConfig: restrictBefore(http.MethodPatch),
						Config:    r.config(api, "Second"),
						Check: resource.ComposeAggregateTestCheckFunc(
							retried(http.MethodPatch),
							func(*terraform.State) error {
								obj, _ := api.Get(r.path, id)
								return boolError(obj[r.field] == "Second", fmt.Sprintf("%s = %v, want the update applied", r.field, obj[r.field]))
							},
						),
					},
					{
						PreConfig: restrictBefore(http.MethodDelete),
						Config:    api.ProviderBlock(),
						Check: resource.ComposeAggregateTestCheckFunc(
							retried(http.MethodDelete),
							func(*terraform.State) error {
								return boolError(len(api.IDs(r.path)) == 0, "the destroy left it in place")
							},
						),
					},
				},
			})
		})
	}
}

// folderAccessMovesTheFolder answers a folder's access as the API does: the restriction is written on
// the folder's own row, whose xmin is the folder's ETag, so each change to it moves the folder's version.
func folderAccessMovesTheFolder(api *fakeapi.Server) {
	const folders = "/v1/folders"
	var mu sync.Mutex
	live := map[string]map[string]any{}
	api.Handle("GET "+folders+"/{id}/access", func(r fakeapi.Request) fakeapi.Response {
		id := r.PathValue("id")
		if _, ok := api.Get(folders, id); !ok {
			return fakeapi.NotFound()
		}
		mu.Lock()
		defer mu.Unlock()
		if access, ok := live[id]; ok {
			return fakeapi.JSON(access)
		}
		return fakeapi.JSON(map[string]any{"workspaceId": testWorkspace, "isRestricted": false, "grants": []any{}})
	})
	api.Handle("PUT "+folders+"/{id}/access", func(r fakeapi.Request) fakeapi.Response {
		id := r.PathValue("id")
		if _, ok := api.Get(folders, id); !ok {
			return fakeapi.NotFound()
		}
		mu.Lock()
		live[id] = map[string]any{"workspaceId": testWorkspace, "isRestricted": r.Body["isRestricted"], "grants": r.Body["grants"]}
		answer := live[id]
		mu.Unlock()
		api.Update(folders, id, func(obj map[string]any) { obj["isRestricted"] = r.Body["isRestricted"] })
		return fakeapi.JSON(answer)
	})
}

// folderWithAccessConfig is a folder named name, restricted to the organization at level through
// costnative_folder_access unless level is empty.
func folderWithAccessConfig(api *fakeapi.Server, name, level string) string {
	config := folderConfig(api, name)
	if level == "" {
		return config
	}
	return config + fmt.Sprintf(`
resource "costnative_folder_access" "a" {
  folder_id = costnative_folder.f.id
  grants    = [%s]
}
`, grant("organization", "", level))
}

// A folder and its costnative_folder_access in one configuration: restricting the folder, changing
// its grants and lifting the restriction each move the folder's version, in the same apply as the
// folder's own update and in the destroy that lifts the restriction before deleting the folder.
// Neither the folder's update nor its deletion stops as changed outside Terraform for it, and the
// deletion still applies when the folder's cost report count moved too, as a report destroyed in the
// same run moves it: Terraform does not manage the count.
func TestFolderAccessDoesNotStopItsFoldersUpdateOrDestroy(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	folderAccessMovesTheFolder(api)
	const f = "costnative_folder.f"
	restricted := func(want bool) resource.TestCheckFunc {
		return func(*terraform.State) error {
			obj, _ := api.Get("/v1/folders", onlyID(t, api, "/v1/folders"))
			if got := obj["isRestricted"] == true; got != want {
				return fmt.Errorf("folder isRestricted %t, want %t", got, want)
			}
			return nil
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/folders"); len(ids) != 0 {
				return fmt.Errorf("folders = %v after destroy, want none", ids)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: folderWithAccessConfig(api, "Finance", "canView"),
				Check:  restricted(true),
			},
			{
				// The folder renamed and its grants changed in one apply.
				Config: folderWithAccessConfig(api, "Finance EU", "canEdit"),
				Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(f, "name", "Finance EU"), restricted(true)),
			},
			{
				// The restriction lifted and the folder renamed in one apply.
				Config: folderWithAccessConfig(api, "Finance DE", ""),
				Check:  resource.ComposeAggregateTestCheckFunc(resource.TestCheckResourceAttr(f, "name", "Finance DE"), restricted(false)),
			},
			{
				// Restricted again, with a report filed in it, which the destroy then sees leave: the
				// test's destroy lifts the restriction and deletes the folder without reading it first.
				PreConfig: func() {
					id := onlyID(t, api, "/v1/folders")
					api.Update("/v1/folders", id, func(obj map[string]any) { obj["costReportCount"] = 1 })
					api.BeforeNext(http.MethodDelete, "/v1/folders/"+id, func() {
						api.Update("/v1/folders", id, func(obj map[string]any) { obj["costReportCount"] = 0 })
					})
				},
				Config: folderWithAccessConfig(api, "Finance DE", "canView"),
				Check:  restricted(true),
			},
		},
	})
}

// A member's token restricts only with that member at canManage: a config leaving them out, or
// naming them below it, fails with the grant to add and restricts nothing, and one naming them at
// canManage applies and plans no change.
func TestObjectAccessByAMembersToken_SaysToGrantThatMemberCanManage(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	fake := newObjectAccessFake(api, path)
	fake.actor = accessUser
	team := grant("team", accessTeam, "canView")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      objectAccessConfig(api, "dashboard_access", accessDashboard, team),
				ExpectError: regexp.MustCompile(`acts\s+for\s+user\s+` + accessUser + `(?s:.*)principal_id\s*=\s*"` + accessUser + `",\s*access_level\s*=\s*"canManage"`),
			},
			{
				PreConfig: func() {
					if fake.restricted(path) {
						t.Error("the dashboard is restricted after the refused create")
					}
				},
				Config:      objectAccessConfig(api, "dashboard_access", accessDashboard, team+", "+grant("user", accessUser, "canView")),
				ExpectError: regexp.MustCompile(`acts\s+for\s+user\s+` + accessUser),
			},
			{
				Config: objectAccessConfig(api, "dashboard_access", accessDashboard, team+", "+grant("user", accessUser, "canManage")),
				Check:  sentGrants(api, path, "team "+accessTeam+" canView", "user "+accessUser+" canManage"),
			},
			{
				Config:   objectAccessConfig(api, "dashboard_access", accessDashboard, team+", "+grant("user", accessUser, "canManage")),
				PlanOnly: true,
			},
		},
	})
}

// A refusal is reported with the API's reason and leaves the access as Terraform knew it: a refused
// change of grants is still planned, and a refused destroy leaves the object restricted for the next one.
func TestObjectAccessRefusedByTheAPIKeepsTheRestrictionAsItWas(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	fake := newObjectAccessFake(api, path)
	config := func(level string) string {
		return objectAccessConfig(api, "dashboard_access", accessDashboard, grant("team", accessTeam, level))
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config("canView")},
			{
				PreConfig:   func() { refuseAs(api, http.MethodGet, path, "Not readable now") },
				Config:      config("canView"),
				ExpectError: failedTo("read the dashboard's access", "Not readable now"),
			},
			{
				PreConfig:   func() { refuseAs(api, http.MethodPut, path, "The team was archived") },
				Config:      config("canManage"),
				ExpectError: failedTo("set the dashboard's grants", "The team was archived"),
			},
			{
				Config:           config("canManage"),
				ConfigPlanChecks: updatesInPlace("costnative_dashboard_access.a"),
				Check:            sentGrants(api, path, "team "+accessTeam+" canManage"),
			},
			{
				PreConfig:   func() { refuseAs(api, http.MethodPut, path, "Only its owner lifts it") },
				Config:      api.ProviderBlock(),
				ExpectError: failedTo("lift the dashboard's restriction", "Only its owner lifts it"),
			},
			{
				PreConfig: func() {
					if !fake.restricted(path) {
						t.Error("the dashboard is unrestricted after the refused destroy")
					}
				},
				Config: api.ProviderBlock(),
				Check: func(*terraform.State) error {
					return boolError(!fake.restricted(path), "the dashboard is still restricted after the destroy")
				},
			},
		},
	})
}

// A deleted object takes its restriction with it: the refresh drops the access and plans it again, and
// a destroy that finds the object gone has nothing to lift.
func TestObjectAccessOfADeletedObjectIsGone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	fake := newObjectAccessFake(api, path)
	remove := func() {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		delete(fake.live, path)
	}
	config := objectAccessConfig(api, "dashboard_access", accessDashboard, grant("team", accessTeam, "canView"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: remove,
				Config:    config,
				PlanOnly:  true, ExpectNonEmptyPlan: true,
				ConfigPlanChecks: resource.ConfigPlanChecks{PostApplyPostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_dashboard_access.a", plancheck.ResourceActionCreate),
				}},
			},
			{PreConfig: func() { fake.lift(path) }, Config: config},
			{PreConfig: func() { api.BeforeNext(http.MethodPut, path, remove) }, Config: api.ProviderBlock()},
		},
	})
}

// A principal known only at apply is not held to its type at plan, and is sent once it is known.
func TestObjectAccessTakesAPrincipalKnownOnlyAtApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	path := "/v1/dashboards/" + accessDashboard + "/access"
	newObjectAccessFake(api, path)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: objectAccessConfig(api, "dashboard_access", accessDashboard,
				`{ principal_type = "team", principal_id = terraform_data.team.output, access_level = "canView" }`) + fmt.Sprintf(`
resource "terraform_data" "team" {
  input = %q
}
`, accessTeam),
			Check: sentGrants(api, path, "team "+accessTeam+" canView"),
		}},
	})
}
