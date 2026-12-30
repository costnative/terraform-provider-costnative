package apidiag_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/apidiag"
	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dsschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestAddErrorNamesTheCapabilityA403Lacks(t *testing.T) {
	for name, refused := range map[string]costnative.FieldError{
		"in params": {Reason: "The API token lacks a capability.", Code: costnative.CodeMissingCapability,
			Params: map[string]string{"capability": "viewUsers"}},
		"in reason, from an older API": {Reason: "viewUsers", Code: costnative.CodeMissingCapability},
	} {
		t.Run(name, func(t *testing.T) {
			var diags diag.Diagnostics
			err := fmt.Errorf("listing: %w", &costnative.CostnativeError{Status: 403, Detail: "API token lacks capability: viewUsers",
				FieldErrors: []costnative.FieldError{refused}})
			apidiag.AddError(&diags, "Failed to list users", err)

			if len(diags) != 1 || diags[0].Summary() != "Failed to list users" {
				t.Fatalf("diagnostics = %v, want one titled Failed to list users", diags)
			}
			want := "The API token lacks `viewUsers`; create a token that carries it in Settings, API tokens. (" + err.Error() + ")"
			if diags[0].Detail() != want {
				t.Errorf("detail = %q, want %q", diags[0].Detail(), want)
			}
		})
	}
}

func TestAddErrorReportsAnyOtherErrorAsIs(t *testing.T) {
	for name, err := range map[string]error{
		"a scope 403":      &costnative.CostnativeError{Status: 403, Detail: "Workspace token cannot access other workspaces"},
		"not an API error": errors.New("network down"),
		"a refused field, outside a bound resource": &costnative.CostnativeError{Status: 400,
			FieldErrors: []costnative.FieldError{{Field: "startDate", Reason: "Too early."}}},
	} {
		var diags diag.Diagnostics
		apidiag.AddError(&diags, "Failed", err)
		if len(diags) != 1 || diags[0].Severity() != diag.SeverityError || diags[0].Summary() != "Failed" ||
			diags[0].Detail() != err.Error() || strings.Contains(diags[0].Detail(), "Settings, API tokens") {
			t.Errorf("%s: diagnostics = %v, want the error alone", name, diags)
		}
	}
}

// boundable is what every resource of the provider implements.
type boundable interface {
	resource.ResourceWithConfigure
	resource.ResourceWithModifyPlan
}

// refused is a resource whose every call to the API fails with err.
type refused struct {
	boundable
	err error
}

func (r refused) Create(_ context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to create", r.err)
}

func (r refused) Read(_ context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to read", r.err)
}

func (r refused) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to update", r.err)
}

func (r refused) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to delete", r.err)
}

func (r refused) ModifyPlan(_ context.Context, _ resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to plan", r.err)
}

func (r refused) ImportState(_ context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to import", r.err)
}

// plain is a resource with one argument of every shape.
type plain struct{ boundable }

func (plain) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_plain"
}

func (plain) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	item := schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
		"model":    schema.StringAttribute{Required: true},
		"position": schema.Int64Attribute{Computed: true},
	}}
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":              schema.StringAttribute{Computed: true},
		"start_date":      schema.StringAttribute{Optional: true},
		"bigquery_table":  schema.StringAttribute{Optional: true},
		"provider_key":    schema.StringAttribute{Optional: true},
		"provider_keys":   schema.SetAttribute{Optional: true, ElementType: types.StringType},
		"items":           schema.ListNestedAttribute{Optional: true, NestedObject: item},
		"members":         schema.SetNestedAttribute{Optional: true, NestedObject: item},
		"lines":           schema.MapNestedAttribute{Optional: true, NestedObject: item},
		"values":          schema.MapAttribute{Optional: true, ElementType: types.StringType},
		"allowed":         schema.MapAttribute{Optional: true, ElementType: types.SetType{ElemType: types.StringType}},
		"names":           schema.ListAttribute{Optional: true, ElementType: types.StringType},
		"query":           schema.StringAttribute{Optional: true},
		"threshold":       schema.SingleNestedAttribute{Optional: true, Attributes: item.Attributes},
		"computed_nested": schema.SingleNestedAttribute{Computed: true, Attributes: item.Attributes},
	}}
}

