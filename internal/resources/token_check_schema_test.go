package resources_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/costnative/terraform-provider-costnative/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

// hasPlanModifiers reports whether a schema attribute or block carries any plan modifier.
func hasPlanModifiers(v any) bool {
	field := reflect.ValueOf(v).FieldByName("PlanModifiers")
	return field.IsValid() && field.Len() > 0
}

// keepsState are the modifiers that only carry the prior value into the plan and never ask for a replacement.
var keepsState = []reflect.Type{
	reflect.TypeOf(stringplanmodifier.UseStateForUnknown()),
	reflect.TypeOf(boolplanmodifier.UseStateForUnknown()),
	reflect.TypeOf(objectplanmodifier.UseStateForUnknown()),
}

// plansDefault are the modifiers of this package that only fill in what the API defaults an option to.
var plansDefault = []string{"resources.stringBlockDefault", "resources.int64BlockDefault", "resources.float64BlockDefault"}

// mayReplace reports whether a schema attribute carries a plan modifier that could require a replacement.
func mayReplace(v any) bool {
	if !hasPlanModifiers(v) {
		return false
	}
	modifiers := reflect.ValueOf(v).FieldByName("PlanModifiers")
	for i := range modifiers.Len() {
		kind := modifiers.Index(i).Elem().Type()
		if !slices.Contains(keepsState, kind) && !slices.Contains(plansDefault, kind.String()) {
			return true
		}
	}
	return false
}

// nestedAttributes is what a nested attribute or block holds.
func nestedAttributes(v any) map[string]schema.Attribute {
	switch n := v.(type) {
	case schema.SingleNestedAttribute:
		return n.Attributes
	case schema.ListNestedAttribute:
		return n.NestedObject.Attributes
	case schema.SetNestedAttribute:
		return n.NestedObject.Attributes
	case schema.MapNestedAttribute:
		return n.NestedObject.Attributes
	case schema.ListNestedBlock:
		return n.NestedObject.Attributes
	case schema.SetNestedBlock:
		return n.NestedObject.Attributes
	case schema.SingleNestedBlock:
		return n.Attributes
	}
	return nil
}

// The token check tells a replacement from an update by running the plan modifiers of every
// top-level attribute of the kinds it handles. A modifier on another kind or on a block, or one
// on a nested attribute that may replace, would go unseen and check a replacement as an update.
func TestReplacesSeesEveryPlanModifier(t *testing.T) {
	t.Parallel()
	seen := 0
	for _, newResource := range provider.New("test")().Resources(t.Context()) {
		r := newResource()
		meta := &resource.MetadataResponse{}
		r.Metadata(t.Context(), resource.MetadataRequest{ProviderTypeName: "costnative"}, meta)
		resp := &resource.SchemaResponse{}
		r.Schema(t.Context(), resource.SchemaRequest{}, resp)

		for name, attribute := range resp.Schema.Attributes {
			if hasPlanModifiers(attribute) {
				seen++
				switch attribute.(type) {
				case interface{ StringPlanModifiers() []planmodifier.String },
					interface{ Int64PlanModifiers() []planmodifier.Int64 },
					interface{ BoolPlanModifiers() []planmodifier.Bool },
					interface{ ListPlanModifiers() []planmodifier.List },
					interface{ SetPlanModifiers() []planmodifier.Set },
					interface{ MapPlanModifiers() []planmodifier.Map },
					interface{ ObjectPlanModifiers() []planmodifier.Object }:
				default:
					t.Errorf("%s.%s: plan modifiers on a %T, a kind the token check does not run", meta.TypeName, name, attribute)
				}
			}
			for nested, a := range nestedAttributes(attribute) {
				if mayReplace(a) {
					t.Errorf("%s.%s.%s: a plan modifier that may replace on a nested attribute, which the token check does not run", meta.TypeName, name, nested)
				}
			}
		}
		for name, block := range resp.Schema.Blocks {
			if hasPlanModifiers(block) {
				t.Errorf("%s.%s: plan modifiers on a block, which the token check does not run", meta.TypeName, name)
			}
			for nested, a := range nestedAttributes(block) {
				if mayReplace(a) {
					t.Errorf("%s.%s.%s: a plan modifier that may replace on a nested attribute, which the token check does not run", meta.TypeName, name, nested)
				}
			}
		}
	}
	if seen == 0 {
		t.Fatal("found no attribute with plan modifiers, so the walk reads none")
	}
}
