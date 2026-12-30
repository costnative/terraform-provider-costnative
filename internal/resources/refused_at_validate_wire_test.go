package resources_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// What the API can never take is refused before the first call of the run, so an apply does not stop halfway.
func TestWhatCanNeverWorkIsRefusedBeforeAnyRequest(t *testing.T) {
	t.Parallel()
	object := func(kind, attrs string) string {
		return fmt.Sprintf("resource \"costnative_%s\" \"a\" {\n%s\n}\n", kind, attrs)
	}
	report := func(attrs string) string { return object("cost_report", "  name = \"Spend\"\n"+attrs) }
	dashboard := func(attrs string) string { return object("dashboard", "  name = \"Spend\"\n"+attrs) }
	adjustment := func(attrs string) string {
		return object("cost_adjustment", "  name = \"Discount\"\n  provider_key = \"aws\"\n"+attrs)
	}
	webhook := func(attrs string) string {
		return object("notification_channel", "  name = \"Ops\"\n  webhook = {\n"+attrs+"\n  }")
	}
	const (
		noDate  = `must be a date as YYYY-MM-DD`
		order   = `must\s+not\s+be\s+before\s+start_date`
		address = `must\s+be\s+an\s+https://\s+address`
		secret  = `must\s+be\s+whsec_\s+followed\s+by`
		zone    = `must\s+be\s+an\s+IANA\s+time\s+zone`
	)

	for name, tc := range map[string]struct{ config, want string }{
		"a report's day that does not exist":       {report("  start_date = \"2026-02-30\"\n  end_date = \"2026-03-31\""), noDate},
		"a report that ends before it starts":      {report("  start_date = \"2026-03-31\"\n  end_date = \"2026-03-01\""), order},
		"a comparison with no day":                 {report("  comparison = { mode = \"custom\", start_date = \"last year\", end_date = \"2025-12-31\" }"), noDate},
		"a comparison in the wrong order":          {report("  comparison = { mode = \"custom\", start_date = \"2025-12-31\", end_date = \"2025-12-01\" }"), order},
		"a dashboard's day in another form":        {dashboard("  start_date = \"01.03.2026\"\n  end_date = \"2026-03-31\""), noDate},
		"a dashboard that ends before it starts":   {dashboard("  start_date = \"2026-03-31\"\n  end_date = \"2026-03-01\""), order},
		"an adjustment that ends before it starts": {adjustment("  percent = -10\n  start_date = \"2026-03-31\"\n  end_date = \"2026-03-01\""), order},
		"an adjustment finer than the API stores":  {adjustment("  percent = -10.125\n  start_date = \"2026-03-01\""), `at\s+most\s+2\s+decimals`},
		"a budget's line finer than a cent": {object("budget", `  name = "Year"
  amount = "100"
  currency = "EUR"
  start_date = "2026-01-01"
  split_by = { dimension = "serviceName" }
  lines = { "Amazon S3" = { amount = "10.125" } }`), `at\s+most\s+2\s+decimals`},
		"a lookup entry in the wrong order": {object("lookup_table", `  name = "Owners"
  key_field = "accountId"
  columns = [{ name = "team", default_value = "none" }]
  entries = [{ key = "1", values = { team = "a" }, start_date = "2026-03-31", end_date = "2026-03-01" }]`), order},
		"a Slack address without encryption":         {object("notification_channel", "  name = \"Ops\"\n  slack = { webhook_url = \"http://hooks.slack.com/services/T/B/x\" }"), address},
		"a Teams address that is none":               {object("notification_channel", "  name = \"Ops\"\n  teams = { webhook_url = \"ops channel\" }"), address},
		"a webhook without a host":                   {webhook(`    url = "https:///hook"`), address},
		"a signing secret without its prefix":        {webhook("    url = \"https://hooks.example.com/a\"\n    signing_secret = \"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA\""), secret},
		"a short signing secret":                     {webhook("    url = \"https://hooks.example.com/a\"\n    signing_secret = \"whsec_c2hvcnQ=\""), secret},
		"an event nobody sends":                      {webhook("    url = \"https://hooks.example.com/a\"\n    event_types = [\"cost_alerts\"]"), `value\s+must\s+be\s+one\s+of`},
		"the event only an alert's own channels get": {webhook("    url = \"https://hooks.example.com/a\"\n    event_types = [\"cost_alert_not_evaluated\"]"), `value\s+must\s+be\s+one\s+of`},
		"a workspace in no time zone":                {object("workspace", "  name = \"EU\"\n  currency = \"EUR\"\n  time_zone = \"Europe/Frankfurt\""), zone},
		"a virtual tag nothing sets":                 {object("virtual_tag", "  key = \"team\""), `at\s+least\s+one\s+rule`},
		"a virtual tag with empty lists":             {object("virtual_tag", "  key = \"team\"\n  rules = []\n  provider_tag_keys = []"), `at\s+least\s+(one\s+rule|1)`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{{
					Config: api.ProviderBlock() + tc.config, PlanOnly: true, ExpectError: regexp.MustCompile(tc.want),
				}},
			})
			if sent := writes(api); len(sent) != 0 {
				t.Errorf("the refused configuration sent %v", sent)
			}
		})
	}
}