func apiRefusal(fields ...costnative.FieldError) *costnative.CostnativeError {
	return &costnative.CostnativeError{Status: 400, Code: "validation_failed", Detail: "One or more validation errors occurred",
		FieldErrors: fields, RequestID: "req1"}
}

func create(t *testing.T, r resource.Resource, err error, config tfsdk.Config) diag.Diagnostics {
	t.Helper()
	inner, ok := r.(boundable)
	if !ok {
		t.Fatalf("%T has no Configure or no ModifyPlan", r)
	}
	var resp resource.CreateResponse
	apidiag.Resource(refused{inner, err}).Create(t.Context(), resource.CreateRequest{Config: config}, &resp)
	return resp.Diagnostics
}

func at(d diag.Diagnostic) string {
	if placed, ok := d.(diag.DiagnosticWithPath); ok {
		return placed.Path().String()
	}
	return ""
}

func TestARefusedFieldIsPutOnItsArgument(t *testing.T) {
	const why = "Not taken."
	for field, want := range map[string]struct{ path, name string }{
		"startDate":                {"start_date", "start_date"},
		"StartDate":                {"start_date", "start_date"},
		"bigQueryTable":            {"bigquery_table", "bigquery_table"},
		"provider":                 {"provider_key", "provider_key"},
		"providers":                {"provider_keys", "provider_keys"},
		"providers[1]":             {"provider_keys", "provider_keys"},
		"threshold.model":          {"threshold.model", "threshold.model"},
		"items[1].model":           {"items[1].model", "items[1].model"},
		"items[1]":                 {"items[1]", "items[1]"},
		"names[2]":                 {"names[2]", "names[2]"},
		"values.cost_center":       {`values["cost_center"]`, `values["cost_center"]`},
		"values[cost_center]":      {`values["cost_center"]`, `values["cost_center"]`},
		"allowed[env]":             {`allowed["env"]`, `allowed["env"]`},
		"allowed[0].tagKey":        {"allowed", "allowed[0].tagKey"},
		"allowed[0].values[2]":     {"allowed", "allowed[0].values[2]"},
		"members[3].model":         {"members", "members.model"},
		"query.aws.region":         {"query", "query.aws.region"},
		"items[1].unknown":         {"items[1]", "items[1].unknown"},
		"items[1].position":        {"items[1]", "items[1].position"},
		"lines[0].model":           {"lines", "lines.model"},
		"items.model":              {"items", "items.model"},
		"items[x].model":           {"items", "items.model"},
		"items[99999999999999999]": {"items", "items"},
	} {
		t.Run(field, func(t *testing.T) {
			diags := create(t, plain{}, apiRefusal(costnative.FieldError{Field: field, Reason: why}), tfsdk.Config{})
			if len(diags) != 1 || at(diags[0]) != want.path || diags[0].Summary() != "Failed to create" {
				t.Fatalf("diagnostics = %v, want one on %s", diags, want.path)
			}
			detail := want.name + ": " + why + "\n\ncostnative: 400 validation_failed: One or more validation errors occurred (request req1)"
			if diags[0].Detail() != detail {
				t.Errorf("detail = %q, want %q", diags[0].Detail(), detail)
			}
		})
	}
}

func TestARefusedFieldWithNoArgumentKeepsTheAPIsText(t *testing.T) {
	for _, field := range []string{"", "id", "nothing", "If-Match", "computedNested.model", ".", "[0]", "items[", "startDate]", "..startDate"} {
		err := fmt.Errorf("saving: %w", apiRefusal(costnative.FieldError{Field: field, Reason: "Not taken."}))
		diags := create(t, plain{}, err, tfsdk.Config{})
		if len(diags) != 1 || at(diags[0]) != "" || diags[0].Detail() != err.Error() {
			t.Errorf("%q: diagnostics = %v, want %q on no argument", field, diags, err)
		}
	}
}

