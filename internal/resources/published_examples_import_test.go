package resources_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/fakeapi"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const publishedExamples = "../../examples/resources"

// exampleFakes is what serves each type an example declares.
var exampleFakes = map[string]func(*fakeapi.Server){
	"costnative_lookup_table":           lookupTableFake,
	"costnative_allocation_rule":        allocationRuleFake,
	"costnative_budget":                 fakeBudgets,
	"costnative_business_metric":        businessMetricFake,
	"costnative_business_metric_source": func(api *fakeapi.Server) { businessMetricSourceFake(api) },
	"costnative_calculation":            calculationFake,
	"costnative_connection":             connectionFake,
	"costnative_cost_adjustment":        costAdjustmentFake,
	"costnative_cost_alert":             fakeCostAlerts,
	"costnative_cost_report":            costReportFake,
	"costnative_dashboard":              dashboardFake,
	"costnative_dashboard_widget":       widgetFake,
	"costnative_folder":                 fakeFolders,
	"costnative_notification_channel":   channelFake,
	"costnative_report_schedule":        scheduleFake,
	"costnative_saved_filter":           savedFilterFake,
	"costnative_savings_decline_rule":   savingsDeclineRuleFake,
	"costnative_savings_view":           savingsViewFake,
	"costnative_segment":                segmentFake,
	"costnative_shared_segment":         segmentFake,
	"costnative_tag_key": func(api *fakeapi.Server) {
		tagKeyFake(api, importedTagKey("tag_0000000000000000000001", "Environment"), importedTagKey("tag_0000000000000000000002", "customer-name"))
	},
	"costnative_tag_policy":           tagPolicyFake,
	"costnative_team":                 func(api *fakeapi.Server) { teamFake(api) },
	"costnative_team_member":          func(api *fakeapi.Server) { teamMemberFake(api) },
	"costnative_virtual_tag":          virtualTagFake,
	"costnative_workspace":            workspaceFake,
	"costnative_workspace_connection": func(api *fakeapi.Server) { workspaceConnectionFake(api) },
}

// exampleStandIns replaces, in one example, an ID its fake serves under a fixed one.
var exampleStandIns = map[string][2]string{
	"costnative_dashboard_widget": {"costnative_dashboard.engineering.id", `"` + testDashboard + `"`},
	"costnative_team_member":      {"costnative_team.platform.id", `"` + memberTeam + `"`},
}

// notImported are the published examples with nothing to import.
var notImported = map[string]string{
	"costnative_provider_trust_identity": "the resource cannot be imported",
}

// unreadable are the arguments no answer of the API holds, so an import leaves them to the next apply. Nothing
// else of a published example may plan a change after an import.
var unreadable = map[string][]string{
	"costnative_connection":           {"credentials", "secret_credentials"},
	"costnative_notification_channel": {"slack", "teams", "webhook"},
}

// exampleImportID is the import ID of a type whose id attribute is not it.
var exampleImportID = map[string]func(attributes map[string]string) string{
	"costnative_workspace_connection": func(a map[string]string) string { return a["workspace_id"] + ":" + a["id"] },
	"costnative_dashboard_widget":     func(a map[string]string) string { return a["dashboard_id"] + ":" + a["id"] },
}

var (
	exampleResource = regexp.MustCompile(`(?m)^resource "(costnative_\w+)" "(\w+)" \{$`)
	exampleVariable = regexp.MustCompile(`(?m)^variable "(\w+)"`)
	exampleCQL      = regexp.MustCompile(`(?m)filter\s*=\s*("(?:[^"\\]|\\.)*")`)
	// interpolated is a filter that names an object of the example, whose ID is made on apply.
	interpolated = regexp.MustCompile(`^costs\.segment = 'seg_`)
)

// exampleFilters is every CQL filter the published examples hold.
var exampleFilters = sync.OnceValue(func() map[string]bool {
	filters := map[string]bool{}
	files, _ := filepath.Glob(publishedExamples + "/*/resource.tf")
	for _, file := range files {
		text, _ := os.ReadFile(file)
		for _, match := range exampleCQL.FindAllStringSubmatch(string(text), -1) {
			if filter, err := strconv.Unquote(match[1]); err == nil {
				filters[filter] = true
			}
		}
	}
	return filters
})

// exampleDocument is a JSON document standing for the one the API stores of a published example's CQL filter.
func exampleDocument(query string) (string, bool) {
	if !exampleFilters()[query] && !interpolated.MatchString(query) {
		return "", false
	}
	document, _ := json.Marshal([]any{map[string]any{"field": "ServiceName", "operator": "In", "values": []string{query}}})
	return string(document), true
}

// An import plans nothing where the configuration says what the object is, whichever way it says it: a filter as CQL,
// an argument left out or written at its default, an export name the API filled in. Each object of each published
// example is applied, dropped from the state and imported under the same configuration.
func TestImportingAPublishedExamplePlansNothing(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(publishedExamples + "/*/resource.tf")
	if err != nil || len(files) == 0 {
		t.Fatalf("found no examples in %s: %v", publishedExamples, err)
	}
	for _, file := range files {
		typeName := filepath.Base(filepath.Dir(file))
		if _, skipped := notImported[typeName]; skipped {
			continue
		}
		t.Run(typeName, func(t *testing.T) {
			t.Parallel()
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			importExample(t, typeName, string(text))
		})
	}
}

