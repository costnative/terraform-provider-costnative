package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/costnative/terraform-provider-costnative/internal/costnative"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// sentMetricQuery reads a query as a request sends it. It refuses a member the API does not take, which
// decoding into the request would otherwise drop without a word.
func sentMetricQuery(written string) (costnative.BusinessMetricSourceQueryRequest, error) {
	var query costnative.BusinessMetricSourceQueryRequest
	members, ok := jsonObject(written)
	if !ok {
		return query, errors.New("query must be one JSON object, as jsonencode writes one")
	}
	forms := metricQueryForms()
	if len(members) != 1 || !forms[soleMember(members)] {
		return query, errors.New("query must have exactly one member, named after what it reads: the connection's " +
			"provider, as in jsonencode({ metronome = { type = \"usage\", ... } }), or aiUsage without connection_id")
	}
	decoder := json.NewDecoder(strings.NewReader(written))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&query); err != nil {
		return query, fmt.Errorf("query is not one the API takes: %w", err)
	}
	return query, nil
}

// metricQueryForms are the names a query can be under, as the contract spells them.
func metricQueryForms() map[string]bool {
	forms := map[string]bool{}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[costnative.BusinessMetricSourceQueryRequest]()) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		forms[name] = true
	}
	return forms
}

// storedMetricQuery spells the query the API answers as jsonencode would.
func storedMetricQuery(query costnative.BusinessMetricSourceQuery) string {
	text, err := json.Marshal(query)
	if err != nil {
		// The answer was decoded from JSON into plain fields, which always encode.
		panic(err)
	}
	return asJSONEncodeWrites(string(text))
}

// answeredMetricQuery spells a query held in the state as storedMetricQuery spells the same one, with
// the members an answer always has.
func answeredMetricQuery(held string) string {
	var query costnative.BusinessMetricSourceQuery
	if err := json.Unmarshal([]byte(held), &query); err != nil {
		return held
	}
	return storedMetricQuery(query)
}

// sameMetricQuery reports whether two queries ask for the same, a member left out being one at its default: false, or
// an empty list or object.
func sameMetricQuery(a, b string) bool {
	return reflect.DeepEqual(askedMembers(a), askedMembers(b))
}

// askedMembers is a query as the API answers it, without the members that hold nothing.
func askedMembers(query string) any {
	answered := answeredMetricQuery(query)
	var members any
	if json.Unmarshal([]byte(answered), &members) != nil {
		return answered
	}
	return withoutEmpty(members)
}

func withoutEmpty(value any) any {
	members, ok := value.(map[string]any)
	if !ok {
		return value
	}
	for name, member := range members {
		switch held := withoutEmpty(member).(type) {
		case nil:
			delete(members, name)
		case map[string]any:
			if len(held) == 0 {
				delete(members, name)
			}
		case []any:
			if len(held) == 0 {
				delete(members, name)
			}
		}
	}
	return members
}

func soleMember(members map[string]json.RawMessage) string {
	for name := range members {
		return name
	}
	return ""
}

// jsonObject reads text that is one JSON object and nothing else.
func jsonObject(text string) (map[string]json.RawMessage, bool) {
	var object map[string]json.RawMessage
	decoder := json.NewDecoder(strings.NewReader(text))
	if err := decoder.Decode(&object); err != nil || object == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, false
	}
	return object, true
}

// metricQueryValidator refuses at plan a query the API would refuse at apply for its shape.
type metricQueryValidator struct{}

func (metricQueryValidator) Description(context.Context) string {
	return "must be one JSON object with one member, named after what the query reads"
}

func (v metricQueryValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (metricQueryValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if _, err := sentMetricQuery(req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid query", err.Error()+".")
	}
}
