package resources_test

import (
	"cmp"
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

// businessMetricFake serves /v1/business-metrics with the BusinessMetricResponse shape for both the
// create and the read.
func businessMetricFake(api *fakeapi.Server) {
	api.Collection("/v1/business-metrics", businessMetricCollection())
}

func businessMetricCollection() fakeapi.Collection {
	return fakeapi.Collection{
		IDPrefix:  "bmt_",
		Versioned: true,
		Scope:     fakeapi.WorkspaceScoped,
		Create: func(body map[string]any) map[string]any {
			sent, _ := body["labelColumns"].([]any)
			columns := make([]any, len(sent))
			for i, column := range sent {
				columns[i] = trimmed(column)
			}
			return map[string]any{
				"workspaceId":  body["workspaceId"],
				"name":         trimmed(body["name"]),
				"unit":         trimmed(body["unit"]),
				"rollUp":       cmp.Or(body["rollUp"], any("sum")),
				"gapFill":      cmp.Or(body["gapFill"], any("none")),
				"granularity":  cmp.Or(body["granularity"], any("day")),
				"labelColumns": columns,
				"createdAt":    "2026-10-01T09:30:00Z",
			}
		},
		Apply: func(obj, body map[string]any) {
			for k, v := range body {
				if v != nil {
					obj[k] = trimmed(v)
				}
			}
		},
	}
}

func businessMetricConfig(api *fakeapi.Server, name, extra string) string {
	return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric" "m" {
  workspace_id = %q
  name         = %q
  unit         = "customer"
%s}
`, testWorkspace, name, extra)
}

func businessMetricOnlyID(t *testing.T, api *fakeapi.Server) string {
	t.Helper()
	ids := api.IDs("/v1/business-metrics")
	if len(ids) != 1 {
		t.Fatalf("business metrics = %v, want one", ids)
	}
	return ids[0]
}

func TestBusinessMetricLifecycleSendsTheContractShape(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	var first string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: businessMetricConfig(api, "Customers", `  label_columns = ["region", "plan"]`+"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "name", "Customers"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "unit", "customer"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "label_columns.#", "2"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", "plan"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "created_at", "2026-10-01T09:30:00Z"),
					resource.TestMatchResourceAttr("costnative_business_metric.m", "id", regexp.MustCompile(`^bmt_.{22}$`)),
					func(*terraform.State) error {
						first = businessMetricOnlyID(t, api)
						create := api.LastRequest(http.MethodPost, "/v1/business-metrics")
						if create.Body["workspaceId"] != testWorkspace || create.Body["name"] != "Customers" ||
							create.Body["unit"] != "customer" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: businessMetricConfig(api, "Paying customers", `  label_columns = ["region", "plan"]`+"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "name", "Paying customers"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/business-metrics/"+first)
						if update.Body["name"] != "Paying customers" {
							return fmt.Errorf("update = %s", update.Raw)
						}
						for _, unchanged := range []string{"unit", "labelColumns"} {
							if _, sent := update.Body[unchanged]; sent {
								return fmt.Errorf("update sent unchanged %s: %s", unchanged, update.Raw)
							}
						}
						return nil
					},
				),
			},
			// The columns have no order, so listing them another way must not replace the metric and its values.
			{
				Config:   businessMetricConfig(api, "Paying customers", `  label_columns = ["plan", "region"]`+"\n"),
				PlanOnly: true,
			},
			{
				Config: businessMetricConfig(api, "Paying customers", `  label_columns = ["region"]`+"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "label_columns.#", "1"),
					func(*terraform.State) error {
						if id := businessMetricOnlyID(t, api); id == first {
							return fmt.Errorf("changing the label columns kept metric %s instead of replacing it", id)
						}
						return nil
					},
				),
			},
			{
				ResourceName:      "costnative_business_metric.m",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/business-metrics"); len(ids) != 0 {
				return fmt.Errorf("business metrics left after destroy: %v", ids)
			}
			return nil
		},
	})
}

// roll_up and gap_fill default to the API's sum and none, are sent on create, are sent on update only
// when they change, and survive an import.
func TestBusinessMetricRollUpAndGapFillAreSentAndKept(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	var first string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: businessMetricConfig(api, "Users", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "roll_up", "sum"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "gap_fill", "none"),
					func(*terraform.State) error {
						first = businessMetricOnlyID(t, api)
						create := api.LastRequest(http.MethodPost, "/v1/business-metrics")
						if create.Body["rollUp"] != "sum" || create.Body["gapFill"] != "none" {
							return fmt.Errorf("create body = %s", create.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: businessMetricConfig(api, "Users", `  roll_up  = "average"`+"\n"+`  gap_fill = "carryForward"`+"\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "roll_up", "average"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "gap_fill", "carryForward"),
					func(*terraform.State) error {
						if id := businessMetricOnlyID(t, api); id != first {
							return fmt.Errorf("changing the roll-up replaced metric %s with %s", first, id)
						}
						update := api.LastRequest(http.MethodPatch, "/v1/business-metrics/"+first)
						if update.Body["rollUp"] != "average" || update.Body["gapFill"] != "carryForward" {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						return nil
					},
				),
			},
			{
				Config: businessMetricConfig(api, "Active users", `  roll_up  = "average"`+"\n"+`  gap_fill = "carryForward"`+"\n"),
				Check: func(*terraform.State) error {
					update := api.LastRequest(http.MethodPatch, "/v1/business-metrics/"+first)
					for _, unchanged := range []string{"rollUp", "gapFill"} {
						if _, sent := update.Body[unchanged]; sent {
							return fmt.Errorf("update sent unchanged %s: %s", unchanged, update.Raw)
						}
					}
					return nil
				},
			},
			{
				ResourceName:      "costnative_business_metric.m",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// A metric's granularity defaults to the day, and each change of it, back to the default included,
// replaces the metric, whose values are keyed by it.
func TestBusinessMetricGranularityReplacesWhenChanged(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	var last string
	replaced := func(want string) resource.TestCheckFunc {
		return resource.ComposeAggregateTestCheckFunc(
			resource.TestCheckResourceAttr("costnative_business_metric.m", "granularity", want),
			func(*terraform.State) error {
				id := businessMetricOnlyID(t, api)
				if id == last {
					return fmt.Errorf("changing the granularity kept metric %s instead of replacing it", id)
				}
				last = id
				if create := api.LastRequest(http.MethodPost, "/v1/business-metrics"); create.Body["granularity"] != want {
					return fmt.Errorf("create body = %s, want granularity %s", create.Raw, want)
				}
				return nil
			},
		)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: businessMetricConfig(api, "Requests", ""), Check: replaced("day")},
			{Config: businessMetricConfig(api, "Requests", "  granularity = \"hour\"\n"), Check: replaced("hour")},
			{ResourceName: "costnative_business_metric.m", ImportState: true, ImportStateVerify: true},
			{Config: businessMetricConfig(api, "Requests", ""), Check: replaced("day")},
		},
	})
}

func TestBusinessMetricRemovedArgumentsAreReset(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		attrs, field string
		reset        any
	}{
		"roll_up":  {"  roll_up = \"average\"\n", "rollUp", "sum"},
		"gap_fill": {"  gap_fill = \"zero\"\n", "gapFill", "none"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			businessMetricFake(api)
			testRemoval(t, removal{
				with: businessMetricConfig(api, "Customers", tc.attrs), without: businessMetricConfig(api, "Customers", ""),
				reset: func(*terraform.State) error {
					obj, _ := api.Get("/v1/business-metrics", businessMetricOnlyID(t, api))
					if obj[tc.field] != tc.reset {
						return fmt.Errorf("%s = %v, want %v", tc.field, obj[tc.field], tc.reset)
					}
					return nil
				},
			})
		})
	}
}

func TestBusinessMetricImportsByItsID(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	id := api.NextID("bmt_")
	api.PutIn("/v1/business-metrics", testWorkspace, id, map[string]any{
		"workspaceId": testWorkspace, "name": "Customers", "unit": "customer", "labelColumns": []any{"region"},
		"rollUp": "sum", "gapFill": "none", "granularity": "day", "createdAt": "2026-10-01T09:30:00Z",
	})
	config := businessMetricConfig(api, "Customers", "  label_columns = [\"region\"]\n")
	testImport(t, imported{address: "costnative_business_metric.m", config: config, id: id})
	testImportRefused(t, "costnative_business_metric.m", config, testWorkspace+":"+id, "bmt_...")
}

// A metric by the hour keys its values by an hour column, so no label column may take its name; a
// metric by the day has none, and may.
func TestBusinessMetricByTheHourReservesTheHourColumn(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      businessMetricConfig(api, "Requests", "  granularity = \"hour\"\n  label_columns = [\"region\", \"Hour\"]\n"),
				ExpectError: regexp.MustCompile(`label_columns: "Hour"\s+is\s+reserved`),
			},
			{
				Config:      businessMetricConfig(api, "Requests", "  granularity = \"week\"\n"),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
			{
				Config: businessMetricConfig(api, "Requests", "  label_columns = [\"hour\"]\n"),
				Check:  resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", "hour"),
			},
		},
	})
}

// Carrying a value forward into a sum, named or by default, fails at plan before any request, and a
// roll-up the API does not know fails its validator.
func TestBusinessMetricCarryForwardIntoASumIsRefusedAtPlan(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      businessMetricConfig(api, "Users", `  gap_fill = "carryForward"`+"\n"),
				ExpectError: regexp.MustCompile(`Carrying a value forward with sum`),
			},
			{
				Config:      businessMetricConfig(api, "Users", `  roll_up  = "sum"`+"\n"+`  gap_fill = "carryForward"`+"\n"),
				ExpectError: regexp.MustCompile(`Carrying a value forward with sum`),
			},
			{
				Config:      businessMetricConfig(api, "Users", `  roll_up = "median"`+"\n"),
				ExpectError: regexp.MustCompile(`value must be one of`),
			},
		},
		CheckDestroy: func(*terraform.State) error {
			if ids := api.IDs("/v1/business-metrics"); len(ids) != 0 {
				return fmt.Errorf("a refused config created %v", ids)
			}
			return nil
		},
	})
}

// A metric configured without label columns keeps the attribute null rather than planning an
// empty list against the API's [].
func TestBusinessMetricWithoutLabelColumnsPlansNothingAfterApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: businessMetricConfig(api, "Customers", "")},
			{Config: businessMetricConfig(api, "Customers", ""), PlanOnly: true},
		},
	})
}

func TestBusinessMetricDeletedOutsideTerraformIsRecreated(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: businessMetricConfig(api, "Customers", "")},
			{
				PreConfig:          func() { api.Remove("/v1/business-metrics", businessMetricOnlyID(t, api)) },
				Config:             businessMetricConfig(api, "Customers", ""),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// The API's refusals reach the plan's output: of an update (here of the unit, which is sent
// alone), of a refresh, and of a destroy.
func TestBusinessMetricAPIFailuresSurface(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	renamedUnit := api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric" "m" {
  workspace_id = %q
  name         = "Customers"
  unit         = "account"
}
`, testWorkspace)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{Config: businessMetricConfig(api, "Customers", "")},
			{
				PreConfig: func() {
					api.FailNext(http.MethodPatch, "/v1/business-metrics/"+businessMetricOnlyID(t, api),
						fakeapi.Problem(http.StatusBadRequest, "Validation", "The unit is required"))
				},
				Config:      renamedUnit,
				ExpectError: regexp.MustCompile(`Failed to update business metric(.|\n)*The\s+unit\s+is\s+required`),
			},
			{
				Config: renamedUnit,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "unit", "account"),
					func(*terraform.State) error {
						update := api.LastRequest(http.MethodPatch, "/v1/business-metrics/"+businessMetricOnlyID(t, api))
						if update.Body["unit"] != "account" {
							return fmt.Errorf("update body = %s", update.Raw)
						}
						if _, sent := update.Body["name"]; sent {
							return fmt.Errorf("update sent an unchanged name: %s", update.Raw)
						}
						return nil
					},
				),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodGet, "/v1/business-metrics/"+businessMetricOnlyID(t, api),
						fakeapi.Problem(http.StatusForbidden, "Forbidden", "Not in this plan"))
				},
				Config:      renamedUnit,
				ExpectError: regexp.MustCompile(`Failed to read business metric(.|\n)*Not\s+in\s+this\s+plan`),
			},
			{
				PreConfig: func() {
					api.FailNext(http.MethodDelete, "/v1/business-metrics/"+businessMetricOnlyID(t, api),
						fakeapi.Problem(http.StatusConflict, "Conflict", "Metric is locked"))
				},
				Config:      api.ProviderBlock(),
				ExpectError: regexp.MustCompile(`Failed to delete business metric(.|\n)*Metric\s+is\s+locked`),
			},
		},
	})
}

