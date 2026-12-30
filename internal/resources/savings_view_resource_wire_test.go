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
	savingsViewPath       = "/v1/savings-views"
	savingsViewConnection = "prv_0000000000000000000007"
	savingsViewAddress    = "costnative_savings_view.v"
)

// savingsViewLists are the filters of a view that name several values.
var savingsViewLists = []string{"sources", "types", "connectionIds", "accountIds", "regions", "efforts"}

// savingsViewFake serves /v1/savings-views as the API does: it trims the name and the owner, answers
// the minimum at eight decimals and every list a filter does not name as null.
func savingsViewFake(api *fakeapi.Server) {
	normalize := func(obj map[string]any) {
		obj["name"], obj["ownerName"] = trimmed(obj["name"]), trimmed(obj["ownerName"])
		obj["minMonthlySaving"] = eightDecimals(obj["minMonthlySaving"])
		for _, list := range savingsViewLists {
			if _, named := obj[list]; !named {
				obj[list] = nil
			}
		}
		obj["withoutOwner"] = obj["withoutOwner"] == true
	}
	api.Collection(savingsViewPath, fakeapi.Collection{
		IDPrefix:  "svw_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			obj := map[string]any{"createdAt": "2026-10-01T09:30:00Z"}
			fakeapi.Merge(obj, body)
			normalize(obj)
			return obj
		},
		Apply: func(obj, body map[string]any) {
			fakeapi.Merge(obj, body)
			normalize(obj)
		},
	})
}

func savingsViewConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_savings_view" "v" {
  workspace_id = %q
  name         = %q
  stage          = "toReview"
%s}
`, testWorkspace, name, extra)
}

// savingsViewFilters sets every filter but an owner, the minimum at a scale the API does not answer.
const savingsViewFilters = `  sources            = ["awsCostOptimizationHub", "azureAdvisor"]
  types              = ["rightsizing"]
  connection_ids     = ["` + savingsViewConnection + `"]
  min_monthly_saving = "100.50"
  account_ids        = ["123456789012", "210987654321"]
  regions            = ["eu-central-1"]
  found_within_days  = 30
  efforts            = ["low", "medium"]
