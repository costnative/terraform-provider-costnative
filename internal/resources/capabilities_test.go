package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/costnative/terraform-provider-costnative/internal/resources"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

// resourceOperations is every Public API operation each action of a resource sends through the client,
// the reads of a retried write included, and last the calls only some configurations send, such as a CQL
// filter's translation. An import's calls are listed under read: it reads with what Read needs.
var resourceOperations = map[string]struct {
	new                                       func() fwresource.Resource
	create, read, update, delete, conditional []string
}{
	"costnative_lookup_table": {resources.NewLookupTableResource,
		[]string{"POST /v1/lookup-tables"},
		[]string{"GET /v1/lookup-tables/{lookupTableId}"},
		[]string{"PATCH /v1/lookup-tables/{lookupTableId}"},
		[]string{"DELETE /v1/lookup-tables/{lookupTableId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_allocation_rule": {resources.NewAllocationRuleResource,
		[]string{"POST /v1/allocation-rules"},
		[]string{"GET /v1/allocation-rules/{allocationRuleId}"},
		[]string{"PATCH /v1/allocation-rules/{allocationRuleId}"},
		[]string{"DELETE /v1/allocation-rules/{allocationRuleId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_budget": {resources.NewBudgetResource,
		[]string{"POST /v1/budgets"},
		[]string{"GET /v1/budgets/{budgetId}"},
		[]string{"PATCH /v1/budgets/{budgetId}", "GET /v1/budgets/{budgetId}"},
		[]string{"DELETE /v1/budgets/{budgetId}", "GET /v1/budgets/{budgetId}"},
		nil},
	"costnative_business_metric": {resources.NewBusinessMetricResource,
		[]string{"POST /v1/business-metrics"},
		[]string{"GET /v1/business-metrics/{businessMetricId}"},
		[]string{"PATCH /v1/business-metrics/{businessMetricId}"},
		[]string{"DELETE /v1/business-metrics/{businessMetricId}"},
		nil},
	"costnative_business_metric_source": {resources.NewBusinessMetricSourceResource,
		[]string{"PUT /v1/business-metrics/{businessMetricId}/source", "GET /v1/business-metrics/{businessMetricId}"},
		[]string{"GET /v1/business-metrics/{businessMetricId}"},
		[]string{"PUT /v1/business-metrics/{businessMetricId}/source"},
		[]string{"DELETE /v1/business-metrics/{businessMetricId}/source"},
		nil},
	"costnative_calculation": {resources.NewCalculationResource,
		[]string{"POST /v1/calculations"},
		[]string{"GET /v1/calculations/{calculationId}"},
		[]string{"PATCH /v1/calculations/{calculationId}"},
		[]string{"DELETE /v1/calculations/{calculationId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_connection": {resources.NewConnectionResource,
		[]string{"POST /v1/connections"},
		[]string{"GET /v1/connections/{connectionId}"},
		[]string{"PATCH /v1/connections/{connectionId}", "GET /v1/connections/{connectionId}"},
		[]string{"DELETE /v1/connections/{connectionId}", "GET /v1/connections/{connectionId}"},
		nil},
	"costnative_cost_adjustment": {resources.NewCostAdjustmentResource,
		[]string{"POST /v1/cost-adjustments"},
		[]string{"GET /v1/cost-adjustments/{costAdjustmentId}"},
		[]string{"PATCH /v1/cost-adjustments/{costAdjustmentId}"},
		[]string{"DELETE /v1/cost-adjustments/{costAdjustmentId}"},
		nil},
	"costnative_cost_alert": {resources.NewCostAlertResource,
		[]string{"POST /v1/cost-alerts"},
		[]string{"GET /v1/cost-alerts/{costAlertId}"},
		[]string{"PATCH /v1/cost-alerts/{costAlertId}", "GET /v1/cost-alerts/{costAlertId}"},
		[]string{"DELETE /v1/cost-alerts/{costAlertId}", "GET /v1/cost-alerts/{costAlertId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_cost_alert_access": {resources.NewCostAlertAccessResource,
		[]string{"PUT /v1/cost-alerts/{costAlertId}/access"},
		[]string{"GET /v1/cost-alerts/{costAlertId}/access"},
		[]string{"PUT /v1/cost-alerts/{costAlertId}/access"},
		[]string{"PUT /v1/cost-alerts/{costAlertId}/access"},
		nil},
	"costnative_cost_report": {resources.NewCostReportResource,
		[]string{"POST /v1/cost-reports"},
		[]string{"GET /v1/cost-reports/{costReportId}"},
		[]string{"PATCH /v1/cost-reports/{costReportId}", "GET /v1/cost-reports/{costReportId}", "GET /v1/business-metrics/{businessMetricId}"},
		[]string{"DELETE /v1/cost-reports/{costReportId}", "GET /v1/cost-reports/{costReportId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_cost_report_access": {resources.NewCostReportAccessResource,
		[]string{"PUT /v1/cost-reports/{costReportId}/access"},
		[]string{"GET /v1/cost-reports/{costReportId}/access"},
		[]string{"PUT /v1/cost-reports/{costReportId}/access"},
		[]string{"PUT /v1/cost-reports/{costReportId}/access"},
		nil},
	"costnative_dashboard": {resources.NewDashboardResource,
		[]string{"POST /v1/dashboards"},
		[]string{"GET /v1/dashboards/{dashboardId}"},
		[]string{"PATCH /v1/dashboards/{dashboardId}", "GET /v1/dashboards/{dashboardId}"},
		[]string{"DELETE /v1/dashboards/{dashboardId}", "GET /v1/dashboards/{dashboardId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_dashboard_access": {resources.NewDashboardAccessResource,
		[]string{"PUT /v1/dashboards/{dashboardId}/access"},
		[]string{"GET /v1/dashboards/{dashboardId}/access"},
		[]string{"PUT /v1/dashboards/{dashboardId}/access"},
		[]string{"PUT /v1/dashboards/{dashboardId}/access"},
		nil},
	"costnative_dashboard_widget": {resources.NewDashboardWidgetResource,
		[]string{"POST /v1/dashboards/{dashboardId}/widgets"},
		[]string{"GET /v1/dashboards/{dashboardId}/widgets/{widgetId}"},
		[]string{"PATCH /v1/dashboards/{dashboardId}/widgets/{widgetId}"},
		[]string{"DELETE /v1/dashboards/{dashboardId}/widgets/{widgetId}"},
		nil},
	"costnative_folder": {resources.NewFolderResource,
		[]string{"POST /v1/folders"},
		[]string{"GET /v1/folders/{folderId}"},
		[]string{"PATCH /v1/folders/{folderId}", "GET /v1/folders/{folderId}"},
		[]string{"DELETE /v1/folders/{folderId}", "GET /v1/folders/{folderId}"},
		nil},
	"costnative_folder_access": {resources.NewFolderAccessResource,
		[]string{"PUT /v1/folders/{folderId}/access"},
		[]string{"GET /v1/folders/{folderId}/access"},
		[]string{"PUT /v1/folders/{folderId}/access"},
		[]string{"PUT /v1/folders/{folderId}/access"},
		nil},
	"costnative_notification_channel": {resources.NewNotificationChannelResource,
		[]string{"POST /v1/notification-channels"},
		[]string{"GET /v1/notification-channels/{notificationChannelId}"},
		[]string{"PATCH /v1/notification-channels/{notificationChannelId}"},
		[]string{"DELETE /v1/notification-channels/{notificationChannelId}"},
		nil},
	"costnative_provider_trust_identity": {resources.NewProviderTrustIdentityResource,
		[]string{"PUT /v1/providers/{provider}/trust-identity"},
		[]string{"GET /v1/providers/{provider}/trust-identity"},
		nil,
		nil,
		nil},
	"costnative_report_schedule": {resources.NewReportScheduleResource,
		[]string{"POST /v1/report-schedules"},
		[]string{"GET /v1/report-schedules/{reportScheduleId}"},
		[]string{"PATCH /v1/report-schedules/{reportScheduleId}", "GET /v1/report-schedules/{reportScheduleId}"},
		[]string{"DELETE /v1/report-schedules/{reportScheduleId}", "GET /v1/report-schedules/{reportScheduleId}"},
		nil},
	"costnative_saved_filter": {resources.NewSavedFilterResource,
		[]string{"POST /v1/saved-filters"},
		[]string{"GET /v1/saved-filters/{savedFilterId}"},
		[]string{"PATCH /v1/saved-filters/{savedFilterId}", "GET /v1/saved-filters/{savedFilterId}"},
		[]string{"DELETE /v1/saved-filters/{savedFilterId}", "GET /v1/saved-filters/{savedFilterId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_savings_decline_rule": {resources.NewSavingsDeclineRuleResource,
		[]string{"POST /v1/savings-decline-rules"},
		[]string{"GET /v1/savings-decline-rules/{savingsDeclineRuleId}"},
		nil,
		[]string{"DELETE /v1/savings-decline-rules/{savingsDeclineRuleId}"},
		nil},
	"costnative_savings_view": {resources.NewSavingsViewResource,
		[]string{"POST /v1/savings-views"},
		[]string{"GET /v1/savings-views/{savingsViewId}"},
		[]string{"PATCH /v1/savings-views/{savingsViewId}"},
		[]string{"DELETE /v1/savings-views/{savingsViewId}"},
		nil},
	"costnative_segment": {resources.NewSegmentResource,
		[]string{"POST /v1/segments"},
		[]string{"GET /v1/segments/{segmentId}"},
		[]string{"PATCH /v1/segments/{segmentId}"},
		[]string{"DELETE /v1/segments/{segmentId}"},
		nil},
	"costnative_shared_segment": {resources.NewSharedSegmentResource,
		[]string{"POST /v1/segments"},
		[]string{"GET /v1/segments/{segmentId}"},
		[]string{"PATCH /v1/segments/{segmentId}"},
		[]string{"DELETE /v1/segments/{segmentId}"},
		nil},
	"costnative_tag_policy": {resources.NewTagPolicyResource,
		[]string{"PUT /v1/workspaces/{workspaceId}/tag-policy"},
		[]string{"GET /v1/workspaces/{workspaceId}/tag-policy"},
		[]string{"PUT /v1/workspaces/{workspaceId}/tag-policy"},
		[]string{"PUT /v1/workspaces/{workspaceId}/tag-policy"},
		nil},
	"costnative_tag_key": {resources.NewTagKeyResource,
		[]string{"GET /v1/tag-keys", "PATCH /v1/tag-keys/{tagKeyId}"},
		[]string{"GET /v1/tag-keys/{tagKeyId}"},
		[]string{"PATCH /v1/tag-keys/{tagKeyId}"},
		[]string{"PATCH /v1/tag-keys/{tagKeyId}"},
		nil},
	"costnative_team": {resources.NewTeamResource,
		[]string{"POST /v1/teams"},
		[]string{"GET /v1/teams/{teamId}"},
		[]string{"PATCH /v1/teams/{teamId}"},
		[]string{"DELETE /v1/teams/{teamId}"},
		nil},
	"costnative_team_member": {resources.NewTeamMemberResource,
		[]string{"PUT /v1/teams/{teamId}/members/{userId}"},
		[]string{"GET /v1/teams/{teamId}/members/{userId}"},
		[]string{"PATCH /v1/teams/{teamId}/members/{userId}"},
		[]string{"DELETE /v1/teams/{teamId}/members/{userId}"},
		nil},
	"costnative_team_workspace_access": {resources.NewTeamWorkspaceAccessResource,
		[]string{"PUT /v1/teams/{teamId}/workspaces/{workspaceId}"},
		[]string{"GET /v1/teams/{teamId}/workspaces/{workspaceId}", "GET /v1/workspaces/{workspaceId}", "GET /v1/teams/{teamId}"},
		[]string{"PATCH /v1/teams/{teamId}/workspaces/{workspaceId}"},
		[]string{"DELETE /v1/teams/{teamId}/workspaces/{workspaceId}"},
		nil},
	"costnative_virtual_tag": {resources.NewVirtualTagResource,
		[]string{"POST /v1/virtual-tags"},
		[]string{"GET /v1/virtual-tags/{virtualTagId}"},
		[]string{"PATCH /v1/virtual-tags/{virtualTagId}"},
		[]string{"DELETE /v1/virtual-tags/{virtualTagId}"},
		[]string{"POST /v1/cost-filters/translate"}},
	"costnative_workspace": {resources.NewWorkspaceResource,
		[]string{"POST /v1/workspaces"},
		[]string{"GET /v1/workspaces/{workspaceId}"},
		[]string{"PATCH /v1/workspaces/{workspaceId}", "GET /v1/workspaces/{workspaceId}"},
		[]string{"DELETE /v1/workspaces/{workspaceId}", "GET /v1/workspaces/{workspaceId}"},
		nil},
	"costnative_workspace_defaults": {resources.NewWorkspaceDefaultsResource,
		[]string{"PATCH /v1/workspaces/{workspaceId}"},
		[]string{"GET /v1/workspaces/{workspaceId}"},
		[]string{"PATCH /v1/workspaces/{workspaceId}", "GET /v1/workspaces/{workspaceId}"},
		[]string{"PATCH /v1/workspaces/{workspaceId}", "GET /v1/workspaces/{workspaceId}"},
		nil},
	"costnative_workspace_connection": {resources.NewWorkspaceConnectionResource,
		[]string{"POST /v1/workspace-connections"},
		[]string{"GET /v1/workspace-connections/{workspaceConnectionId}"},
		[]string{"PATCH /v1/workspace-connections/{workspaceConnectionId}"},
		[]string{"DELETE /v1/workspace-connections/{workspaceConnectionId}"},
		nil},
}

// neverSent is, per resource and operation, each capability the operation needs only for a part of its
// request the resource leaves to another one, and what for. The operation's description must say so after
// the capability's name.
var neverSent = map[string]map[string]map[string]string{
	"costnative_workspace": {"PATCH /v1/workspaces/{workspaceId}": workspaceDefaultCapabilities},
}

// workspaceDefaultCapabilities is what changing a workspace's defaults needs beyond updateWorkspace.
var workspaceDefaultCapabilities = map[string]string{
	"updateDashboard": "too to change its default dashboard", "updateSavedFilter": "too to change the saved filter",
}

// readFilters is, per resource, what reading it back needs beyond what its read operations
// declare: a capability the API answers a token without by an empty list or a 404 rather than a 403,
// so the resource could not tell its object from one removed. A read operation's description must state
// each in the words given here.
var readFilters = map[string]map[string]string{
	"costnative_tag_key": {"manageTagKeys": "404 to a token without manageTagKeys"},
}

// partOfRequest is, per resource and operation, each capability the operation needs only for some of
// what its request can carry, which the resource therefore declares as conditional rather than for its
// action, and what for. The operation's description must say so after the capability's name.
var partOfRequest = map[string]map[string]map[string]string{
	"costnative_dashboard": {
		"POST /v1/dashboards": {"updateDashboard": "to attach a saved filter"},
	},
	"costnative_dashboard_widget": {
		"POST /v1/dashboards/{dashboardId}/widgets": {
			"viewBudgets": "too for a budget widget", "viewSavingsFindings": "too for a savings view widget"},
		"PATCH /v1/dashboards/{dashboardId}/widgets/{widgetId}": {"viewBudgets": "too to turn a budget widget into a table"},
	},
	"costnative_folder": {
		"POST /v1/folders": {"updateFolder": "to attach a saved filter"},
	},
	"costnative_business_metric_source": {
		"PUT /v1/business-metrics/{businessMetricId}/source": {"viewCosts": "too where it is the workspace's AI usage"},
	},
	"costnative_report_schedule": {
		"POST /v1/report-schedules":                     {"viewSavingsFindings": "too for a savings block"},
		"PATCH /v1/report-schedules/{reportScheduleId}": {"viewSavingsFindings": "too for a savings block"},
	},
	"costnative_workspace_defaults": {"PATCH /v1/workspaces/{workspaceId}": workspaceDefaultCapabilities},
	"costnative_team_workspace_access": {
		"PUT /v1/teams/{teamId}/workspaces/{workspaceId}": {
			"viewDashboards": "too to change or clear its default dashboard", "viewCostReports": "too to change or clear its report defaults"},
		"PATCH /v1/teams/{teamId}/workspaces/{workspaceId}": {
			"viewDashboards": "too to change its default dashboard", "viewCostReports": "too to change its report defaults"},
	},
	"costnative_workspace_connection": {
		"POST /v1/workspace-connections": {"removeWorkspaceConnection": "to add the connection switched off"},
	},
}

type declaredOperation struct {
	Capabilities []string `json:"x-token-capability"`
	Scope        string   `json:"x-token-scope"`
	Description  string   `json:"description"`
}

// organizationCondition matches the sentence a workspace operation's description ends with when
// its last capability is needed on the organization for part of a change.
var organizationCondition = regexp.MustCompile("It also needs an organization token with `([A-Za-z]+)` [^\n]+\\.$")

// sharedCondition matches the sentence a workspace operation's description ends with when its last
// capability is needed only while a live share link shows what a request changes.
var sharedCondition = regexp.MustCompile("It also needs `([A-Za-z]+)` to change what a live share link shows\\.$")

// whileShared is the capability an operation needs only for an object a live share link shows, or
// empty when it has none. A plan cannot see a link, so no resource states the need: naming it would
// warn every token without viewCosts about each change of a report nobody shares, and the API's
// refusal names the capability when a link is there.
func (o declaredOperation) whileShared() string {
	match := sharedCondition.FindStringSubmatch(o.Description)
	if o.Scope != "workspace" || match == nil || len(o.Capabilities) < 2 || o.Capabilities[len(o.Capabilities)-1] != match[1] {
		return ""
	}
	return match[1]
}

// conditionalOrganization is the capability a workspace operation needs on the organization only
// for part of a change, the last of its x-token-capability, or empty when it has none.
func (o declaredOperation) conditionalOrganization() string {
	match := organizationCondition.FindStringSubmatch(o.Description)
	if o.Scope != "workspace" || match == nil || len(o.Capabilities) == 0 || o.Capabilities[len(o.Capabilities)-1] != match[1] {
		return ""
	}
	return match[1]
}

// contract reads each operation's declared capabilities and scope, and every capability a token can
// carry, from the copy of the Public API contract the embedded SDK carries.
func contract(t *testing.T) (map[string]declaredOperation, map[string]bool) {
	t.Helper()
	operations, grantable, err := readContract()
	if err != nil {
		t.Fatal(err)
	}
	return operations, grantable
}

// readContract is contract for TestMain, which has no *testing.T to fail.
func readContract() (map[string]declaredOperation, map[string]bool, error) {
	raw, err := os.ReadFile("../costnative/testdata/public.v1.json")
	if err != nil {
		return nil, nil, err
	}
	var doc struct {
		Paths      map[string]map[string]declaredOperation `json:"paths"`
		Components struct {
			Schemas struct {
				ApiTokenCapability struct {
					Values []string `json:"x-extensible-enum"`
				} `json:"ApiTokenCapability"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, nil, fmt.Errorf("reading the Public API contract: %w", err)
	}
	operations := map[string]declaredOperation{}
	for path, methods := range doc.Paths {
		for method, operation := range methods {
			operations[strings.ToUpper(method)+" "+path] = operation
		}
	}
	grantable := map[string]bool{}
	for _, id := range doc.Components.Schemas.ApiTokenCapability.Values {
		grantable[id] = true
	}
	return operations, grantable, nil
}

// capabilitySentence is the sentence a resource's description names its token with: an
// organization token when an operation it reads, updates or destroys with is organization-level;
// otherwise a token on the workspace, and an organization token for the organization-level create
// or conditional calls when it has any.
func capabilitySentence(ids, workspace, organizationOnly []string, organization bool) string {
	named := func(ids []string) string {
		quoted := make([]string, len(ids))
		for i, id := range ids {
			quoted[i] = "`" + id + "`"
		}
		if len(quoted) == 1 {
			return quoted[0]
		}
		return strings.Join(quoted[:len(quoted)-1], ", ") + " and " + quoted[len(quoted)-1]
	}
	if organization {
		return fmt.Sprintf("Needs an organization token with %s.", named(ids))
	}
	if len(organizationOnly) == 0 {
		return fmt.Sprintf("Needs a token with %s on the workspace.", named(ids))
	}
	return fmt.Sprintf("Needs a token with %s on the workspace, and an organization token with %s for what the "+
		"organization decides.", named(workspace), named(organizationOnly))
}

var codeSpan = regexp.MustCompile("`([A-Za-z]+)`")

// tokenNeeds is what every resource declares its actions need of the API token.
type tokenNeeds interface {
	TokenNeeds() resources.Needs
}

func TestEveryResourceDeclaresWhatItsOperationsNeed(t *testing.T) {
	t.Parallel()
	operations, grantable := contract(t)

	for name, r := range resourceOperations {
		resource, ok := r.new().(tokenNeeds)
		if !ok {
			t.Errorf("%s declares no TokenNeeds", name)
			continue
		}
		needs := resource.TokenNeeds()

		// organization is whether an operation the resource reads, updates or destroys with, or a
		// conditional call, is organization-level, organizationCreate whether its create is, and
		// workspaceLevel whether one of those others is on the workspace.
		organization, organizationCreate, workspaceLevel := false, false, false
		// conditional is what only part of a request, or a call only some configurations send, needs, and
		// conditionalOrganization the part of it needed on the organization.
		var conditional, conditionalOrganization []string
		add := func(list *[]string, ids ...string) {
			for _, id := range ids {
				if !slices.Contains(*list, id) {
					*list = append(*list, id)
				}
			}
		}
		// declared is the capabilities the contract declares for all of one action's operations, less what
		// only part of a request needs, which goes into conditional.
		declared := func(action string, keys []string) []string {
			var ids []string
			for _, key := range keys {
				operation, ok := operations[key]
				if !ok {
					t.Errorf("%s: %s sends %s, which the contract does not document", name, action, key)
					continue
				}
				switch {
				case operation.Scope == "organization" && action == actionCreate:
					organizationCreate = true
				case operation.Scope == "organization":
					organization = true
				case operation.Scope == "workspace" && action != actionCreate:
					workspaceLevel = true
				}
				partial, shared := operation.conditionalOrganization(), operation.whileShared()
				for _, id := range operation.Capabilities {
					purpose, part := partOfRequest[name][key][id]
					elsewhere, unsent := neverSent[name][key][id]
					switch {
					case unsent:
						if !strings.Contains(operation.Description, "`"+id+"` "+elsewhere) {
							t.Errorf("%s: %s needs %s only %s, which its description does not say", name, key, id, elsewhere)
						}
					case id == shared:
					case id == partial:
						add(&conditional, id)
						add(&conditionalOrganization, id)
					case part:
						if !strings.Contains(operation.Description, "`"+id+"` "+purpose) {
							t.Errorf("%s: %s needs %s only %s, which its description does not say", name, key, id, purpose)
						}
						add(&conditional, id)
					default:
						add(&ids, id)
					}
				}
			}
			return ids
		}
		want := map[string][]string{
			actionCreate: declared(actionCreate, r.create), actionRead: declared(actionRead, r.read),
			actionUpdate: declared(actionUpdate, r.update), actionDelete: declared(actionDelete, r.delete),
		}
		add(&conditional, declared("conditional", r.conditional)...)
		want["conditional"] = conditional
		for filter, stated := range readFilters[name] {
			if !slices.ContainsFunc(r.read, func(key string) bool {
				return strings.Contains(operations[key].Description, stated)
			}) {
				t.Errorf("%s: reads back through a filter on %s, which no read operation's description states", name, filter)
			}
			read := want[actionRead]
			add(&read, filter)
			want[actionRead] = read
		}
		// A resource only its create makes organization-level is wholly so unless a workspace token
		// may take one of its other actions.
		organizationCreate = organizationCreate && !organization
		organization = organization || (organizationCreate && !workspaceLevel)
		organizationCreate = organizationCreate && workspaceLevel

		got := map[string][]string{
			actionCreate: ids(needs.Create), actionRead: ids(needs.Read), actionUpdate: ids(needs.Update), actionDelete: ids(needs.Delete),
			"conditional": ids(conditionalCapabilities(needs.Conditional)),
		}
		for action := range want {
			if !sameSet(got[action], want[action]) {
				t.Errorf("%s: %s needs %v, its operations declare %v", name, action, got[action], want[action])
			}
		}
		if needs.Organization != organization {
			t.Errorf("%s: Organization is %v, the contract's scopes say %v", name, needs.Organization, organization)
		}
		if needs.OrganizationCreate != organizationCreate {
			t.Errorf("%s: OrganizationCreate is %v, the contract's scopes say %v", name, needs.OrganizationCreate, organizationCreate)
		}
		var gotConditionalOrganization []string
		for _, c := range needs.Conditional {
			if c.Organization {
				add(&gotConditionalOrganization, string(c.Capability))
			}
		}
		if !organization && !sameSet(gotConditionalOrganization, conditionalOrganization) {
			t.Errorf("%s: conditional calls need %v on the organization, the contract says %v",
				name, gotConditionalOrganization, conditionalOrganization)
		}

		// The sentence names them in the order the resource declares them.
		var all, workspace, organizationOnly []string
		add(&all, slices.Concat(got[actionCreate], got[actionRead], got[actionUpdate], got[actionDelete], got["conditional"])...)
		if organizationCreate {
			add(&organizationOnly, got[actionCreate]...)
		} else {
			add(&workspace, got[actionCreate]...)
		}
		add(&workspace, slices.Concat(got[actionRead], got[actionUpdate], got[actionDelete])...)
		for _, id := range got["conditional"] {
			if slices.Contains(conditionalOrganization, id) {
				add(&organizationOnly, id)
			} else {
				add(&workspace, id)
			}
		}
		if len(all) == 0 {
			t.Errorf("%s: its operations declare no capability", name)
			continue
		}

		resp := &fwresource.SchemaResponse{}
		r.new().Schema(context.Background(), fwresource.SchemaRequest{}, resp)
		description := resp.Schema.Description
		if want := capabilitySentence(all, workspace, organizationOnly, organization); !strings.Contains(description, want) {
			t.Errorf("%s: description %q does not say %q", name, description, want)
		}
		for _, match := range codeSpan.FindAllStringSubmatch(description, -1) {
			if grantable[match[1]] && !slices.Contains(all, match[1]) {
				t.Errorf("%s: description names %s, which none of its operations needs", name, match[1])
			}
		}
	}
}

// sameSet reports whether two lists hold the same values, each list naming a value once or more.
func sameSet(a, b []string) bool {
	normal := func(list []string) []string { return slices.Compact(slices.Sorted(slices.Values(list))) }
	return slices.Equal(normal(a), normal(b))
}

func conditionalCapabilities(conditional []resources.Conditional) []costnative.APITokenCapability {
	capabilities := make([]costnative.APITokenCapability, len(conditional))
	for i, c := range conditional {
		capabilities[i] = c.Capability
	}
	return capabilities
}

func ids(capabilities []costnative.APITokenCapability) []string {
	var out []string
	for _, c := range capabilities {
		out = append(out, string(c))
	}
	return out
}

func TestEveryRegisteredResourceHasItsOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	p := provider.New("test")()
	for _, newResource := range p.Resources(ctx) {
		resp := &fwresource.MetadataResponse{}
		newResource().Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "costnative"}, resp)
		if _, ok := resourceOperations[resp.TypeName]; !ok {
			t.Errorf("%s lists no operations in resourceOperations, so nothing holds its description to the contract", resp.TypeName)
		}
	}
}

// The update of a workspace connection asserts removeWorkspaceConnection to turn the link off and
// addWorkspaceConnection for any other change, so the description says which, not only that the
// resource needs both.
func TestWorkspaceConnectionDescriptionSaysWhichChangeNeedsWhichCapability(t *testing.T) {
	t.Parallel()
	resp := &fwresource.SchemaResponse{}
	resources.NewWorkspaceConnectionResource().Schema(context.Background(), fwresource.SchemaRequest{}, resp)

	want := "Creating the link and any change but turning it off need `addWorkspaceConnection`; turning it off, " +
		"creating it turned off included, and destroying it need `removeWorkspaceConnection`."
	if !strings.Contains(resp.Schema.Description, want) {
		t.Errorf("description %q does not say %q", resp.Schema.Description, want)
	}
}
