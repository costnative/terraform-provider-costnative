package provider_test

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// schemaLock holds the schema customers' configurations are written against. A release only adds to
// it: what a configuration may set, reference or import keeps its name, type and meaning.
const schemaLock = "schemas.json"

var (
	writeLock  = flag.Bool("write-schema-lock", false, "record what the schema gained in "+schemaLock)
	acceptLoss = flag.Bool("accept-breaking-schema", false, "with -write-schema-lock, record what breaks a configuration too")
)

const writeCommand = "go test ./internal/provider -run TestSchemaLock -args -write-schema-lock"

// lockedAttribute is what a configuration or a reference relies on of one attribute. It is read from the
// framework's schema, since the protocol's leaves out defaults, validators and what recreates an object.
type lockedAttribute struct {
	Type       string   `json:"type"`
	Required   bool     `json:"required,omitempty"`
	Optional   bool     `json:"optional,omitempty"`
	Computed   bool     `json:"computed,omitempty"`
	Sensitive  bool     `json:"sensitive,omitempty"`
	Replaces   bool     `json:"replaces,omitempty"`
	Default    string   `json:"default,omitempty"`
	Validators []string `json:"validators,omitempty"`
}

type lockedSchema struct {
	Import     string                     `json:"import,omitempty"`
	Attributes map[string]lockedAttribute `json:"attributes"`
}

