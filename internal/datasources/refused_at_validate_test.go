package datasources_test

import (
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// What the API can never take, or would read as something else, is refused before the first call.
func TestDataSourcesRefuseWhatCanNeverWork(t *testing.T) {
	t.Parallel()
	const (
		noDate = `must be a date as YYYY-MM-DD`
		order  = `must\s+not\s+be\s+before\s+start_date`
		oneOf  = `value\s+must\s+be\s+one\s+of`
		token  = `Invalid token format`
		one    = `Exactly one of these attributes must be configured`
	)
	for name, tc := range map[string]struct{ config, want string }{
		"costs from no day":               {`data "costnative_costs" "x" { start_date = "March" }`, noDate},
		"costs in the wrong order":        {"data \"costnative_costs\" \"x\" {\n  start_date = \"2026-03-31\"\n  end_date = \"2026-03-01\"\n}", order},
		"costs in an unknown bin":         {`data "costnative_costs" "x" { granularity = "daily" }`, oneOf},
		"costs of no workspace":           {`data "costnative_costs" "x" { workspace_id = "crp_1" }`, token},
		"a summary in the wrong order":    {"data \"costnative_cost_summary\" \"x\" {\n  start_date = \"2026-03-31\"\n  end_date = \"2026-03-01\"\n}", order},
		"a summary of no workspace":       {`data "costnative_cost_summary" "x" { workspace_id = "crp_1" }`, token},
		"anomalies from no day":           {`data "costnative_anomalies" "x" { start_date = "2026-13-01" }`, noDate},
		"commitments of nobody":           {`data "costnative_commitments" "x" { provider_keys = ["amazon"] }`, oneOf},
		"a trust identity of nobody":      {`data "costnative_provider_trust_identity" "x" { provider_key = "amazon" }`, oneOf},
		"a connection by another's id":    {`data "costnative_connection" "x" { id = "wsp_1" }`, token},
		"a budget by another's id":        {`data "costnative_budget" "x" { id = "crp_1" }`, token},
		"a workspace by another's id":     {`data "costnative_workspace" "x" { id = "crp_1" }`, token},
		"a workspace by an empty name":    {`data "costnative_workspace" "x" { name = "" }`, `at\s+least\s+1`},
		"a workspace by both of its keys": {"data \"costnative_workspace\" \"x\" {\n  id = \"wsp_1\"\n  name = \"Finance\"\n}", one},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps:                    []resource.TestStep{{Config: api.ProviderBlock() + tc.config, ExpectError: regexp.MustCompile(tc.want)}},
			})
		})
	}
}
