package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"sync"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	memberTeam = "team_0000000000000000000005"
	memberUser = "usr_0000000000000000000009"
)

// teamMembers is the membership the fake holds, user ID to role, and who manages the team;
// Terraform refreshes in parallel.
type teamMembers struct {
	mu       sync.Mutex
	roles    map[string]string
	managers map[string]bool
}

func (m *teamMembers) manages(user string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.managers[user]
}

func (m *teamMembers) setManager(user string, manages bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.managers[user] = manages
}

func (m *teamMembers) role(user string) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	role, ok := m.roles[user]
	return role, ok
}

func (m *teamMembers) remove(user string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.roles, user)
}

// teamMemberFake serves one team and its members under
// /v1/teams/{id}/members, as the API does: setting a member adds or replaces them, and a read, a role
// change or a removal of someone not in the team is not found.
func teamMemberFake(api *fakeapi.Server) *teamMembers {
	members := &teamMembers{roles: map[string]string{}, managers: map[string]bool{}}
	answer := func(user string) fakeapi.Response {
		role, ok := members.roles[user]
		if !ok {
			return fakeapi.NotFound()
		}
		return fakeapi.JSON(map[string]any{"userId": user, "email": "lena@example.com", "firstName": "Lena",
			"lastName": "Hoffmann", "role": role, "followsOrganizationRole": false,
			"isTeamManager": members.managers[user], "joinedAt": "2026-10-01T09:00:00Z"})
	}
	api.Handle("GET /v1/teams/{id}/members/{userId}", func(r fakeapi.Request) fakeapi.Response {
		if r.PathValue("id") != memberTeam {
			return fakeapi.NotFound()
		}
		members.mu.Lock()
		defer members.mu.Unlock()
		return answer(r.PathValue("userId"))
	})
	api.Handle("PUT /v1/teams/{id}/members/{userId}", func(r fakeapi.Request) fakeapi.Response {
		members.mu.Lock()
		defer members.mu.Unlock()
		user := r.PathValue("userId")
		members.roles[user], _ = r.Body["role"].(string)
		members.managers[user], _ = r.Body["isTeamManager"].(bool)
		return answer(user)
	})
	api.Handle("PATCH /v1/teams/{id}/members/{userId}", func(r fakeapi.Request) fakeapi.Response {
		members.mu.Lock()
		defer members.mu.Unlock()
		if _, ok := members.roles[r.PathValue("userId")]; !ok {
			return fakeapi.NotFound()
		}
		// A request that leaves one out keeps it, as the API does.
		if role, sent := r.Body["role"].(string); sent {
			members.roles[r.PathValue("userId")] = role
		}
		if manages, sent := r.Body["isTeamManager"].(bool); sent {
			members.managers[r.PathValue("userId")] = manages
		}
		return answer(r.PathValue("userId"))
	})
	api.Handle("DELETE /v1/teams/{id}/members/{userId}", func(r fakeapi.Request) fakeapi.Response {
		members.mu.Lock()
		defer members.mu.Unlock()
		if _, ok := members.roles[r.PathValue("userId")]; !ok {
			return fakeapi.NotFound()
		}
		delete(members.roles, r.PathValue("userId"))
		return fakeapi.NoContent()
	})
	return members
}

func teamMemberConfig(api *fakeapi.Server, role string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team_member" "m" {
  team_id = %q
  user_id = %q
  role    = %q
}
`, memberTeam, memberUser, role)
}

func TestTeamMemberIsAddedChangedImportedAndRemoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	members := teamMemberFake(api)
	membersPath := "/v1/teams/" + memberTeam + "/members"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: teamMemberConfig(api, "viewer"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.m", "id", memberTeam+":"+memberUser),
					resource.TestCheckResourceAttr("costnative_team_member.m", "role", "viewer"),
					func(*terraform.State) error {
						add := api.LastRequest(http.MethodPut, membersPath+"/"+memberUser)
						if len(add.Body) != 2 || add.Body["role"] != "viewer" || add.Body["isTeamManager"] != false {
							return fmt.Errorf("add body = %s", add.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: teamMemberConfig(api, "editor"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_team_member.m", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.m", "role", "editor"),
					func(*terraform.State) error {
						if role, _ := members.role(memberUser); role != "editor" {
							return fmt.Errorf("stored role = %q, want editor", role)
						}
						if body := api.LastRequest(http.MethodPatch, membersPath+"/"+memberUser).Body; len(body) != 1 || body["role"] != "editor" {
							return fmt.Errorf("role change body = %v", body)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_team_member.m",
				ImportState:       true,
				ImportStateId:     memberTeam + ":" + memberUser,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if _, ok := members.role(memberUser); ok {
				return fmt.Errorf("member still in the team after destroy")
			}
			return nil
		},
	})
}

func teamManagerConfig(api *fakeapi.Server, manages bool) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team_member" "m" {
  team_id         = %q
  user_id         = %q
  role            = "viewer"
  is_team_manager = %t
}
`, memberTeam, memberUser, manages)
}

