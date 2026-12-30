package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	segmentPath    = "/v1/segments"
	segmentAddress = "costnative_segment.s"
	segmentTeam    = "team_0000000000000000000001"
)

// segmentFake serves /v1/segments. Like the API, a shared segment keeps no team, product or cost
// center, stores its split with every member, and refuses an update naming what only a direct one
// has. A direct one refuses a split, and null for its name or its team unless the other is beside it.
func segmentFake(api *fakeapi.Server) {
	store := func(obj map[string]any) {
		for _, text := range []string{"name", "product", "costCenter"} {
			obj[text] = trimmed(obj[text])
		}
		obj["teamName"] = nil
		if obj["teamId"] != nil {
			obj["teamName"] = "Team Checkout"
		}
		channels := []any{}
		if sent, ok := distinctApps(obj["anomalyChannelIds"]).([]any); ok {
			channels = sent
		}
		obj["anomalyChannelIds"] = channels
	}
	api.Collection(segmentPath, fakeapi.Collection{
		IDPrefix:  "seg_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{"isShared": false, "split": nil, "createdAt": "2026-10-03T10:00:00Z"}
			fakeapi.Merge(obj, body)
			store(obj)
			if obj["isShared"] == true {
				obj["product"], obj["costCenter"], obj["split"] = "", "", storedSplit(body["split"])
			}
			return obj
		},
		Refuse: func(obj, body map[string]any) *fakeapi.Response {
			refuse := func(detail string) *fakeapi.Response {
				resp := fakeapi.Problem(http.StatusBadRequest, "Segment.Invalid", detail)
				return &resp
			}
			if obj["isShared"] != true {
				team, sentTeam := body["teamId"]
				name, sentName := body["name"]
				if sentTeam && team == nil && name == nil || sentName && name == nil && team == nil {
					return refuse("A direct segment names a team or an owner")
				}
				if _, sent := body["split"]; sent {
					return refuse("Only a shared segment has a split")
				}
				return nil
			}
			for _, field := range []string{"teamId", "product", "costCenter"} {
				if _, sent := body[field]; sent {
					return refuse("A shared segment has no " + field)
				}
			}
			return nil
		},
		Apply: func(obj, body map[string]any) {
			split := obj["split"]
			fakeapi.Merge(obj, body)
			obj["split"] = split
			if sent, ok := body["split"]; ok {
				obj["split"] = storedSplit(sent)
			}
			store(obj)
		},
	})
}

// storedSplit is a split as the API answers it: proportional when none was sent, the texts trimmed,
// and every member there, null, empty or false where unset.
func storedSplit(sent any) map[string]any {
	split, _ := sent.(map[string]any)
	stored := map[string]any{
		"method": "proportional", "targets": []any{}, "businessMetricId": split["businessMetricId"],
		"labelColumn": trimmed(split["labelColumn"]), "labelPattern": split["labelPattern"], "isMeasuredUsageOnly": split["isMeasuredUsageOnly"] == true, "joinKeys": []any{},
	}
	if method := split["method"]; method != nil {
		stored["method"] = method
	}
	targets := []any{}
	sentTargets, _ := split["targets"].([]any)
	for _, entry := range sentTargets {
		target := entry.(map[string]any)
		values := []any{}
		sentValues, _ := target["matchValues"].([]any)
		for _, value := range sentValues {
			values = append(values, trimmed(value))
		}
		targets = append(targets, map[string]any{
			"segmentId": target["segmentId"], "percent": target["percent"], "matchValues": values, "matchPattern": target["matchPattern"],
		})
	}
	stored["targets"] = targets
	keys := []any{}
	sentKeys, _ := split["joinKeys"].([]any)
	for _, entry := range sentKeys {
		key := entry.(map[string]any)
		keys = append(keys, map[string]any{
			"field": key["field"], "tagKey": trimmed(key["tagKey"]), "labelColumn": trimmed(key["labelColumn"]),
		})
	}
	stored["joinKeys"] = keys
	return stored
}

