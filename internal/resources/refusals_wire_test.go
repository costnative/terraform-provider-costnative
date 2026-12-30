package resources_test

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// failedTo matches the diagnostic of a call the API refused: what failed, and the reason the API gave.
func failedTo(what, reason string) *regexp.Regexp {
	return regexp.MustCompile(`(?s)` + prose("Failed to "+what) + `.*` + prose(reason))
}

// refuseAs makes the next request to method and path a refusal the client does not retry, for reason.
func refuseAs(api *fakeapi.Server, method, path, reason string) {
	api.FailNext(method, path, fakeapi.Problem(http.StatusUnprocessableEntity, "validation_failed", reason))
}

// rereadRefused is what a write reports when the read that would allow its retry is refused.
const rereadRefused = "reading the object again failed: costnative: 422 validation_failed: Not readable now"

// unversionedResources is the resources beside versionedResources that a collection of the API holds.
func unversionedResources() []versionedResource {
	return []versionedResource{
		{"Lookup table", "costnative_lookup_table.l", "/v1/lookup-tables", "name", lookupTableFake,
			func(api *fakeapi.Server, v string) string { return lookupTableConfig(api, v, "") }},
		{"Calculation", "costnative_calculation.c", "/v1/calculations", "name", calculationFake,
			func(api *fakeapi.Server, v string) string { return calculationConfig(api, v, "") }},
		{"Cost adjustment", "costnative_cost_adjustment.a", "/v1/cost-adjustments", "name", costAdjustmentFake,
			func(api *fakeapi.Server, v string) string {
				return costAdjustmentConfig(api, fmt.Sprintf("  name = %q\n  percent = -10\n  provider_key = \"aws\"", v))
			}},
		{"Shared segment", sharedSegmentAddress, segmentPath, "name", segmentFake,
			func(api *fakeapi.Server, v string) string { return sharedSegmentConfig(api, v, "") }},
	}
}

// Whatever the API refuses is reported with the API's reason and changes nothing Terraform knows: a
// refused create leaves no object, a refused read or update leaves the object managed, so the next
// apply updates it in place rather than creating it twice, and a refused destroy keeps it for the next.
func TestARefusedCallKeepsTheObjectAsTerraformKnewIt(t *testing.T) {
	t.Parallel()
	for _, r := range slices.Concat(versionedResources(), unversionedResources()) {
		t.Run(r.kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			label := strings.ToLower(r.kind)
			object := func() string { return r.path + "/" + onlyID(t, api, r.path) }
			held := func(want string) {
				t.Helper()
				if obj, _ := api.Get(r.path, onlyID(t, api, r.path)); obj[r.field] != want {
					t.Errorf("%s = %v after the refusal, want %q kept", r.field, obj[r.field], want)
				}
			}
			var id string

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						PreConfig:   func() { refuseAs(api, http.MethodPost, r.path, "No more of these") },
						Config:      r.config(api, "First"),
						ExpectError: failedTo("create "+label, "No more of these"),
					},
					{
						PreConfig: func() {
							if ids := api.IDs(r.path); len(ids) != 0 {
								t.Errorf("%s holds %v after the refused create, want none", r.path, ids)
							}
						},
						Config: r.config(api, "First"),
						Check:  func(*terraform.State) error { id = onlyID(t, api, r.path); return nil },
					},
					{
						PreConfig:   func() { refuseAs(api, http.MethodGet, object(), "Not readable now") },
						Config:      r.config(api, "First"),
						ExpectError: failedTo("read "+label, "Not readable now"),
					},
					{
						PreConfig:   func() { refuseAs(api, http.MethodPatch, object(), "Not this value") },
						Config:      r.config(api, "Second"),
						ExpectError: failedTo("update "+label, "Not this value"),
					},
					{
						PreConfig:        func() { held("First") },
						Config:           r.config(api, "Second"),
						ConfigPlanChecks: updatesInPlace(r.address),
						Check: func(*terraform.State) error {
							held("Second")
							return boolError(onlyID(t, api, r.path) == id, "the object was replaced, want the first one updated")
						},
					},
					{
						PreConfig:   func() { refuseAs(api, http.MethodDelete, object(), "Still in use") },
						Config:      api.ProviderBlock(),
						ExpectError: failedTo("delete "+label, "Still in use"),
					},
					{
						PreConfig: func() { held("Second") },
						Config:    api.ProviderBlock(),
						Check: func(*terraform.State) error {
							return boolError(len(api.IDs(r.path)) == 0, "the destroy after the refused one left the object")
						},
					},
				},
			})
		})
	}
}

// An object deleted in the console is planned again, and one deleted between Terraform's read and its
// destroy is destroyed already.
func TestAnObjectDeletedOutsideTerraformIsCreatedAgainAndDestroyedOnce(t *testing.T) {
	t.Parallel()
	for _, r := range unversionedResources() {
		t.Run(r.kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			var first string

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: r.config(api, "First")},
					{
						PreConfig: func() {
							first = onlyID(t, api, r.path)
							api.Remove(r.path, first)
						},
						Config: r.config(api, "First"),
						ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
							plancheck.ExpectResourceAction(r.address, plancheck.ResourceActionCreate),
						}},
						Check: func(*terraform.State) error {
							return boolError(onlyID(t, api, r.path) != first, "the deleted object is still the one in state")
						},
					},
					{
						PreConfig: func() {
							id := onlyID(t, api, r.path)
							api.BeforeNext(http.MethodDelete, r.path+"/"+id, func() { api.Remove(r.path, id) })
						},
						Config: api.ProviderBlock(),
					},
				},
			})
		})
	}
}

