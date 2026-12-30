package resources

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// widgetFiguresOnly is what a widget of a budget or a savings view cannot be drawn as.
var widgetFiguresOnly = map[string]string{"chart": "it holds no series", "changes": "it holds no series"}

// Comparisons the API refuses to save.
var plainComparisonOnly = map[string]string{
	"none":   "leaving the comparison out is how there is none",
	"custom": "only a cost report compares with a window of its own days",
}

// ownLists take values the contract names in prose alone, or holds by a pattern of single characters.
var ownLists = []string{
	"connection.custom_provider.column_mapping.decimal_separator", "connection.custom_provider.column_mapping.delimiter",
	"cost_report.series.letter",
}

// omittedValues is, per attribute, the contract's enum it takes its values from and the values it refuses
// on purpose, each with why.
var omittedValues = map[string]struct {
	enum    string
	omitted map[string]string
}{
	"cost_alert.blocks.type": {"ReportScheduleBlockType", map[string]string{
		"alerts":  "an alert's message takes no such block",
		"divider": "an alert's message takes no such block",
		"savings": "an alert's message takes no such block",
		"summary": "an alert's message takes no such block",
		"text":    "an alert's message takes no such block",
	}},
	"cost_report.comparison.mode":                        {"ComparisonMode", map[string]string{"none": "leaving the comparison out is how there is none"}},
	"dashboard.comparison_mode":                          {"ComparisonMode", plainComparisonOnly},
	"dashboard_widget.cost_report.range.comparison_mode": {"ComparisonMode", plainComparisonOnly},
	"dashboard_widget.budget.display":                    {"WidgetDisplay", widgetFiguresOnly},
	"dashboard_widget.savings_view.display":              {"WidgetDisplay", widgetFiguresOnly},
	"savings_decline_rule.source": {"SavingsFindingSource", map[string]string{
		"curated": "a rule declines no savings finding a person wrote",
		"manual":  "a rule declines no savings finding a person wrote",
	}},
}

// argumentOf is the name an argument taking one of these enums ends in.
var argumentOf = map[string]string{"CostBasis": "cost_basis", "ProviderKey": "provider_key"}

// Every string argument held to a list of values accepts exactly what one enum of the Public API
// contract declares, less the values left out on purpose.
func TestEnumValidatorsMatchTheContract(t *testing.T) {
	t.Parallel()
	enums := contractEnums(t)
	seen := map[string]bool{}
	for _, r := range everyResource() {
		var meta resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{}, &meta)
		var resp resource.SchemaResponse
		r.Schema(t.Context(), resource.SchemaRequest{}, &resp)
		walkEnumArguments(t, strings.TrimPrefix(meta.TypeName, "_"), resp.Schema.Attributes, func(path string, accepted []string) {
			if slices.Contains(ownLists, path) {
				return
			}
			omission, declared := omittedValues[path]
			if !declared {
				for enum, values := range enums {
					if slices.Equal(values, accepted) {
						if word, ok := argumentOf[enum]; ok && !strings.HasSuffix(path, word) {
							t.Errorf("%s takes a %s; the word for one is %s", path, enum, word)
						}
						return
					}
				}
				t.Errorf("%s accepts %v, which is no enum of the contract; a value left out on purpose goes into omittedValues", path, accepted)
				return
			}
			seen[path] = true
			for value, reason := range omission.omitted {
				if slices.Contains(accepted, value) {
					t.Errorf("%s accepts %q, which it leaves out because %s; remove the omission", path, value, reason)
				}
				accepted = append(accepted, value)
			}
			slices.Sort(accepted)
			if !slices.Equal(enums[omission.enum], accepted) {
				t.Errorf("%s accepts or leaves out %v, the contract's %s declares %v", path, accepted, omission.enum, enums[omission.enum])
			}
		})
	}
	for path := range omittedValues {
		if !seen[path] {
			t.Errorf("omittedValues names %s, which no resource has", path)
		}
	}
}

