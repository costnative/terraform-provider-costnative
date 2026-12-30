package resources_test

import (
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	teams = "/v1/teams"
	aTeam = "costnative_team.t"
)

// storedTeam is what a team's create or update stores of body: a description trimmed, and a blank one none.
func storedTeam(body map[string]any) map[string]any {
	stored := maps.Clone(body)
	if text, ok := stored["description"].(string); ok {
		stored["description"] = nil
		if text = strings.TrimSpace(text); text != "" {
			stored["description"] = text
		}
	}
	return stored
}

// teamFake serves /v1/teams, every operation answering the whole team, and the workspace access of each
// team, which it returns.
func teamFake(api *fakeapi.Server) *teamAccess {
	api.Collection(teams, fakeapi.Collection{
		IDPrefix:  "team_",
		Versioned: true,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{"visibility": "organization", "isSystemTeam": false, "memberCount": 0,
				"anomalyChannelIds": []any{}, "createdAt": "2026-10-01T09:30:00Z", "updatedAt": nil}
			fakeapi.Merge(obj, storedTeam(body))
			return obj
		},
		Refuse: func(_, body map[string]any) *fakeapi.Response {
			if !namesNull(body, "anomalyChannelIds") {
				return nil
			}
			refusal := fakeapi.Problem(http.StatusBadRequest, "Validation", "An empty list empties anomalyChannelIds, not null.")
			return &refusal
		},
		Apply: func(obj, body map[string]any) { fakeapi.Merge(obj, storedTeam(body)) },
	})
	return fakeTeamAccess(api)
}

// teamConfig is a team, granted level on teamWorkspace unless level is empty.
func teamConfig(api *fakeapi.Server, name, level string) string {
	config := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team" "t" {
  name = %q
}
`, name)
	if level != "" {
		config += fmt.Sprintf(`
resource "costnative_team_workspace_access" "a" {
  team_id      = costnative_team.t.id
  workspace_id = %q
  access_level = %q
}
`, teamWorkspace, level)
	}
	return config
}

// teamConfigWith is a team with the attributes given.
func teamConfigWith(api *fakeapi.Server, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_team" "t" {
  name = "Payments"
%s}
`, attrs)
}

func TestTeamLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)
	const channel = "app_0000000000000000000001"
	full := teamConfigWith(api, fmt.Sprintf(`  description         = "Owns the card processor"
  visibility          = "members"
  anomaly_channel_ids = [%q]
`, channel))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: full,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr(aTeam, "id", regexp.MustCompile(`^team_.{22}$`)),
					resource.TestCheckResourceAttr(aTeam, "visibility", "members"),
					resource.TestCheckTypeSetElemAttr(aTeam, "anomaly_channel_ids.*", channel),
					resource.TestCheckResourceAttr(aTeam, "created_at", "2026-10-01T09:30:00Z"),
					func(*terraform.State) error {
						want := map[string]any{"name": "Payments", "description": "Owns the card processor", "visibility": "members",
							"anomalyChannelIds": []any{channel}}
						if create := api.LastRequest(http.MethodPost, teams); !reflect.DeepEqual(create.Body, want) {
							return fmt.Errorf("create sent %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{Config: full, PlanOnly: true},
			{ResourceName: aTeam, ImportState: true, ImportStateVerify: true},
			{
				Config: strings.Replace(full, "Payments", "Payments EU", 1),
				Check:  lastUpdate(t, api, teams, map[string]any{"name": "Payments EU"}),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(teams); len(ids) != 0 {
				return fmt.Errorf("teams left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestTeamArgumentRemovedIsReset(t *testing.T) {
	t.Parallel()
	for attribute, c := range map[string]struct {
		set, field string
		reset      any
	}{
		"description":         {`"Runs payments"`, "description", nil},
		"visibility":          {`"members"`, "visibility", "organization"},
		"anomaly_channel_ids": {`["app_0000000000000000000001"]`, "anomalyChannelIds", []any{}},
	} {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			teamFake(api)
			testRemoval(t, removal{
				with:    teamConfigWith(api, fmt.Sprintf("  %s = %s\n", attribute, c.set)),
				without: teamConfigWith(api, ""),
				reset:   lastUpdate(t, api, teams, map[string]any{c.field: c.reset}),
			})
		})
	}
}

func TestTeamSettingsChangedOutsideTerraformAreSetBack(t *testing.T) {
	t.Parallel()
	for field, c := range map[string]struct{ edited, want any }{
		"description":       {"Set in the console", nil},
		"visibility":        {"members", "organization"},
		"anomalyChannelIds": {[]any{"app_0000000000000000000009"}, []any{}},
	} {
		t.Run(field, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			teamFake(api)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: teamConfigWith(api, "")},
					{
						PreConfig: func() {
							api.Update(teams, onlyID(t, api, teams), func(obj map[string]any) { obj[field] = c.edited })
						},
						Config:           teamConfigWith(api, ""),
						ConfigPlanChecks: updatesInPlace(aTeam),
						Check:            lastUpdate(t, api, teams, map[string]any{field: c.want}),
					},
				},
			})
		})
	}
}