// Each refused argument gets its own diagnostic, and what names none stays in one, without the others' reasons.
func TestEveryRefusedFieldIsReportedOnce(t *testing.T) {
	err := fmt.Errorf("saving: %w", apiRefusal(
		costnative.FieldError{Field: "startDate", Reason: "Too early."},
		costnative.FieldError{Field: "somewhere", Reason: "Unknown."},
		costnative.FieldError{Field: "provider", Reason: "Not connected."},
		costnative.FieldError{Reason: "The two disagree."},
	))
	diags := create(t, plain{}, err, tfsdk.Config{})
	var got []string
	for _, d := range diags {
		got = append(got, at(d)+"|"+d.Detail())
	}
	const said = "costnative: 400 validation_failed: One or more validation errors occurred"
	want := []string{
		"start_date|start_date: Too early.\n\nsaving: " + said + " (request req1)",
		"provider_key|provider_key: Not connected.\n\nsaving: " + said + " (request req1)",
		"|saving: " + said + "; somewhere: Unknown.; The two disagree. (request req1)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("diagnostics = %q, want %q", got, want)
	}
}

// A lone refusal's detail repeats its reason, which is said once.
func TestAReasonTheDetailRepeatsIsSaidOnce(t *testing.T) {
	err := &costnative.CostnativeError{Status: 409, Code: "conflict", Detail: "The name is taken.",
		FieldErrors: []costnative.FieldError{{Field: "startDate", Reason: "The name is taken."}}}
	diags := create(t, plain{}, err, tfsdk.Config{})
	if want := "start_date: The name is taken.\n\ncostnative: 409 conflict"; len(diags) != 1 || diags[0].Detail() != want {
		t.Errorf("diagnostics = %v, want %q", diags, want)
	}
}

func TestEveryCallOfAResourcePointsAtTheArgument(t *testing.T) {
	r := apidiag.Resource(refused{plain{}, apiRefusal(costnative.FieldError{Field: "startDate", Reason: "Too early."})})
	ctx := t.Context()
	var read resource.ReadResponse
	r.Read(ctx, resource.ReadRequest{}, &read)
	var update resource.UpdateResponse
	r.Update(ctx, resource.UpdateRequest{}, &update)
	var destroy resource.DeleteResponse
	r.Delete(ctx, resource.DeleteRequest{}, &destroy)
	calls := map[string]diag.Diagnostics{"read": read.Diagnostics, "update": update.Diagnostics, "delete": destroy.Diagnostics}
	if planned, ok := r.(resource.ResourceWithModifyPlan); ok {
		var plan resource.ModifyPlanResponse
		planned.ModifyPlan(ctx, resource.ModifyPlanRequest{}, &plan)
		calls["plan"] = plan.Diagnostics
	}
	if imported, ok := r.(resource.ResourceWithImportState); ok {
		var imports resource.ImportStateResponse
		imported.ImportState(ctx, resource.ImportStateRequest{}, &imports)
		calls["import"] = imports.Diagnostics
	}
	if len(calls) != 5 {
		t.Errorf("the bound resource answers %v, want plan and import too", slices.Sorted(maps.Keys(calls)))
	}
	for call, diags := range calls {
		if len(diags) != 1 || at(diags[0]) != "start_date" {
			t.Errorf("%s: diagnostics = %v, want one on start_date", call, diags)
		}
	}
}

// A warning beside a refusal, and the order of the two, survive.
type warned struct{ refused }

func (r warned) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.AddWarning("Before", "")
	r.refused.Create(ctx, req, resp)
	resp.Diagnostics.AddWarning("After", "")
}

func TestOtherDiagnosticsStayAsTheyAre(t *testing.T) {
	var resp resource.CreateResponse
	r := warned{refused{plain{}, apiRefusal(costnative.FieldError{Field: "startDate", Reason: "Too early."})}}
	apidiag.Resource(r).Create(t.Context(), resource.CreateRequest{}, &resp)
	var got []string
	for _, d := range resp.Diagnostics {
		got = append(got, d.Summary()+"@"+at(d))
	}
	if want := []string{"Before@", "Failed to create@start_date", "After@"}; !slices.Equal(got, want) {
		t.Errorf("diagnostics = %q, want %q", got, want)
	}
}

type refusedData struct{ err error }

func (refusedData) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_plain"
}

func (refusedData) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = dsschema.Schema{Attributes: map[string]dsschema.Attribute{
		"provider_keys": dsschema.SetAttribute{Optional: true, ElementType: types.StringType},
		"total":         dsschema.StringAttribute{Computed: true},
	}}
}