// A filter that changed in the console is translated to be compared. When the API refuses the
// translation, the refresh fails and says so: taking the filter as unchanged would hide the change, and
// taking it as changed would plan an update that may not be one. The next refresh compares it.
func TestAFilterTheAPICannotTranslateFailsTheRefresh(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		filter := serviceFilter("Amazon EC2")
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: r.config(api, filter)},
				{
					PreConfig: func() {
						api.Update(r.path, r.storedID(t, api), func(obj map[string]any) {
							r.edit(obj, serviceDocumentOf("Amazon S3"))
						})
						refuseAs(api, http.MethodPost, translatePath, "The grammar is being upgraded")
					},
					Config:      r.config(api, filter),
					ExpectError: failedTo("compare", "The grammar is being upgraded"),
				},
				{
					PreConfig: func() {
						if sent := api.Requests(http.MethodPatch, ""); len(sent) != 0 {
							t.Errorf("sent %d updates over a filter that was not compared, want none", len(sent))
						}
					},
					Config:           r.config(api, filter),
					ConfigPlanChecks: updatesInPlace(r.address),
				},
				{Config: r.config(api, filter), PlanOnly: true},
			},
		})
	})
}

// A write refused as stale is retried only once the object read again is known to be unchanged. When
// that read is refused, nothing more is written and the error gives the reason.
func TestAStaleWriteWhoseObjectCannotBeReadAgainIsNotRetried(t *testing.T) {
	t.Parallel()
	reread := []string{"Budget", "Connection", "Cost alert", "Cost report", "Dashboard", "Folder", "Report schedule", "Saved filter", "Workspace"}
	for _, r := range versionedResources() {
		if !slices.Contains(reread, r.kind) {
			continue
		}
		t.Run(r.kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			label := strings.ToLower(r.kind)
			object := func() string { return r.path + "/" + onlyID(t, api, r.path) }
			// staleBefore moves the object's version under the write, then refuses the read that follows.
			staleBefore := func(method string) func() {
				return func() {
					path, id := object(), onlyID(t, api, r.path)
					api.BeforeNext(method, path, func() {
						api.Update(r.path, id, func(map[string]any) {})
						refuseAs(api, http.MethodGet, path, "Not readable now")
					})
				}
			}
			sentOnce := func(method string) func() {
				return func() {
					if sent := len(api.Requests(method, object())); sent != 1 {
						t.Errorf("sent %d %s, want the refused one alone", sent, method)
					}
				}
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{Config: r.config(api, "First")},
					{
						PreConfig:   staleBefore(http.MethodPatch),
						Config:      r.config(api, "Second"),
						ExpectError: failedTo("update "+label, rereadRefused),
					},
					{
						PreConfig:        sentOnce(http.MethodPatch),
						Config:           r.config(api, "Second"),
						ConfigPlanChecks: updatesInPlace(r.address),
					},
					{
						PreConfig:   staleBefore(http.MethodDelete),
						Config:      api.ProviderBlock(),
						ExpectError: failedTo("delete "+label, rereadRefused),
					},
					{PreConfig: sentOnce(http.MethodDelete), Config: api.ProviderBlock()},
				},
			})
		})
	}
}

// The same holds when the object is read again and its filter, changed meanwhile, cannot be compared.
func TestAStaleWriteWhoseFilterCannotBeComparedIsNotRetried(t *testing.T) {
	t.Parallel()
	eachFilteredResource(t, func(t *testing.T, api *fakeapi.Server, r filteredResource) {
		if !slices.Contains([]string{"cost alert", "dashboard", "cost report", "saved filter"}, r.name) {
			t.Skip("its writes are not retried over a new version")
		}
		config := func(name string) string {
			return strings.Replace(r.config(api, serviceFilter("Amazon EC2")), `"Services"`, fmt.Sprintf("%q", name), 1)
		}
		var object string
		resource.UnitTest(t, resource.TestCase{
			ProtoV6ProviderFactories: factories,
			Steps: []resource.TestStep{
				{Config: config("Services")},
				{
					PreConfig: func() {
						id := r.storedID(t, api)
						object = r.path + "/" + id
						api.BeforeNext(http.MethodPatch, object, func() {
							api.Update(r.path, id, func(obj map[string]any) { r.edit(obj, serviceDocumentOf("Amazon S3")) })
							refuseAs(api, http.MethodPost, translatePath, "The grammar is being upgraded")
						})
					},
					Config:      config("Renamed"),
					ExpectError: failedTo("compare", "The grammar is being upgraded"),
				},
				{
					PreConfig: func() {
						if sent := len(api.Requests(http.MethodPatch, object)); sent != 1 {
							t.Errorf("sent %d updates, want the refused one alone", sent)
						}
						if obj, _ := api.Get(r.path, r.storedID(t, api)); obj["name"] != "Services" {
							t.Errorf("name = %v, want it kept", obj["name"])
						}
					},
					Config:           config("Renamed"),
					ConfigPlanChecks: updatesInPlace(r.address),
				},
			},
		})
	})
}