// everyResource is one of each resource of the package, which cannot import the provider that lists them.
func everyResource() []resource.Resource {
	return []resource.Resource{
		NewLookupTableResource(), NewAllocationRuleResource(), NewBudgetResource(), NewBusinessMetricResource(),
		NewBusinessMetricSourceResource(), NewCalculationResource(), NewConnectionResource(), NewCostAdjustmentResource(),
		NewCostAlertAccessResource(), NewCostAlertResource(), NewCostReportAccessResource(), NewCostReportResource(),
		NewDashboardAccessResource(), NewDashboardResource(), NewDashboardWidgetResource(), NewProviderTrustIdentityResource(),
		NewFolderAccessResource(), NewFolderResource(), NewNotificationChannelResource(),
		NewReportScheduleResource(), NewSavedFilterResource(), NewSavingsDeclineRuleResource(), NewSavingsViewResource(), NewSegmentResource(),
		NewSharedSegmentResource(), NewTagKeyResource(), NewTagPolicyResource(), NewTeamMemberResource(), NewTeamResource(),
		NewTeamWorkspaceAccessResource(), NewVirtualTagResource(), NewWorkspaceConnectionResource(), NewWorkspaceDefaultsResource(), NewWorkspaceResource(),
	}
}

// walkEnumArguments calls check with the path and the sorted values of every string attribute under
// attributes that has a one-of validator.
func walkEnumArguments(t *testing.T, prefix string, attributes map[string]schema.Attribute, check func(path string, accepted []string)) {
	t.Helper()
	for name, attribute := range attributes {
		path := prefix + "." + name
		switch a := attribute.(type) {
		case schema.StringAttribute:
			if accepted := acceptedValues(t, a, path); len(accepted) > 0 {
				check(path, accepted)
			}
		case schema.SingleNestedAttribute:
			walkEnumArguments(t, path, a.Attributes, check)
		case schema.ListNestedAttribute:
			walkEnumArguments(t, path, a.NestedObject.Attributes, check)
		case schema.SetNestedAttribute:
			walkEnumArguments(t, path, a.NestedObject.Attributes, check)
		case schema.MapNestedAttribute:
			walkEnumArguments(t, path, a.NestedObject.Attributes, check)
		}
	}
}

var oneOfValue = regexp.MustCompile(`"(?:[^"\\]|\\.)*"`)

// acceptedValues reads the values the attribute's one-of validator accepts from its description, the only
// place the framework exposes them, sorted. It is empty for an attribute without one.
func acceptedValues(t *testing.T, attribute schema.StringAttribute, path string) []string {
	t.Helper()
	const prefix = "value must be one of: "
	var accepted []string
	for _, v := range attribute.Validators {
		listed, ok := strings.CutPrefix(v.Description(context.Background()), prefix)
		if !ok {
			continue
		}
		for _, quoted := range oneOfValue.FindAllString(listed, -1) {
			value, err := strconv.Unquote(quoted)
			if err != nil {
				t.Fatalf("%s: reading %s from %q: %v", path, quoted, listed, err)
			}
			accepted = append(accepted, value)
		}
	}
	slices.Sort(accepted)
	return accepted
}

// contractEnums is every enum of the Public API contract, its values sorted, from the copy the embedded
// client carries: an extensible enum's x-extensible-enum, a closed one's enum.
func contractEnums(t *testing.T) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile("../costnative/testdata/public.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Components struct {
			Schemas map[string]struct {
				Extensible []string `json:"x-extensible-enum"`
				Enum       []string `json:"enum"`
				Properties map[string]struct {
					Extensible []string `json:"x-extensible-enum"`
				} `json:"properties"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	enums := map[string][]string{}
	for name, s := range doc.Components.Schemas {
		// A few properties list their values themselves rather than name an enum.
		for property, inline := range s.Properties {
			if len(inline.Extensible) > 0 {
				enums[name+"."+property] = slices.Sorted(slices.Values(inline.Extensible))
			}
		}
		if values := append(s.Extensible, s.Enum...); len(values) > 0 {
			slices.Sort(values)
			enums[name] = slices.Compact(values)
		}
	}
	return enums
}
