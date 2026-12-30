package datasources_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// prose matches sentence however Terraform wraps it.
func prose(sentence string) string {
	return strings.Join(strings.Fields(regexp.QuoteMeta(sentence)), `\s+`)
}

// Every API call a data source makes names the capability a 403 says the token lacks, and where to
// create a token that carries it, as the resources do.
func TestDataSourcesNameTheCapabilityTheTokenLacks(t *testing.T) {
	t.Parallel()
	workspaceScoped := fmt.Sprintf("workspace_id = %q", testWorkspace)
	for name, tc := range map[string]struct {
		provider   string
		config     string
		path       string
		capability costnative.APITokenCapability
		summary    string
	}{
		"anomalies": {"", `data "costnative_anomalies" "a" {}`, "/v1/anomalies", costnative.APITokenCapabilityViewAnomalies, "Failed to list anomalies"},
		"provider_trust_identity": {"", `data "costnative_provider_trust_identity" "aws" { provider_key = "aws" }`, "/v1/providers/aws/trust-identity",
			costnative.APITokenCapabilityManageConnections, "Failed to read the trust identity"},
		"costs": {workspaceScoped, `data "costnative_costs" "c" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}`, "/v1/costs", costnative.APITokenCapabilityViewCosts, "Failed to query cost data"},
		"cost_summary": {"", `data "costnative_cost_summary" "s" {
  start_date = "2026-09-01"
  end_date   = "2026-09-30"
}`, "/v1/costs/summary", costnative.APITokenCapabilityViewCosts, "Failed to get cost summary"},
		"plan": {"", `data "costnative_plan" "e" {}`, "/v1/plan", costnative.APITokenCapabilityViewOrganization, "Failed to read plan"},
		"connection by id": {"", fmt.Sprintf(`data "costnative_connection" "p" { id = %q }`, awsConnection), "/v1/connections/" + awsConnection,
			costnative.APITokenCapabilityViewConnections, "Failed to read connection"},
		"connection by name": {"", `data "costnative_connection" "p" { name = "AWS prod" }`, "/v1/connections",
			costnative.APITokenCapabilityViewConnections, "Failed to list connections"},
		"connections": {"", `data "costnative_connections" "all" {}`, "/v1/connections", costnative.APITokenCapabilityViewConnections, "Failed to list connections"},
		"user":        {"", `data "costnative_user" "u" { email = "lena@example.com" }`, "/v1/users", costnative.APITokenCapabilityViewUsers, "Failed to list users"},
		"workspace by id": {"", fmt.Sprintf(`data "costnative_workspace" "w" { id = %q }`, testWorkspace), "/v1/workspaces/" + testWorkspace,
			costnative.APITokenCapabilityViewWorkspace, "Failed to read workspace"},
		"workspace by name": {"", `data "costnative_workspace" "w" { name = "Finance" }`, "/v1/workspaces",
			costnative.APITokenCapabilityViewWorkspace, "Failed to list workspaces"},
		"workspaces": {"", `data "costnative_workspaces" "all" {}`, "/v1/workspaces", costnative.APITokenCapabilityViewWorkspace, "Failed to list workspaces"},
		"folder by name": {workspaceScoped, `data "costnative_folder" "f" { name = "Platform" }`, "/v1/folders",
			costnative.APITokenCapabilityViewCostReports, "Failed to list folders"},
		"cost report by name": {workspaceScoped, `data "costnative_cost_report" "r" { name = "Platform" }`, "/v1/cost-reports",
			costnative.APITokenCapabilityViewCostReports, "Failed to list cost reports"},
		"dashboard by name": {workspaceScoped, `data "costnative_dashboard" "d" { name = "Platform" }`, "/v1/dashboards",
			costnative.APITokenCapabilityViewDashboards, "Failed to list dashboards"},
		"saved filter by name": {workspaceScoped, `data "costnative_saved_filter" "s" { name = "Platform" }`, "/v1/saved-filters",
			costnative.APITokenCapabilityViewCostReports, "Failed to list saved filters"},
		"segment by name": {workspaceScoped, `data "costnative_segment" "s" { name = "Platform" }`, "/v1/segments",
			costnative.APITokenCapabilityViewCostAllocation, "Failed to list segments"},
		"budget by name": {workspaceScoped, `data "costnative_budget" "b" { name = "Platform" }`, "/v1/budgets",
			costnative.APITokenCapabilityViewBudgets, "Failed to list budgets"},
		"budget by id": {workspaceScoped, `data "costnative_budget" "b" { id = "bud_1" }`, "/v1/budgets/bud_1",
			costnative.APITokenCapabilityViewBudgets, "Failed to read budget"},
		"business metric by name": {workspaceScoped, `data "costnative_business_metric" "m" { name = "Platform" }`, "/v1/business-metrics",
			costnative.APITokenCapabilityViewCostReports, "Failed to list business metrics"},
		"business metric by id": {workspaceScoped, `data "costnative_business_metric" "m" { id = "bmt_1" }`, "/v1/business-metrics/bmt_1",
			costnative.APITokenCapabilityViewCostReports, "Failed to read business metric"},
		"cost adjustment by name": {"", `data "costnative_cost_adjustment" "a" { name = "Reseller" }`, "/v1/cost-adjustments",
			costnative.APITokenCapabilityViewConnections, "Failed to list cost adjustments"},
		"cost adjustment by id": {"", `data "costnative_cost_adjustment" "a" { id = "cad_1" }`, "/v1/cost-adjustments/cad_1",
			costnative.APITokenCapabilityViewConnections, "Failed to read cost adjustment"},
		"notification channel by name": {"", `data "costnative_notification_channel" "c" { name = "Ops" }`, "/v1/notification-channels",
			costnative.APITokenCapabilityViewUsers, "Failed to list notification channels"},
		"team by name": {"", `data "costnative_team" "t" { name = "Platform" }`, "/v1/teams", costnative.APITokenCapabilityViewUsers, "Failed to list teams"},
		"team by id":   {"", `data "costnative_team" "t" { id = "team_1" }`, "/v1/teams/team_1", costnative.APITokenCapabilityViewUsers, "Failed to read team"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			api.Handle("GET "+tc.path, func(fakeapi.Request) fakeapi.Response { return fakeapi.MissingCapability(tc.capability) })

			providerBlock := api.ProviderBlock()
			if tc.provider != "" {
				providerBlock = api.ProviderBlock(tc.provider)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: providerBlock + tc.config + "\n",
					ExpectError: regexp.MustCompile(`(?s)` + prose(tc.summary) + `.*` +
						prose("The API token lacks `"+string(tc.capability)+"`; create a token that carries it in Settings, API tokens.")),
				}},
			})
		})
	}
}