// TestSchemaLock fails on a change that breaks a configuration, and on an addition the lock does not
// hold yet, which the next release could otherwise take away unseen.
func TestSchemaLock(t *testing.T) {
	path := filepath.Join("..", "..", schemaLock)
	now := currentSchemas(t)
	locked := map[string]lockedSchema{}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(raw, &locked); err != nil {
			t.Fatal(err)
		}
	case !errors.Is(err, fs.ErrNotExist) || !*writeLock:
		t.Fatal(err)
	}

	breaks, gains := schemaChanges(locked, now)
	if !*acceptLoss {
		for _, change := range breaks {
			t.Errorf("breaks configurations written against the released schema: %s", change)
		}
	}
	if *writeLock && !t.Failed() {
		written, err := json.MarshalIndent(now, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(written, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, change := range gains {
		t.Errorf("%s is not in %s: run %s", change, schemaLock, writeCommand)
	}
}

// schemaChanges sorts what differs between the locked and the current schemas into what breaks a
// configuration, a reference or an import, and what only adds.
func schemaChanges(locked, now map[string]lockedSchema) (breaks, gains []string) {
	for _, name := range slices.Sorted(maps.Keys(locked)) {
		before, after := locked[name], now[name]
		if after.Attributes == nil {
			breaks = append(breaks, name+" is gone")
			continue
		}
		if before.Import != after.Import {
			breaks = append(breaks, fmt.Sprintf("%s is imported by %q, was %q", name, after.Import, before.Import))
		}
		for _, attribute := range slices.Sorted(maps.Keys(before.Attributes)) {
			was := before.Attributes[attribute]
			is, there := after.Attributes[attribute]
			at := name + "." + attribute
			switch {
			case !there:
				breaks = append(breaks, at+" is gone")
			case reflect.DeepEqual(was, is):
			case was.loosenedTo(is):
				gains = append(gains, at+" takes more")
			default:
				breaks = append(breaks, fmt.Sprintf("%s is %+v, was %+v", at, is, was))
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(now)) {
		before, known := locked[name]
		if !known {
			gains = append(gains, name)
			continue
		}
		for _, attribute := range slices.Sorted(maps.Keys(now[name].Attributes)) {
			if _, held := before.Attributes[attribute]; held {
				continue
			}
			parent, _, _ := cutLast(attribute, ".")
			_, parentHeld := before.Attributes[parent]
			if now[name].Attributes[attribute].Required && (parent == "" || parentHeld) {
				breaks = append(breaks, name+"."+attribute+" is new and required")
				continue
			}
			gains = append(gains, name+"."+attribute)
		}
	}
	return breaks, gains
}

// loosenedTo is whether every configuration and reference that fit a still fits next: a requirement, a
// replacement or a validator went, an enum gained a value, or an attribute that was optional or
// computed is now both.
func (a lockedAttribute) loosenedTo(next lockedAttribute) bool {
	settable := a.Required || a.Optional
	if settable && !next.Required && !next.Optional || !a.Required && next.Required || a.Computed && !next.Computed {
		return false
	}
	if next.Replaces && !a.Replaces {
		return false
	}
	for _, validator := range next.Validators {
		if !slices.ContainsFunc(a.Validators, func(was string) bool { return was == validator || widensEnum(was, validator) }) {
			return false
		}
	}
	next.Required, next.Optional, next.Computed, next.Replaces = a.Required, a.Optional, a.Computed, a.Replaces
	next.Validators = a.Validators
	return reflect.DeepEqual(a, next)
}

var enumValidator = regexp.MustCompile(`^(.*value must be one of: )\[(.*)\]$`)

// widensEnum is whether both describe the validator of an enum and next takes every value was does.
func widensEnum(was, next string) bool {
	before, after := enumValidator.FindStringSubmatch(was), enumValidator.FindStringSubmatch(next)
	if before == nil || after == nil || before[1] != after[1] {
		return false
	}
	values := strings.Fields(after[2])
	return !slices.ContainsFunc(strings.Fields(before[2]), func(value string) bool { return !slices.Contains(values, value) })
}

func TestSchemaChangesTellABreakFromAnAddition(t *testing.T) {
	const name = "costnative_thing"
	const enum = `value must be one of: ["day" "month"]`
	text := lockedAttribute{Type: "String", Optional: true, Validators: []string{enum}}
	with := func(change func(*lockedAttribute)) lockedAttribute {
		changed := text
		change(&changed)
		return changed
	}
	of := func(attributes map[string]lockedAttribute) map[string]lockedSchema {
		return map[string]lockedSchema{name: {Import: "thg_", Attributes: attributes}}
	}
	locked := of(map[string]lockedAttribute{"name": text})
	required := with(func(a *lockedAttribute) { a.Required, a.Optional = true, false })
	for title, test := range map[string]struct {
		now            map[string]lockedSchema
		breaks, gained int
	}{
		"nothing changed":        {locked, 0, 0},
		"a type is gone":         {map[string]lockedSchema{}, 1, 0},
		"a new type":             {map[string]lockedSchema{name: locked[name], "costnative_other": locked[name]}, 0, 1},
		"an attribute is gone":   {of(map[string]lockedAttribute{}), 1, 0},
		"a renamed attribute":    {of(map[string]lockedAttribute{"title": text}), 1, 1},
		"a new optional one":     {of(map[string]lockedAttribute{"name": text, "note": text}), 0, 1},
		"a new required one":     {of(map[string]lockedAttribute{"name": text, "note": required}), 1, 0},
		"required in a new one":  {of(map[string]lockedAttribute{"name": text, "box": text, "box.note": required}), 0, 2},
		"required in an old one": {of(map[string]lockedAttribute{"name": text, "name.note": required}), 1, 0},
		"another type": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) {
			a.Type = "Int64"
		})}), 1, 0},
		"now required":     {of(map[string]lockedAttribute{"name": required}), 1, 0},
		"now computed too": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Computed = true })}), 0, 1},
		"now only computed": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) {
			a.Optional, a.Computed = false, true
		})}), 1, 0},
		"now recreates":   {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Replaces = true })}), 1, 0},
		"now sensitive":   {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Sensitive = true })}), 1, 0},
		"another default": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Default = "x" })}), 1, 0},
		"a new validator": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Validators = []string{enum, "x"} })}), 1, 0},
		"an enum gains a value": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) {
			a.Validators = []string{`value must be one of: ["day" "week" "month"]`}
		})}), 0, 1},
		"an enum loses a value": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) {
			a.Validators = []string{`value must be one of: ["day"]`}
		})}), 1, 0},
		"a validator went": {of(map[string]lockedAttribute{"name": with(func(a *lockedAttribute) { a.Validators = nil })}), 0, 1},
		"another import": {map[string]lockedSchema{name: {
			Import: "dsh_:thg_", Attributes: locked[name].Attributes,
		}}, 1, 0},
	} {
		breaks, gains := schemaChanges(locked, test.now)
		if len(breaks) != test.breaks || len(gains) != test.gained {
			t.Errorf("%s: breaks %q and gains %q, want %d and %d", title, breaks, gains, test.breaks, test.gained)
		}
	}
}