func (refusedData) Configure(context.Context, datasource.ConfigureRequest, *datasource.ConfigureResponse) {
}

func (d refusedData) Read(_ context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	apidiag.AddError(&resp.Diagnostics, "Failed to read", d.err)
}

func TestARefusedParameterOfADataSourceIsPutOnItsArgument(t *testing.T) {
	for field, want := range map[string]string{"providers": "provider_keys", "total": "", "page": ""} {
		var resp datasource.ReadResponse
		apidiag.DataSource(refusedData{apiRefusal(costnative.FieldError{Field: field, Reason: "Not taken."})}).
			Read(t.Context(), datasource.ReadRequest{}, &resp)
		if len(resp.Diagnostics) != 1 || at(resp.Diagnostics[0]) != want {
			t.Errorf("%s: diagnostics = %v, want one on %q", field, resp.Diagnostics, want)
		}
	}
}

// Binding passes a resource's and a data source's own checks on: one lost would let Terraform apply what the
// provider means to refuse at plan.
type checked struct{ plain }

func (checked) ValidateConfig(_ context.Context, _ resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	resp.Diagnostics.AddError("Checked", "")
}

func (checked) ConfigValidators(context.Context) []resource.ConfigValidator {
	return make([]resource.ConfigValidator, 2)
}

type checkedData struct{ refusedData }

func (checkedData) ValidateConfig(_ context.Context, _ datasource.ValidateConfigRequest, resp *datasource.ValidateConfigResponse) {
	resp.Diagnostics.AddError("Checked", "")
}

func (checkedData) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return make([]datasource.ConfigValidator, 2)
}

func TestBindingRunsTheChecksOfAResource(t *testing.T) {
	for name, test := range map[string]struct {
		inner              resource.Resource
		errors, validators int
	}{
		"with checks": {checked{}, 1, 2},
		"without":     {plain{}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			bound := apidiag.Resource(test.inner)
			var resp resource.ValidateConfigResponse
			bound.(resource.ResourceWithValidateConfig).ValidateConfig(t.Context(), resource.ValidateConfigRequest{}, &resp)
			if got := resp.Diagnostics.ErrorsCount(); got != test.errors {
				t.Errorf("ValidateConfig reported %d errors, want %d", got, test.errors)
			}
			if got := len(bound.(resource.ResourceWithConfigValidators).ConfigValidators(t.Context())); got != test.validators {
				t.Errorf("ConfigValidators gave %d, want %d", got, test.validators)
			}
		})
	}
}

func TestBindingRunsTheChecksOfADataSource(t *testing.T) {
	for name, test := range map[string]struct {
		inner              datasource.DataSource
		errors, validators int
	}{
		"with checks": {checkedData{}, 1, 2},
		"without":     {refusedData{}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			bound := apidiag.DataSource(test.inner)
			var resp datasource.ValidateConfigResponse
			bound.(datasource.DataSourceWithValidateConfig).ValidateConfig(t.Context(), datasource.ValidateConfigRequest{}, &resp)
			if got := resp.Diagnostics.ErrorsCount(); got != test.errors {
				t.Errorf("ValidateConfig reported %d errors, want %d", got, test.errors)
			}
			if got := len(bound.(datasource.DataSourceWithConfigValidators).ConfigValidators(t.Context())); got != test.validators {
				t.Errorf("ConfigValidators gave %d, want %d", got, test.validators)
			}
		})
	}
}

func resourceNamed(t *testing.T, typeName string) resource.Resource {
	t.Helper()
	for _, newResource := range provider.New("test")().Resources(t.Context()) {
		r := newResource()
		var resp resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{ProviderTypeName: "costnative"}, &resp)
		if resp.TypeName == typeName {
			return r
		}
	}
	t.Fatalf("the provider has no %s", typeName)
	return nil
}

