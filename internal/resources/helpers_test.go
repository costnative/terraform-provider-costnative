package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testWorkspace  = "wsp_0000000000000000000001"
	otherWorkspace = "wsp_0000000000000000000002"
)

var factories = map[string]func() (tfprotov6.ProviderServer, error){
	"costnative": func() (tfprotov6.ProviderServer, error) {
		server, err := providerserver.NewProtocol6WithError(provider.New("test")())()
		if err != nil {
			return nil, err
		}
		return taggingServer{server}, nil
	},
}

// trimmed is a text as the API stores it.
func trimmed(value any) any {
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text)
	}
	return value
}

// eightDecimals is a sent amount as the API answers it, at eight decimals, so a test sees the
// provider keep the configured scale rather than drift to the API's.
func eightDecimals(sent any) any {
	text, _ := sent.(string)
	canonical, err := costnative.Decimal(text).Canonical()
	if err != nil {
		return sent
	}
	return string(canonical)
}

// writes is every request that changes something the fake has received, as "METHOD path". Reading a
// filter is a POST only because a filter can be longer than an address may be.
func writes(api *fakeapi.Server) []string {
	var out []string
	for _, r := range api.Requests("", "") {
		if r.Method != http.MethodGet && r.Path != translatePath {
			out = append(out, r.Method+" "+r.Path)
		}
	}
	return out
}

// imported is an object made outside Terraform: its ID in the API, and the configuration that
// describes it, whose resource is at address.
type imported struct {
	address, config, id string
	// last is applied after the check where the object is protected from the destroy that ends a test.
	last string
}

// testImport imports the object by its ID alone and expects that the configuration then plans nothing.
func testImport(t *testing.T, object imported) {
	t.Helper()
	steps := []resource.TestStep{
		{
			ResourceName: object.address, Config: object.config,
			ImportState: true, ImportStateId: object.id, ImportStatePersist: true,
		},
		{
			Config: object.config,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(object.address, plancheck.ResourceActionNoop),
			}},
		},
	}
	if object.last != "" {
		steps = append(steps, resource.TestStep{Config: object.last})
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

// removal is an optional argument whose removal resets the object: the configuration with it and
// without it, and what the API holds afterwards.
type removal struct {
	with, without string
	// reset reports what is wrong with the object once the argument is gone, or nil.
	reset resource.TestCheckFunc
}

// testRemoval applies a configuration with the argument, then without it, and expects the object reset
// and a plan with nothing left to do.
func testRemoval(t *testing.T, r removal) {
	t.Helper()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: r.with},
			{Config: r.without, Check: r.reset},
			{Config: r.without, PlanOnly: true},
		},
	})
}

// testImportRefused expects the import ID refused with the form it should have had.
func testImportRefused(t *testing.T, address, config, id, want string) {
	t.Helper()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{{
			ResourceName: address, Config: config, ImportState: true, ImportStateId: id,
			ExpectError: regexp.MustCompile(prose("Expected " + want)),
		}},
	})
}

// namesNull reports whether body names one of fields as null, which the API refuses for a list that [] empties.
func namesNull(body map[string]any, fields ...string) bool {
	return slices.ContainsFunc(fields, func(field string) bool {
		value, sent := body[field]
		return sent && value == nil
	})
}

// onlyID is the ID of the one object the fake holds in collection.
func onlyID(t *testing.T, api *fakeapi.Server, collection string) string {
	t.Helper()
	ids := api.IDs(collection)
	if len(ids) != 1 {
		t.Fatalf("%s holds %v, want one object", collection, ids)
	}
	return ids[0]
}

// lastUpdate checks the body of the last update of the one object in collection.
func lastUpdate(t *testing.T, api *fakeapi.Server, collection string, want map[string]any) resource.TestCheckFunc {
	t.Helper()
	return func(*terraform.State) error {
		update := api.LastRequest(http.MethodPatch, collection+"/"+onlyID(t, api, collection))
		if !reflect.DeepEqual(update.Body, want) {
			return fmt.Errorf("update sent %s, want only %v", update.Raw, want)
		}
		return nil
	}
}

// updatesInPlace expects the step to change the resource at address without replacing it.
func updatesInPlace(address string) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
	}}
}

// nothingUnknown holds a plan to know every value of the resource at address.
type nothingUnknown string

func (address nothingUnknown) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		if change.Address != string(address) {
			continue
		}
		unknown, err := json.Marshal(change.Change.AfterUnknown)
		if err != nil {
			resp.Error = err
		} else if strings.Contains(string(unknown), "true") {
			resp.Error = fmt.Errorf("%s: known only after apply: %s", string(address), unknown)
		}
		return
	}
	resp.Error = fmt.Errorf("the plan does not hold %s", string(address))
}

// requireEveryAttributeListed fails unless each attribute of model is listed exactly once: in
// edited, in background, or in unread.
func requireEveryAttributeListed[E any](t *testing.T, model any, edited, background map[string]E, unread []string) {
	t.Helper()
	listed := map[string]int{}
	for name := range edited {
		listed[name]++
	}
	for name := range background {
		listed[name]++
	}
	for _, name := range unread {
		listed[name]++
	}
	fields := reflect.TypeOf(model)
	for i := range fields.NumField() {
		name := fields.Field(i).Tag.Get("tfsdk")
		if listed[name] != 1 {
			t.Errorf("attribute %q is listed %d times, want once", name, listed[name])
		}
		delete(listed, name)
	}
	for name := range listed {
		t.Errorf("listed %q is no attribute of %T", name, model)
	}
}

// destroyChangedBefore applies config, holding one object of collection, then destroys it with
// change made to the stored object between Terraform's read and its delete. With refusal set the
// destroy must fail with it after one delete; without, it must apply on its one retry.
func destroyChangedBefore(
	t *testing.T, api *fakeapi.Server, collection, config string, change func(obj map[string]any), refusal *regexp.Regexp,
) {
	t.Helper()
	var id string
	deletes := func() int { return len(api.Requests(http.MethodDelete, collection+"/"+id)) }
	destroy := resource.TestStep{
		PreConfig: func() {
			ids := api.IDs(collection)
			if len(ids) != 1 {
				t.Fatalf("%s holds %v, want one", collection, ids)
			}
			id = ids[0]
			api.BeforeNext(http.MethodDelete, collection+"/"+id, func() { api.Update(collection, id, change) })
		},
		Config:      api.ProviderBlock(),
		ExpectError: refusal,
		Check: func(*terraform.State) error {
			if sent, ids := deletes(), api.IDs(collection); sent != 2 || len(ids) != 0 {
				return fmt.Errorf("sent %d deletes leaving %v, want the refused one and one retry deleting it", sent, ids)
			}
			return nil
		},
	}
	steps := []resource.TestStep{{Config: config}, destroy}
	if refusal != nil {
		steps = append(steps, resource.TestStep{
			PreConfig: func() {
				if sent := deletes(); sent != 1 {
					t.Errorf("sent %d deletes over the change, want the refused one alone", sent)
				}
			},
			Config: api.ProviderBlock(),
		})
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}