func importExample(t *testing.T, typeName, example string) {
	t.Helper()
	api := fakeapi.New(t)
	api.Combine()
	declared := exampleResource.FindAllStringSubmatch(example, -1)
	serveExample(t, api, declared)

	if standIn, ok := exampleStandIns[typeName]; ok {
		if !strings.Contains(example, standIn[0]) {
			t.Fatalf("the example no longer names %s", standIn[0])
		}
		example = strings.ReplaceAll(example, standIn[0], standIn[1])
	}
	// The test destroys what it applied.
	example = regexp.MustCompile(`(?m)^(resource "costnative_(?:connection|workspace)" "\w+" \{)$`).
		ReplaceAllString(example, "$1\n  deletion_protection = false\n")
	configuration := api.ProviderBlock(`workspace_id = "wsp_0000000000000000000091"`) + example
	variables := config.Variables{}
	for _, match := range exampleVariable.FindAllStringSubmatch(example, -1) {
		value := "value-of-" + match[1]
		if name, id := strings.CutSuffix(match[1], "team_id"); id {
			value = "team_0000000000000000000091"
		} else if strings.HasSuffix(name, "user_id") {
			value = "usr_0000000000000000000091"
		} else if strings.HasSuffix(name, "url") {
			value = "https://hooks.slack.com/services/T000/B000/XXXX"
		}
		variables[match[1]] = config.StringVariable(value)
	}

	steps := []resource.TestStep{{Config: configuration, ConfigVariables: variables}}
	for _, match := range declared {
		if match[1] != typeName {
			continue
		}
		address := match[1] + "." + match[2]
		steps = append(steps, resource.TestStep{
			ResourceName: address, ConfigVariables: variables,
			ImportState: true, ImportStateKind: resource.ImportBlockWithID,
			ImportStateIdFunc: func(state *terraform.State) (string, error) {
				object, ok := state.RootModule().Resources[address]
				if !ok {
					return "", fmt.Errorf("%s is not in the state", address)
				}
				if id, ok := exampleImportID[typeName]; ok {
					return id(object.Primary.Attributes), nil
				}
				return object.Primary.ID, nil
			},
			ExpectNonEmptyPlan: true,
			ImportPlanChecks: resource.ImportPlanChecks{PreApply: []plancheck.PlanCheck{
				importChangesOnly{address: address, allowed: append([]string{"deletion_protection"}, unreadable[typeName]...)},
			}},
		})
	}
	if len(steps) == 1 {
		t.Fatalf("the example declares no %s", typeName)
	}
	resource.UnitTest(t, resource.TestCase{ProtoV6ProviderFactories: factories, Steps: steps})
}

// serveExample stands an API up that serves every type the example declares.
func serveExample(t *testing.T, api *fakeapi.Server, declared [][]string) {
	t.Helper()
	workspaceFake(api)
	newObjectAccessFake(api).open = true
	api.Handle("GET /v1/users", func(r fakeapi.Request) fakeapi.Response {
		return fakeapi.Page(r, "/v1/users", []any{map[string]any{
			"id": memberUser, "email": "lena@example.com", "firstName": "Lena", "lastName": "Hoffmann", "role": "member",
			"status": "active", "createdAt": "2026-09-01T08:30:00Z",
		}})
	})
	served := map[string]bool{"costnative_workspace": true}
	// A metric's source is served with the metric it fills.
	if slices.ContainsFunc(declared, func(match []string) bool { return match[1] == "costnative_business_metric_source" }) {
		exampleFakes["costnative_business_metric_source"](api)
		served["costnative_business_metric_source"] = true
	}
	for _, match := range declared {
		if served[match[1]] {
			continue
		}
		served[match[1]] = true
		if fake, ok := exampleFakes[match[1]]; ok {
			fake(api)
		} else if !strings.HasSuffix(match[1], "_access") && match[1] != "costnative_workspace_defaults" {
			t.Fatalf("no fake serves %s: add it to exampleFakes", match[1])
		}
	}
}

// importChangesOnly holds the plan of an import to a change of the allowed arguments alone.
type importChangesOnly struct {
	address string
	allowed []string
}

func (c importChangesOnly) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, change := range req.Plan.ResourceChanges {
		if change.Address != c.address {
			continue
		}
		if change.Change.Actions.Replace() {
			resp.Error = fmt.Errorf("importing %s plans its replacement", c.address)
			return
		}
		before, _ := change.Change.Before.(map[string]any)
		after, _ := change.Change.After.(map[string]any)
		unknown, _ := change.Change.AfterUnknown.(map[string]any)
		var changed []string
		for name := range before {
			if (unknown[name] == true || !reflect.DeepEqual(before[name], after[name])) && !slices.Contains(c.allowed, name) {
				changed = append(changed, fmt.Sprintf("%s: %v -> %v (unknown: %v)", name, before[name], after[name], unknown[name]))
			}
		}
		if len(changed) > 0 {
			slices.Sort(changed)
			resp.Error = fmt.Errorf("importing %s plans changes:\n%s", c.address, strings.Join(changed, "\n"))
		}
		return
	}
	resp.Error = fmt.Errorf("the plan does not hold %s", c.address)
}