func TestBusinessMetricRefusesMoreThanFiveLabelColumns(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      businessMetricConfig(api, "Customers", `  label_columns = ["a", "b", "c", "d", "e", "f"]`+"\n"),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`at most 5`),
			},
		},
	})
}

// Every column here is one the API refuses after trimming it, so a plan that let it through would
// fail only at apply, after a replacement had destroyed the old metric.
func TestBusinessMetricRefusesALabelColumnTheAPIRefusesAtPlan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, columns, want string
	}{
		{"blank", `["region", ""]`, `label_columns: "" is blank`},
		{"only whitespace", `["  "]`, `label_columns: "  " is blank`},
		{"over 100 characters", `["` + strings.Repeat("x", 101) + `"]`, `label_columns: "x+" is longer than 100`},
		{"over 100 UTF-16 units", `["` + strings.Repeat("\U0001F600", 51) + `"]`, `label_columns: ".+" is longer than 100`},
		{"equals sign", `["=SUM(A1)"]`, `label_columns: "=SUM\(A1\)" starts like a spreadsheet formula`},
		{"plus sign", `["+region"]`, `starts like a spreadsheet formula`},
		{"minus sign", `["-"]`, `starts like a spreadsheet formula`},
		{"at sign", `["@user"]`, `starts like a spreadsheet formula`},
		{"full-width equals sign", `["\uFF1Dregion"]`, `starts like a spreadsheet formula`},
		{"formula after whitespace", `[" =x"]`, `label_columns: " =x" starts like a spreadsheet formula`},
		{"number past the decimal range", `["region", "-79228162514264337593543950336"]`, `label_columns: "-79228162514264337593543950336" starts like a spreadsheet formula`},
		{"thirty digits", `["-100000000000000000000000000000"]`, `starts like a spreadsheet formula`},
		{"past the decimal range after leading zeros", `["-0079228162514264337593543950336"]`, `starts like a spreadsheet formula`},
		{"past the decimal range with separators", `["+79,228,162,514,264,337,593,543,950,336"]`, `starts like a spreadsheet formula`},
		{"decimal range rounded up", `["-79228162514264337593543950335.5"]`, `starts like a spreadsheet formula`},
		{"exponent", `["-5e3"]`, `starts like a spreadsheet formula`},
		{"separator after the point", `["-1.000,5"]`, `starts like a spreadsheet formula`},
		{"separator first", `["-,5"]`, `starts like a spreadsheet formula`},
		{"two signs", `["+-5"]`, `starts like a spreadsheet formula`},
		{"space after the sign", `["- 5"]`, `starts like a spreadsheet formula`},
		{"trailing sign", `["-5-"]`, `starts like a spreadsheet formula`},
		{"date", `["region", "Date"]`, `label_columns: "Date" is reserved: every value import carries a date and an amount column`},
		{"amount", `["AMOUNT"]`, `label_columns: "AMOUNT" is reserved`},
		{"date padded", `[" date "]`, `is reserved`},
		{"duplicate ignoring case", `["region", "Region"]`, `label_columns: "[Rr]egion" repeats label column "[Rr]egion", ignoring case`},
		{"duplicate after trimming", `["region", "region "]`, `repeats label column "region"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			businessMetricFake(api)
			// Terraform wraps a long detail at any space.
			want := regexp.MustCompile(`Invalid label column(.|\n)*` + strings.ReplaceAll(tc.want, " ", `\s+`))

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      businessMetricConfig(api, "Customers", "  label_columns = "+tc.columns+"\n"),
						PlanOnly:    true,
						ExpectError: want,
					},
				},
			})
			if sent := api.Requests("", ""); len(sent) != 0 {
				t.Fatalf("plan sent %s %s, want no request", sent[0].Method, sent[0].Path)
			}
		})
	}
}

// Columns at the edge of the API's rule are accepted as the API accepts them, so the plan does not
// refuse a metric the API would create. Each signed column here parses as a .NET decimal, which the
// API reads as a number rather than a formula.
func TestBusinessMetricAcceptsTheLabelColumnsTheAPIAccepts(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		columns []string
	}{
		{"at the limits", []string{strings.Repeat("x", 100), strings.Repeat("\u00e9", 100), "-5", "+1,000.5", "dates"}},
		{"case pairs the API keeps apart", []string{"\u0131", "i", "\u017f", "s"}},
		{"the decimal range", []string{"-79228162514264337593543950335", "+0079228162514264337593543950335",
			"-79,228,162,514,264,337,593,543,950,335.4", "-79228162514264337593543950334.5"}},
		{"numbers without digits on one side", []string{"-.5", "-5.", "-1,2,3", "-5,"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			businessMetricFake(api)
			quoted := make([]string, len(tc.columns))
			checks := []resource.TestCheckFunc{
				resource.TestCheckResourceAttr("costnative_business_metric.m", "label_columns.#", fmt.Sprint(len(tc.columns))),
			}
			for i, column := range tc.columns {
				quoted[i] = fmt.Sprintf("%q", column)
				checks = append(checks, resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", column))
			}

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config: businessMetricConfig(api, "Customers",
							"  label_columns = ["+strings.Join(quoted, ", ")+"]\n"),
						Check: resource.ComposeTestCheckFunc(checks...),
					},
				},
			})
		})
	}
}

// A column not known until apply cannot be checked at plan, so it does not fail the plan as blank.
func TestBusinessMetricPlansALabelColumnNotKnownUntilApply(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "terraform_data" "column" {
  input = "region"
}
` + businessMetricConfig(api, "Customers", `  label_columns = [terraform_data.column.output, "customer"]`+"\n"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", "region"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", "customer"),
				),
			},
		},
	})
}

