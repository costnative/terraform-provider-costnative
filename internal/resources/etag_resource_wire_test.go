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
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// versionedResource is one resource the API keeps a row version for, as its wire tests fake it: config
// renders it with the name value, which the API holds in field and an edit made elsewhere changes. Its
// attribute is the same name in snake case.
type versionedResource struct {
	kind    string
	address string
	path    string
	field   string
	fake    func(api *fakeapi.Server)
	config  func(api *fakeapi.Server, value string) string
}

// inWorkspace is a resource of testWorkspace with the attributes given.
func inWorkspace(api *fakeapi.Server, address, attrs string) string {
	kind, name, _ := strings.Cut(address, ".")
	return api.ProviderBlock() + fmt.Sprintf(`
resource %q %q {
  workspace_id = %q
%s}
`, kind, name, testWorkspace, attrs)
}

const (
	versionedFilter    = `[{"field":"ServiceName","operator":"In","values":["Amazon EC2"]}]`
	versionedReport    = "crp_0000000000000000000001"
	versionedDashboard = "dsh_0000000000000000000001"
	versionedChannel   = "app_0000000000000000000001"
)

// versionedResources is every resource that sends If-Match. Those of a workspace come first, each with a
// workspace_id line in its configuration.
func versionedResources() []versionedResource {
	return slices.Concat(versionedInWorkspace(), []versionedResource{
		{"Connection", "costnative_connection.c", connections, "name", connectionFake, func(api *fakeapi.Server, v string) string {
			return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_connection" "c" {
  deletion_protection = false
  provider_key = "aws"
  name         = %q
  credentials  = { role_arn = "arn:aws:iam::123456789012:role/Costnative" }
}
`, v)
		}},
		{"Notification channel", aChannel, channels, "name", channelFake, func(api *fakeapi.Server, v string) string {
			return channelConfig(api, v, slackBlock(slackHook))
		}},
		{"Team", aTeam, teams, "name", func(api *fakeapi.Server) { teamFake(api) }, func(api *fakeapi.Server, v string) string {
			return teamConfig(api, v, "")
		}},
		{"Workspace", aWorkspace, workspaces, "name", workspaceFake, func(api *fakeapi.Server, v string) string {
			return workspaceConfig(api, v, "")
		}},
		{"Dashboard widget", "costnative_dashboard_widget.w", "/v1/dashboards/" + versionedDashboard + "/widgets", "title", widgetFake,
			func(api *fakeapi.Server, v string) string {
				return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_dashboard_widget" "w" {
  dashboard_id = %q
  title        = %q
  text         = { content = "Notes" }
  position     = { x = 0, y = 0, width = 6, height = 4 }
}
`, versionedDashboard, v)
			}},
		{"Report schedule", "costnative_report_schedule.s", "/v1/report-schedules", "name", scheduleFake, func(api *fakeapi.Server, v string) string {
			return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_report_schedule" "s" {
  workspace_id   = %q
  cost_report_id = %q
  name           = %q
  frequency      = "weekly"
  channel_ids    = [%q]
}
`, testWorkspace, versionedReport, v, versionedChannel)
		}},
	})
}

// versionedInWorkspace is the resources whose workspace_id may be left to the provider's workspace.
func versionedInWorkspace() []versionedResource {
	named := func(address, attrs string) func(*fakeapi.Server, string) string {
		return func(api *fakeapi.Server, v string) string {
			return inWorkspace(api, address, fmt.Sprintf("  name = %q\n", v)+attrs)
		}
	}
	const (
		rule      = "costnative_allocation_rule.r"
		alert     = "costnative_cost_alert.a"
		report    = "costnative_cost_report.r"
		dashboard = "costnative_dashboard.d"
		segment   = "costnative_segment.s"
	)
	return []versionedResource{
		{"Allocation rule", rule, "/v1/allocation-rules", "name", allocationRuleFake,
			named(rule, fmt.Sprintf("  filter = %q\n  segment_id = \"seg_0000000000000000000001\"\n", versionedFilter))},
		{"Budget", "costnative_budget.b", "/v1/budgets", "name", fakeBudgets, func(api *fakeapi.Server, v string) string {
			return budgetConfig(api, v, "500", "")
		}},
		{"Business metric", "costnative_business_metric.m", "/v1/business-metrics", "name", businessMetricFake,
			func(api *fakeapi.Server, v string) string { return businessMetricConfig(api, v, "") }},
		{"Cost alert", alert, "/v1/cost-alerts", "name", fakeCostAlerts, func(api *fakeapi.Server, v string) string {
			return costAlertConfig(api, v, 10, "")
		}},
		{"Cost report", report, "/v1/cost-reports", "name", costReportFake, named(report, "")},
		{"Dashboard", dashboard, "/v1/dashboards", "name", dashboardFake, named(dashboard, "")},
		{"Folder", "costnative_folder.f", "/v1/folders", "name", fakeFolders, folderConfig},
		{"Saved filter", "costnative_saved_filter.f", "/v1/saved-filters", "name", savedFilterFake, func(api *fakeapi.Server, v string) string {
			return savedFilterConfig(api, v, "")
		}},
		{"Savings view", "costnative_savings_view.v", "/v1/savings-views", "name", savingsViewFake, func(api *fakeapi.Server, v string) string {
			return savingsViewConfig(api, v, "")
		}},
		{"Segment", segment, "/v1/segments", "product", segmentFake, func(api *fakeapi.Server, v string) string {
			return inWorkspace(api, segment, fmt.Sprintf("  name = \"Payments\"\n  cost_center = \"4711\"\n  product = %q\n", v))
		}},
		{"Virtual tag", "costnative_virtual_tag.t", "/v1/virtual-tags", "description", virtualTagFake, func(api *fakeapi.Server, v string) string {
			return virtualTagConfig(api, fmt.Sprintf("  description = %q", v))
		}},
	}
}

// Every write and deletion sends back, as If-Match, the ETag of Terraform's last read or write.
// A change made elsewhere after that read lands before the write and is refused, not overwritten:
// the error says so and the change survives, and the next plan, reading it, applies over it.
func TestVersionedResourcesRefuseToOverwriteAChangeMadeAfterTheirRead(t *testing.T) {
	t.Parallel()
	for _, r := range versionedResources() {
		t.Run(r.kind, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			r.fake(api)
			only := func() string { return onlyID(t, api, r.path) }
			elsewhere := func(method string) func() {
				return func() {
					id := only()
					api.BeforeNext(method, r.path+"/"+id, func() {
						api.Update(r.path, id, func(obj map[string]any) { obj[r.field] = "Changed elsewhere" })
					})
				}
			}
			var readTag string
			changeKept := func(*terraform.State) error {
				if obj, _ := api.Get(r.path, only()); obj[r.field] != "Changed elsewhere" {
					return fmt.Errorf("%s = %v after the refused write, want the change made elsewhere kept", r.field, obj[r.field])
				}
				return nil
			}
			refused := regexp.MustCompile(r.kind + ` changed outside Terraform`)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: r.config(api, "First"),
						Check: func(*terraform.State) error {
							readTag = api.ETag(r.path, only())
							return nil
						},
					},
					{
						Config: r.config(api, "Second"),
						Check: func(*terraform.State) error {
							write := api.LastRequest(http.MethodPatch, r.path+"/"+only())
							if got := write.Header.Get("If-Match"); got == "" || got != readTag {
								return fmt.Errorf("%s sent If-Match %q, want the ETag of the last read %q", http.MethodPatch, got, readTag)
							}
							return nil
						},
					},
					{
						PreConfig:   elsewhere(http.MethodPatch),
						Config:      r.config(api, "Third"),
						ExpectError: refused,
					},
					{
						Config: r.config(api, "Third"),
						PreConfig: func() {
							if err := changeKept(nil); err != nil {
								t.Error(err)
							}
						},
						Check: func(*terraform.State) error {
							if obj, _ := api.Get(r.path, only()); obj[r.field] != "Third" {
								return fmt.Errorf("%s = %v, want the next apply to set it", r.field, obj[r.field])
							}
							return nil
						},
					},
					{
						PreConfig:   elsewhere(http.MethodDelete),
						Config:      api.ProviderBlock(),
						ExpectError: refused,
					},
					{
						Config: api.ProviderBlock(),
						PreConfig: func() {
							if err := changeKept(nil); err != nil {
								t.Error(err)
							}
						},
						Check: func(*terraform.State) error {
							if ids := api.IDs(r.path); len(ids) != 0 {
								return fmt.Errorf("%s = %v, want the next apply to delete it", r.path, ids)
							}
							return nil
						},
					},
				},
			})
		})
	}
}
