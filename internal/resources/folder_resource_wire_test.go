package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// fakeFolders serves /v1/folders.
func fakeFolders(api *fakeapi.Server) {
	api.Collection("/v1/folders", fakeapi.Collection{
		IDPrefix:  "fld_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"workspaceId": body["workspaceId"], "name": trimmed(body["name"]), "parentFolderId": body["parentFolderId"],
				"savedFilterId": body["savedFilterId"], "costReportCount": 0, "dashboardCount": 2, "isRestricted": false,
			}
		},
	})
}

// folderWith is a folder called name with attributes beside it, one per line.
func folderWith(api *fakeapi.Server, name, attributes string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_folder" "f" {
  workspace_id = %q
  name         = %q
  %s
}
`, testWorkspace, name, attributes)
}

func folderConfig(api *fakeapi.Server, name string) string { return folderWith(api, name, "") }

func folderWithFilterConfig(api *fakeapi.Server, savedFilter string) string {
	if savedFilter == "" {
		return folderConfig(api, "Finance")
	}
	return folderWith(api, "Finance", fmt.Sprintf("saved_filter_id = %q", savedFilter))
}

// onlyFolderID is the ID of the one folder the fake holds.
func onlyFolderID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	return onlyID(t, api, "/v1/folders")
}

// A create whose answer comes after the timeout is asked for again under its key, so the folder it made is the
// one Terraform keeps and no second one is left that nothing manages.
func TestAFolderCreatedByATimedOutRequestIsKept(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	api.AnswerLate(http.MethodPost, "/v1/folders", 5*time.Second)
	config := strings.Replace(folderConfig(api, "Finance"), "provider \"costnative\" {", "provider \"costnative\" {\n  timeout = 1", 1)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: func(state *terraform.State) error {
				creates := api.Requests(http.MethodPost, "/v1/folders")
				if len(creates) != 2 || creates[0].Header.Get("Idempotency-Key") != creates[1].Header.Get("Idempotency-Key") {
					return fmt.Errorf("sent %d creates, want the first sent once more under its key", len(creates))
				}
				return resource.TestCheckResourceAttr("costnative_folder.f", "id", onlyFolderID(t, api))(state)
			},
		}},
	})
}

func TestFolderLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	const folder = "costnative_folder.f"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: folderConfig(api, "Finance"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(folder, "name", "Finance"),
					resource.TestCheckResourceAttr(folder, "workspace_id", testWorkspace),
					resource.TestCheckNoResourceAttr(folder, "parent_folder_id"),
					resource.TestMatchResourceAttr(folder, "id", regexp.MustCompile(`^fld_.{22}$`)),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/folders")
						if len(create.Body) != 2 || create.Body["workspaceId"] != testWorkspace || create.Body["name"] != "Finance" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: folderConfig(api, "Finance EU"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(folder, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(folder, "name", "Finance EU"),
					storedField(t, api, "/v1/folders", "name", "Finance EU"),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/folders"); len(ids) != 0 {
				return fmt.Errorf("folders left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestFolderIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	id := api.NextID("fld_")
	api.PutIn("/v1/folders", testWorkspace, id, map[string]any{
		"workspaceId": testWorkspace, "name": "Finance", "savedFilterId": "flt_0000000000000000000001",
	})
	testImport(t, imported{
		address: "costnative_folder.f", config: folderWithFilterConfig(api, "flt_0000000000000000000001"), id: id,
	})
}

func TestFolderImportNamesTheIDItExpects(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	testImportRefused(t, "costnative_folder.f", folderConfig(api, "Finance"),
		testWorkspace+":fld_0000000000000000000001", "fld_")
}

func TestFolderWithoutItsParentMovesToTheTop(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	testRemoval(t, removal{
		with:    folderWith(api, "Quarterly", `parent_folder_id = "fld_0000000000000000000077"`),
		without: folderConfig(api, "Quarterly"),
		reset:   storedField(t, api, "/v1/folders", "parentFolderId", nil),
	})
}

func TestFolderWithoutItsSavedFilterIsReadWithoutOne(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	testRemoval(t, removal{
		with:    folderWithFilterConfig(api, "flt_0000000000000000000001"),
		without: folderWithFilterConfig(api, ""),
		reset:   storedField(t, api, "/v1/folders", "savedFilterId", nil),
	})
}

// The create attaches the saved filter itself, so a filter the API refuses leaves no folder behind.
func TestFolderIsCreatedWithItsSavedFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					api.FailNext(http.MethodPost, "/v1/folders",
						fakeapi.Problem(http.StatusNotFound, "not_found", "The saved filter was not found"))
				},
				Config:      folderWithFilterConfig(api, "flt_0000000000000000000009"),
				ExpectError: regexp.MustCompile(`Failed to create folder(.|\n)*was\s+not\s+found`),
			},
			{
				Config: folderWithFilterConfig(api, "flt_0000000000000000000001"),
				Check: resource.ComposeAggregateTestCheckFunc(
					storedField(t, api, "/v1/folders", "savedFilterId", "flt_0000000000000000000001"),
					func(*terraform.State) error {
						if got := writes(api); len(got) != 2 {
							return fmt.Errorf("writes = %v, want the refused create and one create", got)
						}
						return nil
					},
				),
			},
			{
				Config: folderWithFilterConfig(api, "flt_0000000000000000000002"),
				Check:  storedField(t, api, "/v1/folders", "savedFilterId", "flt_0000000000000000000002"),
			},
		},
	})
}

// A folder deleted outside Terraform leaves state on the next refresh, so the plan recreates it
// rather than failing on a 404.
func TestFolderDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: folderConfig(api, "Finance")},
			{
				PreConfig:          func() { api.Remove("/v1/folders", onlyFolderID(t, api)) },
				Config:             folderConfig(api, "Finance"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestFolderRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	fakeFolders(api)
	refusedAtPlan(t, api, map[string]refusedConfig{
		"an empty name":        {folderConfig(api, ""), "must be 1 to 200 characters"},
		"a parent of a report": {folderWith(api, "Finance", `parent_folder_id = "crp_0000000000000000000001"`), "fld_"},
		"a filter of a folder": {folderWith(api, "Finance", `saved_filter_id = "fld_0000000000000000000001"`), "flt_"},
	})
}