// The API takes one map of credentials, which a configuration writes in two.
func TestARefusedCredentialIsPutInTheMapThatHoldsIt(t *testing.T) {
	r := resourceNamed(t, "costnative_connection")
	var described resource.SchemaResponse
	r.Schema(t.Context(), resource.SchemaRequest{}, &described)
	object, ok := described.Schema.Type().TerraformType(t.Context()).(tftypes.Object)
	if !ok {
		t.Fatal("the schema is no object")
	}
	held := tftypes.Map{ElementType: tftypes.String}
	config := func(credentials, secrets map[string]tftypes.Value) tfsdk.Config {
		values := map[string]tftypes.Value{}
		for name, typ := range object.AttributeTypes {
			values[name] = tftypes.NewValue(typ, nil)
		}
		if credentials != nil {
			values["credentials"] = tftypes.NewValue(held, credentials)
		}
		if secrets != nil {
			values["secret_credentials"] = tftypes.NewValue(held, secrets)
		}
		return tfsdk.Config{Schema: described.Schema, Raw: tftypes.NewValue(object, values)}
	}
	tenant := map[string]tftypes.Value{"tenant_id": tftypes.NewValue(tftypes.String, "t")}
	secret := map[string]tftypes.Value{"client_secret": tftypes.NewValue(tftypes.String, "hunter2")}

	for name, c := range map[string]struct {
		field      string
		config     tfsdk.Config
		path, says string
	}{
		"a secret":           {"credentials.client_secret", config(tenant, secret), `secret_credentials["client_secret"]`, `secret_credentials["client_secret"]: `},
		"an identifier":      {"credentials.tenant_id", config(tenant, secret), `credentials["tenant_id"]`, `credentials["tenant_id"]: `},
		"one left out":       {"credentials.client_id", config(tenant, secret), `credentials`, `credentials.client_id: `},
		"all, only secret":   {"credentials", config(nil, secret), "secret_credentials", "secret_credentials: "},
		"all, both written":  {"credentials", config(tenant, secret), "credentials", "credentials: "},
		"all, none written":  {"credentials", config(nil, nil), "credentials", "credentials: "},
		"no configuration":   {"credentials.client_secret", tfsdk.Config{}, "credentials", "credentials.client_secret: "},
		"provider, renamed":  {"provider", tfsdk.Config{}, "provider_key", "provider_key: "},
		"computed accountId": {"accountId", tfsdk.Config{}, "", "costnative: "},
	} {
		t.Run(name, func(t *testing.T) {
			diags := create(t, r, apiRefusal(costnative.FieldError{Field: c.field, Reason: "Refused."}), c.config)
			if len(diags) != 1 || at(diags[0]) != c.path || !strings.HasPrefix(diags[0].Detail(), c.says) {
				t.Errorf("diagnostics = %v, want one on %q saying %q", diags, c.path, c.says)
			}
			if strings.Contains(fmt.Sprint(diags), "hunter2") {
				t.Error("the diagnostic holds the secret")
			}
		})
	}
}

