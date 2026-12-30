package datasources_test

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// lookupKind is one name-lookup data source as the fake API serves its kind.
type lookupKind struct {
	typeName string
	idPrefix string
	path     string
	nouns    string
	// workspace is false for a kind of the organization, searches whether its list takes a search.
	workspace, searches bool
}

var lookupKinds = []lookupKind{
	{"folder", "fld_", "/v1/folders", "folders", true, true},
	{"cost_report", "crp_", "/v1/cost-reports", "cost reports", true, true},
	{"dashboard", "dsh_", "/v1/dashboards", "dashboards", true, true},
	{"saved_filter", "flt_", "/v1/saved-filters", "saved filters", true, true},
	{"segment", "seg_", "/v1/segments", "segments", true, true},
	{"budget", "bud_", "/v1/budgets", "budgets", true, true},
	{"business_metric", "bmt_", "/v1/business-metrics", "business metrics", true, true},
	{"cost_adjustment", "cad_", "/v1/cost-adjustments", "cost adjustments", false, false},
	{"team", "team_", "/v1/teams", "teams", false, true},
	{"notification_channel", "app_", "/v1/notification-channels", "notification channels", false, false},
}

// kindOf is the kind of that type name.
func kindOf(typeName string) lookupKind {
	return lookupKinds[slices.IndexFunc(lookupKinds, func(k lookupKind) bool { return k.typeName == typeName })]
}

func (k lookupKind) item(id, name string) map[string]any {
	item := map[string]any{"id": id, "name": name, "filter": "provider = 'aws'"}
	if k.workspace {
		item["workspaceId"] = testWorkspace
	}
	return item
}

// search is the search a lookup by name sends.
func (k lookupKind) search(name string) url.Values {
	if !k.searches {
		return url.Values{"search": nil}
	}
	return url.Values{"search": {name}}
}

// serve answers the kind's list two items a page, holding only the items whose name has every word
// of the search, case ignored, as the API does, and its by-id route from the same items.
func (k lookupKind) serve(api *fakeapi.Server, items ...map[string]any) {
	api.Handle("GET "+k.path, func(r fakeapi.Request) fakeapi.Response {
		var matching []map[string]any
		for _, it := range items {
			if holdsEveryWord(it, r.Query.Get("search")) {
				matching = append(matching, it)
			}
		}
		pageNo := 1
		if r.Query.Get("page") == "2" {
			pageNo = 2
		}
		start, end := min((pageNo-1)*2, len(matching)), min(pageNo*2, len(matching))
		next := ""
		if end < len(matching) {
			query := r.Query
			query.Set("page", "2")
			next = k.path + "?" + query.Encode()
		}
		return page(k.path, next, matching[start:end]...)
	})
	api.Handle("GET "+k.path+"/{id}", func(r fakeapi.Request) fakeapi.Response {
		for _, it := range items {
			if it["id"] == r.PathValue("id") {
				return fakeapi.JSON(it)
			}
		}
		return fakeapi.NotFound()
	})
}

func holdsEveryWord(item map[string]any, search string) bool {
	name := strings.ToLower(fmt.Sprint(item["name"]))
	for _, word := range strings.Fields(strings.ToLower(search)) {
		if !strings.Contains(name, word) {
			return false
		}
	}
	return true
}

func (k lookupKind) config(body string) string {
	if k.workspace {
		body += fmt.Sprintf("\n  workspace_id = %q", testWorkspace)
	}
	return fmt.Sprintf("data \"costnative_%s\" \"x\" {\n  %s\n}\n", k.typeName, body)
}

// Every lookup keeps only the names equal to the one asked for, case included, across every page of
// the search, and says how many it found otherwise.
func TestNameLookupDataSources(t *testing.T) {
	t.Parallel()
	for _, k := range lookupKinds {
		address := "data.costnative_" + k.typeName + ".x"
		t.Run(k.typeName+" one match on a later page", func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			k.serve(api, k.item(k.idPrefix+"1", "Platform costs"), k.item(k.idPrefix+"2", "platform"), k.item(k.idPrefix+"3", "Platform"))
			checks := []resource.TestCheckFunc{
				resource.TestCheckResourceAttr(address, "id", k.idPrefix+"3"),
				resource.TestCheckResourceAttr(address, "name", "Platform"),
				sentQuery(api, k.path, k.search("Platform")),
			}
			if k.workspace {
				checks = append(checks, resource.TestCheckResourceAttr(address, "workspace_id", testWorkspace))
			} else {
				checks = append(checks, resource.TestCheckNoResourceAttr(address, "workspace_id"))
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + k.config(`name = "Platform"`),
					Check:  resource.ComposeAggregateTestCheckFunc(checks...),
				}},
			})
		})
		t.Run(k.typeName+" none", func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			k.serve(api, k.item(k.idPrefix+"1", "Platform costs"))
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + k.config(`name = "Platform"`),
					ExpectError: regexp.MustCompile(prose(fmt.Sprintf("No %s named %q", strings.TrimSuffix(k.nouns, "s"), "Platform"))),
				}},
			})
		})
		t.Run(k.typeName+" two", func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			k.serve(api, k.item(k.idPrefix+"1", "Shared"), k.item(k.idPrefix+"2", "Shared"))
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + k.config(`name = "Shared"`),
					ExpectError: regexp.MustCompile(`(?s)` + prose(fmt.Sprintf("Found 2 %s named %q", k.nouns, "Shared")) + `.*` +
						prose(": "+k.idPrefix+"1, "+k.idPrefix+"2. Set id to the one to read.")),
				}},
			})
		})
		t.Run(k.typeName+" by id", func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			k.serve(api, k.item(k.idPrefix+"1", "Platform"), k.item(k.idPrefix+"2", "Shared"), k.item(k.idPrefix+"3", "Other"))
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + k.config(fmt.Sprintf("id = %q", k.idPrefix+"3")),
					Check: resource.ComposeAggregateTestCheckFunc(
						resource.TestCheckResourceAttr(address, "id", k.idPrefix+"3"),
						resource.TestCheckResourceAttr(address, "name", "Other"),
					),
				}},
			})
		})
		t.Run(k.typeName+" an unknown id", func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			k.serve(api, k.item(k.idPrefix+"1", "Platform"), k.item(k.idPrefix+"2", "Shared"), k.item(k.idPrefix+"3", "Other"))
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config:      api.ProviderBlock() + k.config(fmt.Sprintf("id = %q", k.idPrefix+"9")),
					ExpectError: regexp.MustCompile(prose("Failed to read " + strings.TrimSuffix(k.nouns, "s"))),
				}},
			})
		})
		for name, body := range map[string]string{
			"neither input": `id = null`,
			"both inputs":   fmt.Sprintf("id = %q", k.idPrefix+"1") + "\n  " + `name = "Platform"`,
		} {
			t.Run(k.typeName+" "+name, func(t *testing.T) {
				t.Parallel()
				api := fakeapi.New(t)
				resource.UnitTest(t, resource.TestCase{
					ProtoV6ProviderFactories: factories,
					Steps: []resource.TestStep{{
						Config:      api.ProviderBlock() + k.config(body),
						ExpectError: regexp.MustCompile(`Exactly one of these attributes must be configured`),
					}},
				})
			})
		}
	}
}

