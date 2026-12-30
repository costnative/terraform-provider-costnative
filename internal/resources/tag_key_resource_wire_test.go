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
	tagKeys       = "/v1/tag-keys"
	tagKeyAddress = "costnative_tag_key.k"
	tagKeyID      = "tag_0000000000000000000042"
)

// tagKeyFake serves /v1/tag-keys over the keys imports found, as the API does: nothing creates one, a
// restricted one is listed and read only by a token carrying manageTagKeys, and an update answers the key
// as stored.
func tagKeyFake(api *fakeapi.Server, keys ...map[string]any) {
	for _, key := range keys {
		api.Put(tagKeys, key["id"].(string), key)
	}
	hidden := func(key map[string]any) bool {
		return key["isRestricted"] == true && !api.Carries(costnative.APITokenCapabilityManageTagKeys)
	}
	api.Handle("GET "+tagKeys, func(r fakeapi.Request) fakeapi.Response {
		items := []any{}
		for _, id := range api.IDs(tagKeys) {
			if key, _ := api.Get(tagKeys, id); !hidden(key) {
				items = append(items, key)
			}
		}
		return fakeapi.Page(r, tagKeys, items)
	})
	api.Handle("GET "+tagKeys+"/{id}", func(r fakeapi.Request) fakeapi.Response {
		key, ok := api.Get(tagKeys, r.PathValue("id"))
		if !ok || hidden(key) {
			return fakeapi.NotFound()
		}
		return fakeapi.JSON(key)
	})
	api.Handle("PATCH "+tagKeys+"/{id}", func(r fakeapi.Request) fakeapi.Response {
		if _, ok := api.Get(tagKeys, r.PathValue("id")); !ok {
			return fakeapi.NotFound()
		}
		api.Update(tagKeys, r.PathValue("id"), func(key map[string]any) { fakeapi.Merge(key, r.Body) })
		key, _ := api.Get(tagKeys, r.PathValue("id"))
		return fakeapi.JSON(key)
	})
}

func importedTagKey(id, key string) map[string]any {
	return map[string]any{
		"id": id, "key": key, "providers": []any{"aws"}, "visibility": "shown", "isRestricted": false,
		"lastSeenAt": "2026-12-20T06:00:00Z", "createdAt": "2026-10-01T06:00:00Z",
	}
}