// writes are the operations each resource sends its arguments with.
var writes = map[string][]string{
	"costnative_lookup_table":            {"/v1/lookup-tables", "/v1/lookup-tables/{lookupTableId}"},
	"costnative_allocation_rule":         {"/v1/allocation-rules", "/v1/allocation-rules/{allocationRuleId}"},
	"costnative_budget":                  {"/v1/budgets", "/v1/budgets/{budgetId}"},
	"costnative_business_metric":         {"/v1/business-metrics", "/v1/business-metrics/{businessMetricId}"},
	"costnative_business_metric_source":  {"/v1/business-metrics/{businessMetricId}/source"},
	"costnative_calculation":             {"/v1/calculations", "/v1/calculations/{calculationId}"},
	"costnative_connection":              {"/v1/connections", "/v1/connections/{connectionId}"},
	"costnative_cost_adjustment":         {"/v1/cost-adjustments", "/v1/cost-adjustments/{costAdjustmentId}"},
	"costnative_cost_alert":              {"/v1/cost-alerts", "/v1/cost-alerts/{costAlertId}"},
	"costnative_cost_alert_access":       {"/v1/cost-alerts/{costAlertId}/access"},
	"costnative_cost_report":             {"/v1/cost-reports", "/v1/cost-reports/{costReportId}"},
	"costnative_cost_report_access":      {"/v1/cost-reports/{costReportId}/access"},
	"costnative_dashboard":               {"/v1/dashboards", "/v1/dashboards/{dashboardId}"},
	"costnative_dashboard_access":        {"/v1/dashboards/{dashboardId}/access"},
	"costnative_dashboard_widget":        {"/v1/dashboards/{dashboardId}/widgets", "/v1/dashboards/{dashboardId}/widgets/{widgetId}"},
	"costnative_folder":                  {"/v1/folders", "/v1/folders/{folderId}"},
	"costnative_folder_access":           {"/v1/folders/{folderId}/access"},
	"costnative_notification_channel":    {"/v1/notification-channels", "/v1/notification-channels/{notificationChannelId}"},
	"costnative_provider_trust_identity": {"/v1/providers/{provider}/trust-identity"},
	"costnative_report_schedule":         {"/v1/report-schedules", "/v1/report-schedules/{reportScheduleId}"},
	"costnative_saved_filter":            {"/v1/saved-filters", "/v1/saved-filters/{savedFilterId}"},
	"costnative_savings_decline_rule":    {"/v1/savings-decline-rules", "/v1/savings-decline-rules/{savingsDeclineRuleId}"},
	"costnative_savings_view":            {"/v1/savings-views", "/v1/savings-views/{savingsViewId}"},
	"costnative_segment":                 {"/v1/segments", "/v1/segments/{segmentId}"},
	"costnative_shared_segment":          {"/v1/segments/{segmentId}"},
	"costnative_tag_key":                 {"/v1/tag-keys/{tagKeyId}"},
	"costnative_tag_policy":              {"/v1/workspaces/{workspaceId}/tag-policy"},
	"costnative_team":                    {"/v1/teams", "/v1/teams/{teamId}"},
	"costnative_team_member":             {"/v1/teams/{teamId}/members/{userId}"},
	"costnative_team_workspace_access":   {"/v1/teams/{teamId}/workspaces/{workspaceId}"},
	"costnative_virtual_tag":             {"/v1/virtual-tags", "/v1/virtual-tags/{virtualTagId}"},
	"costnative_workspace":               {"/v1/workspaces", "/v1/workspaces/{workspaceId}"},
	"costnative_workspace_connection":    {"/v1/workspace-connections", "/v1/workspace-connections/{workspaceConnectionId}"},
	"costnative_workspace_defaults":      {"/v1/workspaces/{workspaceId}"},
}

// covers reports whether entry, a field without indexes, is field, or ends in a dot and field is below it.
func covers(entry, field string) bool {
	return field == entry || strings.HasSuffix(entry, ".") && strings.HasPrefix(field, entry)
}

// sentOnly are the fields of a resource that shares its operation with another and sends no more than these.
var sentOnly = map[string][]string{
	"costnative_shared_segment":     {"name", "split", "split."},
	"costnative_workspace_defaults": {"defaultDashboardId", "reportDefaults", "reportDefaults.savedFilterId"},
}

// notArguments are the fields a request can carry that the resource has no argument for, each with why.
var notArguments = map[string]string{
	"costnative_budget lines.value":                     "the key of the map `lines`",
	"costnative_business_metric_source query.":          "inside the JSON of `query`, which keeps the API's names",
	"costnative_connection accountId":                   "read from the provider's answer",
	"costnative_cost_alert isArchived":                  "not offered",
	"costnative_cost_alert resumesAt":                   "not offered",
	"costnative_cost_alert_access isRestricted":         "always true",
	"costnative_cost_report settings":                   "spread over the resource, field by field",
	"costnative_cost_report_access isRestricted":        "always true",
	"costnative_dashboard_access isRestricted":          "always true",
	"costnative_folder_access isRestricted":             "always true",
	"costnative_segment isShared":                       "costnative_shared_segment holds the shared one",
	"costnative_segment split":                          "costnative_shared_segment holds the split",
	"costnative_segment split.":                         "costnative_shared_segment holds the split",
	"costnative_tag_policy rules.allowedTagValues.":     "the keys and values of the map `allowed_tag_values`",
	"costnative_workspace defaultDashboardId":           "costnative_workspace_defaults holds it",
	"costnative_workspace reportDefaults.savedFilterId": "costnative_workspace_defaults holds it",
}

// excuse is the entry of notArguments a field falls under, or nothing.
func excuse(typeName, field string) string {
	for entry := range notArguments {
		if name, ok := strings.CutPrefix(entry, typeName+" "); ok && covers(name, field) {
			return entry
		}
	}
	return ""
}