// currentSchemas is the schema of the provider, each resource and each data source, by its name in a
// configuration, a data source's after "data.".
func currentSchemas(t *testing.T) map[string]lockedSchema {
	t.Helper()
	ctx := context.Background()
	p := provider.New("test")()
	var configured fwprovider.SchemaResponse
	p.Schema(ctx, fwprovider.SchemaRequest{}, &configured)
	schemas := map[string]lockedSchema{"provider": {Attributes: lockedAttributes(t, configured.Schema.Attributes)}}

	for _, newResource := range p.Resources(ctx) {
		r := newResource()
		var named resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "costnative"}, &named)
		var described resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &described)
		schemas[named.TypeName] = lockedSchema{
			Import: importForm(t, r, named.TypeName), Attributes: lockedAttributes(t, described.Schema.Attributes),
		}
		if len(described.Schema.Blocks) > 0 {
			t.Errorf("%s has blocks, which the lock does not read", named.TypeName)
		}
	}
	for _, newDataSource := range p.DataSources(ctx) {
		d := newDataSource()
		var named datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "costnative"}, &named)
		var described datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &described)
		schemas["data."+named.TypeName] = lockedSchema{Attributes: lockedAttributes(t, described.Schema.Attributes)}
		if len(described.Schema.Blocks) > 0 {
			t.Errorf("data.%s has blocks, which the lock does not read", named.TypeName)
		}
	}
	return schemas
}

var (
	importedID = regexp.MustCompile(`terraform import \S+ "?([^"\s]+)"?`)
	idBody     = regexp.MustCompile(`([a-z]+_)[A-Za-z0-9_-]{22}`)
)

// importForm is the form of the ID a resource is imported by, from its example: the prefixes and what
// joins them.
func importForm(t *testing.T, r resource.Resource, name string) string {
	t.Helper()
	if _, imports := r.(resource.ResourceWithImportState); !imports {
		return ""
	}
	example, err := os.ReadFile(filepath.Join("..", "..", "examples", "resources", name, "import.sh"))
	if err != nil {
		t.Fatal(err)
	}
	found := importedID.FindSubmatch(example)
	if found == nil {
		t.Fatalf("the import example of %s names no ID", name)
	}
	return idBody.ReplaceAllString(string(found[1]), "$1")
}

// lockedAttributes reads an attribute map of a provider, resource or data source schema, and those nested
// in it, by path. The three packages' attributes share no exported interface that carries validators, plan
// modifiers and defaults, so those are read from the fields every attribute type names alike.
func lockedAttributes[A interface {
	IsRequired() bool
	IsOptional() bool
	IsComputed() bool
	IsSensitive() bool
}](t *testing.T, attributes map[string]A) map[string]lockedAttribute {
	t.Helper()
	out := map[string]lockedAttribute{}
	for name, attribute := range attributes {
		lockAttribute(out, name, reflect.ValueOf(any(attribute)))
	}
	return out
}

func lockAttribute(out map[string]lockedAttribute, path string, attribute reflect.Value) {
	flagOf := func(name string) bool {
		field := attribute.FieldByName(name)
		return field.IsValid() && field.Bool()
	}
	held := lockedAttribute{
		Type:     strings.TrimSuffix(attribute.Type().Name(), "Attribute"),
		Required: flagOf("Required"), Optional: flagOf("Optional"),
		Computed: flagOf("Computed"), Sensitive: flagOf("Sensitive"),
	}
	if element := attribute.FieldByName("ElementType"); element.IsValid() && !element.IsNil() {
		held.Type += " of " + fmt.Sprint(element.Interface())
	}
	if value := attribute.FieldByName("Default"); value.IsValid() && !value.IsNil() {
		held.Default = descriptionOf(value)
	}
	if modifiers := attribute.FieldByName("PlanModifiers"); modifiers.IsValid() {
		for i := range modifiers.Len() {
			held.Replaces = held.Replaces || recreates.MatchString(descriptionOf(modifiers.Index(i)))
		}
	}
	if validators := attribute.FieldByName("Validators"); validators.IsValid() {
		for i := range validators.Len() {
			held.Validators = append(held.Validators, descriptionOf(validators.Index(i)))
		}
		slices.Sort(held.Validators)
	}
	out[path] = held

	nested := attribute.FieldByName("Attributes")
	if object := attribute.FieldByName("NestedObject"); object.IsValid() {
		nested = object.FieldByName("Attributes")
	}
	if nested.IsValid() {
		for _, key := range nested.MapKeys() {
			lockAttribute(out, path+"."+key.String(), nested.MapIndex(key).Elem())
		}
	}
}

// recreates matches the description of a plan modifier that replaces the object: the framework's own
// and those written here.
var recreates = regexp.MustCompile(`(?i)recreate|replace`)

func descriptionOf(value reflect.Value) string {
	return value.Interface().(interface{ Description(context.Context) string }).Description(context.Background())
}

func cutLast(s, separator string) (before, after string, found bool) {
	if i := strings.LastIndex(s, separator); i >= 0 {
		return s[:i], s[i+len(separator):], true
	}
	return "", s, false
}