`

func TestSavingsViewLifecycle(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: savingsViewConfig(api, "Idle VMs", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(savingsViewAddress, "workspace_id", testWorkspace),
					resource.TestCheckResourceAttr(savingsViewAddress, "without_owner", "false"),
					resource.TestCheckResourceAttr(savingsViewAddress, "created_at", "2026-10-01T09:30:00Z"),
					resource.TestMatchResourceAttr(savingsViewAddress, "id", regexp.MustCompile(`^svw_.{22}$`)),
					func(*terraform.State) error {
						want := map[string]any{"workspaceId": testWorkspace, "name": "Idle VMs", "stage": "toReview", "withoutOwner": false}
						if create := api.LastRequest(http.MethodPost, savingsViewPath); fmt.Sprint(create.Body) != fmt.Sprint(want) {
							return fmt.Errorf("create body = %s, want %v", create.Raw, want)
						}
						return nil
					},
				),
			},
			{
				Config: savingsViewConfig(api, "Idle VMs", savingsViewFilters),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(savingsViewAddress, plancheck.ResourceActionUpdate),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(savingsViewAddress, "min_monthly_saving", "100.50"),
					resource.TestCheckResourceAttr(savingsViewAddress, "account_ids.#", "2"),
					resource.TestCheckTypeSetElemAttr(savingsViewAddress, "sources.*", "azureAdvisor"),
					storedField(t, api, savingsViewPath, "sources", []any{"awsCostOptimizationHub", "azureAdvisor"}),
					storedField(t, api, savingsViewPath, "types", []any{"rightsizing"}),
					storedField(t, api, savingsViewPath, "connectionIds", []any{savingsViewConnection}),
					storedField(t, api, savingsViewPath, "regions", []any{"eu-central-1"}),
					storedField(t, api, savingsViewPath, "foundWithinDays", 30),
					storedField(t, api, savingsViewPath, "efforts", []any{"low", "medium"}),
				),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs(savingsViewPath); len(ids) != 0 {
				return fmt.Errorf("savings views left after destroy: %v", ids)
			}
			return nil
		},
	})
}

func TestSavingsViewWithoutItsFiltersListsEverything(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	var cleared []resource.TestCheckFunc
	for _, field := range append([]string{"minMonthlySaving", "foundWithinDays"}, savingsViewLists...) {
		cleared = append(cleared, storedField(t, api, savingsViewPath, field, nil))
	}
	testRemoval(t, removal{
		with:    savingsViewConfig(api, "Idle VMs", savingsViewFilters),
		without: savingsViewConfig(api, "Idle VMs", ""),
		reset:   resource.ComposeAggregateTestCheckFunc(cleared...),
	})
}

func TestSavingsViewKeepsOneOwnerFilter(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	step := func(extra string, segment, name, without any) resource.TestStep {
		return resource.TestStep{
			Config: savingsViewConfig(api, "By owner", extra),
			Check: resource.ComposeAggregateTestCheckFunc(
				storedField(t, api, savingsViewPath, "ownerSegmentId", segment),
				storedField(t, api, savingsViewPath, "ownerName", name),
				storedField(t, api, savingsViewPath, "withoutOwner", without),
			),
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			step("  owner_segment_id = \"seg_1\"\n", "seg_1", nil, false),
			step("  owner_name = \" Dana \"\n", nil, "Dana", false),
			step("  without_owner = true\n", nil, nil, true),
			step("  owner_segment_id = \"seg_2\"\n  without_owner = false\n", "seg_2", nil, false),
			step("", nil, nil, false),
		},
	})
}

func TestSavingsViewIsImportedByItsIDAlone(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	const id = "svw_0000000000000000000099"
	api.PutIn(savingsViewPath, testWorkspace, id, map[string]any{
		"name": "Idle", "stage": "toReview", "sources": []any{"awsCostOptimizationHub"}, "types": []any{"rightsizing"},
		"connectionIds": []any{savingsViewConnection}, "regions": nil, "efforts": nil,
		"minMonthlySaving": "100.50000000", "accountIds": []any{"123456789012"}, "withoutOwner": false,
		"createdAt": "2026-10-01T09:30:00Z",
	})
	testImport(t, imported{address: savingsViewAddress, id: id, config: savingsViewConfig(api, "Idle", `
  sources            = ["awsCostOptimizationHub"]
  types              = ["rightsizing"]
  connection_ids     = ["`+savingsViewConnection+`"]
  min_monthly_saving = "100.5"
  account_ids        = ["123456789012"]
`)})
}

// The API trims a name, so a configured one padded as a heredoc pads it plans nothing after its apply.
// A name changed in Costnative differs by more and is planned back.
func TestSavingsViewPaddedNameKeepsTheConfiguredSpelling(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savingsViewConfig(api, " Idle VMs ", "")},
			{
				Config: savingsViewConfig(api, "Idle VMs, EU\n", ""),
				Check:  storedField(t, api, savingsViewPath, "name", "Idle VMs, EU"),
			},
			{Config: savingsViewConfig(api, "Idle VMs, EU\n", ""), PlanOnly: true},
			{
				PreConfig: func() {
					api.Update(savingsViewPath, onlyID(t, api, savingsViewPath), func(obj map[string]any) { obj["name"] = "Idle VMs, US" })
				},
				RefreshState:       true,
				Check:              resource.TestCheckResourceAttr(savingsViewAddress, "name", "Idle VMs, US"),
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// An update or a deletion sends back, as If-Match, the ETag of the read the plan was made from, so a
// change made in the product after it is refused rather than overwritten.
func TestSavingsViewStopsOnAnOutsideChange(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	elsewhere := func(method string) func() {
		return func() {
			id := onlyID(t, api, savingsViewPath)
			api.BeforeNext(method, savingsViewPath+"/"+id, func() {
				api.Update(savingsViewPath, id, func(obj map[string]any) { obj["name"] = "Renamed in Costnative" })
			})
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savingsViewConfig(api, "Idle", "")},
			{
				PreConfig:   elsewhere(http.MethodPatch),
				Config:      savingsViewConfig(api, "Idle renamed", ""),
				ExpectError: regexp.MustCompile(`Savings view changed outside Terraform`),
			},
			{
				PreConfig:   elsewhere(http.MethodDelete),
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Savings view changed outside Terraform(.|\n)*deleting`),
			},
			{Config: api.ProviderBlock()},
		},
	})
}

func TestSavingsViewDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: savingsViewConfig(api, "Idle", "")},
			{
				PreConfig: func() { api.Remove(savingsViewPath, onlyID(t, api, savingsViewPath)) },
				Config:    savingsViewConfig(api, "Idle", ""),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction(savingsViewAddress, plancheck.ResourceActionCreate),
				}},
			},
		},
	})
}

func TestSavingsViewAPIErrorsSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	savingsViewFake(api)
	fail := func(method, detail string) func() {
		return func() {
			path := savingsViewPath
			if method != http.MethodPost {
				path += "/" + onlyID(t, api, savingsViewPath)
			}
			api.FailNext(method, path, fakeapi.Problem(http.StatusBadRequest, "validation_failed", detail))
		}
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				PreConfig:   fail(http.MethodPost, "The workspace is archived"),
				Config:      savingsViewConfig(api, "Idle", ""),
				ExpectError: regexp.MustCompile(`Failed to create savings view(.|\n)*The\s+workspace\s+is\s+archived`),
			},
			{Config: savingsViewConfig(api, "Idle", "")},
			{
				PreConfig:   fail(http.MethodPatch, "The connection was not found"),
				Config:      savingsViewConfig(api, "Idle renamed", ""),
				ExpectError: regexp.MustCompile(`Failed to update savings view(.|\n)*The\s+connection\s+was\s+not\s+found`),
			},
			{
				PreConfig:   fail(http.MethodGet, "The token cannot read it"),
				Config:      savingsViewConfig(api, "Idle", ""),
				ExpectError: regexp.MustCompile(`Failed to read savings view(.|\n)*The\s+token\s+cannot\s+read\s+it`),
			},
		},
	})
}

// quotedNumbers is n distinct quoted values for a set: "1", "2" and so on.
func quotedNumbers(n int) string {
	values := make([]string, n)
	for i := range values {
		values[i] = fmt.Sprintf("%q", fmt.Sprint(i+1))
	}
	return strings.Join(values, ", ")
}

func TestSavingsViewRefusesAtPlanWhatTheAPIRefuses(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	with := func(extra string) string { return savingsViewConfig(api, "Idle", "  "+extra+"\n") }
	refusedAtPlan(t, api, map[string]refusedConfig{
		"a connection without its prefix": {with(`connection_ids = ["wsp_0000000000000000000001"]`), "Invalid token format"},
		"a segment without its prefix":    {with(`owner_segment_id = "wsp_0000000000000000000001"`), "Invalid token format"},
		"a minimum that is no amount":     {with(`min_monthly_saving = "100 EUR"`), "Invalid amount"},
		"a minimum with nine decimals":    {with(`min_monthly_saving = "0.123456789"`), "Invalid amount"},
		"an empty name":                   {savingsViewConfig(api, "", ""), "must be 1 to 200 characters"},
		"a name over 200 characters":      {savingsViewConfig(api, strings.Repeat("x", 201), ""), "must be 1 to 200 characters"},
		"no accounts":                     {with(`account_ids = []`), "at least 1 elements"},
		"a 51st account":                  {with(`account_ids = [` + quotedNumbers(51) + `]`), "at most 50 elements"},
		"an empty region":                 {with(`regions = [""]`), "must be 1 to 256 characters"},
		"two regions differing in case":   {with(`regions = ["eu-central-1", "EU-Central-1"]`), "Duplicate value"},
		"no days":                         {with(`found_within_days = 0`), "must be between 1 and 365"},
		"366 days":                        {with(`found_within_days = 366`), "must be between 1 and 365"},
		"a segment and a name":            {with("owner_segment_id = \"seg_1\"\n  owner_name = \"Dana\""), "cannot be specified"},
		"a segment and nobody":            {with("owner_segment_id = \"seg_1\"\n  without_owner = true"), "cannot be specified"},
		"a name and nobody":               {with("owner_name = \"Dana\"\n  without_owner = true"), "cannot be specified"},
		"no sources":                      {with(`sources = []`), "at least 1 elements"},
		"an unknown effort":               {with(`efforts = ["Low"]`), "value must be one of"},
		"an unknown type":                 {with(`types = ["Idle"]`), "value must be one of"},
		"an unknown source":               {with(`sources = ["AwsCostOptimizationHub"]`), "value must be one of"},
	})
}
