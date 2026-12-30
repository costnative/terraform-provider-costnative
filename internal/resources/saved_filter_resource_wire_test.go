package resources_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	savedFilterQuery  = "costs.provider = 'aws' AND costs.service = 'Amazon EC2'"
	savedFilterStored = `[{"field":"Provider","operator":"In","values":["aws"]},` +
		`{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}]`
	savedFilterGCPStored = `[{"field":"Provider","operator":"In","values":["gcp"]}]`
	// savedFilterLowerCase is a JSON filter the API reads but stores as savedFilterEC2Stored.
	savedFilterLowerCase = `[{"field":"serviceName","operator":"in","values":["Amazon EC2"]}]`
	savedFilterEC2Stored = `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}]`
)

// savedFilterTranslations is what the API translates each CQL saved filter to: its JSON document.
var savedFilterTranslations = map[string]string{savedFilterQuery: savedFilterStored}

// savedFilterDocuments is how the API stores a saved filter sent as CQL, or as JSON in a spelling it
// canonicalises: as its JSON document.
var savedFilterDocuments = map[string]string{
	savedFilterQuery:     savedFilterStored,
	savedFilterLowerCase: savedFilterEC2Stored,
}

// translatedFilters serves the translate operation the provider uses to tell whether a configured
// CQL filter means the stored JSON: each CQL filter in documents translates to its JSON document,
// a serviceFilter to its serviceDocument, and any other text does not parse.
func translatedFilters(api *fakeapi.Server, documents map[string]string) {
	api.Handle("POST /v1/cost-filters/translate", func(r fakeapi.Request) fakeapi.Response {
		query, _ := r.Body["filter"].(string)
		stored, ok := documents[query]
		if !ok {
			stored, ok = serviceDocument(query)
		}
		if !ok {
			stored, ok = exampleDocument(query)
		}
		if !ok {
			return fakeapi.Problem(http.StatusBadRequest, "CostFilter.Invalid", "The filter does not parse")
		}
		return fakeapi.JSON(map[string]any{"filter": stored, "query": query})
	})
}

// storedFilter is a sent filter as the API stores and answers it: a filter in documents as its JSON
// document, any other JSON document re-serialised, which here means in sorted key order, and no
// filter as none.
func storedFilter(documents map[string]string, sent any) any {
	text, ok := sent.(string)
	if !ok {
		return sent
	}
	if stored, ok := documents[text]; ok {
		return stored
	}
	if stored, ok := serviceDocument(text); ok {
		return stored
	}
	if stored, ok := exampleDocument(text); ok {
		return stored
	}
	var document any
	if json.Unmarshal([]byte(text), &document) == nil {
		canonical, _ := json.Marshal(document)
		return string(canonical)
	}
	return text
}

// savedFilterFake serves /v1/saved-filters, storing the filter as its JSON document as the API does,
// and the translate operation.
func savedFilterFake(api *fakeapi.Server) {
	api.Collection("/v1/saved-filters", fakeapi.Collection{
		IDPrefix:  "flt_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			return map[string]any{
				"workspaceId": body["workspaceId"],
				"name":        trimmed(body["name"]),
				"filter":      storedFilter(savedFilterDocuments, body["filter"]),
				"createdAt":   "2026-10-01T09:30:00Z",
			}
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			obj["filter"] = storedFilter(savedFilterDocuments, obj["filter"])
		},
	})
	translatedFilters(api, savedFilterTranslations)
}

func savedFilterConfig(api *fakeapi.Server, name, extra string) string {
	return savedFilterConfigWith(api, name, savedFilterQuery, extra)
}