type contractSchema struct {
	Ref        string                    `json:"$ref"`
	AllOf      []contractSchema          `json:"allOf"`
	OneOf      []contractSchema          `json:"oneOf"`
	AnyOf      []contractSchema          `json:"anyOf"`
	Properties map[string]contractSchema `json:"properties"`
	Items      *contractSchema           `json:"items"`
	// Additional is a schema or a bool.
	Additional json.RawMessage `json:"additionalProperties"`
}

type contract struct {
	Paths map[string]map[string]struct {
		RequestBody struct {
			Content map[string]struct {
				Schema contractSchema `json:"schema"`
			} `json:"content"`
		} `json:"requestBody"`
	} `json:"paths"`
	Components struct {
		Schemas map[string]contractSchema `json:"schemas"`
	} `json:"components"`
}

// fields adds the fields a request of s can name, spelled as a refusal spells them, to found.
func (c contract) fields(s contractSchema, prefix string, seen []string, found map[string]bool) {
	if name := strings.TrimPrefix(s.Ref, "#/components/schemas/"); name != "" {
		if slices.Contains(seen, name) {
			return
		}
		c.fields(c.Components.Schemas[name], prefix, append(slices.Clone(seen), name), found)
	}
	for _, part := range slices.Concat(s.AllOf, s.OneOf, s.AnyOf) {
		c.fields(part, prefix, seen, found)
	}
	for name, property := range s.Properties {
		field := strings.TrimPrefix(prefix+"."+name, ".")
		found[field] = true
		c.fields(property, field, seen, found)
	}
	if s.Items != nil {
		c.fields(*s.Items, prefix+"[0]", seen, found)
	}
	var values contractSchema
	if json.Unmarshal(s.Additional, &values) == nil {
		c.fields(values, prefix+"[key]", seen, found)
	}
}

var subscript = regexp.MustCompile(`\[[^]]*]`)

// Every field the contract lets a resource send reaches the argument that holds it, by its name or by the
// resource's renames, so a block the provider shapes in its own way cannot be left out of them.
func TestEveryFieldOfTheContractReachesAnArgument(t *testing.T) {
	var api contract
	readJSON(t, "../costnative/testdata/public.v1.json", &api)
	var locked map[string]struct {
		Attributes map[string]struct{ Optional, Required bool }
	}
	readJSON(t, "../../schemas.json", &locked)

	unused := maps.Clone(notArguments)
	for typeName := range locked {
		if _, ok := writes[typeName]; !ok && strings.HasPrefix(typeName, "costnative_") {
			t.Errorf("%s has no entry in writes", typeName)
		}
	}
	for typeName, paths := range writes {
		r := resourceNamed(t, typeName)
		found := map[string]bool{}
		for _, path := range paths {
			operations, ok := api.Paths[path]
			if !ok {
				t.Errorf("%s: the contract has no %s", typeName, path)
			}
			for _, method := range []string{"post", "put", "patch"} {
				for _, content := range operations[method].RequestBody.Content {
					api.fields(content.Schema, "", nil, found)
				}
			}
		}
		for _, field := range slices.Sorted(maps.Keys(found)) {
			plain := subscript.ReplaceAllString(field, "")
			if only, ok := sentOnly[typeName]; ok && !slices.ContainsFunc(only, func(sent string) bool { return covers(sent, plain) }) {
				continue
			}
			excused := excuse(typeName, plain)
			delete(unused, excused)
			diags := create(t, r, apiRefusal(costnative.FieldError{Field: field, Reason: "Refused."}), tfsdk.Config{})
			name, _, _ := strings.Cut(diags[0].Detail(), ": ")
			argument := locked[typeName].Attributes[subscript.ReplaceAllString(name, "")]
			reached := at(diags[0]) != "" && (argument.Optional || argument.Required)
			if reached == (excused != "") {
				t.Errorf("%s: %s is put on %q as %q, excused by %q", typeName, field, at(diags[0]), name, excused)
			}
		}
	}
	for key := range unused {
		t.Errorf("notArguments excuses %s, which no request carries", key)
	}
}

func readJSON(t *testing.T, file string, into any) {
	t.Helper()
	text, err := os.ReadFile(file) //nolint:gosec // a file of this repository
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(text, into); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
}