// The API trims a description and stores a blank one as none, so one it would change is refused at
// plan: applied, the state would never match what the API answers. It counts UTF-16 units, so an emoji
// is two and an umlaut one.
func TestTeamRefusesADescriptionTheAPIWouldNotStoreAsWritten(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)
	describe := func(description string) string { return teamConfigWith(api, "  description = "+description+"\n") }
	surrounded := regexp.MustCompile(`must not start or end with whitespace`)
	length := regexp.MustCompile(`must be 1 to 500 characters`)
	umlauts := strings.Repeat("ä", 100) + strings.Repeat("a", 400)
	emoji := strings.Repeat("\U0001F4B6", 250)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: describe("<<EOT\nRuns payments\nEOT"), PlanOnly: true, ExpectError: surrounded},
			{Config: describe(`"   "`), PlanOnly: true, ExpectError: surrounded},
			{Config: describe(`"Runs payments\u00a0"`), PlanOnly: true, ExpectError: surrounded},
			{Config: describe(`"Runs payments\u2028"`), PlanOnly: true, ExpectError: surrounded},
			// The vertical tab and U+0085 are whitespace to the API but not to Go's \s.
			{Config: describe(`"Runs payments\u000b"`), PlanOnly: true, ExpectError: surrounded},
			{Config: describe(`"\u0085Runs payments"`), PlanOnly: true, ExpectError: surrounded},
			{Config: describe(`""`), PlanOnly: true, ExpectError: length},
			{Config: describe(`"` + strings.Repeat("a", 501) + `"`), PlanOnly: true, ExpectError: length},
			{Config: describe(`"` + emoji + "\U0001F4B6" + `"`), PlanOnly: true, ExpectError: length},
			{
				Config:   teamConfigWith(api, "  visibility = \"private\"\n"),
				PlanOnly: true, ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{Config: describe(`"` + umlauts + `"`), Check: resource.TestCheckResourceAttr(aTeam, "description", umlauts)},
			{Config: describe(`"` + emoji + `"`), Check: resource.TestCheckResourceAttr(aTeam, "description", emoji)},
			{
				Config: describe(`"Runs payments\nand refunds"`),
				Check:  resource.TestCheckResourceAttr(aTeam, "description", "Runs payments\nand refunds"),
			},
			{
				Config: describe("chomp(<<EOT\nRuns payments\nEOT\n)"),
				Check:  resource.TestCheckResourceAttr(aTeam, "description", "Runs payments"),
			},
		},
	})
}

func TestTeamDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: teamConfig(api, "Platform", "")},
			{
				PreConfig:          func() { api.Remove(teams, onlyID(t, api, teams)) },
				Config:             teamConfig(api, "Platform", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestTeamAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)
	api.FailNext(http.MethodPost, teams, fakeapi.Problem(http.StatusConflict, "conflict", "Team 'Platform' already exists"))
	fail := func(method, detail string) func() {
		return func() {
			api.FailNext(method, teams+"/"+onlyID(t, api, teams), fakeapi.Problem(http.StatusConflict, "conflict", detail))
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: teamConfig(api, "Platform", ""), ExpectError: regexp.MustCompile(`Failed to create team(.|\n)*already\s+exists`)},
			{Config: teamConfig(api, "Platform", "")},
			{
				PreConfig: fail(http.MethodPatch, "Cannot rename system team"), Config: teamConfig(api, "Renamed", ""),
				ExpectError: regexp.MustCompile(`Failed to update team(.|\n)*Cannot\s+rename`),
			},
			{
				PreConfig: fail(http.MethodGet, "Team is locked"), Config: teamConfig(api, "Platform", ""),
				ExpectError: regexp.MustCompile(`Failed to read team(.|\n)*Team\s+is\s+locked`),
			},
			{
				PreConfig: fail(http.MethodDelete, "Cannot delete system team"), Config: api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete team(.|\n)*Cannot\s+delete`),
			},
		},
	})
}

func TestTeamCapabilityRefusalNamesTheCapability(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	teamFake(api)
	collection := func() string { return teams }
	team := func() string { return teams + "/" + onlyID(t, api, teams) }
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   refuseNext(api, http.MethodPost, collection, costnative.APITokenCapabilityCreateTeam),
				Config:      teamConfig(api, "Platform", ""),
				ExpectError: lacksCapability("Failed to create team", costnative.APITokenCapabilityCreateTeam),
			},
			{Config: teamConfig(api, "Platform", "")},
			{
				PreConfig:   refuseNext(api, http.MethodPatch, team, costnative.APITokenCapabilityManageTeam),
				Config:      teamConfig(api, "Renamed", ""),
				ExpectError: lacksCapability("Failed to update team", costnative.APITokenCapabilityManageTeam),
			},
			{
				PreConfig:   refuseNext(api, http.MethodDelete, team, costnative.APITokenCapabilityDeleteTeam),
				Config:      teamConfig(api, "Platform", ""),
				Destroy:     true,
				ExpectError: lacksCapability("Failed to delete team", costnative.APITokenCapabilityDeleteTeam),
			},
		},
	})
}