func savedFilterConfigWith(api *fakeapi.Server, name, filter, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_saved_filter" "f" {
  workspace_id = %q
  name         = %q
  filter       = %q
%s}
`, testWorkspace, name, filter, extra)
}

// savedFilterStoredAs checks the API holds the saved filter's filter as want.
func savedFilterStoredAs(t *testing.T, api *fakeapi.Server, want string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		stored, _ := api.Get("/v1/saved-filters", savedFilterOnlyID(t, api))
		if stored["filter"] != want {
			return fmt.Errorf("stored filter = %v, want %s", stored["filter"], want)
		}
		return nil
	}
}

func savedFilterOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/saved-filters")
	if len(ids) != 1 {
		t.Fatalf("saved filters = %v, want one", ids)
	}
	return ids[0]
}

func TestSavedFilterLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				// The API answers with the filter's JSON document; the configured CQL means the same, so
				// state keeps it and the refresh plan the step runs after apply stays empty.
				Config: savedFilterConfig(api, "EC2", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "name", "EC2"),
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "filter", savedFilterQuery),
					savedFilterStoredAs(t, api, savedFilterStored),
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "created_at", "2026-10-01T09:30:00Z"),
					resource.TestMatchResourceAttr("costnative_saved_filter.f", "id", regexp.MustCompile(`^flt_.{22}$`)),
					func(*terraform.State) error {
						create := api.LastRequest(http.MethodPost, "/v1/saved-filters")
						if create.Body["workspaceId"] != testWorkspace || create.Body["name"] != "EC2" ||
							create.Body["filter"] != savedFilterQuery {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: savedFilterConfig(api, "EC2 compute", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "name", "EC2 compute"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/saved-filters/"+savedFilterOnlyID(t, api))
						if update.Body["name"] != "EC2 compute" {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						if _, sent := update.Body["filter"]; sent {
							return fmt.Errorf("update sent an unchanged filter: %s", update.Raw)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_saved_filter.f",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					return savedFilterOnlyID(t, api), nil
				},
				// An import has no configured CQL to keep, so it reads the filter as the stored JSON.
				ImportStateVerifyIgnore: []string{"filter"},
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if got := states[0].Attributes["filter"]; got != savedFilterStored {
						return fmt.Errorf("imported filter = %q, want the stored JSON", got)
					}
					return nil
				},
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/saved-filters"); len(ids) != 0 {
				return fmt.Errorf("saved filters left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// Clearing the workspace's default filter moves the filter's version and nothing Terraform manages, so an
// update and a destroy that follow it in one run apply on one retry. A change to the filter itself is
// refused, and kept.
func TestSavedFilterWritesAreRetriedOverAVersionOnlyTheDefaultMoved(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)
	var object string
	movedBy := func(method string, change func(obj map[string]any)) func() {
		return func() {
			id := savedFilterOnlyID(t, api)
			object = "/v1/saved-filters/" + id
			api.BeforeNext(method, object, func() { api.Update("/v1/saved-filters", id, change) })
		}
	}
	defaultCleared := func(map[string]any) {}
	sent := func(method string, want int) error {
		if got := len(api.Requests(method, object)); got != want {
			return fmt.Errorf("sent %d %s, want %d", got, method, want)
		}
		return nil
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savedFilterConfig(api, "EC2", "")},
			{
				PreConfig: movedBy(http.MethodPatch, defaultCleared),
				Config:    savedFilterConfig(api, "EC2 compute", ""),
				Check:     func(*terraform.State) error { return sent(http.MethodPatch, 2) },
			},
			{
				PreConfig:   movedBy(http.MethodDelete, func(obj map[string]any) { obj["name"] = "Renamed in the console" }),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile("Saved filter changed outside Terraform"),
			},
			{
				PreConfig: func() {
					if err := sent(http.MethodDelete, 1); err != nil {
						t.Error(err)
					}
					movedBy(http.MethodDelete, defaultCleared)()
				},
				Config: api.ProviderBlock(),
				Check:  func(*terraform.State) error { return sent(http.MethodDelete, 3) },
			},
		},
	})
}

// An import has no configured text to keep, so it reads the filter as the stored JSON document.
func TestSavedFilterIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)
	const id = "flt_0000000000000000000099"
	api.PutIn("/v1/saved-filters", testWorkspace, id, map[string]any{
		"name": "EC2", "filter": savedFilterStored, "createdAt": "2026-10-01T09:30:00Z",
	})
	testImport(t, imported{
		address: "costnative_saved_filter.f",
		config:  savedFilterConfigWith(api, "EC2", savedFilterStored, ""),
		id:      id,
	})
}

func TestSavedFilterDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savedFilterConfig(api, "EC2", "")},
			{
				PreConfig:          func() { api.Remove("/v1/saved-filters", savedFilterOnlyID(t, api)) },
				Config:             savedFilterConfig(api, "EC2", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

func TestSavedFilterUpdateFailureSurfacesTheAPIError(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savedFilterConfig(api, "EC2", "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/saved-filters/"+savedFilterOnlyID(t, api),
						fakeapi.Problem(http.StatusBadRequest, "Validation", "The filter does not parse"))
				},
				Config:      savedFilterConfig(api, "EC2 renamed", ""),
				ExpectError: regexp.MustCompile(`Failed to update saved filter(.|\n)*The\s+filter\s+does\s+not\s+parse`),
			},
		},
	})
}

func TestSavedFilterRefusesAWorkspaceIDWithoutItsPrefix(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + `
resource "costnative_saved_filter" "f" {
  workspace_id = "fld_0000000000000000000001"
  name         = "EC2"
  filter       = "provider = 'aws'"
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Invalid token format`),
			},
		},
	})
}

// The API refuses a blank filter, so it is refused at plan rather than at apply.
func TestSavedFilterRefusesAnEmptyFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: api.ProviderBlock() + `
resource "costnative_saved_filter" "f" {
  name   = "EC2"
  filter = ""
}
`,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`string length must be at least 1`),
			},
		},
	})
}

// A filter written as the JSON document in another key order means the stored one, so it is kept as
// written and plans nothing.
func TestSavedFilterJSONFilterInAnotherKeyOrderPlansNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)
	reordered := `[{"values":["aws"],"operator":"In","field":"Provider"},` +
		`{"field":"ServiceName","values":["Amazon EC2"],"operator":"In"}]`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: savedFilterConfigWith(api, "EC2", reordered, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "filter", reordered),
					savedFilterStoredAs(t, api, savedFilterStored),
				),
			},
		},
	})
}

// The API reads a JSON filter's names in any case and answers its canonical document, which the
// configured text still means, so the create keeps the configuration and a later plan shows nothing.
func TestSavedFilterJSONFilterTheAPICanonicalizesPlansNoChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: savedFilterConfigWith(api, "EC2", savedFilterLowerCase, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "filter", savedFilterLowerCase),
					savedFilterStoredAs(t, api, savedFilterEC2Stored),
				),
			},
			{
				Config:   savedFilterConfigWith(api, "EC2", savedFilterLowerCase, ""),
				PlanOnly: true,
			},
		},
	})
}

// A filter edited outside Terraform no longer means the configured CQL, so a refresh takes the
// API's document into state and the plan shows an update, which writes the configuration back.
func TestSavedFilterChangedOutsideTerraformShowsInStateAndPlansAnUpdate(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savedFilterFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savedFilterConfig(api, "EC2", "")},
			{
				PreConfig: func() {
					api.Update("/v1/saved-filters", savedFilterOnlyID(t, api), func(obj map[string]any) {
						obj["filter"] = savedFilterGCPStored
					})
				},
				RefreshState:       true,
				Check:              resource.TestCheckResourceAttr("costnative_saved_filter.f", "filter", savedFilterGCPStored),
				ExpectNonEmptyPlan: true,
				RefreshPlanChecks: resource.RefreshPlanChecks{PostRefresh: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_saved_filter.f", plancheck.ResourceActionUpdate),
				}},
			},
			{
				Config: savedFilterConfig(api, "EC2", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_saved_filter.f", "filter", savedFilterQuery),
					savedFilterStoredAs(t, api, savedFilterStored),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/saved-filters/"+savedFilterOnlyID(t, api))
						if update.Body["filter"] != savedFilterQuery {
							return fmt.Errorf("update body = %s, want the configured filter", update.Raw)
						}
						return nil
					},
				),
			},
		},
	})
}