// Arguments the walk below leaves alone, each with why.
var (
	noDay    = map[string]string{"costnative_cost_alert.condition.period_to_date": "a window's name"}
	noPrefix = map[string]string{
		"costnative_dashboard_access.grants.principal_id":   "a team's or a member's, by principal_type",
		"costnative_cost_report_access.grants.principal_id": "a team's or a member's, by principal_type",
		"costnative_cost_alert_access.grants.principal_id":  "a team's or a member's, by principal_type",
		"costnative_folder_access.grants.principal_id":      "a team's or a member's, by principal_type",
		"data.costnative_commitments.account_ids":           "the provider's own IDs",
		"data.costnative_savings_findings.account_ids":      "the provider's own IDs",
		"costnative_cost_adjustment.account_ids":            "the provider's own IDs",
		"costnative_savings_decline_rule.account_id":        "the provider's own ID",
		"costnative_savings_view.account_ids":               "the provider's own IDs",
		"costnative_tag_policy.rules.account_ids":           "the provider's own IDs",
		"costnative_workspace_connection.account_ids":       "the provider's own IDs",
	}
	// enumArguments are the arguments an enum of the contract stands behind, by their last name. A name that
	// takes a list of values anywhere joins them by itself.
	enumArguments = map[string]string{"event_types": "EventType", "granularity": "Granularity", "provider_key": "ProviderKey", "provider_keys": "ProviderKey"}
	// openText are the arguments that share an enum's name and are none.
	openText = map[string]string{
		"costnative_lookup_table.entries.values":                      "a table's cells",
		"costnative_lookup_table.patterns.values":                     "a table's cells",
		"costnative_connection.custom_provider.column_mapping.values": "what stands in for a column",
		"costnative_cost_alert.unit_cost.label_filter.values":         "a label's values",
		"costnative_cost_report.unit_cost.label_filter.values":        "a label's values",
		"costnative_cost_report.series.label_filter.values":           "a label's values",
		"costnative_calculation.inputs.letter":                        "a letter, held to A to D by a pattern",
	}
)

// What can never work is refused before anything is created, and only before the first release: a check added later
// refuses a configuration that was written against the schema without it.
func TestEveryDateIDAndEnumIsCheckedByTheSchema(t *testing.T) {
	schemas := currentSchemas(t)
	settable := func(visit func(at, name string, a lockedAttribute)) {
		for _, typeName := range slices.Sorted(maps.Keys(schemas)) {
			for _, attribute := range slices.Sorted(maps.Keys(schemas[typeName].Attributes)) {
				if a := schemas[typeName].Attributes[attribute]; a.Required || a.Optional {
					_, name, _ := cutLast(attribute, ".")
					visit(typeName+"."+attribute, cmp.Or(name, attribute), a)
				}
			}
		}
	}
	checked := func(a lockedAttribute, by string) bool {
		return slices.ContainsFunc(a.Validators, func(v string) bool { return strings.Contains(v, by) })
	}
	const oneOf = "value must be one of"
	enums := maps.Clone(enumArguments)
	settable(func(_, name string, a lockedAttribute) {
		if checked(a, oneOf) {
			enums[name] = cmp.Or(enums[name], "a list of values elsewhere")
		}
	})

	excused := map[string]bool{}
	settable(func(at, name string, a lockedAttribute) {
		miss := func(exceptions map[string]string, what string) {
			if _, ok := exceptions[at]; ok {
				excused[at] = true
				return
			}
			t.Errorf("%s is settable and has no check that it is %s", at, what)
		}
		if strings.HasSuffix(name, "_date") && !checked(a, "date as YYYY-MM-DD") {
			miss(noDay, "a date")
		}
		if (name == "id" || strings.HasSuffix(name, "_id") || strings.HasSuffix(name, "_ids")) && !checked(a, "start with") {
			miss(noPrefix, "an ID of its kind")
		}
		if enum, ok := enums[name]; ok && !checked(a, oneOf) {
			miss(openText, "one of its values ("+enum+")")
		}
		if name == "time_zone" && !checked(a, "IANA time zone") {
			t.Errorf("%s is settable and has no check that it is a time zone", at)
		}
	})
	for _, exceptions := range []map[string]string{noDay, noPrefix, openText} {
		for at := range exceptions {
			if !excused[at] {
				t.Errorf("%s needs no exception", at)
			}
		}
	}
}

// An argument nobody can set is no argument.
func TestNoArgumentIsThereOnlyToBeRefused(t *testing.T) {
	for typeName, s := range providerSchemas(t).ResourceSchemas {
		for _, a := range s.Block.Attributes {
			if strings.HasPrefix(a.Description, "Refused") {
				t.Errorf("%s.%s is published only to be refused", typeName, a.Name)
			}
		}
	}
}