// A folder list holds every folder at any depth, so a subfolder is found by its own name, and two subfolders of one name under different parents are two.
func TestFolderLookupFindsASubfolder(t *testing.T) {
	t.Parallel()
	k := kindOf("folder")
	folder := func(id, name string, parent any) map[string]any {
		return map[string]any{"id": id, "workspaceId": testWorkspace, "name": name, "parentFolderId": parent}
	}
	api := fakeapi.New(t)
	k.serve(api, folder("fld_1", "Platform", nil), folder("fld_2", "Runners", "fld_1"), folder("fld_3", "Data", nil),
		folder("fld_4", "Shared", "fld_3"), folder("fld_5", "Finance", nil), folder("fld_6", "Shared", "fld_5"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + k.config(`name = "Runners"`),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.costnative_folder.x", "id", "fld_2"),
				resource.TestCheckResourceAttr("data.costnative_folder.x", "parent_folder_id", "fld_1"),
			),
		}, {
			Config: api.ProviderBlock() + k.config(`name = "Platform"`),
			Check:  resource.TestCheckNoResourceAttr("data.costnative_folder.x", "parent_folder_id"),
		}, {
			Config:      api.ProviderBlock() + k.config(`name = "Shared"`),
			ExpectError: regexp.MustCompile(`(?s)` + prose(`Found 2 folders named "Shared"`) + `.*` + prose(`: fld_4, fld_6.`)),
		}},
	})
}

// A saved filter's lookup carries its filter, which a report's filter or another saved filter
// repeats.
func TestSavedFilterLookupCarriesItsFilter(t *testing.T) {
	t.Parallel()
	k := kindOf("saved_filter")
	api := fakeapi.New(t)
	k.serve(api, k.item("sfl_1", "AWS only"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config: api.ProviderBlock() + k.config(`name = "AWS only"`),
			Check:  resource.TestCheckResourceAttr("data.costnative_saved_filter.x", "filter", "provider = 'aws'"),
		}},
	})
}

// A segment's lookup says whether it is a shared one, whose cost is split.
func TestSegmentLookupTellsASharedOne(t *testing.T) {
	t.Parallel()
	k := kindOf("segment")
	api := fakeapi.New(t)
	direct, shared := k.item("seg_1", "Payments"), k.item("seg_2", "Platform")
	direct["isShared"], shared["isShared"] = false, true
	k.serve(api, direct, shared)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + k.config(`name = "Payments"`),
				Check:  resource.TestCheckResourceAttr("data.costnative_segment.x", "is_shared", "false"),
			},
			{
				Config: api.ProviderBlock() + k.config(`name = "Platform"`),
				Check:  resource.TestCheckResourceAttr("data.costnative_segment.x", "is_shared", "true"),
			},
		},
	})
}

// An ID needs no workspace, and one that contradicts the object's is refused rather than answered.
func TestNameLookupByIDReadsTheObjectsOwnWorkspace(t *testing.T) {
	t.Parallel()
	k := kindOf("dashboard")
	api := fakeapi.New(t)
	k.serve(api, k.item("dsh_1", "Overview"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + `data "costnative_dashboard" "x" { id = "dsh_1" }`,
				Check:  resource.TestCheckResourceAttr("data.costnative_dashboard.x", "workspace_id", testWorkspace),
			},
			{
				Config: api.ProviderBlock() + `data "costnative_dashboard" "x" {
  id           = "dsh_1"
  workspace_id = "wsp_0000000000000000000009"
}`,
				ExpectError: regexp.MustCompile(prose("The dashboard is in another workspace")),
			},
		},
	})
}

// A workspace-scoped lookup with no workspace_id and no provider workspace says what to set, and
// sends nothing.
func TestNameLookupNeedsAWorkspace(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      api.ProviderBlock() + `data "costnative_budget" "x" { name = "Platform" }`,
			ExpectError: regexp.MustCompile(prose("Set workspace_id here or in the provider block")),
		}},
	})
	if n := len(api.Requests("GET", "/v1/budgets")); n != 0 {
		t.Errorf("sent %d budget listings without a workspace", n)
	}
}
