package provider_test

import (
	"encoding/json"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var (
	// answeredEnums are the attributes only the API sets that hold a value of an enum, with its name in the contract.
	answeredEnums = map[string]string{
		"data.costnative_budget.spend_availability":                                  "SpendAvailability",
		"data.costnative_budget.status":                                              "BudgetStatus",
		"data.costnative_connection.last_sync_status":                                "SyncRunStatus",
		"data.costnative_connections.connections.last_sync_status":                   "SyncRunStatus",
		"data.costnative_workspace.idle_capacity_spread":                             "IdleCapacitySpread",
		"data.costnative_anomalies.anomalies.main_part.offset":                       "CostChangePart",
		"data.costnative_anomalies.anomalies.main_part.part":                         "CostChangePart",
		"data.costnative_anomalies.anomalies.severity":                               "AnomalySeverity",
		"data.costnative_anomalies.anomalies.status":                                 "AnomalyStatus",
		"data.costnative_anomalies.anomalies.type":                                   "AnomalyType",
		"data.costnative_commitments.commitments.payment_option":                     "CommitmentPaymentOption",
		"data.costnative_commitments.commitments.status":                             "CommitmentExpiryStatus",
		"data.costnative_commitments.commitments.type":                               "CommitmentType",
		"data.costnative_connection.last_sync_failure_reason":                        "SyncFailureReason",
		"data.costnative_connection.status":                                          "ConnectionStatus",
		"data.costnative_connections.connections.last_sync_failure_reason":           "SyncFailureReason",
		"data.costnative_connections.connections.status":                             "ConnectionStatus",
		"data.costnative_plan.collection_pause_reason":                               "CollectionPauseReason",
		"data.costnative_plan.spend_plan_code":                                       "PlanCode",
		"data.costnative_plan.features":                                              "PlanFeature",
		"data.costnative_plan.overridden_limits":                                     "PlanLimit",
		"data.costnative_plan.plan_code":                                             "PlanCode",
		"data.costnative_plan.status":                                                "SubscriptionStatus",
		"data.costnative_savings_findings.savings_findings.confidence":               "SavingsFindingRating",
		"data.costnative_savings_findings.savings_findings.effort":                   "SavingsFindingRating",
		"data.costnative_savings_findings.savings_findings.last_measurement.outcome": "SavingsVerificationOutcome",
		"data.costnative_savings_findings.savings_findings.risk":                     "SavingsFindingRating",
		"data.costnative_savings_findings.savings_findings.source":                   "SavingsFindingSource",
		"data.costnative_savings_findings.savings_findings.status":                   "SavingsFindingStatus",
		"data.costnative_savings_findings.savings_findings.type":                     "SavingsFindingType",
		"data.costnative_user.role":                                                  "OrganizationRole",
		"data.costnative_user.status":                                                "UserStatus",
	}
	// noEnum are the answered attributes that only share the name of a field with an enum.
	noEnum = map[string]string{"data.costnative_cost_summary.change": "an amount"}
	// eventNames are the words of a description that name an event of a webhook and no attribute.
	eventNames = "costnative_notification_channel.webhook.event_types"
)

type publishedAttribute struct {
	*tfprotov6.SchemaAttribute
	at string
}

// publishedAttributes are the attributes of every page of the Registry, nested ones too, and the types' names.
func publishedAttributes(t *testing.T) (attributes []publishedAttribute, names map[string]bool) {
	t.Helper()
	names = map[string]bool{}
	var walk func(at string, block []*tfprotov6.SchemaAttribute)
	walk = func(at string, block []*tfprotov6.SchemaAttribute) {
		for _, a := range block {
			names[a.Name] = true
			attributes = append(attributes, publishedAttribute{a, at + "." + a.Name})
			if a.NestedType != nil {
				walk(at+"."+a.Name, a.NestedType.Attributes)
			}
		}
	}
	schemas := providerSchemas(t)
	walk("provider", schemas.Provider.Block.Attributes)
	for name, s := range schemas.ResourceSchemas {
		names[name] = true
		walk(name, s.Block.Attributes)
	}
	for name, s := range schemas.DataSourceSchemas {
		names[name] = true
		walk("data."+name, s.Block.Attributes)
	}
	return attributes, names
}

type contractSchema struct {
	Enum       []any                     `json:"enum"`
	Extensible []any                     `json:"x-extensible-enum"`
	Properties map[string]map[string]any `json:"properties"`
}

func (s contractSchema) values() []any { return append(slices.Clone(s.Enum), s.Extensible...) }

// A check block is written from the page, so a value the page leaves out is a state nobody handles.
func TestAnAnsweredEnumIsDescribedWithEachValue(t *testing.T) {
	raw, err := os.ReadFile("../costnative/testdata/public.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Components struct {
			Schemas map[string]contractSchema `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	schemas, enumFields := contract.Components.Schemas, map[string]bool{}
	reference, words := regexp.MustCompile(`#/components/schemas/(\w+)`), regexp.MustCompile(`([a-z0-9])([A-Z])`)
	for _, s := range schemas {
		for name, property := range s.Properties {
			stated, err := json.Marshal(property)
			if err != nil {
				t.Fatal(err)
			}
			for _, of := range reference.FindAllSubmatch(stated, -1) {
				if len(schemas[string(of[1])].values()) > 0 {
					enumFields[strings.ToLower(words.ReplaceAllString(name, "${1}_$2"))] = true
				}
			}
		}
	}

	left, none := maps.Clone(answeredEnums), maps.Clone(noEnum)
	attributes, _ := publishedAttributes(t)
	for _, a := range attributes {
		enum, listed := answeredEnums[a.at]
		_, excused := noEnum[a.at]
		delete(left, a.at)
		delete(none, a.at)
		if !listed {
			if a.Computed && !a.Optional && enumFields[a.Name] && !excused {
				t.Errorf("%s has the name of a field with an enum: list it with the enum, or with what it is", a.at)
			}
			continue
		}
		values := schemas[enum].values()
		if len(values) == 0 {
			t.Errorf("%s: the contract has no enum %s", a.at, enum)
		}
		for _, value := range values {
			if !regexp.MustCompile(`\b` + regexp.QuoteMeta(value.(string)) + `\b`).MatchString(a.Description) {
				t.Errorf("%s is described without %q of %s", a.at, value, enum)
			}
		}
	}
	for at := range left {
		t.Errorf("%s is no attribute any more", at)
	}
	for at := range none {
		t.Errorf("%s needs no exception", at)
	}
}

// An agent writes the word a description puts in backticks.
func TestADescriptionNamesOnlyAttributesThereAre(t *testing.T) {
	attributes, names := publishedAttributes(t)
	snakeCase := regexp.MustCompile("`([a-z0-9]+(?:_[a-z0-9]+)+)`")
	for _, a := range attributes {
		for _, word := range snakeCase.FindAllStringSubmatch(a.Description, -1) {
			if !names[word[1]] && a.at != eventNames {
				t.Errorf("%s names %s, and no attribute or type is called so", a.at, word[1])
			}
		}
	}
}