func TestBusinessMetricRefusesABlankNameOrUnitAtPlan(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, config, want string
	}{
		{"name", `
resource "costnative_business_metric" "m" {
  workspace_id = "` + testWorkspace + `"
  name         = "   "
  unit         = "customer"
}
`, `name is blank`},
		{"unit", `
resource "costnative_business_metric" "m" {
  workspace_id = "` + testWorkspace + `"
  name         = "Customers"
  unit         = "\t"
}
`, `unit is blank`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := fakeapi.New(t)
			businessMetricFake(api)

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: factories,
				Steps: []resource.TestStep{
					{
						Config:      api.ProviderBlock() + tc.config,
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(tc.want),
					},
				},
			})
			if sent := api.Requests("", ""); len(sent) != 0 {
				t.Fatalf("plan sent %s %s, want no request", sent[0].Method, sent[0].Path)
			}
		})
	}
}

// The API trims the name, the unit and each label column, and the metric applies as configured.
func TestBusinessMetricTextWithSurroundingSpacesApplies(t *testing.T) {
	t.Parallel()
	api := fakeapi.New(t)
	businessMetricFake(api)
	config := func(name string) string {
		return api.ProviderBlock() + fmt.Sprintf(`
resource "costnative_business_metric" "m" {
  workspace_id  = %q
  name          = %q
  unit          = "customer\n"
  label_columns = [" region", "plan\n"]
}
`, testWorkspace, name)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: config("Customers\n"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("costnative_business_metric.m", "name", "Customers\n"),
					resource.TestCheckResourceAttr("costnative_business_metric.m", "unit", "customer\n"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", " region"),
					resource.TestCheckTypeSetElemAttr("costnative_business_metric.m", "label_columns.*", "plan\n"),
				),
			},
			{Config: config("Customers\n"), PlanOnly: true},
			{
				Config: config(" Paying customers"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("costnative_business_metric.m", plancheck.ResourceActionUpdate),
				}},
			},
			{Config: config(" Paying customers"), PlanOnly: true},
		},
	})
}