func tagKeyConfig(api *fakeapi.Server, key, attrs string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_tag_key" "k" {
  key = %q
%s}
`, key, attrs)
}

// sentToTagKey checks the body of the last update of the tag key.
func sentToTagKey(api *fakeapi.Server, want map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if sent := api.LastRequest(http.MethodPatch, tagKeys+"/"+tagKeyID); fmt.Sprint(sent.Body) != fmt.Sprint(want) {
			return fmt.Errorf("sent %s, want %v", sent.Raw, want)
		}
		return nil
	}
}

// The key is found past the list's first page, changed in place and reset on destroy, which deletes
// nothing.
func TestTagKeyLifecycleAdoptsTheKeyAndResetsIt(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	keys := []map[string]any{importedTagKey(tagKeyID, "Environment")}
	for i := range 120 {
		keys = append(keys, importedTagKey(fmt.Sprintf("tag_%022d", 100+i), fmt.Sprintf("key-%d", i)))
	}
	keys = append(keys, importedTagKey("tag_0000000000000000000001", "environment"))
	tagKeyFake(api, keys...)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: tagKeyConfig(api, "Environment", "  visibility    = \"preferred\"\n  is_restricted = true\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagKeyAddress, "id", tagKeyID),
					resource.TestCheckResourceAttr(tagKeyAddress, "visibility", "preferred"),
					resource.TestCheckResourceAttr(tagKeyAddress, "is_restricted", "true"),
					resource.TestCheckResourceAttr(tagKeyAddress, "created_at", "2026-10-01T06:00:00Z"),
					sentToTagKey(api, map[string]any{"visibility": "preferred", "isRestricted": true}),
				),
			},
			{ResourceName: tagKeyAddress, ImportState: true, ImportStateVerify: true},
			{
				Config:           tagKeyConfig(api, "Environment", "  visibility    = \"hidden\"\n  is_restricted = true\n"),
				ConfigPlanChecks: updatesInPlace(tagKeyAddress),
				Check:            sentToTagKey(api, map[string]any{"visibility": "hidden"}),
			},
		},
		CheckDestroy: func(state *terraform.State) error {
			if deleted := api.Requests(http.MethodDelete, ""); len(deleted) != 0 {
				return fmt.Errorf("destroy deleted %s", deleted[0].Path)
			}
			return sentToTagKey(api, map[string]any{"visibility": "shown", "isRestricted": false})(state)
		},
	})
}

// Each argument, once removed, goes back to the default.
func TestTagKeyArgumentRemovedIsReset(t *testing.T) {
	t.Parallel()
	for attribute, c := range map[string]struct {
		set   string
		reset map[string]any
	}{
		"visibility":    {`"hidden"`, map[string]any{"visibility": "shown"}},
		"is_restricted": {`true`, map[string]any{"isRestricted": false}},
	} {
		t.Run(attribute, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
			testRemoval(t, removal{
				with:    tagKeyConfig(api, "Environment", fmt.Sprintf("  %s = %s\n", attribute, c.set)),
				without: tagKeyConfig(api, "Environment", ""),
				reset:   sentToTagKey(api, c.reset),
			})
		})
	}
}

// Another key is another tag key: the first is reset and the second taken over.
func TestTagKeyOfAnotherNameReplaces(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	const other = "tag_0000000000000000000043"
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"), importedTagKey(other, "Team"))

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: tagKeyConfig(api, "Environment", "  visibility = \"preferred\"\n")},
			{
				Config: tagKeyConfig(api, "Team", "  visibility = \"preferred\"\n"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(tagKeyAddress, plancheck.ResourceActionReplace),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(tagKeyAddress, "id", other),
					sentToTagKey(api, map[string]any{"visibility": "shown"}),
				),
			},
		},
	})
}

// A destroy leaves a restriction someone else set, before the import or in the console since.
func TestTagKeyDestroyLeavesARestrictionItDidNotSet(t *testing.T) {
	t.Parallel()
	restricted := func(t *testing.T, api *fakeapi.Server) func(*terraform.State) error {
		return func(*terraform.State) error { return storedField(t, api, tagKeys, "isRestricted", true)(nil) }
	}

	t.Run("restricted in the console", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
		config := tagKeyConfig(api, "Environment", "  visibility = \"hidden\"\n")
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config},
				{
					PreConfig: func() {
						api.Update(tagKeys, tagKeyID, func(key map[string]any) { key["isRestricted"] = true })
					},
					Config:  config,
					Destroy: true,
				},
			},
			CheckDestroy: resource.ComposeAggregateTestCheckFunc(
				sentToTagKey(api, map[string]any{"visibility": "shown"}), restricted(t, api)),
		})
	})

	t.Run("restricted before", func(t *testing.T) {
		t.Parallel()
		api := fakeapi.New(t)
		key := importedTagKey(tagKeyID, "Environment")
		key["isRestricted"] = true
		tagKeyFake(api, key)
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{
					Config:      tagKeyConfig(api, "Environment", ""),
					ExpectError: regexp.MustCompile(prose(`The tag key "Environment" is restricted already.`)),
				},
				{Config: tagKeyConfig(api, "Environment", "  is_restricted = true\n")},
			},
			CheckDestroy: restricted(t, api),
		})
	})
}

func TestTagKeyNoImportedCostCarriesIsRefused(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			Config:      tagKeyConfig(api, "environment", ""),
			ExpectError: regexp.MustCompile(prose(`No imported cost carries the tag key "environment".`)),
		}},
	})
	if sent := writes(api); len(sent) != 0 {
		t.Errorf("a refused create sent %v", sent)
	}
}

func TestTagKeyRefusedAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
	refusedAtPlan(t, api, map[string]refusedConfig{
		"a blank key":           {tagKeyConfig(api, " ", ""), "is blank"},
		"an unknown visibility": {tagKeyConfig(api, "Environment", "  visibility = \"Hidden\"\n"), "value must be one of"},
	})
}

func TestTagKeyIsImportedByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	key := importedTagKey(tagKeyID, "Environment")
	key["visibility"], key["isRestricted"] = "hidden", true
	tagKeyFake(api, key)
	config := tagKeyConfig(api, "Environment", "  visibility    = \"hidden\"\n  is_restricted = true\n")
	testImport(t, imported{address: tagKeyAddress, config: config, id: tagKeyID})
	testImportRefused(t, tagKeyAddress, config, "Environment", "tag_...")
}

// A token without manageTagKeys reads a restricted key as not found, so the refresh fails rather than
// forget the key. With it, a key that is gone is forgotten.
func TestTagKeyIsForgottenOnlyWhenItIsGone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
	config := tagKeyConfig(api, "Environment", "  is_restricted = true\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:   func() { api.Me(without(costnative.APITokenCapabilityManageTagKeys)) },
				Config:      config,
				ExpectError: regexp.MustCompile(`Failed to read tag key(.|\n)*manageTagKeys`),
			},
			{
				PreConfig: func() {
					api.Me(without())
					api.Remove(tagKeys, tagKeyID)
				},
				RefreshState:       true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestTagKeyAPIErrorsBecomeDiagnostics(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
	config := tagKeyConfig(api, "Environment", "  visibility = \"hidden\"\n")
	fail := func(method, path string) func() {
		return func() {
			api.FailNext(method, path, fakeapi.Problem(http.StatusConflict, "conflict", "The key is busy"))
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig: fail(http.MethodGet, tagKeys), Config: config,
				ExpectError: regexp.MustCompile(`Failed to look up tag key(.|\n)*The\s+key\s+is\s+busy`),
			},
			{
				PreConfig: fail(http.MethodPatch, tagKeys+"/"+tagKeyID), Config: config,
				ExpectError: regexp.MustCompile(`Failed to change tag key(.|\n)*The\s+key\s+is\s+busy`),
			},
			{Config: config},
			{
				PreConfig: fail(http.MethodGet, tagKeys+"/"+tagKeyID), Config: config,
				ExpectError: regexp.MustCompile(`Failed to read tag key(.|\n)*The\s+key\s+is\s+busy`),
			},
			{
				PreConfig: fail(http.MethodPatch, tagKeys+"/"+tagKeyID), Config: config, Destroy: true,
				ExpectError: regexp.MustCompile(`Failed to reset tag key(.|\n)*The\s+key\s+is\s+busy`),
			},
		},
	})
}

// A key restricted by an update, after a refused one that changed nothing, was restricted by Terraform,
// so the destroy lifts it as it does a restriction the create set.
func TestTagKeyRestrictedByAnUpdateIsLiftedOnDestroy(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	tagKeyFake(api, importedTagKey(tagKeyID, "Environment"))
	open := tagKeyConfig(api, "Environment", "  is_restricted = false\n")
	restricted := tagKeyConfig(api, "Environment", "  is_restricted = true\n")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		CheckDestroy:             sentToTagKey(api, map[string]any{"isRestricted": false}),
		Steps: []resource.TestStep{
			{Config: open},
			{
				PreConfig:   func() { refuseAs(api, http.MethodPatch, tagKeys+"/"+tagKeyID, "The key is busy") },
				Config:      restricted,
				ExpectError: failedTo("change tag key", "The key is busy"),
			},
			{
				Config:           restricted,
				ConfigPlanChecks: updatesInPlace(tagKeyAddress),
				Check:            sentToTagKey(api, map[string]any{"isRestricted": true}),
			},
		},
	})
}