// A member added as the team's manager, revoked, made manager outside Terraform and set back.
func TestTeamMemberManagerFlagIsSentReadAndSetBack(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	members := teamMemberFake(api)
	membersPath := "/v1/teams/" + memberTeam + "/members"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: teamManagerConfig(api, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.m", "is_team_manager", "true"),
					func(*terraform.State) error {
						if add := api.LastRequest(http.MethodPut, membersPath+"/"+memberUser); add.Body["isTeamManager"] != true {
							return fmt.Errorf("add body = %s", add.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: teamManagerConfig(api, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_team_member.m", plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_team_member.m", "is_team_manager", "false"),
					func(*terraform.State) error {
						if members.manages(memberUser) {
							return fmt.Errorf("the member still manages the team")
						}
						return nil
					},
				),
			},
			{
				// Made manager in the console: the refresh reads it, and the apply sets it back.
				PreConfig: func() { members.setManager(memberUser, true) },
				Config:    teamManagerConfig(api, false),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_team_member.m", plancheck.ResourceActionUpdate),
				}},
				Check: func(*terraform.State) error {
					if members.manages(memberUser) {
						return fmt.Errorf("the drift was not set back")
					}
					return nil
				},
			},
			{
				ResourceName:      "costnative_team_member.m",
				ImportState:       true,
				ImportStateId:     memberTeam + ":" + memberUser,
				ImportStateVerify: true,
			},
		},
	})
}

// A member removed outside Terraform is added again.
func TestTeamMemberRemovedOutsideTerraformIsAddedAgain(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	members := teamMemberFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: teamMemberConfig(api, "viewer")},
			{
				PreConfig: func() { members.remove(memberUser) },
				Config:    teamMemberConfig(api, "viewer"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_team_member.m", plancheck.ResourceActionCreate),
				}},
				Check: func(*terraform.State) error {
					if role, ok := members.role(memberUser); !ok || role != "viewer" {
						return fmt.Errorf("member not added again: %q %v", role, ok)
					}
					return nil
				},
			},
		},
	})
}

func TestTeamMemberSurfacesAPIErrorsAndRefusesBadInput(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	members := teamMemberFake(api)
	members.roles[memberUser] = "viewer"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: teamMemberConfig(api, "viewer"),
				Check:  resource.TestCheckResourceAttr("costnative_team_member.m", "role", "viewer"),
			},
			{
				Config:      teamMemberConfig(api, "admin"),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team_member" "m" {
  team_id = %q
  user_id = "lena@example.com"
  role    = "viewer"
}
`, memberTeam),
				ExpectError: regexp.MustCompile(`usr_`),
			},
			{
				Config:        teamMemberConfig(api, "viewer"),
				ResourceName:  "costnative_team_member.m",
				ImportState:   true,
				ImportStateId: memberUser,
				ExpectError:   regexp.MustCompile(`Invalid import ID`),
			},
			// The destroy that ends the test plans the last configuration, which the refused ones cannot be.
			{Config: teamMemberConfig(api, "viewer")},
		},
	})
}

// A failed read, change or removal surfaces the API's problem, and a team gone outside
// Terraform drops the membership from state, so the next apply adds it again.
func TestTeamMemberFailuresSurfaceAndAGoneTeamIsForgotten(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamMemberFake(api)
	membersPath := "/v1/teams/" + memberTeam + "/members"
	memberPath := membersPath + "/" + memberUser

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: teamMemberConfig(api, "viewer")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, memberPath, fakeapi.Problem(http.StatusConflict, "conflict", "Team is locked"))
				},
				Config:      teamMemberConfig(api, "viewer"),
				ExpectError: regexp.MustCompile(`Failed to read team member(.|\n)*Team\s+is\s+locked`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, memberPath, fakeapi.Problem(http.StatusConflict, "conflict", "Role is in use"))
				},
				Config:      teamMemberConfig(api, "editor"),
				ExpectError: regexp.MustCompile(`Failed to change team member\n(.|\n)*Role\s+is\s+in\s+use`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, memberPath, fakeapi.Problem(http.StatusConflict, "conflict", "Managers are locked"))
				},
				Config:      teamManagerConfig(api, true),
				ExpectError: regexp.MustCompile(`Failed to change team member\n(.|\n)*Managers\s+are\s+locked`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, memberPath, fakeapi.Problem(http.StatusConflict, "conflict", "Last owner"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to remove team member(.|\n)*Last\s+owner`),
			},
			{
				PreConfig: func() { api.FailNext(http.MethodGet, memberPath, fakeapi.NotFound()) },
				Config:    teamMemberConfig(api, "viewer"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_team_member.m", plancheck.ResourceActionCreate),
				}},
				Check: resource.TestCheckResourceAttr("costnative_team_member.m", "role", "viewer"),
			},
		},
	})
}

func TestTeamMemberCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	members := teamMemberFake(api)
	member := func() string { return "/v1/teams/" + memberTeam + "/members/" + memberUser }

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   refuseNext(api, http.MethodPut, member, costnative.APITokenCapabilityManageTeam),
				Config:      teamMemberConfig(api, "viewer"),
				ExpectError: lacksCapability("Failed to add team member", costnative.APITokenCapabilityManageTeam),
			},
			{Config: teamMemberConfig(api, "viewer")},
			{
				PreConfig:   refuseNext(api, http.MethodPatch, member, costnative.APITokenCapabilityManageTeam),
				Config:      teamMemberConfig(api, "editor"),
				ExpectError: lacksCapability("Failed to change team member", costnative.APITokenCapabilityManageTeam),
			},
			{
				PreConfig:   refuseNext(api, http.MethodDelete, member, costnative.APITokenCapabilityManageTeam),
				Config:      teamMemberConfig(api, "viewer"),
				Destroy:     true,
				ExpectError: lacksCapability("Failed to remove team member", costnative.APITokenCapabilityManageTeam),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if role, ok := members.role(memberUser); ok {
				return fmt.Errorf("member left after destroy with role %s", role)
			}
			return nil
		},
	})
}