// segmentConfig is a direct segment owned by name with attributes beside it, one per line.
func segmentConfig(api *fakeapi.Server, name, product, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_segment" "s" {
  workspace_id = %q
  name         = %q
  product      = %q
  cost_center  = "CC-100"
%s}
`, testWorkspace, name, product, extra)
}

// teamSegmentConfig is a direct segment a team owns.
func teamSegmentConfig(api *fakeapi.Server) string {
	return strings.Replace(segmentConfig(api, "Platform", "Checkout", ""),
		`name         = "Platform"`, fmt.Sprintf("team_id      = %q", segmentTeam), 1)
}

func segmentOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	return onlyID(t, api, segmentPath)
}

func TestSegmentLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: segmentConfig(api, "Platform", "Checkout", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(segmentAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(segmentAddress, "name", "Platform"),
					resource.TestCheckResourceAttr(segmentAddress, "cost_center", "CC-100"),
					resource.TestCheckResourceAttr(segmentAddress, "created_at", "2026-10-03T10:00:00Z"),
					resource.TestCheckNoResourceAttr(segmentAddress, "team_id"),
					resource.TestMatchResourceAttr(segmentAddress, "id", regexp.MustCompile(`^seg_.{22}$`)),
					func(*terraform.State) error {
						want := map[string]any{"workspaceId": testWorkspace, "name": "Platform", "product": "Checkout", "costCenter": "CC-100"}
						if create := api.LastRequest(http.MethodPost, segmentPath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: segmentConfig(api, "Platform", "Payments", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(segmentAddress, plancheck.ResourceActionUpdate),
				}},
				Check: storedField(t, api, segmentPath, "product", "Payments"),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(segmentPath); len(ids) != 0 {
				return fmt.Errorf("segments left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// A segment moves from a name to a team and back in place, in one request that never leaves it
// without an owner.
func TestSegmentMovesBetweenANameAndATeam(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	owned := func(config string, name, team any) resource.TestStep {
		return resource.TestStep{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				storedField(t, api, segmentPath, "name", name),
				storedField(t, api, segmentPath, "teamId", team),
			),
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			owned(segmentConfig(api, "Platform", "Checkout", ""), "Platform", nil),
			owned(teamSegmentConfig(api), nil, segmentTeam),
			owned(segmentConfig(api, "Platform", "Checkout", ""), "Platform", nil),
		},
	})
}

func TestSegmentWithoutItsAnomalyChannelsHasNone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	testRemoval(t, removal{
		with:    segmentConfig(api, "Platform", "Checkout", "  anomaly_channel_ids = [\"app_0000000000000000000001\"]\n"),
		without: segmentConfig(api, "Platform", "Checkout", ""),
		reset:   storedField(t, api, segmentPath, "anomalyChannelIds", []any{}),
	})
}

func TestSegmentIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	const id = "seg_0000000000000000000099"
	api.PutIn(segmentPath, testWorkspace, id, map[string]any{
		"teamId": segmentTeam, "name": nil, "teamName": "Team Checkout", "product": "Checkout", "costCenter": "CC-100",
		"isShared": false, "split": nil, "anomalyChannelIds": []any{}, "createdAt": "2026-10-03T10:00:00Z",
	})
	testImport(t, imported{address: segmentAddress, config: teamSegmentConfig(api), id: id})
}

// Each kind of segment is a resource of its own, so an import of the other kind names the one to use.
func TestSegmentImportOfTheOtherKindIsRefused(t *testing.T) {
	t.Parallel()
	const id = "seg_0000000000000000000099"
	for address, c := range map[string]struct {
		shared bool
		want   string
	}{
		segmentAddress:                {true, "is a shared segment. Import it into a costnative_shared_segment resource."},
		"costnative_shared_segment.s": {false, "is a direct segment. Import it into a costnative_segment resource."},
	} {
		t.Run(address, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			segmentFake(api)
			api.PutIn(segmentPath, testWorkspace, id, map[string]any{
				"name": "Platform", "product": "", "costCenter": "", "isShared": c.shared, "anomalyChannelIds": []any{},
				"createdAt": "2026-10-03T10:00:00Z",
			})
			config := segmentConfig(api, "Platform", "Checkout", "")
			if !c.shared {
				config = sharedSegmentConfig(api, "Platform", "")
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					ResourceName: address, Config: config, ImportState: true, ImportStateId: id,
					ExpectError: regexp.MustCompile(prose(c.want)),
				}},
			})
		})
	}
}

func TestSegmentDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	config := segmentConfig(api, "Platform", "Checkout", "")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig: func() { api.Remove(segmentPath, segmentOnlyID(t, api)) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(segmentAddress, plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestSegmentAPIErrorsSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	config := segmentConfig(api, "Platform", "Checkout", "")
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					api.FailNext(http.MethodPost, segmentPath,
						fakeapi.Problem(http.StatusConflict, "Conflict", "A segment with this name already exists"))
				},
				Config:      config,
				ExpectError: regexp.MustCompile(`Failed to create segment(.|\n)*A\s+segment\s+with\s+this\s+name\s+already\s+exists`),
			},
			{Config: config},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, segmentPath+"/"+segmentOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "Segment.InUse", "An allocation rule names it"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete segment(.|\n)*An\s+allocation\s+rule\s+names\s+it`),
			},
		},
	})
}

func TestSegmentRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	segmentFake(api)
	config := segmentConfig(api, "Platform", "Checkout", "")
	without := func(line string) string { return strings.Replace(config, line, "", 1) }
	refusedAtPlan(t, api, map[string]refusedConfig{
		"a name and a team":  {segmentConfig(api, "Platform", "Checkout", fmt.Sprintf("  team_id = %q\n", segmentTeam)), "Invalid Attribute Combination"},
		"no owner":           {without(`name         = "Platform"`), "Invalid Attribute Combination"},
		"no product":         {without(`product      = "Checkout"`), `"product" is required`},
		"an empty product":   {segmentConfig(api, "Platform", "", ""), "must be 1 to 200 characters"},
		"no cost center":     {without(`cost_center  = "CC-100"`), `"cost_center" is required`},
		"a team of a report": {strings.Replace(teamSegmentConfig(api), segmentTeam, "crp_0000000000000000000001", 1), "team_"},
		"no channel":         {segmentConfig(api, "Platform", "Checkout", "  anomaly_channel_ids = []\n"), "at least 1"},
	})
}
